package db

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
)

// newTestDB 打开一个隔离的临时文件数据库。
//
// 刻意不用 `file::memory:` —— 内存库不支持 WAL（PRAGMA journal_mode 恒为 "memory"），
// 会让 TestDSNPragmasApplied 失去意义；用临时文件才能验证真实运行时行为。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.ToSlash(filepath.Join(t.TempDir(), "test.db"))
	gdb, err := Open(dsn)
	require.NoError(t, err, "打开测试数据库失败")
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return gdb
}

// expectedTables 是 Phase 1 必须建出的全部表（D-01：一次性建完，后续阶段不改表）。
var expectedTables = []struct {
	name  string
	model any
}{
	{"users", &model.User{}},
	{"permissions", &model.Permission{}},
	{"role_permissions", &model.RolePermission{}},
	{"products", &model.Product{}},
	{"batches", &model.Batch{}},
	{"board_columns", &model.BoardColumn{}},
	{"test_tasks", &model.TestTask{}},
	{"test_params", &model.TestParam{}},
	{"test_records", &model.TestRecord{}},
	{"test_record_items", &model.TestRecordItem{}},
	{"attachments", &model.Attachment{}},
	{"ncrs", &model.Ncr{}},
	{"ncr_steps", &model.NcrStep{}},
	{"ncr_causes", &model.NcrCause{}},
	{"ncr_team_members", &model.NcrTeamMember{}},
	{"materials", &model.Material{}},
	{"suppliers", &model.Supplier{}},
	{"material_suppliers", &model.MaterialSupplier{}},
	{"material_alts", &model.MaterialAlt{}},
	{"report_templates", &model.ReportTemplate{}},
	{"report_instances", &model.ReportInstance{}},
	{"schedule_jobs", &model.ScheduleJob{}},
	{"schedule_logs", &model.ScheduleLog{}},
	{"sync_configs", &model.SyncConfig{}},
	{"sync_logs", &model.SyncLog{}},
	{"dict_defect_categories", &model.DictDefectCategory{}},
	{"dict_stage_gates", &model.DictStageGate{}},
	{"dict_test_categories", &model.DictTestCategory{}},
}

// TestMigrateAndSeed 验证首次启动能自动建出全部 20+ 张表，并能跑通种子（FOUND-03）。
func TestMigrateAndSeed(t *testing.T) {
	gdb := newTestDB(t)

	require.NoError(t, Migrate(gdb), "首次 Migrate 应成功")

	require.GreaterOrEqual(t, len(expectedTables), 20,
		"D-01 要求 Phase 1 一次性建完 20+ 张表")

	for _, tc := range expectedTables {
		assert.Truef(t, gdb.Migrator().HasTable(tc.model), "表 %s 应存在", tc.name)
		assert.Truef(t, gdb.Migrator().HasTable(tc.name), "表名 %s 应可按名查到", tc.name)
	}

	// 种子应能在迁移后立刻跑通（FOUND-03 的另一半）。
	stats, err := SeedIfEmpty(gdb)
	require.NoError(t, err, "首次 SeedIfEmpty 应成功")
	assert.Positive(t, stats.Inserted, "首次种子应插入数据")

	var userCount int64
	require.NoError(t, gdb.Model(&model.User{}).Count(&userCount).Error)
	assert.EqualValues(t, 4, userCount, "应种出 admin/tester1/tester2/viewer 4 个账号")
}

// TestAutoMigrateIdempotent 验证连跑 Migrate 三次不报错、不丢数据、不重复写入。
//
// 这条测试同时是 STATE.md「GORM AutoMigrate 在 SQLite 上改字段/改枚举行为」
// 待证缺口的兜底：AutoMigrate 只做加法，不会因重复执行而破坏存量行。
func TestAutoMigrateIdempotent(t *testing.T) {
	gdb := newTestDB(t)

	for i := 1; i <= 3; i++ {
		require.NoErrorf(t, Migrate(gdb), "第 %d 次 Migrate 应成功", i)
		for _, tc := range expectedTables {
			require.Truef(t, gdb.Migrator().HasTable(tc.model),
				"第 %d 次 Migrate 后表 %s 仍应存在", i, tc.name)
		}
	}

	// 插入一行业务数据，再跑一次 Migrate，验证存量数据不被破坏也不被复制。
	u := model.User{
		Username:     "idempotent-probe",
		PasswordHash: "x",
		DisplayName:  "幂等探针",
		Role:         model.RoleViewer,
		Status:       model.UserStatusActive,
	}
	require.NoError(t, gdb.Create(&u).Error)

	require.NoError(t, Migrate(gdb), "有数据后再次 Migrate 应成功")

	var count int64
	require.NoError(t, gdb.Model(&model.User{}).
		Where("username = ?", "idempotent-probe").Count(&count).Error)
	assert.EqualValues(t, 1, count, "AutoMigrate 不得重复写入或丢失存量行")

	var reloaded model.User
	require.NoError(t, gdb.First(&reloaded, u.ID).Error)
	assert.Equal(t, "幂等探针", reloaded.DisplayName, "存量行内容应完好")
}

