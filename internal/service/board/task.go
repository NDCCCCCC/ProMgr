package board

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// TaskService 提供测试工单（TestTask）的 CRUD + Move + Block/Unblock。
type TaskService struct {
	DB *gorm.DB
}

// NewTaskService 构造 TaskService。
func NewTaskService(db *gorm.DB) *TaskService { return &TaskService{DB: db} }

// derefUint 解 *uint；nil 视为 0（即「未指派」）。
//
// 用于把 model.TestTask.AssigneeID（*uint）喂给 actor.CanMutate(uint)。
func derefUint(p *uint) uint {
	if p == nil {
		return 0
	}
	return *p
}

// enforceTaskOwnership 实施数据级 ownership（D-18 + 安全审计 T-2 修复）：
// admin 旁路；其余 actor 必须是 task 的当前指派人（assignee_id），否则 ErrForbidden。
//
// 用于所有 task 写路径（Update / Move / Block / Unblock / Delete），确保 tester 只能改
// 自己名下的工单——防止越权改写/阻塞/删除他人工单。调用前须已加载 task（取 AssigneeID）。
func enforceTaskOwnership(a actor.Actor, t *model.TestTask) error {
	if a.IsAdmin() || a.CanMutate(derefUint(t.AssigneeID)) {
		return nil
	}
	return service.ErrForbidden
}

// CreateTaskInput 是 Create 的入参。AssigneeID 可为 nil（未指派）。
type CreateTaskInput struct {
	ColumnID    uint
	Title       string
	ProductModel string
	Description string
	Priority    model.TaskPriority
	AssigneeID  *uint
}

// Create 新建工单，sort_order = 列内 max + 10（追加到列末尾，Open Question #6 决议）。
//
// 权限：PermBoardTaskWrite（admin+tester，D-17）。
// 校验：title 必填 + column 存在。
func (s *TaskService) Create(ctx context.Context, a actor.Actor, in CreateTaskInput) (*model.TestTask, error) {
	if !a.HasPerm(model.PermBoardTaskWrite) {
		return nil, service.ErrForbidden
	}
	if in.Title == "" || in.ColumnID == 0 {
		return nil, service.Validation(map[string]string{
			"column_id": "required",
			"title":     "required",
		})
	}

	// 校验 column 存在
	var col model.BoardColumn
	if err := s.DB.WithContext(ctx).First(&col, in.ColumnID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup column: %w", err)
	}

	priority := in.Priority
	if priority == "" {
		priority = model.TaskPriorityNormal
	}

	maxOrder, err := s.maxTaskSortOrder(ctx, in.ColumnID)
	if err != nil {
		return nil, err
	}

	t := model.TestTask{
		BatchID:      col.BatchID,
		ColumnID:     in.ColumnID,
		SortOrder:    maxOrder + 10,
		Title:        in.Title,
		ProductModel: in.ProductModel,
		Description:  in.Description,
		Priority:     priority,
		AssigneeID:   in.AssigneeID,
	}
	if err := s.DB.WithContext(ctx).Create(&t).Error; err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return &t, nil
}

// maxTaskSortOrder 返回列内 TestTask 的 max(sort_order)；空返 0。
func (s *TaskService) maxTaskSortOrder(ctx context.Context, columnID uint) (int, error) {
	var maxOrder int
	if err := s.DB.WithContext(ctx).
		Model(&model.TestTask{}).
		Where("column_id = ?", columnID).
		Select("COALESCE(MAX(sort_order), 0)").
		Scan(&maxOrder).Error; err != nil {
		return 0, fmt.Errorf("lookup max sort_order: %w", err)
	}
	return maxOrder, nil
}

// UpdateTaskInput 用指针区分「不更新」与「更新为零值」。
type UpdateTaskInput struct {
	Title        *string
	ProductModel *string
	Description  *string
	Priority     *model.TaskPriority
	AssigneeID   *uint
}

// Update 修改工单字段（不改 column_id/sort_order —— 移动走 MoveTask）。
//
// 权限：PermBoardTaskWrite（admin+tester，D-17）。
// 数据级 ownership（D-18 + 安全审计 T-2）：admin 旁路；tester 只能改自己名下的工单。
// ownership 按「当前指派人」判定——owner 可改字段（含 reassign 把工单让出），
// 非 owner 一律 ErrForbidden。
func (s *TaskService) Update(ctx context.Context, a actor.Actor, taskID uint, in UpdateTaskInput) (*model.TestTask, error) {
	if !a.HasPerm(model.PermBoardTaskWrite) {
		return nil, service.ErrForbidden
	}
	var t model.TestTask
	if err := s.DB.WithContext(ctx).First(&t, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup task: %w", err)
	}
	if err := enforceTaskOwnership(a, &t); err != nil {
		return nil, err
	}
	if in.Title != nil {
		t.Title = *in.Title
	}
	if in.ProductModel != nil {
		t.ProductModel = *in.ProductModel
	}
	if in.Description != nil {
		t.Description = *in.Description
	}
	if in.Priority != nil {
		t.Priority = *in.Priority
	}
	if in.AssigneeID != nil {
		t.AssigneeID = in.AssigneeID
	}
	if err := s.DB.WithContext(ctx).Save(&t).Error; err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return &t, nil
}

