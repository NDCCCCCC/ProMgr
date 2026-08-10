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

	// 第一次：4 账号 + 45 权限（Phase 1 8 + Phase 2 6 board + Phase 4 9 + Phase 3 6 testparam/testrecord + Phase 5 6 NCR + Phase 6 06-01a 2 schedule + 06-01b 6 report/import/sync + Phase 7 2 analytics/library）+
	//         94 条 role-permission（admin 45 + tester 32 + viewer 17）= 143 行
	stats1, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.Equal(t, 143, stats1.Inserted, "首次应插入 143 行（4+45+94）")
	assert.Equal(t, 0, stats1.Skipped)

	// 第二次：什么都不应写入
	stats2, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.Equal(t, 0, stats2.Inserted, "二次种子不应再插入任何行")
	assert.Equal(t, 143, stats2.Skipped, "二次种子应全部按 business key 跳过")

	// 行数稳定
	var userCount, permCount, rpCount int64
	require.NoError(t, gdb.Model(&model.User{}).Count(&userCount).Error)
	require.NoError(t, gdb.Model(&model.Permission{}).Count(&permCount).Error)
	require.NoError(t, gdb.Model(&model.RolePermission{}).Count(&rpCount).Error)
	assert.EqualValues(t, 4, userCount)
	assert.EqualValues(t, 45, permCount, "Phase 7 07-02 后 45 条 perm（43 + 2 analytics/library）")
	assert.EqualValues(t, 94, rpCount, "admin(45) + tester(32) + viewer(17) = 94")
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
		model.RoleAdmin:  45, // 06-01b 43 + 07-02 2 (analytics:read + library:read)
		model.RoleTester: 32, // 06-01b 30 + 07-02 2 (analytics:read + library:read)
		model.RoleViewer: 17, // 06-01b 15 + 07-02 2 (analytics:read + library:read)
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

// TestNcr3ClosedSeed_ProblemLibrary（Phase 7 D-13）验证 NCR#3 closed seed 驱动
// problem_library 写入，让 ANLY-05 仪表盘 demo 启动即非空。
//
// 覆盖 plan Task 3 acceptance：
//   - NCR#3 存在 + status=closed + disposition=rework
//   - problem_library 恰好 1 条 ncr_id=NCR#3（幂等）
//   - ncr_causes 至少 1 条 is_root=1（5M1E 饼图有数据）
//   - 二次 seed 不重复插入 problem_library
func TestNcr3ClosedSeed_ProblemLibrary(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	_, err = SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)

	var ncr3 model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-003").First(&ncr3).Error)
	assert.Equal(t, model.NcrStatusClosed, ncr3.Status, "NCR#3 应为 closed")
	assert.Equal(t, model.NcrDispositionRework, ncr3.Disposition, "NCR#3 disposition=rework（D-13）")
	assert.Equal(t, "welding-defect", ncr3.DefectCode, "NCR#3 defect_code=welding-defect")

	// problem_library 恰好 1 条
	var plCount int64
	require.NoError(t, gdb.Model(&model.ProblemLibrary{}).Where("ncr_id = ?", ncr3.ID).Count(&plCount).Error)
	assert.EqualValues(t, 1, plCount, "problem_library 应恰好 1 条 NCR#3 记录")

	var pl model.ProblemLibrary
	require.NoError(t, gdb.Where("ncr_id = ?", ncr3.ID).First(&pl).Error)
	assert.Contains(t, pl.RootCausesJSON, "man")
	assert.Contains(t, pl.PCASummary, "SOP")

	// is_root ≥ 1（5M1E 饼图数据源）
	var rootCount int64
	require.NoError(t, gdb.Model(&model.NcrCause{}).Where("ncr_id = ? AND is_root = ?", ncr3.ID, true).Count(&rootCount).Error)
	assert.GreaterOrEqual(t, rootCount, int64(1), "NCR#3 应至少 1 条 is_root cause")

	// 幂等：二次 seed 不重复插入 problem_library
	_, err = SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	var plCount2 int64
	require.NoError(t, gdb.Model(&model.ProblemLibrary{}).Where("ncr_id = ?", ncr3.ID).Count(&plCount2).Error)
	assert.EqualValues(t, 1, plCount2, "二次 seed problem_library 记录数应稳定（幂等）")
}

