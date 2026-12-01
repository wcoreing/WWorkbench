package homeclient

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"WWorkbench/internal/model"
)

// EnqueueCursorJob 公网入队（wwb-home）。
func (c *Client) EnqueueCursorJob(j model.CursorJobDO) (model.CursorJobDO, error) {
	var out struct {
		Job model.CursorJobDO `json:"job"`
	}
	body := map[string]any{
		"text": j.Text, "projectId": j.ProjectID, "localPath": j.LocalPath,
		"transcriptId": j.TranscriptID, "windowId": j.WindowID,
		"intent": j.Intent, "source": j.Source, "x": j.ClickX, "y": j.ClickY,
	}
	if err := c.do(http.MethodPost, "/v1/cursor-jobs", body, &out); err != nil {
		return j, err
	}
	return out.Job, nil
}

// ListCursorJobs 列云端出队。
func (c *Client) ListCursorJobs(status string, limit int) ([]model.CursorJobDO, error) {
	q := "/v1/cursor-jobs?limit=" + strconv.Itoa(limit)
	if s := strings.TrimSpace(status); s != "" {
		q += "&status=" + url.QueryEscape(s)
	}
	var out struct {
		Jobs []model.CursorJobDO `json:"jobs"`
	}
	if err := c.do(http.MethodGet, q, nil, &out); err != nil {
		return nil, err
	}
	if out.Jobs == nil {
		out.Jobs = []model.CursorJobDO{}
	}
	return out.Jobs, nil
}

// GetCursorJob 取单条云端出队。
func (c *Client) GetCursorJob(id string) (model.CursorJobDO, error) {
	var out struct {
		Job model.CursorJobDO `json:"job"`
	}
	if err := c.do(http.MethodGet, "/v1/cursor-jobs/"+url.PathEscape(strings.TrimSpace(id)), nil, &out); err != nil {
		return model.CursorJobDO{}, err
	}
	return out.Job, nil
}

// ClaimCursorJob pending → running。
func (c *Client) ClaimCursorJob(id, device string) (model.CursorJobDO, error) {
	var out struct {
		Job model.CursorJobDO `json:"job"`
	}
	path := "/v1/cursor-jobs/" + url.PathEscape(strings.TrimSpace(id)) + "/claim"
	if err := c.do(http.MethodPost, path, map[string]any{"device": device}, &out); err != nil {
		return model.CursorJobDO{}, err
	}
	if out.Job.ID == "" {
		return model.CursorJobDO{}, fmt.Errorf("claim 返回空任务")
	}
	return out.Job, nil
}

// FinishCursorJob 写云端回执。
func (c *Client) FinishCursorJob(id, status, reply, errMsg string) (model.CursorJobDO, error) {
	var out struct {
		Job model.CursorJobDO `json:"job"`
	}
	path := "/v1/cursor-jobs/" + url.PathEscape(strings.TrimSpace(id)) + "/finish"
	if err := c.do(http.MethodPost, path, map[string]any{
		"status": status, "reply": reply, "error": errMsg,
	}, &out); err != nil {
		return model.CursorJobDO{}, err
	}
	return out.Job, nil
}

// CursorQueueURL 公网入队页（需拼 ?token=）。
func (c *Client) CursorQueueURL() string {
	if c == nil || c.BaseURL == "" {
		return ""
	}
	return strings.TrimRight(c.BaseURL, "/") + "/cursor-queue"
}
