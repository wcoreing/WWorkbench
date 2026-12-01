package mcpserver

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
)

// CursorJobAPI 本机出队读写面（Web 入队与 MCP 工具共用 Store）。
type CursorJobAPI interface {
	EnqueueCursorJob(j model.CursorJobDO) (model.CursorJobDO, error)
	ListCursorJobs(status string, limit int) ([]model.CursorJobDO, error)
	GetCursorJob(id string) (model.CursorJobDO, error)
	ListWorkbenchProjects() ([]model.WorkbenchProjectDO, error)
}

// 编译期确认 Store 满足接口。
var _ CursorJobAPI = (*store.Store)(nil)

func mountCursorJobRoutes(mux *http.ServeMux, api CursorJobAPI) {
	if mux == nil || api == nil {
		return
	}
	mux.HandleFunc("GET /cursor-queue", serveCursorQueuePage)
	mux.HandleFunc("GET /cursor-queue/", serveCursorQueuePage)
	mux.HandleFunc("GET /v1/cursor-jobs", func(w http.ResponseWriter, r *http.Request) {
		handleListCursorJobs(w, r, api)
	})
	mux.HandleFunc("POST /v1/cursor-jobs", func(w http.ResponseWriter, r *http.Request) {
		handleEnqueueCursorJob(w, r, api)
	})
	mux.HandleFunc("GET /v1/cursor-jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		handleGetCursorJob(w, r, api)
	})
	mux.HandleFunc("GET /v1/cursor-projects", func(w http.ResponseWriter, r *http.Request) {
		handleListCursorProjects(w, r, api)
	})
}

type enqueueCursorJobBody struct {
	Text         string   `json:"text"`
	ProjectID    string   `json:"projectId"`
	ID           string   `json:"id"` // 同 projectId
	LocalPath    string   `json:"localPath"`
	TranscriptID string   `json:"transcriptId"`
	WindowID     string   `json:"windowId"`
	X            *float64 `json:"x"`
	Y            *float64 `json:"y"`
	Intent       string   `json:"intent"`
	Source       string   `json:"source"`
}

func handleEnqueueCursorJob(w http.ResponseWriter, r *http.Request, api CursorJobAPI) {
	writeJSONHeaders(w, r)
	var in enqueueCursorJobBody
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": "invalid json"})
		return
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": "text required"})
		return
	}
	projectID := strings.TrimSpace(in.ProjectID)
	if projectID == "" {
		projectID = strings.TrimSpace(in.ID)
	}
	localPath := strings.TrimSpace(in.LocalPath)
	if projectID == "" && localPath == "" {
		if projects, err := api.ListWorkbenchProjects(); err == nil && len(projects) == 1 {
			projectID = projects[0].ID
			localPath = projects[0].LocalPath
		}
	}
	if projectID == "" && localPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"ok": false, "error": "projectId or localPath required (or keep exactly one workbench project)",
		})
		return
	}
	if projectID != "" && localPath == "" {
		// 尽力补 localPath：从项目列表找
		if projects, err := api.ListWorkbenchProjects(); err == nil {
			for _, p := range projects {
				if p.ID == projectID {
					localPath = p.LocalPath
					break
				}
			}
		}
	}
	source := strings.TrimSpace(in.Source)
	if source == "" {
		source = "web"
	}
	j, err := api.EnqueueCursorJob(model.CursorJobDO{
		ProjectID: projectID, LocalPath: localPath, TranscriptID: strings.TrimSpace(in.TranscriptID),
		Text: text, Intent: strings.TrimSpace(in.Intent), WindowID: strings.TrimSpace(in.WindowID),
		ClickX: in.X, ClickY: in.Y, Source: source,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"ok": true, "job": j,
		"note": "queued; cloud Redis+Streams wakes Mac Worker (or process_cursor_job)",
	})
}

func handleListCursorJobs(w http.ResponseWriter, r *http.Request, api CursorJobAPI) {
	writeJSONHeaders(w, r)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := api.ListCursorJobs(status, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "jobs": list, "n": len(list)})
}

func handleGetCursorJob(w http.ResponseWriter, r *http.Request, api CursorJobAPI) {
	writeJSONHeaders(w, r)
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": "id required"})
		return
	}
	j, err := api.GetCursorJob(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "job": j})
}

func handleListCursorProjects(w http.ResponseWriter, r *http.Request, api CursorJobAPI) {
	writeJSONHeaders(w, r)
	list, err := api.ListWorkbenchProjects()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	out := make([]map[string]string, 0, len(list))
	for _, p := range list {
		out = append(out, map[string]string{
			"id": p.ID, "name": p.Name, "localPath": p.LocalPath,
		})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "projects": out, "n": len(out)})
}

func writeJSONHeaders(w http.ResponseWriter, r *http.Request) {
	writeRestrictedCORS(w, r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
