package jobs

// 06-01a Task 2: ReportGenerator 接口契约单测（jobs 子包视角）。
//
// 与 internal/service/schedule/dispatcher_test.go 的 TestReportGeneratorInterface 互补：
//   - 那边测「dispatcher 注入 mock gen 后调它」(late binding + 计数器自增)
//   - 这里测「AutoReportHandler 直接接受任意 ReportGenerator 实现 + 调用契约」
//   - 还验证 plan acceptance 关键点："auto_report.go imports NOTHING from internal/service/report"
//     —— 通过编译本包即证明（若 import 会循环依赖且 06-02a 未存在时直接编译失败）
//
// 用 stubReportGen（本文件定义，无外部依赖）替代 mock 框架 —— 保持 06-01a 「0 新依赖」.

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// newJobsSvcDB 是 jobs 子包独立的 test DB helper（不能复用 schedule 包的 newSvcDB，因为是不同包）。
func newJobsSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "file:" + t.Name() + "?mode=memory&cache=private&_pragma=foreign_keys(on)"
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	t.Cleanup(func() {
		if sqlDB, e := gdb.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)
	return gdb
}

// stubReportGen 是 ReportGenerator 的内存实现 —— 记录最后一次调用的参数 + 可配置返回值。
type stubReportGen struct {
	lastBatchID   uint
	lastTemplateID uint
	calls         int
	retID         uint
	retErr        error
}

func (s *stubReportGen) GenerateForBatch(_ context.Context, _ actor.Actor, batchID uint, templateID uint) (uint, error) {
	s.calls++
	s.lastBatchID = batchID
	s.lastTemplateID = templateID
	return s.retID, s.retErr
}

// TestReportGeneratorInterface_Contract：AutoReportHandler 委托给注入的 ReportGenerator 实现。
//
// 关键断言：
//   - 接口实现是 duck typed（stubReportGen 满足 ReportGenerator 接口，无需显式 implements）
//   - 注入后调 handler，stub.GenerateForBatch 被调用，参数（batchID/templateID）正确传透
//   - handler 把 stub 的成功返回转译成 Result.Status=success + message 含统计
func TestReportGeneratorInterface_Contract(t *testing.T) {
	gdb := newJobsSvcDB(t)
	// 插一条 completed batch（让 handler 有目标可生成）
	var p model.Product
	require.NoError(t, gdb.Where("code = ?", "PRJ001").First(&p).Error)
	completed := model.Batch{
		Code: "TEST-AUTO-RPT", Name: "auto report test batch",
		ProductID: p.ID, Stage: model.StageEVT, Status: model.BatchStatusCompleted,
	}
	require.NoError(t, gdb.Create(&completed).Error)

	stub := &stubReportGen{retID: 99, retErr: nil}
	h := NewAutoReportHandler(gdb, stub)

	r := h.Handle(context.Background(), BuildSystemActorForTest(), model.ScheduleJob{Code: "auto_report", Handler: "auto_report_completed_batch"})
	assert.Equal(t, string(model.JobRunSuccess), string(r.Status), "stub 返 nil err，handler 应 success")
	assert.Contains(t, r.Message, "generated 1/1")
	assert.Equal(t, 1, stub.calls, "stub 应被调 1 次（一条 completed batch）")
	assert.Equal(t, completed.ID, stub.lastBatchID, "stub 收到的 batchID 应是 DB 中 completed batch 的 id")
	// templateID 走 handler 默认（0），由 report 包内部解析
	assert.Equal(t, uint(0), stub.lastTemplateID)
}

// TestReportGeneratorInterface_NilSkipped：未注入 ReportGenerator（nil）→ Result.Status=skipped。
//
// 这是 06-01a truths 锁定的契约："06-02a 落地前 dispatch 自动跳过 auto_report"
// （返 skipped 而非 failed —— 不让前置依赖未就绪触发 fail_count++ 告警）。
func TestReportGeneratorInterface_NilSkipped(t *testing.T) {
	gdb := newJobsSvcDB(t)
	h := NewAutoReportHandler(gdb, nil) // 关键：gen=nil

	r := h.Handle(context.Background(), BuildSystemActorForTest(), model.ScheduleJob{Code: "auto_report"})
	assert.Equal(t, string(model.JobRunSkipped), string(r.Status))
	assert.Contains(t, r.Message, "06-02a", "message 应说明前置依赖未就绪")
}

// TestReportGeneratorInterface_HandlerError：ReportGenerator 返 error → handler 转 failed Result。
//
// 不让接口实现的 error 直接向上传播（handler 契约：永远返 Result，不返 error）。
func TestReportGeneratorInterface_HandlerError(t *testing.T) {
	gdb := newJobsSvcDB(t)
	var p model.Product
	require.NoError(t, gdb.Where("code = ?", "PRJ001").First(&p).Error)
	require.NoError(t, gdb.Create(&model.Batch{
		Code: "TEST-ERR-BATCH", Name: "err", ProductID: p.ID, Stage: model.StageEVT,
		Status: model.BatchStatusCompleted,
	}).Error)

	stub := &stubReportGen{retErr: errors.New("report generation failed")}
	h := NewAutoReportHandler(gdb, stub)

	r := h.Handle(context.Background(), BuildSystemActorForTest(), model.ScheduleJob{Code: "auto_report"})
	assert.Equal(t, string(model.JobRunFailed), string(r.Status))
	assert.Contains(t, r.Message, "report generation failed")
}

