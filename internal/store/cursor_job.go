package store

import (
	"database/sql"
	"strings"
	"time"

	"WWorkbench/internal/errno"
	"WWorkbench/internal/model"

	"github.com/google/uuid"
)

const cursorJobSelectSQL = `SELECT id, project_id, local_path, transcript_id, text, intent, status,
	window_id, click_x, click_y, reply, error, source, created_at, updated_at, started_at, finished_at
	FROM cursor_jobs`

func scanCursorJob(
	id, projectID, localPath, transcriptID, text, intent, status, windowID string,
	clickX, clickY sql.NullFloat64,
	reply, errMsg, source string,
	createdAt, updatedAt, startedAt, finishedAt int64,
) model.CursorJobDO {
	j := model.CursorJobDO{
		ID: id, ProjectID: projectID, LocalPath: localPath, TranscriptID: transcriptID,
		Text: text, Intent: intent, Status: status, WindowID: windowID,
		Reply: reply, Error: errMsg, Source: source,
		CreatedAt: createdAt, UpdatedAt: updatedAt, StartedAt: startedAt, FinishedAt: finishedAt,
	}
	if clickX.Valid {
		v := clickX.Float64
		j.ClickX = &v
	}
	if clickY.Valid {
		v := clickY.Float64
		j.ClickY = &v
	}
	return j
}

func nullFloat(p *float64) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

