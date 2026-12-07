package notebook

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"WWorkbench/internal/model"
)

const (
	// MemoryGroupName 记忆区目录名（分组 id 与目录名一致）。
	MemoryGroupName = "记忆区"
	// MemoryGroupID 与目录名相同。
	MemoryGroupID = MemoryGroupName
	// SeedMemoryNoteID 入门记忆笔记（相对工作区路径）。
	SeedMemoryNoteID = MemoryGroupName + "/怎么用记忆区.md"

)

// ContextHostIDs 从界面快照提取应匹配的 SSH/主机 id。
func ContextHostIDs(ctx model.AgentContextDO) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	add(ctx.HostID)
	for _, m := range ctx.Mentions {
		if m.Kind == "ssh" || m.Kind == "docker" {
			add(m.ID)
		}
	}
	// selectionBrief 形如 "ssh <id>" / "docker <id>" / "host <id>"
	brief := strings.ToLower(ctx.SelectionBrief)
	for _, prefix := range []string{"ssh ", "docker ", "host "} {
		if i := strings.Index(brief, prefix); i >= 0 {
			rest := strings.TrimSpace(ctx.SelectionBrief[i+len(prefix):])
			if tok := strings.Fields(rest); len(tok) > 0 {
				add(tok[0])
			}
		}
	}
	return out
}

// FormatMemoryFeedforward 把匹配的记忆笔记写入 Agent 前馈。只列标题、noteId 和路径约定，正文由 get_note 再读。
func FormatMemoryFeedforward(notes []model.NoteSummaryDO, contents map[string]string) string {
	if len(notes) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("- **记忆区**（优先当前主机册；与焦点绑定的事实/坑；动手前 get_note 读全文，勿凭印象改生产）:\n")
	for _, n := range notes {
		fmt.Fprintf(&b, "  · 「%s」 noteId=`%s`", trimRunes(n.Title, 48), n.ID)
		if n.SSHHostID != "" {
			fmt.Fprintf(&b, " ssh=`%s`", n.SSHHostID)
		}
		if n.ConnectionID != "" {
			fmt.Fprintf(&b, " db=`%s`", n.ConnectionID)
		}
		b.WriteByte('\n')
		if c, ok := contents[n.ID]; ok {
			if fm, _, ok := splitFrontmatterMap(c); ok {
				if lp := fmString(fm, "localPath"); lp != "" {
					fmt.Fprintf(&b, "    local=`%s`\n", lp)
				}
				if rp := fmString(fm, "remotePath"); rp != "" {
					fmt.Fprintf(&b, "    remote=`%s`\n", rp)
				}
			}
		}
	}
	return b.String()
}

func trimRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max]) + "…"
}

