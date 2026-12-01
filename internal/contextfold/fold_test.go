package contextfold

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFoldKeepsTail(t *testing.T) {
	body := strings.Repeat("行\n", 4000) + "TAIL_MARK"
	got := Fold(body, "定位", StreamRunes, true)
	if !strings.HasSuffix(got, "TAIL_MARK") {
		t.Fatalf("tail missing: %s", got[len(got)-40:])
	}
	if !strings.Contains(got, "中间已省略") {
		t.Fatal("expected omit note")
	}
	if utf8.RuneCountInString(got) > StreamRunes {
		t.Fatalf("over budget: %d", utf8.RuneCountInString(got))
	}
}

func TestFoldLogDropsHead(t *testing.T) {
	body := "HEAD_MARK\n" + strings.Repeat("x", 20000) + "\nERR"
	got := FoldLog(body, "日志 demo")
	if strings.Contains(got, "HEAD_MARK") {
		t.Fatal("log fold should not keep the file head")
	}
	if !strings.HasSuffix(got, "ERR") {
		t.Fatalf("log tail missing: %s", got[len(got)-20:])
	}
}

func TestBriefFirstSentence(t *testing.T) {
	got := Brief("打开终端。禁止改用别的 Shell。")
	if got != "打开终端。" {
		t.Fatalf("got %q", got)
	}
}
