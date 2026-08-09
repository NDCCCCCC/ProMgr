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

// AddTeamInput describes adding a team member (D1).
type AddTeamInput struct {
	UserID   uint
	Role     string // 研发/品质/工艺/生产
	IsLeader bool
}

// AddTeamMember inserts a row in ncr_team_members (D-16).
func (s *Service) AddTeamMember(ctx context.Context, a actor.Actor, ncrID uint, in AddTeamInput) (*model.NcrTeamMember, error) {
	if !a.HasPerm(model.PermNcrTeamWrite) {
		return nil, service.ErrForbidden
	}
	if in.UserID == 0 {
		return nil, service.Validation(map[string]string{"user_id": "required"})
	}
	role := in.Role
	if in.IsLeader {
		role = "leader"
	}
	if role == "" {
		return nil, service.Validation(map[string]string{"role": "required"})
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}

	var existing model.NcrTeamMember
	err := s.DB.WithContext(ctx).
		Where("ncr_id = ? AND user_id = ?", ncrID, in.UserID).
		First(&existing).Error
	switch {
	case err == nil:
		return nil, service.ErrNcrTeamMemberExists
	case err != gorm.ErrRecordNotFound:
		return nil, fmt.Errorf("lookup team member: %w", err)
	}

	tm := model.NcrTeamMember{
		NcrID:    ncrID,
		UserID:   in.UserID,
		RoleInD8: role,
	}
	if err := s.DB.WithContext(ctx).Create(&tm).Error; err != nil {
		return nil, fmt.Errorf("create team member: %w", err)
	}
	// Reload with User so the handler can serialize user_display_name (WR-04).
	if err := s.DB.WithContext(ctx).Preload("User").First(&tm, tm.ID).Error; err != nil {
		return nil, fmt.Errorf("reload team member: %w", err)
	}
	return &tm, nil
}

// ListTeam returns all team members of an NCR.
func (s *Service) ListTeam(ctx context.Context, a actor.Actor, ncrID uint) ([]model.NcrTeamMember, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, service.ErrForbidden
	}
	var members []model.NcrTeamMember
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("id").Preload("User").Find(&members).Error; err != nil {
		return nil, fmt.Errorf("list team: %w", err)
	}
	return members, nil
}

// DeleteTeamMember removes a single team member row.
func (s *Service) DeleteTeamMember(ctx context.Context, a actor.Actor, ncrID, mid uint) error {
	if !a.HasPerm(model.PermNcrTeamWrite) {
		return service.ErrForbidden
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return err
	}
	var tm model.NcrTeamMember
	if err := s.DB.WithContext(ctx).First(&tm, mid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return fmt.Errorf("lookup team member: %w", err)
	}
	if tm.NcrID != ncrID {
		return service.ErrNotFound
	}
	if err := s.DB.WithContext(ctx).Delete(&tm).Error; err != nil {
		return fmt.Errorf("delete team member: %w", err)
	}
	return nil
}

// AddScope inserts a row in ncr_ica_scopes (D3).
//
// Business checks (D-18): segment ∈ {stock, wip, shipped, post_pca}; qty > 0.
func (s *Service) AddScope(ctx context.Context, a actor.Actor, ncrID uint, segment model.NcrIcaSegment, qty int, action model.NcrIcaAction, effectiveAt time.Time, note string) (*model.NcrIcaScope, error) {
	if !a.HasPerm(model.PermNcrCauseWrite) {
		return nil, service.ErrForbidden
	}
	switch segment {
	case model.IcaSegmentStock, model.IcaSegmentWip, model.IcaSegmentShipped, model.IcaSegmentPostPca:
	default:
		return nil, service.ErrNcrIcaSegmentInvalid
	}
	if qty <= 0 {
		return nil, service.Validation(map[string]string{"qty": "必须 > 0"})
	}
	if action == "" {
		return nil, service.Validation(map[string]string{"action": "required"})
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return nil, err
	}

	scope := model.NcrIcaScope{
		NcrID:       ncrID,
		Segment:     segment,
		Qty:         qty,
		Action:      action,
		EffectiveAt: effectiveAt,
		Note:        note,
	}
	if err := s.DB.WithContext(ctx).Create(&scope).Error; err != nil {
		return nil, fmt.Errorf("create ica scope: %w", err)
	}
	return &scope, nil
}

