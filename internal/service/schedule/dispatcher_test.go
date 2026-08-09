package schedule

// 06-01a Task 2: 调度引擎单测 —— 覆盖 SCHED-03（dispatch 写日志）、SCHED-04（内置 3 任务
// 注册并 invocable）、ReportGenerator 接口 late binding（D-T-DI）。
//
// 测试策略：
//   - 白盒（package schedule）：能直接调 dispatcher.tick / dispatch / invokeForManual
//   - 共用 newSvcDB helper（in-memory sqlite + 全 seed），与 attachment/ncr 测试同款
//   - 不真启 cron —— 直接调 tick，避免 1m 等待 + 时序竞态
//   - 触发「due」的方式：把 seeded job 的 next_run_at UPDATE 成 now-1s（dispatch 触发条件）
//
// 不变量：所有 5 个 plan 要求的测试函数命名（TestListJobs / TestTriggerManual /
// TestDispatch_WritesLog / TestBuiltinJobs / TestReportGeneratorInterface）必须存在 ——
// plan 的 verify 命令按名字 grep。

import (
	"context"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/schedule/jobs"
)

// newSvcDB 打开 in-memory sqlite + Migrate + Seed auth + Seed business。
// 与 attachment/helpers_test.go 同款隔离策略（file:memory:?cache=private）。
func newSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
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

// adminActor 是调度全权 actor（admin 全量 perms），用于触发被 PermAttachmentGC 等保护的方法。
func adminActor() actor.Actor {
	return actor.FromPerms(0, "admin", model.RoleAdmin, model.AllPermCodes)
}

// makeDue 把 schedule_jobs.next_run_at 推到 now-1s，让 dispatcher.tick 的 WHERE 子句命中它。
func makeDue(t *testing.T, gdb *gorm.DB, code string) model.ScheduleJob {
	t.Helper()
	var job model.ScheduleJob
	require.NoError(t, gdb.Where("code = ?", code).First(&job).Error)
	past := time.Now().Add(-time.Second)
	require.NoError(t, gdb.Model(&job).Update("next_run_at", past).Error)
	job.NextRunAt = &past
	return job
}

// jobIDByCode 是 helper：按 code 查 schedule_jobs.id。
func jobIDByCode(t *testing.T, gdb *gorm.DB, code string) uint {
	t.Helper()
	var job model.ScheduleJob
	require.NoError(t, gdb.Where("code = ?", code).First(&job).Error)
	return job.ID
}

// TestDispatch_WritesLog（SCHED-03）：due-row dispatch 写 start/end/status/message log。
//
// 流程：seeded attachment_gc job 被 stub handler 替换 → 推到 due → 调 tick →
// 断言 schedule_logs 出现一条 result=success / message 含 stub 标记 / duration_ms≥0 的行。
func TestDispatch_WritesLog(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	// 用 stub handler 替换 attachment_gc —— 避免真跑 GC，让日志 message 可稳定断言
	const stubMsg = "stub-ran-for-dispatch-test"
	dispatcher.Handlers[HandlerKeyAttachmentGC] = func(_ context.Context, _ actor.Actor, _ model.ScheduleJob) jobs.Result {
		return jobs.Success(stubMsg)
	}

	makeDue(t, gdb, HandlerKeyAttachmentGC)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dispatcher.tick(ctx)

	var logs []model.ScheduleLog
	require.NoError(t, gdb.Where("job_id = ?", jobIDByCode(t, gdb, HandlerKeyAttachmentGC)).
		Order("id DESC").Find(&logs).Error)
	require.Len(t, logs, 1, "应写入 1 条 schedule_logs")
	log := logs[0]
	assert.Equal(t, string(model.JobRunSuccess), string(log.Result))
	assert.Contains(t, log.Message, stubMsg, "message 应携带 stub 标记")
	assert.GreaterOrEqual(t, log.DurationMs, int64(0))
	assert.False(t, log.StartedAt.IsZero(), "StartedAt 应被写入")
	require.NotNil(t, log.FinishedAt, "FinishedAt 应被写入")
	assert.False(t, log.FinishedAt.IsZero())
	// start <= finished（duration 非负的语义保证）
	assert.True(t, !log.StartedAt.After(*log.FinishedAt), "StartedAt 不能晚于 FinishedAt")

	// next_run_at 应已被推进到未来（claim 成功）
	var job model.ScheduleJob
	require.NoError(t, gdb.Where("code = ?", HandlerKeyAttachmentGC).First(&job).Error)
	require.NotNil(t, job.NextRunAt)
	assert.True(t, job.NextRunAt.After(time.Now()), "claim 后 next_run_at 应在未来")

	// fail_count 应为 0（success 路径不增计数）
	assert.Equal(t, 0, job.FailCount)
}

