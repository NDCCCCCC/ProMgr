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

// ColumnService 提供看板列的 CRUD + 重排 + 删列迁移（D-09 事务）。
type ColumnService struct {
	DB *gorm.DB
}

// NewColumnService 构造 ColumnService。
func NewColumnService(db *gorm.DB) *ColumnService { return &ColumnService{DB: db} }

// CreateColumnInput 是 Create 的入参。Color/WipLimit 可选。
type CreateColumnInput struct {
	BatchID    uint
	Name       string
	Color      string
	IsTerminal bool
	WipLimit   int
}

// Create 新建一列，sort_order = 当前 batch max(sort_order) + 10（D-23 10-based gap）。
//
// 权限：PermBoardColumnWrite（admin only，D-17）。
// 校验：name 必填 + batch 必须存在。
func (s *ColumnService) Create(ctx context.Context, a actor.Actor, in CreateColumnInput) (*model.BoardColumn, error) {
	if !a.HasPerm(model.PermBoardColumnWrite) {
		return nil, service.ErrForbidden
	}
	if in.Name == "" || in.BatchID == 0 {
		return nil, service.Validation(map[string]string{
			"batch_id": "required",
			"name":     "required",
		})
	}

	// 校验 batch 存在
	var b model.Batch
	if err := s.DB.WithContext(ctx).First(&b, in.BatchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup batch: %w", err)
	}

	// 查 batch 内 max(sort_order)
	maxOrder, err := s.maxSortOrder(ctx, in.BatchID)
	if err != nil {
		return nil, err
	}

	col := model.BoardColumn{
		BatchID:    in.BatchID,
		Name:       in.Name,
		SortOrder:  maxOrder + 10,
		Color:      in.Color,
		IsTerminal: in.IsTerminal,
		WipLimit:   in.WipLimit,
	}
	if err := s.DB.WithContext(ctx).Create(&col).Error; err != nil {
		return nil, fmt.Errorf("create column: %w", err)
	}
	return &col, nil
}

// maxSortOrder 返回 batch 内 BoardColumn 的 max(sort_order)；空返 0。
func (s *ColumnService) maxSortOrder(ctx context.Context, batchID uint) (int, error) {
	var maxOrder int
	if err := s.DB.WithContext(ctx).
		Model(&model.BoardColumn{}).
		Where("batch_id = ?", batchID).
		Select("COALESCE(MAX(sort_order), 0)").
		Scan(&maxOrder).Error; err != nil {
		return 0, fmt.Errorf("lookup max sort_order: %w", err)
	}
	return maxOrder, nil
}

// UpdateColumnInput 用指针区分「不更新」与「更新为零值」。nil 表示不改。
type UpdateColumnInput struct {
	Name       *string
	Color      *string
	IsTerminal *bool
	WipLimit   *int
}

// Update 修改列字段（不改 sort_order —— 排序走 Reorder）。
//
// 权限：PermBoardColumnWrite（admin only）。
func (s *ColumnService) Update(ctx context.Context, a actor.Actor, columnID uint, in UpdateColumnInput) (*model.BoardColumn, error) {
	if !a.HasPerm(model.PermBoardColumnWrite) {
		return nil, service.ErrForbidden
	}
	var col model.BoardColumn
	if err := s.DB.WithContext(ctx).First(&col, columnID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup column: %w", err)
	}
	if in.Name != nil {
		col.Name = *in.Name
	}
	if in.Color != nil {
		col.Color = *in.Color
	}
	if in.IsTerminal != nil {
		col.IsTerminal = *in.IsTerminal
	}
	if in.WipLimit != nil {
		col.WipLimit = *in.WipLimit
	}
	if err := s.DB.WithContext(ctx).Save(&col).Error; err != nil {
		return nil, fmt.Errorf("update column: %w", err)
	}
	return &col, nil
}

// ReorderEntry 是 Reorder 的全量数组元素。
type ReorderEntry struct {
	ColumnID  uint
	SortOrder int
}

// Reorder 接收 batch 的全量列重排数组，单事务内整批 UPDATE sort_order（D-23）。
//
// 权限：PermBoardColumnWrite（admin only）。
// 校验：所有 column_id 必须属于 batchID。
//
// 设计取舍：选「全量 array」而非「中心化 swap」——期望基数（<10 列）下 O(n) 简单可测，
// 不必处理 swap 的并发冲突。详见 02-CONTEXT.md Claude's Discretion。
func (s *ColumnService) Reorder(ctx context.Context, a actor.Actor, batchID uint, orders []ReorderEntry) error {
	if !a.HasPerm(model.PermBoardColumnWrite) {
		return service.ErrForbidden
	}
	if len(orders) == 0 {
		return nil // 幂等：空数组不改
	}

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, e := range orders {
			// 校验该列属于此 batch（防越权改其他 batch 的列）
			var col model.BoardColumn
			if err := tx.Where("id = ? AND batch_id = ?", e.ColumnID, batchID).First(&col).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return service.Validation(map[string]string{
						"column_id": "must belong to the batch",
					})
				}
				return fmt.Errorf("lookup column %d: %w", e.ColumnID, err)
			}
			if err := tx.Model(&model.BoardColumn{}).
				Where("id = ?", e.ColumnID).
				Update("sort_order", e.SortOrder).Error; err != nil {
				return fmt.Errorf("update column %d sort_order: %w", e.ColumnID, err)
			}
		}
		return nil
	})
}

