package board

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// BoardService 提供看板读聚合（columns + tasks_by_column）。
//
// 不持有写状态：列 / 工单的写入由 ColumnService / TaskService 各自负责。
// 这样让 GetBoard 在被 handler 高频调用时无需关心事务。
type BoardService struct {
	DB *gorm.DB
}

// NewBoardService 构造 BoardService。
func NewBoardService(db *gorm.DB) *BoardService { return &BoardService{DB: db} }

// ColumnWithTasks 是 GetBoard 返回的「列 + 列内工单」聚合视图。
//
// JSON 形态（D-19 BOARD-01）：
//
//	{
//	  "columns": [
//	    {"id":1,"name":"待测","sort_order":0,"color":"...","is_terminal":false,
//	     "wip_limit":5,"tasks":[...]}
//	  ]
//	}
//
// Tasks 直接用 model.TestTask 序列化（字段已稳定，不再单独定义 DTO）。
type ColumnWithTasks struct {
	ID         uint              `json:"id"`
	BatchID    uint              `json:"batch_id"`
	Name       string            `json:"name"`
	SortOrder  int               `json:"sort_order"`
	Color      string            `json:"color"`
	IsTerminal bool              `json:"is_terminal"`
	WipLimit   int               `json:"wip_limit"`
	Tasks      []model.TestTask  `json:"tasks"`
}

// GetBoard 返回某批次的完整看板（columns 按 sort_order 升序，每列内 tasks 按 sort_order 升序）。
//
// 校验顺序：
//  1. actor.HasPerm(PermBoardRead) → 否则 ErrForbidden（D-17 路径级 admin/tester/viewer 全员有此码）
//  2. batch 存在 → 否则 ErrNotFound
//  3. 拉 columns（按 sort_order）+ tasks（按 sort_order）；用一次 Find + map by column_id
//     避免 N+1 查询
//
// 空批次（无列）→ 返长度为 0 的切片，**不**视为错误。
func (s *BoardService) GetBoard(ctx context.Context, a actor.Actor, batchID uint) ([]ColumnWithTasks, error) {
	if !a.HasPerm(model.PermBoardRead) {
		return nil, service.ErrForbidden
	}

	// 校验 batch 存在
	var b model.Batch
	if err := s.DB.WithContext(ctx).First(&b, batchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup batch: %w", err)
	}

	// 拉 columns 按 sort_order
	var cols []model.BoardColumn
	if err := s.DB.WithContext(ctx).
		Where("batch_id = ?", batchID).
		Order("sort_order").
		Find(&cols).Error; err != nil {
		return nil, fmt.Errorf("list columns: %w", err)
	}

	// 拉 tasks 一次，按 column_id group（一次 SQL，避免 N+1）
	var tasks []model.TestTask
	if err := s.DB.WithContext(ctx).
		Where("batch_id = ?", batchID).
		Order("sort_order").
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	byCol := make(map[uint][]model.TestTask, len(cols))
	for i := range tasks {
		t := tasks[i]
		byCol[t.ColumnID] = append(byCol[t.ColumnID], t)
	}

	// 组装 ColumnWithTasks 列表
	out := make([]ColumnWithTasks, 0, len(cols))
	for _, col := range cols {
		colTasks := byCol[col.ID]
		if colTasks == nil {
			colTasks = []model.TestTask{} // JSON 里渲染 [] 而非 null
		}
		out = append(out, ColumnWithTasks{
			ID:         col.ID,
			BatchID:    col.BatchID,
			Name:       col.Name,
			SortOrder:  col.SortOrder,
			Color:      col.Color,
			IsTerminal: col.IsTerminal,
			WipLimit:   col.WipLimit,
			Tasks:      colTasks,
		})
	}
	return out, nil
}
