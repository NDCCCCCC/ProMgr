// handler_rbac_matrix_test.go —— Product/Batch 端到端 RBAC 矩阵 + BatchDetail 真实聚合。
//
// 走完整 Gin 实例 + 真实 DB + 真实 JWT 中间件，覆盖 3 角色 × 7 endpoint 的状态。
// 关键 PROD-04 验证：D-20 seed 后 BatchDetail 返 counts.tasks == 8（**非** 0）。
package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/analytics"
	"github.com/CPIC/promgr/internal/service/attachment"
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/batch"
	boardsvc "github.com/CPIC/promgr/internal/service/board"
	"github.com/CPIC/promgr/internal/service/columnscheme"
	"github.com/CPIC/promgr/internal/service/dict"
	"github.com/CPIC/promgr/internal/service/material"
	"github.com/CPIC/promgr/internal/service/ncr"
	"github.com/CPIC/promgr/internal/service/product"
	"github.com/CPIC/promgr/internal/service/testparam"
	"github.com/CPIC/promgr/internal/service/testrecord"
)

func newMatrixDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(
		sqlite.Open(dsn),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)
	return gdb
}

func newMatrixRouter(t *testing.T, gdb *gorm.DB) (*gin.Engine, *auth.Service, string, string, string) {
	authSvc := auth.NewService(gdb, []byte("test-secret"))
	middleware.InvalidateCache()
	require.NoError(t, middleware.LoadActorCache(gdb))
	boardAgg := &BoardAggregate{
		Board:  boardsvc.NewBoardService(gdb),
		Column: boardsvc.NewColumnService(gdb),
		Task:   boardsvc.NewTaskService(gdb),
	}
	api := NewAPI(
		authSvc, product.NewService(gdb), batch.NewService(gdb), boardAgg,
		material.NewService(gdb), columnscheme.NewService(gdb), attachment.NewService(gdb, t.TempDir(), time.Hour),
		testparam.NewService(gdb), dict.NewService(gdb),
		testrecord.NewService(gdb, attachment.NewService(gdb, t.TempDir(), time.Hour)),
		ncr.NewService(gdb),
		// Phase 6 06-01b append：stubs 让 NewAPI 编译通过；本测试不触 Phase 6 路由
		nil, nil, nil, nil, nil, nil, nil,
		// Phase 7 07-02 append：analytics 是 read-only 聚合，真实装配（本测试不触 analytics 路由）
		analytics.NewService(gdb),
	)
	// uploadDir 用临时目录（部分 04-03 测试上传/读取物理文件）；nil dist = SPA fallback 503（不会测这条）
	r := NewRouter(nil, authSvc, api, t.TempDir())

	adminTok, _ := authSvc.IssueToken(userIDByName(t, gdb, "admin"), model.RoleAdmin)
	testerTok, _ := authSvc.IssueToken(userIDByName(t, gdb, "tester1"), model.RoleTester)
	viewerTok, _ := authSvc.IssueToken(userIDByName(t, gdb, "viewer"), model.RoleViewer)
	return r, authSvc, adminTok, testerTok, viewerTok
}

func userIDByName(t *testing.T, gdb *gorm.DB, name string) uint {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", name).First(&u).Error)
	return u.ID
}

