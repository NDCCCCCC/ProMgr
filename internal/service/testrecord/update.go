package testrecord

// 03-02 update.go — D-12 锁定拦截：record.LockedAt != nil → 任何角色（含 admin）一律 ErrRecordLocked。

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// UpdateTestRecord 修改未锁定的 record。
//
// D-12 硬不变量：
//   - record.LockedAt != nil → 一律 ErrRecordLocked（admin 不豁免；纠错走「冲销」新建 reverse record，v2）
//   - 校验 order：perm → record exists → lock check → apply changes
func (s *Service) UpdateTestRecord(ctx context.Context, a actor.Actor, recordID uint, in UpdateTestRecordInput) (*model.TestRecord, error) {
	if !a.HasPerm(model.PermTestRecordUpdate) {
		return nil, service.ErrForbidden
	}
	var rec model.TestRecord
	if err := s.DB.WithContext(ctx).First(&rec, recordID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestRecordNotFound
		}
		return nil, fmt.Errorf("lookup test record: %w", err)
	}
	// D-12：硬锁定。admin 也不豁免 —— 锁定语义是「提交后不可改」，纠错走 v2 reverse record。
	if rec.LockedAt != nil {
		return nil, service.ErrRecordLocked
	}
	if in.Remark != nil {
		rec.Remark = *in.Remark
	}
	if in.SampleNo != nil {
		rec.SampleNo = *in.SampleNo
	}
	if err := s.DB.WithContext(ctx).Save(&rec).Error; err != nil {
		return nil, fmt.Errorf("update test record: %w", err)
	}
	return &rec, nil
}

// actor 引用避免 unused import 警告（actor 仅作参数类型签名使用）。
var _ = actor.Actor{}