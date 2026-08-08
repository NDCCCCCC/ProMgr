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

// allowedTransitions 是 NCR 状态机的字典序流转表（D-09）。
//
// 设计：5 跳 forward + 2 跳 admin reverse（containment→investigation,
// pending_disposition→corrective 不在 reverse；D-08 由 admin 反向通过 TransitionStatus
// 显式覆盖 reason 写入 audit），保留 forward 主链。
var allowedTransitions = map[model.NcrStatus][]model.NcrStatus{
	model.NcrStatusOpen:               {model.NcrStatusContainment},
	model.NcrStatusContainment:        {model.NcrStatusInvestigation},
	model.NcrStatusInvestigation:      {model.NcrStatusPendingDisposition},
	model.NcrStatusPendingDisposition: {model.NcrStatusCorrective},
	model.NcrStatusCorrective:         {model.NcrStatusClosed},
	model.NcrStatusClosed:             {},
}

// AllowedTransitions returns the statuses allowed after `current` (server-derived
// so the frontend cannot hard-code its own list).
func AllowedTransitions(current model.NcrStatus) []model.NcrStatus {
	out := allowedTransitions[current]
	if out == nil {
		return []model.NcrStatus{}
	}
	cp := make([]model.NcrStatus, len(out))
	copy(cp, out)
	return cp
}

// IsAllowedTransition returns whether from→to is permitted.
func IsAllowedTransition(from, to model.NcrStatus) bool {
	for _, t := range allowedTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// TransitionStatus 推进 NCR 状态。admin only（路径级 + service 二次校验）。
//
//	D-08：手动覆盖 / 反向流转需填 reason，写入 ncr_steps audit 行。
func (s *Service) TransitionStatus(ctx context.Context, a actor.Actor, ncrID uint, to model.NcrStatus, reason string) (*model.Ncr, error) {
	if !a.HasPerm(model.PermNcrApprove) {
		return nil, service.ErrForbidden
	}
	if !a.IsAdmin() {
		return nil, service.ErrForbidden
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
	from := ncr.Status
	if !IsAllowedTransition(from, to) {
		tx.Rollback()
		return nil, service.ErrNcrInvalidStatus
	}

	ncr.Status = to
	if err := tx.Save(&ncr).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("save ncr status: %w", err)
	}

	now := time.Now()
	ownerID := a.UserID
	stepKey := model.NcrStepKeyAudit(string(to))
	content := fmt.Sprintf("[AUDIT] status: %s -> %s by %s at %s", from, to, a.Username, now.Format(time.RFC3339))
	if reason != "" {
		content += " | reason: " + reason
	}
	step := model.NcrStep{
		NcrID:   ncrID,
		Step:    stepKey,
		Content: content,
		OwnerID: &ownerID,
	}
	if err := tx.Create(&step).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create audit step: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit transition: %w", err)
	}
	return &ncr, nil
}