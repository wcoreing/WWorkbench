package workbenchtools

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
	"WWorkbench/internal/workbench"
)

const (
	laneRunning = "running"
	laneAnswer  = "answer"
	laneReview  = "review"
	laneBlocked = "blocked"

	// shellWaitCapMs 长命令不在本轮把会话堵住。超过此值的 waitMs 被截断，输出留在任务订阅上。
	shellWaitCapMs = 8000
)

func laneLabel(lane string) string {
	switch strings.TrimSpace(lane) {
	case laneAnswer:
		return "等待回答"
	case laneReview:
		return "等待审查"
	case laneBlocked:
		return "受阻"
	default:
		return "执行中"
	}
}

func boardProjectID(d *Deps) string {
	if d == nil || d.Store == nil {
		return ""
	}
	id, _ := d.Store.GetAppSetting(store.SettingLastWorkbenchProjectID)
	return strings.TrimSpace(id)
}

// BindSession 把可见终端订到任务上，并在首次执行时封存 Mandate。已封存的范围不会被这次调用扩大。
func (b *LearningEpisodeBook) BindSession(projectID, intent, sessionID, hostID, path string, writable bool) LearningEpisode {
	ep := b.Touch(projectID, intent, "", "")
	if strings.TrimSpace(ep.ID) == "" {
		return ep
	}
	sessionID = strings.TrimSpace(sessionID)
	hostID = strings.TrimSpace(hostID)
	path = cleanMandatePath(path)
	now := time.Now().UnixMilli()

	b.mu.Lock()
	defer b.mu.Unlock()
	for i := range b.items {
		if b.items[i].ID != ep.ID {
			continue
		}
		item := &b.items[i]
		if sessionID != "" && !hasSession(item.Sessions, sessionID) {
			item.Sessions = append(item.Sessions, EpisodeBind{SessionID: sessionID, HostID: hostID, UpdatedAt: now})
		}
		if !item.Mandate.Sealed {
			if hostID != "" {
				item.Mandate.HostIDs = []string{hostID}
			}
			if path != "" {
				item.Mandate.Paths = []string{path}
			}
			item.Mandate.Writable = writable
			item.Mandate.Sealed = true
		}
		if item.Lane == "" {
			item.Lane = laneRunning
		}
		item.UpdatedAt = now
		b.persistLocked()
		return *item
	}
	return ep
}

// MandateAllows 已封存的任务是否还能碰这台主机、这个目录、这次写入。没有对应任务时放行。
func (b *LearningEpisodeBook) MandateAllows(projectID, intent, hostID, path string, wantWrite bool) (LearningEpisode, bool, string) {
	ep, ok := b.openByIntent(projectID, intent)
	if !ok || !ep.Mandate.Sealed {
		return ep, true, ""
	}
	hostID = strings.TrimSpace(hostID)
	path = cleanMandatePath(path)
	if hostID != "" && len(ep.Mandate.HostIDs) > 0 && !containsStr(ep.Mandate.HostIDs, hostID) {
		return ep, false, "主机不在本任务授权内"
	}
	if path != "" && len(ep.Mandate.Paths) > 0 && !pathAllowed(ep.Mandate.Paths, path) {
		return ep, false, "目录不在本任务授权内"
	}
	if wantWrite && !ep.Mandate.Writable {
		return ep, false, "本任务授权为只读"
	}
	return ep, true, ""
}

// SetLane 改任务板状态。answer / blocked / review 停在人这里，系统不自行改结果。
func (b *LearningEpisodeBook) SetLane(id, lane, reason string) (LearningEpisode, bool) {
	if b == nil {
		return LearningEpisode{}, false
	}
	id = strings.TrimSpace(id)
	lane = strings.TrimSpace(lane)
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := range b.items {
		if b.items[i].ID != id {
			continue
		}
		b.items[i].Lane = lane
		b.items[i].LaneReason = strings.TrimSpace(reason)
		if lane == laneBlocked {
			b.items[i].Watchdog = b.items[i].LaneReason
		}
		if lane == laneRunning {
			b.items[i].Watchdog = ""
		}
		b.items[i].UpdatedAt = time.Now().UnixMilli()
		b.persistLocked()
		return b.items[i], true
	}
	return LearningEpisode{}, false
}