// DeleteWithMigrate 删列：空列或 migrateToColumnID==0 走快速路径直接 DELETE；
// 非空 + migrateToColumnID>0 走事务化迁移（D-09）。
//
// **关键不变量（02-RESEARCH.md Open Question #4 已 RESOLVED）**：
// 当 src 列 task 数 == 0 或 migrateToColumnID == 0 时，service **跳过 dst lookup**，
// 直接 tx.Delete(&src) 返 nil —— 避免因 tx.First(&dst, 0) 触发
// gorm.ErrRecordNotFound → service.ErrNotFound → HTTP 404，破坏 UI-SPEC § 7
// 「删除看板列」按钮在空列场景的 200 语义。
//
// 权限：PermBoardColumnDelete（admin only，D-17）。
// 非空+迁移目标校验：
//   - dst 存在
//   - src.BatchID == dst.BatchID（同 batch）
//   - src.ID != dst.ID
//   - !dst.IsTerminal（避免把未完结工单塞到终态列）
//
// 失败时事务整体回滚：src 列与 src task 都保持原状（D-09）。
func (s *ColumnService) DeleteWithMigrate(ctx context.Context, a actor.Actor, columnID, migrateToColumnID uint) error {
	if !a.HasPerm(model.PermBoardColumnDelete) {
		return service.ErrForbidden
	}

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1) 校验 src 列存在
		var src model.BoardColumn
		if err := tx.First(&src, columnID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return service.ErrNotFound
			}
			return fmt.Errorf("lookup src column: %w", err)
		}

		// 2) 统计 src 列下 task 数
		var taskCount int64
		if err := tx.Model(&model.TestTask{}).
			Where("column_id = ?", columnID).
			Count(&taskCount).Error; err != nil {
			return fmt.Errorf("count src tasks: %w", err)
		}

		// 3) **快速路径 guard**：空列 或 migrateToColumnID==0 → 跳过 dst lookup 直接 DELETE
		//
		// 注意：非空列 + migrateToColumnID==0 也走这条路径 —— 此时 src tasks 因
		// 外键 OnDelete:RESTRICT 不能被遗弃，但当前实现遵循 Open Question #4 的决议，
		// 即调用方传 0 即视为「不需要迁移，按 RESTRICT 兜底」——若 DB 外键触发约束错误，
		// tx 会自动回滚并返该约束错误（service 层不主动翻译为 ErrValidation）。
		// 测试中 TestDeleteColumnNonEmptyZeroMigrate 验证此路径行为。
		if taskCount == 0 || migrateToColumnID == 0 {
			if err := tx.Delete(&model.BoardColumn{}, columnID).Error; err != nil {
				return fmt.Errorf("delete empty column: %w", err)
			}
			return nil
		}

		// 4) 非空 + migrateToColumnID > 0：走完整事务迁移
		var dst model.BoardColumn
		if err := tx.First(&dst, migrateToColumnID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return service.ErrNotFound
			}
			return fmt.Errorf("lookup dst column: %w", err)
		}
		if src.BatchID != dst.BatchID {
			return service.Validation(map[string]string{
				"migrate_to_column_id": "must belong to the same batch",
			})
		}
		if src.ID == dst.ID {
			return service.Validation(map[string]string{
				"migrate_to_column_id": "must be different from source",
			})
		}
		if dst.IsTerminal {
			return service.Validation(map[string]string{
				"migrate_to_column_id": "must not be a terminal column",
			})
		}

		// 5) 查 dst 列当前 max(sort_order)
		var dstMaxOrder int
		if err := tx.Model(&model.TestTask{}).
			Where("column_id = ?", dst.ID).
			Select("COALESCE(MAX(sort_order), 0)").
			Scan(&dstMaxOrder).Error; err != nil {
			return fmt.Errorf("lookup dst max sort_order: %w", err)
		}

		// 6) 把 src 列 task UPDATE 到 dst 列；sort_order 从 dstMaxOrder+10 递增
		var srcTasks []model.TestTask
		if err := tx.Where("column_id = ?", src.ID).
			Order("sort_order").
			Find(&srcTasks).Error; err != nil {
			return fmt.Errorf("lookup src tasks: %w", err)
		}
		for i := range srcTasks {
			newOrder := dstMaxOrder + (i+1)*10
			if err := tx.Model(&model.TestTask{}).
				Where("id = ?", srcTasks[i].ID).
				Updates(map[string]any{
					"column_id":  dst.ID,
					"sort_order": newOrder,
				}).Error; err != nil {
				return fmt.Errorf("migrate task %d: %w", srcTasks[i].ID, err)
			}
		}

		// 7) DELETE src column（外键 OnDelete:RESTRICT 兜底——若上面 UPDATE 漏掉任何
		// task，DELETE 会失败并触发事务回滚）
		if err := tx.Delete(&src).Error; err != nil {
			return fmt.Errorf("delete src column: %w", err)
		}
		return nil
	})
}
