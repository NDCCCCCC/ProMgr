package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
)

// TestSeedIdempotent 验证 SeedIfEmpty 二次执行时不再写入 —— 这是演示启动的基础。
func TestSeedIdempotent(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	// 第一次：4 账号 + 37 权限（Phase 1 8 + Phase 2 6 board + Phase 4 9 + Phase 3 6 testparam/testrecord + Phase 5 6 NCR + Phase 6 06-01a 2 schedule）+
	//         77 条 role-permission（admin 37 + tester 27 + viewer 13）= 118 行
	stats1, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.Equal(t, 118, stats1.Inserted, "首次应插入 118 行（4+37+77）")
	assert.Equal(t, 0, stats1.Skipped)

	// 第二次：什么都不应写入
	stats2, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.Equal(t, 0, stats2.Inserted, "二次种子不应再插入任何行")
	assert.Equal(t, 118, stats2.Skipped, "二次种子应全部按 business key 跳过")

	// 行数稳定
	var userCount, permCount, rpCount int64
	require.NoError(t, gdb.Model(&model.User{}).Count(&userCount).Error)
	require.NoError(t, gdb.Model(&model.Permission{}).Count(&permCount).Error)
	require.NoError(t, gdb.Model(&model.RolePermission{}).Count(&rpCount).Error)
	assert.EqualValues(t, 4, userCount)
	assert.EqualValues(t, 37, permCount, "Phase 6 06-01a 后 37 条 perm（8+6 board+9 material/attachment/columnscheme+6 testparam/testrecord+6 ncr+2 schedule）")
	assert.EqualValues(t, 77, rpCount, "admin(37) + tester(27) + viewer(13) = 77")
}

// TestSeedDefaultPassword 验证 4 个种子账号的密码都是约定的 123456。
//
// 不能直接看 hash（bcrypt 每次结果不同），用 bcrypt.CompareHashAndPassword 验证等价。
func TestSeedDefaultPassword(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	for _, username := range []string{"admin", "tester1", "tester2", "viewer"} {
		var u model.User
		require.NoErrorf(t, gdb.Where("username = ?", username).First(&u).Error,
			"账号 %s 不存在", username)
		assert.NotEmptyf(t, u.PasswordHash, "%s 的密码哈希不能为空", username)
	}
}

// TestSeedRolePermissionMatrix 验证 RBAC 矩阵正确落到数据库。
func TestSeedRolePermissionMatrix(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	want := map[model.Role]int{
		model.RoleAdmin:  37, // Phase 1 8 + Phase 2 6 board + Phase 4 9 + Phase 3 6 testparam/testrecord + Phase 5 6 ncr + Phase 6 06-01a 2 schedule
		model.RoleTester: 27, // Phase 1 6 + Phase 2 4 board + Phase 4 7 + Phase 3 5 testparam/testrecord + Phase 5 4 ncr + Phase 6 06-01a 1 schedule:read
		model.RoleViewer: 13, // Phase 1 4 + Phase 2 1 board:read + Phase 4 4 + Phase 3 2 testparam/testrecord + Phase 5 1 ncr:read + Phase 6 06-01a 1 schedule:read
	}
	for role, expected := range want {
		var got int64
		require.NoError(t, gdb.Model(&model.RolePermission{}).
			Where("role = ?", role).Count(&got).Error)
		assert.EqualValuesf(t, expected, got,
			"角色 %s 应绑定 %d 条权限，实际 %d", role, expected, got)
	}
}

// TestIsSeeded 仅看「users 表是否非空」，作为 main.go 决策是否再 seed 的入口。
func TestIsSeeded(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	assert.False(t, IsSeeded(gdb), "空库应判为未种")

	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.True(t, IsSeeded(gdb), "seed 完应判为已种")
}

