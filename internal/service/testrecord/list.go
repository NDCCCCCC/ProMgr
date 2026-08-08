package testrecord

// 03-02 list.go — D-17 list/detail 聚合：按 TestedAt DESC 排序。

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ListByTask 返 task 下所有 record（按 TestedAt DESC）。
func (s *Service) ListByTask(ctx context.Context, a actor.Actor, taskID uint) ([]model.TestRecord, error) {
	if !a.HasPerm(model.PermTestRecordRead) {
		return nil, service.ErrForbidden
	}
	var items []model.TestRecord
	if err := s.DB.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("tested_at DESC, id DESC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list test records by task: %w", err)
	}
	if items == nil {
		items = []model.TestRecord{}
	}
	return items, nil
}

// ListByBatch 返 batch 下所有 record（按 TestedAt DESC）。
func (s *Service) ListByBatch(ctx context.Context, a actor.Actor, batchID uint) ([]model.TestRecord, error) {
	if !a.HasPerm(model.PermTestRecordRead) {
		return nil, service.ErrForbidden
	}
	var items []model.TestRecord
	if err := s.DB.WithContext(ctx).
		Where("batch_id = ?", batchID).
		Order("tested_at DESC, id DESC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list test records by batch: %w", err)
	}
	if items == nil {
		items = []model.TestRecord{}
	}
	return items, nil
}

// GetDetail 返 record + items + confirmed attachments（按 TestedAt / id 排序）。
func (s *Service) GetDetail(ctx context.Context, a actor.Actor, recordID uint) (*TestRecordDetail, error) {
	if !a.HasPerm(model.PermTestRecordRead) {
		return nil, service.ErrForbidden
	}
	var rec model.TestRecord
	if err := s.DB.WithContext(ctx).First(&rec, recordID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestRecordNotFound
		}
		return nil, fmt.Errorf("lookup test record: %w", err)
	}
	var items []model.TestRecordItem
	if err := s.DB.WithContext(ctx).
		Where("record_id = ?", recordID).
		Order("id ASC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list test record items: %w", err)
	}
	if items == nil {
		items = []model.TestRecordItem{}
	}
	var attachments []model.Attachment
	if err := s.DB.WithContext(ctx).
		Where("biz_type = ? AND biz_id = ? AND state = ?", model.BizTypeTestRecord, recordID, "confirmed").
		Order("id DESC").
		Find(&attachments).Error; err != nil {
		return nil, fmt.Errorf("list confirmed attachments: %w", err)
	}
	if attachments == nil {
		attachments = []model.Attachment{}
	}
	return &TestRecordDetail{
		Record:      rec,
		Items:       items,
		Attachments: attachments,
	}, nil
}