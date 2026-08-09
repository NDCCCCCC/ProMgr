// Package handler — schedule.go 提供定时任务管理 HTTP 边界（Phase 6 06-01b SCHED-01..04）。
//
// 业务逻辑全部委托 internal/service/schedule.Service（06-01a 实装）；本文件只做：
//   - 参数解析（filter / pagination / patch payload）
//   - middleware.FromGin 取 actor
//   - 调 ScheduleJob.{ListJobs, GetJob, UpdateJob, TriggerManual, ListLogs}
//   - 把 service.JobDTO / service.ScheduleLogDTO 序列化进 Envelope
//   - writeScheduleError 把 sentinel 映射到业务码 / HTTP 状态
//
// 不在 handler 里写业务规则（如 cron_spec 校验）—— 06-01a 已经在 service 层落定。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/schedule"
)

// scheduleJobDTO 是返回前端的定时任务视图（snake_case 对齐 service.JobDTO）。
//
// 时间字段用 RFC3339 字符串（指针 → 空字符串 vs nil 二选一：选用指针 + omitempty，
// 与 NCR DTO 不一致但更直观——admin 看「下次执行」空字段时显示「—」而非 1970-01-01）。
type scheduleJobDTO struct {
	ID        uint    `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	CronSpec  string  `json:"cron_spec"`
	Handler   string  `json:"handler"`
	Payload   string  `json:"payload"`
	Status    string  `json:"status"`
	NextRunAt *string `json:"next_run_at,omitempty"`
	LastRunAt *string `json:"last_run_at,omitempty"`
	FailCount int     `json:"fail_count"`
	Remark    string  `json:"remark"`
}

// scheduleLogDTO 是返回前端的执行日志视图。
type scheduleLogDTO struct {
	ID         uint    `json:"id"`
	JobID      uint    `json:"job_id"`
	Result     string  `json:"result"`
	Message    string  `json:"message"`
	StartedAt  string  `json:"started_at"`
	FinishedAt *string `json:"finished_at,omitempty"`
	DurationMs int64   `json:"duration_ms"`
}

// toScheduleJobDTO 把 service.JobDTO 转成 handler DTO（时间字段格式化）。
func toScheduleJobDTO(j *schedule.JobDTO) scheduleJobDTO {
	dto := scheduleJobDTO{
		ID: j.ID, Code: j.Code, Name: j.Name, CronSpec: j.CronSpec,
		Handler: j.Handler, Payload: j.Payload, Status: j.Status,
		FailCount: j.FailCount, Remark: j.Remark,
	}
	if j.NextRunAt != nil {
		s := j.NextRunAt.Format("2006-01-02T15:04:05Z07:00")
		dto.NextRunAt = &s
	}
	if j.LastRunAt != nil {
		s := j.LastRunAt.Format("2006-01-02T15:04:05Z07:00")
		dto.LastRunAt = &s
	}
	return dto
}

// toScheduleLogDTO 把 service.ScheduleLogDTO 转成 handler DTO。
func toScheduleLogDTO(l *schedule.ScheduleLogDTO) scheduleLogDTO {
	dto := scheduleLogDTO{
		ID: l.ID, JobID: l.JobID, Result: l.Result, Message: l.Message,
		StartedAt: l.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
		DurationMs: l.DurationMs,
	}
	if l.FinishedAt != nil {
		s := l.FinishedAt.Format("2006-01-02T15:04:05Z07:00")
		dto.FinishedAt = &s
	}
	return dto
}

// writeScheduleError 把 schedule 包 sentinel 映射到业务码信封或 HTTP 状态码（与 writeNcrError 同款）。
//
// 映射规则（D-27：仅 append 10070-10074；不重排既有码）：
//   - ErrForbidden → 403
//   - ErrScheduleJobNotFound → 404
//   - ErrScheduleCronSpecInvalid → code=10072
//   - ErrScheduleJobDisabled → code=10073
//   - ErrValidation → code=10003（带字段级 data）
//   - 其它 → 500
func writeScheduleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, schedule.ErrScheduleJobNotFound):
		HTTPError(c, http.StatusNotFound, "定时任务不存在")
	case errors.Is(err, schedule.ErrScheduleCronSpecInvalid):
		Fail(c, schedule.CodeScheduleCronSpecInvalid, err.Error())
	case errors.Is(err, schedule.ErrScheduleJobDisabled):
		Fail(c, schedule.CodeScheduleJobDisabled, err.Error())
	case errors.Is(err, service.ErrValidation):
		FailWithData(c, service.CodeValidation, err.Error(), nil)
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}

// parseUintParam 通用 :id 参数解析（uint）。
//
// 注意：与 ncr.go 的 parseUint64Param 同款逻辑，但本 plan 06-01b 不动既有文件 ——
// 复用 parseUint64Param 会让 schedule.go 隐式依赖 ncr.go 的存在（Go 同包内可见，但
// 命名更清晰）。两个 helper 并存，06-02a/06-03a/06-03b 落地时若想合并可安全删除其一。
//
// 失败时写 code=10003 信封并返 false；调用方应即时 return。
func parseUintParam(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, name+" 非法")
		return 0, false
	}
	return uint(v), true
}

// HandleListScheduleJobs GET /api/v1/schedule/jobs?status=&code=&page=&page_size=
//
// @Summary    列出定时任务（SCHED-01）
// @Tags       Schedule
// @Security   BearerAuth
// @Produce    json
// @Param      status     query  string  false  "状态过滤（enabled / disabled）"
// @Param      code       query  string  false  "code 模糊匹配"
// @Param      page       query  int     false  "页码"
// @Param      page_size  query  int     false  "页大小"
// @Success    200  {object}  Envelope
// @Router     /schedule/jobs [get]
func (h *API) HandleListScheduleJobs(c *gin.Context) {
	filter := schedule.ListFilter{
		Status:   c.Query("status"),
		Code:     c.Query("code"),
		Page:     atoiDefault(c.Query("page"), 0),
		PageSize: atoiDefault(c.Query("page_size"), 0),
	}
	a, _ := middleware.FromGin(c)
	items, total, err := h.ScheduleJob.ListJobs(c.Request.Context(), a, filter)
	if err != nil {
		writeScheduleError(c, err)
		return
	}
	dtos := make([]scheduleJobDTO, len(items))
	for i := range items {
		dtos[i] = toScheduleJobDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos, "total": total, "page": filter.Page, "page_size": filter.PageSize,
	}})
}

// HandleGetScheduleJob GET /api/v1/schedule/jobs/:id
//
// @Summary    取单个定时任务详情（SCHED-01）
// @Tags       Schedule
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "任务 ID"
// @Success    200  {object}  Envelope
// @Router     /schedule/jobs/{id} [get]
func (h *API) HandleGetScheduleJob(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	dto, err := h.ScheduleJob.GetJob(c.Request.Context(), a, id)
	if err != nil {
		writeScheduleError(c, err)
		return
	}
	out := toScheduleJobDTO(dto)
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: out})
}

// updateScheduleJobPayload 是 PATCH /:id 的入参（指针字段 partial update）。
//
// 与 service.UpdateInput 对齐：每个字段都是指针，nil = 不改，非 nil = 改成该值。
// status 接受 "enabled" / "disabled" 字符串（与 model.JobStatus 对齐），handler 在
// 解析时转 model.JobStatus；非法值返 code=10003。
type updateScheduleJobPayload struct {
	Name     *string `json:"name,omitempty"`
	CronSpec *string `json:"cron_spec,omitempty"`
	Payload  *string `json:"payload,omitempty"`
	Status   *string `json:"status,omitempty"`
	Remark   *string `json:"remark,omitempty"`
}

// HandleUpdateScheduleJob PATCH /api/v1/schedule/jobs/:id（启停 / 改 cron / 改备注）
//
// @Summary    更新定时任务（SCHED-02 enable/disable + cron 编辑）
// @Tags       Schedule
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id  path  int  true  "任务 ID"
// @Param      body  body  updateScheduleJobPayload  true  "patch 字段"
// @Success    200  {object}  Envelope
// @Router     /schedule/jobs/{id} [patch]
func (h *API) HandleUpdateScheduleJob(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var in updateScheduleJobPayload
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, service.CodeValidation, "请求体非法: "+err.Error())
		return
	}
	svcIn := schedule.UpdateInput{
		Name:     in.Name,
		CronSpec: in.CronSpec,
		Payload:  in.Payload,
		Remark:   in.Remark,
	}
	if in.Status != nil {
		status := model.JobStatus(*in.Status)
		switch status {
		case model.JobStatusEnabled, model.JobStatusDisabled:
			// OK
		default:
			Fail(c, service.CodeValidation, "status 非法，必须 enabled / disabled")
			return
		}
		svcIn.Status = &status
	}
	a, _ := middleware.FromGin(c)
	dto, err := h.ScheduleJob.UpdateJob(c.Request.Context(), a, id, svcIn)
	if err != nil {
		writeScheduleError(c, err)
		return
	}
	out := toScheduleJobDTO(dto)
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: out})
}

// HandleTriggerScheduleJob POST /api/v1/schedule/jobs/:id/trigger（手动触发，SCHED-02）
//
// @Summary    手动触发定时任务（admin only；走 dispatcher.invokeForManual，不干扰 cron 周期）
// @Tags       Schedule
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "任务 ID"
// @Success    200  {object}  Envelope  // data 是本次执行的 ScheduleLog
// @Router     /schedule/jobs/{id}/trigger [post]
func (h *API) HandleTriggerScheduleJob(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	logDTO, err := h.ScheduleJob.TriggerManual(c.Request.Context(), a, id)
	if err != nil {
		writeScheduleError(c, err)
		return
	}
	out := toScheduleLogDTO(logDTO)
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: out})
}

// HandleListScheduleLogs GET /api/v1/schedule/jobs/:id/logs?result=&page=&page_size=
//
// @Summary    列出某任务的执行日志（SCHED-03）
// @Tags       Schedule
// @Security   BearerAuth
// @Produce    json
// @Param      id         path  int     true   "任务 ID"
// @Param      result     query string  false  "结果过滤（success / failed / skipped）"
// @Param      page       query int     false  "页码"
// @Param      page_size  query int     false  "页大小"
// @Success    200  {object}  Envelope
// @Router     /schedule/jobs/{id}/logs [get]
func (h *API) HandleListScheduleLogs(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	filter := schedule.LogFilter{
		JobID:    &id,
		Result:   c.Query("result"),
		Page:     atoiDefault(c.Query("page"), 0),
		PageSize: atoiDefault(c.Query("page_size"), 0),
	}
	a, _ := middleware.FromGin(c)
	items, total, err := h.ScheduleJob.ListLogs(c.Request.Context(), a, filter)
	if err != nil {
		writeScheduleError(c, err)
		return
	}
	dtos := make([]scheduleLogDTO, len(items))
	for i := range items {
		dtos[i] = toScheduleLogDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos, "total": total, "page": filter.Page, "page_size": filter.PageSize,
	}})
}

// atoiDefault 解析 query string → int；空 / 非法返 fallback（不报错）。
//
// 与既有 strconv.Atoi(c.Query("page")) 模式等价，但更易读。多个 handler 文件都
// 写过这个，本 plan 集中到一处；未来重构可考虑提升到 api_error.go 让所有 handler 共用。
func atoiDefault(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
