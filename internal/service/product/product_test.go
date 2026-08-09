// Package product 的 service 层单测。
//
// 关键不变量：
//   - Test 1: Create 成功 + DB 落库
//   - Test 2: 同 code 再次 Create → ErrCodeExists
//   - Test 3: Deactivate 后 CreateBatch → ErrProductInactive
package product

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
)

// newTestDB 内存 SQLite + 全部 schema。每个测试用唯一 DSN 避免污染。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(
		sqlite.Open(dsn),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	return gdb
}

func adminActor() actor.Actor {
	return actor.FromPerms(1, "admin", model.RoleAdmin, []string{
		model.PermUserRead, model.PermUserWrite,
		model.PermProductRead, model.PermProductWrite, model.PermProductDeactivate,
		model.PermBatchRead, model.PermBatchWrite, model.PermBatchDetail,
	})
}

func testerActor() actor.Actor {
	return actor.FromPerms(2, "tester1", model.RoleTester, []string{
		model.PermUserRead,
		model.PermProductRead, model.PermProductWrite,
		model.PermBatchRead, model.PermBatchWrite, model.PermBatchDetail,
	})
}

func viewerActor() actor.Actor {
	return actor.FromPerms(4, "viewer", model.RoleViewer, []string{
		model.PermUserRead,
		model.PermProductRead,
		model.PermBatchRead, model.PermBatchDetail,
	})
}

// TestProductCreate_Success 验证 Create 落库。
func TestProductCreate_Success(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	ctx := actor.WithActor(context.Background(), adminActor())

	p, err := svc.Create(ctx, adminActor(), CreateProductInput{
		Code:     "PRJ001",
		Name:     "测试项目",
		Category: "A",
	})
	require.NoError(t, err)
	assert.NotZero(t, p.ID)
	assert.Equal(t, "PRJ001", p.Code)
	assert.Equal(t, model.ProductStatusActive, p.Status)

	var dbCount int64
	require.NoError(t, gdb.Model(&model.Product{}).Count(&dbCount).Error)
	assert.EqualValues(t, 1, dbCount)
}

// TestProductCreate_DuplicateCode 验证重复 code 返 ErrCodeExists。
func TestProductCreate_DuplicateCode(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	a := adminActor()

	_, err := svc.Create(context.Background(), a, CreateProductInput{
		Code: "PRJ001", Name: "x", Category: "A",
	})
	require.NoError(t, err)

	_, err = svc.Create(context.Background(), a, CreateProductInput{
		Code: "PRJ001", Name: "y", Category: "A",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrCodeExists),
		"应返 ErrCodeExists，实际: %v", err)
}

// TestProductCreate_Forbidden 验证 viewer 调 Create 返 ErrForbidden。
func TestProductCreate_Forbidden(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	a := viewerActor()

	_, err := svc.Create(context.Background(), a, CreateProductInput{
		Code: "X", Name: "x", Category: "A",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestProductDeactivate 验证停用后状态变更。
func TestProductDeactivate(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	a := adminActor()

	p, err := svc.Create(context.Background(), a, CreateProductInput{
		Code: "PRJ001", Name: "x", Category: "A",
	})
	require.NoError(t, err)

	// tester 调 Deactivate → ErrForbidden（无 product:deactivate）
	_, err = svc.Deactivate(context.Background(), testerActor(), p.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))

	// admin 调 Deactivate → 200
	out, err := svc.Deactivate(context.Background(), a, p.ID)
	require.NoError(t, err)
	assert.Equal(t, model.ProductStatusInactive, out.Status)

	// 二次停用 → 幂等返 inactive
	out2, err := svc.Deactivate(context.Background(), a, p.ID)
	require.NoError(t, err)
	assert.Equal(t, model.ProductStatusInactive, out2.Status)
}

// TestProductActivate 验证启用后状态恢复（镜像 TestProductDeactivate；补齐 D-22 单向设计的反向路径）。
//
// 覆盖：
//   - tester/viewer → ErrForbidden（activate 复用 PermProductDeactivate，启停同属产品生命周期管理）
//   - admin 成功 → status=active + 返回对象
//   - 幂等：已 active 返原对象
//   - 不存在 id → ErrNotFound
func TestProductActivate(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	a := adminActor()

	// 先建并停用，作为 Activate 测试的起点
	p, err := svc.Create(context.Background(), a, CreateProductInput{
		Code: "PRJ001", Name: "x", Category: "A",
	})
	require.NoError(t, err)
	_, err = svc.Deactivate(context.Background(), a, p.ID)
	require.NoError(t, err)

	// tester 调 Activate → ErrForbidden（无 product:deactivate；activate 复用同 perm）
	_, err = svc.Activate(context.Background(), testerActor(), p.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))

	// viewer 调 Activate → ErrForbidden
	_, err = svc.Activate(context.Background(), viewerActor(), p.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))

	// admin 调 Activate → 200，status 恢复 active
	out, err := svc.Activate(context.Background(), a, p.ID)
	require.NoError(t, err)
	assert.Equal(t, model.ProductStatusActive, out.Status)

	// 二次启用 → 幂等返 active（不变）
	out2, err := svc.Activate(context.Background(), a, p.ID)
	require.NoError(t, err)
	assert.Equal(t, model.ProductStatusActive, out2.Status)

	// 不存在的 id → ErrNotFound
	_, err = svc.Activate(context.Background(), a, 99999)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNotFound))
}

// TestProductList_WithFilter 验证 List + 过滤。
func TestProductList_WithFilter(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	a := adminActor()

	for _, p := range []model.Product{
		{Code: "P1", Name: "a", Category: "A", Status: model.ProductStatusActive},
		{Code: "P2", Name: "b", Category: "B", Status: model.ProductStatusActive},
		{Code: "P3", Name: "c", Category: "A", Status: model.ProductStatusActive},
	} {
		require.NoError(t, gdb.Create(&p).Error)
	}

	// status=active → 3 条
	items, total, err := svc.List(context.Background(), a, ListFilter{Status: "active"})
	require.NoError(t, err)
	assert.EqualValues(t, 3, total)
	assert.Len(t, items, 3)

	// category=A → 2 条
	items, total, err = svc.List(context.Background(), a, ListFilter{Category: "A"})
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
}