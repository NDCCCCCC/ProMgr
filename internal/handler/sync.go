// Package handler — sync.go 是外部系统集成（Mock ERP/MES）配置 + 同步日志的 HTTP 边界
// （Phase 6 06-03b 完整实装）。
//
// **06-01b stub 状态**：本文件所有方法返 HTTP 501 + 业务码占位 + 中文提示。06-03b 落地时
// 覆盖每个方法体为真实 service 调用 + DTO 序列化（同 schedule.go 写法）。方法名与 router.go
// 引用对齐，06-03b 不需要再改 router.go 或 api.go。
//
// 方法清单（7 个，对齐 06-03b owning plan + PATTERNS.md §router canonical block）：
//   - 配置 CRUD：HandleListSyncConfigs / HandleCreateSyncConfig / HandleUpdateSyncConfig
//               / HandleDeleteSyncConfig
//   - 同步触发：HandleRunSync（POST /sync/configs/:id/run）
//   - 日志：HandleListSyncLogs / HandleRetrySyncLog
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 06-01b 占位业务码（06-03b 落地时由 internal/service/errors.go 10086-10088 段替换）。
const (
	codeSyncStubNotImplemented = 10086 // 临时占位，与未来 CodeSyncConfigNotFound=10086 重叠是有意的
)

// HandleListSyncConfigs GET /api/v1/sync/configs
func (h *API) HandleListSyncConfigs(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync config list)",
	})
}

// HandleCreateSyncConfig POST /api/v1/sync/configs
func (h *API) HandleCreateSyncConfig(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync config create)",
	})
}

// HandleUpdateSyncConfig PATCH /api/v1/sync/configs/:id
func (h *API) HandleUpdateSyncConfig(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync config update)",
	})
}

// HandleDeleteSyncConfig DELETE /api/v1/sync/configs/:id
func (h *API) HandleDeleteSyncConfig(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync config delete)",
	})
}

// HandleRunSync POST /api/v1/sync/configs/:id/run（触发同步）
func (h *API) HandleRunSync(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync run)",
	})
}

// HandleListSyncLogs GET /api/v1/sync/logs
func (h *API) HandleListSyncLogs(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync log list)",
	})
}

// HandleRetrySyncLog POST /api/v1/sync/logs/:id/retry
func (h *API) HandleRetrySyncLog(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code:    codeSyncStubNotImplemented,
		Message: "not implemented — pending 06-03b (sync log retry)",
	})
}
