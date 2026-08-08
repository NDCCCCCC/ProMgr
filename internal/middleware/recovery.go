package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/service"
)

// Recovery 包装 gin.Recovery，panic 时统一写 500 + 信封，避免 gin 默认 HTML。
//
// 同时把 panic 打到 slog（带 stack）—— 演示叙事需要：评审者现场能看日志，
// 不能让 panic 落到生产前还要临时改日志级别。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic recovered",
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"request_id", c.GetString("request_id"),
					"panic", r,
					"stack", string(debug.Stack()),
				)
				if !c.Writer.Written() {
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
						"code":    500,
						"message": "internal server error",
						"data":    nil,
					})
				}
			}
		}()
		c.Next()
	}
}

// Compile-time 验证 service.Code* 已被使用（避免删除某分支后忘记引用）。
var _ = service.CodeUnauthorized