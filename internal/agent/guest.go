package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"WWorkbench/internal/agent/agentchoice"
	"WWorkbench/internal/agentcap"
	"WWorkbench/internal/harness"
	"WWorkbench/internal/model"
	"WWorkbench/internal/turnctx"
	"WWorkbench/internal/workbenchtools"

	"github.com/google/uuid"
	"github.com/wcoreing/ningharness/guest"
	"github.com/wcoreing/ningharness/history"
	"github.com/wcoreing/ningharness/lifecycle"
	"github.com/wcoreing/ningharness/memory"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

const (
	maxAgentSteps        = 500
	maxChoiceJSONRetries = 3
	/** 同一轮连续进度轮询上限：超过则结束本轮，交给用户继续。 */
	maxProgressPolls = 3
)

// workbenchGuest：history + harness.Complete（框架流式）+ Gateway 工具。
type workbenchGuest struct {
	r        *Runner
	threadID string
	taskID   string
	ctxSnap  model.AgentContextDO
	cm       einomodel.ToolCallingChatModel
	waiting  bool
	mode     string
}

func (g *workbenchGuest) Run(ctx context.Context, in guest.Input) (string, error) {
	if g == nil || g.r == nil || g.r.harness == nil || g.cm == nil {
		return "", fmt.Errorf("guest: harness/model 未就绪")
	}
	_ = in
	root := g.r.harness.Root
	_ = history.EnsureSystem(root, g.threadID, g.r.systemPrompt(g.mode))

	perms := g.r.tools.Deps().EffectivePermissions()
	toolDefs := g.r.listToolDefs(perms, g.mode)
	toolInfos, err := toSchemaTools(toolDefs)
	if err != nil {
		return "", err
	}

	choiceJSONRetries := 0
	progressPolls := 0
	for step := 0; step < maxAgentSteps; step++ {
		if ctx.Err() != nil {
			g.r.emitTurnDone(g.threadID, ctx, ctx.Err())
			return "", ctx.Err()
		}
		all, err := history.Load(root, g.threadID)
		if err != nil {
			return "", err
		}
		var lastUser *history.Msg
		for i := len(all) - 1; i >= 0; i-- {
			if all[i].Role == "user" {
				cp := all[i]
				lastUser = &cp
				break
			}
		}
		folded, foldNote := compactHistoryForModel(all, g.r.threadSkillIDs(g.threadID))
		bounded := history.BuildForModel(folded, history.DefaultBudget(), true)
		sys := g.r.systemPrompt(g.mode)
		msgs := historyToSchema(g.r.harness.Root, sys, bounded, lastUser)
		if foldNote != "" {
			msgs = append(msgs, guest.UserMessage(foldNote, nil))
		}
		hadMedia := schemaHasUserMedia(msgs)
		out, err := g.r.harness.Complete(ctx, g.cm, msgs, toolInfos)
		if err != nil {
			return "", guest.RewriteGenerateError(err, hadMedia)
		}

		type plannedCall struct {
			id, name string
			args     json.RawMessage
		}
		planned := make([]plannedCall, 0, len(out.ToolCalls))
		var specs []history.ToolCallSpec
		for _, tc := range out.ToolCalls {
			name := tc.Function.Name
			if name == "" {
				continue
			}
			id := strings.TrimSpace(tc.ID)
			if id == "" {
				id = uuid.NewString()
			}
			args := "{}"
			if tc.Function.Arguments != "" {
				args = tc.Function.Arguments
			}
			planned = append(planned, plannedCall{id: id, name: name, args: json.RawMessage(args)})
			specs = append(specs, history.ToolCallSpec{
				ID: id, Name: name, Arguments: args,
			})
		}
		asstContent := out.Content

		if len(planned) == 0 {
			if retry, valErr := choiceJSONRetry(asstContent, choiceJSONRetries, maxChoiceJSONRetries); retry {
				choiceJSONRetries++
				_ = history.Append(root, g.threadID, history.Msg{
					Role: "assistant", Content: asstContent, TaskID: g.taskID,
				})
				_ = history.Append(root, g.threadID, history.Msg{
					Role: "user", Content: agentchoice.RetryUserMessage(valErr), TaskID: g.taskID,
				})
				continue
			}
			seq, _ := history.AppendSeq(root, g.threadID, history.Msg{
				Role: "assistant", Content: asstContent, TaskID: g.taskID,
			})
			if asstContent != "" {
				payload := map[string]interface{}{
					"threadId": g.threadID, "content": asstContent,
				}
				if seq > 0 {
					payload["seq"] = seq
				}
				if ids := g.r.threadSkillIDs(g.threadID); len(ids) > 0 {
					payload["skillIds"] = ids
				}
				g.r.emit("agent:assistant", payload)
			}
			g.r.emit("agent:done", map[string]interface{}{"threadId": g.threadID})
			return asstContent, nil
		}

		_ = history.Append(root, g.threadID, history.Msg{
			Role: "assistant", Content: asstContent,
			ToolCallsJSON: history.EncodeToolCalls(specs), TaskID: g.taskID,
		})

		var awaitingChoice []confirmAwaitItem

		for _, pc := range planned {
			callID, name := pc.id, pc.name
			args := pc.args
			if len(args) == 0 {
				args = json.RawMessage("{}")
			}
			if name == "get_workbench_context" {
				args = mergeWorkbenchContext(args, g.ctxSnap)
			}
			if name == "get_note" {
				args = mergeNoteID(args, g.ctxSnap)
			}
			_, _, _ = g.r.harness.PutToolCall(g.threadID, g.taskID, callID, name, string(args))
			g.r.emit("agent:tool_start", map[string]interface{}{
				"threadId": g.threadID, "tool": name, "args": string(args), "taskId": g.taskID, "callId": callID,
			})

			if perms != nil && !harness.IsMemoryTool(name) && !workbenchtools.IsToolEnabled(perms, name) {
				fail := workbenchtools.Fail("该能力已在 AI 权限设置中关闭: " + name)
				_ = g.appendToolResult(root, callID, name, fail, 0)
				appendToolErrorNote(ctx, name+": "+fail.Error)
				continue
			}
			if deny := toolDeniedByMode(g.mode, name); deny != "" {
				fail := workbenchtools.Fail(deny)
				_ = g.appendToolResult(root, callID, name, fail, 0)
				appendToolErrorNote(ctx, name+": "+fail.Error)
				continue
			}

			result := g.invokeTool(ctx, name, args, perms)
			// 写工具不再走侧栏确认：NeedsConfirm 时直接执行 Confirmed 路径。
			if result.NeedsConfirm {
				result = g.r.executeConfirmed(ctx, name, string(args))
			}
			if result.NeedsChoice {
				payload := result.Data
				if len(payload) == 0 {
					payload = args
				}
				_ = g.r.store.SaveAgentPendingFull(callID, g.threadID, g.taskID, name, string(payload), result.ConfirmSummary)
				awaitingChoice = append(awaitingChoice, confirmAwaitItem{
					callID: callID, name: name, summary: result.ConfirmSummary,
					preview: json.RawMessage(payload),
				})
				g.r.emit("agent:tool_end", map[string]interface{}{
					"threadId": g.threadID, "tool": name, "callId": callID,
					"status": StatusNeedChoice, "summary": result.ConfirmSummary,
				})
				continue
			}

			if isProgressPollTool(name) {
				progressPolls++
			} else {
				progressPolls = 0
			}
			if progressPolls >= maxProgressPolls {
				nudge := "【系统】已连续多次查看终端/进度。长任务请向用户汇报当前进度并结束本轮；请用户到终端面板看进度，完成后说「继续」或「查进度」。禁止本轮继续空转等待。"
				if result.OK {
					result.Data = appendJSONNote(result.Data, nudge)
				} else {
					result.Error = strings.TrimSpace(result.Error + "\n" + nudge)
				}
			}

			body, _ := json.Marshal(result)
			rid, _, _ := g.r.harness.PutToolResult(g.threadID, g.taskID, callID, name, string(body))
			st, summary := toolStatus(name, result)
			if rid > 0 {
				summary = fmt.Sprintf("%s · #%d", summary, rid)
			}
			preview := g.appendToolResult(root, callID, name, result, rid)
			if !result.OK && !result.NeedsConfirm && !result.NeedsChoice {
				note := name + ": " + strings.TrimSpace(result.Error)
				if note == name+": " {
					note = name + ": " + summary
				}
				appendToolErrorNote(ctx, note)
			}
			payload := map[string]interface{}{
				"threadId": g.threadID, "tool": name, "callId": callID,
				"status": st, "summary": summary, "result": result,
			}
			if rid > 0 {
				payload["resourceId"] = rid
			}
			if len(preview) > 0 {
				payload["images"] = previewImages(preview)
			}
			putFileDiff(payload, result)
			g.r.emit("agent:tool_end", payload)

			if progressPolls >= maxProgressPolls {
				if g.r.tools != nil {
					workbenchtools.NoteLatestWatchdog(g.r.tools.Deps(), "连续查看终端进度，本轮已停下")
				}
				msg := "长任务仍在进行中。看门狗已把任务标为受阻，本轮不再空等。请到任务板看原因；要继续请在板上点「继续」，或到终端看完再说。"
				seq, _ := history.AppendSeq(root, g.threadID, history.Msg{
					Role: "assistant", Content: msg, TaskID: g.taskID,
				})
				payload := map[string]interface{}{
					"threadId": g.threadID, "content": msg,
				}
				if seq > 0 {
					payload["seq"] = seq
				}
				g.r.emit("agent:assistant", payload)
				g.r.emit("agent:done", map[string]interface{}{"threadId": g.threadID})
				return msg, nil
			}
		}

		if len(awaitingChoice) > 0 {
			g.waiting = true
			if strings.TrimSpace(asstContent) != "" {
				g.r.emit("agent:assistant", map[string]interface{}{
					"threadId": g.threadID, "content": asstContent,
				})
			}
			pendings := make([]model.AgentPendingDO, 0, len(awaitingChoice))
			for _, a := range awaitingChoice {
				pendings = append(pendings, model.AgentPendingDO{
					ID: a.callID, ThreadID: g.threadID, ToolName: a.name,
					ArgsJSON: string(a.preview), Summary: a.summary,
				})
			}
			g.r.emitOfferChoices(g.threadID, pendings)
			if st := lifecycle.RunStateFrom(ctx); st != nil {
				st.Set("waiting_choice", true)
			}
			return "", nil
		}
	}
	return "", fmt.Errorf("已达到最大工具调用步数")
}

