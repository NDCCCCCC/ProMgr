// Package batch 提供试制批次（Batch）的业务用例。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http。
// 错误用 sentinel（service.ErrForbidden / ErrCodeExists / ErrValidation / ErrProductInactive）。
//
// D-23 Batch.code 生成规则：<product_code>-<stage>-<seq:02d>；允许手填，手填值已存在返 ErrCodeExists。
// D-22 Product.status：active 才能新建批次；inactive 返 ErrProductInactive。
// PROD-04 BatchDetail 真实聚合：3 次独立 GORM COUNT，**非**硬编码 0。
package batch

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

// Service 是批次用例的聚合根。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

// CreateBatchInput 是 Create 的入参。Code 可为空（自动生成）。
type CreateBatchInput struct {
	ProductID uint
	Code      string
	Name      string
	Stage     model.Stage
	Status    model.BatchStatus
	PlanStart *time.Time
	PlanEnd   *time.Time
	OwnerID   *uint
	PlanQty   int
	Remark    string
}

// Create 新建一个试制批次。
//
// 权限：actor.HasPerm("batch:write")；否则 ErrForbidden。
// 校验：
//   - 必填 product_id / name / stage
//   - product 必须 status=active（否则 ErrProductInactive）
//   - code 为空则自动生成；非空则校验全局唯一（ErrCodeExists）
func (s *Service) Create(ctx context.Context, a actor.Actor, in CreateBatchInput) (*model.Batch, error) {
	if !a.HasPerm(model.PermBatchWrite) {
		return nil, service.ErrForbidden
	}
	if in.ProductID == 0 || in.Name == "" || in.Stage == "" {
		return nil, service.Validation(map[string]string{
			"product_id": "required",
			"name":       "required",
			"stage":      "required",
		})
	}

	// 加载 Product 校验 active
	var p model.Product
	if err := s.DB.WithContext(ctx).First(&p, in.ProductID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup product: %w", err)
	}
	if p.Status != model.ProductStatusActive {
		return nil, service.ErrProductInactive
	}

	// 处理 code：手填校验唯一；空走 generator
	code := in.Code
	if code == "" {
		gen, err := GenerateBatchCode(s.DB, p.Code, in.Stage)
		if err != nil {
			return nil, err
		}
		code = gen
	} else {
		var existing model.Batch
		err := s.DB.WithContext(ctx).Where("code = ?", code).First(&existing).Error
		if err == nil {
			return nil, service.ErrCodeExists
		}
		if err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("lookup batch by code: %w", err)
		}
	}

	status := in.Status
	if status == "" {
		status = model.BatchStatusPlanned
	}

	b := model.Batch{
		Code:        code,
		Name:        in.Name,
		ProductID:   in.ProductID,
		Stage:       in.Stage,
		Status:      status,
		PlanStartAt: in.PlanStart,
		PlanEndAt:   in.PlanEnd,
		OwnerID:     in.OwnerID,
		PlanQty:     in.PlanQty,
		Remark:      in.Remark,
	}
	if err := s.DB.WithContext(ctx).Create(&b).Error; err != nil {
		return nil, fmt.Errorf("create batch: %w", err)
	}
	return &b, nil
}

// ListFilter 是 List 的过滤条件（D-15 + PROD-03）。
type ListFilter struct {
	ProductID uint
	Stage     string
	Status    string
	Page      int
	PageSize  int
}

// List 返回分页列表。
func (s *Service) List(ctx context.Context, a actor.Actor, filter ListFilter) ([]model.Batch, int64, error) {
	if !a.HasPerm(model.PermBatchRead) {
		return nil, 0, service.ErrForbidden
	}
	page, pageSize := normalizePaging(filter.Page, filter.PageSize)

	q := s.DB.WithContext(ctx).Model(&model.Batch{})
	if filter.ProductID > 0 {
		q = q.Where("product_id = ?", filter.ProductID)
	}
	if filter.Stage != "" {
		q = q.Where("stage = ?", filter.Stage)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count batches: %w", err)
	}

	var items []model.Batch
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list batches: %w", err)
	}
	return items, total, nil
}

// DetailCounts 是批次详情页的实时 COUNT 聚合（PROD-04）。
type DetailCounts struct {
	Tasks   int64 `json:"tasks"`
	Records int64 `json:"records"`
	Ncrs    int64 `json:"ncrs"`
}

// Detail 返回 batch + 实时聚合 counts。
//
// 关键不变量（PROD-04 — 真实 GORM 聚合，非硬编码 0）：
//   - 3 次独立 db.Model(...).Where(...).Count(&n)
//   - 空批次自然返 0；D-20 seed 后演示批次应返 tasks=8
func (s *Service) Detail(ctx context.Context, a actor.Actor, id uint) (*model.Batch, DetailCounts, error) {
	if !a.HasPerm(model.PermBatchDetail) {
		return nil, DetailCounts{}, service.ErrForbidden
	}
	var b model.Batch
	if err := s.DB.WithContext(ctx).First(&b, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, DetailCounts{}, service.ErrNotFound
		}
		return nil, DetailCounts{}, fmt.Errorf("lookup batch: %w", err)
	}

	var counts DetailCounts

	// 工单：COUNT(test_tasks WHERE batch_id = ?)
	if err := s.DB.WithContext(ctx).Model(&model.TestTask{}).
		Where("batch_id = ?", id).
		Count(&counts.Tasks).Error; err != nil {
		return nil, DetailCounts{}, fmt.Errorf("count tasks: %w", err)
	}

	// 检验：COUNT(test_records WHERE batch_id = ?)
	if err := s.DB.WithContext(ctx).Model(&model.TestRecord{}).
		Where("batch_id = ?", id).
		Count(&counts.Records).Error; err != nil {
		return nil, DetailCounts{}, fmt.Errorf("count records: %w", err)
	}

	// 异常单：COUNT(ncrs WHERE batch_id = ?)
	if err := s.DB.WithContext(ctx).Model(&model.Ncr{}).
		Where("batch_id = ?", id).
		Count(&counts.Ncrs).Error; err != nil {
		return nil, DetailCounts{}, fmt.Errorf("count ncrs: %w", err)
	}

	return &b, counts, nil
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