// MoveTaskInput 是 Move 的入参。
type MoveTaskInput struct {
	TaskID    uint
	ColumnID  uint
	SortOrder int
}

// MoveTask 移动工单到指定列 + sort_order。
//
// 校验顺序（D-13 + D-16 + D-18 + D-19）：
//  1. actor.HasPerm(PermBoardTaskMove) → 否则 ErrForbidden（path-level）
//  2. task 存在 → 否则 ErrNotFound
//  3. **幂等**：当前 (column_id, sort_order) 一致 → 返 task 不写库（D-13）
//  4. **阻塞**：t.IsBlocked → ErrBlocked（D-16 业务错误信封，handler 翻译 200+code=10014）
//  5. **ownership**：admin 旁路；tester 要求 assignee_id == actor.UserID（D-18）
//  6. target column 存在 → 否则 ErrNotFound
//  7. target column.BatchID == task.BatchID → 否则 ErrValidation（防跨 batch 拖拽）
//  8. renumberColumn：整列按 sort_order 重排（10-based gap）
//
// 返回重新加载后的 task（位置已落定）。
func (s *TaskService) MoveTask(ctx context.Context, a actor.Actor, in MoveTaskInput) (*model.TestTask, error) {
	if !a.HasPerm(model.PermBoardTaskMove) {
		return nil, service.ErrForbidden
	}

	var t model.TestTask
	if err := s.DB.WithContext(ctx).First(&t, in.TaskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup task: %w", err)
	}

	// D-13：幂等 —— 当前已符合 → 直接返
	if t.ColumnID == in.ColumnID && t.SortOrder == in.SortOrder {
		return &t, nil
	}

	// D-16：阻塞不能拖
	if t.IsBlocked {
		return nil, ErrBlocked
	}

	// D-18：数据级 ownership（tester 只能改自己名下；admin 旁路）
	if err := enforceTaskOwnership(a, &t); err != nil {
		return nil, err
	}

	// 校验 target column 存在
	var col model.BoardColumn
	if err := s.DB.WithContext(ctx).First(&col, in.ColumnID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup column: %w", err)
	}

	// 同 batch 校验（防跨 batch 拖拽）
	if col.BatchID != t.BatchID {
		return nil, service.Validation(map[string]string{
			"column_id": "must belong to the same batch",
		})
	}

	// 整列 renumber：把目标列所有 task（含被移动的）按 sort_order 重排，写新位置
	if err := s.renumberColumn(ctx, in.ColumnID, in.TaskID, in.SortOrder); err != nil {
		return nil, err
	}

	// 重新加载返回
	if err := s.DB.WithContext(ctx).First(&t, in.TaskID).Error; err != nil {
		return nil, fmt.Errorf("reload task: %w", err)
	}
	return &t, nil
}

// renumberColumn 把目标列所有 task 按 sort_order 重排，并把 movedTaskID 插到 targetSort 位置。
//
// 算法（10-based gap，D-23）：
//  1. 拉列内所有 task（不含 movedTaskID）按 sort_order 升序
//  2. 把 movedTaskID「逻辑插入」到 targetSort 对应的位置：
//     - 把所有 sort_order >= targetSort 的 task 整体后移一位（gap=10）
//     - movedTask 的 sort_order = targetSort
//  3. 整列按当前位置重新分配 10/20/30...（contiguous renumber，避免长期 gap 耗尽）
//  4. UPDATE 每行的 column_id 与 sort_order
//
// 单事务内完成所有 UPDATE（D-09 + Pitfall 6：renumber 写穿外键约束的规避）。
func (s *TaskService) renumberColumn(ctx context.Context, columnID, movedTaskID uint, targetSort int) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1) 拉列内所有 task 按 sort_order 升序（包含已在该列的 + 跨列移动进来的）
		var tasks []model.TestTask
		if err := tx.Where("column_id = ?", columnID).
			Order("sort_order").
			Find(&tasks).Error; err != nil {
			return fmt.Errorf("list column tasks: %w", err)
		}

		// 2) 把 movedTask 从列表中抽出（若存在；跨列移动时它还没在新列）
		var moved *model.TestTask
		rest := make([]model.TestTask, 0, len(tasks))
		for i := range tasks {
			if tasks[i].ID == movedTaskID {
				moved = &tasks[i]
				continue
			}
			rest = append(rest, tasks[i])
		}
		if moved == nil {
			// 跨列移动：movedTask 还在原列，构造一个 stub（只关心 ID）
			moved = &model.TestTask{BaseModel: model.BaseModel{ID: movedTaskID}}
		}

		// 3) 找到 moved 应插入的位置（基于 targetSort 升序）
		//    插入后整个 slice 重排：contiguous renumber 10/20/30...
		inserted := make([]model.TestTask, 0, len(rest)+1)
		insertedAt := -1
		for i, t := range rest {
			if insertedAt == -1 && t.SortOrder >= targetSort {
				inserted = append(inserted, *moved)
				insertedAt = i
			}
			inserted = append(inserted, t)
		}
		if insertedAt == -1 {
			// 插到末尾
			inserted = append(inserted, *moved)
		}

		// 4) Contiguous renumber + UPDATE 每行
		//    跨列移动的 movedTask：UPDATE column_id + sort_order
		//    列内其它 task：仅 sort_order 改变才 UPDATE（避免无谓写入触发 UpdatedAt 抖动）
		for i, t := range inserted {
			newOrder := (i + 1) * 10
			if t.SortOrder == newOrder && t.ColumnID == columnID && t.ID != movedTaskID {
				continue // 已在位，跳过
			}
			if err := tx.Model(&model.TestTask{}).
				Where("id = ?", t.ID).
				Updates(map[string]any{
					"column_id":  columnID,
					"sort_order": newOrder,
				}).Error; err != nil {
				return fmt.Errorf("renumber task %d: %w", t.ID, err)
			}
		}
		return nil
	})
}

