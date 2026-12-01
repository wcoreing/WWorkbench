package app

import (
	"strings"

	"WWorkbench/internal/errno"
	"WWorkbench/internal/model"
	"WWorkbench/internal/workbenchtools"
)

// ListTaskBoard 当前项目的任务板：执行中、等待回答、等待审查、受阻。
func (s *Service) ListTaskBoard() ApiResult[[]model.TaskBoardItemDO] {
	if s == nil || s.toolsRegistry == nil || s.toolsRegistry.Deps() == nil {
		return OkResult([]model.TaskBoardItemDO{})
	}
	return OkResult(workbenchtools.ListTaskBoard(s.toolsRegistry.Deps()))
}

// AckTaskLane 人在任务板上点继续。授权范围不变，看门狗记录清掉。
func (s *Service) AckTaskLane(episodeID string) ApiResult[model.TaskBoardItemDO] {
	if s == nil || s.toolsRegistry == nil || s.toolsRegistry.Deps() == nil {
		return ErrResult[model.TaskBoardItemDO](errno.New(errno.CodeInvalidArg, "工具注册表未就绪", ""))
	}
	item, err := workbenchtools.AckTaskLane(s.toolsRegistry.Deps(), strings.TrimSpace(episodeID))
	if err != nil {
		return ErrResult[model.TaskBoardItemDO](err)
	}
	return OkResult(item)
}
