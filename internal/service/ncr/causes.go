package ncr

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// FishboneMaxNodes is the hard cap (D-13) for ncr_causes per NCR.
const FishboneMaxNodes = 50

// AddCause appends a cause to the fishbone. 50-cap enforced; 6-category whitelist.
func (s *Service) AddCause(ctx context.Context, a actor.Actor, ncrID uint, category, content string, parentID *uint) (*model.NcrCause, error) {
	if !a.HasPerm(model.PermNcrCauseWrite) {
		return nil, service.ErrForbidden
	}
	if content == "" {
		return nil, service.Validation(map[string]string{"content": "required"})
	}
	switch model.CauseCategory(category) {
	case model.CauseCategoryMan, model.CauseCategoryMachine, model.CauseCategoryMaterial,
		model.CauseCategoryMethod, model.CauseCategoryMeasurement, model.CauseCategoryEnvironment:
	default:
		return nil, service.Validation(map[string]string{"category": "必须为 5M1E 之一"})
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}

	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var ncr model.Ncr
	if err := tx.First(&ncr, ncrID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}

	var count int64
	if err := tx.Model(&model.NcrCause{}).Where("ncr_id = ?", ncrID).Count(&count).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("count causes: %w", err)
	}
	if count >= FishboneMaxNodes {
		tx.Rollback()
		return nil, service.ErrNcrFishboneTooLarge
	}

	level := 1
	if parentID != nil {
		var parent model.NcrCause
		if err := tx.First(&parent, *parentID).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, service.Validation(map[string]string{"parent_id": "父原因不存在"})
			}
			return nil, fmt.Errorf("lookup parent cause: %w", err)
		}
		if parent.NcrID != ncrID {
			tx.Rollback()
			return nil, service.Validation(map[string]string{"parent_id": "父原因不属于该 NCR"})
		}
		level = parent.Level + 1
	}

	cause := model.NcrCause{
		NcrID:    ncrID,
		Category: model.CauseCategory(category),
		Content:  content,
		ParentID: parentID,
		Level:    level,
		IsRoot:   false,
	}
	if err := tx.Create(&cause).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create cause: %w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit cause: %w", err)
	}
	return &cause, nil
}

// ToggleRoot flips cause.is_root (admin / tester with ncr:cause:write).
func (s *Service) ToggleRoot(ctx context.Context, a actor.Actor, ncrID, causeID uint) (*model.NcrCause, error) {
	if !a.HasPerm(model.PermNcrCauseWrite) {
		return nil, service.ErrForbidden
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}
	var cause model.NcrCause
	if err := s.DB.WithContext(ctx).First(&cause, causeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup cause: %w", err)
	}
	if cause.NcrID != ncrID {
		return nil, service.ErrNcrNotFound
	}
	cause.IsRoot = !cause.IsRoot
	if err := s.DB.WithContext(ctx).Save(&cause).Error; err != nil {
		return nil, fmt.Errorf("save cause: %w", err)
	}
	return &cause, nil
}

// DeleteCause removes a leaf cause. Fix 1.3 Option A: refuse if children exist.
func (s *Service) DeleteCause(ctx context.Context, a actor.Actor, ncrID, causeID uint) error {
	if !a.HasPerm(model.PermNcrCauseWrite) {
		return service.ErrForbidden
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return err
	}
	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	var cause model.NcrCause
	if err := tx.First(&cause, causeID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNcrNotFound
		}
		return fmt.Errorf("lookup cause: %w", err)
	}
	if cause.NcrID != ncrID {
		tx.Rollback()
		return service.ErrNcrNotFound
	}
	var childCount int64
	if err := tx.Model(&model.NcrCause{}).Where("parent_id = ?", causeID).Count(&childCount).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("count children: %w", err)
	}
	if childCount > 0 {
		tx.Rollback()
		return service.ErrNcrCauseHasChildren
	}
	if err := tx.Delete(&cause).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("delete cause: %w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit delete cause: %w", err)
	}
	return nil
}

// UpdateCause modifies content / is_root / sort_order.
func (s *Service) UpdateCause(ctx context.Context, a actor.Actor, ncrID, causeID uint, content *string, isRoot *bool, sortOrder *int) (*model.NcrCause, error) {
	if !a.HasPerm(model.PermNcrCauseWrite) {
		return nil, service.ErrForbidden
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}
	var cause model.NcrCause
	if err := s.DB.WithContext(ctx).First(&cause, causeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup cause: %w", err)
	}
	if cause.NcrID != ncrID {
		return nil, service.ErrNcrNotFound
	}
	if content != nil {
		cause.Content = *content
	}
	if isRoot != nil {
		cause.IsRoot = *isRoot
	}
	if sortOrder != nil {
		cause.SortOrder = *sortOrder
	}
	if err := s.DB.WithContext(ctx).Save(&cause).Error; err != nil {
		return nil, fmt.Errorf("save cause: %w", err)
	}
	return &cause, nil
}

// ListCauses returns all causes for an NCR (ordered by level, sort_order, id).
func (s *Service) ListCauses(ctx context.Context, a actor.Actor, ncrID uint) ([]model.NcrCause, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, service.ErrForbidden
	}
	var causes []model.NcrCause
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("level, sort_order, id").Find(&causes).Error; err != nil {
		return nil, fmt.Errorf("list causes: %w", err)
	}
	return causes, nil
}