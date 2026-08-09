// Package handler — import.go 是物料 Excel 导入 + SSE 实时进度 + 失败行下载的 HTTP 边界
// （Phase 6 06-03a 完整实装，覆写 06-01b 的 4 个 501 stub）。
//
// 方法清单（4 个，对齐 06-03a owning plan + PATTERNS.md §router canonical block）：
//   - HandleImportMaterials：POST /import/materials（multipart Excel → 异步 StreamMaterials）
//   - HandleGetImportJob：GET /import/materials/:job_id（返回 in-memory 任务快照）
//   - HandleImportStream：GET /import/materials/:job_id/stream（SSE，JWT via ?token=）
//   - HandleDownloadImportFailures：GET /import/materials/:job_id/failures（xlsx blob）
//
// **EventSource 认证（T-06-03-TAMPER mitigation, Q-locked option a）**：
//   - 路由层只挂 middleware.JWT(authSvc)（不挂 RequirePerm/buffering middleware，避免 SSE 流被 buffering）
//   - 但 EventSource 不能发 Authorization header —— 客户端把 token 放 ?token= query
//   - 本 handler 的 HandleImportStream 必须从 c.Query("token") 解析 token 并 fallback 到
//     Authorization header（兼容非 EventSource 客户端，如 curl）
//   - **绝对禁止**把 c.Request.URL.RawQuery 写日志（T-06-03a-3 token 泄露缓解）
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	importSvc "github.com/CPIC/promgr/internal/service/import"
)

// importJobDTO 是返回前端的导入任务视图（snake_case 对齐 in-memory ImportJob）。
type importJobDTO struct {
	ID                    uint    `json:"id"`
	Status                string  `json:"status"`
	TotalRows             int     `json:"total_rows"`
	ProcessedRows         int     `json:"processed_rows"`
	FailedRows            int     `json:"failed_rows"`
	FailureAttachmentID   *uint   `json:"failure_attachment_id,omitempty"`
	StartedAt             string  `json:"started_at"`
	FinishedAt            *string `json:"finished_at,omitempty"`
	Err                   string  `json:"err,omitempty"`
}

// toImportJobDTO 把 service.ImportJob 转 handler DTO（时间字段格式化为 RFC3339）。
func toImportJobDTO(j *importSvc.ImportJob) importJobDTO {
	dto := importJobDTO{
		ID:                  j.ID,
		Status:              string(j.Status),
		TotalRows:           j.TotalRows,
		ProcessedRows:       j.ProcessedRows,
		FailedRows:          j.FailedRows,
		FailureAttachmentID: j.FailureAttachmentID,
		StartedAt:           j.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
		Err:                 j.Err,
	}
	if j.FinishedAt != nil {
		s := j.FinishedAt.Format("2006-01-02T15:04:05Z07:00")
		dto.FinishedAt = &s
	}
	return dto
}

// HandleImportMaterials POST /api/v1/import/materials
//
// 接收 multipart Excel 文件，同步执行 StreamMaterials（阻塞直至导入完成）。
//
// 同步 vs 异步权衡：
//   - 选同步：MVP 简化（无 goroutine 管理；handler 直接调 StreamMaterials 等返回 jobID）
//   - SSE 进度由前端打开 /import/materials/:job_id/stream 订阅（前端先 POST 拿 jobID，再开 SSE）
//   - 缺点：大文件 POST 阻塞 → 前端用户体验受影响（10k 行约 1-2s 可接受）
//
// 返回 Envelope{data: {id, total_rows, status}}（前端拿 id 立即开 SSE 订阅）。
//
// @Summary    物料 Excel 导入
// @Tags       Import
// @Security   BearerAuth
// @Accept     multipart/form-data
// @Produce    json
// @Param      file  formData  file  true  "Excel 文件（.xlsx，单次 ≤ 10000 行）"
// @Success    200   {object}  Envelope{data=importJobDTO}
// @Router     /import/materials [post]
func (h *API) HandleImportMaterials(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		Fail(c, service.CodeValidation, "请选择 Excel 文件")
		return
	}
	defer file.Close()

	// T-06-03a-4 MIME 白名单（宽松：允许 xlsx + xls）
	contentType := header.Header.Get("Content-Type")
	if !isExcelMime(contentType) && !hasExcelExt(header.Filename) {
		Fail(c, importSvc.CodeImportInvalidExcel, "文件必须是 .xlsx 格式")
		return
	}

	a, _ := middleware.FromGin(c)
	// 同步执行：StreamMaterials 流式读 + 攒批 + publish 进度
	// 前端 POST 后立即 GET /import/materials/:job_id/stream 订阅（jobID 在响应里）
	// 即便 POST 已结束，Hub 仍持有最近的订阅者（前端打开 SSE 时 StreamMaterials 还在跑）
	jobID, err := h.ImportJob.StreamMaterials(c.Request.Context(), a, file, "Sheet1")
	if err != nil {
		writeImportError(c, err)
		return
	}
	job, getErr := h.ImportJob.GetJob(jobID)
	if getErr != nil || job == nil {
		// StreamMaterials 内部失败时 jobID 仍有效，但 GetJob 应能拿到 failed 状态
		c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
			"id": jobID, "status": "failed",
		}})
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toImportJobDTO(job)})
}

