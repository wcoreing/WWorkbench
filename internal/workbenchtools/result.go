package workbenchtools

import (
	"encoding/json"
	"strings"
)

// ToolResult 工具执行统一结果（Agent / 未来 MCP 共用）。
type ToolResult struct {
	OK             bool            `json:"ok"`
	Data           json.RawMessage `json:"data,omitempty"`
	Error          string          `json:"error,omitempty"`
	Input          string          `json:"input,omitempty"`
	Hint           string          `json:"hint,omitempty"`
	NeedsConfirm   bool            `json:"needsConfirm,omitempty"`
	NeedsChoice    bool            `json:"needsChoice,omitempty"`
	PendingID      string          `json:"pendingId,omitempty"`
	ConfirmSummary string          `json:"confirmSummary,omitempty"`
}

// OKData 构造成功结果。
func OKData(v interface{}) ToolResult {
	b, _ := json.Marshal(v)
	return ToolResult{OK: true, Data: b}
}

// Fail 构造失败结果。
func Fail(msg string) ToolResult {
	return ToolResult{OK: false, Error: msg}
}

// FailGuide 失败结果带入参回显和下一步。模型据此改动作，而不是换参数重试。
func FailGuide(reason, input, hint string) ToolResult {
	return ToolResult{
		OK:    false,
		Error: strings.TrimSpace(reason),
		Input: strings.TrimSpace(input),
		Hint:  strings.TrimSpace(hint),
	}
}

// Confirm 构造待确认结果。
func Confirm(pendingID, summary string, preview interface{}) ToolResult {
	b, _ := json.Marshal(preview)
	return ToolResult{
		OK:             true,
		NeedsConfirm:   true,
		PendingID:      pendingID,
		ConfirmSummary: summary,
		Data:           b,
	}
}

// Choice 构造待用户点选结果（offer_choices）。
func Choice(summary string, payload interface{}) ToolResult {
	b, _ := json.Marshal(payload)
	return ToolResult{
		OK:             true,
		NeedsChoice:    true,
		ConfirmSummary: summary,
		Data:           b,
	}
}
