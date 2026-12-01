package app

import (
	"strings"

	"WWorkbench/internal/model"
	"WWorkbench/internal/store"
	"WWorkbench/internal/workbenchtools"
)

// GetContextBill 当前舞台项目的上下文账单（含旁问原文，只给人看）。
func (s *Service) GetContextBill() ApiResult[model.ContextBillDO] {
	if s == nil || s.store == nil {
		return OkResult(model.ContextBillDO{Pins: []model.ContextBillItemDO{}, Asides: []model.ContextBillItemDO{}})
	}
	id, _ := s.store.GetAppSetting(store.SettingLastWorkbenchProjectID)
	return OkResult(workbenchtools.LoadContextBill(s.store, strings.TrimSpace(id)))
}

// MutateContextBill 钉约束、记旁问或清焦点。action=pin|aside|set_focus|clear_focus|unpin。
func (s *Service) MutateContextBill(action, text, id string) ApiResult[model.ContextBillDO] {
	if s == nil || s.store == nil {
		return ErrResult[model.ContextBillDO](errAgentNotReady())
	}
	projectID, _ := s.store.GetAppSetting(store.SettingLastWorkbenchProjectID)
	bill, err := workbenchtools.MutateContextBill(s.store, strings.TrimSpace(projectID), action, text, id)
	if err != nil {
		return ErrResult[model.ContextBillDO](err)
	}
	return OkResult(bill)
}
