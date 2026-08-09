// Package analytics 单测共用辅助。每文件按需 import；本身不包含 _test 函数。
package analytics_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	analyticssvc "github.com/CPIC/promgr/internal/service/analytics"
)

// newAnalyticsSvcDB 走完整 migrate + 种子（含业务种子：3 Product + 4 Batch + 8 Task + 2 NCR + ...）。
//
// 与 material/service_test.go 同模式：DSN 用 file:...?mode=memory&cache=private 让每个 t.Run
// 子测试拿到独立 in-memory DB；foreign_keys pragma 保证 FK 约束生效。
func newAnalyticsSvcDB(t *testing.T) *gorm.DB {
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

// newEmptyDB 仅 migrate + 种子账号（不要业务种子），用于需要精确控制 NCR / Cause 数据的边界测试。
//
// 这样 TestPareto_EmptySet 不必删除既有 NCR，TestPareto_MultiClass_EightyFill 也不必与
// 默认种子的 2 个 NCR 共存（避免 count 失控）。
func newEmptyDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	return gdb
}

// adminActorWithAnalytics 构造带 analytics:read + library:read 的 admin actor。
//
// Phase 7 Plan 02 落地后，model.RolePermissionMatrix[RoleAdmin]（= AllPermCodes）
// 已包含 analytics:read + library:read，无需再手动 append（早期 Plan 01 临时补丁已收敛）。
func adminActorWithAnalytics(t *testing.T, gdb *gorm.DB) actor.Actor {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "admin").First(&u).Error)
	return actor.FromPerms(u.ID, "admin", model.RoleAdmin, model.RolePermissionMatrix[model.RoleAdmin])
}

// viewerActorNoAnalytics 构造显式剥离 analytics:read / library:read 的 viewer actor，用于 Forbidden 测试。
//
// Plan 02 落地后 viewer 角色矩阵已含 analytics:read + library:read（全员可读仪表盘）；
// 但 NoPerm 测试必须验证「缺 analytics:read 时 service 返 ErrForbidden」的内联守卫，
// 因此这里从 viewer 矩阵里显式剔除这两个码，构造一个无 analytics 权限的边界 actor。
func viewerActorNoAnalytics(t *testing.T, gdb *gorm.DB) actor.Actor {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "viewer").First(&u).Error)
	base := model.RolePermissionMatrix[model.RoleViewer]
	perms := make([]string, 0, len(base))
	for _, p := range base {
		if p == analyticssvc.PermAnalyticsRead || p == analyticssvc.PermLibraryRead {
			continue
		}
		perms = append(perms, p)
	}
	return actor.FromPerms(u.ID, "viewer", model.RoleViewer, perms)
}

// ctx0 是无 cancel 的 background context，所有 analytics 方法签名都收 ctx。
var ctx0 = context.Background()

// uintPtr 是 *uint 字面值助手（filter 字段都是 *uint）。
func uintPtr(v uint) *uint { return &v }

// seedProductBatch 在空 DB 里种一个 product + 一个 batch（product_id 反查），返回 batch.id。
//
// 用于 Pareto / 5M1E / Library 测试中需要 product / batch 维度时。
func seedProductBatch(t *testing.T, gdb *gorm.DB, productCode, batchCode string, stage model.Stage) (prodID, batchID uint) {
	t.Helper()
	prod := model.Product{Code: productCode, Name: productCode, Category: "A"}
	require.NoError(t, gdb.Create(&prod).Error)
	batch := model.Batch{Code: batchCode, Name: batchCode, ProductID: prod.ID, Stage: stage}
	require.NoError(t, gdb.Create(&batch).Error)
	return prod.ID, batch.ID
}

// seedNcr 在空 DB 里种一个 NCR，返回其 id。仅填 Pareto/5M1E 必需字段。
func seedNcr(t *testing.T, gdb *gorm.DB, code, defectCode string, batchID uint) *model.Ncr {
	t.Helper()
	ncr := model.Ncr{
		Code:       code,
		Title:      code,
		Status:     model.NcrStatusOpen,
		Severity:   model.NcrSeverityMajor,
		BatchID:    &batchID,
		DefectCode: defectCode,
	}
	require.NoError(t, gdb.Create(&ncr).Error)
	return &ncr
}

// seedCause 给指定 NCR 加一条 NcrCause，可控 IsRoot 与 Category。
func seedCause(t *testing.T, gdb *gorm.DB, ncrID uint, category string, isRoot bool) {
	t.Helper()
	cause := model.NcrCause{
		NcrID:    ncrID,
		Category: model.CauseCategory(category),
		Content:  category + "-demo",
		Level:    1,
		IsRoot:   isRoot,
	}
	require.NoError(t, gdb.Create(&cause).Error)
}
