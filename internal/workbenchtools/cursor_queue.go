package workbenchtools

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"WWorkbench/internal/cursorcloud"
	"WWorkbench/internal/desktop"
	"WWorkbench/internal/homeclient"
	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
	"WWorkbench/internal/workbench"

	"github.com/google/uuid"
)

// syncHomeCursorFinish 公网（wwb-home）入队回写回执。
func syncHomeCursorFinish(d *Deps, job model.CursorJobDO) {
	if d == nil || d.Store == nil || strings.TrimSpace(job.Source) != "home" || strings.TrimSpace(job.ID) == "" {
		return
	}
	token, _ := d.Store.GetAppSetting(store.SettingHomeAccessToken)
	if strings.TrimSpace(token) == "" {
		return
	}
	c := homeclient.New(homeclient.ResolveBaseURL(), token)
	if _, err := c.FinishCursorJob(job.ID, job.Status, job.Reply, job.Error); err != nil {
		log.Printf("cursor queue: home finish %s: %v", job.ID, err)
	}
}

func jobStore(d *Deps) cursorcloud.JobStore {
	if d == nil {
		return nil
	}
	if d.CursorJobs != nil {
		return d.CursorJobs
	}
	return cursorcloud.Local(d.Store)
}

const cursorAppBundleID = "com.todesktop.230313mzl4w4u92"

type processCursorJobArgs struct {
	ID           string   `json:"id"`
	WindowID     string   `json:"windowId"`
	X            *float64 `json:"x"`
	Y            *float64 `json:"y"`
	ClickX       *float64 `json:"clickX"`
	ClickY       *float64 `json:"clickY"`
	TimeoutMs    int      `json:"timeoutMs"`
	TranscriptID string   `json:"transcriptId"`
	Intent       string   `json:"intent"`
}

func registerCursorQueueTools(r *Registry) {
	r.add(ToolDef{
		Name: workbench.CapEnqueueCursorJob,
		Description: "本机 Cursor 出队：把一条待发正文入队（pending）。" +
			"可带 projectId/localPath/transcriptId；识图坐标可后补。" +
			"消费用 process_cursor_job。形状兼容未来 Web/云端入队。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text":         map[string]interface{}{"type": "string", "description": "要打进 Cursor 的正文"},
				"id":           map[string]interface{}{"type": "string", "description": "项目 id（与 projectId 同义）"},
				"projectId":    map[string]interface{}{"type": "string"},
				"localPath":    map[string]interface{}{"type": "string", "description": "工作区绝对路径"},
				"transcriptId": map[string]interface{}{"type": "string"},
				"windowId":     map[string]interface{}{"type": "string"},
				"x":            map[string]interface{}{"type": "number"},
				"y":            map[string]interface{}{"type": "number"},
				"source":       map[string]interface{}{"type": "string", "description": "local|web|cloud"},
				"intent":       intentProp(),
			},
			"required": []string{"text"},
		},
		Handler: toolEnqueueCursorJob,
	})
	r.add(ToolDef{
		Name:        workbench.CapListCursorJobs,
		Description: "列出本机 Cursor 出队任务（可按 status=pending|running|done|failed 过滤）。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"status": map[string]interface{}{"type": "string"},
				"limit":  map[string]interface{}{"type": "integer"},
				"intent": intentProp(),
			},
		},
		Handler: toolListCursorJobs,
	})
	r.add(ToolDef{
		Name:        workbench.CapGetCursorJob,
		Description: "读取一条 Cursor 出队任务（含 reply/error）。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":     map[string]interface{}{"type": "string"},
				"intent": intentProp(),
			},
			"required": []string{"id"},
		},
		Handler: toolGetCursorJob,
	})
	r.add(ToolDef{
		Name: workbench.CapProcessCursorJob,
		Description: "消费一条 Cursor 出队：领取→截图建比例→desktop_run 发信→wait_cursor_reply→写回执。" +
			"缺坐标时：先试点击护照（窗尺寸未变则复用）；否则 needCoords。" +
			"正文已送达则 skipSend。成功后由 Agent update_skill(lessons) 沉淀坐标。须 Cursor「操作」授权。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":           map[string]interface{}{"type": "string", "description": "任务 id；缺省领最早 pending"},
				"windowId":     map[string]interface{}{"type": "string"},
				"x":            map[string]interface{}{"type": "number"},
				"y":            map[string]interface{}{"type": "number"},
				"clickX":       map[string]interface{}{"type": "number"},
				"clickY":       map[string]interface{}{"type": "number"},
				"transcriptId": map[string]interface{}{"type": "string"},
				"timeoutMs":    map[string]interface{}{"type": "integer"},
				"intent":       intentProp(),
			},
		},
		Handler: toolProcessCursorJob,
	})
	r.add(ToolDef{
		Name: workbench.CapFinishCursorJob,
		Description: "结束一条 Cursor 出队：只写 reply/error，不再 desktop 粘贴。" +
			"用于正文已送达后的收口、人工收口卡住的 running、或防自循环。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":     map[string]interface{}{"type": "string", "description": "任务 id"},
				"reply":  map[string]interface{}{"type": "string", "description": "写回 Web 的助手回复"},
				"error":  map[string]interface{}{"type": "string", "description": "失败原因；与 reply 可同时有（超时带片段）"},
				"status": map[string]interface{}{"type": "string", "description": "done|failed；缺省：有 reply 则 done，否则 failed"},
				"intent": intentProp(),
			},
			"required": []string{"id"},
		},
		Handler: toolFinishCursorJob,
	})
}

