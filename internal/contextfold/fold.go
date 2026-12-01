// Package contextfold 决定「哪些内容进模型」：流式输出留定位头与尾部，工具描述收成一句。
// 全文留在调用方的可再读位置（resource、终端 scrollback、日志源），不在这里写摘要。
package contextfold

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// ModelRunes 单条工具结果进模上限。低于 ningharness DefaultBudget.MaxMsgRunes（8000），
	// 给 WireTool 追加的 recall 行留余量，避免进模前再从头部裁掉尾部。
	ModelRunes = 7200
	// StreamRunes 流式字段（命令输出、日志）上限，给外层 JSON 键留余量。
	StreamRunes = 6000
	headRunes   = 480
	briefRunes  = 160
)

// Brief 工具描述收成一句。步骤与禁止项放在 get_agent_rules，不放进每轮重发的工具前缀。
func Brief(desc string) string {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return ""
	}
	runes := []rune(desc)
	cut := len(runes)
	for i, r := range runes {
		if r == '\n' || r == '。' || r == '！' || r == '？' {
			cut = i + 1
			break
		}
		if i >= briefRunes-1 {
			cut = briefRunes
			break
		}
	}
	out := strings.TrimSpace(string(runes[:cut]))
	if cut < len(runes) && !strings.HasSuffix(out, "。") && !strings.HasSuffix(out, "…") {
		out += "…"
	}
	return out
}

// FoldCommandOutput 一次性命令输出：定位头 + 正文头尾。超限时中间不保留。
func FoldCommandOutput(text, command string) string {
	text = takeTailBytes(text, 512*1024)
	if utf8.RuneCountInString(text) <= StreamRunes {
		return text
	}
	loc := "命令 " + clip(command, 80) + " · 一次性执行，中间不保留；可回放输出请改 shell_run + get_shell_output"
	return Fold(text, loc, StreamRunes, true)
}

// FoldLog 日志与容器日志：定位头 + 尾部（失败信息在尾部）。
func FoldLog(text, locator string) string {
	text = takeTailBytes(text, 64*1024)
	if utf8.RuneCountInString(text) <= StreamRunes {
		return text
	}
	return Fold(text, locator, StreamRunes, false)
}

// FoldShellPage 可见终端一页。超限时保留页头定位与页尾；更早历史仍用 offsetFromEnd 翻页。
func FoldShellPage(text, locator string) string {
	if utf8.RuneCountInString(text) <= StreamRunes {
		return text
	}
	return Fold(text, locator, StreamRunes, true)
}

// Fold 超限时保留 locator、可选正文头、省略说明与尾部。结果不超过 limit 个字。
func Fold(text, locator string, limit int, withHead bool) string {
	text = strings.TrimRight(text, "\n")
	if limit <= 0 {
		limit = ModelRunes
	}
	locator = clip(strings.TrimSpace(locator), 180)
	total := utf8.RuneCountInString(text)
	if total == 0 {
		return locator
	}
	if locator == "" && total <= limit {
		return text
	}
	if locator != "" && utf8.RuneCountInString(locator)+1+total <= limit {
		return locator + "\n" + text
	}
	note := fmt.Sprintf("…(中间已省略，全文 %d 字，保留尾部)", total)
	fixed := utf8.RuneCountInString(note)
	if locator != "" {
		fixed += utf8.RuneCountInString(locator) + 1
	}
	remain := limit - fixed - 2
	if remain < 200 {
		remain = 200
	}
	runes := []rune(text)
	headN := 0
	if withHead {
		headN = headRunes
		if headN > remain/4 {
			headN = remain / 4
		}
		if headN > len(runes) {
			headN = len(runes)
		}
	}
	tailN := remain - headN
	if tailN < 1 {
		tailN = 1
	}
	if tailN > len(runes) {
		tailN = len(runes)
	}
	if headN > 0 && headN+tailN >= len(runes) {
		headN = 0
	}
	var b strings.Builder
	if locator != "" {
		b.WriteString(locator)
		b.WriteByte('\n')
	}
	if headN > 0 {
		b.WriteString(string(runes[:headN]))
		b.WriteByte('\n')
	}
	b.WriteString(note)
	b.WriteByte('\n')
	tail := string(runes[len(runes)-tailN:])
	b.WriteString(tail)
	out := b.String()
	if extra := utf8.RuneCountInString(out) - limit; extra > 0 {
		tr := []rune(tail)
		if extra < len(tr) {
			out = strings.TrimSuffix(out, tail) + string(tr[extra:])
		}
	}
	return out
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if n <= 0 || len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func takeTailBytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	s = s[len(s)-max:]
	for len(s) > 0 && !utf8.RuneStart(s[0]) {
		s = s[1:]
	}
	return s
}
