package schedule

// 06-01a Task 2: instance 层单测 —— 覆盖 SCHED-01（ListJobs 返回 enabled/disabled + cron_spec
// + last_run_at + next_run_at）+ SCHED-02（手动触发创建 ScheduleLog）。
//
// 测试目标：
//   - TestListJobs：seeded schedule_jobs（3 个内置）能被 ListJobs 读出，字段齐全
//   - TestTriggerManual：手动触发 attachment_gc 写一条 success 日志（用真 attachment_gc
//     handler —— seeded DB 无 temp+expired 行，返 deleted=0 但仍 success）

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// TestListJobs（SCHED-01）：ListJobs 返回 enabled/disabled + cron_spec + last_run_at + next_run_at。
//
// 流程：
//  1. seeded DB → 3 个内置任务（attachment_gc / overdue_task_reminder / auto_report_completed_batch）
//  2. ListJobs(admin, ListFilter{}) → 返回 3 条 + total=3
//  3. 每条都有 cron_spec / status / next_run_at / last_run_at 字段
//  4. 反向断言 viewer（仅 PermScheduleRead）能读、缺 perm 的 actor 返 ErrForbidden
func TestListJobs(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb, nil)

	// admin 全权读
	items, total, err := svc.ListJobs(context.Background(), adminActor(), ListFilter{})
	require.NoError(t, err)
	assert.EqualValues(t, 3, total, "应返回 3 个内置任务")
	require.Len(t, items, 3)

	// 字段断言：seeded job 必须有 cron_spec / status / next_run_at
	gotCodes := make(map[string]JobDTO, len(items))
	for i := range items {
		gotCodes[items[i].Code] = items[i]
	}
	for _, expected := range []string{"attachment_gc", "overdue_task_reminder", "auto_report_completed_batch"} {
		dto, ok := gotCodes[expected]
		require.Truef(t, ok, "应包含 %q", expected)
		assert.NotEmpty(t, dto.CronSpec, "%q CronSpec 不能为空", expected)
		assert.Equal(t, string(model.JobStatusEnabled), dto.Status, "%q Status 应为 enabled", expected)
		require.NotNil(t, dto.NextRunAt, "%q NextRunAt 应被 seed 计算并填入", expected)
		assert.True(t, dto.NextRunAt.After(dto.CreatedAt), "%q NextRunAt 应晚于 CreatedAt（seed 时已推进）", expected)
		// last_run_at seed 时未填，应为 nil（直到第一次 dispatch）
		assert.Nil(t, dto.LastRunAt, "%q LastRunAt seed 时应未填", expected)
	}

	// cron_spec 默认值断言（plan acceptance：auto_report cron_spec="0 9 * * *"）
	assert.Equal(t, "0 3 * * *", gotCodes["attachment_gc"].CronSpec)
	assert.Equal(t, "0 9 * * *", gotCodes["overdue_task_reminder"].CronSpec)
	assert.Equal(t, "0 9 * * *", gotCodes["auto_report_completed_batch"].CronSpec, "Q5 default cadence")

	// 反向：viewer（仅 PermScheduleRead）能读
	viewerActor := actor.FromPerms(1, "viewer", model.RoleViewer, []string{model.PermScheduleRead})
	viewerItems, _, err := svc.ListJobs(context.Background(), viewerActor, ListFilter{})
	require.NoError(t, err, "viewer 有 PermScheduleRead，应能读")
	assert.Len(t, viewerItems, 3)

	// 反向：actor 缺 PermScheduleRead → ErrForbidden
	noPermActor := actor.FromPerms(2, "no-perm", model.RoleTester, []string{}) // 0 perm
	_, _, err = svc.ListJobs(context.Background(), noPermActor, ListFilter{})
	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

// TestTriggerManual（SCHED-02）：手动触发创建 ScheduleLog，result/message 正确写入。
//
// 流程：
//  1. dispatcher + service 装配
//  2. TriggerManual(admin, attachment_gc job ID)
//  3. 断言返 ScheduleLogDTO，Result=success（attachment_gc 在 seeded DB 上 deleted=0，仍 success）
//  4. 断言 DB 中 schedule_logs 多了一条 success 行
func TestTriggerManual(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	svc := NewService(gdb, dispatcher)

	ctx := context.Background()
	jobID := jobIDByCode(t, gdb, "attachment_gc")

	// 手动触发前 schedule_logs 应为空
	var before int64
	require.NoError(t, gdb.Model(&model.ScheduleLog{}).Where("job_id = ?", jobID).Count(&before).Error)
	assert.EqualValues(t, 0, before)

	log, err := svc.TriggerManual(ctx, adminActor(), jobID)
	require.NoError(t, err)
	require.NotNil(t, log)
	assert.Equal(t, string(model.JobRunSuccess), log.Result, "seeded 0 temp+expired，返 success")
	assert.Contains(t, log.Message, "deleted=0")
	assert.False(t, log.StartedAt.IsZero())
	require.NotNil(t, log.FinishedAt)
	assert.GreaterOrEqual(t, log.DurationMs, int64(0))

	// DB 中 schedule_logs 应多 1 行
	var after int64
	require.NoError(t, gdb.Model(&model.ScheduleLog{}).Where("job_id = ?", jobID).Count(&after).Error)
	assert.EqualValues(t, 1, after, "应写入 1 条 schedule_log")
}