func toolEnqueueCursorJob(_ context.Context, d *Deps, raw json.RawMessage) ToolResult {
	js := jobStore(d)
	if js == nil {
		return Fail("出队存储未就绪")
	}
	var in struct {
		Text         string   `json:"text"`
		ID           string   `json:"id"`
		ProjectID    string   `json:"projectId"`
		LocalPath    string   `json:"localPath"`
		TranscriptID string   `json:"transcriptId"`
		WindowID     string   `json:"windowId"`
		X            *float64 `json:"x"`
		Y            *float64 `json:"y"`
		Source       string   `json:"source"`
		Intent       string   `json:"intent"`
	}
	_ = json.Unmarshal(raw, &in)
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return Fail("请提供 text")
	}
	projectID := strings.TrimSpace(in.ID)
	if projectID == "" {
		projectID = strings.TrimSpace(in.ProjectID)
	}
	localPath := strings.TrimSpace(in.LocalPath)
	if projectID != "" {
		p, err := d.Store.GetWorkbenchProject(projectID)
		if err != nil {
			return Fail(err.Error())
		}
		projectID = p.ID
		if localPath == "" {
			localPath = p.LocalPath
		}
	}
	if projectID == "" && localPath == "" {
		return Fail("请提供 projectId（或 id）或 localPath")
	}
	src := strings.TrimSpace(in.Source)
	if src == "" && d.CursorJobs != nil {
		src = "cloud"
	}
	j, err := js.Enqueue(model.CursorJobDO{
		ProjectID: projectID, LocalPath: localPath, TranscriptID: strings.TrimSpace(in.TranscriptID),
		Text: text, Intent: strings.TrimSpace(in.Intent), WindowID: strings.TrimSpace(in.WindowID),
		ClickX: in.X, ClickY: in.Y, Source: src,
	})
	if err != nil {
		return Fail(err.Error())
	}
	note := "已入队 pending；本机 Worker / process_cursor_job 消费"
	if d.CursorJobs != nil {
		note = "已写入云 Redis 并 XADD Streams；本机 Worker 将自动领取"
	}
	return OKData(map[string]interface{}{
		"ok": true, "job": j, "note": note,
	})
}

func toolListCursorJobs(_ context.Context, d *Deps, raw json.RawMessage) ToolResult {
	js := jobStore(d)
	if js == nil {
		return Fail("出队存储未就绪")
	}
	var in struct {
		Status string `json:"status"`
		Limit  int    `json:"limit"`
	}
	_ = json.Unmarshal(raw, &in)
	list, err := js.List(in.Status, in.Limit)
	if err != nil {
		return Fail(err.Error())
	}
	return OKData(map[string]interface{}{"ok": true, "jobs": list, "n": len(list)})
}

func toolGetCursorJob(_ context.Context, d *Deps, raw json.RawMessage) ToolResult {
	js := jobStore(d)
	if js == nil {
		return Fail("出队存储未就绪")
	}
	var in struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &in)
	j, err := js.Get(in.ID)
	if err != nil {
		return Fail(err.Error())
	}
	return OKData(map[string]interface{}{"ok": true, "job": j})
}

func pickXY(a, b, c *float64) *float64 {
	if a != nil {
		return a
	}
	if b != nil {
		return b
	}
	return c
}