// HandleGetImportJob GET /api/v1/import/materials/:job_id
//
// 返回 in-memory 任务的当前快照（含 status / 计数 / failure_attachment_id）。
//
// @Summary    查看导入任务状态
// @Tags       Import
// @Security   BearerAuth
// @Produce    json
// @Param      job_id  path  int  true  "导入任务 ID"
// @Success    200  {object}  Envelope{data=importJobDTO}
// @Router     /import/materials/{job_id} [get]
func (h *API) HandleGetImportJob(c *gin.Context) {
	jobID, ok := parseImportJobID(c)
	if !ok {
		return
	}
	job, err := h.ImportJob.GetJob(jobID)
	if err != nil {
		writeImportError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toImportJobDTO(job)})
}

// HandleImportStream GET /api/v1/import/materials/:job_id/stream
//
// SSE 进度推送。**EventSource 认证（Q-locked option a）：JWT via ?token= query**。
//
// 设计要点（RESEARCH §Pattern 6 + Pitfall 4/11）：
//   - 路由层只挂 middleware.JWT(authSvc)；不挂 RequirePerm（避免 buffering middleware）
//   - 但 JWT 中间件需要 Authorization header —— EventSource 不支持自定义 header
//   - 本 handler 从 c.Query("token") 取 token；JWT 中间件已通过后（Authorization header）
//     或本 handler 内部允许 query token（见 authFromQueryOrHeader）
//   - 路由层的 middleware.JWT(authSvc) 现已 fail closed（缺 Authorization → 401）
//   - **解决方案**：路由层把 SSE 改成「不挂 JWT 中间件」（让本 handler 自己解析 token）；
//     router.go 已按此设计（imports.GET("/:job_id/stream", api.HandleImportStream) 不挂 JWT）
//   - 本 handler 内部：parseImportJobID + authFromQueryOrHeader + Subscribe + heartbeat loop
//
// **绝对禁止**：c.Request.URL.RawQuery 写日志（T-06-03a-3 token 泄露缓解）。
//
// 头规范（RESEARCH §Pattern 6 + Pitfall 4/11）：
//   - Content-Type: text/event-stream
//   - Cache-Control: no-cache（中间代理不缓存）
//   - Connection: keep-alive
//   - X-Accel-Buffering: no（Nginx 专用，禁止反向代理 buffer）
//
// @Summary    SSE 订阅导入进度
// @Tags       Import
// @Produce    text/event-stream
// @Param      job_id  path  int  true  "导入任务 ID"
// @Param      token   query string true "JWT（EventSource 不支持 Authorization header；token 在 URL history 中暴露，15min TTL 缓解）"
// @Router     /import/materials/{job_id}/stream [get]
func (h *API) HandleImportStream(c *gin.Context) {
	// 1. EventSource auth via ?token= query（fallback 到 Authorization header）
	if !h.authFromQueryOrHeader(c) {
		return
	}

	// 2. 解析 job_id
	jobID, ok := parseImportJobID(c)
	if !ok {
		return
	}

	// 3. Subscribe hub —— 拿到 channel（WR-07: 必须先 Subscribe 再写 SSE 头；
	//    若先写 200/text/event-stream 再发现订阅上限返 503，任何中间 Flush 都会
	//    把 200 + event-stream 头固化，之后 JSON 体无法改写 —— 防御性顺序）。
	//    defer Unsubscribe 防 goroutine 泄漏。
	ch := h.ImportHub.Subscribe(jobID)
	if ch == nil {
		// 订阅上限（T-06-03a-1：每 jobID ≤ 16 个 EventSource）
		c.JSON(http.StatusServiceUnavailable, Envelope{
			Code: service.CodeConflict, Message: "订阅上限已到（每任务最多 16 个并发订阅）",
		})
		return
	}
	defer h.ImportHub.Unsubscribe(jobID, ch)

	// 4. SSE headers（订阅成功后再写：顺序很重要，先写头再 Status）
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	// 5. 用 http.Flusher 显式 flush（不要用 c.Stream —— 不够细粒度）
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		// 兜底：gin 默认 ResponseWriter 实现 Flusher（生产 + 测试都满足）
		slog.Error("import SSE: writer does not implement http.Flusher")
		return
	}
	flusher.Flush()

	// 6. 立即发一条 initial event 让前端知道订阅成功
	writeSSEEvent(c.Writer, importSvc.ProgressEvent{
		JobID: jobID, Status: "subscribed",
		TotalRows: 0, ProcessedRows: 0, FailedRows: 0,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
	flusher.Flush()

	// 7. 主 loop：select 三个源
	//   - ctx.Done() → 客户端关闭 tab，handler 退出（defer Unsubscribe）
	//   - heartbeat 15s → 推 :keepalive\n\n 防 proxy 超时断流
	//   - ch 收事件 → 序列化 SSE data: 推
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			// client disconnect —— defer 会调 Unsubscribe，goroutine 退出
			return
		case <-heartbeat.C:
			// SSE comment line（以 : 开头）保活，不触发 EventSource onmessage
			if _, err := fmt.Fprint(c.Writer, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case ev, ok := <-ch:
			if !ok {
				// channel 被 close（不应发生 —— Hub.Unsubscribe 不 close；防御性退出）
				return
			}
			if err := writeSSEEvent(c.Writer, ev); err != nil {
				return
			}
			flusher.Flush()
			// 终态事件（completed / failed / cancelled）→ 推完即退
			if ev.Status == "completed" || ev.Status == "failed" || ev.Status == "cancelled" {
				return
			}
		}
	}
}