// TestDispatch_PanicSafe 验证 handler panic 不污染调度循环（safeInvoke recover → failed Result）。
//
// 这是 T-06-01a 「fault isolation」不变量的关键测试 —— 一个 handler panic 不能让 dispatch
// 直接崩溃，否则后续任务全部丢失。
func TestDispatch_PanicSafe(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	dispatcher.Handlers[HandlerKeyAttachmentGC] = func(_ context.Context, _ actor.Actor, _ model.ScheduleJob) jobs.Result {
		panic("intentional test panic")
	}
	makeDue(t, gdb, HandlerKeyAttachmentGC)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NotPanics(t, func() { dispatcher.tick(ctx) })

	var logs []model.ScheduleLog
	require.NoError(t, gdb.Where("job_id = ?", jobIDByCode(t, gdb, HandlerKeyAttachmentGC)).
		Order("id DESC").Limit(1).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, string(model.JobRunFailed), string(logs[0].Result))
	assert.Contains(t, logs[0].Message, "panic")

	// fail_count 应为 1（failed 路径递增）
	var job model.ScheduleJob
	require.NoError(t, gdb.Where("code = ?", HandlerKeyAttachmentGC).First(&job).Error)
	assert.Equal(t, 1, job.FailCount, "panic-failed dispatch 应让 fail_count++")
}

// TestBuiltinJobs（SCHED-04）：3 个内置 handler 全部在 registry 中且可调用。
//
// 流程：构造 dispatcher → 断言 3 个 key 全在 → 逐个 invoke → 验证返回合法 Result（不 panic）。
// 不走 dispatch（dispatch 需要 due 状态 + 写日志，已在 TestDispatch_WritesLog 覆盖）—— 这里
// 专注 handler registry 的「存在性 + 可调用性」。
func TestBuiltinJobs(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)

	// 3 个 key 全部注册
	for _, key := range []string{HandlerKeyAttachmentGC, HandlerKeyOverdueTaskReminder, HandlerKeyAutoReportCompletedBatch} {
		_, ok := dispatcher.Handlers[key]
		assert.Truef(t, ok, "handler %q 应注册到 registry", key)
	}

	// 构造一个 stub job（字段不需精确，handler 内部只用 Code/ID/Handler 做日志）
	stubJob := model.ScheduleJob{
		BaseModel: model.BaseModel{ID: 999},
		Code:      "test-builtin",
		Handler:   "attachment_gc",
		CronSpec:  "0 3 * * *",
	}
	ctx := context.Background()
	sys := BuildSystemActor()

	// attachment_gc —— seeded DB 无 temp+expired 附件，返 success + deleted=0
	r1 := dispatcher.Handlers[HandlerKeyAttachmentGC](ctx, sys, stubJob)
	assert.Equal(t, string(model.JobRunSuccess), string(r1.Status))
	assert.Contains(t, r1.Message, "deleted=0")

	// overdue_task_reminder —— seeded DB 中 task 的 updated_at 都是刚 seed 的（< 7d），返 0
	r2 := dispatcher.Handlers[HandlerKeyOverdueTaskReminder](ctx, sys, stubJob)
	assert.Equal(t, string(model.JobRunSuccess), string(r2.Status))
	assert.Contains(t, r2.Message, "found")

	// auto_report_completed_batch —— ReportGenerator 未注入（nil），返 skipped
	r3 := dispatcher.Handlers[HandlerKeyAutoReportCompletedBatch](ctx, sys, stubJob)
	assert.Equal(t, string(model.JobRunSkipped), string(r3.Status))
	assert.Contains(t, r3.Message, "06-02a")
}

