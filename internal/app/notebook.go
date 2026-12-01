package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"WWorkbench/internal/agent"
	"WWorkbench/internal/errno"
	"WWorkbench/internal/model"
	"WWorkbench/internal/notebook"
	"WWorkbench/internal/resource"
	"WWorkbench/internal/skill"
	"WWorkbench/internal/skill/docfmt"
	"WWorkbench/internal/workbench"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ListNotebookGroups 列出笔记本分组。
func (s *Service) ListNotebookGroups() ApiResult[[]model.NotebookGroupDO] {
	list, err := s.notebook.ListGroups()
	if err != nil {
		return ErrResult[[]model.NotebookGroupDO](err)
	}
	if list == nil {
		list = []model.NotebookGroupDO{}
	}
	return OkResult(list)
}

// SaveNotebookGroup 保存笔记本分组。
func (s *Service) SaveNotebookGroup(g model.NotebookGroupDO) ApiResult[model.NotebookGroupDO] {
	op := workbench.RadarOpUpdate
	if strings.TrimSpace(g.ID) == "" {
		op = workbench.RadarOpCreate
	}
	out, err := s.notebook.SaveGroup(g)
	if err != nil {
		return ErrResult[model.NotebookGroupDO](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookGroup(op, out.ID, "ui-notebook-group-save", out.Name, false)
	}
	return OkResult(*out)
}

// DeleteNotebookGroup 删除笔记本分组。
func (s *Service) DeleteNotebookGroup(id string) ApiResult[bool] {
	if err := s.notebook.DeleteGroup(id); err != nil {
		return ErrResult[bool](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookGroup(workbench.RadarOpDelete, id, "ui-notebook-group-delete", "", false)
	}
	return OkResult(true)
}

// ListNotes 列出笔记摘要。
func (s *Service) ListNotes() ApiResult[[]model.NoteSummaryDO] {
	list, err := s.notebook.ListNotes()
	if err != nil {
		return ErrResult[[]model.NoteSummaryDO](err)
	}
	if list == nil {
		list = []model.NoteSummaryDO{}
	}
	return OkResult(list)
}

// SearchNotes 搜索笔记。
func (s *Service) SearchNotes(keyword string) ApiResult[[]model.NoteSummaryDO] {
	list, err := s.notebook.SearchNotes(keyword)
	if err != nil {
		return ErrResult[[]model.NoteSummaryDO](err)
	}
	if list == nil {
		list = []model.NoteSummaryDO{}
	}
	return OkResult(list)
}

// GetNote 获取笔记全文。
func (s *Service) GetNote(id string) ApiResult[model.NoteDO] {
	n, err := s.notebook.GetNote(id)
	if err != nil {
		return ErrResult[model.NoteDO](err)
	}
	return OkResult(*n)
}

// SaveNote 保存笔记。
func (s *Service) SaveNote(n model.NoteDO) ApiResult[model.NoteDO] {
	op := workbench.RadarOpUpdate
	if strings.TrimSpace(n.ID) == "" {
		op = workbench.RadarOpCreate
	}
	out, err := s.notebook.SaveNote(n)
	if err != nil {
		return ErrResult[model.NoteDO](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookNote(op, out.ID, "ui-notebook-save", out.Title, false)
	}
	return OkResult(*out)
}

// DeleteNote 删除笔记。
func (s *Service) DeleteNote(id string) ApiResult[bool] {
	if err := s.notebook.DeleteNote(id); err != nil {
		return ErrResult[bool](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookNote(workbench.RadarOpDelete, id, "ui-notebook-delete", "", false)
	}
	return OkResult(true)
}

// DeleteNotes 批量删除笔记。
func (s *Service) DeleteNotes(ids []string) ApiResult[int] {
	deleted, err := s.notebook.DeleteNotes(ids)
	if err != nil {
		return ErrResult[int](err)
	}
	if s.radar != nil {
		cleaned := make([]string, 0, len(ids))
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			cleaned = append(cleaned, id)
		}
		if len(cleaned) > 0 {
			s.radar.Emit(workbench.RadarEvent{
				Domain:  workbench.RadarDomainNotebookNote,
				Op:      workbench.RadarOpDelete,
				IDs:     cleaned,
				WriteID: "ui-notebook-batch-delete",
				Product: "notebook",
			})
		}
	}
	return OkResult(deleted)
}

// DuplicateNote 复制笔记。
func (s *Service) DuplicateNote(id string) ApiResult[model.NoteDO] {
	n, err := s.notebook.DuplicateNote(id)
	if err != nil {
		return ErrResult[model.NoteDO](err)
	}
	return OkResult(*n)
}

// ExportNote 导出笔记到用户选择路径。
func (s *Service) ExportNote(id string) ApiResult[model.ExportResultDO] {
	n, err := s.notebook.GetNote(id)
	if err != nil {
		return ErrResult[model.ExportResultDO](err)
	}
	ext := ".txt"
	if n.Language == "markdown" {
		ext = ".md"
	} else if n.Language == "shell" {
		ext = ".sh"
	}
	safeName := strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(n.Title)
	path, err := runtime.SaveFileDialog(s.ctx, runtime.SaveDialogOptions{
		Title:           "导出笔记",
		DefaultFilename: safeName + ext,
		Filters: []runtime.FileFilter{
			{DisplayName: "文本文件", Pattern: "*.*"},
		},
	})
	if err != nil {
		return ErrResult[model.ExportResultDO](err)
	}
	if path == "" {
		return OkResult(model.ExportResultDO{Path: ""})
	}
	body := n.Content
	if n.Language == "markdown" && !strings.HasPrefix(body, "# ") {
		body = "# " + n.Title + "\n\n" + body
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return ErrResult[model.ExportResultDO](err)
	}
	return OkResult(model.ExportResultDO{Path: path})
}

// GetNotebookUI 获取笔记本 UI 状态。
func (s *Service) GetNotebookUI() ApiResult[model.NotebookUIDO] {
	ui, err := s.notebook.GetUI()
	if err != nil {
		return ErrResult[model.NotebookUIDO](err)
	}
	return OkResult(ui)
}

// ApplyNotebookLayout 保存笔记本侧栏布局（拖拽排序/跨组移动）。
func (s *Service) ApplyNotebookLayout(layout model.NotebookLayoutDO) ApiResult[bool] {
	if err := s.notebook.ApplyLayout(layout); err != nil {
		return ErrResult[bool](err)
	}
	return OkResult(true)
}

// SaveNotebookUI 保存笔记本 UI 状态。
func (s *Service) SaveNotebookUI(ui model.NotebookUIDO) ApiResult[bool] {
	if err := s.notebook.SaveUI(ui); err != nil {
		return ErrResult[bool](err)
	}
	return OkResult(true)
}

// SaveNotebookAsset 保存笔记附件（粘贴/拖放/文件选择，data 为 base64 或 data URL）。
func (s *Service) SaveNotebookAsset(in model.NotebookAssetUploadDO) ApiResult[model.NotebookAssetDO] {
	out, err := s.notebook.SaveAsset(in)
	if err != nil {
		return ErrResult[model.NotebookAssetDO](err)
	}
	return OkResult(*out)
}

// PickNotebookAssets 通过系统对话框选择并保存附件；imagesOnly 为 true 时仅图片。
func (s *Service) PickNotebookAssets(noteID string, imagesOnly bool) ApiResult[[]model.NotebookAssetDO] {
	noteID = strings.TrimSpace(noteID)
	if noteID == "" {
		return ErrResult[[]model.NotebookAssetDO](errno.New(errno.CodeInvalidArg, "笔记 ID 不能为空", ""))
	}
	filters := []runtime.FileFilter{{DisplayName: "全部文件", Pattern: "*.*"}}
	title := "插入附件"
	if imagesOnly {
		title = "插入图片"
		filters = []runtime.FileFilter{
			{DisplayName: "图片", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.gif"},
			{DisplayName: "全部文件", Pattern: "*.*"},
		}
	}
	paths, err := runtime.OpenMultipleFilesDialog(s.ctx, runtime.OpenDialogOptions{
		Title:   title,
		Filters: filters,
	})
	if err != nil {
		return ErrResult[[]model.NotebookAssetDO](err)
	}
	if len(paths) == 0 {
		return OkResult([]model.NotebookAssetDO{})
	}
	if imagesOnly {
		filtered := make([]string, 0, len(paths))
		for _, path := range paths {
			if resource.IsImageExt(path) {
				filtered = append(filtered, path)
			}
		}
		paths = filtered
	}
	out, err := s.notebook.ImportAssets(noteID, paths)
	if err != nil {
		return ErrResult[[]model.NotebookAssetDO](err)
	}
	if out == nil {
		out = []model.NotebookAssetDO{}
	}
	return OkResult(out)
}

// ImportNotebookResources 把本机绝对路径复制进笔记资源库（粘贴 file URL / 访达拖入）。
func (s *Service) ImportNotebookResources(noteID string, paths []string) ApiResult[[]model.NotebookAssetDO] {
	out, err := s.notebook.ImportAssets(noteID, paths)
	if err != nil {
		return ErrResult[[]model.NotebookAssetDO](err)
	}
	if out == nil {
		out = []model.NotebookAssetDO{}
	}
	return OkResult(out)
}

// ListNotebookResources 列出笔记已落盘的本地资源。
func (s *Service) ListNotebookResources(noteID string) ApiResult[[]model.NotebookAssetDO] {
	out, err := s.notebook.ListAssets(noteID)
	if err != nil {
		return ErrResult[[]model.NotebookAssetDO](err)
	}
	if out == nil {
		out = []model.NotebookAssetDO{}
	}
	return OkResult(out)
}

// DeleteNotebookResource 删除一条本地资源。
func (s *Service) DeleteNotebookResource(id string) ApiResult[bool] {
	if err := s.notebook.DeleteAsset(id); err != nil {
		return ErrResult[bool](err)
	}
	return OkResult(true)
}

// OpenNotebookAsset 用系统默认应用打开预览里的附件，避免 WebView 跟着链接导航走。
func (s *Service) OpenNotebookAsset(noteID, fileName string) ApiResult[bool] {
	path, err := s.notebook.AssetFilePath(noteID, fileName)
	if err != nil {
		return ErrResult[bool](err)
	}
	return revealInFileManager(path, false)
}

// RevealNotebookResource 在访达中显示资源文件。
func (s *Service) RevealNotebookResource(id string) ApiResult[bool] {
	path, err := s.notebook.AssetAbsPath(id)
	if err != nil {
		return ErrResult[bool](err)
	}
	return revealInFileManager(path, true)
}

// NotebookWorkspacePath 返回固定磁盘工作区绝对路径。
func (s *Service) NotebookWorkspacePath() ApiResult[string] {
	p := s.notebook.WorkspacePath()
	if p == "" {
		return ErrResult[string](errno.New(errno.CodeStoreFailed, "笔记本工作区未就绪", ""))
	}
	return OkResult(p)
}

// NoteDiskPath 返回笔记内容文件绝对路径。
func (s *Service) NoteDiskPath(noteID string) ApiResult[string] {
	p, err := s.notebook.NoteDiskPath(noteID)
	if err != nil {
		return ErrResult[string](err)
	}
	return OkResult(p)
}

// RevealNotebookNote 在访达/资源管理器中显示笔记文件（Skill 显示其目录）。
func (s *Service) RevealNotebookNote(noteID string) ApiResult[bool] {
	noteID = strings.TrimSpace(noteID)
	if noteID == "" {
		return s.RevealNotebookWorkspace()
	}
	dir, err := s.notebook.NoteDirPath(noteID)
	if err != nil {
		// 非笔记路径：按工作区相对路径揭示
		return s.RevealNotebookPath(noteID)
	}
	file, ferr := s.notebook.NoteDiskPath(noteID)
	if ferr == nil {
		return revealInFileManager(file, true)
	}
	return revealInFileManager(dir, false)
}

// RevealNotebookPath 在访达中显示工作区内相对路径（文件选中 / 目录打开）。
func (s *Service) RevealNotebookPath(rel string) ApiResult[bool] {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return s.RevealNotebookWorkspace()
	}
	root := s.notebook.WorkspacePath()
	if root == "" {
		return ErrResult[bool](errno.New(errno.CodeStoreFailed, "笔记本工作区未就绪", ""))
	}
	abs := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(abs)
	if err != nil {
		return ErrResult[bool](errno.Wrap(errno.CodeNotFound, "路径不存在", err))
	}
	return revealInFileManager(abs, !info.IsDir())
}

// RenameNotebookPath 重命名工作区内文件/目录。
func (s *Service) RenameNotebookPath(rel, newName string) ApiResult[notebook.PathMutation] {
	out, err := s.notebook.RenameRel(rel, newName)
	if err != nil {
		return ErrResult[notebook.PathMutation](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpUpdate, []string{out.From, out.To},
			workbench.RadarWriteNotebookRename, pathBaseLabel(out.To), false)
	}
	return OkResult(out)
}

// MoveNotebookPath 移动到目标目录。
func (s *Service) MoveNotebookPath(fromRel, destDirRel string) ApiResult[notebook.PathMutation] {
	out, err := s.notebook.MoveRel(fromRel, destDirRel)
	if err != nil {
		return ErrResult[notebook.PathMutation](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpUpdate, []string{out.From, out.To},
			workbench.RadarWriteNotebookMove, pathBaseLabel(out.To), false)
	}
	return OkResult(out)
}

// CopyNotebookPath 复制到目标目录。
func (s *Service) CopyNotebookPath(fromRel, destDirRel string) ApiResult[notebook.PathMutation] {
	out, err := s.notebook.CopyRel(fromRel, destDirRel)
	if err != nil {
		return ErrResult[notebook.PathMutation](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpCreate, []string{out.From, out.To},
			workbench.RadarWriteNotebookCopy, pathBaseLabel(out.To), false)
	}
	return OkResult(out)
}

// DeleteNotebookPath 删除工作区内文件/目录。
func (s *Service) DeleteNotebookPath(rel string) ApiResult[bool] {
	if err := s.notebook.DeleteRel(rel); err != nil {
		return ErrResult[bool](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpDelete, []string{rel},
			workbench.RadarWriteNotebookDeletePath, pathBaseLabel(rel), false)
	}
	return OkResult(true)
}

// CreateNotebookDir 新建目录。
func (s *Service) CreateNotebookDir(parentRel, name string) ApiResult[string] {
	id, err := s.notebook.CreateDir(parentRel, name)
	if err != nil {
		return ErrResult[string](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpCreate, []string{id},
			workbench.RadarWriteNotebookMkdir, pathBaseLabel(id), false)
	}
	return OkResult(id)
}

// PickLocalProjectDir 选择本机项目工作目录（取消返回空串）。
func (s *Service) PickLocalProjectDir(defaultDir string) ApiResult[string] {
	dir, err := runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{
		Title:            "选择本地项目目录",
		DefaultDirectory: strings.TrimSpace(defaultDir),
	})
	if err != nil {
		return ErrResult[string](err)
	}
	return OkResult(dir)
}

// GetHostProject 读取记忆区项目绑定（localPath/remotePath）。
func (s *Service) GetHostProject(dirRel string) ApiResult[model.HostProjectDO] {
	if s.notebook == nil {
		return ErrResult[model.HostProjectDO](errno.New(errno.CodeStoreFailed, "笔记本未就绪", ""))
	}
	p, err := s.notebook.GetHostProject(dirRel)
	if err != nil {
		return ErrResult[model.HostProjectDO](err)
	}
	return OkResult(*p)
}

// ListHostProjects 列出记忆区项目绑定；sshHostId 可空。
func (s *Service) ListHostProjects(sshHostId string) ApiResult[[]model.HostProjectDO] {
	if s.notebook == nil {
		return ErrResult[[]model.HostProjectDO](errno.New(errno.CodeStoreFailed, "笔记本未就绪", ""))
	}
	list, err := s.notebook.ListHostProjects(sshHostId)
	if err != nil {
		return ErrResult[[]model.HostProjectDO](err)
	}
	if list == nil {
		list = []model.HostProjectDO{}
	}
	return OkResult(list)
}

// SaveHostProject 保存项目本地/远端目录绑定。
func (s *Service) SaveHostProject(in model.HostProjectDO) ApiResult[model.HostProjectDO] {
	if s.notebook == nil {
		return ErrResult[model.HostProjectDO](errno.New(errno.CodeStoreFailed, "笔记本未就绪", ""))
	}
	p, err := s.notebook.SaveHostProject(in)
	if err != nil {
		return ErrResult[model.HostProjectDO](err)
	}
	if s.radar != nil && p.NoteID != "" {
		s.radar.EmitNotebookNote(workbench.RadarOpUpdate, p.NoteID, "project-"+p.Name, p.Name, true)
	}
	return OkResult(*p)
}

// EnsureHostMemoryBook 幂等创建/复用 记忆区/{主机名}/ 主机记忆册。
func (s *Service) EnsureHostMemoryBook(sshHostId string) ApiResult[model.HostMemoryBookDO] {
	sshHostId = strings.TrimSpace(sshHostId)
	if sshHostId == "" {
		return ErrResult[model.HostMemoryBookDO](errno.New(errno.CodeInvalidArg, "sshHostId 为空", ""))
	}
	if s.notebook == nil {
		return ErrResult[model.HostMemoryBookDO](errno.New(errno.CodeStoreFailed, "笔记本未就绪", ""))
	}
	if s.sshHosts == nil {
		return ErrResult[model.HostMemoryBookDO](errno.New(errno.CodeStoreFailed, "主机服务未就绪", ""))
	}
	h, err := s.sshHosts.Get(sshHostId)
	if err != nil {
		return ErrResult[model.HostMemoryBookDO](err)
	}
	if h == nil {
		return ErrResult[model.HostMemoryBookDO](errno.New(errno.CodeNotFound, "主机不存在", sshHostId))
	}
	dir, noteID, created, err := s.notebook.EnsureHostMemoryBook(h.ID, h.Name, h.User, h.Host, h.Port)
	if err != nil {
		return ErrResult[model.HostMemoryBookDO](err)
	}
	return OkResult(model.HostMemoryBookDO{
		SSHHostID: h.ID,
		DirRel:    dir,
		NoteID:    noteID,
		Created:   created,
	})
}

// CreateNotebookFile 在目录下新建空笔记文件。
func (s *Service) CreateNotebookFile(parentRel, name string) ApiResult[model.NoteDO] {
	n, err := s.notebook.CreateNoteFile(parentRel, name)
	if err != nil {
		return ErrResult[model.NoteDO](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpCreate, []string{n.ID},
			workbench.RadarWriteNotebookCreateFile, n.Title, false)
		s.radar.EmitNotebookNote(workbench.RadarOpCreate, n.ID,
			workbench.RadarWriteNotebookCreateFile, n.Title, false)
	}
	return OkResult(*n)
}

func pathBaseLabel(rel string) string {
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if rel == "" {
		return ""
	}
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[i+1:]
	}
	return rel
}

// RevealNotebookWorkspace 在访达中打开笔记本工作区根目录。
func (s *Service) RevealNotebookWorkspace() ApiResult[bool] {
	p := s.notebook.WorkspacePath()
	if p == "" {
		return ErrResult[bool](errno.New(errno.CodeStoreFailed, "笔记本工作区未就绪", ""))
	}
	if err := os.MkdirAll(p, 0o700); err != nil {
		return ErrResult[bool](errno.Wrap(errno.CodeStoreFailed, "创建工作区失败", err))
	}
	return revealInFileManager(p, false)
}

func revealInFileManager(path string, selectFile bool) ApiResult[bool] {
	path = strings.TrimSpace(path)
	if path == "" {
		return ErrResult[bool](errno.New(errno.CodeInvalidArg, "路径为空", ""))
	}
	if _, err := os.Stat(path); err != nil {
		return ErrResult[bool](errno.Wrap(errno.CodeInvalidArg, "路径不存在", err))
	}
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		if selectFile {
			cmd = exec.Command("open", "-R", path)
		} else {
			cmd = exec.Command("open", path)
		}
	case "windows":
		if selectFile {
			cmd = exec.Command("explorer", "/select,", path)
		} else {
			cmd = exec.Command("explorer", path)
		}
	default:
		cmd = exec.Command("xdg-open", path)
		if selectFile {
			cmd = exec.Command("xdg-open", filepath.Dir(path))
		}
	}
	if err := cmd.Start(); err != nil {
		return ErrResult[bool](errno.Wrap(errno.CodeStoreFailed, "打开文件管理器失败", err))
	}
	return OkResult(true)
}