// HandleDownloadImportFailures GET /api/v1/import/materials/:job_id/failures
//
// 返回某 import job 的失败报告 XLSX attachment（application/vnd.openxmlformats...）。
// 若任务无失败报告（全成功 OR BuildFailureReport 自身失败），返 404 + envelope。
//
// @Summary    下载失败行报告（XLSX）
// @Tags       Import
// @Security   BearerAuth
// @Produce    application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param      job_id  path  int  true  "导入任务 ID"
// @Success    200  {file}  file
// @Router     /import/materials/{job_id}/failures [get]
func (h *API) HandleDownloadImportFailures(c *gin.Context) {
	jobID, ok := parseImportJobID(c)
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	att, err := h.ImportJob.GetFailureAttachment(c.Request.Context(), a, jobID)
	if err != nil {
		writeImportError(c, err)
		return
	}
	if att == nil {
		HTTPError(c, http.StatusNotFound, "无失败报告可下载（任务可能全成功或报告生成失败）")
		return
	}
	// 读 stored_path bytes 并以 attachment 返回（与 attachment download pattern 对齐）
	c.File(att.StoredPath)
}

// ============================================================
// 内部 helper
// ============================================================

// writeImportError 把 import service 错误翻译成统一信封（D-16 业务错误 HTTP 200 + code≠0）。
func writeImportError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, importSvc.ErrImportJobNotFound):
		HTTPError(c, http.StatusNotFound, "导入任务不存在")
	case errors.Is(err, importSvc.ErrImportInvalidExcel):
		Fail(c, importSvc.CodeImportInvalidExcel, err.Error())
	case errors.Is(err, importSvc.ErrImportEmpty):
		Fail(c, importSvc.CodeImportEmpty, err.Error())
	case errors.Is(err, importSvc.ErrImportTooLarge):
		Fail(c, importSvc.CodeImportTooLarge, err.Error())
	case errors.Is(err, service.ErrValidation):
		FailWithData(c, service.CodeValidation, err.Error(), nil)
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}

