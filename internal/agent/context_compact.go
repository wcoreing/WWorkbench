package agent

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/wcoreing/ningharness/history"
)

const (
	compactToolBudget    = 64000
	compactKeepTailTools = 4
	compactPathCap       = 8
)

// compactHistoryForModel 进模前的视图折叠，不改历史库。
// 单条超限留头尾；工具正文合计超过阈值时，较早的工具结果收成指针（原文仍在 resource）。
// 返回的 note 只在发生批量折叠时非空，内容由历史决定，便于前缀缓存稳定。
func compactHistoryForModel(msgs []history.Msg, skillIDs []string) ([]history.Msg, string) {
	if len(msgs) == 0 {
		return msgs, ""
	}
	out := make([]history.Msg, len(msgs))
	copy(out, msgs)
	for i := range out {
		if out[i].Role != "tool" {
			continue
		}
		if utf8.RuneCountInString(out[i].Content) > maxToolMsgRunes {
			out[i].Content = foldModelText(out[i].Content, "较早工具结果", 0)
		}
	}
	toolIdx := make([]int, 0)
	sum := 0
	for i, m := range out {
		if m.Role != "tool" {
			continue
		}
		toolIdx = append(toolIdx, i)
		sum += utf8.RuneCountInString(m.Content)
	}
	if sum <= compactToolBudget || len(toolIdx) <= compactKeepTailTools {
		return out, ""
	}
	cut := toolIdx[:len(toolIdx)-compactKeepTailTools]
	for _, i := range cut {
		out[i].Content = passportTool(out, i)
	}
	return out, foldNote(msgs, skillIDs, cut)
}

func passportTool(msgs []history.Msg, i int) string {
	name := toolNameAt(msgs, i)
	rid := resourceIDFrom(msgs[i])
	if rid != "" {
		return fmt.Sprintf("〔已折叠〕%s resource#%s 全文 recall_resource", name, rid)
	}
	return fmt.Sprintf("〔已折叠〕%s 全文已退出本轮；需要时按工具重读", name)
}

func toolNameAt(msgs []history.Msg, i int) string {
	id := strings.TrimSpace(msgs[i].ToolCallID)
	for j := i; j >= 0; j-- {
		if msgs[j].Role != "assistant" || strings.TrimSpace(msgs[j].ToolCallsJSON) == "" {
			continue
		}
		var specs []history.ToolCallSpec
		if json.Unmarshal([]byte(msgs[j].ToolCallsJSON), &specs) != nil {
			break
		}
		for _, sp := range specs {
			if id != "" && sp.ID == id && strings.TrimSpace(sp.Name) != "" {
				return sp.Name
			}
		}
		break
	}
	return "tool"
}

func resourceIDFrom(m history.Msg) string {
	if i := strings.Index(m.Content, "resource#"); i >= 0 {
		rest := m.Content[i+len("resource#"):]
		n := 0
		for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
			n++
		}
		if n > 0 {
			return rest[:n]
		}
	}
	ids := history.DecodeResourceIDs(m.ResourceIDsJSON)
	if len(ids) > 0 {
		return fmt.Sprintf("%d", ids[0])
	}
	return ""
}

func foldNote(msgs []history.Msg, skillIDs []string, cut []int) string {
	goal := ""
	for _, m := range msgs {
		if m.Role != "user" {
			continue
		}
		goal = clipRunes(history.ContentForUI(m.Content), 180)
		if goal != "" {
			break
		}
	}
	paths := filePaths(msgs)
	skills := make([]string, 0, len(skillIDs))
	for _, id := range skillIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			skills = append(skills, id)
		}
	}
	var b strings.Builder
	b.WriteString("〔上下文折叠〕较早工具结果已换成指针，原文用 recall_resource。不要把折叠正文当原文。")
	if goal != "" {
		b.WriteString("\n用户需求：")
		b.WriteString(goal)
	}
	if len(paths) > 0 {
		b.WriteString("\n涉及文件：")
		b.WriteString(strings.Join(paths, "、"))
		b.WriteString("。请 read_file 再读一遍。")
	}
	if len(skills) > 0 {
		b.WriteString("\n请重读 Skill：")
		b.WriteString(strings.Join(skills, "、"))
	} else {
		b.WriteString("\n请 get_skill 重读项目 Skill。")
	}
	if rejected := rejectedReasons(msgs, cut); rejected != "" {
		b.WriteString("\n已排除：")
		b.WriteString(rejected)
		b.WriteString("。不要换参数把这些失败再试一遍。")
	}
	return b.String()
}

func rejectedReasons(msgs []history.Msg, cut []int) string {
	var lines []string
	for _, i := range cut {
		if i < 0 || i >= len(msgs) || msgs[i].Role != "tool" {
			continue
		}
		errText := toolErrorText(msgs[i].Content)
		if errText == "" {
			continue
		}
		lines = append(lines, toolNameAt(msgs, i)+"："+clipRunes(errText, 80))
		if len(lines) >= 5 {
			break
		}
	}
	return strings.Join(lines, "；")
}

func toolErrorText(content string) string {
	i := strings.Index(content, "{")
	j := strings.LastIndex(content, "}")
	if i < 0 || j <= i {
		return ""
	}
	raw := content[i : j+1]
	if !strings.Contains(raw, `"ok":false`) && !strings.Contains(raw, `"ok": false`) {
		return ""
	}
	var probe struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(raw), &probe) != nil {
		return ""
	}
	return strings.TrimSpace(probe.Error)
}

func filePaths(msgs []history.Msg) []string {
	seen := map[string]struct{}{}
	var paths []string
	for _, m := range msgs {
		if m.Role != "assistant" || m.ToolCallsJSON == "" {
			continue
		}
		var specs []history.ToolCallSpec
		if json.Unmarshal([]byte(m.ToolCallsJSON), &specs) != nil {
			continue
		}
		for _, sp := range specs {
			switch sp.Name {
			case "read_file", "write_file", "edit", "grep":
			default:
				continue
			}
			var args struct {
				Path string `json:"path"`
			}
			if json.Unmarshal([]byte(sp.Arguments), &args) != nil {
				continue
			}
			p := strings.TrimSpace(args.Path)
			if p == "" {
				continue
			}
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	if len(paths) > compactPathCap {
		paths = paths[:compactPathCap]
	}
	return paths
}

func clipRunes(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if n <= 0 || len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
