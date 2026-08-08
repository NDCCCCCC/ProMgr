package handler

import (
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// NewNoRouteHandler 返回 SPA fallback 处理器。
//
// 行为矩阵（架构不变量 #5 + D-16）：
//   - /api/* 任何未匹配路径 → 返回 404 JSON `{code:"NOT_FOUND", message:"api route not found"}`
//     （防止前端 SPA 把 404 当 HTML 解析）
//   - 其它任何路径 → 退回 web/dist/index.html（Vue Router 接管客户端路由）
//
// 为什么写在 handler 层而不是 router.go：NoRoute 闭包需要 distFS，主路由注册时
// 已知道路径，所以这里只暴露 NewNoRouteHandler(dist) 一个函数。
func NewNoRouteHandler(dist fs.FS) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// API 域：永远 JSON 404，不退回 index.html。
		if strings.HasPrefix(path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    "NOT_FOUND",
				"message": "api route not found",
				"data":    nil,
			})
			return
		}

		// SPA fallback：任意未匹配路径 → index.html。
		// 真实静态资源在 r.StaticFS("/assets", ...) 阶段已由 gin 拦截，
		// 能走到 NoRoute 的几乎只剩 SPA 路径与浏览器自动请求 /favicon.ico。
		if dist == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":    "DIST_MISSING",
				"message": "embedded web dist not available",
				"data":    nil,
			})
			return
		}
		f, err := dist.Open("index.html")
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":    "DIST_MISSING",
				"message": "spa index missing",
				"data":    nil,
			})
			return
		}
		defer f.Close()

		stat, err := f.Stat()
		if err != nil || stat.IsDir() {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":    "DIST_MISSING",
				"message": "spa index invalid",
				"data":    nil,
			})
			return
		}

		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Status(http.StatusOK)
		_, _ = io.Copy(c.Writer, f)
	}
}
