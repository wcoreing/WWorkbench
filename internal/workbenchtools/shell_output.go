package workbenchtools

import (
	"context"
	"encoding/json"

	"WWorkbench/internal/contextfold"
	"WWorkbench/internal/terminal"
)

type getShellOutputArgs struct {
	SessionID       string `json:"sessionId"`
	HostID          string `json:"hostId"`
	Lines           int    `json:"lines"`
	OffsetFromEnd   int    `json:"offsetFromEnd"`
	TerminalSession string `json:"terminalSessionId"` // 与 get_workbench_context 字段对齐
	WaitMs          int    `json:"waitMs"`            // >0 时阻塞等到新输出或超时
	AfterUpdatedAt  int64  `json:"afterUpdatedAt"`    // shell_run/上次返回的 updatedAt（毫秒）；已有更新则立刻返回
}

// toolGetShellOutput 分页读取可见 PTY scrollback（按需拉取；可 waitMs 少轮询）。
func toolGetShellOutput(ctx context.Context, d *Deps, raw json.RawMessage) ToolResult {
	if d.Terminals == nil {
		return Fail("终端服务不可用")
	}
	var in getShellOutputArgs
	_ = json.Unmarshal(raw, &in)
	sessionID := in.SessionID
	if sessionID == "" {
		sessionID = in.TerminalSession
	}
	lines := in.Lines
	if lines <= 0 {
		lines = terminal.ShellTailLines
	}

	timedOut := false
	waitedMs := 0
	waitMs := in.WaitMs
	capped := false
	if waitMs > shellWaitCapMs {
		waitMs = shellWaitCapMs
		capped = true
	}
	if waitMs > 0 {
		to, waited, err := d.Terminals.WaitShellOutput(ctx, sessionID, in.HostID, in.AfterUpdatedAt, waitMs)
		if err != nil {
			return Fail(err.Error())
		}
		timedOut = to
		waitedMs = waited
	}

	meta, page, err := d.Terminals.GetShellOutput(sessionID, in.HostID, in.OffsetFromEnd, lines)
	if err != nil {
		return Fail(err.Error())
	}
	out := map[string]interface{}{
		"sessionId":         meta.SessionID,
		"hostId":            meta.HostID,
		"title":             meta.Title,
		"kind":              meta.Kind,
		"updatedAt":         meta.UpdatedAt,
		"text":              contextfold.FoldShellPage(page.Text, "终端 "+meta.Title+" · sessionId="+meta.SessionID+" · totalLines 见字段；更早用 nextOffsetFromEnd"),
		"totalLines":        page.TotalLines,
		"offsetFromEnd":     page.OffsetFromEnd,
		"returnedLines":     page.ReturnedLines,
		"hasMoreOlder":      page.HasMoreOlder,
		"nextOffsetFromEnd": page.NextOffsetFrom,
	}
	if waitMs > 0 {
		out["waitedMs"] = waitedMs
		out["timedOut"] = timedOut
	}
	if capped {
		out["waitCapped"] = true
		out["note"] = "等待已截到 8 秒。长任务的输出挂在订阅该 sessionId 的任务上，本轮不要继续空等。"
	}
	if d.Episodes != nil && meta.SessionID != "" && page.ReturnedLines > 0 {
		d.Episodes.MarkSessionOutput(meta.SessionID)
	}
	return OKData(out)
}
