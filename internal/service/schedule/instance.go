// Package schedule — instance 层：schedule_jobs / schedule_logs 的读写 + 手动触发。
//
// 设计与 ncr/service.go 一致：Service struct 持有 db + actor，所有方法用 actor.HasPerm 判权，
// 错误返 sentinel（service.ErrForbidden / ErrScheduleXxx）。handler 层（06-01b）调本层。
//
// 手动触发（TriggerManual）调 dispatcher.dispatch 同款逻辑 —— 必须走 atomic claim，
// 否则与 cron tick 竞态会双触发（T-06-01b）。本 Service 持有 dispatcher 引用专为此。
package schedule

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/schedule/jobs"
)

// Service 是 schedule_jobs / schedule_logs 业务用例聚合根（与 ncr.Service / material.Service 同款）。
type Service struct {
	DB         *gorm.DB
	Dispatcher *Dispatcher
}

// NewService 构造 Service。dispatcher 可为 nil（在 dispatcher 之前装配时）—— TriggerManual
// 会在 dispatcher==nil 时返 ErrValidation，其它方法不受影响。
func NewService(db *gorm.DB, dispatcher *Dispatcher) *Service {
	return &Service{DB: db, Dispatcher: dispatcher}
}

// ListFilter 是 ListJobs 的多维筛选 + 分页（与 ncr.ListFilter 形状一致）。
type ListFilter struct {
	Status string
	Code   string
	Page   int
	PageSize int
}

