package handler

import (
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/auth"
)

// NewRouter 构造 Gin 引擎。**严格的路由注册顺序**（架构不变量 #5）：
//
//  1. /api/v1/* —— 业务 API（命中后不再被 SPA fallback 接管）
//  2. /swagger/* —— OpenAPI UI（开发期可见；生产可由 build tag 裁剪）
//  3. /uploads/* —— 本地磁盘存放的用户上传文件（06 阶段产物）
//  4. /assets/* —— 嵌入的前端 hash 化静态资源
//  5. NoRoute —— SPA fallback（仅在 API 域返回 JSON 404，其它路径退回 index.html）
//
// 顺序错了会让 SPA 拿到 API 404 的 HTML，或让 API 域被 SPA 路由吞掉。
//
// 01-02 改造：注入 authSvc + api，注册 /auth/login 与 /me，新增 /swagger handler。
func NewRouter(dist fs.FS, authSvc *auth.Service, api *API) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.RequestID())

	// —— 1. /api/v1 业务 API ——
	v1 := r.Group("/api/v1")
	{
		v1.GET("/healthz", func(c *gin.Context) {
			OK(c, gin.H{"status": "ok"})
		})
		// 登录无需 JWT
		v1.POST("/auth/login", api.HandleLogin)
		// /me 需 JWT（不强制权限码：任何登录用户都能看自己的权限）
		v1.GET("/me",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermUserRead),
			api.HandleMe,
		)
		// 01-03 起补 products / batches：
		//   v1.GET("/products", middleware.JWT(authSvc), middleware.RequirePerm(model.PermProductRead), api.HandleListProducts)
		//   v1.POST("/products", middleware.JWT(authSvc), middleware.RequirePerm(model.PermProductWrite), api.HandleCreateProduct)
		//
		// 01-02 不注册这些端点 —— 让 /api/v1/products 走 NoRoute 守卫返 404 JSON，
		// 验证「viewer 越权 → 403」要等 01-03 真实端点上线。
	}

	// —— 2. /swagger —— OpenAPI UI ——
	// swag init 之前 swaggerFiles.Handler 也能安全降级（返回 404 而非 panic）。
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// —— 3. /uploads —— 本地上传目录（Phase 6）——
	_ = r.Group("/uploads")

	// —— 4. /assets —— 嵌入的前端构建产物（hash 化静态资源）——
	if dist != nil {
		if sub, err := fs.Sub(dist, "assets"); err == nil {
			if _, statErr := fs.Stat(sub, "."); statErr == nil {
				r.StaticFS("/assets", http.FS(sub))
			}
		}
	}

	// —— 5. NoRoute —— SPA fallback ——
	r.NoRoute(NewNoRouteHandler(dist))

	return r
}