func dirVersionPayload(st notebook.DirVersionStatus) map[string]interface{} {
	commits := make([]map[string]interface{}, 0, len(st.Commits))
	for _, c := range st.Commits {
		commits = append(commits, map[string]interface{}{
			"hash": c.Hash, "short": c.Short, "subject": c.Subject, "when": c.When,
		})
	}
	return map[string]interface{}{
		"ok": true, "rel": st.Rel, "dir": st.Dir, "enabled": st.Enabled,
		"head": st.Head, "working": st.Working, "versions": commits, "total": len(commits),
	}
}

// NoteFileRevision 笔记文件在最近一层目录仓中的提交。未建仓时 enabled 为 false。
func (s *Service) NoteFileRevision(fileRel string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	rev, err := s.notebook.FileRevision(fileRel)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	return OkResult(map[string]interface{}{
		"rel": rev.Rel, "repo": rev.Repo, "enabled": rev.Enabled,
		"short": rev.Short, "dirty": rev.Dirty,
	})
}

// PackageNoteView 用共用 Vite 构建该笔记的 view 工程，写出同名目录里的页面。
func (s *Service) PackageNoteView(noteID, skill string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	ctx := s.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	out, err := s.notebook.PackageVueView(ctx, noteID, skill)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	if s.radar != nil {
		s.radar.EmitNotebookPath(workbench.RadarOpCreate, []string{out.HTML}, "package-note-view", out.HTML, false)
		s.radar.EmitNotebookNote(workbench.RadarOpUpdate, out.HTML, "package-note-view", out.HTML, false)
	}
	return OkResult(map[string]interface{}{
		"noteId": out.NoteID, "view": out.View, "html": out.HTML,
		"sourceRev": out.SourceRev, "bytes": out.Bytes, "seeded": out.Seeded,
	})
}