// EnqueueCursorJob 入队一条 Cursor 代发任务。
func (s *Store) EnqueueCursorJob(j model.CursorJobDO) (model.CursorJobDO, error) {
	if strings.TrimSpace(j.Text) == "" {
		return j, errno.New(errno.CodeInvalidArg, "text 不能为空", "")
	}
	if j.ID == "" {
		j.ID = uuid.NewString()
	}
	now := time.Now().Unix()
	if j.CreatedAt == 0 {
		j.CreatedAt = now
	}
	j.UpdatedAt = now
	if strings.TrimSpace(j.Status) == "" {
		j.Status = model.CursorJobPending
	}
	if strings.TrimSpace(j.Source) == "" {
		j.Source = "local"
	}
	_, err := s.db.Exec(
		`INSERT INTO cursor_jobs (
			id, project_id, local_path, transcript_id, text, intent, status,
			window_id, click_x, click_y, reply, error, source,
			created_at, updated_at, started_at, finished_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.ID, j.ProjectID, j.LocalPath, j.TranscriptID, j.Text, j.Intent, j.Status,
		j.WindowID, nullFloat(j.ClickX), nullFloat(j.ClickY), j.Reply, j.Error, j.Source,
		j.CreatedAt, j.UpdatedAt, j.StartedAt, j.FinishedAt,
	)
	if err != nil {
		return j, errno.Wrap(errno.CodeStoreFailed, "写入 Cursor 出队失败", err)
	}
	return j, nil
}

// GetCursorJob 按 id 读取。
func (s *Store) GetCursorJob(id string) (model.CursorJobDO, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.CursorJobDO{}, errno.New(errno.CodeInvalidArg, "请提供 id", "")
	}
	row := s.db.QueryRow(cursorJobSelectSQL+` WHERE id = ?`, id)
	var (
		projectID, localPath, transcriptID, text, intent, status, windowID string
		reply, errMsg, source                                              string
		clickX, clickY                                                     sql.NullFloat64
		createdAt, updatedAt, startedAt, finishedAt                        int64
		jid                                                                string
	)
	if err := row.Scan(
		&jid, &projectID, &localPath, &transcriptID, &text, &intent, &status,
		&windowID, &clickX, &clickY, &reply, &errMsg, &source,
		&createdAt, &updatedAt, &startedAt, &finishedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return model.CursorJobDO{}, errno.New(errno.CodeNotFound, "Cursor 出队任务不存在", id)
		}
		return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "读取 Cursor 出队失败", err)
	}
	return scanCursorJob(jid, projectID, localPath, transcriptID, text, intent, status, windowID, clickX, clickY, reply, errMsg, source, createdAt, updatedAt, startedAt, finishedAt), nil
}

// ListCursorJobs 列表；status 空=全部；limit 默认 30。
func (s *Store) ListCursorJobs(status string, limit int) ([]model.CursorJobDO, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	status = strings.TrimSpace(status)
	var (
		rows *sql.Rows
		err  error
	)
	if status == "" {
		rows, err = s.db.Query(cursorJobSelectSQL+` ORDER BY created_at DESC LIMIT ?`, limit)
	} else {
		rows, err = s.db.Query(cursorJobSelectSQL+` WHERE status = ? ORDER BY created_at DESC LIMIT ?`, status, limit)
	}
	if err != nil {
		return nil, errno.Wrap(errno.CodeStoreFailed, "列出 Cursor 出队失败", err)
	}
	defer rows.Close()
	var out []model.CursorJobDO
	for rows.Next() {
		var (
			id, projectID, localPath, transcriptID, text, intent, st, windowID string
			reply, errMsg, source                                              string
			clickX, clickY                                                     sql.NullFloat64
			createdAt, updatedAt, startedAt, finishedAt                        int64
		)
		if err := rows.Scan(
			&id, &projectID, &localPath, &transcriptID, &text, &intent, &st,
			&windowID, &clickX, &clickY, &reply, &errMsg, &source,
			&createdAt, &updatedAt, &startedAt, &finishedAt,
		); err != nil {
			return nil, errno.Wrap(errno.CodeStoreFailed, "扫描 Cursor 出队失败", err)
		}
		out = append(out, scanCursorJob(id, projectID, localPath, transcriptID, text, intent, st, windowID, clickX, clickY, reply, errMsg, source, createdAt, updatedAt, startedAt, finishedAt))
	}
	return out, rows.Err()
}

// ClaimNextCursorJob 领取最早一条 pending（或指定 id 且为 pending/running）；标记 running。
func (s *Store) ClaimNextCursorJob(id string) (model.CursorJobDO, error) {
	id = strings.TrimSpace(id)
	tx, err := s.db.Begin()
	if err != nil {
		return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "开启事务失败", err)
	}
	defer func() { _ = tx.Rollback() }()

	var row *sql.Row
	if id != "" {
		row = tx.QueryRow(cursorJobSelectSQL+` WHERE id = ?`, id)
	} else {
		row = tx.QueryRow(cursorJobSelectSQL+` WHERE status = ? ORDER BY created_at ASC LIMIT 1`, model.CursorJobPending)
	}
	var (
		jid, projectID, localPath, transcriptID, text, intent, status, windowID string
		reply, errMsg, source                                                   string
		clickX, clickY                                                          sql.NullFloat64
		createdAt, updatedAt, startedAt, finishedAt                             int64
	)
	if err := row.Scan(
		&jid, &projectID, &localPath, &transcriptID, &text, &intent, &status,
		&windowID, &clickX, &clickY, &reply, &errMsg, &source,
		&createdAt, &updatedAt, &startedAt, &finishedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return model.CursorJobDO{}, errno.New(errno.CodeNotFound, "没有待处理的 Cursor 出队任务", "")
		}
		return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "领取 Cursor 出队失败", err)
	}
	j := scanCursorJob(jid, projectID, localPath, transcriptID, text, intent, status, windowID, clickX, clickY, reply, errMsg, source, createdAt, updatedAt, startedAt, finishedAt)
	if j.Status == model.CursorJobDone || j.Status == model.CursorJobFailed {
		return j, errno.New(errno.CodeInvalidArg, "任务已结束（"+j.Status+"）", j.ID)
	}
	now := time.Now().Unix()
	if j.StartedAt == 0 {
		j.StartedAt = now
	}
	j.Status = model.CursorJobRunning
	j.UpdatedAt = now
	if _, err := tx.Exec(
		`UPDATE cursor_jobs SET status = ?, started_at = ?, updated_at = ? WHERE id = ?`,
		j.Status, j.StartedAt, j.UpdatedAt, j.ID,
	); err != nil {
		return j, errno.Wrap(errno.CodeStoreFailed, "更新 Cursor 出队状态失败", err)
	}
	if err := tx.Commit(); err != nil {
		return j, errno.Wrap(errno.CodeStoreFailed, "提交领取失败", err)
	}
	return j, nil
}

// UpdateCursorJobTarget 写入点击目标（识图后补全）。
func (s *Store) UpdateCursorJobTarget(id, windowID string, x, y *float64) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errno.New(errno.CodeInvalidArg, "请提供 id", "")
	}
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`UPDATE cursor_jobs SET window_id = ?, click_x = ?, click_y = ?, updated_at = ? WHERE id = ?`,
		strings.TrimSpace(windowID), nullFloat(x), nullFloat(y), now, id,
	)
	if err != nil {
		return errno.Wrap(errno.CodeStoreFailed, "更新 Cursor 出队坐标失败", err)
	}
	return nil
}

// FinishCursorJob 写回执并结束。
func (s *Store) FinishCursorJob(id, status, reply, errMsg string) (model.CursorJobDO, error) {
	id = strings.TrimSpace(id)
	status = strings.TrimSpace(status)
	if id == "" {
		return model.CursorJobDO{}, errno.New(errno.CodeInvalidArg, "请提供 id", "")
	}
	if status != model.CursorJobDone && status != model.CursorJobFailed {
		return model.CursorJobDO{}, errno.New(errno.CodeInvalidArg, "status 须为 done|failed", "")
	}
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`UPDATE cursor_jobs SET status = ?, reply = ?, error = ?, finished_at = ?, updated_at = ? WHERE id = ?`,
		status, reply, errMsg, now, now, id,
	)
	if err != nil {
		return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "结束 Cursor 出队失败", err)
	}
	return s.GetCursorJob(id)
}
