// Package handler — sync.go is the HTTP boundary for ERP/MES sync configs + logs
// (Phase 6 06-03b). Overwrites the 06-01b 501 stubs with real service calls.
//
// 业务逻辑全部委托 internal/service/sync.Service（06-03b 实装）；本文件只做：
//   - 参数解析（filter / patch payload）
//   - middleware.FromGin 取 actor
//   - 调 sync.Service.{ListConfigs, CreateConfig, UpdateConfig, DeleteConfig, RunConfig, RetryLog}
//   - 把 model.SyncConfig / model.SyncLog 序列化进 Envelope（snake_case DTO）
//   - writeSyncError 把 sentinel 映射到业务码 / HTTP 状态
//
// 方法签名严格对齐 06-01b router.go 引用（method names + path params 不变）；
// 本 plan 不需要改 router.go 或 api.go。
//
// 方法清单（7 个，对齐 06-03b owning plan + PATTERNS.md §router canonical block）：
//   - 配置 CRUD：HandleListSyncConfigs / HandleCreateSyncConfig / HandleUpdateSyncConfig
//               / HandleDeleteSyncConfig
//   - 同步触发：HandleRunSync（POST /sync/configs/:id/run — 调 service.RunConfig）
//   - 日志：HandleListSyncLogs / HandleRetrySyncLog
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/sync"
)

