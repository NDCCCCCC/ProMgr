// Package product 提供产品型号（Product）的业务用例。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http。
// 错误用 sentinel（service.ErrForbidden / ErrCodeExists / ErrValidation），
// 由 handler 层统一映射成 HTTP 状态码 + 信封体。
package product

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

// Service 是产品型号业务用例的聚合根。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

// CreateProductInput 是 Create 的入参。
type CreateProductInput struct {
	Code        string
	Name        string
	Category    string
	Description string
	OwnerID     *uint
}

// UpdateProductInput 是 Update 的入参。零值表示不更新该字段（用指针区分）。
type UpdateProductInput struct {
	Name        *string
	Category    *string
	Description *string
}

// Create 新建一个产品型号。
//
// 权限：actor.HasPerm("product:write")；否则 ErrForbidden。
// 唯一性：code 全局唯一，重复返 ErrCodeExists。
func (s *Service) Create(ctx context.Context, a actor.Actor, in CreateProductInput) (*model.Product, error) {
	if !a.HasPerm(model.PermProductWrite) {
		return nil, service.ErrForbidden
	}
	if in.Code == "" || in.Name == "" {
		return nil, service.Validation(map[string]string{
			"code": "required",
			"name": "required",
		})
	}

	var existing model.Product
	err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
	switch {
	case err == nil:
		return nil, service.ErrCodeExists
	case err != gorm.ErrRecordNotFound:
		return nil, fmt.Errorf("lookup product: %w", err)
	}

	p := model.Product{
		Code:        in.Code,
		Name:        in.Name,
		Category:    in.Category,
		Description: in.Description,
		OwnerID:     in.OwnerID,
		Status:      model.ProductStatusActive,
	}
	if err := s.DB.WithContext(ctx).Create(&p).Error; err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}
	return &p, nil
}

// Update 修改产品型号基础字段。code 不允许修改（唯一键）。
func (s *Service) Update(ctx context.Context, a actor.Actor, id uint, in UpdateProductInput) (*model.Product, error) {
	if !a.HasPerm(model.PermProductWrite) {
		return nil, service.ErrForbidden
	}
	var p model.Product
	if err := s.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup product: %w", err)
	}
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Category != nil {
		p.Category = *in.Category
	}
	if in.Description != nil {
		p.Description = *in.Description
	}
	if err := s.DB.WithContext(ctx).Save(&p).Error; err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return &p, nil
}

// Get 返回单个产品型号详情。
//
// 权限：actor.HasPerm("product:read")；否则 ErrForbidden（与 List 一致）。
// 不存在：ErrNotFound。
func (s *Service) Get(ctx context.Context, a actor.Actor, id uint) (*model.Product, error) {
	if !a.HasPerm(model.PermProductRead) {
		return nil, service.ErrForbidden
	}
	var p model.Product
	if err := s.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup product: %w", err)
	}
	return &p, nil
}

// ListFilter 是 List 的过滤条件。
type ListFilter struct {
	Status   string
	Category string
	Page     int
	PageSize int
}

// List 返回分页列表。
func (s *Service) List(ctx context.Context, a actor.Actor, filter ListFilter) ([]model.Product, int64, error) {
	if !a.HasPerm(model.PermProductRead) {
		return nil, 0, service.ErrForbidden
	}
	page, pageSize := normalizePaging(filter.Page, filter.PageSize)

	q := s.DB.WithContext(ctx).Model(&model.Product{})
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	var items []model.Product
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return items, total, nil
}

// Deactivate 停用产品（D-22）。
//
// 权限：actor.HasPerm("product:deactivate")；否则 ErrForbidden。
// 行为：status → inactive，**不删行**。
func (s *Service) Deactivate(ctx context.Context, a actor.Actor, id uint) (*model.Product, error) {
	if !a.HasPerm(model.PermProductDeactivate) {
		return nil, service.ErrForbidden
	}
	var p model.Product
	if err := s.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup product: %w", err)
	}
	if p.Status == model.ProductStatusInactive {
		return &p, nil // 幂等：已停用返原对象
	}
	p.Status = model.ProductStatusInactive
	p.UpdatedAt = time.Now()
	if err := s.DB.WithContext(ctx).Model(&model.Product{}).
		Where("id = ?", id).
		Update("status", model.ProductStatusInactive).Error; err != nil {
		return nil, fmt.Errorf("deactivate product: %w", err)
	}
	return &p, nil
}

// Activate 重新启用产品（补齐 D-22 单向停用设计的反向路径）。
//
// 权限：actor.HasPerm("product:deactivate")（**复用停用权限码**，启停同属产品生命周期管理，
// 避免扩张 RBAC 矩阵）；否则 ErrForbidden。
// 行为：status → active。幂等：已 active 返原对象。
func (s *Service) Activate(ctx context.Context, a actor.Actor, id uint) (*model.Product, error) {
	if !a.HasPerm(model.PermProductDeactivate) {
		return nil, service.ErrForbidden
	}
	var p model.Product
	if err := s.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup product: %w", err)
	}
	if p.Status == model.ProductStatusActive {
		return &p, nil // 幂等：已启用返原对象
	}
	p.Status = model.ProductStatusActive
	p.UpdatedAt = time.Now()
	if err := s.DB.WithContext(ctx).Model(&model.Product{}).
		Where("id = ?", id).
		Update("status", model.ProductStatusActive).Error; err != nil {
		return nil, fmt.Errorf("activate product: %w", err)
	}
	return &p, nil
}

// normalizePaging 把 page/page_size 收敛到合法范围（D-15）。
func normalizePaging(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}