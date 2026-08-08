package testparam

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Service is the TestParam inspection-dictionary service.
type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// CreateInput is the parameter-creation payload.
type CreateInput struct {
	ProductID *uint
	Code      string
	Name      string
	ParamType model.ParamType
	Unit      string
	USL       *float64
	LSL       *float64
	Options   string
	Required  bool
	SortOrder int
}

// UpdateInput carries the partial-update fields. Nil means "do not change".
type UpdateInput struct {
	ProductID *uint
	Name      *string
	Unit      *string
	USL       *float64
	LSL       *float64
	Options   *string
	Required  *bool
	SortOrder *int
}

// ListMerged returns the merged set of inspection parameters visible to the
// caller for a given product. The query orders product-scoped rows first, then
// de-duplicates by code so a product override always beats a global row.
func (s *Service) ListMerged(ctx context.Context, a actor.Actor, productID uint, scope string) ([]model.TestParam, error) {
	if !a.HasPerm(model.PermTestParamRead) {
		return nil, service.ErrForbidden
	}

	q := s.DB.WithContext(ctx).Model(&model.TestParam{})
	switch scope {
	case "global":
		q = q.Where("product_id IS NULL")
	case "product":
		if productID == 0 {
			q = q.Where("product_id IS NOT NULL")
		} else {
			q = q.Where("product_id = ?", productID)
		}
	default:
		if productID == 0 {
			q = q.Where("product_id IS NULL")
		} else {
			q = q.Where("product_id IS NULL OR product_id = ?", productID)
		}
	}

	var items []model.TestParam
	if err := q.Order("product_id DESC, sort_order ASC, id ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list test params: %w", err)
	}

	seen := make(map[string]struct{}, len(items))
	out := make([]model.TestParam, 0, len(items))
	for _, it := range items {
		if _, ok := seen[it.Code]; ok {
			continue
		}
		seen[it.Code] = struct{}{}
		out = append(out, it)
	}
	return out, nil
}

// ListAll returns every TestParam row (admin/diagnostic usage only).
func (s *Service) ListAll(ctx context.Context, a actor.Actor) ([]model.TestParam, error) {
	if !a.HasPerm(model.PermTestParamRead) {
		return nil, service.ErrForbidden
	}
	var items []model.TestParam
	if err := s.DB.WithContext(ctx).Order("product_id DESC, sort_order ASC, id ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list all test params: %w", err)
	}
	return items, nil
}