// syncConfigDTO 是返回前端的同步配置视图（snake_case 对齐 model.SyncConfig）。
//
// 时间字段用 RFC3339 字符串指针（与 scheduleJobDTO 一致）；空值（如 LastSyncAt=nil）
// 显示为 nil（前端显示「—」）。
type syncConfigDTO struct {
	ID         uint    `json:"id"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	System     string  `json:"system"`
	Direction  string  `json:"direction"`
	Endpoint   string  `json:"endpoint"`
	AuthType   string  `json:"auth_type"`
	Enabled    bool    `json:"enabled"`
	LastSyncAt *string `json:"last_sync_at,omitempty"`
	Remark     string  `json:"remark"`
}

// syncLogDTO 是返回前端的同步日志视图（snake_case 对齐 model.SyncLog）。
type syncLogDTO struct {
	ID         uint    `json:"id"`
	ConfigID   uint    `json:"config_id"`
	Result     string  `json:"result"`
	RecordsIn  int     `json:"records_in"`
	RecordsOut int     `json:"records_out"`
	Message    string  `json:"message"`
	StartedAt  string  `json:"started_at"`
	FinishedAt *string `json:"finished_at,omitempty"`
}

// toSyncConfigDTO 把 model.SyncConfig 转成 handler DTO（时间字段格式化）。
func toSyncConfigDTO(c *model.SyncConfig) syncConfigDTO {
	dto := syncConfigDTO{
		ID:        c.ID,
		Code:      c.Code,
		Name:      c.Name,
		System:    c.System,
		Direction: string(c.Direction),
		Endpoint:  c.Endpoint,
		AuthType:  c.AuthType,
		Enabled:   c.Enabled,
		Remark:    c.Remark,
	}
	if c.LastSyncAt != nil {
		s := c.LastSyncAt.Format("2006-01-02T15:04:05Z07:00")
		dto.LastSyncAt = &s
	}
	return dto
}

// toSyncLogDTO 把 model.SyncLog 转成 handler DTO。
func toSyncLogDTO(l *model.SyncLog) syncLogDTO {
	dto := syncLogDTO{
		ID:         l.ID,
		ConfigID:   l.ConfigID,
		Result:     string(l.Result),
		RecordsIn:  l.RecordsIn,
		RecordsOut: l.RecordsOut,
		Message:    l.Message,
		StartedAt:  l.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if l.FinishedAt != nil {
		s := l.FinishedAt.Format("2006-01-02T15:04:05Z07:00")
		dto.FinishedAt = &s
	}
	return dto
}

// writeSyncError 把 sync 包 sentinel 映射到业务码信封或 HTTP 状态码（与 writeScheduleError 同款）。
//
// 映射规则（D-27：仅 append 10086-10088；不重排既有码）：
//   - ErrForbidden → 403
//   - ErrSyncConfigNotFound → 404
//   - ErrSyncConfigDisabled → code=10087（业务错误信封，HTTP 200）
//   - ErrSyncLogNotFound → 404
//   - ErrCodeExists → code=10011
//   - ErrValidation → code=10003（带字段级 data）
//   - 其它 → 500
func writeSyncError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, sync.ErrSyncConfigNotFound):
		HTTPError(c, http.StatusNotFound, "同步配置不存在")
	case errors.Is(err, sync.ErrSyncConfigDisabled):
		Fail(c, sync.CodeSyncConfigDisabled, err.Error())
	case errors.Is(err, sync.ErrSyncLogNotFound):
		HTTPError(c, http.StatusNotFound, "同步日志不存在")
	case errors.Is(err, service.ErrCodeExists):
		Fail(c, service.CodeCodeExists, "同步配置编码已存在")
	case errors.Is(err, service.ErrValidation):
		FailWithData(c, service.CodeValidation, err.Error(), nil)
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}

// HandleListSyncConfigs GET /api/v1/sync/configs
//
// @Summary    列出全部同步配置（含禁用）
// @Tags       Sync
// @Security   BearerAuth
// @Produce    json
// @Success    200  {object}  Envelope
// @Router     /sync/configs [get]
func (h *API) HandleListSyncConfigs(c *gin.Context) {
	a, _ := middleware.FromGin(c)
	cfgs, err := h.SyncConfig.ListConfigs(c.Request.Context(), a)
	if err != nil {
		writeSyncError(c, err)
		return
	}
	dtos := make([]syncConfigDTO, len(cfgs))
	for i := range cfgs {
		dtos[i] = toSyncConfigDTO(&cfgs[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos, "total": len(dtos),
	}})
}

// createSyncConfigRequest 是 POST /sync/configs 的入参。
type createSyncConfigRequest struct {
	Code      string `json:"code" binding:"required"`
	Name      string `json:"name" binding:"required"`
	System    string `json:"system" binding:"required"`
	Direction string `json:"direction"`
	Endpoint  string `json:"endpoint"`
	AuthType  string `json:"auth_type"`
	Enabled   *bool  `json:"enabled"`
	Remark    string `json:"remark"`
}

// HandleCreateSyncConfig POST /api/v1/sync/configs
//
// @Summary    新建同步配置
// @Tags       Sync
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body  createSyncConfigRequest  true  "配置入参"
// @Success    200   {object}  Envelope{data=syncConfigDTO}
// @Router     /sync/configs [post]
func (h *API) HandleCreateSyncConfig(c *gin.Context) {
	var req createSyncConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求体非法", gin.H{"error": err.Error()})
		return
	}
	in := sync.CreateConfigInput{
		Code:      req.Code,
		Name:      req.Name,
		System:    req.System,
		Direction: model.SyncDirection(req.Direction),
		Endpoint:  req.Endpoint,
		AuthType:  req.AuthType,
		Remark:    req.Remark,
	}
	if req.Enabled != nil {
		in.Enabled = *req.Enabled
	}
	a, _ := middleware.FromGin(c)
	cfg, err := h.SyncConfig.CreateConfig(c.Request.Context(), a, in)
	if err != nil {
		writeSyncError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toSyncConfigDTO(cfg)})
}

// updateSyncConfigRequest 是 PATCH /sync/configs/:id 的入参（指针字段 partial update）。
type updateSyncConfigRequest struct {
	Name     *string `json:"name"`
	Endpoint *string `json:"endpoint"`
	AuthType *string `json:"auth_type"`
	Enabled  *bool   `json:"enabled"`
	Remark   *string `json:"remark"`
}

// HandleUpdateSyncConfig PATCH /api/v1/sync/configs/:id
//
// @Summary    更新同步配置（启停 + 名称 + 备注）
// @Tags       Sync
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path  int                       true  "配置 ID"
// @Param      body  body  updateSyncConfigRequest   true  "patch 字段"
// @Success    200   {object}  Envelope{data=syncConfigDTO}
// @Router     /sync/configs/{id} [patch]
func (h *API) HandleUpdateSyncConfig(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req updateSyncConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求体非法", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	cfg, err := h.SyncConfig.UpdateConfig(c.Request.Context(), a, uint(id), sync.UpdateConfigInput{
		Name:     req.Name,
		Endpoint: req.Endpoint,
		AuthType: req.AuthType,
		Enabled:  req.Enabled,
		Remark:   req.Remark,
	})
	if err != nil {
		writeSyncError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toSyncConfigDTO(cfg)})
}

// HandleDeleteSyncConfig DELETE /api/v1/sync/configs/:id
//
// @Summary    删除同步配置（admin）
// @Tags       Sync
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "配置 ID"
// @Success    200 {object} Envelope
// @Router     /sync/configs/{id} [delete]
func (h *API) HandleDeleteSyncConfig(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.SyncConfig.DeleteConfig(c.Request.Context(), a, uint(id)); err != nil {
		writeSyncError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// HandleRunSync POST /api/v1/sync/configs/:id/run（触发同步）
//
// @Summary    手动触发同步（admin only；service.RunConfig 拒绝 enabled=false）
// @Tags       Sync
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "配置 ID"
// @Success    200  {object}  Envelope  // data 是本次执行写入的 SyncLog
// @Router     /sync/configs/{id}/run [post]
func (h *API) HandleRunSync(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	logRow, err := h.SyncConfig.RunConfig(c.Request.Context(), a, uint(id))
	if err != nil {
		writeSyncError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toSyncLogDTO(logRow)})
}

// HandleListSyncLogs GET /api/v1/sync/logs?config_id=&result=&page=&page_size=
//
// @Summary    列出同步日志（可按 config / result 过滤）
// @Tags       Sync
// @Security   BearerAuth
// @Produce    json
// @Param      config_id  query  uint    false  "配置 ID 过滤"
// @Param      result     query  string  false  "结果过滤（success / partial / failed）"
// @Param      page       query  int     false  "页码"
// @Param      page_size  query  int     false  "页大小"
// @Success    200  {object}  Envelope
// @Router     /sync/logs [get]
func (h *API) HandleListSyncLogs(c *gin.Context) {
	a, _ := middleware.FromGin(c)

	filter := sync.ListLogsFilter{
		Result:   c.Query("result"),
		Page:     atoiDefault(c.Query("page"), 1),
		PageSize: atoiDefault(c.Query("page_size"), 50),
	}
	if v := c.Query("config_id"); v != "" {
		cfgID, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			Fail(c, service.CodeValidation, "config_id 非法")
			return
		}
		id := uint(cfgID)
		filter.ConfigID = &id
	}

	items, total, err := h.SyncConfig.ListLogs(c.Request.Context(), a, filter)
	if err != nil {
		writeSyncError(c, err)
		return
	}
	dtos := make([]syncLogDTO, len(items))
	for i := range items {
		dtos[i] = toSyncLogDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos, "total": total, "page": filter.Page, "page_size": filter.PageSize,
	}})
}

// HandleRetrySyncLog POST /api/v1/sync/logs/:id/retry
//
// @Summary    重试一次失败的同步（admin only；service.RetryLog 持久化新 log 行）
// @Tags       Sync
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "原始同步日志 ID"
// @Success    200  {object}  Envelope  // data 是新写入的 SyncLog
// @Router     /sync/logs/{id}/retry [post]
func (h *API) HandleRetrySyncLog(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	newLogID, err := h.SyncConfig.RetryLog(c.Request.Context(), a, uint(id))
	if err != nil {
		writeSyncError(c, err)
		return
	}
	// 拉新 log 行返回给前端
	newLog, err := h.SyncConfig.GetLog(c.Request.Context(), a, newLogID)
	if err != nil {
		writeSyncError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toSyncLogDTO(newLog)})
}
