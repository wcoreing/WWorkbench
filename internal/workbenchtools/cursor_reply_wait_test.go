package workbenchtools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScanCursorReplyAfter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.jsonl")
	body := strings.Join([]string{
		`{"role":"user","message":{"content":[{"type":"text","text":"<user_query>\n你好\n</user_query>"}]}}`,
		`{"role":"assistant","message":{"content":[{"type":"text","text":"嗨"}]}}`,
		`{"role":"assistant","message":{"content":[{"type":"tool_use","name":"Shell"}]}}`,
		`{"type":"turn_ended","status":"success"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := scanCursorReplyAfter(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if snap.LineCount != 4 || !snap.TurnEnded {
		t.Fatalf("snap=%+v", snap)
	}
	if len(snap.Replies) != 1 || snap.Replies[0] != "嗨" {
		t.Fatalf("replies=%v", snap.Replies)
	}
	line, found, err := findLastUserLineContaining(path, "你好")
	if err != nil || !found || line != 1 {
		t.Fatalf("line=%d found=%v err=%v", line, found, err)
	}
}

func TestWaitCursorReplyPollsForUserMarker(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, "app")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	tid := "cccccccc-cccc-cccc-cccc-cccccccccccc"
	slugs := cursorProjectSlugCandidates(proj)
	trDir := filepath.Join(home, ".cursor", "projects", slugs[0], "agent-transcripts", tid)
	if err := os.MkdirAll(trDir, 0o755); err != nil {
		t.Fatal(err)
	}
	jsonl := filepath.Join(trDir, tid+".jsonl")
	if err := os.WriteFile(jsonl, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(250 * time.Millisecond)
		f, err := os.OpenFile(jsonl, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		defer f.Close()
		_, _ = f.WriteString(`{"role":"user","message":{"content":[{"type":"text","text":"<user_query>\n能收到吗\n</user_query>"}]}}` + "\n")
		_, _ = f.WriteString(`{"role":"assistant","message":{"content":[{"type":"text","text":"能"}]}}` + "\n")
		_, _ = f.WriteString(`{"type":"turn_ended","status":"success"}` + "\n")
	}()

	raw, _ := json.Marshal(map[string]interface{}{
		"localPath":         proj,
		"transcriptId":      tid,
		"afterUserContains": "能收到吗",
		"timeoutMs":         5000,
		"pollMs":            100,
	})
	res := toolWaitCursorReply(context.Background(), nil, raw)
	if !res.OK {
		t.Fatalf("fail: %s", res.Error)
	}
	var out map[string]interface{}
	_ = json.Unmarshal(res.Data, &out)
	if out["ready"] != true {
		t.Fatalf("out=%v", out)
	}
	reply, _ := out["reply"].(string)
	if !strings.Contains(reply, "能") {
		t.Fatalf("reply=%q", reply)
	}
}

func TestWaitCursorReplyPollsUntilTurnEnded(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, "app")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	tid := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	slugs := cursorProjectSlugCandidates(proj)
	trDir := filepath.Join(home, ".cursor", "projects", slugs[0], "agent-transcripts", tid)
	if err := os.MkdirAll(trDir, 0o755); err != nil {
		t.Fatal(err)
	}
	jsonl := filepath.Join(trDir, tid+".jsonl")
	if err := os.WriteFile(jsonl, []byte(`{"role":"user","message":{"content":[{"type":"text","text":"ping"}]}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		f, err := os.OpenFile(jsonl, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		defer f.Close()
		_, _ = f.WriteString(`{"role":"assistant","message":{"content":[{"type":"text","text":"pong"}]}}` + "\n")
		_, _ = f.WriteString(`{"type":"turn_ended","status":"success"}` + "\n")
	}()

	raw, _ := json.Marshal(map[string]interface{}{
		"localPath":         proj,
		"transcriptId":      tid,
		"afterUserContains": "ping",
		"timeoutMs":         5000,
		"pollMs":            100,
	})
	res := toolWaitCursorReply(context.Background(), nil, raw)
	if !res.OK {
		t.Fatalf("fail: %s", res.Error)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(res.Data, &out); err != nil {
		t.Fatal(err)
	}
	if out["ready"] != true || out["timedOut"] != false {
		t.Fatalf("out=%v", out)
	}
	reply, _ := out["reply"].(string)
	if !strings.Contains(reply, "pong") {
		t.Fatalf("reply=%v", out["reply"])
	}
}
