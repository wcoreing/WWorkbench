package mcpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
)

func TestCursorJobsHTTPEnqueueListGet(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(filepath.Join(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p, err := st.SaveWorkbenchProject(model.WorkbenchProjectDO{
		Name: "demo", LocalPath: filepath.Join(dir, "proj"),
	})
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mountCursorJobRoutes(mux, st)
	h := withAuth("secret", mux)

	body, _ := json.Marshal(map[string]interface{}{
		"text": "hello from web", "projectId": p.ID, "source": "web",
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/cursor-jobs", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("enqueue status=%d body=%s", rr.Code, rr.Body.String())
	}
	var enq map[string]interface{}
	_ = json.Unmarshal(rr.Body.Bytes(), &enq)
	job, _ := enq["job"].(map[string]interface{})
	id, _ := job["id"].(string)
	if id == "" {
		t.Fatalf("no id: %v", enq)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/cursor-jobs?status=pending", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/cursor-jobs/"+id, nil)
	req.Header.Set("Authorization", "Bearer secret")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("get %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/cursor-queue?token=secret", nil)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte("Cursor 出队")) {
		t.Fatalf("page %d", rr.Code)
	}
}
