package handler

import (
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// NewRouter 构造 Gin 引擎。**严格的路由注册顺序**（架构不变量 #5）：
//
//  1. /api/v1/* —— 业务 API（命中后不再被 SPA fallback 接管）
//  2. /swagger/* —— OpenAPI UI（开发期可见；生产可由 build tag 裁剪）
//  3. /uploads/* —— 本地磁盘存放的用户上传文件（06 阶段产物，这里只占位）
//  4. /assets/* —— 嵌入的前端 hash 化静态资源（与 web/dist/index.html 平级）
//  5. NoRoute —— SPA fallback（仅在 API 域返回 JSON 404，其它路径退回 index.html）
//
// 顺序错了会让 SPA 拿到 API 404 的 HTML，或让 API 域被 SPA 路由吞掉。
func NewRouter(dist fs.FS) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// —— 1. /api/v1 业务 API ——
	v1 := r.Group("/api/v1")
	{
		v1.GET("/healthz", func(c *gin.Context) {
			OK(c, gin.H{
				"status": "ok",
				"time":   time.Now().UTC().Format(time.RFC3339),
			})
		})
		// 后续阶段在此追加：v1.POST("/auth/login", ...)，v1.GET("/products", ...)
	}

	// —— 2. /swagger —— OpenAPI UI（占位；swag init 之后再接 swag handler）
	// 真实接入时：
	//   r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// 此处先留 stub 让路由顺序可验证。
	_ = r.Group("/swagger")

	// —— 3. /uploads —— 本地上传目录（Phase 6）——
	// 占位：当前不创建任何 handler，等 06 阶段真正写入文件时再 r.Static("/uploads", path)。
	_ = r.Group("/uploads")

	// —— 4. /assets —— 嵌入的前端构建产物（hash 化静态资源）——
	// 路径顺序：必须**先** StaticFS，**后** NoRoute。
	// 否则静态文件 404 会被 SPA fallback 吞掉返回 index.html，前端拿不到真资源。
	//
	// Vite 输出约定：web/dist/index.html + web/dist/assets/*.{js,css,svg,...}
	// 因此我们把 dist 下的 `assets/` 子树挂到 /assets/，与索引页平级。
	if dist != nil {
		if sub, err := fs.Sub(dist, "assets"); err == nil {
			// 检查子树至少有 1 个文件 —— Phase 1 阶段 web/dist 只有 index.html，
			// 没有 assets/ 子目录，StaticFS 接到空子树不报错但也没意义。
			// 真实构建后再挂载即可。
			if _, statErr := fs.Stat(sub, "."); statErr == nil {
				r.StaticFS("/assets", http.FS(sub))
			}
		}
		// ^ 子树不存在（尚未 `make web-build`）时静默跳过：root NoRoute 仍能 fallback 到 index.html。
		// 不在此 panic —— Phase 1 烟雾测试目标是「DB/路由/embed 三件套跑得通」。
	}

	// —— 5. NoRoute —— SPA fallback ——
	r.NoRoute(NewNoRouteHandler(dist))

	return r
}