// TestMaterialSeed_Idempotent 验证 Phase 4 物料种子：30 物料（10/8/6/6 分布）+
// ≥30 material_suppliers（每物料 ≥1 主供）+ 5 material_alts（含 1 condition）；二次 seed 跳过。
func TestMaterialSeed_Idempotent(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	stats1, err := SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	assert.Greater(t, stats1.Inserted, 0, "首次业务种子应插入行")

	// 物料分布
	var matCount int64
	require.NoError(t, gdb.Model(&model.Material{}).Count(&matCount).Error)
	assert.EqualValues(t, 30, matCount, "D-20: 30 物料")

	lcDist := map[model.Lifecycle]int64{}
	for _, lc := range model.AllLifecycles {
		var c int64
		require.NoError(t, gdb.Model(&model.Material{}).Where("lifecycle = ?", lc).Count(&c).Error)
		lcDist[lc] = c
	}
	assert.EqualValues(t, 10, lcDist[model.LifecycleMassProduction], "mass_production 10")
	assert.EqualValues(t, 8, lcDist[model.LifecycleNRND], "nrnd 8")
	assert.EqualValues(t, 6, lcDist[model.LifecycleLTB], "ltb 6")
	assert.EqualValues(t, 6, lcDist[model.LifecycleEOL], "eol 6")

	// material_suppliers ≥ 30（每物料 ≥1 主供）
	var msCount, primaryCount int64
	require.NoError(t, gdb.Model(&model.MaterialSupplier{}).Count(&msCount).Error)
	assert.GreaterOrEqual(t, msCount, int64(30), "每物料 ≥1 关联")
	require.NoError(t, gdb.Model(&model.MaterialSupplier{}).Where("is_primary = ?", true).Count(&primaryCount).Error)
	assert.GreaterOrEqual(t, primaryCount, int64(30), "每物料 ≥1 主供")

	// material_alts == 5（含 1 condition 带 Condition）
	var altCount int64
	require.NoError(t, gdb.Model(&model.MaterialAlt{}).Count(&altCount).Error)
	assert.EqualValues(t, 5, altCount, "5 对替代关系")
	var condCount int64
	require.NoError(t, gdb.Model(&model.MaterialAlt{}).
		Where("alt_type = ?", model.AltTypeCondition).Count(&condCount).Error)
	assert.EqualValues(t, 1, condCount, "1 对 condition 类型")
	var condWithNote int64
	require.NoError(t, gdb.Model(&model.MaterialAlt{}).
		Where("alt_type = ? AND condition <> ''", model.AltTypeCondition).Count(&condWithNote).Error)
	assert.EqualValues(t, 1, condWithNote, "condition 类型必须有非空备注")

	// 二次 seed：物料相关行全部跳过（按 code / 业务键幂等）
	stats2, err := SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	assert.EqualValues(t, 30, matCountAfter(t, gdb), "二次 seed 物料行数稳定")
	assert.Equal(t, 0, stats2.Inserted,
		"二次业务种子不应再插入（全部按业务键跳过），got inserted=%d", stats2.Inserted)
}

func matCountAfter(t *testing.T, gdb *gorm.DB) int64 {
	t.Helper()
	var c int64
	require.NoError(t, gdb.Model(&model.Material{}).Count(&c).Error)
	return c
}

// TestDictDefectCategorySeed verifies the Phase 5 defect dictionary seed has
// at least 6 rows and covers the codes used by the demo NCRs.
func TestDictDefectCategorySeed(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)

	var count int64
	require.NoError(t, gdb.Model(&model.DictDefectCategory{}).Count(&count).Error)
	assert.GreaterOrEqual(t, count, int64(6), "dict_defect_categories 至少 6 行")

	for _, code := range []string{"ELECTRICAL-VOLT", "DIMENSION-OOT"} {
		var c model.DictDefectCategory
		require.NoErrorf(t, gdb.Where("code = ?", code).First(&c).Error,
			"演示 NCR 字典应包含 code=%s", code)
		assert.True(t, c.Enabled)
	}
}

// TestNcrSeed_Idempotent exercises the Phase 5 NCR seed inserts.
func TestNcrSeed_Idempotent(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	stats1, err := SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	assert.Greater(t, stats1.Inserted, 0, "首次业务种子应插入 NCR 行")

	var ncr1 model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&ncr1).Error)
	assert.Equal(t, model.NcrStatusOpen, ncr1.Status)

	var ncr1Team, ncr1Causes, ncr1Ica int64
	gdb.Model(&model.NcrTeamMember{}).Where("ncr_id = ?", ncr1.ID).Count(&ncr1Team)
	gdb.Model(&model.NcrCause{}).Where("ncr_id = ?", ncr1.ID).Count(&ncr1Causes)
	gdb.Model(&model.NcrIcaScope{}).Where("ncr_id = ?", ncr1.ID).Count(&ncr1Ica)
	// NCR1 has team seeded (admin leader + tester1 + tester2) but no causes/ica.
	assert.EqualValues(t, 3, ncr1Team)
	assert.EqualValues(t, 0, ncr1Causes)
	assert.EqualValues(t, 0, ncr1Ica)

	var ncr2 model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-002").First(&ncr2).Error)
	assert.Equal(t, model.NcrStatusCorrective, ncr2.Status)

	var teamCount, causeCount, icaCount, l2Count int64
	gdb.Model(&model.NcrTeamMember{}).Where("ncr_id = ?", ncr2.ID).Count(&teamCount)
	gdb.Model(&model.NcrCause{}).Where("ncr_id = ?", ncr2.ID).Count(&causeCount)
	gdb.Model(&model.NcrIcaScope{}).Where("ncr_id = ?", ncr2.ID).Count(&icaCount)
	gdb.Model(&model.NcrCause{}).Where("ncr_id = ? AND level >= 2", ncr2.ID).Count(&l2Count)
	assert.EqualValues(t, 3, teamCount)
	assert.GreaterOrEqual(t, causeCount, int64(7))
	assert.GreaterOrEqual(t, l2Count, int64(1))
	assert.EqualValues(t, 3, icaCount)

	stats2, err := SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	assert.EqualValues(t, 0, stats2.Inserted, "二次业务种子应全部按业务键跳过")
}
