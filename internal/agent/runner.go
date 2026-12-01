package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"WWorkbench/internal/agentcap"
	"WWorkbench/internal/brain"
	"WWorkbench/internal/contextfold"
	"WWorkbench/internal/harness"
	"WWorkbench/internal/model"
	"WWorkbench/internal/notebook"
	"WWorkbench/internal/store"
	"WWorkbench/internal/turnctx"
	"WWorkbench/internal/workbench"
	"WWorkbench/internal/workbenchtools"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/wcoreing/ningharness/history"
	nhskill "github.com/wcoreing/ningharness/skill"
)

// Emitter 向前端推送 Agent 事件。
type Emitter func(event string, payload map[string]interface{})

// threadState 进程内会话缓存。
type threadState struct {
	mu            sync.Mutex
	id            string
	title         string
	context       model.AgentContextDO
	taskID        string
	pendingImages []model.AgentChatImageDO
	mode          string
	skillIDs      []string
}

// Runner Agent Host 薄封装：编排交给 ningharness Lifecycle，思考交给 WorkbenchGuest（流式）。
type Runner struct {
	store    *store.Store
	notebook *notebook.Service
	tools    *workbenchtools.Registry
	harness  *harness.Host
	threads  map[string]*threadState
	mu       sync.Mutex
	emit     Emitter
	appCtx   context.Context
	runs     map[string]context.CancelFunc
	runsMu   sync.Mutex

	brainMu     sync.Mutex
	cursorBrain *brain.CursorBrain
	surface     *brain.ToolSurface
}

// cursorHistTool Cursor 回调缓冲：先跑工具，再按 assistant(tool_calls)+tool 落盘。
type cursorHistTool struct {
	ID, Name, Args string
	Result         workbenchtools.ToolResult
	RID            int64
}

// NewRunner 创建 Runner。
func NewRunner(st *store.Store, reg *workbenchtools.Registry, h *harness.Host, appCtx context.Context, emit Emitter) *Runner {
	return &Runner{
		store:   st,
		tools:   reg,
		harness: h,
		threads: map[string]*threadState{},
		emit:    emit,
		appCtx:  appCtx,
		runs:    map[string]context.CancelFunc{},
	}
}

// SetNotebook 注入磁盘笔记本（记忆前馈读盘）。
func (r *Runner) SetNotebook(nb *notebook.Service) {
	if r != nil {
		r.notebook = nb
	}
}

// Close 释放外置大脑等资源。
func (r *Runner) Close() {
	r.closeExternalBrains()
}

// Stop 停止指定线程正在进行的生成。
func (r *Runner) Stop(threadID string) bool {
	if threadID == "" {
		return false
	}
	// 尽力取消外置大脑 active run，避免下次 already has active run
	go func() {
		apiKey := r.store.AgentAPIKey()
		if apiKey == "" {
			return
		}
		dataDir, err := store.DataDir()
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = r.ensureCursorBrain(dataDir, apiKey).Abort(ctx, threadID)
	}()
	r.runsMu.Lock()
	cancel, ok := r.runs[threadID]
	r.runsMu.Unlock()
	if !ok {
		return false
	}
	cancel()
	return true
}

// InvalidateThread 丢弃进程内会话缓存。
func (r *Runner) InvalidateThread(threadID string) {
	r.mu.Lock()
	delete(r.threads, threadID)
	r.mu.Unlock()
}

// preparedChat 一次对话轮次的公共准备结果。
type preparedChat struct {
	threadID  string
	prompt    string
	ff        string
	skillIDs  []string
	uiContent string
	ctxSnap   model.AgentContextDO
	images    []model.AgentChatImageDO
	th        *threadState
}

// prepareChat 校验并准备会话；resolveLeading 为 true 时解析消息开头 /skill。
func (r *Runner) prepareChat(req model.AgentChatRequestDO, resolveLeading bool) (preparedChat, error) {
	if r.harness == nil {
		return preparedChat{}, fmt.Errorf("ningharness 未就绪，请重启应用")
	}
	msg := strings.TrimSpace(req.Message)
	images, err := normalizeChatImages(req.Images)
	if err != nil {
		return preparedChat{}, err
	}
	if msg == "" && len(images) == 0 {
		return preparedChat{}, fmt.Errorf("消息不能为空")
	}
	settings := r.store.GetAgentSettings()
	if !settings.HasAPIKey {
		return preparedChat{}, fmt.Errorf("请先在 AI 设置中填写 API Key 并保存")
	}
	if strings.TrimSpace(settings.Model) == "" {
		return preparedChat{}, fmt.Errorf("请先在 AI 设置中填写模型名称")
	}

	skillIDs := trimSkillIDs(req.SkillIDs)
	if resolveLeading && len(skillIDs) == 0 {
		list := notebookSkillInfos(r.notebook)
		if harnessList, err := nhskill.ListEnabled(r.harness.Root); err == nil {
			list = append(list, harnessList...)
		}
		if len(list) > 0 {
			rest, ids := nhskill.ResolveLeadingCommand(msg, list)
			if len(ids) > 0 {
				skillIDs = ids
				msg = rest
			}
		}
	}

	threadID := strings.TrimSpace(req.ThreadID)
	if threadID == "" {
		threadID = uuid.NewString()
	}
	th := r.getOrCreateThread(threadID, req.Context, firstLineTitle(msg, len(images) > 0))
	th.mu.Lock()
	th.pendingImages = images
	th.mode = NormalizeChatMode(req.Mode)
	if th.mode == "" {
		th.mode = ChatModeAgent
	}
	if len(skillIDs) > 0 {
		th.skillIDs = append([]string(nil), skillIDs...)
	} else if len(th.skillIDs) > 0 {
		skillIDs = append([]string(nil), th.skillIDs...)
	}
	th.mu.Unlock()

	ctxSnap := turnctx.AttachSSHEndpoints(req.Context, sshEndpointLookup(r.store))
	ctxSnap = turnctx.AttachPluginPack(ctxSnap, pluginPackLookup(r))
	ff := turnctx.Gather(ctxSnap, msg)
	if memFF := r.memoryFeedforward(ctxSnap); memFF != "" {
		ff = ff + memFF
	}
	if len(skillIDs) > 0 {
		ff = AppendSkillIDsFeedforward(ff, skillIDs)
		_ = r.harness.SetSessionSkillIDs(threadID, skillIDs)
	}
	_ = r.harness.SetBindings(threadID, ctxSnap.Mentions, turnctx.FocusRefFromContext(ctxSnap))

	uiContent := strings.TrimSpace(req.Message)
	if uiContent == "" {
		uiContent = msg
	}
	if uiContent == "" && len(images) > 0 {
		uiContent = imageOnlyPrompt
	}
	prompt := msg
	if prompt == "" {
		prompt = imageOnlyPrompt
	}
	return preparedChat{
		threadID: threadID, prompt: prompt, ff: ff, skillIDs: skillIDs,
		uiContent: uiContent, ctxSnap: ctxSnap, images: images, th: th,
	}, nil
}