// ListScopes returns all scopes for an NCR.
func (s *Service) ListScopes(ctx context.Context, a actor.Actor, ncrID uint) ([]model.NcrIcaScope, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, service.ErrForbidden
	}
	var scopes []model.NcrIcaScope
	if err := s.DB.WithContext(ctx).Where("ncr_id = ?", ncrID).Order("segment, id").Find(&scopes).Error; err != nil {
		return nil, fmt.Errorf("list scopes: %w", err)
	}
	return scopes, nil
}

// DeleteScope removes one ICA scope row.
func (s *Service) DeleteScope(ctx context.Context, a actor.Actor, ncrID, scopeID uint) error {
	if !a.HasPerm(model.PermNcrCauseWrite) {
		return service.ErrForbidden
	}
	if err := s.assertCanMutate(ctx, a, ncrID); err != nil {
		return err
	}
	var scope model.NcrIcaScope
	if err := s.DB.WithContext(ctx).First(&scope, scopeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return fmt.Errorf("lookup ica scope: %w", err)
	}
	if scope.NcrID != ncrID {
		return service.ErrNotFound
	}
	if err := s.DB.WithContext(ctx).Delete(&scope).Error; err != nil {
		return fmt.Errorf("delete scope: %w", err)
	}
	return nil
}

// ListAttachments returns attachments scoped to a single NCR (Fix 3.1).
//
// biz_type is hard-coded to "ncr" — there is no parameter that can override it.
func (s *Service) ListAttachments(ctx context.Context, a actor.Actor, ncrID uint) ([]model.Attachment, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, service.ErrForbidden
	}
	var ncr model.Ncr
	if err := s.DB.WithContext(ctx).First(&ncr, ncrID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNcrNotFound
		}
		return nil, fmt.Errorf("lookup ncr: %w", err)
	}
	var atts []model.Attachment
	if err := s.DB.WithContext(ctx).
		Where("biz_type = ? AND biz_id = ?", "ncr", ncrID).
		Order("id DESC").
		Find(&atts).Error; err != nil {
		return nil, fmt.Errorf("list attachments: %w", err)
	}
	return atts, nil
}

// ListDefectCategories returns the enabled defect dictionary rows (Fix 3.3).
func (s *Service) ListDefectCategories(ctx context.Context, a actor.Actor) ([]model.DictDefectCategory, error) {
	if !a.HasPerm(model.PermNcrRead) {
		return nil, service.ErrForbidden
	}
	var cats []model.DictDefectCategory
	if err := s.DB.WithContext(ctx).
		Where("enabled = ?", true).
		Order("sort_order asc, code asc").
		Find(&cats).Error; err != nil {
		return nil, fmt.Errorf("list defect categories: %w", err)
	}
	return cats, nil
}

// GetTestRecordItemHandoff builds the 11-field prefill context for the NCR new page.
func (s *Service) GetTestRecordItemHandoff(ctx context.Context, a actor.Actor, itemID uint) (*HandoffContext, error) {
	if !a.HasPerm(model.PermNcrWrite) {
		return nil, service.ErrForbidden
	}
	var item model.TestRecordItem
	if err := s.DB.WithContext(ctx).First(&item, itemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup item: %w", err)
	}
	var record model.TestRecord
	if err := s.DB.WithContext(ctx).First(&record, item.RecordID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup record: %w", err)
	}
	var batch model.Batch
	if err := s.DB.WithContext(ctx).First(&batch, record.BatchID).Error; err != nil {
		return nil, fmt.Errorf("lookup batch: %w", err)
	}
	return &HandoffContext{
		ProductID:     &batch.ProductID,
		BatchID:       batch.ID,
		TaskID:        record.TaskID,
		RecordID:      record.ID,
		ItemID:        item.ID,
		ParamID:       item.ParamID,
		DefectCode:    item.DefectCode,
		MeasuredValue: item.ValueNum,
		LSL:           item.SnapshotLSL,
		USL:           item.SnapshotUSL,
		SampleNo:      record.SampleNo,
	}, nil
}