// DiffNoteFile 本件相对某版本的补丁（to 为空=当前工作区）。供弹窗版本栏点选。
func (s *Service) DiffNoteFile(noteRel, from string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	text, err := s.notebook.DiffFile(noteRel, from, "")
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	out := map[string]interface{}{"ok": true, "diff": text}
	if fd := agent.ParseUnifiedDiff(text); fd != nil {
		out["fileDiff"] = fd
	} else {
		out["empty"] = true
	}
	return OkResult(out)
}

// ListNoteVersions 列出该文件所属目录仓的版本。diff 仍只针对这个文件。
func (s *Service) ListNoteVersions(noteRel string, limit int) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	st, err := s.notebook.ListFileVersions(noteRel, limit)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	commits := make([]map[string]interface{}, 0, len(st.Commits))
	for _, c := range st.Commits {
		commits = append(commits, map[string]interface{}{
			"hash": c.Hash, "short": c.Short, "subject": c.Subject, "when": c.When,
		})
	}
	return OkResult(map[string]interface{}{
		"ok": true, "rel": st.Rel, "repo": st.Repo, "enabled": st.Enabled,
		"head": st.Head, "working": st.Working, "versions": commits, "total": len(commits),
	})
}

// ListDirVersions 列出笔记本目录版本。
func (s *Service) ListDirVersions(dirRel string, limit int) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	st, err := s.notebook.ListDirVersions(dirRel, limit)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	return OkResult(dirVersionPayload(st))
}

