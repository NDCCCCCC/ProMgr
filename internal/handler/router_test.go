// router_test.go —— NoRoute /api/* guard + SPA fallback 单元测试。
package handler

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// distFS 提供给 NewRouter —— 包含真实 index.html，便于 SPA fallback 命中。
func distFS() fs.FS {
	return fstest.MapFS{
		"index.html":           &fstest.MapFile{Data: []byte("<!doctype html><html><body><div id=\"app\">SPA</div></body></html>")},
		"assets/index-abc.js":  &fstest.MapFile{Data: []byte("console.log('hi')")},
	}
}

func TestRouterNoRouteAPIGuard(t *testing.T) {
	r := NewRouter(distFS(), nil, NewAPI(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil), "")
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/foo", nil)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotFound, w.Code)
	require.Contains(t, w.Header().Get("Content-Type"), "application/json")
	body := w.Body.String()
	require.Contains(t, body, "NOT_FOUND", "body=%s", body)
}

func TestRouterNoRouteSPAFallback(t *testing.T) {
	r := NewRouter(distFS(), nil, NewAPI(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil), "")

	// /products/3 → SPA fallback 命中，200 + HTML
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/products/3", nil)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Header().Get("Content-Type"), "text/html")
	require.Contains(t, w.Body.String(), `<div id="app"`)

	// /this/route/does/not/exist → 仍 SPA fallback
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest("GET", "/this/route/does/not/exist", nil)
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
	require.Contains(t, w2.Body.String(), `<div id="app"`)

	// /assets/index-abc.js → 静态文件命中（不走 NoRoute）
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest("GET", "/assets/index-abc.js", nil)
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusOK, w3.Code)
	require.Contains(t, w3.Body.String(), "console.log")

	// /api/v1/foo 在 dist 非空时仍返 404 JSON —— 守卫优先
	w4 := httptest.NewRecorder()
	req4 := httptest.NewRequest("GET", "/api/v1/foo", nil)
	r.ServeHTTP(w4, req4)
	require.Equal(t, http.StatusNotFound, w4.Code)
	require.True(t, strings.Contains(w4.Header().Get("Content-Type"), "application/json"))
	require.Contains(t, w4.Body.String(), "NOT_FOUND")
}