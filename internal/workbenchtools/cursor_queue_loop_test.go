package workbenchtools

import (
	"os"
	"path/filepath"
	"testing"

	"WWorkbench/internal/model"
)

func TestFindLastUserLineContainingForAntiLoop(t *testing.T) {
	dir := t.TempDir()
	jsonl := filepath.Join(dir, "t.jsonl")
	body := `{"role":"user","message":{"content":[{"type":"text","text":"我的测试"}]}}` + "\n" +
		`{"role":"assistant","message":{"content":[{"type":"text","text":"收到"}]}}` + "\n"
	if err := os.WriteFile(jsonl, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	line, found, err := findLastUserLineContaining(jsonl, "我的测试")
	if err != nil {
		t.Fatal(err)
	}
	if !found || line != 1 {
		t.Fatalf("want found line=1, got found=%v line=%d", found, line)
	}
	_, found2, err := findLastUserLineContaining(jsonl, "不存在的正文")
	if err != nil {
		t.Fatal(err)
	}
	if found2 {
		t.Fatal("unexpected found")
	}
}

func TestCursorJobAlreadyDeliveredIgnoresHistoricalSameText(t *testing.T) {
	dir := t.TempDir()
	// 模拟真实 agent-transcripts 目录布局：…/agent-transcripts/<id>/<id>.jsonl
	id := "hist-hello"
	trDir := filepath.Join(dir, "agent-transcripts", id)
	if err := os.MkdirAll(trDir, 0o755); err != nil {
		t.Fatal(err)
	}
	jsonl := filepath.Join(trDir, id+".jsonl")
	// 历史「你好」已 turn_ended；后面还有别的用户消息
	body := `{"role":"user","message":{"content":[{"type":"text","text":"你好"}]}}` + "\n" +
		`{"role":"assistant","message":{"content":[{"type":"text","text":"旧回复"}]}}` + "\n" +
		`{"type":"turn_ended"}` + "\n" +
		`{"role":"user","message":{"content":[{"type":"text","text":"别的话"}]}}` + "\n" +
		`{"role":"assistant","message":{"content":[{"type":"text","text":"ok"}]}}` + "\n" +
		`{"type":"turn_ended"}` + "\n"
	if err := os.WriteFile(jsonl, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	// 无法走 resolveLiveCursorTranscript（依赖 ~/.cursor）；直接测判定辅助逻辑
	line, found, err := findLastUserLineContaining(jsonl, "你好")
	if err != nil || !found || line != 1 {
		t.Fatalf("hist match: found=%v line=%d err=%v", found, line, err)
	}
	last, err := findLastUserLine(jsonl)
	if err != nil || last != 4 {
		t.Fatalf("last user want 4 got %d err=%v", last, err)
	}
	if line == last {
		t.Fatal("historical 你好 should not be last user")
	}
	snap, err := scanCursorReplyAfter(jsonl, line)
	if err != nil {
		t.Fatal(err)
	}
	if !snap.TurnEnded {
		t.Fatal("historical turn should have ended")
	}
	_ = model.CursorJobDO{Text: "你好"}
}

func TestCursorJobAlreadyDeliveredInFlightLatestUser(t *testing.T) {
	dir := t.TempDir()
	jsonl := filepath.Join(dir, "inflight.jsonl")
	body := `{"role":"user","message":{"content":[{"type":"text","text":"旧"}]}}` + "\n" +
		`{"type":"turn_ended"}` + "\n" +
		`{"role":"user","message":{"content":[{"type":"text","text":"你好"}]}}` + "\n"
	if err := os.WriteFile(jsonl, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	line, found, err := findLastUserLineContaining(jsonl, "你好")
	if err != nil || !found {
		t.Fatal(err)
	}
	last, err := findLastUserLine(jsonl)
	if err != nil || line != last {
		t.Fatalf("want latest user match line=%d last=%d", line, last)
	}
	snap, err := scanCursorReplyAfter(jsonl, line)
	if err != nil {
		t.Fatal(err)
	}
	if snap.TurnEnded {
		t.Fatal("in-flight should not be turn_ended")
	}
}