func toolProcessCursorJob(ctx context.Context, d *Deps, raw json.RawMessage) ToolResult {
	js := jobStore(d)
	if js == nil {
		return Fail("出队存储未就绪")
	}
	var in processCursorJobArgs
	_ = json.Unmarshal(raw, &in)
	j, err := js.Claim(in.ID)
	if err != nil {
		return Fail(err.Error())
	}
	x := pickXY(in.X, in.ClickX, j.ClickX)
	y := pickXY(in.Y, in.ClickY, j.ClickY)
	windowID := strings.TrimSpace(in.WindowID)
	if windowID == "" {
		windowID = strings.TrimSpace(j.WindowID)
	}
	if tid := strings.TrimSpace(in.TranscriptID); tid != "" {
		j.TranscriptID = tid
	}
	already, deliverLine := cursorJobAlreadyDelivered(j)
	if !already && (windowID == "" || x == nil || y == nil) {
		return OKData(map[string]interface{}{
			"ok":         true,
			"needCoords": true,
			"job":        j,
			"hint":       "先 get_skill(运维/Cursor 代发) 读经验里的输入框坐标；无则 desktop_screenshot 标点 → process_cursor_job(id, windowId, x, y)；正文已在气泡则 finish_cursor_job",
		})
	}
	if windowID != "" && x != nil && y != nil {
		_ = js.UpdateTarget(j.ID, windowID, x, y)
	}

	if !already {
		drv, err := requireDesktop(d)
		if err != nil {
			_, _ = js.Finish(j.ID, model.CursorJobFailed, "", err.Error())
			return Fail(err.Error())
		}
		app, err := drv.Resolve(ctx, cursorAppBundleID)
		if err != nil {
			app = desktop.App{Name: "Cursor", BundleID: cursorAppBundleID}
		}
		if err := ensureDesktopAccess(ctx, d, app, DesktopLevelAct, workbench.CapProcessCursorJob, in.Intent); err != nil {
			_, _ = js.Finish(j.ID, model.CursorJobFailed, "", err.Error())
			return Fail(err.Error())
		}
	}

	summary := fmt.Sprintf("Cursor 出队发信+等回复 · %s", truncateRunes(j.Text, 24))
	if already {
		summary = fmt.Sprintf("Cursor 出队只等回复（已送达·不粘贴）· %s", truncateRunes(j.Text, 24))
	}
	if strings.TrimSpace(in.Intent) != "" {
		summary = truncateRunes(in.Intent, intentTitleMaxRune)
	}
	preview := map[string]interface{}{
		"jobId": j.ID,
		"text":  truncateRunes(j.Text, 120),
		"note":  "确认后：desktop_run 粘贴回车 → wait_cursor_reply → 写回执",
	}
	if already {
		preview["skipSend"] = true
		preview["deliverLine"] = deliverLine
		preview["note"] = "正文已在 transcript：跳过粘贴（防自循环）→ wait_cursor_reply → 写回执"
	} else {
		preview["windowId"] = windowID
		preview["x"] = *x
		preview["y"] = *y
		preview["note"] = "确认后先截图建比例再粘贴；成功后由 Agent update_skill(lessons) 沉淀坐标"
	}
	if j.LocalPath != "" {
		preview["localPath"] = j.LocalPath
	}
	if j.ProjectID != "" {
		preview["projectId"] = j.ProjectID
	}
	return Confirm(uuid.NewString(), summary, preview)
}

