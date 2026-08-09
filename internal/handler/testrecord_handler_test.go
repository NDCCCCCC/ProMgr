// testrecord_handler_test.go — Phase 3 03-02 TestRecord handler 端到端冒烟测试。
//
// 覆盖 D-21 RBAC（D-22 path-level perm gates）:
//   - viewer GET /test-records/:id → 200 (PermTestRecordRead 全员)
//   - viewer POST /tasks/:task_id/test-records → 403 (PermTestRecordSubmit admin+tester)
//   - admin POST → 200 (PermTestRecordSubmit admin)
//   - admin PATCH locked → 200 + code=10050 (ErrRecordLocked 业务错误信封)
//   - GET /test-record-items/:id/handoff 返 11 字段 from=test_record
package handler

import (
	"encoding/json"
	"fmt"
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
	"github.com/CPIC/promgr/internal/service/attachment"
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/testrecord"
)

func newTestRecordHandlerRouter(t *testing.T) (*gin.Engine, *gorm.DB, string, string, string) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(
		sqlite.Open(dsn),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	// 跑 SeedIfEmpty（auth + 权限码 + role_permissions + 用户）让 admin/tester/viewer 拿到正确 perms。
	// 不跑 SeedBusinessIfEmpty（避免 Phase 5 NCR seed 污染 task counts —— handler_rbac_matrix_test 失败根因）。
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	authSvc := auth.NewService(gdb, []byte("test-secret"))
	require.NoError(t, middleware.LoadActorCache(gdb))

	api := NewAPI(
		authSvc, nil, nil, &BoardAggregate{},
		nil, nil, attachment.NewService(gdb, t.TempDir(), time.Hour),
		nil, nil, testrecord.NewService(gdb, attachment.NewService(gdb, t.TempDir(), time.Hour)),
		nil,
		// Phase 6 06-01b append：report/schedule/import/sync stub services + nil infra（本测试不触这些路由）
		nil, nil, nil, nil, nil, nil, nil,
		// Phase 7 07-02 append：analytics（本测试不触 analytics 路由，传 nil）
		nil,
	)
	r := NewRouter(nil, authSvc, api, t.TempDir())

	var admin, tester, viewer model.User
	require.NoError(t, gdb.Where("username = ?", "admin").First(&admin).Error)
	require.NoError(t, gdb.Where("username = ?", "tester1").First(&tester).Error)
	require.NoError(t, gdb.Where("username = ?", "viewer").First(&viewer).Error)
	adminTok, _ := authSvc.IssueToken(admin.ID, model.RoleAdmin)
	testerTok, _ := authSvc.IssueToken(tester.ID, model.RoleTester)
	viewerTok, _ := authSvc.IssueToken(viewer.ID, model.RoleViewer)
	return r, gdb, adminTok, testerTok, viewerTok
}

// seedTestRecordPrereqs 插入 product + batch + column + task + param 链。
func seedTestRecordPrereqs(t *testing.T, gdb *gorm.DB) (batchID, taskID, paramID uint) {
	t.Helper()
	product := model.Product{Code: "P1", Name: "产品 1", Status: model.ProductStatusActive}
	require.NoError(t, gdb.Create(&product).Error)
	batch := model.Batch{Code: "P1-EVT-01", Name: "P1 EVT 01", ProductID: product.ID, Stage: model.StageEVT, Status: model.BatchStatusRunning, PlanQty: 10}
	require.NoError(t, gdb.Create(&batch).Error)
	col := model.BoardColumn{BatchID: batch.ID, Name: "测试中", SortOrder: 10}
	require.NoError(t, gdb.Create(&col).Error)
	task := model.TestTask{BatchID: batch.ID, ColumnID: col.ID, SortOrder: 10, Title: "task-1"}
	require.NoError(t, gdb.Create(&task).Error)
	usl, lsl := 5.0, 3.0
	param := model.TestParam{Code: "VOLT", Name: "电压", ParamType: model.ParamTypeNumber, USL: &usl, LSL: &lsl, Unit: "V", Required: true, SortOrder: 10}
	require.NoError(t, gdb.Create(&param).Error)
	return batch.ID, task.ID, param.ID
}

