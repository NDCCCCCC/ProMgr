package ncr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// SinkToLibrary persists a ProblemLibrary entry for the closed NCR (NCR-14).
//
// [Fix 1.4] idempotency: short-circuit before any precondition checks. If a
// problem_library row already exists for this ncr_id, return it directly — no
// second INSERT, no UNIQUE constraint failure.
//
// Preconditions when no row exists yet:
//   - status == closed
//   - at least one is_root=true cause
//   - at least one ncr_ica_scopes row
type RootCauseSummary struct {
	ID       uint   `json:"id"`
	Category string `json:"category"`
	Content  string `json:"content"`
}

func (s *Service) SinkToLibrary(ctx context.Context, a actor.Actor, ncrID uint) (*model.ProblemLibrary, error) {
	if !a.HasPerm(model.PermNcrClose) {
		return nil, service.ErrForbidden
	}

	// Fix 1.4: idempotency short-circuit BEFORE preconditions.
	var existing model.ProblemLibrary
	err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).First(&existing).Error
	switch {
	case err == nil:
		return &existing, nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, fmt.Errorf("lookup existing sink: %w", err)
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
	if ncr.Status != model.NcrStatusClosed {
		tx.Rollback()
		return nil, service.ErrNcrInvalidStatus
	}

	var rootCauses []model.NcrCause
	if err := tx.Where("ncr_id = ? AND is_root = ?", ncrID, true).Find(&rootCauses).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("load root causes: %w", err)
	}
	if len(rootCauses) == 0 {
		tx.Rollback()
		return nil, service.ErrNcrNoRootCause
	}

	var icaCount int64
	if err := tx.Model(&model.NcrIcaScope{}).Where("ncr_id = ?", ncrID).Count(&icaCount).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("count ica scopes: %w", err)
	}
	if icaCount == 0 {
		tx.Rollback()
		return nil, service.Validation(map[string]string{"ica_scopes": "D3 三段影响未填写"})
	}

	summaries := make([]RootCauseSummary, 0, len(rootCauses))
	for _, c := range rootCauses {
		summaries = append(summaries, RootCauseSummary{
			ID: c.ID, Category: string(c.Category), Content: c.Content,
		})
	}
	rootJSON, err := json.Marshal(summaries)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("marshal root causes: %w", err)
	}

	var d5 model.NcrStep
	pcaSummary := ""
	if err := tx.Where("ncr_id = ? AND step = ?", ncrID, model.DStepD5).First(&d5).Error; err == nil {
		pcaSummary = d5.Conclusion
	}

	entry := model.ProblemLibrary{
		NcrID:          ncrID,
		DefectCode:     ncr.DefectCode,
		Severity:       string(ncr.Severity),
		RootCausesJSON: string(rootJSON),
		PCASummary:     pcaSummary,
	}
	if err := tx.Create(&entry).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("insert problem_library: %w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit sink: %w", err)
	}
	return &entry, nil
}