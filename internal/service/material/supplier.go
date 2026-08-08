package material

// RED stubs — supplier.go（supplier/alt/graph 关系子域，挂 04-01 的 material.Service）。
//
// 完整实现在 GREEN 阶段替换；此处仅保留方法签名 + 入参类型，返回非哨兵错误让 _test.go
// 在断言上失败（避免 ErrValidation 等哨兵巧合命中导致假 GREEN）。

import (
	"context"
	"errors"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// errNotImplemented 是 RED 阶段的占位错误（非哨兵，确保测试断言失败）。
var errNotImplemented = errors.New("not implemented: RED stub")

// UpdateSupplierInput 是 UpdateSupplier 的入参。指针字段为 nil 表示不更新（partial update）。
type UpdateSupplierInput struct {
	SupplierPN *string
	LeadTime   *int
	MOQ        *int
	Price      *float64
	IsPrimary  *bool
}

// ListSuppliers 列出物料的全部供应商关系（含关联 Supplier）。
func (s *Service) ListSuppliers(ctx context.Context, a actor.Actor, materialID uint) ([]model.MaterialSupplier, error) {
	return nil, errNotImplemented
}

// UpdateSupplier 修改物料供应商关系（single-primary 不变量由 GREEN 实现在 tx 内保证）。
func (s *Service) UpdateSupplier(ctx context.Context, a actor.Actor, materialID, supplierID uint, in UpdateSupplierInput) (*model.MaterialSupplier, error) {
	return nil, errNotImplemented
}
