package store

import (
	"time"

	"WWorkbench/internal/errno"
	"WWorkbench/internal/model"
)

// ListHostNoteLinks 列出全部主机与文档的关联。
func (s *Store) ListHostNoteLinks() ([]model.HostNoteLinkDO, error) {
	rows, err := s.db.Query(`SELECT host_id, note_id, sort_order FROM host_note_links ORDER BY host_id, sort_order, created_at`)
	if err != nil {
		return nil, errno.Wrap(errno.CodeStoreFailed, "读取主机文档关联失败", err)
	}
	defer rows.Close()
	list := make([]model.HostNoteLinkDO, 0)
	for rows.Next() {
		var row model.HostNoteLinkDO
		if err := rows.Scan(&row.HostID, &row.NoteID, &row.SortOrder); err != nil {
			return nil, errno.Wrap(errno.CodeStoreFailed, "读取主机文档关联失败", err)
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return nil, errno.Wrap(errno.CodeStoreFailed, "读取主机文档关联失败", err)
	}
	return list, nil
}

// LinkHostNote 把一篇文档挂到主机上。已存在则保持原顺序。
func (s *Store) LinkHostNote(hostID, noteID string) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(`
INSERT INTO host_note_links (host_id, note_id, sort_order, created_at)
VALUES (
  ?, ?,
  COALESCE((SELECT MAX(sort_order) + 1 FROM host_note_links WHERE host_id = ?), 0),
  ?
)
ON CONFLICT(host_id, note_id) DO NOTHING`, hostID, noteID, hostID, now)
	if err != nil {
		return errno.Wrap(errno.CodeStoreFailed, "关联文档失败", err)
	}
	return nil
}

// UnlinkHostNote 取消主机与文档的关联。
func (s *Store) UnlinkHostNote(hostID, noteID string) error {
	_, err := s.db.Exec(`DELETE FROM host_note_links WHERE host_id = ? AND note_id = ?`, hostID, noteID)
	if err != nil {
		return errno.Wrap(errno.CodeStoreFailed, "取消文档关联失败", err)
	}
	return nil
}
