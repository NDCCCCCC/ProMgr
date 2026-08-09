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

// TestRouterProductsDetailRouteRegistered 验证 GET /api/v1/products/:id 已注册（regression
// for product-detail-404：修复前请求落入 NoRoute → 404 "NOT_FOUND"；修复后命中 products 组
// JWT 中间件 → 401 code:10001）。本测试只校验路由注册，不需要真实 service —— 缺 Bearer 头
// 时 JWT() 在 ParseToken 之前就 abort（jwt.go:88-92），故 NewAPI(nil, ...) 安全。
func TestRouterProductsDetailRouteRegistered(t *testing.T) {
	r := NewRouter(distFS(), nil, NewAPI(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil), "")

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/products/1", nil)
	r.ServeHTTP(w, req)

	// 修复前：404 + NOT_FOUND（NoRoute）；修复后：401 + code:10001（JWT 守卫）。
	require.NotEqual(t, http.StatusNotFound, w.Code, "GET /products/1 不应再落入 NoRoute；body=%s", w.Body.String())
	require.NotContains(t, w.Body.String(), "NOT_FOUND", "GET /products/1 不应再返 NoRoute 信封；body=%s", w.Body.String())
	require.Equal(t, http.StatusUnauthorized, w.Code, "应被 products 组 JWT 守卫拦下；body=%s", w.Body.String())
	require.Contains(t, w.Body.String(), "10001", "应返未登录业务码；body=%s", w.Body.String())
}

// TestRouterProductsActivateRouteRegistered 验证 POST /api/v1/products/:id/activate 已注册
// （regression for product-activate-missing：修复前请求落入 NoRoute → 404 NOT_FOUND；
// 修复后命中 products 组 JWT 中间件 → 401 code:10001）。本测试只校验路由注册，不需要
// 真实 service —— 缺 Bearer 头时 JWT() 在 ParseToken 之前就 abort（jwt.go:88-92），
// 故 NewAPI(nil, ...) 安全。
func TestRouterProductsActivateRouteRegistered(t *testing.T) {
	r := NewRouter(distFS(), nil, NewAPI(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil), "")

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/products/1/activate", nil)
	r.ServeHTTP(w, req)

	// 修复前：404 + NOT_FOUND（NoRoute）；修复后：401 + code:10001（JWT 守卫）。
	require.NotEqual(t, http.StatusNotFound, w.Code, "POST /products/1/activate 不应落入 NoRoute；body=%s", w.Body.String())
	require.NotContains(t, w.Body.String(), "NOT_FOUND", "POST /products/1/activate 不应再返 NoRoute 信封；body=%s", w.Body.String())
	require.Equal(t, http.StatusUnauthorized, w.Code, "应被 products 组 JWT 守卫拦下；body=%s", w.Body.String())
	require.Contains(t, w.Body.String(), "10001", "应返未登录业务码；body=%s", w.Body.String())
}