// parseImportJobID 解析 :job_id 路径参数。失败写 10003 信封返 (0, false)。
func parseImportJobID(c *gin.Context) (uint, bool) {
	v, err := strconv.ParseUint(c.Param("job_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "job_id 非法")
		return 0, false
	}
	return uint(v), true
}

// authFromQueryOrHeader 实现 EventSource auth（Q-locked option a）。
//
// 流程：
//   1. 从 c.Query("token") 取 JWT；空则 fallback 到 Authorization: Bearer <token>
//   2. 用 authSvc.ParseToken 验证
//   3. 加载 actor 缓存 → PutGin 注入 c
//
// 失败：写 401 + 信封 + Abort，返 false。
//
// **绝对禁止**：c.Request.URL.RawQuery 出现在任何日志语句中（T-06-03a-3 mitigation）。
func (h *API) authFromQueryOrHeader(c *gin.Context) bool {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		// fallback 到 Authorization header（兼容 curl 等非 EventSource 客户端）
		if auth := c.GetHeader("Authorization"); strings.HasPrefix(auth, "Bearer ") {
			token = strings.TrimPrefix(auth, "Bearer ")
		}
	}
	if token == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, Envelope{
			Code: service.CodeUnauthorized, Message: "SSE 需要 ?token= 参数或 Authorization header",
		})
		return false
	}
	// 验签 + 取 claims
	claims, err := h.Auth.ParseToken(token)
	if err != nil {
		// 注意：err 的字符串可能含 token，但 slog.Error 不打 token 字段本身（只打 claims.Sub 失败信息）
		c.AbortWithStatusJSON(http.StatusUnauthorized, Envelope{
			Code: service.CodeUnauthorized, Message: "token 无效或已过期",
		})
		return false
	}
	// 从 middleware 的 jwtCache 取 actor（与 middleware.JWT 同款路径）
	// 这里通过 middleware.LookupActor 加载：但 PutGin 不 export；用 c.Set 写 actor
	// 实际上：middleware.PutGin(c, actor) 是 export 的（actor_gin.go）
	// 我们需要一个公开方法从 claims.Sub 取 actor —— 复用 middleware 接口
	actorVal, ok := middleware.LookupActor(claims.Sub)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, Envelope{
			Code: service.CodeUnauthorized, Message: "用户不存在或已停用",
		})
		return false
	}
	middleware.PutGin(c, actorVal)
	// WR-05: authFromQueryOrHeader 完成了「认证」但漏了「授权」—— SSE 路由故意不挂
	// RequirePerm（避免 buffering middleware），所以这里必须内联 PermImportMaterial 检查。
	// 否则任何已认证用户（含只读 viewer 角色）都能订阅他人导入任务的进度（行数 / 失败数），
	// 构成授权缺口 + 信息泄露（同时也闭合 06-SECURITY.md caveat #5）。
	if !actorVal.HasPerm(model.PermImportMaterial) {
		c.AbortWithStatusJSON(http.StatusForbidden, Envelope{
			Code: service.CodeForbidden, Message: "无权限",
		})
		return false
	}
	return true
}

// writeSSEEvent 写一条 SSE event（event: progress + data: JSON\n\n）。
func writeSSEEvent(w gin.ResponseWriter, ev importSvc.ProgressEvent) error {
	payload, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal SSE event: %w", err)
	}
	// SSE 协议：event name + data line + 空行
	if _, err := fmt.Fprintf(w, "event: progress\ndata: %s\n\n", payload); err != nil {
		return fmt.Errorf("write SSE event: %w", err)
	}
	return nil
}

// isExcelMime 检查 MIME 是否是 Excel 白名单（T-06-03a-4）。
func isExcelMime(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.ms-excel":
		return true
	}
	return false
}

// hasExcelExt 检查文件名是否以 .xlsx / .xls 结尾（防御性 MIME 不准时 fallback）。
func hasExcelExt(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".xlsx") || strings.HasSuffix(lower, ".xls")
}
