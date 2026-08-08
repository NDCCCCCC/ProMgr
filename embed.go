// Package promgr 是根包，承载**与业务无关的全局装配**：嵌入前端构建产物、对外暴露
// 编译期常量、以及 main.go 引用的编排入口。
//
// 为什么 embed.go 必须在仓库根目录（package promgr），不能挪到 internal/web/：
// `//go:embed` 的目录解析以**声明文件的位置**为基准，路径段不能含 `..`，
// 而 `web/dist` 位于根目录、内嵌目录无法上跳到父级。这是 Go 嵌入语法的硬约束，
// 不是风格选择。把它放到 internal/web/embed.go 会直接编译失败。
package promgr

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var distFS embed.FS

// Dist 返回前端构建产物的 fs.FS 子树，路径已剥离 `web/dist` 前缀。
//
// 调用方拿到的是「纯净的 dist 内容」：打开 `/index.html`、打开 `/assets/index-xxxx.js`
// 等。SPA fallback 由 handler 层在 NoRoute 处把任意未匹配路径退回 index.html。
//
// 该函数可能返回 fs.PathError —— 仅在 web/dist/ 目录缺失或为空时（build 前 CI 漏跑
// `make web-build`）。Makefile 的 `ensure-web-dist` 目标保证 web/dist 至少有一个
// 占位 index.html，避免首次 go build 失败。
func Dist() (fs.FS, error) {
	return fs.Sub(distFS, "web/dist")
}
