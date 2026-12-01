package workbenchtools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"WWorkbench/internal/desktop"
	"WWorkbench/internal/workbench"

	"github.com/google/uuid"
)

const desktopRunMaxSteps = 12

type desktopRunArgs struct {
	App      string           `json:"app"`
	WindowID string           `json:"windowId"`
	Steps    []desktopActArgs `json:"steps"`
	Session  string           `json:"session"`
	Intent   string           `json:"intent"`
}

// prepareDesktopRunSteps 校验并注入顶层 app/windowId/session/intent；禁止 force。
func prepareDesktopRunSteps(in desktopRunArgs) ([]desktopActArgs, error) {
	if strings.TrimSpace(in.App) == "" {
		return nil, errStr("desktop_run 需要 app")
	}
	if len(in.Steps) == 0 {
		return nil, errStr("请提供 steps（如 mouse_click → clipboard_set → press cmd+v → press return）")
	}
	if len(in.Steps) > desktopRunMaxSteps {
		return nil, errStr(fmt.Sprintf("steps 最多 %d", desktopRunMaxSteps))
	}
	out := make([]desktopActArgs, 0, len(in.Steps))
	for i, st := range in.Steps {
		st.Action = strings.ToLower(strings.TrimSpace(st.Action))
		if st.Action == "" {
			return nil, errStr(fmt.Sprintf("steps[%d] 缺 action", i))
		}
		if st.Force {
			return nil, errStr(fmt.Sprintf("steps[%d] 禁止 force：危险快捷键请单独调 desktop_act", i))
		}
		if st.App == "" {
			st.App = in.App
		}
		if st.WindowID == "" {
			st.WindowID = in.WindowID
		}
		if st.Session == "" {
			st.Session = in.Session
		}
		if st.Intent == "" {
			st.Intent = in.Intent
		}
		out = append(out, st)
	}
	return out, nil
}

func desktopRunActionsBrief(steps []desktopActArgs) []string {
	out := make([]string, 0, len(steps))
	for _, st := range steps {
		s := st.Action
		if st.Action == desktop.ActionPress && st.Keys != "" {
			s += ":" + st.Keys
		}
		if st.Action == desktop.ActionClipboardSet {
			s += ":text"
		}
		out = append(out, s)
	}
	return out
}

func toolDesktopRun(ctx context.Context, d *Deps, raw json.RawMessage) ToolResult {
	drv, err := requireDesktop(d)
	if err != nil {
		return Fail(err.Error())
	}
	var in desktopRunArgs
	_ = json.Unmarshal(raw, &in)
	steps, err := prepareDesktopRunSteps(in)
	if err != nil {
		return Fail(err.Error())
	}
	// 用第一步解析授权应用（与单步 desktop_act 同一套）
	app, _, err := desktopActTarget(ctx, drv, &steps[0])
	if err != nil {
		return Fail(err.Error())
	}
	if err := ensureDesktopAccess(ctx, d, app, DesktopLevelAct, workbench.CapDesktopRun, in.Intent); err != nil {
		return Fail(err.Error())
	}
	summary := fmt.Sprintf("桌面宏 %d 步 · %s", len(steps), app.Name)
	if in.Intent != "" {
		summary = truncateRunes(in.Intent, intentTitleMaxRune)
	}
	preview := map[string]interface{}{
		"app":       app.Name,
		"stepCount": len(steps),
		"actions":   desktopRunActionsBrief(steps),
		"note":      "一次确认后按序执行；任一步失败即停",
	}
	if app.BundleID != "" {
		preview["bundleId"] = app.BundleID
	}
	if in.WindowID != "" {
		preview["windowId"] = in.WindowID
	}
	if in.Intent != "" {
		preview["intent"] = in.Intent
	}
	return Confirm(uuid.NewString(), summary, preview)
}

// DesktopRunConfirmed 宏确认通过（或询问关闭）后按序执行。
func DesktopRunConfirmed(ctx context.Context, d *Deps, argsJSON string) ToolResult {
	drv, err := requireDesktop(d)
	if err != nil {
		return Fail(err.Error())
	}
	var in desktopRunArgs
	_ = json.Unmarshal([]byte(argsJSON), &in)
	steps, err := prepareDesktopRunSteps(in)
	if err != nil {
		return Fail(err.Error())
	}
	app, _, err := desktopActTarget(ctx, drv, &steps[0])
	if err != nil {
		return Fail(err.Error())
	}
	if d.DesktopGrants == nil || !d.DesktopGrants.Allows(app.Key(), DesktopLevelAct) {
		return Fail("应用「" + app.Name + "」的操作授权已被撤销")
	}
	results := make([]map[string]interface{}, 0, len(steps))
	for i, st := range steps {
		st.Force = false
		stepApp, meta, err := desktopActTarget(ctx, drv, &st)
		if err != nil {
			return Fail(fmt.Sprintf("steps[%d] %s", i, err.Error()))
		}
		if stepApp.Key() != app.Key() {
			return Fail(fmt.Sprintf("steps[%d] 应用与顶层 app 不一致（宏内只允许同一应用）", i))
		}
		res := runDesktopAct(ctx, d, drv, st, stepApp, meta)
		entry := map[string]interface{}{
			"i":      i,
			"action": st.Action,
			"ok":     res.OK,
		}
		if st.Keys != "" {
			entry["keys"] = st.Keys
		}
		if !res.OK {
			entry["error"] = res.Error
			results = append(results, entry)
			payload, _ := json.Marshal(map[string]interface{}{
				"app": app.Name, "failed": i, "results": results,
			})
			return ToolResult{
				OK:    false,
				Error: fmt.Sprintf("桌面宏在 steps[%d]（%s）失败：%s", i, st.Action, res.Error),
				Data:  payload,
			}
		}
		results = append(results, entry)
		// 粘贴与回车之间留一点空档，避免 React 未吃到 paste
		if i+1 < len(steps) {
			time.Sleep(80 * time.Millisecond)
		}
	}
	return OKData(map[string]interface{}{
		"ok":        true,
		"app":       app.Name,
		"stepCount": len(steps),
		"actions":   desktopRunActionsBrief(steps),
		"results":   results,
		"note":      "宏已跑完；需要验收时再 desktop_screenshot",
	})
}
