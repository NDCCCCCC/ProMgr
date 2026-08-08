package testrecord_test

// 03-02 helpers_test.go — 共享测试工具（DB、actor、param、attachment helpers + ptr 工具）。
//
// 注：ptrJudgement / floatPtr 也可放这里，避免散落各文件重复。

import (
	"fmt"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/db"
)

func floatPtr(v float64) *float64 { return &v }
func stringPtr(v string) *string   { return &v }

// newGDB 共享 helper：开内存 SQLite + Migrate（不跑业务 seed）。
// 用各 subtest 名称作 cache 共享名（file:mode=memory&cache=shared）—— 同 testrun 内隔离。
func newGDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	return gdb
}