// MarkSessionOutput 订阅会话有新输出。不改授权，也不把等待回答／受阻改回执行中。
func (b *LearningEpisodeBook) MarkSessionOutput(sessionID string) {
	if b == nil {
		return
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return
	}
	now := time.Now().UnixMilli()
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := range b.items {
		if !hasSession(b.items[i].Sessions, sessionID) {
			continue
		}
		b.items[i].OutputAt = now
		for j := range b.items[i].Sessions {
			if b.items[i].Sessions[j].SessionID == sessionID {
				b.items[i].Sessions[j].UpdatedAt = now
			}
		}
		if b.items[i].Lane == "" || b.items[i].Lane == laneRunning {
			b.items[i].Lane = laneRunning
			b.items[i].LaneReason = "终端有新输出"
		}
		b.items[i].UpdatedAt = now
		b.persistLocked()
		return
	}
}

// NoteWatchdog 独立记下空转或偏离。只改任务板，不替执行者改命令或文件。
func (b *LearningEpisodeBook) NoteWatchdog(projectID, reason string) LearningEpisode {
	if b == nil {
		return LearningEpisode{}
	}
	reason = strings.TrimSpace(reason)
	projectID = strings.TrimSpace(projectID)
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := range b.items {
		ep := &b.items[i]
		if ep.Status != episodeStatusOpen && ep.Status != episodeStatusOffered {
			continue
		}
		if projectID != "" && ep.ProjectID != projectID {
			continue
		}
		ep.Lane = laneBlocked
		ep.LaneReason = reason
		ep.Watchdog = reason
		ep.UpdatedAt = time.Now().UnixMilli()
		out := *ep
		b.persistLocked()
		return out
	}
	return LearningEpisode{}
}

// ListBoard 当前项目未收口任务，新的在前。
func (b *LearningEpisodeBook) ListBoard(projectID string, limit int) []model.TaskBoardItemDO {
	if b == nil {
		return []model.TaskBoardItemDO{}
	}
	if limit <= 0 {
		limit = 8
	}
	projectID = strings.TrimSpace(projectID)
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]model.TaskBoardItemDO, 0, limit)
	for _, ep := range b.items {
		if ep.Status != episodeStatusOpen && ep.Status != episodeStatusOffered {
			continue
		}
		if projectID != "" && ep.ProjectID != projectID {
			continue
		}
		out = append(out, boardItem(ep))
		if len(out) >= limit {
			break
		}
	}
	return out
}

// AckLane 人点「继续」：受阻或等待回答回到执行中。授权范围保持不变。
func (b *LearningEpisodeBook) AckLane(id string) (model.TaskBoardItemDO, bool) {
	ep, ok := b.SetLane(id, laneRunning, "")
	if !ok {
		return model.TaskBoardItemDO{}, false
	}
	return boardItem(ep), true
}

func boardItem(ep LearningEpisode) model.TaskBoardItemDO {
	lane := ep.Lane
	if lane == "" {
		lane = laneRunning
	}
	ids := make([]string, 0, len(ep.Sessions))
	for _, s := range ep.Sessions {
		if s.SessionID != "" {
			ids = append(ids, s.SessionID)
		}
	}
	return model.TaskBoardItemDO{
		ID:           ep.ID,
		ProjectID:    ep.ProjectID,
		Intent:       ep.Intent,
		Lane:         lane,
		LaneLabel:    laneLabel(lane),
		Reason:       ep.LaneReason,
		Watchdog:     ep.Watchdog,
		SessionIDs:   ids,
		Mandate:      mandateLine(ep.Mandate),
		PendingCount: len(ep.PendingLessons),
		OutputAt:     ep.OutputAt,
	}
}

