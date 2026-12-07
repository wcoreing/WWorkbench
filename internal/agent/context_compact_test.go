package agent

import (
	"strings"
	"testing"

	"github.com/wcoreing/ningharness/history"
)

func TestFoldNoteKeepsRejectedToolError(t *testing.T) {
	msgs := []history.Msg{
		{Role: "user", Content: "查更新服务器"},
		{Role: "assistant", ToolCallsJSON: `[{"id":"c1","name":"shell_probe","arguments":"{}"}]`},
		{Role: "tool", ToolCallID: "c1", Content: `{"ok":false,"error":"112.13.123.15 超时"}`},
	}
	note := foldNote(msgs, nil, []int{2})
	if !strings.Contains(note, "已排除：") || !strings.Contains(note, "shell_probe") || !strings.Contains(note, "112.13.123.15 超时") {
		t.Fatalf("fold note missing rejected reason: %s", note)
	}
	if strings.Contains(note, "已排除：tool：") {
		t.Fatalf("tool name not resolved: %s", note)
	}
}
