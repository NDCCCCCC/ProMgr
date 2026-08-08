package ncr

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

// Sign performs the PendingDisposition single-sign action (D-22).
//
// Admin-only path (PermNcrApprove); status must be pending_disposition; signed_by_id
// must be nil. Writes disposition + signed_by_id + signed_at + status: corrective +
// an [AUDIT] row in ncr_steps.
func (s *Service) Sign(ctx context.Context, a actor.Actor, ncrID uint, disposition model.NcrDisposition, signNote string) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrApprove) {
		return nil, service.ErrForbidden
	}
	if !a.IsAdmin() {
		return nil, service.ErrForbidden
	}
	if disposition == "" {
		return nil, service.Validation(map[string]string{"disposition": "required"})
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
	if ncr.SignedByID != nil {
		tx.Rollback()
		return nil, service.ErrNcrAlreadySigned
	}
	if ncr.Status != model.NcrStatusPendingDisposition {
		tx.Rollback()
		return nil, service.ErrNcrInvalidStatus
	}

	now := time.Now()
	signerID := a.UserID
	ncr.Disposition = disposition
	ncr.SignedByID = &signerID
	ncr.SignedAt = &now
	ncr.Status = model.NcrStatusCorrective
	if err := tx.Save(&ncr).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("save ncr sign: %w", err)
	}

	content := fmt.Sprintf("[AUDIT] PendingDisposition signed by %s at %s | Disposition: %s | Note: %s",
		a.Username, now.Format(time.RFC3339), disposition, signNote)
	step := model.NcrStep{
		NcrID:   ncrID,
		Step:    model.NcrStepKeyAudit(string(model.NcrStatusCorrective)),
		Content: content,
		OwnerID: &signerID,
	}
	if err := tx.Create(&step).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create audit step: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit sign: %w", err)
	}
	return &ncr, nil
}

// ResetSign reverses a previous sign. Admin only (PermNcrClose path).
func (s *Service) ResetSign(ctx context.Context, a actor.Actor, ncrID uint, reason string) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrClose) {
		return nil, service.ErrForbidden
	}
	if !a.IsAdmin() {
		return nil, service.ErrForbidden
	}
	if reason == "" {
		return nil, service.Validation(map[string]string{"reason": "required"})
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
	if ncr.SignedByID == nil {
		tx.Rollback()
		return nil, service.ErrNcrInvalidStatus
	}

	ncr.SignedByID = nil
	ncr.SignedAt = nil
	ncr.Disposition = model.NcrDispositionUndecided
	ncr.Status = model.NcrStatusPendingDisposition
	if err := tx.Save(&ncr).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("save ncr reset sign: %w", err)
	}

	ownerID := a.UserID
	content := fmt.Sprintf("[AUDIT] sign reset by %s at %s | Reason: %s",
		a.Username, time.Now().Format(time.RFC3339), reason)
	step := model.NcrStep{
		NcrID:   ncrID,
		Step:    model.NcrStepKeyAudit("RESET-" + string(model.NcrStatusPendingDisposition)),
		Content: content,
		OwnerID: &ownerID,
	}
	if err := tx.Create(&step).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create audit step: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit reset sign: %w", err)
	}
	return &ncr, nil
}