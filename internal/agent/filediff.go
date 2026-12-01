package agent

import (
	"encoding/json"
	"strings"

	"WWorkbench/internal/model"
	"WWorkbench/internal/workbenchtools"

	"github.com/wcoreing/ningharness/history"
)

const maxDiffLines = 160

// fileDiffFromToolResult 从工具结果的 data.diff（unified diff）抽出对话框用的行级对照。
func fileDiffFromToolResult(result workbenchtools.ToolResult) *model.FileDiff {
	if !result.OK || len(result.Data) == 0 {
		return nil
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal(result.Data, &payload) != nil {
		return nil
	}
	raw, ok := payload["diff"]
	if !ok {
		return nil
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return nil
	}
	return ParseUnifiedDiff(text)
}

func fileDiffFromHistoryContent(content string) *model.FileDiff {
	content = strings.TrimSpace(content)
	content, _ = history.SplitImageRefs(content)
	if i := strings.Index(content, "\n〔resource#"); i >= 0 {
		content = strings.TrimSpace(content[:i])
	} else if i := strings.Index(content, "〔resource#"); i >= 0 {
		content = strings.TrimSpace(content[:i])
	}
	var tr workbenchtools.ToolResult
	if json.Unmarshal([]byte(content), &tr) != nil {
		return nil
	}
	return fileDiffFromToolResult(tr)
}

func putFileDiff(payload map[string]interface{}, result workbenchtools.ToolResult) {
	if fd := fileDiffFromToolResult(result); fd != nil {
		payload["fileDiff"] = fd
	}
}

// ParseUnifiedDiff 把 git diff 收成对话框用的行级对照。无增删时返回 nil。
func ParseUnifiedDiff(raw string) *model.FileDiff {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var path string
	var lines []model.FileDiffLine
	add, del := 0, 0
	for _, line := range strings.Split(raw, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			if path == "" {
				path = gitDiffPath(line)
			}
		case strings.HasPrefix(line, "index "), strings.HasPrefix(line, "--- "), strings.HasPrefix(line, "+++ "), strings.HasPrefix(line, "\\"):
			if path == "" && strings.HasPrefix(line, "+++ ") {
				path = strings.TrimPrefix(strings.TrimPrefix(line, "+++ "), "b/")
			}
		case strings.HasPrefix(line, "@@"):
			lines = append(lines, model.FileDiffLine{Kind: "skip", Text: line})
		case strings.HasPrefix(line, "+"):
			add++
			lines = append(lines, model.FileDiffLine{Kind: "add", Text: line[1:]})
		case strings.HasPrefix(line, "-"):
			del++
			lines = append(lines, model.FileDiffLine{Kind: "del", Text: line[1:]})
		case strings.HasPrefix(line, " "):
			lines = append(lines, model.FileDiffLine{Kind: "eq", Text: line[1:]})
		}
	}
	if add == 0 && del == 0 {
		return nil
	}
	if len(lines) > maxDiffLines {
		lines = append(lines[:maxDiffLines-1], model.FileDiffLine{Kind: "skip", Text: "…"})
	}
	if strings.TrimSpace(path) == "" {
		path = "SKILL.md"
	}
	return &model.FileDiff{Path: path, Add: add, Del: del, Lines: lines}
}

func gitDiffPath(line string) string {
	const mark = " b/"
	i := strings.LastIndex(line, mark)
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(line[i+len(mark):])
}