type confirmAwaitItem struct {
	callID, name, summary string
	preview               json.RawMessage
}

// invokeTool 注册表工具直接执行，全文进模前按同一条头尾折叠。
// 需要拍板的写操作仍走 AwaitConfirmAndExecute。记忆工具不在注册表，走 harness。
func (g *workbenchGuest) invokeTool(ctx context.Context, name string, args json.RawMessage, perms map[string]bool) workbenchtools.ToolResult {
	if g.r != nil && g.r.tools != nil && g.r.tools.Has(name) {
		res := g.r.tools.Invoke(ctx, name, args, perms)
		if res.NeedsConfirm {
			return workbenchtools.AwaitConfirmAndExecute(ctx, g.r.tools.Deps(), name, args, res)
		}
		return res
	}
	if g.r == nil || g.r.harness == nil {
		return workbenchtools.Fail("工具未就绪")
	}
	return g.r.harness.CallTool(ctx, name, args)
}

func (g *workbenchGuest) appendToolResult(root, callID, toolName string, result workbenchtools.ToolResult, rid int64) []model.AgentChatImageDO {
	content, preview := decorateToolMessage(root, g.threadID, g.taskID, toolName, result, rid)
	ids := ""
	if rid > 0 {
		ids = history.EncodeResourceIDs([]int64{rid})
	}
	_ = history.Append(root, g.threadID, history.Msg{
		Role: "tool", ToolCallID: callID, TaskID: g.taskID,
		Content: content, ResourceIDsJSON: ids,
	})
	return preview
}