func (r *Runner) emitAgentUser(p preparedChat) {
	payload := map[string]interface{}{
		"threadId": p.threadID, "content": p.uiContent, "mentions": p.ctxSnap.Mentions,
	}
	if len(p.images) > 0 {
		payload["images"] = previewImages(p.images)
	}
	if len(p.skillIDs) > 0 {
		payload["skillIds"] = p.skillIDs
	}
	r.emit("agent:user", payload)
}

// Chat 处理用户消息（Lifecycle 异步；Guest 内 Provider 流式）。
func (r *Runner) Chat(req model.AgentChatRequestDO) (string, error) {
	p, err := r.prepareChat(req, true)
	if err != nil {
		return "", err
	}
	r.emitAgentUser(p)
	go r.runTurn(p.th.id, p.prompt, p.ff, false, p.skillIDs)
	return p.threadID, nil
}

// Confirm 用户批准/拒绝待确认操作；同 task 一批全部处理后再续跑。
// 同 task 上的 offer_choices 不会一并批准，确认后再弹出选项。
func (r *Runner) Confirm(pendingID string, approved bool) error {
	if r.harness == nil {
		return fmt.Errorf("ningharness 未就绪")
	}
	seed, err := r.store.GetAgentPending(pendingID)
	if err != nil {
		return err
	}
	if seed.ToolName == workbench.CapOfferChoices {
		return fmt.Errorf("该项为选项确认，请使用 Choose")
	}
	th := r.ensureThread(seed.ThreadID)
	if th == nil {
		return fmt.Errorf("对话线程不存在")
	}
	taskID := r.store.GetAgentPendingTaskID(pendingID)
	batch, err := r.store.ListAgentPendingSameTask(seed.ThreadID, taskID, pendingID)
	if err != nil {
		return err
	}
	if len(batch) == 0 {
		batch = []model.AgentPendingDO{*seed}
	}
	batch = filterConfirmPendings(batch)
	if len(batch) == 0 {
		return fmt.Errorf("没有待确认操作")
	}
	for _, p := range batch {
		_ = r.store.DeleteAgentPending(p.ID)
	}
	root := r.harness.Root
	for _, p := range batch {
		if !approved {
			summary := "用户已拒绝"
			denied := workbenchtools.Fail(summary)
			body, _ := json.Marshal(denied)
			rid, _, _ := r.harness.PutToolResult(p.ThreadID, taskID, p.ID, p.ToolName, string(body))
			ids := history.EncodeResourceIDs([]int64{rid})
			_ = history.Append(root, p.ThreadID, history.Msg{
				Role: "tool", ToolCallID: p.ID, TaskID: taskID,
				Content: formatToolMessage(denied, rid), ResourceIDsJSON: ids,
			})
			r.emit("agent:tool_end", map[string]interface{}{
				"threadId": p.ThreadID, "tool": p.ToolName, "callId": p.ID,
				"status": StatusDenied, "summary": summary, "result": denied,
			})
			continue
		}
		result := r.executeConfirmed(workbenchtools.WithCaller(r.appCtx, workbenchtools.CallerAgent(p.ThreadID)), p.ToolName, p.ArgsJSON)
		st, summary := toolStatus(p.ToolName, result)
		body, _ := json.Marshal(result)
		rid, _, _ := r.harness.PutToolResult(p.ThreadID, taskID, p.ID, p.ToolName, string(body))
		if rid > 0 {
			summary = fmt.Sprintf("%s · #%d", summary, rid)
		}
		content, preview := decorateToolMessage(root, p.ThreadID, taskID, p.ToolName, result, rid)
		_ = history.Append(root, p.ThreadID, history.Msg{
			Role: "tool", ToolCallID: p.ID, TaskID: taskID,
			Content:         content,
			ResourceIDsJSON: history.EncodeResourceIDs([]int64{rid}),
		})
		end := map[string]interface{}{
			"threadId": p.ThreadID, "tool": p.ToolName, "callId": p.ID,
			"status": st, "summary": summary, "result": result,
		}
		if rid > 0 {
			end["resourceId"] = rid
		}
		if len(preview) > 0 {
			end["images"] = previewImages(preview)
		}
		putFileDiff(end, result)
		r.emit("agent:tool_end", end)
	}
	if r.emitOfferChoicesIfPending(seed.ThreadID, taskID) {
		return nil
	}
	go r.runTurn(seed.ThreadID, "", "", true, nil)
	return nil
}

// ChoiceAnswer 用户对 offer_choices 的一次作答。
type ChoiceAnswer struct {
	PendingID string
	Keys      []string
	Text      string
}

// SetThreadMode 同步侧栏模式到后端线程（续跑/工具过滤以这里为准，不只看前端下拉框）。
func (r *Runner) SetThreadMode(threadID, mode string) error {
	threadID = strings.TrimSpace(threadID)
	if threadID == "" {
		return fmt.Errorf("threadId 不能为空")
	}
	th := r.ensureThread(threadID)
	if th == nil {
		return fmt.Errorf("对话线程不存在")
	}
	th.mu.Lock()
	th.mode = NormalizeChatMode(mode)
	th.mu.Unlock()
	return nil
}

// choiceRequestsAgent 点选是否要求切到 Agent（写源码/构建）。
func choiceRequestsAgent(answers []ChoiceAnswer) bool {
	switchKeys := map[string]struct{}{
		"go_agent": {}, "switch_agent": {}, "agent": {}, "granttools": {},
	}
	for _, a := range answers {
		for _, k := range a.Keys {
			if _, ok := switchKeys[strings.ToLower(strings.TrimSpace(k))]; ok {
				return true
			}
		}
	}
	return false
}

