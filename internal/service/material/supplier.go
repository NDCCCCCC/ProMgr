package material

// supplier.go —— 物料 × 供应商 关系子域（MAT-06），挂 04-01 的 material.Service。
//
// 核心不变量（single-primary，T-04-SINGLE-PRIMARY）：同一物料同时仅一行 is_primary=true。
// UpdateSupplier 在 is_primary 置 true 时用 s.DB.Transaction 在**同一 tx 内**先清同物料其他
// 主供再置本行 true，任一步失败整体回滚。SQLite WAL 单 writer 天然串行化同物料的并发 UPDATE。
//
// 架构不变量 #4：不引 gin/net/http（scripts/check_layering.sh 守卫）。

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// UpdateSupplierInput 是 UpdateSupplier 的入参。指针字段为 nil 表示不更新（partial update）。
type UpdateSupplierInput struct {
	SupplierPN *string
	LeadTime   *int
	MOQ        *int
	Price      *float64
	IsPrimary  *bool
}

// ListSuppliers 列出物料的全部供应商关系（含关联 Supplier，DTO 完整）。权限 material:read。
func (s *Service) ListSuppliers(ctx context.Context, a actor.Actor, materialID uint) ([]model.MaterialSupplier, error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, service.ErrForbidden
	}
	var items []model.MaterialSupplier
	if err := s.DB.WithContext(ctx).
		Preload("Supplier").
		Where("material_id = ?", materialID).
		Order("is_primary DESC, supplier_id ASC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list material suppliers: %w", err)
	}
	return items, nil
}

// UpdateSupplier 修改物料供应商关系。权限 material:supplier:write。
//
// single-primary 不变量：当 in.IsPrimary != nil && *in.IsPrimary == true 时，在 tx 内先清同物料
// 其他行的 is_primary=false，再写本行；任一步失败整体回滚。
func (s *Service) UpdateSupplier(ctx context.Context, a actor.Actor, materialID, supplierID uint, in UpdateSupplierInput) (*model.MaterialSupplier, error) {
	if !a.HasPerm(model.PermMaterialSupplierWrite) {
		return nil, service.ErrForbidden
	}
	var ms model.MaterialSupplier
	if err := s.DB.WithContext(ctx).
		Where("material_id = ? AND supplier_id = ?", materialID, supplierID).
		First(&ms).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup material supplier: %w", err)
	}

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先清同物料其他主供（single-primary 不变量核心）
		if in.IsPrimary != nil && *in.IsPrimary {
			if err := tx.Model(&model.MaterialSupplier{}).
				Where("material_id = ? AND supplier_id <> ?", materialID, supplierID).
				Update("is_primary", false).Error; err != nil {
				return fmt.Errorf("clear other primary suppliers: %w", err)
			}
		}
		// 用 map 形态写指针非 nil 字段（避开 GORM struct Updates 的零值跳过）
		updates := map[string]any{}
		if in.SupplierPN != nil {
			updates["supplier_pn"] = *in.SupplierPN
		}
		if in.LeadTime != nil {
			updates["lead_time"] = *in.LeadTime
		}
		if in.MOQ != nil {
			updates["moq"] = *in.MOQ
		}
		if in.Price != nil {
			updates["price"] = *in.Price
		}
		if in.IsPrimary != nil {
			updates["is_primary"] = *in.IsPrimary
		}
		if len(updates) > 0 {
			if err := tx.Model(&ms).Updates(updates).Error; err != nil {
				return fmt.Errorf("update material supplier: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 重新加载（带 Supplier 关联）返完整 DTO
	if err := s.DB.WithContext(ctx).Preload("Supplier").First(&ms, ms.ID).Error; err != nil {
		return nil, fmt.Errorf("reload material supplier: %w", err)
	}
	return &ms, nil
}