// doReq 是便捷的 HTTP 客户端。
func doReq(t *testing.T, r *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestRBACMatrixOnProductsBatches 覆盖三角色 × 7 endpoint 的状态矩阵。
func TestRBACMatrixOnProductsBatches(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)

	// 取演示批次 PRJ001-EVT-01 的 ID
	var demoBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&demoBatch).Error)
	demoID := demoBatch.ID

	type tc struct {
		name   string
		method string
		path   string
		body   string
		token  string
		want   int
	}
	cases := []tc{
		// —— Products ——
		{"admin POST /products", "POST", "/api/v1/products", `{"code":"PRD999","name":"Test","category":"A"}`, adminTok, 200},
		{"tester POST /products", "POST", "/api/v1/products", `{"code":"PRD-T1","name":"t1","category":"A"}`, testerTok, 200},
		{"viewer POST /products → 403", "POST", "/api/v1/products", `{"code":"PRD-V","name":"v","category":"A"}`, viewerTok, 403},
		{"admin GET /products", "GET", "/api/v1/products", "", adminTok, 200},
		{"tester GET /products", "GET", "/api/v1/products", "", testerTok, 200},
		{"viewer GET /products", "GET", "/api/v1/products", "", viewerTok, 200},
		{"admin PUT /products/:id (DVT)", "PUT", "/api/v1/products/1", `{"name":"改"}`, adminTok, 200},
		{"viewer PUT /products/:id → 403", "PUT", "/api/v1/products/1", `{"name":"v"}`, viewerTok, 403},
		{"admin POST deactivate", "POST", "/api/v1/products/1/deactivate", "", adminTok, 200},
		{"tester POST deactivate → 403", "POST", "/api/v1/products/1/deactivate", "", testerTok, 403},
		{"viewer POST deactivate → 403", "POST", "/api/v1/products/1/deactivate", "", viewerTok, 403},
		// —— Batches ——
		{"admin POST /batches", "POST", "/api/v1/batches", fmt.Sprintf(`{"product_id":1,"name":"new","stage":"EVT"}`), adminTok, 200},
		{"tester POST /batches", "POST", "/api/v1/batches", fmt.Sprintf(`{"product_id":1,"code":"PRJ001-EVT-99","name":"t","stage":"EVT"}`), testerTok, 200},
		{"viewer POST /batches → 403", "POST", "/api/v1/batches", `{"product_id":1,"name":"v","stage":"EVT"}`, viewerTok, 403},
		{"admin GET /batches", "GET", "/api/v1/batches", "", adminTok, 200},
		{"viewer GET /batches", "GET", "/api/v1/batches", "", viewerTok, 200},
		// —— BatchDetail ——
		{"admin GET detail", "GET", fmt.Sprintf("/api/v1/batches/%d/detail", demoID), "", adminTok, 200},
		{"tester GET detail", "GET", fmt.Sprintf("/api/v1/batches/%d/detail", demoID), "", testerTok, 200},
		{"viewer GET detail", "GET", fmt.Sprintf("/api/v1/batches/%d/detail", demoID), "", viewerTok, 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := doReq(t, r, c.method, c.path, c.token, c.body)
			assert.Equalf(t, c.want, w.Code, "body=%s", w.Body.String())
		})
	}
}

// TestBatchDetailRealAggregationFromSeed **关键 PROD-04 验证**：
// D-20 seed 后调 BatchDetail 必须返 counts.tasks == 8（来自 8 张 TestTask）。
// 严禁硬编码 0。
func TestBatchDetailRealAggregationFromSeed(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	var demoBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&demoBatch).Error)

	w := doReq(t, r, "GET", fmt.Sprintf("/api/v1/batches/%d/detail", demoBatch.ID), adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())

	var env struct {
		Code    int                    `json:"code"`
		Message string                 `json:"message"`
		Data    map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	require.Equal(t, 0, env.Code, "envelope code 必须 0")

	counts, ok := env.Data["counts"].(map[string]interface{})
	require.True(t, ok, "data.counts 必须是对象: %v", env.Data["counts"])
	assert.EqualValuesf(t, 8, counts["tasks"], "D-20 seed 后演示批次 tasks 应为 8（**非** 0）。实际: %v", counts)
	assert.EqualValues(t, 0, counts["records"], "Phase 3 NCR seed 拆到了 PRJ001-INSP-01，主演示批次不沾边")
	assert.EqualValues(t, 0, counts["ncrs"], "Phase 3 NCR seed 拆到了 PRJ001-INSP-01，主演示批次不沾边")

	// 空批次断言
	var emptyBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ003-EVT-01").First(&emptyBatch).Error)
	w2 := doReq(t, r, "GET", fmt.Sprintf("/api/v1/batches/%d/detail", emptyBatch.ID), adminTok, "")
	require.Equal(t, 200, w2.Code)
	var env2 struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &env2))
	counts2 := env2.Data["counts"].(map[string]interface{})
	assert.EqualValues(t, 0, counts2["tasks"], "空批次 tasks 应为 0")
}

// TestDeactivateThenCreateBatchReturnsPRODUCT_INACTIVE 验证停用产品后再建批次返 200 + PRODUCT_INACTIVE。
func TestDeactivateThenCreateBatchReturnsPRODUCT_INACTIVE(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// 先停用 PRJ001
	w := doReq(t, r, "POST", "/api/v1/products/1/deactivate", adminTok, "")
	require.Equal(t, 200, w.Code)

	// 再在 PRJ001 下创建批次
	w2 := doReq(t, r, "POST", "/api/v1/batches", adminTok,
		`{"product_id":1,"name":"after_deactivate","stage":"EVT"}`)
	require.Equal(t, 200, w2.Code, "business error 仍走 200 + envelope code")

	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &env))
	assert.NotEqual(t, 0, env.Code, "业务错误 envelope.code 必须非 0")
	assert.Equal(t, 10010, env.Code, "PRODUCT_INACTIVE = 10010")
}