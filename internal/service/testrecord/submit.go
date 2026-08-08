package testrecord

// 03-02 submit.go — D-09/D-10/D-11：单事务主表 + 子表 + 附件 confirm + lock。
//
// 提交链编排（D-09）：
//  1. tx 开始
//  2. INSERT test_records → 拿 record.ID
//  3. 逐 INSERT test_record_items（含 SnapshotUSL/LSL 快照）
//  4. attachment.ConfirmBatchTx(ctx, tx, "test_record", record.ID, ids) 共享同一 tx
//  5. 聚合 record.Result（用 JudgeItem + AggregateResult 复算，不信任客户端）
//  6. UPDATE record SET result, locked_at
//  7. tx 提交
//
// 失败回滚（D-10）：DB 整体回滚；附件物理文件**不删**（cron GC 24h 后清）。

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// SubmitRecordTx 单事务实现 D-09。
//
// 数据级 ownership（D-18）：admin 旁路；tester 必须是 task 的当前指派人。
func (s *Service) SubmitRecordTx(ctx context.Context, a actor.Actor, in SubmitRecordInput) (*SubmitRecordOutput, error) {
	// 1. RBAC + 权限码校验
	if !a.HasPerm(model.PermTestRecordSubmit) {
		return nil, service.ErrForbidden
	}
	if in.TaskID == 0 || in.BatchID == 0 {
		return nil, service.Validation(map[string]string{
			"task_id":  "required",
			"batch_id": "required",
		})
	}
	if len(in.Items) == 0 {
		return nil, service.Validation(map[string]string{
			"items": "至少需要一个检验项",
		})
	}
	if in.TestedAt.IsZero() {
		in.TestedAt = time.Now()
	}

	// 2. 校验 task 存在 + 实施 ownership
	var task model.TestTask
	if err := s.DB.WithContext(ctx).First(&task, in.TaskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup task: %w", err)
	}
	if task.BatchID != in.BatchID {
		return nil, service.Validation(map[string]string{
			"batch_id": "must match the task's batch",
		})
	}
	if !a.IsAdmin() {
		// ownership：admin 旁路；tester 必须是 assignee
		if task.AssigneeID == nil || *task.AssigneeID != a.UserID {
			return nil, service.ErrForbidden
		}
	}

	// 3. 预先加载所有 param（避免在 tx 内多次 query 阻断 other rows）
	paramIDs := make([]uint, 0, len(in.Items))
	for _, it := range in.Items {
		paramIDs = append(paramIDs, it.ParamID)
	}
	var params []model.TestParam
	if err := s.DB.WithContext(ctx).Where("id IN ?", paramIDs).Find(&params).Error; err != nil {
		return nil, fmt.Errorf("lookup test params: %w", err)
	}
	paramByID := make(map[uint]model.TestParam, len(params))
	for _, p := range params {
		paramByID[p.ID] = p
	}

	// 4. 单事务：D-09 顺序
	var recordID uint
	var result model.Judgement
	var lockedAt time.Time

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 4.1 INSERT test_records
		now := time.Now()
		lockedAt = now
		rec := model.TestRecord{
			TaskID:     in.TaskID,
			BatchID:    in.BatchID,
			SampleNo:   in.SampleNo,
			Remark:     in.Remark,
			TestedByID: &a.UserID,
			TestedAt:   in.TestedAt,
			LockedAt:   &now,
			Result:     model.JudgementTBD, // 提交后 UPDATE 重写
		}
		if err := tx.Create(&rec).Error; err != nil {
			return fmt.Errorf("create test record: %w", err)
		}
		recordID = rec.ID

		// 4.2 INSERT test_record_items（含 SnapshotUSL/LSL 快照 + 重新判定）
		items := make([]model.TestRecordItem, 0, len(in.Items))
		for _, inItem := range in.Items {
			p, ok := paramByID[inItem.ParamID]
			if !ok {
				return service.Validation(map[string]string{
					"param_id": fmt.Sprintf("检验项 %d 不存在", inItem.ParamID),
				})
			}
			// JudgeItem 服务端权威判定（不信任客户端）
			j, err := JudgeItem(inItem.ValueNum, inItem.ValueText, &p, inItem.ManualJudgement)
			if err != nil {
				return service.Validation(map[string]string{
					"items": fmt.Sprintf("param %s 校验失败: %v", p.Code, err),
				})
			}
			item := model.TestRecordItem{
				RecordID:    recordID,
				ParamID:     inItem.ParamID,
				ValueNum:    inItem.ValueNum,
				ValueText:   inItem.ValueText,
				Judgement:   j,
				DefectCode:  inItem.DefectCode,
				DefectNote:  inItem.DefectNote,
				SnapshotUSL: p.USL,
				SnapshotLSL: p.LSL,
			}
			items = append(items, item)
		}
		if err := tx.Create(&items).Error; err != nil {
			return fmt.Errorf("create test record items: %w", err)
		}

		// 4.3 attachment.ConfirmBatchTx 共享 tx handle（D-09 嵌套调用 + T-ELEV 不变量）
		// 必须传 tx（外层 Transaction 的 handle），否则会跨连接竞争 SQLite WAL 单写锁 → 死锁。
		if len(in.AttachmentIDs) > 0 && s.AttachmentService != nil {
			if err := s.AttachmentService.ConfirmBatchTx(ctx, tx, a, model.BizTypeTestRecord, recordID, in.AttachmentIDs); err != nil {
				return fmt.Errorf("confirm attachments: %w", err)
			}
		}

		// 4.4 聚合 record.Result（不信任客户端）+ UPDATE record
		result = AggregateResult(items)
		if err := tx.Model(&model.TestRecord{}).
			Where("id = ?", recordID).
			Updates(map[string]any{
				"result":    result,
				"locked_at": now,
			}).Error; err != nil {
			return fmt.Errorf("update record result/lock: %w", err)
		}
		return nil
	})
	if err != nil {
		// D-10：DB 已整体回滚；附件物理文件**不删**（cron GC 24h 后清）
		return nil, err
	}

	return &SubmitRecordOutput{
		RecordID:     recordID,
		ItemsCreated: len(in.Items),
		Result:       result,
		LockedAt:     &lockedAt,
	}, nil
}