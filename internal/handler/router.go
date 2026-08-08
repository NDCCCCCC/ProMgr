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

		// —— Batches（3 endpoints + 3 board sub-routes，Phase 2）——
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
			// Phase 2：Board（在 batches 子组末尾追加，不破坏既有顺序）
			// 注意：gin 同一前缀下 param name 必须一致——既有 /:id/detail，所以这里也用 :id
			batches.GET("/:id/board",
				middleware.RequirePerm(model.PermBoardRead),
				api.HandleGetBoard)
			batches.POST("/:id/columns",
				middleware.RequirePerm(model.PermBoardColumnWrite),
				api.HandleCreateColumn)
			batches.PATCH("/:id/columns/reorder",
				middleware.RequirePerm(model.PermBoardColumnWrite),
				api.HandleReorderColumns)
		}

		// —— Columns（Phase 2：列更新 + 删除 + 列下创建工单）——
		columns := v1.Group("/columns", middleware.JWT(authSvc))
		{
			columns.PATCH("/:column_id",
				middleware.RequirePerm(model.PermBoardColumnWrite),
				api.HandleUpdateColumn)
			columns.DELETE("/:column_id",
				middleware.RequirePerm(model.PermBoardColumnDelete),
				api.HandleDeleteColumn)
			columns.POST("/:column_id/tasks",
				middleware.RequirePerm(model.PermBoardTaskWrite),
				api.HandleCreateTask)
		}

		// —— Tasks（Phase 2：工单更新 + 移动 + 阻塞/解除 + 删除）——
		tasks := v1.Group("/tasks", middleware.JWT(authSvc))
		{
			tasks.PATCH("/:task_id",
				middleware.RequirePerm(model.PermBoardTaskWrite),
				api.HandleUpdateTask)
			tasks.PATCH("/:task_id/move",
				middleware.RequirePerm(model.PermBoardTaskMove),
				api.HandleMoveTask)
			tasks.POST("/:task_id/block",
				middleware.RequirePerm(model.PermBoardTaskWrite),
				api.HandleBlockTask)
			tasks.DELETE("/:task_id/block",
				middleware.RequirePerm(model.PermBoardTaskWrite),
				api.HandleUnblockTask)
			tasks.DELETE("/:task_id",
				middleware.RequirePerm(model.PermBoardTaskDelete),
				api.HandleDeleteTask)
		}

		// —— Materials（Phase 4 MAT-01/04/05；5 endpoints；suppliers/alts/graph 属 04-02）——
		materials := v1.Group("/materials", middleware.JWT(authSvc))
		{
			materials.GET("",
				middleware.RequirePerm(model.PermMaterialRead),
				api.HandleListMaterials)
			materials.POST("",
				middleware.RequirePerm(model.PermMaterialWrite),
				api.HandleCreateMaterial)
			materials.GET("/:id",
				middleware.RequirePerm(model.PermMaterialRead),
				api.HandleGetMaterial)
			materials.PUT("/:id",
				middleware.RequirePerm(model.PermMaterialWrite),
				api.HandleUpdateMaterial)
			materials.DELETE("/:id",
				middleware.RequirePerm(model.PermMaterialDelete),
				api.HandleDeleteMaterial)
			// 04-02 物料关系子路由（D-27 append-only，不动上方 5 路由）
			materials.GET("/:id/suppliers",
				middleware.RequirePerm(model.PermMaterialRead),
				api.HandleListMaterialSuppliers)
			materials.PUT("/:id/suppliers/:sid",
				middleware.RequirePerm(model.PermMaterialSupplierWrite),
				api.HandleUpdateMaterialSupplier)
			materials.GET("/:id/alts",
				middleware.RequirePerm(model.PermMaterialRead),
				api.HandleListMaterialAlts)
			materials.POST("/:id/alts",
				middleware.RequirePerm(model.PermMaterialAltWrite),
				api.HandleAddMaterialAlt)
			materials.GET("/:id/graph",
				middleware.RequirePerm(model.PermMaterialRead),
				api.HandleMaterialGraph)
		}

		// 04-02 独立路由：DELETE /alts/:id（无物料上下文；admin only，PermMaterialDelete）
		v1.DELETE("/alts/:id",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermMaterialDelete),
			api.HandleDeleteMaterialAlt)

		// —— Column Schemes（Phase 4 MAT-02/03；3 endpoints；path-level 仅 JWT，
		//    service 层校 scheme.UserID == actor.UserID ownership，admin 不豁免 D-22）——
		colSchemes := v1.Group("/users/me/column-schemes", middleware.JWT(authSvc))
		{
			colSchemes.GET("", api.HandleListColumnSchemes)
			colSchemes.POST("", api.HandleSaveColumnScheme)
			colSchemes.DELETE("/:id", api.HandleDeleteColumnScheme)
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