// TestTriggerManual_DisabledJob（SCHED-02 边界）：禁用任务被触发 → ErrScheduleJobDisabled。
//
// 双端校验语义：service 层必二次拒（middleware 校验是 UX，service 是真相源，D-19 不变量）。
func TestTriggerManual_DisabledJob(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	svc := NewService(gdb, dispatcher)

	// 把 attachment_gc 改成 disabled
	require.NoError(t, gdb.Model(&model.ScheduleJob{}).
		Where("code = ?", "attachment_gc").
		Update("status", model.JobStatusDisabled).Error)
	jobID := jobIDByCode(t, gdb, "attachment_gc")

	_, err := svc.TriggerManual(context.Background(), adminActor(), jobID)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrScheduleJobDisabled)
}

// TestTriggerManual_NoPerm（SCHED-02 边界）：无 PermScheduleWrite actor 触发 → ErrForbidden。
func TestTriggerManual_NoPerm(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	svc := NewService(gdb, dispatcher)

	viewerRead := actor.FromPerms(1, "viewer", model.RoleViewer, []string{model.PermScheduleRead})
	jobID := jobIDByCode(t, gdb, "attachment_gc")

	_, err := svc.TriggerManual(context.Background(), viewerRead, jobID)
	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

// TestUpdateJob_CronSpecValidation（T-06-01c mitigation via instance 层）：
// 改 cron_spec 时 ValidateCronSpec 拒绝亚分钟粒度。
func TestUpdateJob_CronSpecValidation(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb, nil)
	jobID := jobIDByCode(t, gdb, "attachment_gc")

	// 合法 spec：正常更新
	newSpec := "0 5 * * *"
	updated, err := svc.UpdateJob(context.Background(), adminActor(), jobID, UpdateInput{CronSpec: &newSpec})
	require.NoError(t, err)
	assert.Equal(t, newSpec, updated.CronSpec)

	// 非法 spec（亚分钟）：拒绝
	badSpec := "@every 30s"
	_, err = svc.UpdateJob(context.Background(), adminActor(), jobID, UpdateInput{CronSpec: &badSpec})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrScheduleCronSpecInvalid)

	// 空 spec：拒绝（Validation）
	emptySpec := ""
	_, err = svc.UpdateJob(context.Background(), adminActor(), jobID, UpdateInput{CronSpec: &emptySpec})
	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrValidation)
}

// TestListLogs（SCHED-03 read 路径）：按 job_id 筛 schedule_logs。
//
// 流程：触发一次 attachment_gc → ListLogs(job_id=attachment_gc.id) → 1 条 success
func TestListLogs(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	svc := NewService(gdb, dispatcher)
	jobID := jobIDByCode(t, gdb, "attachment_gc")

	// 触发一次
	_, err := svc.TriggerManual(context.Background(), adminActor(), jobID)
	require.NoError(t, err)

	// 读日志：按 job_id 筛
	logs, total, err := svc.ListLogs(context.Background(), adminActor(), LogFilter{JobID: &jobID})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, logs, 1)
	assert.Equal(t, string(model.JobRunSuccess), logs[0].Result)

	// 按 result 筛
	successResult := model.JobRunSuccess
	logs2, _, err := svc.ListLogs(context.Background(), adminActor(), LogFilter{JobID: &jobID, Result: string(successResult)})
	require.NoError(t, err)
	assert.Len(t, logs2, 1)

	// 反向筛 failed → 0
	logs3, total3, err := svc.ListLogs(context.Background(), adminActor(), LogFilter{JobID: &jobID, Result: string(model.JobRunFailed)})
	require.NoError(t, err)
	assert.EqualValues(t, 0, total3)
	assert.Empty(t, logs3)
}

// TestBuiltinHandlerKeys 自省 API：返回 dispatcher 注册的 handler key 列表。
//
// 用于 UI（06-01b）在添加任务时让用户选已注册的 handler，避免 DB 里写不存在的 handler 名。
func TestBuiltinHandlerKeys(t *testing.T) {
	gdb := newSvcDB(t)
	dispatcher := NewDispatcher(gdb, nil)
	svc := NewService(gdb, dispatcher)

	keys := svc.BuiltinHandlerKeys()
	assert.Len(t, keys, 3)
	got := make(map[string]bool, len(keys))
	for _, k := range keys {
		got[k] = true
	}
	for _, expected := range []string{HandlerKeyAttachmentGC, HandlerKeyOverdueTaskReminder, HandlerKeyAutoReportCompletedBatch} {
		assert.Truef(t, got[expected], "BuiltinHandlerKeys 应包含 %q", expected)
	}
}