// MapDirVersionFlags 批量查询目录是否已启用版本（供侧栏 Ver 标签）。
func (s *Service) MapDirVersionFlags(dirRels []string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	flags := s.notebook.MapDirVersionFlags(dirRels)
	out := make(map[string]interface{}, len(flags)+1)
	out["ok"] = true
	mapped := make(map[string]interface{}, len(flags))
	for k, v := range flags {
		mapped[k] = v
	}
	out["flags"] = mapped
	return OkResult(out)
}

// EnableDirVersion 启用目录版本管理。
func (s *Service) EnableDirVersion(dirRel string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	st, err := s.notebook.EnableDirVersion(dirRel)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	return OkResult(dirVersionPayload(st))
}

// PinDirVersion 创建目录版本。
func (s *Service) PinDirVersion(dirRel, message string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	msg := strings.TrimSpace(message)
	if msg == "" {
		msg = "create_version"
	}
	ci, err := s.notebook.PinDirVersion(dirRel, msg)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	return OkResult(map[string]interface{}{
		"ok": true, "rel": strings.TrimSpace(dirRel),
		"version": map[string]interface{}{
			"hash": ci.Hash, "short": ci.Short, "subject": ci.Subject, "when": ci.When,
		},
	})
}

// RestoreDirVersion 回退目录版本。
func (s *Service) RestoreDirVersion(dirRel, hash, intent string) ApiResult[map[string]interface{}] {
	if s.notebook == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "笔记本未就绪", ""))
	}
	ci, err := s.notebook.RestoreDirVersion(dirRel, hash, intent)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	return OkResult(map[string]interface{}{
		"ok": true, "rel": strings.TrimSpace(dirRel),
		"restored": strings.TrimSpace(hash),
		"pinned": map[string]interface{}{
			"hash": ci.Hash, "short": ci.Short, "subject": ci.Subject, "when": ci.When,
		},
	})
}

