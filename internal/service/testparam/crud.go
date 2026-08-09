package testparam

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Create inserts a new inspection parameter. Codes must be globally unique
// across global and product-scoped rows.
func (s *Service) Create(ctx context.Context, a actor.Actor, in CreateInput) (*model.TestParam, error) {
	if !a.HasPerm(model.PermTestParamWrite) {
		return nil, service.ErrForbidden
	}
	if in.Code == "" || in.Name == "" || in.ParamType == "" {
		return nil, service.Validation(map[string]string{
			"code":       "required",
			"name":       "required",
			"param_type": "required",
		})
	}
	if in.ParamType == model.ParamTypeNumber && in.USL == nil && in.LSL == nil {
		return nil, service.Validation(map[string]string{
			"usl/lsl": "数值型参数至少需要 USL 或 LSL 之一",
		})
	}
	if err := validateLimits(in.ParamType, in.USL, in.LSL); err != nil {
		return nil, err
	}
	if in.ParamType == model.ParamTypeEnum && in.Options == "" {
		return nil, service.Validation(map[string]string{
			"options": "枚举型参数必须提供候选值",
		})
	}

	var existing model.TestParam
	err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
	switch {
	case err == nil:
		return nil, ErrTestParamCodeConflict
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, fmt.Errorf("lookup test param: %w", err)
	}

	tp := model.TestParam{
		ProductID: in.ProductID,
		Code:      in.Code,
		Name:      in.Name,
		ParamType: in.ParamType,
		Unit:      in.Unit,
		USL:       in.USL,
		LSL:       in.LSL,
		Options:   in.Options,
		Required:  in.Required,
		SortOrder: in.SortOrder,
	}
	if err := s.DB.WithContext(ctx).Create(&tp).Error; err != nil {
		return nil, fmt.Errorf("create test param: %w", err)
	}
	return &tp, nil
}

// Get fetches a TestParam by ID.
func (s *Service) Get(ctx context.Context, a actor.Actor, id uint) (*model.TestParam, error) {
	if !a.HasPerm(model.PermTestParamRead) {
		return nil, service.ErrForbidden
	}
	var tp model.TestParam
	if err := s.DB.WithContext(ctx).First(&tp, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestParamNotFound
		}
		return nil, fmt.Errorf("lookup test param: %w", err)
	}
	return &tp, nil
}

// Update mutates an existing TestParam. Code is preserved for cross-row
// referential integrity (TestRecordItem.ParamID).
func (s *Service) Update(ctx context.Context, a actor.Actor, id uint, in UpdateInput) (*model.TestParam, error) {
	if !a.HasPerm(model.PermTestParamWrite) {
		return nil, service.ErrForbidden
	}
	var tp model.TestParam
	if err := s.DB.WithContext(ctx).First(&tp, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTestParamNotFound
		}
		return nil, fmt.Errorf("lookup test param: %w", err)
	}
	if in.ProductID != nil {
		tp.ProductID = in.ProductID
	}
	if in.Name != nil {
		tp.Name = *in.Name
	}
	if in.Unit != nil {
		tp.Unit = *in.Unit
	}
	if in.USL != nil {
		tp.USL = in.USL
	}
	if in.LSL != nil {
		tp.LSL = in.LSL
	}
	if in.Options != nil {
		tp.Options = *in.Options
	}
	if in.Required != nil {
		tp.Required = *in.Required
	}
	if in.SortOrder != nil {
		tp.SortOrder = *in.SortOrder
	}
	// 合并更新后复查规格上下界（WR-09）：USL < LSL 会让闭区间判定恒为 NG。
	if err := validateLimits(tp.ParamType, tp.USL, tp.LSL); err != nil {
		return nil, err
	}
	if err := s.DB.WithContext(ctx).Save(&tp).Error; err != nil {
		return nil, fmt.Errorf("update test param: %w", err)
	}
	return &tp, nil
}

// validateLimits 校验数值型参数的规格上下界：
//   - 仅在 ParamType == number 时校验（text/enum/bool 无数值规格）；
//   - USL 与 LSL 同时给出时必须满足 USL >= LSL，否则闭区间 [LSL, USL] 为空，
//     JudgeItem 会把所有实测值判 NG（WR-09）。
//
// 单边规格（只给 USL 或只给 LSL）合法，不做比较。
func validateLimits(paramType model.ParamType, usl, lsl *float64) error {
	if paramType != model.ParamTypeNumber {
		return nil
	}
	if usl != nil && lsl != nil && *usl < *lsl {
		return service.Validation(map[string]string{
			"usl/lsl": "USL 不得小于 LSL（规格闭区间为空会导致全部判 NG）",
		})
	}
	return nil
}

// Delete removes a TestParam by ID.
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermTestParamWrite) {
		return service.ErrForbidden
	}
	var tp model.TestParam
	if err := s.DB.WithContext(ctx).First(&tp, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTestParamNotFound
		}
		return fmt.Errorf("lookup test param: %w", err)
	}
	if err := s.DB.WithContext(ctx).Delete(&tp).Error; err != nil {
		return fmt.Errorf("delete test param: %w", err)
	}
	return nil
}