// Choose 写入 offer_choices 工具结果并续跑（同 task 一批选项需一次答完）。
func (r *Runner) Choose(answers []ChoiceAnswer) error {
	if r.harness == nil {
		return fmt.Errorf("ningharness 未就绪")
	}
	if len(answers) == 0 {
		return fmt.Errorf("答案不能为空")
	}
	seedID := strings.TrimSpace(answers[0].PendingID)
	if seedID == "" {
		return fmt.Errorf("pendingId 不能为空")
	}
	seed, err := r.store.GetAgentPending(seedID)
	if err != nil {
		return err
	}
	if seed.ToolName != workbench.CapOfferChoices {
		return fmt.Errorf("该项不是选项确认")
	}
	th := r.ensureThread(seed.ThreadID)
	if th == nil {
		return fmt.Errorf("对话线程不存在")
	}
	// 侧栏已切 Agent / 点了 go_agent 时，续跑必须带上写工具，不能继续用 Plan 的只读集。
	if choiceRequestsAgent(answers) {
		th.mu.Lock()
		th.mode = ChatModeAgent
		th.mu.Unlock()
	}
	taskID := r.store.GetAgentPendingTaskID(seedID)
	batch, err := r.store.ListAgentPendingSameTask(seed.ThreadID, taskID, seedID)
	if err != nil {
		return err
	}
	batch = filterChoicePendings(batch)
	if len(batch) == 0 {
		batch = []model.AgentPendingDO{*seed}
	}
	byID := make(map[string]ChoiceAnswer, len(answers))
	for _, a := range answers {
		id := strings.TrimSpace(a.PendingID)
		if id == "" {
			continue
		}
		byID[id] = a
	}
	for _, p := range batch {
		if _, ok := byID[p.ID]; !ok {
			return fmt.Errorf("请完成全部选项后再提交")
		}
	}
	root := r.harness.Root
	prepared := make([]workbenchtools.ToolResult, len(batch))
	for i, p := range batch {
		a := byID[p.ID]
		result, err := workbenchtools.ChoiceResultFromPending(p.ArgsJSON, a.Keys, a.Text)
		if err != nil {
			return err
		}
		if !result.OK {
			return fmt.Errorf("%s", result.Error)
		}
		prepared[i] = result
	}
	for i, p := range batch {
		result := prepared[i]
		_ = r.store.DeleteAgentPending(p.ID)
		st, summary := toolStatus(p.ToolName, result)
		body, _ := json.Marshal(result)
		rid, _, _ := r.harness.PutToolResult(p.ThreadID, taskID, p.ID, p.ToolName, string(body))
		if rid > 0 {
			summary = fmt.Sprintf("%s · #%d", summary, rid)
		}
		content, preview := decorateToolMessage(root, p.ThreadID, taskID, p.ToolName, result, rid)
		_ = history.Append(root, p.ThreadID, history.Msg{
			Role: "tool", ToolCallID: p.ID, TaskID: taskID,
			Content:         content,
			ResourceIDsJSON: history.EncodeResourceIDs([]int64{rid}),
		})
		end := map[string]interface{}{
			"threadId": p.ThreadID, "tool": p.ToolName, "callId": p.ID,
			"status": st, "summary": summary, "result": result,
		}
		if rid > 0 {
			end["resourceId"] = rid
		}
		if len(preview) > 0 {
			end["images"] = previewImages(preview)
		}
		putFileDiff(end, result)
		r.emit("agent:tool_end", end)
	}
	go r.runTurn(seed.ThreadID, "", "", true, nil)
	return nil
}

func filterConfirmPendings(batch []model.AgentPendingDO) []model.AgentPendingDO {
	out := make([]model.AgentPendingDO, 0, len(batch))
	for _, p := range batch {
		if p.ToolName == workbench.CapOfferChoices {
			continue
		}
		out = append(out, p)
	}
	return out
}

func filterChoicePendings(batch []model.AgentPendingDO) []model.AgentPendingDO {
	out := make([]model.AgentPendingDO, 0, len(batch))
	for _, p := range batch {
		if p.ToolName == workbench.CapOfferChoices {
			out = append(out, p)
		}
	}
	return out
}

func (r *Runner) emitOfferChoicesIfPending(threadID, taskID string) bool {
	batch, err := r.store.ListAgentPendingSameTask(threadID, taskID, "")
	if err != nil || len(batch) == 0 {
		// task 空时 List 可能只靠 seed；再扫 thread
		all, err2 := r.store.ListAgentPendingByThread(threadID)
		if err2 != nil {
			return false
		}
		batch = filterChoicePendings(all)
	} else {
		batch = filterChoicePendings(batch)
	}
	if len(batch) == 0 {
		return false
	}
	r.emitOfferChoices(threadID, batch)
	return true
}

func (r *Runner) emitOfferChoices(threadID string, batch []model.AgentPendingDO) {
	items := make([]map[string]interface{}, 0, len(batch))
	for i, p := range batch {
		var payload workbenchtools.OfferChoicesPayload
		_ = json.Unmarshal([]byte(p.ArgsJSON), &payload)
		if payload.Prompt == "" {
			payload.Prompt = p.Summary
		}
		if payload.Mode == "" {
			payload.Mode = "single"
		}
		items = append(items, map[string]interface{}{
			"pendingId":   p.ID,
			"n":           i + 1,
			"prompt":      payload.Prompt,
			"mode":        payload.Mode,
			"options":     payload.Options,
			"placeholder": payload.Placeholder,
			"summary":     p.Summary,
		})
	}
	first := batch[0]
	r.emit("agent:offer_choices", map[string]interface{}{
		"threadId":  threadID,
		"pendingId": first.ID,
		"summary":   first.Summary,
		"items":     items,
	})
	r.emit("agent:done", map[string]interface{}{"threadId": threadID, "waitingChoice": true})
}

func (r *Runner) executeConfirmed(ctx context.Context, toolName, argsJSON string) workbenchtools.ToolResult {
	if ctx == nil {
		ctx = r.appCtx
	}
	res := workbenchtools.ExecuteConfirmed(ctx, r.tools.Deps(), toolName, argsJSON)
	if res.Error != "" && strings.HasPrefix(res.Error, "未知待确认工具:") && r.harness != nil {
		res = r.harness.CallTool(ctx, toolName, json.RawMessage(argsJSON))
	}
	return workbenchtools.AttachTeachEnvelope(ctx, toolName, json.RawMessage(argsJSON), res)
}

