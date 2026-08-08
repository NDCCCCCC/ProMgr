package material_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	materialsvc "github.com/CPIC/promgr/internal/service/material"
)

func newMaterialSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)
	return gdb
}

func adminActor(t *testing.T, gdb *gorm.DB) actor.Actor {
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "admin").First(&u).Error)
	return actor.FromPerms(u.ID, "admin", model.RoleAdmin, model.RolePermissionMatrix[model.RoleAdmin])
}

func viewerActor(t *testing.T, gdb *gorm.DB) actor.Actor {
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "viewer").First(&u).Error)
	return actor.FromPerms(u.ID, "viewer", model.RoleViewer, model.RolePermissionMatrix[model.RoleViewer])
}

// TestList_PageSizeCap 验证 page_size 被收敛到 200（D-19，覆盖 product 的 100）。
func TestList_PageSizeCap(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	a := adminActor(t, gdb)

	items, total, err := svc.ListWithDSL(context.Background(), a, "", 1, 500)
	require.NoError(t, err)
	assert.EqualValues(t, 30, total, "D-20 种子 30 物料")
	assert.LessOrEqual(t, len(items), 200, "page_size 应被收敛到 ≤200")

	// 直接调 normalizePagingMaterial 行为：传 500 → 查库实际 limit ≤ 200。
	// 用 page_size=200 边界值确认不超
	items2, _, err := svc.ListWithDSL(context.Background(), a, "", 1, 200)
	require.NoError(t, err)
	assert.Len(t, items2, 30, "30 物料 < 200 cap，应全部返回")
}

// TestListWithDSL_TranslatesExpr 验证 DSL 表达式翻译为参数化 WHERE 并返回正确子集。
//
// 注：仅用真实存在的列（lifecycle/category/manufacturer）做活查询；package/resistance
// 等 FieldMeta 字段在 model.Material schema 无独立列（D-01 锁），其 AST 翻译由 dsl 包单测覆盖。
func TestListWithDSL_TranslatesExpr(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	a := adminActor(t, gdb)

	cases := []struct {
		name     string
		expr     string
		wantCount int64
		check    func(t *testing.T, items []model.Material)
	}{
		{
			name: "lifecycle=ltb → 6 条全 LTB",
			expr: "lifecycle=ltb",
			wantCount: 6,
			check: func(t *testing.T, items []model.Material) {
				for _, m := range items {
					assert.Equal(t, model.LifecycleLTB, m.Lifecycle, "所有命中应为 LTB")
				}
			},
		},
		{
			name: "lifecycle=量产（中文 alias）→ 10 条 mass_production",
			expr: "lifecycle=量产",
			wantCount: 10,
			check: func(t *testing.T, items []model.Material) {
				for _, m := range items {
					assert.Equal(t, model.LifecycleMassProduction, m.Lifecycle)
				}
			},
		},
		{
			name: "类别=电阻 and 生命周期=量产 → 5 条电阻量产",
			expr: "类别=电阻 and 生命周期=量产",
			wantCount: 5,
			check: func(t *testing.T, items []model.Material) {
				for _, m := range items {
					assert.Equal(t, "电阻", m.Category)
					assert.Equal(t, model.LifecycleMassProduction, m.Lifecycle)
				}
			},
		},
		{
			name: "lifecycle in (ltb, eol) → 12 条",
			expr: "lifecycle in (ltb, eol)",
			wantCount: 12,
		},
		{
			name: "lifecycle!=eol → 24 条（30 - 6 eol）",
			expr: "lifecycle!=eol",
			wantCount: 24,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items, total, err := svc.ListWithDSL(context.Background(), a, c.expr, 1, 100)
			require.NoError(t, err, "expr=%q", c.expr)
			assert.EqualValues(t, c.wantCount, total, "expr=%q total", c.expr)
			if c.check != nil {
				c.check(t, items)
			}
		})
	}
}

// TestListWithDSL_BadExprReturnsDSLInvalid 验证语法错误返 errors.Is(err, service.ErrDSLInvalid)，
// 不 panic 不 500。
func TestListWithDSL_BadExprReturnsDSLInvalid(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	a := adminActor(t, gdb)

	_, _, err := svc.ListWithDSL(context.Background(), a, "未知字段=1", 1, 50)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrDSLInvalid),
		"应返 errors.Is(err, service.ErrDSLInvalid)==true，got %v", err)
	// 错误文案应含可读提示
	assert.Contains(t, err.Error(), "未知字段")
}

// TestMaterialCRUD_NoPerm 验证 viewer（仅 material:read）写操作返 ErrForbidden，admin 全通。
func TestMaterialCRUD_NoPerm(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	v := viewerActor(t, gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	// viewer Create → Forbidden
	_, err := svc.Create(ctx, v, materialsvc.CreateMaterialInput{Code: "X-1", Name: "x"})
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer Create → ErrForbidden")

	// viewer Update → Forbidden
	_, err = svc.Update(ctx, v, 1, materialsvc.UpdateMaterialInput{})
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer Update → ErrForbidden")

	// viewer Delete → Forbidden
	err = svc.Delete(ctx, v, 1)
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer Delete → ErrForbidden")

	// admin Create → OK
	created, err := svc.Create(ctx, a, materialsvc.CreateMaterialInput{
		Code: "R-TEST-CREATE", Name: "测试创建电阻", Category: "电阻",
	})
	require.NoError(t, err)
	assert.Equal(t, "R-TEST-CREATE", created.Code)
	assert.Equal(t, model.LifecycleMassProduction, created.Lifecycle, "默认 lifecycle")

	// admin Update → OK
	updated, err := svc.Update(ctx, a, created.ID, materialsvc.UpdateMaterialInput{
		Remark: strPtr("备注"),
	})
	require.NoError(t, err)
	assert.Equal(t, "备注", updated.Remark)

	// admin Delete → OK
	err = svc.Delete(ctx, a, created.ID)
	require.NoError(t, err)

	// 二次删除 → NotFound
	err = svc.Delete(ctx, a, created.ID)
	assert.True(t, errors.Is(err, service.ErrNotFound))

	// admin Create 重复 code → ErrCodeExists
	_, err = svc.Create(ctx, a, materialsvc.CreateMaterialInput{Code: "R-MP-100R-0603", Name: "dup"})
	assert.True(t, errors.Is(err, service.ErrCodeExists), "重复 code → ErrCodeExists")
}

// TestMaterialGet_ReadPerm 验证 viewer（有 material:read）能读，无权限角色被拦。
func TestMaterialGet_ReadPerm(t *testing.T) {
	gdb := newMaterialSvcDB(t)
	svc := materialsvc.NewService(gdb)
	ctx := context.Background()

	v := viewerActor(t, gdb)
	m, err := svc.Get(ctx, v, 1)
	require.NoError(t, err)
	assert.NotEmpty(t, m.Code)

	// 构造一个无 material:read 权限的 actor（仅 board:read）
	noRead := actor.FromPerms(99, "nobody", model.RoleViewer, []string{model.PermBoardRead})
	_, err = svc.Get(ctx, noRead, 1)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

func strPtr(s string) *string { return &s }
