package promgr_test

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr"
)

// TestEmbeddedDistReturns 验证 Dist() 一定能拿到一个子 FS（即便 web/dist 只是占位）。
//
// 这条测试是「go build 不因空目录崩」的 sentinel —— 它不验证内容，只验证
// 嵌入语义正确、Sub 操作能跑通。一旦未来谁把 //go:embed 注释掉或写错路径，
// 直接在这里 fail。
func TestEmbeddedDistReturns(t *testing.T) {
	dist, err := promgr.Dist()
	require.NoError(t, err, "Dist() 不应返回错误（web/dist 至少含 placeholder index.html）")
	require.NotNil(t, dist)
}

// TestEmbeddedIndexOrPlaceholder 验证 dist 根下有 HTML 入口。
//
// 真实构建下这是 Vue 3 注入的 index.html；Phase 1 阶段是 placeholder。
// 含义：SPA fallback 在 NoRoute 时能直接拿 index.html 兜底。
func TestEmbeddedIndexOrPlaceholder(t *testing.T) {
	dist, err := promgr.Dist()
	require.NoError(t, err)

	f, err := dist.Open("index.html")
	require.NoError(t, err, "Dist 根下应能找到 index.html（占位或 Vue 构建产物）")
	t.Cleanup(func() { _ = f.Close() })

	stat, err := f.Stat()
	require.NoError(t, err)
	assert.False(t, stat.IsDir(), "index.html 应是文件而非目录")
	assert.Greater(t, stat.Size(), int64(0), "index.html 不能是空文件")
}

// TestEmbeddedFsSubPath 验证 Sub 路径已被切断，调用方不能访问到 web/dist 之外。
//
// 这条测试同时验证 `dist` 与 `distFS` 是两个独立的 FS 视图：
// 父 FS（distFS）能看到 `web/dist/index.html`，子 FS（dist）只能看到 `index.html`。
func TestEmbeddedFsSubPath(t *testing.T) {
	dist, err := promgr.Dist()
	require.NoError(t, err)

	// 通过标准 fs.ReadDir 列出子 FS 内容。
	entries, err := fs.ReadDir(dist, ".")
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.Contains(t, names, "index.html", "dist 子 FS 应暴露 index.html")

	// 子 FS 不能向上跳到 web/dist 这一层。
	_, err = fs.ReadDir(dist, "web/dist")
	if err == nil {
		t.Fatalf("子 FS 不应能越过剥离边界访问 web/dist/")
	}
}