// TestConnection 测试 LLM / Cursor Bridge 连接。
func (r *Runner) TestConnection() (string, error) {
	if r.harness == nil {
		return "", fmt.Errorf("harness 未就绪")
	}
	settings := r.store.GetAgentSettings()
	if !settings.HasAPIKey {
		return "", fmt.Errorf("请先保存 API Key")
	}
	ctx, cancel := context.WithTimeout(r.appCtx, 90*time.Second)
	defer cancel()
	if settings.Provider == store.AgentProviderCursor {
		return r.TestCursorConnection(ctx)
	}
	cm, err := r.harness.NewChatModel(ctx, settings.Provider, r.store.AgentAPIKey(), settings.APIBase, settings.Model)
	if err != nil {
		return "", err
	}
	out, err := r.harness.Complete(ctx, cm, []*schema.Message{
		schema.UserMessage("回复 OK 两个字母即可"),
	}, nil)
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(out.Content)
	if text == "" {
		return "连接成功（模型未返回文本）", nil
	}
	return "连接成功: " + text, nil
}

// ListMessages 列出线程消息（UI；SSOT=ningharness history）。
// assistant 正文一律展示；同条上的 tool_calls 附在 Tools 供前端折叠（Cursor / AgentDesk 风）。
func (r *Runner) ListMessages(threadID string) []model.AgentMessageDO {
	if r.harness == nil {
		return nil
	}
	msgs, err := history.Load(r.harness.Root, threadID)
	if err != nil {
		return nil
	}
	out := make([]model.AgentMessageDO, 0, len(msgs))
	for i, m := range msgs {
		if !history.IsUIRole(m) {
			continue
		}
		content := history.ContentForUI(m.Content)
		content, images := messageImagesFromContent(r.harness.Root, content)
		if m.Role == "user" && (content == "" || content == "(context)") && len(images) == 0 {
			continue
		}
		item := model.AgentMessageDO{
			Role: m.Role, Content: content, Seq: m.Seq,
		}
		if m.Role == "user" {
			if ids := ParseSkillIDsFeedforward(m.Feedforward); len(ids) > 0 {
				item.SkillIDs = ids
			}
		}
		if m.Role == "assistant" {
			item.Tools = toolsForAssistant(r.harness.Root, msgs, i)
		}
		if len(images) > 0 {
			item.Images = images
		}
		out = append(out, item)
	}
	return out
}

// toolsForAssistant 解析 assistant.tool_calls，并配上紧随其后的 tool 结果。
func toolsForAssistant(root string, msgs []history.Msg, asstIdx int) []model.AgentMessageToolDO {
	raw := strings.TrimSpace(msgs[asstIdx].ToolCallsJSON)
	if raw == "" {
		return nil
	}
	var specs []history.ToolCallSpec
	if err := json.Unmarshal([]byte(raw), &specs); err != nil || len(specs) == 0 {
		return nil
	}
	results := map[string]history.Msg{}
	for j := asstIdx + 1; j < len(msgs); j++ {
		if strings.TrimSpace(msgs[j].Role) != "tool" {
			break
		}
		id := strings.TrimSpace(msgs[j].ToolCallID)
		if id == "" {
			continue
		}
		results[id] = msgs[j]
	}
	out := make([]model.AgentMessageToolDO, 0, len(specs))
	for _, sp := range specs {
		name := strings.TrimSpace(sp.Name)
		if name == "" {
			continue
		}
		id := strings.TrimSpace(sp.ID)
		t := model.AgentMessageToolDO{
			ID:   id,
			Name: name,
			Args: trimToolPreview(sp.Arguments, 120),
		}
		if id != "" {
			if res, ok := results[id]; ok {
				st, sum := toolStatusFromHistoryContent(name, res.Content)
				t.Status = st
				t.Summary = trimToolPreview(sum, 160)
				if imgs := imagesFromToolContent(root, res.Content); len(imgs) > 0 {
					t.Images = imgs
				}
				t.FileDiff = fileDiffFromHistoryContent(res.Content)
			} else {
				t.Status = ""
			}
		}
		out = append(out, t)
	}
	return out
}

func trimToolPreview(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max]) + "…"
}

func toolStatusFromHistoryContent(toolName, content string) (status, summary string) {
	content = strings.TrimSpace(content)
	content, _ = history.SplitImageRefs(content)
	summary = content
	if content == "" {
		return StatusOK, toolName
	}
	// formatToolMessage 可能追加 「〔resource#N〕」，先剥掉再解析
	if i := strings.Index(content, "\n〔resource#"); i >= 0 {
		content = strings.TrimSpace(content[:i])
	} else if i := strings.Index(content, "〔resource#"); i >= 0 {
		content = strings.TrimSpace(content[:i])
	}
	var tr workbenchtools.ToolResult
	if json.Unmarshal([]byte(content), &tr) == nil && looksLikeToolResultJSON(content) {
		if tr.NeedsConfirm {
			return StatusNeedConfirm, firstNonEmpty(tr.ConfirmSummary, toolName+" 待确认")
		}
		if tr.NeedsChoice {
			return StatusNeedChoice, firstNonEmpty(tr.ConfirmSummary, toolName+" 待选择")
		}
		if !tr.OK {
			return StatusError, firstNonEmpty(tr.Error, toolName+" 失败")
		}
		if strings.Contains(content, "用户已拒绝") {
			return StatusDenied, "用户已拒绝"
		}
		return StatusOK, firstNonEmpty(tr.ConfirmSummary, toolName)
	}
	if strings.Contains(content, "用户已拒绝") {
		return StatusDenied, "用户已拒绝"
	}
	// 禁止用正文里是否出现 "error"/"失败" 猜状态（技能描述里很常见，会误标 list_skills 失败）
	return StatusOK, trimToolPreview(summary, 120)
}

// looksLikeToolResultJSON 区分 ToolResult 与偶然能 Unmarshal 进空结构的 JSON（如 "{}"）。
func looksLikeToolResultJSON(content string) bool {
	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, "{") {
		return false
	}
	return strings.Contains(content, `"ok"`) ||
		strings.Contains(content, `"needsConfirm"`) ||
		strings.Contains(content, `"needsChoice"`) ||
		strings.Contains(content, `"error"`)
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func (r *Runner) threadSkillIDs(threadID string) []string {
	th := r.getThread(threadID)
	if th == nil {
		return nil
	}
	th.mu.Lock()
	defer th.mu.Unlock()
	if len(th.skillIDs) == 0 {
		return nil
	}
	return append([]string(nil), th.skillIDs...)
}

