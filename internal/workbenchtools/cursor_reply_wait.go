package workbenchtools

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"strings"
	"time"
	"unicode/utf8"

)

const (
	cursorReplyDefaultTimeoutMs = 90000
	cursorReplyMaxTimeoutMs     = 180000
	cursorReplyDefaultPollMs    = 1500
	cursorReplyMinPollMs        = 400
	cursorReplyMaxPollMs        = 5000
	cursorReplyMaxRunes         = 24000
)

type waitCursorReplyArgs struct {
	ID                string `json:"id"`
	ProjectID         string `json:"projectId"`
	LocalPath         string `json:"localPath"`
	TranscriptID      string `json:"transcriptId"`
	AfterLine         int    `json:"afterLine"`
	AfterUserContains string `json:"afterUserContains"`
	TimeoutMs         int    `json:"timeoutMs"`
	PollMs            int    `json:"pollMs"`
	Intent            string `json:"intent"`
}

type cursorReplySnapshot struct {
	LineCount  int
	UpdatedAt  int64
	Replies    []string
	TurnEnded  bool
	LastLine   int // 已扫描到的末行（1-based）
}

func toolWaitCursorReply(ctx context.Context, d *Deps, raw json.RawMessage) ToolResult {
	var in waitCursorReplyArgs
	_ = json.Unmarshal(raw, &in)
	localPath, projectID, err := resolveCursorReplyProject(d, in)
	if err != nil {
		return Fail(err.Error())
	}
	tr, err := resolveLiveCursorTranscript(localPath, strings.TrimSpace(in.TranscriptID))
	if err != nil {
		return Fail(err.Error())
	}
	afterLine := in.AfterLine
	if afterLine < 0 {
		afterLine = 0
	}
	timeoutMs := in.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = cursorReplyDefaultTimeoutMs
	}
	if timeoutMs > cursorReplyMaxTimeoutMs {
		timeoutMs = cursorReplyMaxTimeoutMs
	}
	pollMs := in.PollMs
	if pollMs <= 0 {
		pollMs = cursorReplyDefaultPollMs
	}
	if pollMs < cursorReplyMinPollMs {
		pollMs = cursorReplyMinPollMs
	}
	if pollMs > cursorReplyMaxPollMs {
		pollMs = cursorReplyMaxPollMs
	}

	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	started := time.Now()
	marker := strings.TrimSpace(in.AfterUserContains)
	// 发信后 jsonl 常延迟落盘：轮询等用户消息出现，禁止首查失败就判死。
	if marker != "" && afterLine <= 0 {
		for {
			line, found, err := findLastUserLineContaining(tr.JSONLPath, marker)
			if err != nil {
				return Fail(err.Error())
			}
			if found {
				afterLine = line
				break
			}
			if time.Now().After(deadline) {
				return Fail("afterUserContains 超时未在 transcript 出现：「" + truncateRunes(marker, 40) +
					"」。常见原因：未真正发进 Cursor、发到别的会话、或 Composer 不落 jsonl。jsonl=" + tr.JSONLPath)
			}
			select {
			case <-ctx.Done():
				return Fail("等待 Cursor 用户消息被取消")
			case <-time.After(time.Duration(pollMs) * time.Millisecond):
			}
			// 轮询中允许切换到更新的 transcript（刚激活的会话）
			if newer, err := resolveLiveCursorTranscript(localPath, strings.TrimSpace(in.TranscriptID)); err == nil {
				tr = newer
			}
		}
	}

	for {
		snap, err := scanCursorReplyAfter(tr.JSONLPath, afterLine)
		if err != nil {
			return Fail(err.Error())
		}
		// 等回合结束再收口，避免把「开场一句」当完整回执；超时则带回已出现的正文片段。
		if snap.TurnEnded {
			return OKData(cursorReplyResult(projectID, localPath, tr, afterLine, snap, started, false))
		}
		if time.Now().After(deadline) {
			return OKData(cursorReplyResult(projectID, localPath, tr, afterLine, snap, started, true))
		}
		select {
		case <-ctx.Done():
			return Fail("等待 Cursor 回复被取消")
		case <-time.After(time.Duration(pollMs) * time.Millisecond):
		}
	}
}

func resolveCursorReplyProject(d *Deps, in waitCursorReplyArgs) (localPath, projectID string, err error) {
	id := strings.TrimSpace(in.ID)
	if id == "" {
		id = strings.TrimSpace(in.ProjectID)
	}
	localPath = strings.TrimSpace(in.LocalPath)
	if id != "" {
		if d == nil || d.Store == nil {
			return "", "", errStr("Store 未就绪")
		}
		p, e := d.Store.GetWorkbenchProject(id)
		if e != nil {
			return "", "", e
		}
		return p.LocalPath, p.ID, nil
	}
	if localPath == "" {
		return "", "", errStr("请提供 id（或 projectId）或 localPath")
	}
	return localPath, "", nil
}

