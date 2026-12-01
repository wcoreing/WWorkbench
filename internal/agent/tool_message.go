package agent

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"WWorkbench/internal/contextfold"
	"WWorkbench/internal/workbenchtools"
)

// maxToolMsgRunes 进模单条上限，与 contextfold.ModelRunes 对齐（低于 history 的 8000，避免再从头部裁掉尾部）。
const maxToolMsgRunes = contextfold.ModelRunes

// formatToolMessage 本轮工具结果进模正文。超限留头尾，全文用 resource# 再读。
func formatToolMessage(result workbenchtools.ToolResult, resourceID int64) string {
	body, err := json.Marshal(result)
	if err != nil {
		body = []byte(`{"ok":false,"error":"marshal tool result"}`)
	}
	return foldModelText(string(body), "工具结果", resourceID)
}

// fileToolMessage 读文件与搜索的正文折叠。其它工具走 formatToolMessage，同一条头尾合同。
func fileToolMessage(toolName string, result workbenchtools.ToolResult, resourceID int64) (string, bool) {
	if !result.OK || (toolName != "read_file" && toolName != "grep") {
		return "", false
	}
	text := fileToolText(result.Data)
	n := utf8.RuneCountInString(text)
	loc := ""
	if n > maxToolMsgRunes {
		loc = fmt.Sprintf("文件进模：磁盘全文仍在，共 %d 字", n)
	}
	return foldModelText(text, loc, resourceID), true
}

func foldModelText(text, locator string, resourceID int64) string {
	suffix := ""
	if resourceID > 0 {
		suffix = fmt.Sprintf("\n〔resource#%d〕", resourceID)
	}
	budget := maxToolMsgRunes - utf8.RuneCountInString(suffix)
	if budget < 1000 {
		budget = 1000
	}
	if utf8.RuneCountInString(text) > budget {
		text = contextfold.Fold(text, locator, budget, true)
	} else if locator != "" && utf8.RuneCountInString(locator)+1+utf8.RuneCountInString(text) <= budget {
		text = locator + "\n" + text
	}
	return text + suffix
}

func fileToolText(data json.RawMessage) string {
	if len(data) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(data, &s) == nil {
		return s
	}
	return string(data)
}

// meaningfulSummary 落盘/UI 用短摘要（禁止一律 "ok"）。
func meaningfulSummary(toolName string, result workbenchtools.ToolResult) string {
	if result.NeedsConfirm {
		if result.ConfirmSummary != "" {
			return result.ConfirmSummary
		}
		return toolName + " 待确认"
	}
	if result.NeedsChoice {
		if result.ConfirmSummary != "" {
			return result.ConfirmSummary
		}
		return toolName + " 待选择"
	}
	if !result.OK {
		if result.Error != "" {
			return result.Error
		}
		return toolName + " 失败"
	}
	n := utf8.RuneCountInString(string(result.Data))
	if n == 0 {
		return toolName + " ok"
	}
	if n <= 80 {
		return toolName + " · " + string(result.Data)
	}
	return fmt.Sprintf("%s · %d字", toolName, n)
}
