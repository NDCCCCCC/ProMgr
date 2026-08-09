// Package handler — import.go 是物料 Excel 导入 + SSE 实时进度 + 失败行下载的 HTTP 边界
// （Phase 6 06-03a 完整实装）。
//
// **06-01b stub 状态**：本文件所有方法返 HTTP 501（HandleImportStream 设 SSE 头后返 200
// 但不发任何 event，等同于「立即关闭连接」，前端 EventSource onerror 立刻触发 —— 这是
// 占位行为，06-03a 落地时改为真实订阅 importHub）。
//
// 方法清单（4 个，对齐 06-03a owning plan + PATTERNS.md §router canonical block lines 717-718）：
//   - HandleImportMaterials：POST /import/materials（multipart Excel）
//   - HandleGetImportJob：GET /import/materials/:job_id
//   - HandleImportStream：GET /import/materials/:job_id/stream（SSE，JWT via ?token=）
//   - HandleDownloadImportFailures：GET /import/materials/:job_id/failures（xlsx blob）
//
// 路由层的 token-via-query 守门（T-06-03-TAMPER mitigation）由 06-03a 在本 handler 实装，
// 本 stub 不解析 ?token=（router 注册时仅挂 middleware.JWT 而非 RequirePerm，与 PATTERNS
// 指导一致 —— 让 SSE 路由绕过 buffering middleware）。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 06-01b 占位业务码（06-03a 落地时由 internal/service/errors.go 10080-10085 段替换）。
const (
	codeImportStubNotImplemented = 10080 // 临时占位，与未来 CodeImportInvalidExcel=10080 重叠是有意的
)

// HandleImportMaterials POST /api/v1/import/materials
func (h *API) HandleImportMaterials(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeImportStubNotImplemented,
		Message: "not implemented — pending 06-03a (material Excel import)",
	})
}

// HandleGetImportJob GET /api/v1/import/materials/:job_id
func (h *API) HandleGetImportJob(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeImportStubNotImplemented,
		Message: "not implemented — pending 06-03a (import job status)",
	})
}

// HandleImportStream GET /api/v1/import/materials/:job_id/stream
//
// 06-01b stub 行为：写 SSE 标准头（Content-Type / Cache-Control / Connection / X-Accel-Buffering）
// 然后 flush + return —— 前端 EventSource 收到「无 event 的空 200」会立即触发 onerror，但
// 至少能验证路由连通 + 头格式正确。06-03a 落地时把 body 换成 hub.Subscribe 循环 +
// heartbeat ticker（RESEARCH §Pattern 6）。
//
// 头规范（RESEARCH §Pattern 6 + Pitfall 4/11）：
//   - Content-Type: text/event-stream
//   - Cache-Control: no-cache（中间代理不缓存）
//   - Connection: keep-alive
//   - X-Accel-Buffering: no（Nginx 专用，禁止反向代理 buffer）
func (h *API) HandleImportStream(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	// 不发任何 SSE event；client EventSource onerror 会立即触发。
	// 注：不调 c.Flush() —— gin 默认在 handler return 时 flush；写 Status 后 return 已足够。
	return
}

// HandleDownloadImportFailures GET /api/v1/import/materials/:job_id/failures
func (h *API) HandleDownloadImportFailures(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeImportStubNotImplemented,
		Message: "not implemented — pending 06-03a (import failure xlsx download)",
	})
}