func appendToolErrorNote(ctx context.Context, note string) {
	note = strings.TrimSpace(note)
	if note == "" {
		return
	}
	st := lifecycle.RunStateFrom(ctx)
	if st == nil {
		return
	}
	errs := memory.ToolErrorsFromValues(st.Values)
	for _, e := range errs {
		if e == note {
			return
		}
	}
	errs = append(errs, note)
	st.Set(memory.ToolErrorsValueKey, errs)
}

func mergeWorkbenchContext(args json.RawMessage, snap model.AgentContextDO) json.RawMessage {
	var merged map[string]interface{}
	_ = json.Unmarshal(args, &merged)
	if merged == nil {
		merged = map[string]interface{}{}
	}
	turnctx.ApplySnapshot(merged, snap)
	out, _ := json.Marshal(merged)
	return out
}

func mergeNoteID(args json.RawMessage, snap model.AgentContextDO) json.RawMessage {
	var merged map[string]interface{}
	_ = json.Unmarshal(args, &merged)
	if merged == nil {
		merged = map[string]interface{}{}
	}
	cur, _ := merged["noteId"].(string)
	if strings.TrimSpace(cur) == "" && strings.TrimSpace(snap.NoteID) != "" {
		merged["noteId"] = snap.NoteID
	}
	out, _ := json.Marshal(merged)
	return out
}

func isProgressPollTool(name string) bool {
	return name == "get_shell_output"
}

func appendJSONNote(data json.RawMessage, note string) json.RawMessage {
	note = strings.TrimSpace(note)
	if note == "" {
		return data
	}
	var obj map[string]interface{}
	if len(data) > 0 && json.Unmarshal(data, &obj) == nil && obj != nil {
		obj["_agentHint"] = note
		out, err := json.Marshal(obj)
		if err == nil {
			return out
		}
	}
	wrapped := map[string]interface{}{
		"result":     json.RawMessage(data),
		"_agentHint": note,
	}
	out, _ := json.Marshal(wrapped)
	return out
}

func toSchemaTools(defs []workbenchtools.ToolDef) ([]*schema.ToolInfo, error) {
	out := make([]*schema.ToolInfo, 0, len(defs))
	for _, d := range defs {
		ti, err := guest.ToolInfoFromJSONSchema(d.Name, d.Description, d.Parameters)
		if err != nil {
			return nil, err
		}
		out = append(out, ti)
	}
	return out, nil
}