// TestPhase6FieldsReserved 验证 Phase 6 依赖的字段在 Phase 1 就已预留（D-08 / D-09）。
//
// 预留而非后补的原因：SQLite 给有数据的表改列类型/加约束要重建表，
// 到 Phase 6 再动 schema 的成本远高于现在多写四列。
func TestPhase6FieldsReserved(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	// D-08：报告模板版本 diff 三件套
	for _, col := range []string{"version", "parent_id", "template_hash"} {
		assert.Truef(t, gdb.Migrator().HasColumn(&model.ReportTemplate{}, col),
			"report_templates 应预留 %s 列（D-08）", col)
	}
	// D-09：报告内嵌图表规范
	assert.True(t, gdb.Migrator().HasColumn(&model.ReportInstance{}, "charts"),
		"report_instances 应预留 charts 列（D-09）")

	// 实际写读一轮，确认 charts 的 text 列能无损往返 JSON 字符串。
	tpl := model.ReportTemplate{
		Code:         "TPL-TEST",
		Name:         "测试报告模板",
		Type:         model.ReportTypeTest,
		Format:       model.ReportFormatPDF,
		Content:      "{{.BatchCode}}",
		Version:      2,
		TemplateHash: "deadbeef",
	}
	require.NoError(t, gdb.Create(&tpl).Error)

	var tplBack model.ReportTemplate
	require.NoError(t, gdb.First(&tplBack, tpl.ID).Error)
	assert.Equal(t, 2, tplBack.Version)
	assert.Equal(t, "deadbeef", tplBack.TemplateHash)
	assert.Nil(t, tplBack.ParentID, "parent_id 应可空（首版模板无父版本）")

	// 再插一条指向前一版的子版本，验证 parent_id 可用。
	child := model.ReportTemplate{
		Code: "TPL-TEST", Name: "测试报告模板", Type: model.ReportTypeTest,
		Format: model.ReportFormatPDF, Version: 3, ParentID: &tpl.ID, TemplateHash: "cafebabe",
	}
	require.NoError(t, gdb.Create(&child).Error)
	var childBack model.ReportTemplate
	require.NoError(t, gdb.First(&childBack, child.ID).Error)
	require.NotNil(t, childBack.ParentID)
	assert.Equal(t, tpl.ID, *childBack.ParentID, "parent_id 应指向前一版模板")

	const chartsJSON = `{"chart1":{}}`
	inst := model.ReportInstance{
		TemplateID: tpl.ID,
		Title:      "EVT 批次测试报告",
		Format:     model.ReportFormatPDF,
		Charts:     chartsJSON,
	}
	require.NoError(t, gdb.Create(&inst).Error)

	var instBack model.ReportInstance
	require.NoError(t, gdb.First(&instBack, inst.ID).Error)
	assert.Equal(t, chartsJSON, instBack.Charts, "charts 字符串应无损往返")
}

// TestLifecycleLTBAndNcrPendingDisposition 验证两处术语修正落到了 schema 与常量上
// （STATE.md 架构不变量 #6）。
func TestLifecycleLTBAndNcrPendingDisposition(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	// —— Material.lifecycle 必须存在且能存下 LTB ——
	require.True(t, gdb.Migrator().HasColumn(&model.Material{}, "lifecycle"),
		"materials 应有 lifecycle 列")
	assert.Contains(t, model.AllLifecycles, model.LifecycleLTB,
		"生命周期枚举必须包含 LTB（最后采购窗口）")

	m := model.Material{Code: "MAT-LTB-1", Name: "LTB 探针物料", Lifecycle: model.LifecycleLTB}
	require.NoError(t, gdb.Create(&m).Error)
	var mBack model.Material
	require.NoError(t, gdb.First(&mBack, m.ID).Error)
	assert.Equal(t, model.LifecycleLTB, mBack.Lifecycle)
	assert.Equal(t, "ltb", string(mBack.Lifecycle), "枚举应以可读字符串落库")

	// —— Ncr.status 必须存在、是文本列、且能存下 pending_disposition ——
	require.True(t, gdb.Migrator().HasColumn(&model.Ncr{}, "status"),
		"ncrs 应有 status 列")
	assert.Contains(t, model.AllNcrStatuses, model.NcrStatusPendingDisposition,
		"NCR 状态机必须包含 Pending Disposition 会签卡点")
	assert.Len(t, model.AllNcrStatuses, 6, "NCR 状态机为六态")

	cols, err := gdb.Migrator().ColumnTypes(&model.Ncr{})
	require.NoError(t, err)
	var statusType string
	for _, c := range cols {
		if c.Name() == "status" {
			statusType = strings.ToLower(c.DatabaseTypeName())
		}
	}
	assert.Contains(t, statusType, "char",
		"status 应为文本字符串列（varchar），而非 int 编码 —— DB 内可读是刻意选择")

	n := model.Ncr{Code: "NCR-20260808-001", Title: "探针异常单", Status: model.NcrStatusPendingDisposition}
	require.NoError(t, gdb.Create(&n).Error)
	var nBack model.Ncr
	require.NoError(t, gdb.First(&nBack, n.ID).Error)
	assert.Equal(t, model.NcrStatusPendingDisposition, nBack.Status)
	assert.Equal(t, "pending_disposition", string(nBack.Status))
}