// BlockTask 标记工单阻塞，写入 reason + note。
//
// 权限：PermBoardTaskWrite（admin+tester，D-17）。
// 校验：
//   - IsValidBlockReason(reason) → 否则 ErrInvalidBlockReason
//   - reason == BlockReasonOther && strings.TrimSpace(note) == "" → ErrValidation
//     （D-06：选「其他」时 block_note 强制非空）
//
// 已阻塞 → 覆盖更新（不视为错误）。
func (s *TaskService) BlockTask(ctx context.Context, a actor.Actor, taskID uint, reason, note string) (*model.TestTask, error) {
	if !a.HasPerm(model.PermBoardTaskWrite) {
		return nil, service.ErrForbidden
	}
	if !IsValidBlockReason(reason) {
		return nil, ErrInvalidBlockReason
	}
	if reason == string(BlockReasonOther) && strings.TrimSpace(note) == "" {
		return nil, service.Validation(map[string]string{
			"block_note": "required when reason is other",
		})
	}

	var t model.TestTask
	if err := s.DB.WithContext(ctx).First(&t, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup task: %w", err)
	}
	if err := enforceTaskOwnership(a, &t); err != nil {
		return nil, err
	}

	if err := s.DB.WithContext(ctx).
		Model(&model.TestTask{}).
		Where("id = ?", taskID).
		Updates(map[string]any{
			"is_blocked":  true,
			"block_reason": reason,
			"block_note":   note,
		}).Error; err != nil {
		return nil, fmt.Errorf("block task: %w", err)
	}

	// 重新加载返回
	if err := s.DB.WithContext(ctx).First(&t, taskID).Error; err != nil {
		return nil, fmt.Errorf("reload blocked task: %w", err)
	}
	return &t, nil
}

// UnblockTask 清除阻塞字段。
//
// 权限：PermBoardTaskWrite（admin+tester）。
// 幂等：未阻塞也返成功。
func (s *TaskService) UnblockTask(ctx context.Context, a actor.Actor, taskID uint) (*model.TestTask, error) {
	if !a.HasPerm(model.PermBoardTaskWrite) {
		return nil, service.ErrForbidden
	}
	var t model.TestTask
	if err := s.DB.WithContext(ctx).First(&t, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup task: %w", err)
	}
	if err := enforceTaskOwnership(a, &t); err != nil {
		return nil, err
	}
	if err := s.DB.WithContext(ctx).
		Model(&model.TestTask{}).
		Where("id = ?", taskID).
		Updates(map[string]any{
			"is_blocked":  false,
			"block_reason": "",
			"block_note":   "",
		}).Error; err != nil {
		return nil, fmt.Errorf("unblock task: %w", err)
	}
	if err := s.DB.WithContext(ctx).First(&t, taskID).Error; err != nil {
		return nil, fmt.Errorf("reload unblocked task: %w", err)
	}
	return &t, nil
}