// TestReportGeneratorInterface_LateBinding：SetReportGenerator 在构造后注入。
//
// 用例：构造时 gen=nil（ skipped）→ SetReportGenerator(stub) 后调 → success + stub 被调。
// 这验证 dispatcher.SetReportGenerator 委托到 handler.SetReportGenerator 的链路。
func TestReportGeneratorInterface_LateBinding(t *testing.T) {
	gdb := newJobsSvcDB(t)
	var p model.Product
	require.NoError(t, gdb.Where("code = ?", "PRJ001").First(&p).Error)
	require.NoError(t, gdb.Create(&model.Batch{
		Code: "TEST-LATE-BIND", Name: "late", ProductID: p.ID, Stage: model.StageEVT,
		Status: model.BatchStatusCompleted,
	}).Error)

	h := NewAutoReportHandler(gdb, nil)
	// 初始无 gen → skipped
	r1 := h.Handle(context.Background(), BuildSystemActorForTest(), model.ScheduleJob{Code: "auto_report"})
	assert.Equal(t, string(model.JobRunSkipped), string(r1.Status))

	// late binding 注入
	stub := &stubReportGen{retID: 7}
	h.SetReportGenerator(stub)

	// 注入后调 → success + stub 被调
	r2 := h.Handle(context.Background(), BuildSystemActorForTest(), model.ScheduleJob{Code: "auto_report"})
	assert.Equal(t, string(model.JobRunSuccess), string(r2.Status))
	assert.Equal(t, 1, stub.calls)
}

// TestReportGeneratorInterface_NoReportImport：plan acceptance —— auto_report.go 不引 report 包。
//
// 实现策略：本测试文件本身在 jobs 子包，编译它能通过即证明 jobs 包对外部 report 包的依赖
// 只通过 ReportGenerator 接口（duck typed）。若 auto_report.go 直接 import report 包，
// 06-02a 未落地时整个 jobs 包编译就会失败（report 包不存在），不会有走到本测试的机会。
// 所以这里只断言「ReportGenerator 是 interface」+「AutoReportHandler 接受 interface 参数」
// —— 这是依赖反转可工作的最小硬证据。完整的循环依赖检查由 scripts/check_layering.sh +
// go build 编译期双重保证。
func TestReportGeneratorInterface_NoReportImport(t *testing.T) {
	// ReportGenerator 必须是 interface 类型（不是 struct）—— 用 reflect 验证 kind
	var rg ReportGenerator
	rt := reflect.TypeOf(&rg).Elem()
	assert.Equal(t, reflect.Interface, rt.Kind(), "ReportGenerator 必须是 interface (依赖反转)")
	assert.True(t, rt.NumMethod() >= 1, "ReportGenerator 应至少 1 个方法")

	// AutoReportHandler.SetReportGenerator 接受 ReportGenerator（interface）参数，
	// 不接受 *report.Service 等具体类型 —— 这是不依赖具体实现的语言级证据
	setMethod, found := reflect.TypeOf(&AutoReportHandler{}).MethodByName("SetReportGenerator")
	assert.True(t, found, "AutoReportHandler 应有 SetReportGenerator 方法（late binding 入口）")
	if found {
		// Method 的 in[0]=receiver, in[1]=ReportGenerator param
		paramType := setMethod.Type.In(1)
		assert.Equal(t, reflect.Interface, paramType.Kind(),
			"SetReportGenerator 的参数类型必须是 interface（依赖反转不变量）")
	}
}

// TestReportGeneratorInterface_NoCompletedBatches：DB 无 completed batch → success + "no completed batches".
func TestReportGeneratorInterface_NoCompletedBatches(t *testing.T) {
	gdb := newJobsSvcDB(t)
	// seeded DB 没有任何 status=completed 的批次（Phase 1-5 都是 planned/running）
	stub := &stubReportGen{retID: 1}
	h := NewAutoReportHandler(gdb, stub)

	r := h.Handle(context.Background(), BuildSystemActorForTest(), model.ScheduleJob{Code: "auto_report"})
	assert.Equal(t, string(model.JobRunSuccess), string(r.Status))
	assert.Contains(t, r.Message, "no completed batches")
	assert.Equal(t, 0, stub.calls, "无目标批次时不应调 stub")
}

// —— helpers ——

// BuildSystemActorForTest 暴露给本子包测试用的系统 actor 构造器。
//
// schedule.BuildSystemActor 是 unexported（只在 schedule 包内可见），jobs 子包要拿到等价 actor
// 必须自己构造一份。这里镜像 dispatcher.go 的实现 —— 接受 AllPermCodes 列表 + admin role。
func BuildSystemActorForTest() actor.Actor {
	return actor.FromPerms(0, "system", model.RoleAdmin, model.AllPermCodes)
}
