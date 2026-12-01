package workbenchtools

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"WWorkbench/internal/errno"
	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
	"WWorkbench/internal/workbench"

	"github.com/google/uuid"
)

const (
	contextBillKeyPrefix = "context_bill:"
	contextBillMaxItems  = 8
	contextBillMaxRunes  = 200
)

// LoadContextBill 读取项目上下文账单。旁问只在这份账单里，不进入 learningDigest。
func LoadContextBill(st *store.Store, projectID string) model.ContextBillDO {
	projectID = strings.TrimSpace(projectID)
	out := model.ContextBillDO{ProjectID: projectID, Pins: []model.ContextBillItemDO{}, Asides: []model.ContextBillItemDO{}}
	if st == nil || projectID == "" {
		return out
	}
	raw, err := st.GetAppSetting(contextBillKeyPrefix + projectID)
	if err != nil || strings.TrimSpace(raw) == "" {
		return out
	}
	var got model.ContextBillDO
	if json.Unmarshal([]byte(raw), &got) != nil {
		return out
	}
	got.ProjectID = projectID
	if got.Pins == nil {
		got.Pins = []model.ContextBillItemDO{}
	}
	if got.Asides == nil {
		got.Asides = []model.ContextBillItemDO{}
	}
	return got
}

// MutateContextBill 钉约束、记旁问、设焦点或清焦点。
// action: pin | aside | set_focus | clear_focus | unpin
func MutateContextBill(st *store.Store, projectID, action, text, id string) (model.ContextBillDO, error) {
	if st == nil {
		return model.ContextBillDO{}, errno.New(errno.CodeStoreFailed, "Store 未就绪", "")
	}
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return model.ContextBillDO{}, errno.New(errno.CodeInvalidArg, "没有当前项目，先打开项目舞台", "")
	}
	bill := LoadContextBill(st, projectID)
	action = strings.TrimSpace(action)
	text = clipBill(text)
	id = strings.TrimSpace(id)
	switch action {
	case "pin":
		if text == "" {
			return bill, errno.New(errno.CodeInvalidArg, "钉住的约束不能为空", "")
		}
		bill.Pins = append(bill.Pins, model.ContextBillItemDO{ID: billID(), Text: text, At: time.Now().UnixMilli()})
		bill.Pins = tailItems(bill.Pins)
	case "aside":
		if text == "" {
			return bill, errno.New(errno.CodeInvalidArg, "旁问不能为空", "")
		}
		bill.Asides = append(bill.Asides, model.ContextBillItemDO{ID: billID(), Text: text, At: time.Now().UnixMilli()})
		bill.Asides = tailItems(bill.Asides)
	case "set_focus":
		bill.Focus = text
	case "clear_focus":
		bill.Focus = ""
	case "unpin":
		if id == "" {
			return bill, errno.New(errno.CodeInvalidArg, "缺少 id", "")
		}
		bill.Pins = dropItem(bill.Pins, id)
		bill.Asides = dropItem(bill.Asides, id)
	default:
		return bill, errno.New(errno.CodeInvalidArg, "action 须为 pin、aside、set_focus、clear_focus、unpin", "")
	}
	raw, err := json.Marshal(bill)
	if err != nil {
		return bill, err
	}
	if err := st.SetAppSetting(contextBillKeyPrefix+projectID, string(raw)); err != nil {
		return bill, err
	}
	return bill, nil
}

func activeBillProjectID(st *store.Store) string {
	if st == nil {
		return ""
	}
	id, _ := st.GetAppSetting(store.SettingLastWorkbenchProjectID)
	return strings.TrimSpace(id)
}

func toolContextBill(_ context.Context, d *Deps, raw json.RawMessage) ToolResult {
	if d == nil || d.Store == nil {
		return Fail("Store 未就绪")
	}
	var in struct {
		Action    string `json:"action"`
		Text      string `json:"text"`
		ID        string `json:"id"`
		ProjectID string `json:"projectId"`
	}
	_ = json.Unmarshal(raw, &in)
	projectID := strings.TrimSpace(in.ProjectID)
	if projectID == "" {
		projectID = activeBillProjectID(d.Store)
	}
	action := strings.TrimSpace(in.Action)
	if action == "" || action == "get" {
		bill := LoadContextBill(d.Store, projectID)
		return OKData(billForModel(bill))
	}
	bill, err := MutateContextBill(d.Store, projectID, action, in.Text, in.ID)
	if err != nil {
		return Fail(err.Error())
	}
	return OKData(billForModel(bill))
}

// billForModel 旁问正文不进模型。只回报条数，人在舞台上看原文。
func billForModel(bill model.ContextBillDO) map[string]interface{} {
	pins := make([]map[string]string, 0, len(bill.Pins))
	for _, item := range bill.Pins {
		pins = append(pins, map[string]string{"id": item.ID, "text": item.Text})
	}
	return map[string]interface{}{
		"projectId":  bill.ProjectID,
		"focus":      bill.Focus,
		"pins":       pins,
		"asideCount": len(bill.Asides),
		"note":       "pins 与 focus 会进入下一轮 learningDigest。asides 不进入模型，只在舞台账单里。",
	}
}

func billID() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

func clipBill(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= contextBillMaxRunes {
		return s
	}
	return string(r[:contextBillMaxRunes])
}

func tailItems(items []model.ContextBillItemDO) []model.ContextBillItemDO {
	if len(items) <= contextBillMaxItems {
		return items
	}
	return items[len(items)-contextBillMaxItems:]
}

func dropItem(items []model.ContextBillItemDO, id string) []model.ContextBillItemDO {
	out := items[:0]
	for _, item := range items {
		if item.ID != id {
			out = append(out, item)
		}
	}
	if out == nil {
		return []model.ContextBillItemDO{}
	}
	return out
}

func registerContextBillTool(r *Registry) {
	r.add(ToolDef{
		Name:        workbench.CapContextBill,
		Description: "上下文账单：pin 钉住约束（进入下一轮 digest），aside 旁问只记账不进模型，set_focus / clear_focus 管当前焦点（清焦点保留 pin）。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": "get | pin | aside | set_focus | clear_focus | unpin",
				},
				"text":      map[string]interface{}{"type": "string", "description": "约束、旁问或焦点"},
				"id":        map[string]interface{}{"type": "string", "description": "unpin 时的条目 id"},
				"projectId": map[string]interface{}{"type": "string", "description": "项目 id，空则当前舞台项目"},
			},
		},
		Handler: toolContextBill,
	})
}
