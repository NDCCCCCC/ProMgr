package dict

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Service centralizes the inspection-category dictionary. The vocabulary is
// deliberately separate from DictDefectCategory (NCR taxonomy) so the two
// reporting domains evolve independently.
type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// CreateInput describes a single dictionary row. The pair (code, parent_code)
// is the natural key; create is idempotent on existing code.
type CreateInput struct {
	Code       string
	Name       string
	ParentCode string
	SortOrder  int
	Enabled    bool
}

// UpdateInput lets admin edits flow through service-layer validation.
type UpdateInput struct {
	Name       *string
	ParentCode *string
	SortOrder  *int
	Enabled    *bool
}

// Node is the tree representation: a parent plus its direct children.
type Node struct {
	Category model.DictTestCategory
	Children []Node
}

// Create inserts a new dictionary row, failing on duplicate code.
func (s *Service) Create(ctx context.Context, a actor.Actor, in CreateInput) (*model.DictTestCategory, error) {
	if !a.HasPerm(model.PermTestParamWrite) {
		return nil, service.ErrForbidden
	}
	if in.Code == "" || in.Name == "" {
		return nil, service.Validation(map[string]string{
			"code": "required",
			"name": "required",
		})
	}
	var existing model.DictTestCategory
	if err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error; err == nil {
		return nil, service.ErrConflict
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("lookup dict test category: %w", err)
	}
	dc := model.DictTestCategory{
		Code:       in.Code,
		Name:       in.Name,
		ParentCode: in.ParentCode,
		SortOrder:  in.SortOrder,
		Enabled:    in.Enabled,
	}
	if !in.Enabled {
		dc.Enabled = false
	}
	if err := s.DB.WithContext(ctx).Create(&dc).Error; err != nil {
		return nil, fmt.Errorf("create dict test category: %w", err)
	}
	return &dc, nil
}

// Update mutates dictionary metadata.
func (s *Service) Update(ctx context.Context, a actor.Actor, id uint, in UpdateInput) (*model.DictTestCategory, error) {
	if !a.HasPerm(model.PermTestParamWrite) {
		return nil, service.ErrForbidden
	}
	var dc model.DictTestCategory
	if err := s.DB.WithContext(ctx).First(&dc, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDictCategoryNotFound
		}
		return nil, fmt.Errorf("lookup dict test category: %w", err)
	}
	if in.Name != nil {
		dc.Name = *in.Name
	}
	if in.ParentCode != nil {
		dc.ParentCode = *in.ParentCode
	}
	if in.SortOrder != nil {
		dc.SortOrder = *in.SortOrder
	}
	if in.Enabled != nil {
		dc.Enabled = *in.Enabled
	}
	if err := s.DB.WithContext(ctx).Save(&dc).Error; err != nil {
		return nil, fmt.Errorf("update dict test category: %w", err)
	}
	return &dc, nil
}

// Delete removes a dictionary row by ID. CASCADE cleanup of children is left
// to the caller (admin) — orphaning children keeps the dictionary intentional.
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermTestParamWrite) {
		return service.ErrForbidden
	}
	var dc model.DictTestCategory
	if err := s.DB.WithContext(ctx).First(&dc, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictCategoryNotFound
		}
		return fmt.Errorf("lookup dict test category: %w", err)
	}
	if err := s.DB.WithContext(ctx).Delete(&dc).Error; err != nil {
		return fmt.Errorf("delete dict test category: %w", err)
	}
	return nil
}

// ListTree returns the dictionary as a two-level tree. Top-level categories
// are followed by their direct children. Order is sort_order ASC.
func (s *Service) ListTree(ctx context.Context, a actor.Actor) ([]Node, error) {
	if !a.HasPerm(model.PermTestParamRead) {
		return nil, service.ErrForbidden
	}
	var rows []model.DictTestCategory
	if err := s.DB.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list dict test categories: %w", err)
	}

	buckets := make(map[string][]model.DictTestCategory, len(rows))
	var roots []model.DictTestCategory
	for _, r := range rows {
		if r.ParentCode == "" {
			roots = append(roots, r)
			continue
		}
		buckets[r.ParentCode] = append(buckets[r.ParentCode], r)
	}

	tree := make([]Node, 0, len(roots))
	for _, r := range roots {
		kids := buckets[r.Code]
		children := make([]Node, 0, len(kids))
		for _, k := range kids {
			children = append(children, Node{Category: k})
		}
		tree = append(tree, Node{Category: r, Children: children})
	}
	return tree, nil
}