package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

const RequestIDHeader = "X-Request-ID"

// RequestID 给每个请求贴一个请求 ID：
//   - 优先使用上游传入的 X-Request-ID（便于链路聚合）
//   - 否则生成 16 字节 hex 串（32 字符）
//
// 写回响应头供前端/网关采集。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(RequestIDHeader)
		if rid == "" {
			rid = newRequestID()
		}
		c.Set("request_id", rid)
		c.Header(RequestIDHeader, rid)
		c.Next()
	}
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// rand.Read 极难失败；退化为固定前缀 + 时间戳
		return "rid-static"
	}
	return hex.EncodeToString(b[:])
}