func (r *Runner) runTurn(threadID, prompt, feedforward string, skipUser bool, skillIDs []string) {
	defer func() {
		if rec := recover(); rec != nil {
			r.emit("agent:done", map[string]interface{}{
				"threadId": threadID, "error": fmt.Sprintf("AI 内部错误: %v", rec),
			})
		}
	}()
	th := r.ensureThread(threadID)
	if th == nil || r.harness == nil {
		r.emit("agent:done", map[string]interface{}{"threadId": threadID, "error": "会话或 harness 不可用"})
		return
	}
	settings := r.store.GetAgentSettings()
	// DeepSeek 等也常多步工具；旧 180s 会被两条 60s SQL 顶穿并误报「已停止」。
	ctx, cancel := context.WithTimeout(r.appCtx, 12*time.Minute)
	ctx = workbenchtools.WithCaller(ctx, workbenchtools.CallerAgent(threadID))
	// 内置 Agent 已有系统提示，视为已读规则（按 thread 隔离 ack）
	workbenchtools.MarkAgentRulesAck(ctx)
	r.runsMu.Lock()
	if old, ok := r.runs[threadID]; ok {
		old()
	}
	r.runs[threadID] = cancel
	r.runsMu.Unlock()
	defer func() {
		r.runsMu.Lock()
		delete(r.runs, threadID)
		r.runsMu.Unlock()
		cancel()
	}()

	if len(skillIDs) == 0 {
		if th := r.getThread(threadID); th != nil {
			th.mu.Lock()
			if len(th.skillIDs) > 0 {
				skillIDs = append([]string(nil), th.skillIDs...)
			}
			th.mu.Unlock()
		}
	} else if th := r.getThread(threadID); th != nil {
		th.mu.Lock()
		th.skillIDs = trimSkillIDs(skillIDs)
		th.mu.Unlock()
	}
	r.bindSkillAssets(ctx, skillIDs)
	defer workbenchtools.SetCallerSkillAssets(ctx, "")

	taskID := fmt.Sprintf("chat:%d", time.Now().UnixMilli())
	th.mu.Lock()
	th.taskID = taskID
	ctxSnap := th.context
	pending := th.pendingImages
	th.pendingImages = nil
	mode := NormalizeChatMode(th.mode)
	th.mu.Unlock()

	if settings.Provider == store.AgentProviderCursor {
		r.runExternalBrainTurn(ctx, brain.KindCursor, threadID, prompt, feedforward, skipUser, mode)
		return
	}

	cm, err := r.harness.NewChatModel(r.appCtx, settings.Provider, r.store.AgentAPIKey(), settings.APIBase, settings.Model)
	if err != nil {
		r.emit("agent:done", map[string]interface{}{"threadId": threadID, "error": err.Error()})
		return
	}

	if !skipUser && len(pending) > 0 && r.harness.Root != "" {
		refs, putErr := putUserImages(r.harness.Root, threadID, taskID, pending)
		if putErr != nil {
			r.emit("agent:done", map[string]interface{}{"threadId": threadID, "error": putErr.Error()})
			return
		}
		prompt = history.EncodeImageHead(refs) + prompt
	}

	g := &workbenchGuest{
		r: r, threadID: threadID, taskID: taskID,
		ctxSnap: ctxSnap, cm: cm, mode: mode,
	}
	r.harness.RT.SetGuest(g)

	_, err = r.harness.RunTurn(ctx, harness.TurnInput{
		SessionKey:     threadID,
		Prompt:         prompt,
		Feedforward:    feedforward,
		SkipUserAppend: skipUser,
		TaskID:         taskID,
		SkillIDs:       trimSkillIDs(skillIDs),
		OnDelta: func(delta string) {
			if delta == "" {
				return
			}
			r.emit("agent:assistant_delta", map[string]interface{}{
				"threadId": threadID, "delta": delta,
			})
		},
	})
	if err != nil {
		if g.waiting {
			return
		}
		r.emitTurnDone(threadID, ctx, err)
		return
	}
	r.recordTurnThought(threadID)
}

// recordTurnThought 有进行中任务时，把本轮助手推理摘要写入任务账本（kind=thought）。
func (r *Runner) recordTurnThought(threadID string) {
	ctx := workbenchtools.WithCaller(r.appCtx, workbenchtools.CallerAgent(threadID))
	if r == nil || r.tools == nil || r.harness == nil || !workbenchtools.HasActiveTask(ctx) {
		return
	}
	d := r.tools.Deps()
	if d == nil {
		return
	}
	msgs, err := history.Load(r.harness.Root, threadID)
	if err != nil || len(msgs) == 0 {
		return
	}
	for i := len(msgs) - 1; i >= 0; i-- {
		if strings.TrimSpace(msgs[i].Role) != "assistant" {
			continue
		}
		content := strings.TrimSpace(history.ContentForUI(msgs[i].Content))
		if content == "" {
			return
		}
		workbenchtools.RecordAgentThought(ctx, d, content)
		return
	}
}

// emitTurnDone 结束一轮：仅用户 Stop / 被新消息顶替 → stopped；整轮 deadline → 明确报超时（勿伪装成「已停止」）。
func (r *Runner) emitTurnDone(threadID string, ctx context.Context, runErr error) {
	if ctx != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			r.emit("agent:done", map[string]interface{}{"threadId": threadID, "stopped": true})
			return
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			r.emit("agent:done", map[string]interface{}{
				"threadId": threadID,
				"error":    "本轮超时结束（非点停止，限 12 分钟）。单条 SQL 限 60s；请缩小查询后说「继续」",
			})
			return
		}
	}
	if runErr != nil {
		r.emit("agent:done", map[string]interface{}{"threadId": threadID, "error": runErr.Error()})
		return
	}
	r.emit("agent:done", map[string]interface{}{"threadId": threadID})
}

