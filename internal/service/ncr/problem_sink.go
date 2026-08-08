package ncr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()
	entry, err := s.sinkToLibraryInTx(ctx, tx, ncrID)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit sink: %w", err)
	}
	return entry, nil
}

// sinkToLibraryInTx does the precondition checks + idempotent INSERT for a
// problem_library row within the caller's tx. The caller is responsible for
// commit/rollback. Used by both SinkToLibrary (its own tx) and Close (same tx
// as the close write, so a sink failure rolls the close back too — WR-03).
//
// [Fix 1.4] idempotency: the existing-row SELECT runs INSIDE the tx; if a row
// already exists for this ncr_id, return it directly.
func (s *Service) sinkToLibraryInTx(ctx context.Context, tx *gorm.DB, ncrID uint) (*model.ProblemLibrary, error) {
	var existing model.ProblemLibrary
	err := tx.WithContext(ctx).Where("ncr_id = ?", ncrID).First(&existing).Error
	switch {
	case err == nil:
		return &existing, nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, fmt.Errorf("lookup existing sink: %w", err)
	}

	var ncr model.Ncr
	if err := tx.First(&ncr, ncrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}
	if ncr.Status != model.NcrStatusClosed {
		return nil, service.ErrNcrInvalidStatus
	}

	var rootCauses []model.NcrCause
	if err := tx.Where("ncr_id = ? AND is_root = ?", ncrID, true).Find(&rootCauses).Error; err != nil {
		return nil, fmt.Errorf("load root causes: %w", err)
	}
	if len(rootCauses) == 0 {
		return nil, service.ErrNcrNoRootCause
	}

	// Align sink precondition with D3 (Phase 5 code-review WR-02): the three
	// required ICA segments (stock/wip/shipped) must each have >=1 row — not just
	// "any ica scope exists". validateD3 already encodes this exact rule.
	if err := validateD3(ctx, tx, &ncr); err != nil {
		return nil, err
	}

	summaries := make([]RootCauseSummary, 0, len(rootCauses))
	for _, c := range rootCauses {
		summaries = append(summaries, RootCauseSummary{
			ID: c.ID, Category: string(c.Category), Content: c.Content,
		})
	}
	rootJSON, err := json.Marshal(summaries)
	if err != nil {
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
		// WR-02 race-safe idempotency: a concurrent sink may have inserted the
		// row between our idempotency SELECT and this INSERT (the SELECT and
		// INSERT are both in-tx now, but under MySQL/REPEATABLE READ a second
		// writer can still win the unique index). Re-query and return the winner
		// instead of surfacing a UNIQUE violation to the caller.
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "UNIQUE") {
			var again model.ProblemLibrary
			if qErr := tx.WithContext(ctx).Where("ncr_id = ?", ncrID).First(&again).Error; qErr == nil {
				return &again, nil
			}
		}
		return nil, fmt.Errorf("insert problem_library: %w", err)
	}
	return &entry, nil
}