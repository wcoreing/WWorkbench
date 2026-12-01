package agent

import (
	"testing"

	"WWorkbench/internal/workbenchtools"
)

func TestParseUnifiedDiff(t *testing.T) {
	raw := "" +
		"diff --git a/项目/示例/SKILL.md b/项目/示例/SKILL.md\n" +
		"--- a/项目/示例/SKILL.md\n" +
		"+++ b/项目/示例/SKILL.md\n" +
		"@@ -1,3 +1,3 @@\n" +
		" 保持\n" +
		"-旧坑\n" +
		"+稳定做法\n"
	res := workbenchtools.OKData(map[string]string{"diff": raw})
	fd := fileDiffFromToolResult(res)
	if fd == nil {
		t.Fatal("expected diff")
	}
	if fd.Path != "项目/示例/SKILL.md" || fd.Add != 1 || fd.Del != 1 {
		t.Fatalf("path=%s add=%d del=%d", fd.Path, fd.Add, fd.Del)
	}
	if len(fd.Lines) != 4 || fd.Lines[1].Kind != "eq" || fd.Lines[2].Kind != "del" || fd.Lines[3].Text != "稳定做法" {
		t.Fatalf("lines=%+v", fd.Lines)
	}
}