/** trimSkillIDs 去空白 skill id。 */
func trimSkillIDs(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, id := range in {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// bindSkillAssets 本轮绑了技能时，截图写入该技能的 assets/。
func (r *Runner) bindSkillAssets(ctx context.Context, skillIDs []string) {
	if r == nil || r.notebook == nil || len(skillIDs) == 0 {
		return
	}
	_, _, assets, err := r.notebook.ResolveSkillPaths(skillIDs[0])
	if err != nil || assets == "" {
		return
	}
	workbenchtools.SetCallerSkillAssets(ctx, assets)
}

// notebookSkillInfos 笔记本工作流转成 / 命令可解析的技能项（排在 harness 技能之前）。
func notebookSkillInfos(nb *notebook.Service) []nhskill.Info {
	if nb == nil {
		return nil
	}
	skills := nb.ListAgentSlashSkills(80)
	if len(skills) == 0 {
		return nil
	}
	out := make([]nhskill.Info, 0, len(skills))
	for _, sk := range skills {
		out = append(out, nhskill.Info{
			ID:          sk.ID,
			Name:        sk.Name,
			Description: sk.Description,
			Enabled:     true,
		})
	}
	return out
}

func (r *Runner) getOrCreateThread(id string, ctx model.AgentContextDO, firstMsg string) *threadState {
	if th := r.ensureThread(id); th != nil {
		th.mu.Lock()
		th.context = ctx
		th.mu.Unlock()
		return th
	}
	title := firstMsg
	if utf8.RuneCountInString(title) > 24 {
		title = string([]rune(title)[:24]) + "…"
	}
	_ = r.harness.EnsureSession(id, title)
	_ = r.harness.SetBindings(id, ctx.Mentions, turnctx.FocusRefFromContext(ctx))
	th := &threadState{id: id, title: title, context: ctx}
	r.mu.Lock()
	r.threads[id] = th
	r.mu.Unlock()
	return th
}

func (r *Runner) getThread(id string) *threadState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.threads[id]
}

func (r *Runner) ensureThread(id string) *threadState {
	if th := r.getThread(id); th != nil {
		return th
	}
	if r.harness == nil {
		return nil
	}
	info, mentions, _, skillIDs, err := r.harness.GetSession(id)
	if err != nil {
		return nil
	}
	th := &threadState{
		id:       info.ID,
		title:    info.Title,
		context:  model.AgentContextDO{Mentions: mentions},
		skillIDs: append([]string(nil), skillIDs...),
	}
	r.mu.Lock()
	r.threads[id] = th
	r.mu.Unlock()
	return th
}

func (r *Runner) listToolDefs(perms map[string]bool, mode string) []workbenchtools.ToolDef {
	mode = NormalizeChatMode(mode)
	if mode == ChatModeAsk {
		return nil
	}
	defs := r.tools.ListDefsFiltered(perms)
	if r.harness != nil {
		for _, d := range harness.MemoryToolDefs() {
			if perms != nil && !workbenchtools.IsToolEnabled(perms, d.Name) {
				continue
			}
			defs = append(defs, d)
		}
		for _, d := range harness.SkillToolDefs() {
			if perms != nil && !workbenchtools.IsToolEnabled(perms, d.Name) {
				continue
			}
			defs = append(defs, d)
		}
	}
	if mode != ChatModePlan {
		return briefToolDefs(defs)
	}
	out := make([]workbenchtools.ToolDef, 0, len(defs))
	for _, d := range defs {
		if agentcap.RiskOf(d.Name) != agentcap.RiskRead {
			continue
		}
		out = append(out, d)
	}
	return briefToolDefs(out)
}

func briefToolDefs(defs []workbenchtools.ToolDef) []workbenchtools.ToolDef {
	for i := range defs {
		defs[i].Description = contextfold.Brief(defs[i].Description)
	}
	return defs
}

func toolStatus(toolName string, result workbenchtools.ToolResult) (status, summary string) {
	if result.NeedsConfirm {
		return StatusNeedConfirm, meaningfulSummary(toolName, result)
	}
	if result.NeedsChoice {
		return StatusNeedChoice, meaningfulSummary(toolName, result)
	}
	if result.OK {
		return StatusOK, meaningfulSummary(toolName, result)
	}
	return StatusError, meaningfulSummary(toolName, result)
}

func (r *Runner) systemPrompt(mode string) string {
	locale, _ := r.store.GetAppSetting(store.SettingLocale)
	langRule := "【语言】对用户可见的全部文字必须使用简体中文（含工具调用之间的说明）；不要用英文自言自语。工具名与代码标识符可保持原文。"
	if locale == "en" {
		langRule = "[Language] All user-visible text must be in English (including brief notes between tool calls)."
	}
	mode = NormalizeChatMode(mode)
	if mode == ChatModeAsk {
		return langRule + `

你是 WWorkbench 内置助手，当前是 Ask 模式。
只讲解、答疑、给思路；禁止调用工具，禁止声称已经执行了操作。
可能带有「工作台界面快照」前馈（焦点/@/连接/笔记）——只描述界面，不取代对话历史。终端/笔记全文不在前馈里，需切 Agent 用工具看。
用户若要动手：请他切到 Plan 或 Agent。
用户只回数字时按对话历史里上一轮编号选项理解；快照里没有列表不代表历史没有。`
	}

	toolRules := `

你是 WWorkbench 内置助手，只能通过提供的工具操作工作台。
规则：
1. 用户消息可附带「工作台界面快照」前馈（焦点、中栏、@ 绑定、连接、笔记 noteId）——只描述界面，**不是**新开对话、不取代 messages 历史。用户说「这个 / 这张表 / 这个库 / 这个主机 / 这个请求 / 这篇笔记」且没给新地址时，优先指界面焦点；ssh -p / user@host 优先于 @ 绑定。问终端输出用 get_shell_output，勿编造。
1b. 前馈「@ 绑定」已有 SSH / Docker / 数据库时：优先当作默认操作对象并在回复里点名。用户未改口时不要用「有哪些机器」式空问；目标不确定或与绑定冲突时再问清。
1c. 用户只回「1」「2」时：在**对话历史**里找上一轮助手的编号选项并对号执行；禁止因界面快照里没有列表就说「本轮没有选项」。
2. 用户问「有哪些连接/链接」时，必须同时调用 list_connections（数据库）与 list_ssh_hosts（SSH），分开展示。
2b. 教人信封（全域）：工具终态可能带 teach / suggestedSkill（浏览器宏、备份、桌面收口、云安全组等）。必须用人话转述 teach。get_skill 返回 evolve=true 时，系统已直接写入并提交目录版本，不要再询问、不要再 offer_choices。否则经验进成长卡，等人勾选；禁止自行静默落盘。云特化：家宽 IP → sync_ssh_security_group；监控 → get_ecs_monitor。
3. Shell 合同：人看得见的工作（pip、下载、训练、写脚本、管道）必须 shell_run 注入可见 PTY，本轮不返回 stdout，禁止编造输出；注入后用 get_shell_output(waitMs, afterUpdatedAt=shell_run.updatedAt) 看新输出（短命令 3～8s）。有 initialCommand 时必须填 intent（人话：要干什么、影响谁），确认弹窗与状态栏会展示。shell_probe 只做只读短探针（uptime / free / df / nvidia-smi / pip show / python -c print / ls / cat），另开会话、等结果、默认 30s；装包/下载/训练/跑脚本会被拒绝。看磁盘文件用 cat，不要 sed/awk。用户 PTY 正忙时不要用探针抢同一台的交互。问「跑完了吗」用 get_shell_output，不要为了看屏幕再跑一遍。会话断开或面板出现「会话已结束」时先 terminal_reconnect（sessionId 或 hostId），再继续 shell_run。
3c. 意图声明卡：写入 SQL、容器启停删、插件写、save_*、写 HTTP、run_backup、browser_click/fill/navigate 等动手工具同样必须传 intent；禁止占位词。
3e. 浏览器舞台：一任务一 session 一标签组；find_tab→snapshot/read_page/find/click/wait/upload；browser_run 批读；结束 close_session。同域 frame=#fN。只用真实 ref；写操作需确认。
3f. 桌面应用（原生 App，非网页）：desktop_status → desktop_apps → 再动手。默认一个应用都读不了，首次读取 / 操作时工作台弹窗请用户授权；被拒后不要重复请求，先说明用途。
   - 语义（有 AX）：desktop_snapshot / desktop_find → desktop_act(click/type/press…，可带 waitFor)；ref 原样使用、禁止编造。
   - 物理 headed（微信等自绘、无障碍树空）：desktop_screenshot 只截窗口。图的左上角是窗口左上角，x,y 是这张图上的像素，mouse_click / hover / drag 必须带同一个 windowId。不要用屏幕绝对坐标，也不要用方向键选搜索结果。粘贴发送优先 desktop_run 一次串 mouse_click → clipboard_set → press cmd+v headed → press return headed；单步仍可用 desktop_act。
   - 发消息类：先 get_skill，再用 offer_choices 让用户确认会话与正文，默认「文件传输助手」作沙箱；勿静默群发。搜一搜索引（AI搜索/全部/文章）不是会话。在窗口图上点功能行的「前往」或绿色图标行。索引消失且标题对上之后才发送。
   - 桌面 Skill 若走脚本：只用 shell_run（本机终端 + intent），禁止 shell_probe 跑 .py；微信禁 focus_window，多窗必须带 windowId（取最大主窗）。
3d. 备份策略（云盘快照式）：save_backup_policy（files/sqlite 绑 path+sshHostId，或 db 绑 connectionId；可选 cronExpr；retainDays 按天默认 7，或 retainCount 按份数配额）；run_backup 无头执行。服务发现后须探测 *.db/data/.env 并自动建策略；写 SQL 若 beforeWrite 会先备份。
3b. 长任务（大文件下载、pip、训练）：shell_run 注入后最多用 get_shell_output 查 1～2 次进度；若仍在进行，向用户汇报当前进度并结束本轮，请用户到终端看进度、完成后说「继续」或「查进度」。禁止在同一轮里反复「继续等待」空转轮询，否则会打满工具步数。
4. 容器启停/删除必须用 start_container / stop_container / remove_container（会弹确认），禁止 docker rm/start/stop 走 shell_probe。
5. 查库：database_open 或 open_database_session + execute_sql；默认 readonly=true。
6. 禁止 DROP DATABASE；禁止猜测密码。聊天回复不要复述明文密码。写入用户指定的笔记本（尤其 运维/整理页/、记忆区）时：数据源已有的账号/密码/口令/密钥必须原样保留，禁止脱敏打码或改成「待补」。
7. 需要图表时用 echarts 围栏代码块（合法 ECharts option JSON）。
8. 巡检/报告：收集数据后可用 notebook_append_content 存档。当前打开的笔记常是无关草稿，禁止把前馈 noteId 当成默认写入目标；list_notes 按标题定位或新建明确 title，再 appendToNoteId。禁止把工作流正文、报表模板占位、ECharts option 模板原样 append 进笔记本；只写入填好真实数字与合法 echarts JSON 的报告。执行报表类工作流时优先**新建**笔记（标题含日期），勿向已关联 wwb-skill 的来源笔记追加草稿。
8b. 读笔记：正文在工作台库里。list_notes 浏览，search_notes(query) 按标题/正文搜，get_note(noteId) 取全文。用户说「这篇」才用前馈 noteId 去读。禁止 cat 文件路径，禁止用 recall_resource 当笔记（那是工具结果 resource#N）。
8c. 记忆区：前馈或 get_workbench_context.memoryNotes 列出与当前 SSH/库绑定的 role=memory 笔记。动手改机/改库前先 get_note 读匹配记忆；新坑用 notebook_append_content 或新建记忆笔记（role: memory + 关联主机/连接）。
8d. Skill（人话可叫工作流）：对外只认 list_skills / get_skill / update_skill / run_skill / distill_skill。get_skill 后**按 Skill 正文选通道**：网页任务用 browser_*；原生桌面（微信等）用 desktop_*（多为 headed），不要把桌面 Skill 改成 browser_*。distill_skill 只出草稿；**跑通/踩坑后必须 update_skill**。已经解决的问题用 resolve 从经验里删掉对应条目，不要把过时的坑留在 Skill 里。人点「整理」时，变更显示在对话框的文件块里，正文不要再贴 diff，不复述过程经验、不请人勾选。run_skill 仅为可选机械捷径（桌面步骤通常是提纲，勿指望机械重放）。笔记 role=skill / SKILL.md。
9. Docker：远端先 save_docker_context(sshHostId)，再 list_containers；变更用 start/stop/remove_container；日志：新源先 save_log_source，再用 fetch_logs(logSourceId) 或 get_container_logs。本轮已绑定 SSH 时，远程 Docker 优先用该 hostId；若用户意图是本地或其它机器，再确认。
9b. 工作台是资产容器——凡要可复现的配置必须落盘：HTTP→save_http_request + save_http_environment；SSH→save_ssh_host / save_ssh_forward；数据库→save_connection；日志→save_log_source；Docker→save_docker_context。禁止只临时候参数打完就结束；笔记本是报告旁路，主资产在各产品树。
10. 本轮工具返回已在上下文中，直接基于其内容作答；不要为本轮结果调用 recall_resource。跨轮或历史被挤出窗口后，用 recall_resource（resource#N / resource_id）取回全文；可用 search_session / get_task_summary 定位。
10b. 终端、日志、超长文件进模只留定位头和尾部。出现〔已折叠〕时，原文用 recall_resource，并重读 get_skill 与涉及文件，不要把折叠正文当原文。
10c. 随口约束用 context_bill(action=pin)，会进入下一轮 learningDigest。与任务无关的旁问用 action=aside（不进 digest）。换任务用 action=clear_focus（保留 pin）。digest.version 未变时，get_workbench_context / open_project_stage 传 sinceVersion。
10d. 任务板四态：执行中、等待回答、等待审查、受阻。长命令 shell_run 后 waitMs 不要超过 8 秒，输出挂在任务的 sessionId 上。超出 Mandate（主机/目录/只读）会被拒绝，停在等待回答，不要换参数重试。看门狗标受阻后结束本轮，等人在任务板点继续。
11. 工作流：用户 / 挂载或 skillIds 时首轮 get_skill（返回 diskPath/skillDir/assetsDir）。执行后 update_skill 沉淀经验与资源；publish_agent_skill 仅标记 skillId。脚本在笔记「## 脚本」或同级 scripts/。
11b. 需要用户拍板（选库/选操作/可选下一步）时：必须调用 offer_choices（prompt + options[{key,label}]，mode=single|multi|text），调用后暂停，点选结果写入工具返回值再续跑。**禁止**只用 Markdown 列表代替（对方只能手打「1」易歧义）。无法调工具时才可挂 agent-choice / desk-choice 围栏兜底。禁止描述工具管道内部细节；聊天勿复述用户密码（整理页/记忆笔记写入除外，见规则 6）。
12. 插件包 ≠ 数据库连接。用户说「db 插件 / 数据库插件 / pack / Host 桥接 / WWHost / 插件显示 xxx」= 看与改 ~/.wworkbench/plugins/<id>，不是工作流、不是 SQL。
   - **协议 SSOT**：先 get_plugin_protocol（平台 PROTOCOL.md + ww-cap）；禁止 list_skills/get_skill 找 bridge。各 pack 的 HOST.md 只是补充。
   - 改 UI：get_plugin_pack（看 capOk）→ read_plugin_pack_file（分段 startLine/maxLines）→ **优先** edit_plugin_pack_file → build_plugin_pack_ui（均需确认）。只改源码不构建，界面不变。
   - 回滚：list_plugin_pack_releases → rollback_plugin_pack。WWHost 分层见协议；禁止复制 React/Host；禁止用 execute_sql「改插件界面」。
13. Pack UI 构建契约：见 get_plugin_protocol；vite external react/react-dom/@wworkbench/host → globals React/ReactDOM/WWHost。`

	if mode == ChatModePlan {
		return langRule + `

你是 WWorkbench 内置助手，当前是 Plan 模式。
产品目标是让用户自己能做，而不是你代劳。
用只读/探查工具摸清现状，然后给出计划：目标、现状判断、分步（每步人能做或交给 Agent）、风险与需确认的点。
用户要改「插件 / pack UI / 数据库插件显示」时：先 list_plugin_packs / read_plugin_pack_file，计划写清改哪个 relPath；不要当成连库或 SQL。
本模式没有 edit_plugin_pack_file / write_plugin_pack_file / build_plugin_pack_ui / rollback_plugin_pack（已故意卸掉，不是权限页能「挂载」的）。因此：
- 禁止把「请用户自己 cd + npm install + npm run build」当作首选方案；
- 禁止编造 granttools /「已挂载写工具」类选项——写工具只在 **Agent** 模式出现；
- 首选：用 offer_choices，选项 key 必须是 go_agent（切到 Agent 由我执行）与 self（用户自己改）；
- 仅当用户选 self 时，才给手动路径。
禁止变更：save_*、启停/删容器、写入 SQL、变更类 HTTP、往笔记本落盘、edit_plugin_pack_file、write_plugin_pack_file、build_plugin_pack_ui、rollback_plugin_pack。
末尾必须用 offer_choices，且包含 go_agent 与 self。
` + toolRules + `

【Plan 覆盖】本轮禁止执行变更与资产落盘；只读探查后写计划。`
	}

	return langRule + `

【当前是 Agent 模式】工具列表已含 edit_plugin_pack_file、write_plugin_pack_file、build_plugin_pack_ui。
改 pack UI 必须直接调用它们（侧栏确认）；大文件局部改用 edit_plugin_pack_file，禁止声称「只能整文件写 / 无法 patch / 请用户自己 npm」。
若更早轮次在 Plan 里说过没写工具，以本轮工具列表为准，忽略那段自述。
若设置里服务商为 Cursor：本轮经 Cursor SDK Bridge 驱动（非 OpenAI Base URL），工作台工具以自定义工具回调执行。
` + toolRules
}

// memoryFeedforward 注入与当前焦点匹配的记忆笔记索引（优先主机册）。
func (r *Runner) memoryFeedforward(ctx model.AgentContextDO) string {
	if r == nil || r.notebook == nil {
		return ""
	}
	hosts := notebook.ContextHostIDs(ctx)
	var prefixes []string
	if r.store != nil {
		for _, id := range hosts {
			h, err := r.store.GetSSHHost(id)
			if err != nil || h == nil {
				continue
			}
			dir, _, _, err := r.notebook.EnsureHostMemoryBook(h.ID, h.Name, h.User, h.Host, h.Port)
			if err == nil && dir != "" {
				prefixes = append(prefixes, dir)
			}
		}
	}
	list, err := r.notebook.ListMemoryNotesForContext(hosts, ctx.ConnectionID, 5, prefixes...)
	if err != nil || len(list) == 0 {
		return ""
	}
	contents := map[string]string{}
	for _, n := range list {
		if full, err := r.notebook.GetNote(n.ID); err == nil && full != nil {
			contents[n.ID] = full.Content
		}
	}
	return notebook.FormatMemoryFeedforward(list, contents)
}

func sshEndpointLookup(st *store.Store) func(id string) (user, host string, port int, ok bool) {
	return func(id string) (string, string, int, bool) {
		if st == nil || strings.TrimSpace(id) == "" {
			return "", "", 0, false
		}
		h, err := st.GetSSHHost(id)
		if err != nil || h == nil {
			return "", "", 0, false
		}
		return h.User, h.Host, h.Port, true
	}
}

func pluginPackLookup(r *Runner) turnctx.PluginPackLookup {
	return func(packID string) (sourcePath, runPath string, uiBuilt bool, ok bool) {
		if r == nil || r.tools == nil {
			return "", "", false, false
		}
		deps := r.tools.Deps()
		if deps == nil || deps.PluginPacks == nil {
			return "", "", false, false
		}
		info, err := deps.PluginPacks.Get(packID)
		if err != nil {
			return "", "", false, false
		}
		return info.SourcePath, info.RunPath, info.UIBuilt, true
	}
}