func toolFinishCursorJob(_ context.Context, d *Deps, raw json.RawMessage) ToolResult {
	js := jobStore(d)
	if js == nil {
		return Fail("出队存储未就绪")
	}
	var in struct {
		ID     string `json:"id"`
		Reply  string `json:"reply"`
		Error  string `json:"error"`
		Status string `json:"status"`
		Intent string `json:"intent"`
	}
	_ = json.Unmarshal(raw, &in)
	id := strings.TrimSpace(in.ID)
	if id == "" {
		return Fail("请提供 id")
	}
	j, err := js.Get(id)
	if err != nil {
		return Fail(err.Error())
	}
	reply := strings.TrimSpace(in.Reply)
	errMsg := strings.TrimSpace(in.Error)
	// 已结束但 reply 为空：允许补写回执（Web 收不到回复时的收口）
	if j.Status == model.CursorJobDone || j.Status == model.CursorJobFailed {
		if reply == "" && errMsg == "" {
			return OKData(map[string]interface{}{"ok": true, "job": j, "note": "任务已结束，未改写"})
		}
		if strings.TrimSpace(j.Reply) != "" && reply != "" {
			return OKData(map[string]interface{}{"ok": true, "job": j, "note": "已有回执，未覆盖"})
		}
		status := j.Status
		if st := strings.TrimSpace(in.Status); st == model.CursorJobDone || st == model.CursorJobFailed {
			status = st
		} else if reply != "" {
			status = model.CursorJobDone
		}
		if status == model.CursorJobFailed && errMsg == "" {
			errMsg = "finish_cursor_job 收口"
		}
		if reply == "" {
			reply = j.Reply
		}
		finished, err := js.Finish(id, status, reply, errMsg)
		if err != nil {
			return Fail(err.Error())
		}
		syncHomeCursorFinish(d, finished)
		return OKData(map[string]interface{}{
			"ok": true, "job": finished,
			"note": "已补写回执；Web 读 get_cursor_job.reply",
		})
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		if reply != "" {
			status = model.CursorJobDone
		} else {
			status = model.CursorJobFailed
		}
	}
	if status != model.CursorJobDone && status != model.CursorJobFailed {
		return Fail("status 须为 done 或 failed")
	}
	if status == model.CursorJobFailed && errMsg == "" {
		errMsg = "finish_cursor_job 收口"
	}
	finished, err := js.Finish(id, status, in.Reply, errMsg)
	if err != nil {
		return Fail(err.Error())
	}
	syncHomeCursorFinish(d, finished)
	return OKData(map[string]interface{}{
		"ok": true, "job": finished,
		"note": "已写回执且未粘贴；Web 读 get_cursor_job.reply",
	})
}

// cursorJobAlreadyDelivered 仅当「本任务正文」是 transcript 里最后一条用户消息，
// 且其后尚未 turn_ended 时视为本轮已送达（防二次粘贴自循环）。
// 历史同文案（如旧「你好」已收完）不得 skipSend，否则会假完成、Web 看不到新发信。
func cursorJobAlreadyDelivered(j model.CursorJobDO) (bool, int) {
	text := strings.TrimSpace(j.Text)
	if text == "" {
		return false, 0
	}
	tr, err := resolveLiveCursorTranscript(j.LocalPath, strings.TrimSpace(j.TranscriptID))
	if err != nil {
		return false, 0
	}
	line, found, err := findLastUserLineContaining(tr.JSONLPath, text)
	if err != nil || !found {
		return false, 0
	}
	lastUser, err := findLastUserLine(tr.JSONLPath)
	if err != nil || lastUser == 0 || line != lastUser {
		// 匹配的不是最新用户消息 → 历史残留
		return false, 0
	}
	snap, err := scanCursorReplyAfter(tr.JSONLPath, line)
	if err != nil {
		return false, 0
	}
	if snap.TurnEnded {
		// 该用户消息后的回合已结束 → 历史完成，须重新发信
		return false, 0
	}
	return true, line
}

