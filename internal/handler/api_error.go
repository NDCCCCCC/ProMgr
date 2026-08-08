// Package handler 集中放 HTTP 边界 —— gin 路由、错误统一序列化、SPA fallback。
//
// 业务逻辑在 internal/service/ 里**绝不**引入 gin（架构不变量：scripts/check_layering.sh
// 守卫跨层 import）。本包引用 gin / net/http 是被允许的。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIError 是 JSON 错误体的统一形状。
//
// 与成功响应（code=0/message="ok"/data=...）对称，code 非 0 表示业务错误。
// data 字段即使是错误也保留（部分错误要带字段级原因，例如 ErrValidation）。
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Envelope 是所有 /api/v1/ 响应的外壳。
type Envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// OK 写一条成功响应。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: data})
}

// Fail 写一条业务错误响应，状态码仍 200。
//
// 业务错误通过响应体的 code 字段区分，前端 axios 拦截器只看 code 不看 HTTP 状态。
// 这样 401/403/422 的网关意义（缓存、同步语义）保留给真正的传输层错误。
func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, APIError{Code: code, Message: message})
}

// FailWithData 同 Fail，附带 data 字段（用于字段级校验错误）。
func FailWithData(c *gin.Context, code int, message string, data any) {
	c.JSON(http.StatusOK, APIError{Code: code, Message: message, Data: data})
}

// HTTPError 写一条 HTTP 协议级错误（404/500），不走业务码信封。
//
// 用在路由完全没匹配上的兜底，保证 JSON 输出而非 gin 默认 HTML。
func HTTPError(c *gin.Context, status int, message string) {
	c.JSON(status, APIError{Code: status, Message: message})
}
