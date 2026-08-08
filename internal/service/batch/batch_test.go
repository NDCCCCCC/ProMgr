package batch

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
	"github.com/CPIC/promgr/internal/service/product"
)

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

func seedProduct(t *testing.T, gdb *gorm.DB, code string) model.Product {
	p := model.Product{
		Code: code, Name: code, Category: "A", Status: model.ProductStatusActive,
	}
	require.NoError(t, gdb.Create(&p).Error)
	return p
}

// TestBatchCreate_WithoutCode_AutoGenerate 验证不传 code 自动生成。
func TestBatchCreate_WithoutCode_AutoGenerate(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	p := seedProduct(t, gdb, "PRJ001")

	b, err := svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Name: "EVT01", Stage: model.StageEVT,
	})
	require.NoError(t, err)
	assert.Equal(t, "PRJ001-EVT-01", b.Code)
}

// TestBatchCreate_WithCode_UseManual 验证手填 code 可写入。
func TestBatchCreate_WithCode_UseManual(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	p := seedProduct(t, gdb, "PRJ001")

	b, err := svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Code: "PRJ001-DVT-99", Name: "DVT99", Stage: model.StageDVT,
	})
	require.NoError(t, err)
	assert.Equal(t, "PRJ001-DVT-99", b.Code)
}

// TestBatchCreate_DuplicateCode 验证手填重复 code → ErrCodeExists。
func TestBatchCreate_DuplicateCode(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	p := seedProduct(t, gdb, "PRJ001")

	_, err := svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Code: "PRJ001-EVT-01", Name: "b1", Stage: model.StageEVT,
	})
	require.NoError(t, err)

	_, err = svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Code: "PRJ001-EVT-01", Name: "b2", Stage: model.StageEVT,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrCodeExists))
}

// TestBatchCreate_NoProductActive 验证停用产品下 CreateBatch → ErrProductInactive。
func TestBatchCreate_NoProductActive(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	p := seedProduct(t, gdb, "PRJ001")
	require.NoError(t, gdb.Model(&model.Product{}).Where("id = ?", p.ID).
		Update("status", model.ProductStatusInactive).Error)

	_, err := svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Name: "b", Stage: model.StageEVT,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrProductInactive),
		"应返 ErrProductInactive，实际: %v", err)
}

// TestProductDeactivate_StopsNewBatch 与 TestBatchCreate_NoProductActive 同一语义，
// 单独保留以满足 plan 的 Test 3 命名 —— 走 product 服务。
func TestProductDeactivate_StopsNewBatch(t *testing.T) {
	gdb := newTestDB(t)
	prodSvc := product.NewService(gdb)
	svc := NewService(gdb)
	p := seedProduct(t, gdb, "PRJ001")

	// 激活下能创建
	_, err := svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Name: "b", Stage: model.StageEVT,
	})
	require.NoError(t, err)

	// 通过 product 服务停用
	_, err = prodSvc.Deactivate(context.Background(), adminActor(), p.ID)
	require.NoError(t, err)
	_, err = svc.Create(context.Background(), adminActor(), CreateBatchInput{
		ProductID: p.ID, Code: "PRJ001-EVT-02", Name: "b2", Stage: model.StageEVT,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrProductInactive))
}

// TestBatchListWithFilter 验证多参过滤。
func TestBatchListWithFilter(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)
	p1 := seedProduct(t, gdb, "PRJ001")
	p2 := seedProduct(t, gdb, "PRJ002")

	for _, b := range []model.Batch{
		{Code: "PRJ001-EVT-01", Name: "a", ProductID: p1.ID, Stage: model.StageEVT, Status: model.BatchStatusPlanned},
		{Code: "PRJ001-DVT-01", Name: "b", ProductID: p1.ID, Stage: model.StageDVT, Status: model.BatchStatusRunning},
		{Code: "PRJ002-EVT-01", Name: "c", ProductID: p2.ID, Stage: model.StageEVT, Status: model.BatchStatusPlanned},
	} {
		require.NoError(t, gdb.Create(&b).Error)
	}

	// product_id=p1 → 2
	items, total, err := svc.List(context.Background(), adminActor(), ListFilter{ProductID: p1.ID})
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	assert.Len(t, items, 2)

	// product_id=p1 + stage=EVT → 1
	items, total, err = svc.List(context.Background(), adminActor(), ListFilter{
		ProductID: p1.ID, Stage: string(model.StageEVT),
	})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Len(t, items, 1)

	// status=planned → 2
	items, total, err = svc.List(context.Background(), adminActor(), ListFilter{Status: "planned"})
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
}

// TestBatchDetailAggregatesFromSeed **关键 PROD-04 测试**：seed 8 TestTask 后 Detail 应返 tasks=8。
//
// 严格禁用硬编码 0 —— 通过 D-20 完整种子流程向 PRJ001-EVT-01 注入 4 列 + 8 卡，
// 再调 Detail 断言 counts.tasks == 8、counts.records == 0、counts.ncrs == 0。
// 再开一个空批次断言全 0。
func TestBatchDetailAggregatesFromSeed(t *testing.T) {
	gdb := newTestDB(t)
	svc := NewService(gdb)

	// 先种账号 + 权限
	_, err := db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	// 再种业务数据（3 产品 + 4 批次 + 4 列 + 8 工单）
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)

	// 取演示批次
	var demoBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&demoBatch).Error)

	// 真实聚合
	_, counts, err := svc.Detail(context.Background(), adminActor(), demoBatch.ID)
	require.NoError(t, err, "D-20 seed 后 Detail 不应失败")
	assert.EqualValues(t, 8, counts.Tasks, "8 张 TestTask 应被聚合（PROD-04 关键断言）")
	assert.EqualValues(t, 0, counts.Records)
	assert.EqualValues(t, 0, counts.Ncrs)

	// 取空批次（PRJ003-EVT-01，演示 D-20 没向其注入 tasks）
	var emptyBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ003-EVT-01").First(&emptyBatch).Error)

	_, emptyCounts, err := svc.Detail(context.Background(), adminActor(), emptyBatch.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 0, emptyCounts.Tasks, "空批次 tasks 应为 0")
	assert.EqualValues(t, 0, emptyCounts.Records)
	assert.EqualValues(t, 0, emptyCounts.Ncrs)
}