// TestSubmitTestRecord_RBACAndLockedEnvelope 覆盖 D-21 路径级 perm + D-12 锁定业务错误信封。
func TestSubmitTestRecord_RBACAndLockedEnvelope(t *testing.T) {
	r, gdb, adminTok, _, viewerTok := newTestRecordHandlerRouter(t)
	batchID, taskID, paramID := seedTestRecordPrereqs(t, gdb)

	body := fmt.Sprintf(`{"batch_id":%d,"sample_no":"S-1","items":[{"param_id":%d,"value_num":4.0,"value_text":""}]}`, batchID, paramID)

	// viewer POST → 403 (无 testrecord:submit)
	w := doReq(t, r, "POST", fmt.Sprintf("/api/v1/tasks/%d/test-records", taskID), viewerTok, body)
	assert.Equal(t, 403, w.Code, "viewer 无 testrecord:submit 必须 403")

	// admin POST → 200
	w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/tasks/%d/test-records", taskID), adminTok, body)
	require.Equal(t, 200, w.Code, "admin POST 应 200; body=%s", w.Body.String())
	var env struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	require.Equal(t, 0, env.Code, "envelope.code 必须 0")
	recordID, _ := env.Data["record_id"].(float64)
	require.NotZero(t, recordID, "data.record_id 必须非 0")
	assert.Equal(t, "OK", env.Data["result"], "全 OK → result=OK")
	assert.NotNil(t, env.Data["locked_at"], "提交后必锁")

	// admin PATCH locked record → 200 + code=10050 (业务错误信封)
	patchBody := `{"remark":"试图改"}`
	w = doReq(t, r, "PATCH", fmt.Sprintf("/api/v1/test-records/%d", uint(recordID)), adminTok, patchBody)
	require.Equal(t, 200, w.Code, "D-12 业务错误走 200 + envelope; body=%s", w.Body.String())
	var lockEnv struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &lockEnv))
	assert.Equal(t, 10050, lockEnv.Code, "已锁 record PATCH → envelope.code=10050 (CodeRecordLocked)")

	// viewer GET /test-records/:id → 200 (PermTestRecordRead 全员)
	w = doReq(t, r, "GET", fmt.Sprintf("/api/v1/test-records/%d", uint(recordID)), viewerTok, "")
	require.Equal(t, 200, w.Code, "viewer 可读; body=%s", w.Body.String())
	var detailEnv struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &detailEnv))
	rec := detailEnv.Data["record"].(map[string]interface{})
	assert.Equal(t, "S-1", rec["sample_no"])
}

// TestBuildNcrHandoffURL_HandlerReturnsElevenFields 覆盖 D-13/D-14 11 字段合同。
func TestBuildNcrHandoffURL_HandlerReturnsElevenFields(t *testing.T) {
	r, gdb, adminTok, _, _ := newTestRecordHandlerRouter(t)
	batchID, taskID, paramID := seedTestRecordPrereqs(t, gdb)

	// 提交一条 NG item
	body := fmt.Sprintf(`{"batch_id":%d,"sample_no":"S-NG","items":[{"param_id":%d,"value_num":5.5,"value_text":"","defect_code":"ELEC-OVR"}]}`, batchID, paramID)
	w := doReq(t, r, "POST", fmt.Sprintf("/api/v1/tasks/%d/test-records", taskID), adminTok, body)
	require.Equal(t, 200, w.Code, "admin POST; body=%s", w.Body.String())
	var env struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	recordID, _ := env.Data["record_id"].(float64)

	// 拿 NG item ID
	var item model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", uint(recordID)).First(&item).Error)
	require.Equal(t, model.JudgementNG, item.Judgement)

	// GET /test-record-items/:id/handoff
	w = doReq(t, r, "GET", fmt.Sprintf("/api/v1/test-record-items/%d/handoff", item.ID), adminTok, "")
	require.Equal(t, 200, w.Code, "handoff 端点; body=%s", w.Body.String())
	var handoffEnv struct {
		Data map[string]string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &handoffEnv))
	q := handoffEnv.Data
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	expected := []string{
		"from", "product_id", "batch_id", "task_id", "record_id",
		"item_id", "param_id", "defect_code", "measured_value",
		"lsl", "usl", "sample_no",
	}
	assert.ElementsMatch(t, expected, keys, "handoff 字段集合必须严格匹配 D-14 11 key")
	assert.Equal(t, "test_record", q["from"], "from 必为 test_record")
	assert.Equal(t, "ELEC-OVR", q["defect_code"])
}

// TestListTestRecordsByTaskAndBatch 覆盖 D-17 list 路由。
func TestListTestRecordsByTaskAndBatch(t *testing.T) {
	r, gdb, adminTok, _, _ := newTestRecordHandlerRouter(t)
	batchID, taskID, paramID := seedTestRecordPrereqs(t, gdb)

	body := fmt.Sprintf(`{"batch_id":%d,"sample_no":"S-L","items":[{"param_id":%d,"value_num":4.0}]}`, batchID, paramID)
	w := doReq(t, r, "POST", fmt.Sprintf("/api/v1/tasks/%d/test-records", taskID), adminTok, body)
	require.Equal(t, 200, w.Code)

	// GET /tasks/:task_id/test-records
	w = doReq(t, r, "GET", fmt.Sprintf("/api/v1/tasks/%d/test-records", taskID), adminTok, "")
	require.Equal(t, 200, w.Code)
	var env struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	items := env.Data["items"].([]interface{})
	assert.Len(t, items, 1)

	// GET /batches/:batch_id/test-records
	w = doReq(t, r, "GET", fmt.Sprintf("/api/v1/batches/%d/test-records", batchID), adminTok, "")
	require.Equal(t, 200, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	items = env.Data["items"].([]interface{})
	assert.Len(t, items, 1)
}

// keep unused symbols
var _ = time.Now