package ncr

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

// StepRequirement 给定 D-step 的最小集校验逻辑。
type StepRequirement struct {
	Validate func(ctx context.Context, db *gorm.DB, ncr *model.Ncr) error
}

// requiredIcaSegmentValues 是 D3 三段影响必填（不在 post_pca；post_pca 是 D5 可选）。
var requiredIcaSegmentValues = []model.NcrIcaSegment{
	model.IcaSegmentStock,
	model.IcaSegmentWip,
	model.IcaSegmentShipped,
}

// RequiredFields 是 8 D 的最小集校验（D-11）。
//
// 注意：D5 / D6 / D7 的硬必填字段集与「最小必填校验」解耦：D5/6/7 通过外部 service 在写入
// Content / Conclusion 时校验必填；这里的 map 覆盖 D-11 明列的「最小集」校验：
//
//   - D1 ≥1 成员 + ≥1 leader（前端表单 / 此处校验兜底）
//   - D3 ICA 三段每段 ≥1 行 + 每行 qty>0
//   - D4 ≥1 cause + ≥1 is_root=true + ≥1 level>=2
//   - D6 verification_record_id 非空
var RequiredFields = map[model.DStep]StepRequirement{
	model.DStepD1: {Validate: validateD1},
	model.DStepD3: {Validate: validateD3},
	model.DStepD4: {Validate: validateD4},
	model.DStepD6: {Validate: validateD6},
}

// ValidateAllCompletedSteps 校验前序 D 全过（被 handler 在 PUT /ncrs/:id/steps/:step 时调用）。
func (s *Service) ValidateAllCompletedSteps(ctx context.Context, ncr *model.Ncr, upTo model.DStep) error {
	order := []model.DStep{
		model.DStepD1, model.DStepD2, model.DStepD3, model.DStepD4,
		model.DStepD5, model.DStepD6, model.DStepD7, model.DStepD8,
	}
	for _, step := range order {
		if step == upTo {
			break
		}
		req, ok := RequiredFields[step]
		if !ok {
			continue
		}
		if err := req.Validate(ctx, s.DB, ncr); err != nil {
			return err
		}
	}
	return nil
}

func validateD1(ctx context.Context, db *gorm.DB, ncr *model.Ncr) error {
	var members []model.NcrTeamMember
	if err := db.WithContext(ctx).Where("ncr_id = ?", ncr.ID).Find(&members).Error; err != nil {
		return fmt.Errorf("load team: %w", err)
	}
	if len(members) == 0 {
		return service.ErrNcrTeamEmpty
	}
	hasLeader := false
	for _, m := range members {
		if m.RoleInD8 == "leader" {
			hasLeader = true
			break
		}
	}
	if !hasLeader {
		return service.ErrNcrNoLeader
	}
	return nil
}

func validateD3(ctx context.Context, db *gorm.DB, ncr *model.Ncr) error {
	var scopes []model.NcrIcaScope
	if err := db.WithContext(ctx).Where("ncr_id = ? AND segment IN ?", ncr.ID, requiredIcaSegmentValues).Find(&scopes).Error; err != nil {
		return fmt.Errorf("load ica scopes: %w", err)
	}
	if len(scopes) < len(requiredIcaSegmentValues) {
		return service.ErrNcrIcaMissingSegment
	}
	segments := map[model.NcrIcaSegment]bool{}
	for _, s := range scopes {
		if s.Qty <= 0 {
			return service.Validation(map[string]string{
				"qty": "必须 > 0 或删除该段",
			})
		}
		segments[s.Segment] = true
	}
	for _, need := range requiredIcaSegmentValues {
		if !segments[need] {
			return service.ErrNcrIcaMissingSegment
		}
	}
	return nil
}

func validateD4(ctx context.Context, db *gorm.DB, ncr *model.Ncr) error {
	var causes []model.NcrCause
	if err := db.WithContext(ctx).Where("ncr_id = ?", ncr.ID).Find(&causes).Error; err != nil {
		return fmt.Errorf("load causes: %w", err)
	}
	if len(causes) == 0 {
		return service.ErrNcrNoRootCause
	}
	hasRoot := false
	hasLevel2 := false
	for _, c := range causes {
		if c.IsRoot {
			hasRoot = true
		}
		if c.Level >= 2 {
			hasLevel2 = true
		}
	}
	if !hasRoot {
		return service.ErrNcrNoRootCause
	}
	if !hasLevel2 {
		return service.ErrNcrNoWhy5
	}
	return nil
}

func validateD6(ctx context.Context, db *gorm.DB, ncr *model.Ncr) error {
	if ncr.VerificationRecordID == nil {
		return service.ErrNcrNoVerificationRecord
	}
	return nil
}

// errors.As compatibility helper for BusinessError (some callers prefer Is).
func init() {
	if errors.Is(service.ErrNcrTeamEmpty, service.ErrNcrTeamEmpty) == false {
		// sanity; not used
	}
}