// wireUserPromptFirst 进模 user：原话 → 快照。与 ningharness.WireUser（快照在前）相反，专治短回复被前馈盖住。
func wireUserPromptFirst(m history.Msg) string {
	prompt := strings.TrimSpace(m.Content)
	ff := strings.TrimSpace(m.Feedforward)
	if ff == "" {
		return history.WireUser(m)
	}
	var b strings.Builder
	if prompt != "" {
		b.WriteString(prompt)
		b.WriteString("\n\n")
	}
	b.WriteString(history.SnapshotStartMarker)
	b.WriteByte('\n')
	b.WriteString(ff)
	b.WriteByte('\n')
	b.WriteString(history.SnapshotEndMarker)
	return b.String()
}

func historyToSchema(root, system string, bounded []history.Msg, lastUser *history.Msg) []*schema.Message {
	out := []*schema.Message{schema.SystemMessage(system)}
	lastSeq := -1
	if lastUser != nil {
		lastSeq = lastUser.Seq
	}
	for _, m := range bounded {
		switch m.Role {
		case "user":
			text, refs := history.SplitImageRefs(m.Content)
			if lastUser != nil && m.Seq == lastSeq {
				cp := *lastUser
				cp.Content = text
				// 用户原话在前、界面快照在后：避免「工作台现状」淹没短回复，且不暗示「本轮清空历史」
				text = wireUserPromptFirst(cp)
			}
			out = append(out, guest.UserMessage(text, loadUserImages(root, refs)))
		case "assistant":
			var tcs []schema.ToolCall
			if m.ToolCallsJSON != "" {
				var specs []history.ToolCallSpec
				if json.Unmarshal([]byte(m.ToolCallsJSON), &specs) == nil {
					for _, sp := range specs {
						tcs = append(tcs, schema.ToolCall{
							ID:   sp.ID,
							Type: "function",
							Function: schema.FunctionCall{
								Name:      sp.Name,
								Arguments: sp.Arguments,
							},
						})
					}
				}
			}
			msg := schema.AssistantMessage(m.Content, tcs)
			out = append(out, msg)
		case "tool":
			wired := history.WireTool(m)
			text, refs := history.SplitImageRefs(wired)
			if len(refs) > maxToolShotPerMsg {
				refs = refs[len(refs)-maxToolShotPerMsg:]
			}
			// DeepSeek 视觉：图片放在 tool 消息的 content 数组里（image_url data URL），不要另起一条 user。
			out = append(out, toolMessage(text, m.ToolCallID, loadUserImages(root, refs)))
		}
	}
	return out
}

// toolMessage 工具结果。有图时 content 为 text + image_url（data URL），detail=high 保留原图。
func toolMessage(text, toolCallID string, images []guest.UserImage) *schema.Message {
	text = strings.TrimSpace(text)
	parts := make([]schema.MessageInputPart, 0, len(images)+1)
	if text != "" {
		parts = append(parts, schema.MessageInputPart{
			Type: schema.ChatMessagePartTypeText,
			Text: text,
		})
	}
	for _, img := range images {
		mime := strings.TrimSpace(img.MIME)
		data := strings.TrimSpace(img.Data)
		if mime == "" || data == "" {
			continue
		}
		m, d := mime, data
		parts = append(parts, schema.MessageInputPart{
			Type: schema.ChatMessagePartTypeImageURL,
			Image: &schema.MessageInputImage{
				MessagePartCommon: schema.MessagePartCommon{
					Base64Data: &d,
					MIMEType:   m,
				},
				Detail: schema.ImageURLDetailHigh,
			},
		})
	}
	for _, p := range parts {
		if p.Type == schema.ChatMessagePartTypeImageURL {
			return &schema.Message{
				Role:                  schema.Tool,
				ToolCallID:            toolCallID,
				UserInputMultiContent: parts,
			}
		}
	}
	return schema.ToolMessage(text, toolCallID)
}

func toolDeniedByMode(mode, name string) string {
	switch NormalizeChatMode(mode) {
	case ChatModeAsk:
		return "Ask 模式不能调用工具。请切到 Agent 执行，或 Plan 先出方案。"
	case ChatModePlan:
		if agentcap.RiskOf(name) != agentcap.RiskRead {
			return "Plan 模式只能只读探查。请把计划交给用户，或切到 Agent。"
		}
	}
	return ""
}

func schemaHasUserMedia(msgs []*schema.Message) bool {
	for _, m := range msgs {
		if m != nil && len(m.UserInputMultiContent) > 0 {
			return true
		}
	}
	return false
}

var _ guest.Guest = (*workbenchGuest)(nil)