// ProcessCursorJobConfirmed 确认后：必要时 desktop_run → wait → 回执。
// 若 transcript 已有任务正文用户消息，跳过粘贴（防自循环）。
func ProcessCursorJobConfirmed(ctx context.Context, d *Deps, argsJSON string) ToolResult {
	js := jobStore(d)
	if js == nil {
		return Fail("出队存储未就绪")
	}
	var in processCursorJobArgs
	_ = json.Unmarshal([]byte(argsJSON), &in)
	j, err := js.Get(in.ID)
	if err != nil {
		return Fail(err.Error())
	}
	x := pickXY(in.X, in.ClickX, j.ClickX)
	y := pickXY(in.Y, in.ClickY, j.ClickY)
	windowID := strings.TrimSpace(in.WindowID)
	if windowID == "" {
		windowID = j.WindowID
	}
	if tid := strings.TrimSpace(in.TranscriptID); tid != "" {
		j.TranscriptID = tid
	}

	afterLine := 0
	transcriptID := strings.TrimSpace(j.TranscriptID)
	skipSend, deliverLine := cursorJobAlreadyDelivered(j)
	if skipSend {
		afterLine = deliverLine
		if tr, err := resolveLiveCursorTranscript(j.LocalPath, transcriptID); err == nil {
			transcriptID = tr.ID
		}
	} else {
		if windowID == "" || x == nil || y == nil {
			return Fail("缺少 windowId/x/y，无法发信")
		}
		// 发信前记下水位：不依赖「立刻能在 jsonl 里找到正文」
		if tr, err := resolveLiveCursorTranscript(j.LocalPath, transcriptID); err == nil {
			transcriptID = tr.ID
			if snap, err := scanCursorReplyAfter(tr.JSONLPath, 0); err == nil {
				afterLine = snap.LineCount
			}
		}

		launchRaw, _ := json.Marshal(map[string]interface{}{
			"app": cursorAppBundleID, "intent": "Cursor 出队：置前", "session": "cursor-queue",
		})
		if res := toolDesktopLaunch(ctx, d, launchRaw); !res.OK {
			finished, _ := js.Finish(j.ID, model.CursorJobFailed, "", res.Error)
			return failCursorJob(res.Error, finished)
		}

		// 发信前必须截图：写入窗口图比例，否则 mouse_click 报「没有这张窗口图的比例」
		shotRaw, _ := json.Marshal(map[string]interface{}{
			"app": cursorAppBundleID, "windowId": windowID,
			"intent": "出队发信前截图建比例", "session": "cursor-queue",
		})
		shotRes := toolDesktopScreenshot(ctx, d, shotRaw)
		if !shotRes.OK {
			finished, _ := js.Finish(j.ID, model.CursorJobFailed, "", "发信前截图失败: "+shotRes.Error)
			return failCursorJob("发信前截图失败: "+shotRes.Error, finished)
		}
		var shotOut map[string]interface{}
		_ = json.Unmarshal(shotRes.Data, &shotOut)
		if wid, _ := shotOut["windowId"].(string); strings.TrimSpace(wid) != "" {
			windowID = wid
		}

		runArgs := desktopRunArgs{
			App: cursorAppBundleID, WindowID: windowID, Session: "cursor-queue",
			Intent: "Cursor 出队发信",
			Steps: []desktopActArgs{
				{Action: "mouse_click", X: x, Y: y, WindowID: windowID},
				{Action: "clipboard_set", Text: j.Text, WindowID: windowID},
				{Action: "press", Keys: "cmd+v", Headed: true, WindowID: windowID},
				{Action: "press", Keys: "return", Headed: true, WindowID: windowID},
			},
		}
		runJSON, _ := json.Marshal(runArgs)
		if res := DesktopRunConfirmed(ctx, d, string(runJSON)); !res.OK {
			finished, _ := js.Finish(j.ID, model.CursorJobFailed, "", res.Error)
			return failCursorJob(res.Error, finished)
		}
	}

	waitArgs := map[string]interface{}{
		"id":        j.ProjectID,
		"localPath": j.LocalPath,
		"timeoutMs": in.TimeoutMs,
		"intent":    "Cursor 出队等回复",
		"afterLine": afterLine,
	}
	if transcriptID != "" {
		waitArgs["transcriptId"] = transcriptID
	}
	if afterLine <= 0 {
		waitArgs["afterUserContains"] = j.Text
	}
	waitRaw, _ := json.Marshal(waitArgs)
	waitRes := toolWaitCursorReply(ctx, d, waitRaw)
	if !waitRes.OK {
		finished, _ := js.Finish(j.ID, model.CursorJobFailed, "", waitRes.Error)
		return failCursorJob(waitRes.Error, finished)
	}
	var waitOut map[string]interface{}
	_ = json.Unmarshal(waitRes.Data, &waitOut)
	reply, _ := waitOut["reply"].(string)
	ready, _ := waitOut["ready"].(bool)
	timedOut, _ := waitOut["timedOut"].(bool)
	status := model.CursorJobDone
	errMsg := ""
	if !ready && timedOut {
		if strings.TrimSpace(reply) == "" {
			status = model.CursorJobFailed
			errMsg = "等待回复超时（未见 turn_ended，且无助手正文）"
		} else {
			errMsg = "等待回复超时（未见 turn_ended；已带回片段）"
		}
	}
	finished, err := js.Finish(j.ID, status, reply, errMsg)
	if err != nil {
		return Fail(err.Error())
	}
	note := "出队消费完成；读 get_cursor_job.reply / 云 Redis"
	if skipSend {
		note = "已跳过粘贴（防自循环）并写回执；读 get_cursor_job.reply"
	} else if status == model.CursorJobDone && windowID != "" && x != nil && y != nil {
		note = "出队完成；请 update_skill(name=运维/Cursor 代发, lessons=输入框坐标…) 自学习沉淀（免确认）"
	}
	return OKData(map[string]interface{}{
		"ok":       status == model.CursorJobDone,
		"job":      finished,
		"wait":     waitOut,
		"timedOut": timedOut,
		"skipSend": skipSend,
		"note":     note,
	})
}

func failCursorJob(msg string, job model.CursorJobDO) ToolResult {
	payload, _ := json.Marshal(map[string]interface{}{"job": job})
	return ToolResult{OK: false, Error: msg, Data: payload}
}