// TestNoCgoImports 守卫依赖链纯净：一旦有人 go get 了 cgo 版 SQLite 驱动，
// Windows 本地仍能跑，但 CGO_ENABLED=0 交叉编译（FOUND-10）会当场失败。
// 这条测试把「回归」提前到单测阶段暴露。
func TestNoCgoImports(t *testing.T) {
	forbidden := []string{
		"github.com/mattn/go-sqlite3",
		"gorm.io/driver/sqlite",
	}

	for _, pkg := range []string{"./internal/model/...", "./internal/db/...", "./..."} {
		cmd := exec.Command("go", "list", "-deps", pkg)
		cmd.Dir = repoRoot(t)
		out, err := cmd.CombinedOutput()
		require.NoErrorf(t, err, "go list -deps %s 失败: %s", pkg, out)

		deps := string(out)
		for _, bad := range forbidden {
			assert.NotContainsf(t, deps, bad,
				"%s 的依赖链不得包含 cgo SQLite 驱动 %s（会破坏 CGO_ENABLED=0 交叉编译）", pkg, bad)
		}
	}
}

// repoRoot 返回仓库根目录（测试工作目录是 internal/db）。
func repoRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	return abs
}

// TestAttachmentStateAndTempUntilAdded 验证 04-03 D-12 schema 增量：attachments 表
// 含 state（varchar(16) default 'temp'）+ temp_until 两列（GORM AutoMigrate ADD COLUMN）。
func TestAttachmentStateAndTempUntilAdded(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	assert.True(t, gdb.Migrator().HasColumn(&model.Attachment{}, "state"),
		"attachments 应有 state 列（D-12 04-03 增量）")
	assert.True(t, gdb.Migrator().HasColumn(&model.Attachment{}, "temp_until"),
		"attachments 应有 temp_until 列（D-12 04-03 增量）")

	// 写读一轮：state 默认 temp + temp_until 可空
	att := model.Attachment{
		BizType:     model.BizTypeMaterial,
		FileName:    "probe.pdf",
		StoredPath:  "/data/uploads/probe.pdf",
		ContentType: "application/pdf",
		SizeBytes:   10,
	}
	require.NoError(t, gdb.Create(&att).Error)
	var back model.Attachment
	require.NoError(t, gdb.First(&back, att.ID).Error)
	assert.Equal(t, "temp", back.State, "state 默认值应为 temp")
	assert.Nil(t, back.TempUntil, "temp_until 默认 nil")
}

// TestNcrSchemaExceptions verifies the Phase 5 schema increments:
//   - ncrs.verification_record_id, signed_by_id, signed_at (D-33/D-34)
//   - ncr_ica_scopes new table (D-32)
//   - problem_library new table (D-30)
func TestNcrSchemaExceptions(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	for _, col := range []string{"verification_record_id", "signed_by_id", "signed_at"} {
		assert.Truef(t, gdb.Migrator().HasColumn(&model.Ncr{}, col),
			"ncrs 应有 %s 列（D-33/D-34）", col)
	}
	assert.True(t, gdb.Migrator().HasTable(&model.NcrIcaScope{}), "ncr_ica_scopes 表应存在")
	assert.True(t, gdb.Migrator().HasTable(&model.ProblemLibrary{}), "problem_library 表应存在")
}

// TestSchemaMigrationBackwardCompatible ensures an existing ncrs row (pre-D-32~D-34)
// survives ADD COLUMN migrations. We simulate the upgrade by seeding the legacy
// rows via the existing seed helper then running Migrate a second time.
func TestSchemaMigrationBackwardCompatible(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = SeedBusinessIfEmpty(gdb, SeedStats{})
	require.NoError(t, err)

	// Capture the NCR created by SeedBusinessIfEmpty to act as the "legacy" row.
	var pre model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&pre).Error)

	require.NoError(t, Migrate(gdb))

	var post model.Ncr
	require.NoError(t, gdb.First(&post, pre.ID).Error)
	assert.Equal(t, pre.Code, post.Code)
	assert.Equal(t, pre.Title, post.Title)
	assert.Nil(t, post.VerificationRecordID)
	assert.Nil(t, post.SignedByID)
	assert.Nil(t, post.SignedAt)
}
