package app

import (
	"path"
	"strings"

	"WWorkbench/internal/errno"
)

// ListHostNoteLinks 列出 SSH 主机挂上的文档。标题来自文档库，文件已删时用路径名。
func (s *Service) ListHostNoteLinks() ApiResult[map[string]interface{}] {
	if s.store == nil || s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "文档服务未就绪", ""))
	}
	rows, err := s.store.ListHostNoteLinks()
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	titles := map[string]string{}
	if notes, nerr := s.notebook.ListNotes(); nerr == nil {
		for _, n := range notes {
			titles[n.ID] = strings.TrimSpace(n.Title)
		}
	}
	links := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		title := titles[row.NoteID]
		if title == "" {
			title = path.Base(row.NoteID)
		}
		links = append(links, map[string]interface{}{
			"hostId": row.HostID, "noteId": row.NoteID, "title": title, "sortOrder": row.SortOrder,
		})
	}
	return OkResult(map[string]interface{}{"links": links})
}

// LinkHostNote 把已有文档挂到一台 SSH 主机。不改文档自己的 sshHostId。
func (s *Service) LinkHostNote(hostID, noteID string) ApiResult[map[string]interface{}] {
	hostID = strings.TrimSpace(hostID)
	noteID = strings.TrimSpace(noteID)
	if hostID == "" || noteID == "" {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "主机或文档不能为空", ""))
	}
	if s.store == nil || s.notebook == nil || s.sshHosts == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "文档服务未就绪", ""))
	}
	if _, err := s.sshHosts.Get(hostID); err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	note, err := s.notebook.GetNote(noteID)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	if err := s.store.LinkHostNote(hostID, noteID); err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	title := strings.TrimSpace(note.Title)
	if title == "" {
		title = path.Base(noteID)
	}
	return OkResult(map[string]interface{}{
		"hostId": hostID, "noteId": noteID, "title": title,
	})
}

// UnlinkHostNote 取消 SSH 主机与文档的关联。
func (s *Service) UnlinkHostNote(hostID, noteID string) ApiResult[bool] {
	hostID = strings.TrimSpace(hostID)
	noteID = strings.TrimSpace(noteID)
	if hostID == "" || noteID == "" {
		return ErrResult[bool](errno.New(errno.CodeInvalidArg, "主机或文档不能为空", ""))
	}
	if s.store == nil {
		return ErrResult[bool](errno.New(errno.CodeInvalidArg, "文档服务未就绪", ""))
	}
	if err := s.store.UnlinkHostNote(hostID, noteID); err != nil {
		return ErrResult[bool](err)
	}
	return OkResult(true)
}
