package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/service"
)

// RequirePerm 路径级权限码校验中间件（D-10）。
//
// 用法：
//
//	v1.GET("/products", middleware.RequirePerm("product:read"), handler.ListProducts)
//	v1.POST("/products", middleware.RequirePerm("product:write"), handler.CreateProduct)
//
// 失败：HTTP 403 + 信封 `{code:10002, message:"无权限: <perm>"}`。
//
// 必须安装在 JWT() 之后 —— 它从 gin.Context 取 actor，缺 actor 直接 401（防御性）。
func RequirePerm(permCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := FromGin(c)
		if !ok {
			// 未鉴权 —— 应该被 JWT() 拦下；走到这里说明路由配置错误。
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    service.CodeUnauthorized,
				"message": "未登录",
				"data":    nil,
			})
			return
		}
		if !a.HasPerm(permCode) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    service.CodeForbidden,
				"message": "无权限: " + permCode,
				"data":    nil,
			})
			return
		}
		c.Next()
	}
}