func mandateLine(m EpisodeMandate) string {
	if !m.Sealed {
		return ""
	}
	var parts []string
	if len(m.HostIDs) > 0 {
		parts = append(parts, "主机 "+strings.Join(m.HostIDs, ","))
	}
	if len(m.Paths) > 0 {
		parts = append(parts, "目录 "+strings.Join(m.Paths, ","))
	}
	if m.Writable {
		parts = append(parts, "可写")
	} else {
		parts = append(parts, "只读")
	}
	return strings.Join(parts, " · ")
}

func (b *LearningEpisodeBook) openByIntent(projectID, intent string) (LearningEpisode, bool) {
	if b == nil {
		return LearningEpisode{}, false
	}
	projectID = strings.TrimSpace(projectID)
	ih := IntentHash(strings.TrimSpace(intent))
	if ih == "" {
		return LearningEpisode{}, false
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ep := range b.items {
		if ep.ProjectID != projectID || ep.IntentHash != ih {
			continue
		}
		if ep.Status != episodeStatusOpen && ep.Status != episodeStatusOffered {
			continue
		}
		return ep, true
	}
	return LearningEpisode{}, false
}

func noteWaitingAnswer(d *Deps, intent, reason string) {
	if d == nil || d.Episodes == nil {
		return
	}
	intent = strings.TrimSpace(intent)
	if intent == "" {
		return
	}
	ep := d.Episodes.Touch(boardProjectID(d), intent, "", "")
	if strings.TrimSpace(ep.ID) == "" {
		return
	}
	updated, ok := d.Episodes.SetLane(ep.ID, laneAnswer, reason)
	if !ok || d.MCPConfirm == nil {
		return
	}
	d.MCPConfirm.EmitStage("episode", "等待回答", updated.Intent, reason, "task_board")
}

func guardEpisodeMandate(d *Deps, name string, args json.RawMessage) (ToolResult, bool) {
	if d == nil || d.Episodes == nil {
		return ToolResult{}, false
	}
	host, path, wantWrite, relevant := mandateProbe(d, name, args)
	if !relevant {
		return ToolResult{}, false
	}
	intent := extractIntent(args)
	if intent == "" {
		return ToolResult{}, false
	}
	ep, ok, reason := d.Episodes.MandateAllows(boardProjectID(d), intent, host, path, wantWrite)
	if ok || strings.TrimSpace(ep.ID) == "" {
		return ToolResult{}, false
	}
	_, _ = d.Episodes.SetLane(ep.ID, laneAnswer, reason)
	if d.MCPConfirm != nil {
		d.MCPConfirm.EmitStage("episode", "等待回答 · "+reason, ep.Intent, mandateLine(ep.Mandate), name)
	}
	return FailGuide(
		"超出本任务授权："+reason,
		"tool="+name,
		"已停在任务板「等待回答」。不要换主机、目录或命令再调一次。等人确认后再开。",
	), true
}

func observeEpisode(d *Deps, name string, args json.RawMessage, res ToolResult) {
	if d == nil || d.Episodes == nil || !res.OK || res.NeedsConfirm || res.NeedsChoice {
		return
	}
	intent := extractIntent(args)
	if intent == "" {
		return
	}
	host, path, wantWrite, relevant := mandateProbe(d, name, args)
	if !relevant {
		return
	}
	sessionID := sessionIDFromResult(res.Data)
	if name == workbench.CapGetShellOutput {
		if sessionID != "" {
			d.Episodes.MarkSessionOutput(sessionID)
		}
		return
	}
	d.Episodes.BindSession(boardProjectID(d), intent, sessionID, host, path, wantWrite)
}

func mandateProbe(d *Deps, name string, args json.RawMessage) (host, path string, wantWrite, relevant bool) {
	var in struct {
		LocalShell     bool   `json:"localShell"`
		HostID         string `json:"hostId"`
		HostOrName     string `json:"hostOrName"`
		Path           string `json:"path"`
		WorkDir        string `json:"workDir"`
		InitialCommand string `json:"initialCommand"`
		Command        string `json:"command"`
	}
	_ = json.Unmarshal(args, &in)
	switch name {
	case workbench.CapShellRun:
		host = resolveMandateHost(d, in.LocalShell, in.HostID, in.HostOrName)
		path = in.WorkDir
		wantWrite = strings.TrimSpace(in.InitialCommand) != ""
		return host, path, wantWrite, true
	case workbench.CapShellProbe:
		host = resolveMandateHost(d, in.LocalShell, in.HostID, in.HostOrName)
		return host, "", false, true
	case "write_file", "edit", "delete_path":
		return "", in.Path, true, true
	case workbench.CapGetShellOutput:
		return "", "", false, true
	default:
		return "", "", false, false
	}
}

func resolveMandateHost(d *Deps, local bool, hostID, hostOrName string) string {
	if local {
		return "local"
	}
	hostID = strings.TrimSpace(hostID)
	if hostID != "" {
		return hostID
	}
	hostOrName = strings.TrimSpace(hostOrName)
	if hostOrName == "" || d == nil {
		return ""
	}
	host, _, errMsg := resolveSSHHost(d, "", hostOrName)
	if errMsg != "" || host == nil {
		return ""
	}
	return host.ID
}

func sessionIDFromResult(data json.RawMessage) string {
	if len(data) == 0 {
		return ""
	}
	var in struct {
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(data, &in) != nil {
		return ""
	}
	return strings.TrimSpace(in.SessionID)
}

func cleanMandatePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

func pathAllowed(roots []string, path string) bool {
	for _, root := range roots {
		root = cleanMandatePath(root)
		if root == "" {
			continue
		}
		if path == root {
			return true
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			continue
		}
		if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
			return true
		}
	}
	return false
}

func hasSession(items []EpisodeBind, sessionID string) bool {
	for _, item := range items {
		if item.SessionID == sessionID {
			return true
		}
	}
	return false
}

// NoteLatestWatchdog 把当前项目最近一个未收口任务标为受阻。没有任务时只在舞台上报，不造任务。
func NoteLatestWatchdog(d *Deps, reason string) LearningEpisode {
	if d == nil || d.Episodes == nil {
		return LearningEpisode{}
	}
	ep := d.Episodes.NoteWatchdog(boardProjectID(d), reason)
	if d.MCPConfirm != nil {
		label := "受阻 · " + strings.TrimSpace(reason)
		d.MCPConfirm.EmitStage("episode", label, ep.Intent, ep.Watchdog, "watchdog")
	}
	return ep
}

// ListTaskBoard 舞台任务板。
func ListTaskBoard(d *Deps) []model.TaskBoardItemDO {
	if d == nil || d.Episodes == nil {
		return []model.TaskBoardItemDO{}
	}
	return d.Episodes.ListBoard(boardProjectID(d), 8)
}

// AckTaskLane 人确认继续。
func AckTaskLane(d *Deps, id string) (model.TaskBoardItemDO, error) {
	if d == nil || d.Episodes == nil {
		return model.TaskBoardItemDO{}, errStore()
	}
	item, ok := d.Episodes.AckLane(id)
	if !ok {
		return model.TaskBoardItemDO{}, errNotFound("任务")
	}
	if d.MCPConfirm != nil {
		d.MCPConfirm.EmitStage("episode", "继续执行", item.Intent, item.Mandate, "task_board")
	}
	return item, nil
}

func errStore() error {
	return errBoard("Store 未就绪")
}

func errNotFound(what string) error {
	return errBoard("找不到" + what)
}

type boardError string

func (e boardError) Error() string { return string(e) }

func errBoard(msg string) error { return boardError(msg) }