// ListSkillVersions 兼容：技能目录版本。
func (s *Service) ListSkillVersions(skillName string, limit int) ApiResult[map[string]interface{}] {
	rel, err := notebook.SkillDirRel(skillName)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	out := s.ListDirVersions(rel, limit)
	if !out.Ok {
		return out
	}
	if out.Data == nil {
		out.Data = map[string]interface{}{}
	}
	out.Data["name"] = strings.TrimSpace(skillName)
	out.Data["noteId"] = notebook.SkillNoteID(strings.TrimSpace(skillName))
	out.Data["skill"] = strings.TrimSpace(skillName)
	return out
}

// SetSkillEvolve 开关 Skill 自进化。与 update_skill 共用 skill.Store：同一份 SKILL.md、同一次目录 pin。
func (s *Service) SetSkillEvolve(skillName string, on bool) ApiResult[map[string]interface{}] {
	name := strings.TrimSpace(skillName)
	if name == "" {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "skill 路径无效", skillName))
	}
	store := s.skillStore()
	if store == nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, "技能存储未就绪", name))
	}
	pkg, err := store.Get(name)
	if err != nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, err.Error(), name))
	}
	noteID := firstNonEmptyStr(pkg.NoteID, notebook.SkillNoteID(name))
	if docfmt.SelfEvolve(pkg.Content) == on {
		return OkResult(map[string]interface{}{
			"ok": true, "evolve": on, "noteId": noteID, "unchanged": true,
		})
	}
	saved, err := store.Put(name, skill.Patch{Content: docfmt.SetSelfEvolve(pkg.Content, on)})
	if err != nil {
		return ErrResult[map[string]interface{}](errno.New(errno.CodeInvalidArg, err.Error(), name))
	}
	noteID = firstNonEmptyStr(saved.NoteID, noteID)
	msg := "关闭自进化"
	if on {
		msg = "开启自进化"
	}
	ver, pinErr := store.Pin(name, msg)
	if s.radar != nil && noteID != "" {
		s.radar.EmitNotebookNote(workbench.RadarOpUpdate, noteID, "skill-evolve", name, false)
	}
	out := map[string]interface{}{
		"ok": true, "evolve": on, "noteId": noteID, "content": saved.Content,
	}
	if pinErr == nil && ver.Hash != "" {
		out["version"] = map[string]interface{}{"hash": ver.Hash, "message": ver.Message, "at": ver.At}
	}
	return OkResult(out)
}

// PinSkillVersion 兼容：创建技能目录版本。
func (s *Service) PinSkillVersion(skillName, message string) ApiResult[map[string]interface{}] {
	rel, err := notebook.SkillDirRel(skillName)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	out := s.PinDirVersion(rel, message)
	if out.Ok && out.Data != nil {
		out.Data["skill"] = strings.TrimSpace(skillName)
	}
	return out
}

// RestoreSkillVersion 兼容：回退技能目录。
func (s *Service) RestoreSkillVersion(skillName, hash, intent string) ApiResult[map[string]interface{}] {
	rel, err := notebook.SkillDirRel(skillName)
	if err != nil {
		return ErrResult[map[string]interface{}](err)
	}
	out := s.RestoreDirVersion(rel, hash, intent)
	if out.Ok && out.Data != nil {
		out.Data["skill"] = strings.TrimSpace(skillName)
		out.Data["noteId"] = notebook.SkillNoteID(strings.TrimSpace(skillName))
		if s.radar != nil {
			s.radar.EmitNotebookNote(workbench.RadarOpUpdate, notebook.SkillNoteID(strings.TrimSpace(skillName)), "workflow-"+strings.TrimSpace(skillName), skillName, true)
		}
	}
	return out
}
