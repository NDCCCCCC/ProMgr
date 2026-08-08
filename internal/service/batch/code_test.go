package batch

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
)

func newCodeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	// 每个测试用独立内存库（不共享 cache），避免测试间污染
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(
		sqlite.Open(dsn),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	return gdb
}

// TestBatchCodeGenerator_Sequential 验证同 product+stage 连续两次返回 01、02。
func TestBatchCodeGenerator_Sequential(t *testing.T) {
	gdb := newCodeTestDB(t)

	// 先种 product 满足外键约束
	require.NoError(t, gdb.Create(&model.Product{
		Code: "PRJ001", Name: "x", Category: "A", Status: model.ProductStatusActive,
	}).Error)

	c1, err := GenerateBatchCode(gdb, "PRJ001", model.StageEVT)
	require.NoError(t, err)
	assert.Equal(t, "PRJ001-EVT-01", c1)

	// 假装已写入一张 PRJ001-EVT-01，再调应返 02
	var p model.Product
	require.NoError(t, gdb.Where("code = ?", "PRJ001").First(&p).Error)
	require.NoError(t, gdb.Create(&model.Batch{
		Code: "PRJ001-EVT-01", Name: "b1",
		ProductID: p.ID, Stage: model.StageEVT, Status: model.BatchStatusPlanned,
		PlanQty: 0,
	}).Error)

	c2, err := GenerateBatchCode(gdb, "PRJ001", model.StageEVT)
	require.NoError(t, err)
	assert.Equal(t, "PRJ001-EVT-02", c2)
}

// TestBatchCodeGenerator_DifferentStages 验证不同 stage 各自计数。
func TestBatchCodeGenerator_DifferentStages(t *testing.T) {
	gdb := newCodeTestDB(t)
	require.NoError(t, gdb.Create(&model.Product{
		Code: "PRJ001", Name: "x", Category: "A", Status: model.ProductStatusActive,
	}).Error)
	var p model.Product
	require.NoError(t, gdb.Where("code = ?", "PRJ001").First(&p).Error)

	require.NoError(t, gdb.Create(&model.Batch{
		Code: "PRJ001-EVT-01", Name: "b1",
		ProductID: p.ID, Stage: model.StageEVT, Status: model.BatchStatusPlanned,
	}).Error)

	c, err := GenerateBatchCode(gdb, "PRJ001", model.StageDVT)
	require.NoError(t, err)
	assert.Equal(t, "PRJ001-DVT-01", c)
}

// TestNcrCodeGenerator 验证同日 NCR 返回 001、002。
func TestNcrCodeGenerator(t *testing.T) {
	gdb := newCodeTestDB(t)

	day := time.Date(2026, 8, 8, 0, 0, 0, 0, time.UTC)
	c1, err := GenerateNcrCode(gdb, day)
	require.NoError(t, err)
	assert.Equal(t, "NCR-20260808-001", c1)

	require.NoError(t, gdb.Create(&model.Ncr{
		Code: "NCR-20260808-001", Title: "x",
		Status: model.NcrStatusOpen, Severity: model.NcrSeverityMajor,
		Disposition: model.NcrDispositionUndecided,
	}).Error)

	c2, err := GenerateNcrCode(gdb, day)
	require.NoError(t, err)
	assert.Equal(t, "NCR-20260808-002", c2)
}

// TestNcrCodeGenerator_DifferentDays 验证不同日各自从 001 开始。
func TestNcrCodeGenerator_DifferentDays(t *testing.T) {
	gdb := newCodeTestDB(t)

	day1 := time.Date(2026, 8, 8, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 8, 9, 0, 0, 0, 0, time.UTC)

	c1, _ := GenerateNcrCode(gdb, day1)
	assert.Equal(t, "NCR-20260808-001", c1)

	c2, _ := GenerateNcrCode(gdb, day2)
	assert.Equal(t, "NCR-20260809-001", c2)
}