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
func NewRouter(dist fs.FS, authSvc *auth.Service, api *API) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.RequestID())

	// —— 1. /api/v1 业务 API ——
	v1 := r.Group("/api/v1")
	{
		v1.GET("/healthz", func(c *gin.Context) {
			OK(c, gin.H{"status": "ok"})
		})
		v1.POST("/auth/login", api.HandleLogin)
		v1.GET("/me",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermUserRead),
			api.HandleMe,
		)

		// —— Products（4 endpoints）——
		products := v1.Group("/products", middleware.JWT(authSvc))
		{
			products.GET("",
				middleware.RequirePerm(model.PermProductRead),
				api.HandleListProducts)
			products.POST("",
				middleware.RequirePerm(model.PermProductWrite),
				api.HandleCreateProduct)
			products.PUT("/:id",
				middleware.RequirePerm(model.PermProductWrite),
				api.HandleUpdateProduct)
			products.POST("/:id/deactivate",
				middleware.RequirePerm(model.PermProductDeactivate),
				api.HandleDeactivateProduct)
		}

		// —— Batches（3 endpoints）——
		batches := v1.Group("/batches", middleware.JWT(authSvc))
		{
			batches.GET("",
				middleware.RequirePerm(model.PermBatchRead),
				api.HandleListBatches)
			batches.POST("",
				middleware.RequirePerm(model.PermBatchWrite),
				api.HandleCreateBatch)
			batches.GET("/:id/detail",
				middleware.RequirePerm(model.PermBatchDetail),
				api.HandleBatchDetail)
		}
	}

	// —— 2. /swagger —— OpenAPI UI ——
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