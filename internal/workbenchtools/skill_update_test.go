package workbenchtools

import (
	"strings"
	"testing"

	"WWorkbench/internal/model"
)

func TestNormalizeSkillContent(t *testing.T) {
	a := "hello\r\nworld\r\n"
	b := "hello\nworld"
	if normalizeSkillContent(a) != normalizeSkillContent(b) {
		t.Fatalf("newline normalize mismatch: %q vs %q", normalizeSkillContent(a), normalizeSkillContent(b))
	}
	if normalizeSkillContent("  x  ") != "x" {
		t.Fatalf("trim failed")
	}
}

func TestTextAlreadyInSection(t *testing.T) {
	sec := "- [2026-11-15 09:00] 宏须带 session\n- [2026-11-15 09:01] 其它"
	if !textAlreadyInSection(sec, "宏须带 session") {
		t.Fatal("expected duplicate lesson detected")
	}
	if textAlreadyInSection(sec, "全新经验") {
		t.Fatal("new lesson should not count as present")
	}
	if textAlreadyInSection("（尚无沉淀；跑通或踩坑后 update_skill）", "任意") {
		t.Fatal("placeholder section should allow append")
	}
}

func TestDropResolvedLessons(t *testing.T) {
	sec := "- [2026-11-15 09:00] 证书校验失败时先看系统时间\n- [2026-11-15 09:01] 宏须带 session"
	next, dropped := dropResolvedLessons(sec, "证书校验失败")
	if len(dropped) != 1 || strings.Contains(next, "证书") || !strings.Contains(next, "宏须带 session") {
		t.Fatalf("next=%q dropped=%v", next, dropped)
	}
	if _, missed := dropResolvedLessons(sec, "失败"); len(missed) != 0 {
		t.Fatal("short needle must not delete")
	}
	if _, missed := dropResolvedLessons(sec, "全新问题不存在"); len(missed) != 0 {
		t.Fatal("unmatched resolve must not delete")
	}
}

func TestUpdateSkillReplaceSteps(t *testing.T) {
	a := UpdateSkillArgs{}
	if updateSkillReplaceSteps(a) {
		t.Fatal("empty steps")
	}
	b := UpdateSkillArgs{Steps: []model.WorkflowStepDO{{Action: "navigate"}}}
	if !updateSkillReplaceSteps(b) {
		t.Fatal("default replace when steps set")
	}
	f := false
	b.ReplaceSteps = &f
	if updateSkillReplaceSteps(b) {
		t.Fatal("explicit false")
	}
}