// TestReportGeneratorInterface（dispatcher 视角）：late binding + 实际调用 GenerateForBatch。
//
// 两条子用例：
//  1. SetReportGenerator 注入 mock gen 后，auto_report handler 调它（mock 计数器自增）
//  2. nil gen（默认）返 skipped，**不**调 mock —— 验证「未注入不爆」的契约
//
// 验证「auto_report.go 不 import internal/service/report」：grep 检查在 jobs/auto_report_test.go
// 单独覆盖（这是 jobs 子包的接口契约测试）。
func TestReportGeneratorInterface(t *testing.T) {
	gdb := newSvcDB(t)
	// 先插一条 status=completed 的批次，让 auto_report 有东西可生成
	insertCompletedBatch(t, gdb, "TEST-BATCH-COMPLETED")

	// 用 atomic 计数器 + 自定义 mock gen（不需要 mock 框架 —— 保持 0 新依赖）
	var callCount int32
	mockGen := &countingGen{count: &callCount, retID: 42, retErr: nil}
	dispatcher := NewDispatcher(gdb, mockGen)

	// 直接调 handler（不走 dispatch 避免引入 next_run_at 推进的复杂性）
	ctx := context.Background()
	sys := BuildSystemActor()
	job := model.ScheduleJob{Code: "auto_report", Handler: HandlerKeyAutoReportCompletedBatch}
	r := dispatcher.Handlers[HandlerKeyAutoReportCompletedBatch](ctx, sys, job)
	assert.Equal(t, string(model.JobRunSuccess), string(r.Status), "注入 mock gen 后应 success")
	assert.Contains(t, r.Message, "generated 1/1")
	assert.EqualValues(t, 1, atomic.LoadInt32(&callCount), "mock gen 应被调用 1 次（一条 completed batch）")

	// SetReportGenerator late binding：替换成 nil 后再调，应 skipped + 不增加计数
	dispatcher.SetReportGenerator(nil)
	r2 := dispatcher.Handlers[HandlerKeyAutoReportCompletedBatch](ctx, sys, job)
	assert.Equal(t, string(model.JobRunSkipped), string(r2.Status))
	assert.EqualValues(t, 1, atomic.LoadInt32(&callCount), "nil gen 不应被调用")
}

// TestValidateCronSpec 是 T-06-01c 的 mitigation 测试 —— cron 表达式守门拒绝亚分钟粒度。
//
// 用例：合法 spec 返 nil；@every 30s 返 ErrScheduleCronSpecInvalid；空串/garbage 返 invalid。
func TestValidateCronSpec(t *testing.T) {
	cases := []struct {
		name string
		spec string
		ok   bool
	}{
		{"standard daily 9am", "0 9 * * *", true},
		{"standard daily 3am", "0 3 * * *", true},
		{"standard weekly", "0 9 * * 1", true},
		{"@every 1m", "@every 1m", true},
		{"@daily descriptor", "@daily", true},
		{"sub-minute @every 30s", "@every 30s", false}, // T-06-01c mitigation
		{"empty", "", false},
		{"garbage", "not a cron", false},
		{"missing fields", "0 *", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCronSpec(tc.spec)
			if tc.ok {
				assert.NoError(t, err, "expected %q to be valid", tc.spec)
			} else {
				assert.Error(t, err, "expected %q to be invalid", tc.spec)
				assert.ErrorIs(t, err, ErrScheduleCronSpecInvalid)
			}
		})
	}
}

// TestBuildSystemActor 验证 T-06-01d mitigation —— 系统 actor 拥有所有权限 + admin role。
func TestBuildSystemActor(t *testing.T) {
	a := BuildSystemActor()
	assert.Equal(t, uint(0), a.UserID, "system actor UserID=0 (no real user)")
	assert.Equal(t, "system", a.Username)
	assert.Equal(t, model.RoleAdmin, a.Role)
	assert.True(t, a.IsAdmin())
	// 关键 perm 抽样：调度系统 actor 必须能过 RunGC / report 生成 等内部校验
	assert.True(t, a.HasPerm(model.PermAttachmentGC))
	assert.True(t, a.HasPerm(model.PermScheduleRead))
	assert.True(t, a.HasPerm(model.PermScheduleWrite))
}

// —— helpers ——

// countingGen 是测试用 ReportGenerator mock —— 用 atomic 计数器记录被调次数。
type countingGen struct {
	count  *int32
	retID  uint
	retErr error
}

func (g *countingGen) GenerateForBatch(_ context.Context, _ actor.Actor, _ uint, _ uint) (uint, error) {
	atomic.AddInt32(g.count, 1)
	return g.retID, g.retErr
}

// insertCompletedBatch 直接 DB 插一条 status=completed 的批次（auto_report handler 扫描它）。
func insertCompletedBatch(t *testing.T, gdb *gorm.DB, code string) {
	t.Helper()
	// 复用 seeded PRJ001 product 的 ID（auto_report 不依赖 product 关联完整性，但 FK 要满足）
	var p model.Product
	require.NoError(t, gdb.Where("code = ?", "PRJ001").First(&p).Error)
	now := time.Now()
	b := model.Batch{
		Code:       code,
		Name:       "Test Completed Batch",
		ProductID:  p.ID,
		Stage:      model.StageEVT,
		Status:     model.BatchStatusCompleted,
		PlanStartAt: &now,
		PlanQty:    5,
	}
	require.NoError(t, gdb.Create(&b).Error)
}

// 引用 filepath 防止 import 在某些 go version 被自动 prune（test helper 文件常遇到）
var _ = filepath.ToSlash
