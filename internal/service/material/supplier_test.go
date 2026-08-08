package material_test

// 04-02 supplier service 单测：single-primary 不变量（tx 内清旧+置新）+ 聚合返回 + RBAC + NotFound。
//
// 测试 setup 用直接 DB 插入（不依赖被测的 service 方法），仅对「被测方法」调 service，
// 保证 RED 阶段断言失败而非 setup 失败。

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	materialsvc "github.com/CPIC/promgr/internal/service/material"
)

// testerActor 构造一个 tester 角色 actor（有 supplier:write/alt:write，无 delete）。
func testerActor(t *testing.T, gdb *gorm.DB) actor.Actor {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "tester1").First(&u).Error)
	return actor.FromPerms(u.ID, "tester1", model.RoleTester, model.RolePermissionMatrix[model.RoleTester])
}

func boolPtr(v bool) *bool   { return &v }
func intPtr(v int) *int       { return &v }
func floatPtr(v float64) *float64 { return &v }

// createTestMaterial 直接 DB 插入一条物料（唯一 code 避免与种子冲突）。
func createTestMaterial(t *testing.T, gdb *gorm.DB, code, name string, lc model.Lifecycle) *model.Material {
	t.Helper()
	if lc == "" {
		lc = model.LifecycleMassProduction
	}
	m := model.Material{Code: code, Name: name, Lifecycle: lc}
	require.NoError(t, gdb.Create(&m).Error)
	return &m
}

// createTestSupplier 直接 DB 插入一条供应商。
func createTestSupplier(t *testing.T, gdb *gorm.DB, code, name string, isAVL bool) *model.Supplier {
	t.Helper()
	s := model.Supplier{Code: code, Name: name, IsAVL: isAVL, QualityRank: "A"}
	require.NoError(t, gdb.Create(&s).Error)
	return &s
}

// linkSupplier 直接 DB 插入一条 material_supplier 关系。
func linkSupplier(t *testing.T, gdb *gorm.DB, materialID, supplierID uint, isPrimary bool) *model.MaterialSupplier {
	t.Helper()
	ms := model.MaterialSupplier{
		MaterialID: materialID,
		SupplierID: supplierID,
		IsPrimary:  isPrimary,
		LeadTime:   14,
		MOQ:        1000,
	}
	require.NoError(t, gdb.Create(&ms).Error)
	return &ms
}

// TestSupplier_SinglePrimaryInvariant 验证 single-primary 不变量：
// 将 S2 置主供后，同物料仅 S2.IsPrimary==true，S1 被清为 false（同 tx 内先清后置）。
func TestSupplier_SinglePrimaryInvariant(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	m := createTestMaterial(t, gdb, "T-SUP-M", "测试主供物料", model.LifecycleMassProduction)
	s1 := createTestSupplier(t, gdb, "T-SUP-S1", "供应商一", true)
	s2 := createTestSupplier(t, gdb, "T-SUP-S2", "供应商二", false)
	linkSupplier(t, gdb, m.ID, s1.ID, true)
	linkSupplier(t, gdb, m.ID, s2.ID, false)

	updated, err := svc.UpdateSupplier(ctx, admin, m.ID, s2.ID, materialsvc.UpdateSupplierInput{
		IsPrimary: boolPtr(true),
	})
	require.NoError(t, err)
	assert.True(t, updated.IsPrimary, "返回行 IsPrimary==true")

	// 查全表：同物料仅一行 is_primary==true，且为 s2
	var rows []model.MaterialSupplier
	require.NoError(t, gdb.Where("material_id = ?", m.ID).Order("supplier_id ASC").Find(&rows).Error)
	primaryCount := 0
	primarySupplierID := uint(0)
	for _, r := range rows {
		if r.IsPrimary {
			primaryCount++
			primarySupplierID = r.SupplierID
		}
	}
	assert.Equal(t, 1, primaryCount, "单主供不变量：同物料仅一行 is_primary==true")
	assert.Equal(t, s2.ID, primarySupplierID, "主供应切到 s2")
}

// TestSupplier_ListReturnsAggregated 验证返回行含供货属性 + 关联 Supplier.Code/Name/IsAVL。
func TestSupplier_ListReturnsAggregated(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	m := createTestMaterial(t, gdb, "T-SUP-LIST", "测试列表聚合", model.LifecycleMassProduction)
	s1 := createTestSupplier(t, gdb, "T-SUP-LIST-S1", "聚合供应商一", true)
	linkSupplier(t, gdb, m.ID, s1.ID, true)

	rows, err := svc.ListSuppliers(ctx, admin, m.ID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	r := rows[0]
	assert.Equal(t, "T-SUP-LIST-S1", r.Supplier.Code, "Preload Supplier.Code")
	assert.Equal(t, "聚合供应商一", r.Supplier.Name, "Preload Supplier.Name")
	assert.True(t, r.Supplier.IsAVL, "Preload Supplier.IsAVL")
	assert.Equal(t, 14, r.LeadTime)
	assert.Equal(t, 1000, r.MOQ)
	assert.True(t, r.IsPrimary)
}

// TestSupplier_Update_NoPerm 验证 viewer（无 supplier:write）→ ErrForbidden；tester（有）→ OK。
func TestSupplier_Update_NoPerm(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	viewer := viewerActor(t, gdb)
	tester := testerActor(t, gdb)

	m := createTestMaterial(t, gdb, "T-SUP-PERM", "测试权限", model.LifecycleMassProduction)
	s := createTestSupplier(t, gdb, "T-SUP-PERM-S", "权限供应商", true)
	linkSupplier(t, gdb, m.ID, s.ID, true)

	// viewer → Forbidden
	_, err := svc.UpdateSupplier(ctx, viewer, m.ID, s.ID, materialsvc.UpdateSupplierInput{
		LeadTime: intPtr(30),
	})
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer UpdateSupplier → ErrForbidden")

	// tester → OK
	_, err = svc.UpdateSupplier(ctx, tester, m.ID, s.ID, materialsvc.UpdateSupplierInput{
		LeadTime: intPtr(30),
	})
	assert.NoError(t, err, "tester（有 supplier:write）UpdateSupplier → OK")
}

// TestSupplier_NotFound 验证不存在的 supplier 关系 → ErrNotFound。
func TestSupplier_NotFound(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()
	admin := adminActor(t, gdb)

	m := createTestMaterial(t, gdb, "T-SUP-NF", "测试不存在", model.LifecycleMassProduction)

	_, err := svc.UpdateSupplier(ctx, admin, m.ID, 999999, materialsvc.UpdateSupplierInput{
		LeadTime: intPtr(7),
	})
	assert.True(t, errors.Is(err, service.ErrNotFound), "不存在的 supplier → ErrNotFound")
}