func resolveLiveCursorTranscript(localPath, transcriptID string) (discoveredTranscript, error) {
	list, err := discoverCursorTranscripts(localPath, transcriptID)
	if err != nil {
		return discoveredTranscript{}, err
	}
	if len(list) == 0 {
		if transcriptID != "" {
			return discoveredTranscript{}, errStr("未找到 transcriptId=" + transcriptID + "（确认是 Agent 会话且路径属于该项目）")
		}
		return discoveredTranscript{}, errStr("该项目下没有本机 agent-transcripts；Composer 纯 UI 可能不落 jsonl")
	}
	return list[0], nil
}

func findLastUserLineContaining(jsonlPath, needle string) (line int, found bool, err error) {
	f, err := os.Open(jsonlPath)
	if err != nil {
		return 0, false, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		var row struct {
			Role    string `json:"role"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &row) != nil || row.Role != "user" {
			continue
		}
		text := stripUserQueryTags(extractTranscriptText(row.Message.Content))
		if strings.Contains(text, needle) {
			line = n
			found = true
		}
	}
	return line, found, sc.Err()
}

// findLastUserLine 返回 transcript 中最后一条 role=user 的行号（1-based）；无则 0。
func findLastUserLine(jsonlPath string) (line int, err error) {
	f, err := os.Open(jsonlPath)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		var row struct {
			Role string `json:"role"`
		}
		if json.Unmarshal(sc.Bytes(), &row) != nil || row.Role != "user" {
			continue
		}
		line = n
	}
	return line, sc.Err()
}

func scanCursorReplyAfter(jsonlPath string, afterLine int) (cursorReplySnapshot, error) {
	info, err := os.Stat(jsonlPath)
	if err != nil {
		return cursorReplySnapshot{}, err
	}
	f, err := os.Open(jsonlPath)
	if err != nil {
		return cursorReplySnapshot{}, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	var snap cursorReplySnapshot
	snap.UpdatedAt = info.ModTime().Unix()
	line := 0
	for sc.Scan() {
		line++
		snap.LineCount = line
		snap.LastLine = line
		if line <= afterLine {
			continue
		}
		raw := sc.Bytes()
		var typed struct {
			Type   string `json:"type"`
			Status string `json:"status"`
		}
		if json.Unmarshal(raw, &typed) == nil && typed.Type == "turn_ended" {
			snap.TurnEnded = true
			continue
		}
		var row struct {
			Role    string `json:"role"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(raw, &row) != nil || row.Role != "assistant" {
			continue
		}
		if looksLikeOnlyTools(row.Message.Content) {
			continue
		}
		text := strings.TrimSpace(extractTranscriptText(row.Message.Content))
		if text == "" {
			continue
		}
		snap.Replies = append(snap.Replies, text)
	}
	if err := sc.Err(); err != nil {
		return snap, err
	}
	return snap, nil
}

func cursorReplyResult(projectID, localPath string, tr discoveredTranscript, afterLine int, snap cursorReplySnapshot, started time.Time, timedOut bool) map[string]interface{} {
	reply := strings.Join(snap.Replies, "\n\n")
	if utf8.RuneCountInString(reply) > cursorReplyMaxRunes {
		r := []rune(reply)
		reply = string(r[:cursorReplyMaxRunes]) + "…"
	}
	ready := snap.TurnEnded
	out := map[string]interface{}{
		"ok":           true,
		"ready":        ready,
		"timedOut":     timedOut,
		"transcriptId": tr.ID,
		"workspace":    tr.Workspace,
		"jsonlPath":    tr.JSONLPath,
		"localPath":    localPath,
		"afterLine":    afterLine,
		"lineCount":    snap.LineCount,
		"updatedAt":    snap.UpdatedAt,
		"replies":      snap.Replies,
		"reply":        reply,
		"replyCount":   len(snap.Replies),
		"turnEnded":    snap.TurnEnded,
		"waitedMs":     time.Since(started).Milliseconds(),
		"note":         "读本机 agent-transcripts；ready=出现 turn_ended。截图只看进度。跨机归档另调 sync_project_cursor_transcripts。",
	}
	if projectID != "" {
		out["projectId"] = projectID
	}
	if timedOut && !ready {
		out["hint"] = "超时未见到 turn_ended；reply 可能是未完成片段。可加大 timeoutMs，或截图看是否仍 Planning"
	}
	return out
}