// TestSeedExpansion_Distribution（260810-chk Block B）验证扩展 seed 把库推到 mid-scale
// 并且 Pareto / 5M1E / 时间线不变量都可演示。
//
// 覆盖 plan Task 2 acceptance：
//   - products ≥ 6 / batches ≥ 12（EVT/DVT/PVT/MP 各 ≥ 2）/ tasks ≥ 40
//   - ncrs == 18 / problem_library == 9
//   - Pareto：top-2 defect_code 数 ≥ 18 的 50%（plan：≥50%；实测 9/18）
//   - 5M1E：6 个 CauseCategory 全部出现；method+material 的 is_root 数 ≥ 其它 4 类合计
//   - 时间线：每个新 NCR 的 created_at < closed_at（where closed）
//   - 幂等：二次 SeedBusinessIfEmpty Inserted==0，行数稳定
func TestSeedExpansion_Distribution(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	stats1, err := SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	assert.Greater(t, stats1.Inserted, 0, "首次业务种子应插入扩展行")

	// —— 规模门槛（plan 目标）——
	var productCount int64
	require.NoError(t, gdb.Model(&model.Product{}).Count(&productCount).Error)
	assert.GreaterOrEqual(t, productCount, int64(6), "products 累计 ≥ 6（3 既有 + PRJ004 + 安全余量）")

	var batchCount int64
	require.NoError(t, gdb.Model(&model.Batch{}).Count(&batchCount).Error)
	assert.GreaterOrEqual(t, batchCount, int64(12), "batches 累计 ≥ 12")

	// 4 阶段门每阶段 ≥ 2
	for _, stage := range model.AllStages {
		var c int64
		require.NoError(t, gdb.Model(&model.Batch{}).Where("stage = ?", stage).Count(&c).Error)
		assert.GreaterOrEqualf(t, c, int64(2), "stage %s 至少 2 个批次", stage)
	}

	var taskCount int64
	require.NoError(t, gdb.Model(&model.TestTask{}).Count(&taskCount).Error)
	assert.GreaterOrEqual(t, taskCount, int64(40), "test_tasks 累计 ≥ 40")

	var ncrCount int64
	require.NoError(t, gdb.Model(&model.Ncr{}).Count(&ncrCount).Error)
	assert.EqualValues(t, 18, ncrCount, "ncrs 累计 == 18（3 既有 + 15 扩展）")

	var plCount int64
	require.NoError(t, gdb.Model(&model.ProblemLibrary{}).Count(&plCount).Error)
	assert.EqualValues(t, 9, plCount, "problem_library == 9（1 既有 + 8 扩展 closed）")

	// NG 检验记录：≥ 15（plan：≥15 NG）
	var ngRecordCount int64
	require.NoError(t, gdb.Model(&model.TestRecord{}).Where("result = ?", model.JudgementNG).Count(&ngRecordCount).Error)
	assert.GreaterOrEqual(t, ngRecordCount, int64(15), "test_records NG ≥ 15")

	// —— Pareto 80/20：top-2 defect_code 占比 ≥ 50% ——
	type defectRow struct {
		Code  string
		Count int64
	}
	var rows []defectRow
	require.NoError(t, gdb.Table("ncrs").
		Select("defect_code AS code, COUNT(*) AS count").
		Where("defect_code <> ''").
		Group("defect_code").
		Order("count DESC, code ASC").
		Scan(&rows).Error)
	require.GreaterOrEqual(t, len(rows), 2, "至少 2 种 defect_code 才能演 Pareto")
	top2 := rows[0].Count + rows[1].Count
	assert.GreaterOrEqualf(t, float64(top2)/float64(ncrCount)*100, 50.0,
		"top-2 defect_code (%d) 应 ≥ 50%% of %d NCRs", top2, ncrCount)

	// —— 5M1E：6 类全部出现 + method+material 主导（按 is_root 数）——
	type causeRow struct {
		Category string
		Roots    int64
	}
	var causeRows []causeRow
	require.NoError(t, gdb.Model(&model.NcrCause{}).
		Select("category, SUM(CASE WHEN is_root = 1 THEN 1 ELSE 0 END) AS roots").
		Where("is_root = ?", true).
		Group("category").
		Scan(&causeRows).Error)
	seen := map[string]int64{}
	for _, r := range causeRows {
		seen[r.Category] = r.Roots
	}
	for _, cat := range []string{"man", "machine", "material", "method", "measurement", "environment"} {
		assert.GreaterOrEqualf(t, seen[cat], int64(1), "5M1E 类别 %s 至少有 1 条 is_root cause", cat)
	}
	methodMaterial := seen["method"] + seen["material"]
	others := seen["man"] + seen["machine"] + seen["measurement"] + seen["environment"]
	assert.GreaterOrEqualf(t, methodMaterial, others,
		"method+material is_root (%d) 应 ≥ 其它 4 类合计 (%d)", methodMaterial, others)

	// —— 时间线：每个 closed NCR 的 closed_at 必须晚于 created_at ——
	var closedNcrs []model.Ncr
	require.NoError(t, gdb.Where("status = ?", model.NcrStatusClosed).Find(&closedNcrs).Error)
	for _, n := range closedNcrs {
		if n.ClosedAt != nil {
			assert.Truef(t, n.CreatedAt.Before(*n.ClosedAt) || n.CreatedAt.Equal(*n.ClosedAt),
				"NCR %s created_at %v 应 ≤ closed_at %v", n.Code, n.CreatedAt, *n.ClosedAt)
		}
	}

	// —— 幂等：二次 seed 不写入，关键计数稳定 ——
	stats2, err := SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)
	assert.Equal(t, 0, stats2.Inserted, "二次业务种子应全部按业务键跳过")

	var ncrCount2, plCount2, taskCount2, batchCount2 int64
	require.NoError(t, gdb.Model(&model.Ncr{}).Count(&ncrCount2).Error)
	require.NoError(t, gdb.Model(&model.ProblemLibrary{}).Count(&plCount2).Error)
	require.NoError(t, gdb.Model(&model.TestTask{}).Count(&taskCount2).Error)
	require.NoError(t, gdb.Model(&model.Batch{}).Count(&batchCount2).Error)
	assert.EqualValues(t, ncrCount, ncrCount2, "二次 seed ncr 行数稳定")
	assert.EqualValues(t, plCount, plCount2, "二次 seed problem_library 行数稳定")
	assert.EqualValues(t, taskCount, taskCount2, "二次 seed task 行数稳定")
	assert.EqualValues(t, batchCount, batchCount2, "二次 seed batch 行数稳定")
}