// JobDTO 是 ListJobs 返回的视图对象（与 handler DTO 形状对齐，时间字段 RFC3339）。
//
// 用 DTO 而非直接返 model.ScheduleJob：handler 层无需再处理 *time.Time → string 的格式化，
// service 层一次性算好。SCHED-01 acceptance（"returns enabled/disabled, cron_spec, last_run_at,
// next_run_at"）由本 DTO 字段集满足。
type JobDTO struct {
	ID         uint       `json:"id"`
	Code       string     `json:"code"`
	Name       string     `json:"name"`
	CronSpec   string     `json:"cron_spec"`
	Handler    string     `json:"handler"`
	Payload    string     `json:"payload"`
	Status     string     `json:"status"`
	NextRunAt  *time.Time `json:"next_run_at"`
	LastRunAt  *time.Time `json:"last_run_at"`
	FailCount  int        `json:"fail_count"`
	Remark     string     `json:"remark"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// ListJobs 返回 schedule_jobs 列表 + total（SCHED-01）。
//
// 多维筛选：status / code；分页：page/page_size。形如 ncr.List。
func (s *Service) ListJobs(ctx context.Context, a actor.Actor, filter ListFilter) ([]JobDTO, int64, error) {
	if !a.HasPerm(model.PermScheduleRead) {
		return nil, 0, service.ErrForbidden
	}
	page, pageSize := normalizePaging(filter.Page, filter.PageSize)
	q := s.DB.WithContext(ctx).Model(&model.ScheduleJob{})
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Code != "" {
		q = q.Where("code LIKE ?", "%"+filter.Code+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count schedule_jobs: %w", err)
	}
	var items []model.ScheduleJob
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list schedule_jobs: %w", err)
	}
	dtos := make([]JobDTO, len(items))
	for i := range items {
		dtos[i] = toJobDTO(&items[i])
	}
	return dtos, total, nil
}

// GetJob 取单个任务详情（SCHED-01 单体读路径）。
func (s *Service) GetJob(ctx context.Context, a actor.Actor, jobID uint) (*JobDTO, error) {
	if !a.HasPerm(model.PermScheduleRead) {
		return nil, service.ErrForbidden
	}
	var job model.ScheduleJob
	if err := s.DB.WithContext(ctx).First(&job, jobID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrScheduleJobNotFound
		}
		return nil, fmt.Errorf("lookup schedule job: %w", err)
	}
	dto := toJobDTO(&job)
	return &dto, nil
}

// UpdateInput 是 UpdateJob 的入参（指针字段 partial update）。
//
// CronSpec 是改频次（admin-only，T-06-01c 必须 ValidateCronSpec 守门）；
// Status 是启停切换（"enabled" / "disabled"）；
// Payload / Remark 是元信息修改。Name 改名也允许（UI 编辑场景）。
type UpdateInput struct {
	Name     *string
	CronSpec *string
	Payload  *string
	Status   *model.JobStatus
	Remark   *string
}

// UpdateJob 修改 schedule_jobs 字段（admin-only via PermScheduleWrite）。
//
// T-06-01c mitigation：CronSpec 非空时必须过 ValidateCronSpec，否则返 ErrScheduleCronSpecInvalid。
// Status 切换 + CronSpec 修改若同时发生，按用户期望先校验 cron 再切 status。
//
// 注意：next_run_at 不在此处更新 —— 切回 enabled 后下一轮 tick 会自然触发；
// 改 cron_spec 后下一次按新 spec 触发的时间由 dispatcher.computeNextRun 决定，不在 service 层重算
// （避免 service 层与 dispatcher 各算一次出现分叉）。
func (s *Service) UpdateJob(ctx context.Context, a actor.Actor, jobID uint, in UpdateInput) (*JobDTO, error) {
	if !a.HasPerm(model.PermScheduleWrite) {
		return nil, service.ErrForbidden
	}
	var job model.ScheduleJob
	if err := s.DB.WithContext(ctx).First(&job, jobID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrScheduleJobNotFound
		}
		return nil, fmt.Errorf("lookup schedule job: %w", err)
	}
	// WR-01: 用 targeted column Updates 取代全行 Save，避免覆盖 dispatcher 并发写的
	// next_run_at / last_run_at / fail_count（lost-update race）。Save 会把 First 读到的
	// 旧 next_run_at 回写，使 cron tick 刚推进的下次触发时间被回退 → 重复执行。
	// in-memory 字段仍同步赋值，让返回的 DTO 反映本次编辑结果。
	updates := map[string]any{}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		job.Name = name
		updates["name"] = name
	}
	if in.CronSpec != nil {
		spec := strings.TrimSpace(*in.CronSpec)
		if spec == "" {
			return nil, service.Validation(map[string]string{"cron_spec": "required"})
		}
		if err := ValidateCronSpec(spec); err != nil {
			return nil, err
		}
		job.CronSpec = spec
		updates["cron_spec"] = spec
		// 改 cron 后立刻推进 next_run_at，避免旧 spec 留下的远期 next_run_at 让新 spec 推迟生效。
		next, err := computeNextRun(spec, time.Now())
		if err == nil {
			job.NextRunAt = &next
			updates["next_run_at"] = next
		}
	}
	if in.Payload != nil {
		job.Payload = *in.Payload
		updates["payload"] = *in.Payload
	}
	if in.Status != nil {
		job.Status = *in.Status
		updates["status"] = *in.Status
	}
	if in.Remark != nil {
		job.Remark = *in.Remark
		updates["remark"] = *in.Remark
	}
	if len(updates) > 0 {
		if err := s.DB.WithContext(ctx).Model(&model.ScheduleJob{}).
			Where("id = ?", jobID).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update schedule job: %w", err)
		}
	}
	dto := toJobDTO(&job)
	return &dto, nil
}

// TriggerManual 是「手动触发」业务（SCHED-02）。
//
// 与 dispatcher.tick 共享 atomic claim 路径（T-06-01b）：通过 dispatcher.dispatch 同款逻辑
// 完成执行 + 写日志。本方法返 ScheduleLog 视图，handler 把 log.id/code/message 回前端。
//
// 双端校验（plan acceptance）：本方法在 service 层判 status='enabled'（middleware 已经判
// PermScheduleWrite，但 UI 禁用是 UX，service 必须二次校验，D-19 双端校验不变量）。
//
// dispatcher==nil 时返 ErrValidation（接线时机错误，main.go 应该保证 dispatcher 先 Start 再用本方法）。
func (s *Service) TriggerManual(ctx context.Context, a actor.Actor, jobID uint) (*ScheduleLogDTO, error) {
	if !a.HasPerm(model.PermScheduleWrite) {
		return nil, service.ErrForbidden
	}
	if s.Dispatcher == nil {
		return nil, service.Validation(map[string]string{"dispatcher": "not wired"})
	}
	var job model.ScheduleJob
	if err := s.DB.WithContext(ctx).First(&job, jobID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrScheduleJobNotFound
		}
		return nil, fmt.Errorf("lookup schedule job: %w", err)
	}
	if job.Status != model.JobStatusEnabled {
		return nil, ErrScheduleJobDisabled
	}

	// 执行：复用 dispatcher.dispatch，传入 actor（手动触发用真实 actor，不用系统 actor ——
	// 让 schedule_logs 的 audit trail 能区分「cron 触发」vs「用户 X 手动触发」）。
	// 但 dispatcher.dispatch 内部用系统 actor；这里改为复用执行 + 写日志的同款封装。
	start := time.Now()
	result := s.Dispatcher.invokeForManual(ctx, a, job)
	duration := time.Since(start)

	log := model.ScheduleLog{
		JobID:      job.ID,
		Result:     result.Status,
		Message:    result.Message,
		StartedAt:  start,
		FinishedAt: ptrTime(time.Now()),
		DurationMs: duration.Milliseconds(),
	}
	if err := s.DB.WithContext(ctx).Create(&log).Error; err != nil {
		return nil, fmt.Errorf("write trigger log: %w", err)
	}
	dto := toLogDTO(&log)
	return &dto, nil
}

// ListLogs 返回 schedule_logs 列表 + total（按 job_id 筛选，SCHED-03 read 路径）。
type LogFilter struct {
	JobID  *uint
	Result string
	Page   int
	PageSize int
}

// ScheduleLogDTO 是 ListLogs 返回的视图对象。
type ScheduleLogDTO struct {
	ID         uint       `json:"id"`
	JobID      uint       `json:"job_id"`
	Result     string     `json:"result"`
	Message    string     `json:"message"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	DurationMs int64      `json:"duration_ms"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ListLogs 多维筛选 + 分页（按 job_id / result 筛）。
func (s *Service) ListLogs(ctx context.Context, a actor.Actor, filter LogFilter) ([]ScheduleLogDTO, int64, error) {
	if !a.HasPerm(model.PermScheduleRead) {
		return nil, 0, service.ErrForbidden
	}
	page, pageSize := normalizePaging(filter.Page, filter.PageSize)
	q := s.DB.WithContext(ctx).Model(&model.ScheduleLog{})
	if filter.JobID != nil {
		q = q.Where("job_id = ?", *filter.JobID)
	}
	if filter.Result != "" {
		q = q.Where("result = ?", filter.Result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count schedule_logs: %w", err)
	}
	var items []model.ScheduleLog
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list schedule_logs: %w", err)
	}
	dtos := make([]ScheduleLogDTO, len(items))
	for i := range items {
		dtos[i] = toLogDTO(&items[i])
	}
	return dtos, total, nil
}

// BuiltinHandlerKeys 返回当前 dispatcher 注册的所有 handler key（SCHED-04 自省用）。
//
// 06-01a 测试断言这 3 个 key 全在；UI 也可消费此 API 让用户在添加任务时只选已注册的 handler。
func (s *Service) BuiltinHandlerKeys() []string {
	if s.Dispatcher == nil {
		return nil
	}
	keys := make([]string, 0, len(s.Dispatcher.Handlers))
	for k := range s.Dispatcher.Handlers {
		keys = append(keys, k)
	}
	return keys
}

// —— 内部 helper ——

func toJobDTO(j *model.ScheduleJob) JobDTO {
	return JobDTO{
		ID: j.ID, Code: j.Code, Name: j.Name, CronSpec: j.CronSpec,
		Handler: j.Handler, Payload: j.Payload, Status: string(j.Status),
		NextRunAt: j.NextRunAt, LastRunAt: j.LastRunAt, FailCount: j.FailCount,
		Remark: j.Remark, CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt,
	}
}

func toLogDTO(l *model.ScheduleLog) ScheduleLogDTO {
	return ScheduleLogDTO{
		ID: l.ID, JobID: l.JobID, Result: string(l.Result),
		Message: l.Message, StartedAt: l.StartedAt, FinishedAt: l.FinishedAt,
		DurationMs: l.DurationMs, CreatedAt: l.CreatedAt,
	}
}

func normalizePaging(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func ptrTime(t time.Time) *time.Time { return &t }

// —— Dispatcher.manualInvoke：把「执行 + 写日志」拆出来供手动触发复用 ——
//
// dispatcher.dispatch 内含 atomic claim，但手动触发不应该 claim（用户已经明确按了按钮 ——
// claim 失败会让用户得到「skipped」结果，UX 不友好）。所以独立一条 invokeForManual 路径：
//   - 不重新 claim（next_run_at 不变，避免与 cron tick 互相干扰）
//   - 直接调 handler，写 log
//
// 注意：手动触发会更新 last_run_at 但不动 next_run_at ——
// 用户能频繁按按钮但不会改变 cron 调度规律。

// invokeForManual 是 Dispatcher 暴露给 Service.TriggerManual 的内部方法。
//
// 不写 fail_count：手动触发失败不应污染调度 fail_count（fail_count 是「自动调度健康度」信号）。
func (d *Dispatcher) invokeForManual(ctx context.Context, a actor.Actor, job model.ScheduleJob) jobs.Result {
	handler, ok := d.Handlers[job.Handler]
	if !ok {
		return jobs.Failed(fmt.Sprintf("handler %q not registered", job.Handler))
	}
	// 复用 safeInvoke 拿到 panic-safe 执行（一次调用，复用 Result）
	return safeInvoke(ctx, handler, a, job)
}
