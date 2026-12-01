// Package cursorcloud 云端 Cursor 出队：Redis 为任务真源，Streams 唤醒本机 Worker。
package cursorcloud

import (
	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
)

// JobStore 出队真源（云 Redis 或本机回退）。
type JobStore interface {
	Enqueue(j model.CursorJobDO) (model.CursorJobDO, error)
	Get(id string) (model.CursorJobDO, error)
	List(status string, limit int) ([]model.CursorJobDO, error)
	Claim(id string) (model.CursorJobDO, error)
	UpdateTarget(id, windowID string, x, y *float64) error
	Finish(id, status, reply, errMsg string) (model.CursorJobDO, error)
	Close() error
}

// Local 把本机 SQLite Store 适配为 JobStore（未配 Redis 时回退）。
func Local(st *store.Store) JobStore {
	if st == nil {
		return nil
	}
	return localStore{st: st}
}

type localStore struct{ st *store.Store }

func (l localStore) Enqueue(j model.CursorJobDO) (model.CursorJobDO, error) {
	return l.st.EnqueueCursorJob(j)
}
func (l localStore) Get(id string) (model.CursorJobDO, error) { return l.st.GetCursorJob(id) }
func (l localStore) List(status string, limit int) ([]model.CursorJobDO, error) {
	return l.st.ListCursorJobs(status, limit)
}
func (l localStore) Claim(id string) (model.CursorJobDO, error) {
	return l.st.ClaimNextCursorJob(id)
}
func (l localStore) UpdateTarget(id, windowID string, x, y *float64) error {
	return l.st.UpdateCursorJobTarget(id, windowID, x, y)
}
func (l localStore) Finish(id, status, reply, errMsg string) (model.CursorJobDO, error) {
	return l.st.FinishCursorJob(id, status, reply, errMsg)
}
func (l localStore) Close() error { return nil }
