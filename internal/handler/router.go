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
//  3. /uploads/* —— 本地磁盘存放的用户上传文件（**挂 JWT 守卫**，T-INFODISC 缓解，04-03）
//  4. /assets/* —— 嵌入的前端 hash 化静态资源
//  5. NoRoute —— SPA fallback（仅在 API 域返回 JSON 404，其它路径退回 index.html）
//
// 顺序错了会让 SPA 拿到 API 404 的 HTML，或让 API 域被 SPA 路由吞掉。
//
// 04-03 append：uploadDir 参数（D-27：仅末尾追加，不改既有 dist/authSvc/api 顺序）。
func NewRouter(dist fs.FS, authSvc *auth.Service, api *API, uploadDir string) *gin.Engine {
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

		// —— Products（6 endpoints）——
		products := v1.Group("/products", middleware.JWT(authSvc))
		{
			products.GET("",
				middleware.RequirePerm(model.PermProductRead),
				api.HandleListProducts)
			products.POST("",
				middleware.RequirePerm(model.PermProductWrite),
				api.HandleCreateProduct)
			products.GET("/:id",
				middleware.RequirePerm(model.PermProductRead),
				api.HandleGetProduct)
			products.PUT("/:id",
				middleware.RequirePerm(model.PermProductWrite),
				api.HandleUpdateProduct)
			products.POST("/:id/deactivate",
				middleware.RequirePerm(model.PermProductDeactivate),
				api.HandleDeactivateProduct)
			// activate 复用 PermProductDeactivate（启停同属产品生命周期管理；不扩 RBAC 矩阵）
			products.POST("/:id/activate",
				middleware.RequirePerm(model.PermProductDeactivate),
				api.HandleActivateProduct)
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
			// Phase 3 03-02 追加（D-27：仅末尾追加；同前缀 param name 必须一致，沿用 :id）
			batches.GET("/:id/test-records",
				middleware.RequirePerm(model.PermTestRecordRead),
				api.HandleListTestRecordsByBatch)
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

		// —— Tasks（Phase 2：工单更新 + 移动 + 阻塞/解除 + 删除；Phase 3 03-02 追加 test-records）——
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
			// Phase 3 03-02 追加（D-27：仅末尾追加；不破坏既有 6 路由）
			tasks.POST("/:task_id/test-records",
				middleware.RequirePerm(model.PermTestRecordSubmit),
				api.HandleSubmitTestRecord)
			tasks.GET("/:task_id/test-records",
				middleware.RequirePerm(model.PermTestRecordRead),
				api.HandleListTestRecordsByTask)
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
			// 04-03：物料附件列表（biz_type 硬编码 material；用具体路由避免 :biz_type 与 /materials 静态段冲突 +
			//   plural/singular 不一致。Rule-1 修正 plan 的 generic /:biz_type/:biz_id/attachments 草图）
			materials.GET("/:id/attachments",
				middleware.RequirePerm(model.PermMaterialRead),
				api.HandleListMaterialAttachments)
		}

		// 04-02 独立路由：DELETE /alts/:id（无物料上下文；admin only，PermMaterialDelete）
		v1.DELETE("/alts/:id",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermMaterialDelete),
			api.HandleDeleteMaterialAlt)

		// —— Users list（picker 用；D-27 append-only，PermUserRead 复用，不新增 perm code）——
		// 用于 8D D1/D5/D7 选小组/负责人；admin/tester/viewer 全员已持有 user:read。
		v1.GET("/users",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermUserRead),
			api.HandleListUsers)

		// —— Column Schemes（Phase 4 MAT-02/03；3 endpoints；path-level 仅 JWT，
		//    service 层校 scheme.UserID == actor.UserID ownership，admin 不豁免 D-22）——
		colSchemes := v1.Group("/users/me/column-schemes", middleware.JWT(authSvc))
		{
			colSchemes.GET("", api.HandleListColumnSchemes)
			colSchemes.POST("", api.HandleSaveColumnScheme)
			colSchemes.DELETE("/:id", api.HandleDeleteColumnScheme)
		}

		// —— Attachments（Phase 4 04-03；6 endpoints + 1 biz list；T-INFODISC /uploads 守卫在下方第 3 段）——
		// 注意注册顺序：静态段 /confirm /gc 必须在 /:id 之前注册，gin 树静态优先于动态 :id。
		attachments := v1.Group("/attachments", middleware.JWT(authSvc))
		{
			attachments.POST("/confirm", middleware.RequirePerm(model.PermAttachmentUpload), api.HandleConfirmAttachments)
			attachments.POST("/gc", middleware.RequirePerm(model.PermAttachmentGC), api.HandleRunGC)
			attachments.POST("", middleware.RequirePerm(model.PermAttachmentUpload), api.HandleUploadAttachment)
			attachments.GET("/:id", middleware.RequirePerm(model.PermAttachmentDownload), api.HandleGetAttachment)
			attachments.DELETE("/:id", middleware.RequirePerm(model.PermAttachmentUpload), api.HandleDeleteAttachment)
		}
		// biz 附件列表见 /materials/:id/attachments（materials 组内，biz_type 硬编码 material）。

		// —— TestParams（Phase 3 INSP-01；5 endpoints；D-21 perm）——
		testParams := v1.Group("/test-params", middleware.JWT(authSvc))
		{
			testParams.GET("", middleware.RequirePerm(model.PermTestParamRead), api.HandleListTestParams)
			testParams.GET("/:id", middleware.RequirePerm(model.PermTestParamRead), api.HandleGetTestParam)
			testParams.POST("", middleware.RequirePerm(model.PermTestParamWrite), api.HandleCreateTestParam)
			testParams.PUT("/:id", middleware.RequirePerm(model.PermTestParamWrite), api.HandleUpdateTestParam)
			testParams.DELETE("/:id", middleware.RequirePerm(model.PermTestParamWrite), api.HandleDeleteTestParam)
		}

		// —— Dict Test Categories（Phase 3 INSP-01 D-02；4 endpoints；D-21 perm）——
		dictCategories := v1.Group("/dict/test-categories", middleware.JWT(authSvc))
		{
			dictCategories.GET("", middleware.RequirePerm(model.PermTestParamRead), api.HandleListDictTestCategories)
			dictCategories.POST("", middleware.RequirePerm(model.PermTestParamWrite), api.HandleCreateDictTestCategory)
			dictCategories.PUT("/:id", middleware.RequirePerm(model.PermTestParamWrite), api.HandleUpdateDictTestCategory)
			dictCategories.DELETE("/:id", middleware.RequirePerm(model.PermTestParamWrite), api.HandleDeleteDictTestCategory)
		}

		// —— TestRecords（Phase 3 INSP-02..07 D-22；6 endpoints；D-21 perm）——
		// 注意路径：D-22 锁定 /tasks/:task_id/test-records + /batches/:batch_id/test-records +
		// /test-records/:id + /test-record-items/:id/handoff 4 条主路径；新增 PATCH + GET 上同路径。
		//   - tasks group 沿用既有 param name :task_id
		//   - batches group 沿用既有 param name :id
		//   - test-records/:id 用独立 group（含静态路径避免与动态 :id 冲突）
		testRecordItems := v1.Group("/test-record-items", middleware.JWT(authSvc))
		{
			testRecordItems.GET("/:id/handoff",
				middleware.RequirePerm(model.PermTestRecordRead),
				api.HandleBuildNcrHandoffURL)
		}
		testRecords := v1.Group("/test-records", middleware.JWT(authSvc))
		{
			testRecords.GET("/:id",
				middleware.RequirePerm(model.PermTestRecordRead),
				api.HandleGetTestRecordDetail)
			testRecords.PATCH("/:id",
				middleware.RequirePerm(model.PermTestRecordUpdate),
				api.HandleUpdateTestRecord)
		}

		// —— NCR / 8D（Phase 5 NCR-01..14；23 endpoints；静态段优先注册避免与动态 :id 冲突）——
		// Pitfall #7：Gin radix tree 在同前缀下静态段优先解析。把 transition/approve/close/sink-to-library/team/ica-scopes/verification-record/attachments
		// 这些字面段放在 steps/:step 与 causes/:cid 之前，避免 /ncrs/:id/team 被错误解析成 steps/:step 路径。
		ncrs := v1.Group("/ncrs", middleware.JWT(authSvc))
		{
			// 字面量 POST 段
			ncrs.POST("/:id/transition",
				middleware.RequirePerm(model.PermNcrApprove),
				api.HandleTransitionNcr)
			ncrs.POST("/:id/approve",
				middleware.RequirePerm(model.PermNcrApprove),
				api.HandleApproveNcr)
			ncrs.POST("/:id/close",
				middleware.RequirePerm(model.PermNcrClose),
				api.HandleCloseNcr)
			ncrs.POST("/:id/sink-to-library",
				middleware.RequirePerm(model.PermNcrClose),
				api.HandleSinkToLibrary)
			ncrs.POST("/:id/verification-record",
				middleware.RequirePerm(model.PermNcrWrite),
				api.HandleUpdateVerificationRecord)
			// 字面量 team / ica-scopes / attachments
			// WR-07: GET team is a read — guarded by PermNcrRead so viewers
			// (read-only role) don't 403 on a list endpoint.
			ncrs.GET("/:id/team",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleListTeam)
			ncrs.POST("/:id/team",
				middleware.RequirePerm(model.PermNcrTeamWrite),
				api.HandleAddTeamMember)
			ncrs.DELETE("/:id/team/:mid",
				middleware.RequirePerm(model.PermNcrTeamWrite),
				api.HandleDeleteTeamMember)
			ncrs.GET("/:id/attachments",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleListNcrAttachments)
			ncrs.GET("/:id/ica-scopes",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleListIcaScopes)
			ncrs.POST("/:id/ica-scopes",
				middleware.RequirePerm(model.PermNcrCauseWrite),
				api.HandleAddIcaScope)
			ncrs.DELETE("/:id/ica-scopes/:sid",
				middleware.RequirePerm(model.PermNcrCauseWrite),
				api.HandleDeleteIcaScope)
			// 动态段 (steps/:step, causes/:cid)
			ncrs.POST("/:id/causes/:cid/toggle-root",
				middleware.RequirePerm(model.PermNcrCauseWrite),
				api.HandleToggleCauseRoot)
			ncrs.PATCH("/:id/causes/:cid",
				middleware.RequirePerm(model.PermNcrCauseWrite),
				api.HandleUpdateCause)
			ncrs.DELETE("/:id/causes/:cid",
				middleware.RequirePerm(model.PermNcrCauseWrite),
				api.HandleDeleteCause)
			ncrs.PUT("/:id/steps/:step",
				middleware.RequirePerm(model.PermNcrWrite),
				api.HandleUpdateStep)
			ncrs.GET("/:id/steps",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleListSteps)
			ncrs.GET("/:id/causes",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleListCauses)
			ncrs.POST("/:id/causes",
				middleware.RequirePerm(model.PermNcrCauseWrite),
				api.HandleAddCause)
			// 根级 CRUD
			ncrs.GET("",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleListNcrs)
			ncrs.POST("",
				middleware.RequirePerm(model.PermNcrWrite),
				api.HandleCreateNcr)
			ncrs.GET("/:id",
				middleware.RequirePerm(model.PermNcrRead),
				api.HandleGetNcr)
			ncrs.PATCH("/:id",
				middleware.RequirePerm(model.PermNcrWrite),
				api.HandleUpdateNcr)
			// admin-only 重置会签（不在 plan D-27 主清单上，但服务提供）
			ncrs.POST("/:id/reset-sign",
				middleware.RequirePerm(model.PermNcrClose),
				api.HandleResetSign)
		}

		// NCR 顶层 2 路由：Fix 2.2 创建预填 + Fix 3.3 不良字典
		v1.GET("/test-record-items/:id",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermNcrWrite),
			api.HandleGetTestRecordItemHandoff,
		)
		v1.GET("/dict/defect-categories",
			middleware.JWT(authSvc),
			middleware.RequirePerm(model.PermNcrRead),
			api.HandleListDefectCategories,
		)

		// —— Phase 6 06-01b append（D-27：6 个新路由组，全部挂 JWT + RequirePerm 守门 ——
		//     T-06-01b-3 mitigation：即使 handler 是 501 stub，路径级 perm 守卫也先拦下非授权请求）——

		// 6a. Report Templates（5 endpoints；PUT 而非 PATCH per checker B1）
		reportTemplates := v1.Group("/report-templates", middleware.JWT(authSvc))
		{
			reportTemplates.GET("",
				middleware.RequirePerm(model.PermReportRead),
				api.HandleListReportTemplates)
			reportTemplates.POST("",
				middleware.RequirePerm(model.PermReportWrite),
				api.HandleCreateReportTemplate)
			reportTemplates.GET("/:id",
				middleware.RequirePerm(model.PermReportRead),
				api.HandleGetReportTemplate)
			reportTemplates.PUT("/:id",
				middleware.RequirePerm(model.PermReportWrite),
				api.HandleUpdateReportTemplate)
			reportTemplates.DELETE("/:id",
				middleware.RequirePerm(model.PermReportWrite),
				api.HandleDeleteReportTemplate)
		}

		// 6b. Reports（4 endpoints；generate / preview / pdf / excel 拆分）
		reports := v1.Group("/reports", middleware.JWT(authSvc))
		{
			reports.POST("/generate",
				middleware.RequirePerm(model.PermReportGenerate),
				api.HandleGenerateReport)
			reports.GET("/:id/preview",
				middleware.RequirePerm(model.PermReportRead),
				api.HandleGetReportPreview)
			reports.GET("/:id/pdf",
				middleware.RequirePerm(model.PermReportGenerate),
				api.HandleExportPDF)
			reports.GET("/:id/excel",
				middleware.RequirePerm(model.PermReportGenerate),
				api.HandleExportExcel)
		}

		// 6c. Schedule Jobs（5 endpoints；SCHED-01..04）
		scheduleJobs := v1.Group("/schedule/jobs", middleware.JWT(authSvc))
		{
			scheduleJobs.GET("",
				middleware.RequirePerm(model.PermScheduleRead),
				api.HandleListScheduleJobs)
			scheduleJobs.GET("/:id",
				middleware.RequirePerm(model.PermScheduleRead),
				api.HandleGetScheduleJob)
			scheduleJobs.PATCH("/:id",
				middleware.RequirePerm(model.PermScheduleWrite),
				api.HandleUpdateScheduleJob)
			scheduleJobs.POST("/:id/trigger",
				middleware.RequirePerm(model.PermScheduleWrite),
				api.HandleTriggerScheduleJob)
			scheduleJobs.GET("/:id/logs",
				middleware.RequirePerm(model.PermScheduleRead),
				api.HandleListScheduleLogs)
		}

		// 6d. Import Materials（4 endpoints）。
		//
		// CR-02 修正：SSE stream 路由原先注册在 imports 的 JWT 组内 —— 但 EventSource 不能发
		// Authorization header，middleware.JWT 会在 handler 的 ?token= 回退（authFromQueryOrHeader）
		// 执行之前就以 401 中断，导致 SSE 进度推送在浏览器里完全不可用（特性死亡）。stream 路由
		// 现在直接挂到 v1（不挂 JWT/RequirePerm/buffering），由 handler 内部解析 ?token= 做鉴权
		// （ParseToken + LookupActor），并 fallback 到 Authorization header（兼容 curl 等）。
		// 其余 3 路由保持 JWT + RequirePerm。
		v1.GET("/import/materials/:job_id/stream", api.HandleImportStream)
		imports := v1.Group("/import/materials", middleware.JWT(authSvc))
		{
			imports.POST("",
				middleware.RequirePerm(model.PermImportMaterial),
				api.HandleImportMaterials)
			imports.GET("/:job_id",
				middleware.RequirePerm(model.PermImportMaterial),
				api.HandleGetImportJob)
			imports.GET("/:job_id/failures",
				middleware.RequirePerm(model.PermImportMaterial),
				api.HandleDownloadImportFailures)
		}

		// 6e. Sync Configs（5 endpoints；DATA-04/05）
		syncConfigs := v1.Group("/sync/configs", middleware.JWT(authSvc))
		{
			syncConfigs.GET("",
				middleware.RequirePerm(model.PermSyncRead),
				api.HandleListSyncConfigs)
			syncConfigs.POST("",
				middleware.RequirePerm(model.PermSyncWrite),
				api.HandleCreateSyncConfig)
			syncConfigs.PATCH("/:id",
				middleware.RequirePerm(model.PermSyncWrite),
				api.HandleUpdateSyncConfig)
			syncConfigs.DELETE("/:id",
				middleware.RequirePerm(model.PermSyncWrite),
				api.HandleDeleteSyncConfig)
			syncConfigs.POST("/:id/run",
				middleware.RequirePerm(model.PermSyncWrite),
				api.HandleRunSync)
		}

		// 6f. Sync Logs（2 endpoints；list + retry）
		syncLogs := v1.Group("/sync/logs", middleware.JWT(authSvc))
		{
			syncLogs.GET("",
				middleware.RequirePerm(model.PermSyncRead),
				api.HandleListSyncLogs)
			syncLogs.POST("/:id/retry",
				middleware.RequirePerm(model.PermSyncWrite),
				api.HandleRetrySyncLog)
		}

		// —— Phase 7 07-02 append（D-27：仅末尾追加，不动 Phase 1-6 路由顺序）——
		// 仪表盘 4 个 read-only 聚合端点 + 问题库检索。每路由组挂 JWT + RequirePerm
		// 双端 RBAC（T-07-08/09 mitigate）；service 层另有内联 perm check（T-07-01/02）。

		// 7a. Analytics（4 GET；ANLY-01..04：帕累托 / NG 趋势 / 5M1E / 工单阶段）
		analyticsGroup := v1.Group("/analytics", middleware.JWT(authSvc))
		{
			analyticsGroup.GET("/pareto",
				middleware.RequirePerm(model.PermAnalyticsRead),
				api.HandlePareto)
			analyticsGroup.GET("/trend",
				middleware.RequirePerm(model.PermAnalyticsRead),
				api.HandleTrend)
			analyticsGroup.GET("/five-m-one-e",
				middleware.RequirePerm(model.PermAnalyticsRead),
				api.HandleFiveMOneE)
			analyticsGroup.GET("/stage",
				middleware.RequirePerm(model.PermAnalyticsRead),
				api.HandleStage)
		}

		// 7b. Library（1 GET；ANLY-05：问题库 LIKE 检索）
		library := v1.Group("/library", middleware.JWT(authSvc))
		{
			library.GET("/search",
				middleware.RequirePerm(model.PermLibraryRead),
				api.HandleSearchLibrary)
		}
	}

	// —— 2. /swagger —— OpenAPI UI ——
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// —— 3. /uploads —— 本地上传目录（挂 JWT 守卫，T-INFODISC 缓解；04-03 改造）。
	// 无 Authorization 头请求 /uploads/* → 401（不返文件）。stored_path 是 UUID 不可猜（深度防御）。
	// 仍在第 3 段，不破坏 5 步注册顺序；uploadDir 为空时不挂 StaticFS（测试 nil-safe 兼容）。
	uploads := r.Group("/uploads", middleware.JWT(authSvc))
	if uploadDir != "" {
		uploads.StaticFS("/", http.Dir(uploadDir))
	}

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