// Delete 删除工单。
//
// Delete 在事务中先清掉挂在该 task 上的下游数据，再删 task 本身。
//
// 历史：Phase 3 (03-02) 在 test_records / ncrs / problem_library 全部加 OnDelete:RESTRICT
// 的 FK 指向 test_tasks，是为了避免误删带历史的工单。但 board.Delete 是 admin / 持单人
// 主动的删工单动作，下游记录由本调用方决定其命运 —— 因此在事务内按固定顺序清空：
//   1. ncrs(task_id) → ncr_steps / ncr_causes / ncr_team_members / problem_library /
//      ncr_ica_scopes（这些表的 FK 指向 ncrs，且 task 级 NCR 走 handoff 时会把 record_id 一起带来，
//      但 record 又被 test_records 引，故先清 ncr 侧的 record 关联）
//   2. test_records(task_id) → test_record_items(record_id) → attachments(biz_type=test_record)
//   3. test_tasks(id)
//
// 物理删除（BaseModel 不含 DeletedAt，无软删除）。
func (s *TaskService) Delete(ctx context.Context, a actor.Actor, taskID uint) error {
	if !a.HasPerm(model.PermBoardTaskDelete) {
		return service.ErrForbidden
	}
	var t model.TestTask
	if err := s.DB.WithContext(ctx).First(&t, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return fmt.Errorf("lookup task: %w", err)
	}
	if err := enforceTaskOwnership(a, &t); err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. NCR 链：先把 task 上的 NCR 解开 record 引用，再清 NCR 子表，再删 NCR 本身。
		if err := tx.Model(&model.Ncr{}).
			Where("task_id = ?", taskID).
			Update("record_id", nil).Error; err != nil {
			return fmt.Errorf("null ncr.record_id: %w", err)
		}
		if err := tx.Model(&model.Ncr{}).
			Where("task_id = ?", taskID).
			Update("verification_record_id", nil).Error; err != nil {
			return fmt.Errorf("null ncr.verification_record_id: %w", err)
		}
		if err := deleteNcrSubtreeForTask(tx, taskID); err != nil {
			return err
		}
		// 2. TestRecord 链：先取本 task 上的 record IDs，再清 Items + Attachments + Records。
		var recordIDs []uint
		if err := tx.Model(&model.TestRecord{}).
			Where("task_id = ?", taskID).
			Pluck("id", &recordIDs).Error; err != nil {
			return fmt.Errorf("pluck test_records: %w", err)
		}
		if len(recordIDs) > 0 {
			if err := tx.Where("record_id IN ?", recordIDs).
				Delete(&model.TestRecordItem{}).Error; err != nil {
				return fmt.Errorf("delete test_record_items: %w", err)
			}
			// attachments 用 (biz_type, biz_id) 复合键，按已确认的记录清理
			if err := tx.Where("biz_type = ? AND biz_id IN ?", model.BizTypeTestRecord, recordIDs).
				Delete(&model.Attachment{}).Error; err != nil {
				return fmt.Errorf("delete attachments: %w", err)
			}
			if err := tx.Where("id IN ?", recordIDs).
				Delete(&model.TestRecord{}).Error; err != nil {
				return fmt.Errorf("delete test_records: %w", err)
			}
		}
		// 3. task 本身
		if err := tx.Delete(&model.TestTask{}, taskID).Error; err != nil {
			return fmt.Errorf("delete task: %w", err)
		}
		return nil
	})
}

// deleteNcrSubtreeForTask 在同一事务中按固定顺序清掉挂在 task 上的 NCR 子树。
func deleteNcrSubtreeForTask(tx *gorm.DB, taskID uint) error {
	var ncrIDs []uint
	if err := tx.Model(&model.Ncr{}).
		Where("task_id = ?", taskID).
		Pluck("id", &ncrIDs).Error; err != nil {
		return fmt.Errorf("pluck ncrs: %w", err)
	}
	if len(ncrIDs) == 0 {
		return nil
	}
	if err := tx.Where("ncr_id IN ?", ncrIDs).
		Delete(&model.NcrStep{}).Error; err != nil {
		return fmt.Errorf("delete ncr_steps: %w", err)
	}
	if err := tx.Where("ncr_id IN ?", ncrIDs).
		Delete(&model.NcrCause{}).Error; err != nil {
		return fmt.Errorf("delete ncr_causes: %w", err)
	}
	if err := tx.Where("ncr_id IN ?", ncrIDs).
		Delete(&model.NcrTeamMember{}).Error; err != nil {
		return fmt.Errorf("delete ncr_team_members: %w", err)
	}
	if err := tx.Where("ncr_id IN ?", ncrIDs).
		Delete(&model.NcrIcaScope{}).Error; err != nil {
		return fmt.Errorf("delete ncr_ica_scopes: %w", err)
	}
	if err := tx.Where("ncr_id IN ?", ncrIDs).
		Delete(&model.ProblemLibrary{}).Error; err != nil {
		return fmt.Errorf("delete problem_library: %w", err)
	}
	if err := tx.Where("id IN ?", ncrIDs).
		Delete(&model.Ncr{}).Error; err != nil {
		return fmt.Errorf("delete ncrs: %w", err)
	}
	return nil
}
