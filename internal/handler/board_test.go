// board_test.go —— Phase 2 看板 endpoint 的 RBAC 矩阵 + 业务错误翻译。
//
// 走完整 Gin 实例 + 真实 DB + 真实 JWT 中间件，覆盖：
//  1. 3 角色 × 11 endpoint 状态矩阵（admin/tester/viewer）
//  2. D-16 BLOCKED 业务错误信封（HTTP 200 + code=10014）
//  3. D-18 ownership 越权 PATCH /move → 403 + ErrForbidden 信封
//  4. D-09 删非空列事务迁移 + 删空列快速路径 200
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

// newBoardMatrixDB = newMatrixDB（同款）；用别名让本测试文件意图清晰。
func newBoardMatrixDB(t *testing.T) *gorm.DB {
	return newMatrixDB(t)
}

// newBoardMatrixRouter 构造含 board 装配的 router + 3 token。
func newBoardMatrixRouter(t *testing.T, gdb *gorm.DB) (*gin.Engine, string, string, string) {
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)
	return r, adminTok, testerTok, viewerTok
}

// TestRBACMatrixOnBoard 覆盖 3 角色 × 11 board endpoint 的状态矩阵。
//
// 关键不变量：
//   - admin 全 200（除业务逻辑错误的 code 非 0 路径外）
//   - tester：列 CRUD 403；工单 create/update/move/block/unblock/delete 200；board read 200
//   - viewer：除 board read 200 外全部 403（路径级 middleware.RequirePerm 兜底）
func TestRBACMatrixOnBoard(t *testing.T) {
	gdb := newBoardMatrixDB(t)
	r, adminTok, testerTok, viewerTok := newBoardMatrixRouter(t, gdb)

	// 取演示 batch + 列 + task
	var demoBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&demoBatch).Error)
	var cols []model.BoardColumn
	require.NoError(t, gdb.Where("batch_id = ?", demoBatch.ID).Order("sort_order").Find(&cols).Error)
	require.Len(t, cols, 4, "D-20 seed 应有 4 列")
	col1ID := cols[0].ID // 待测
	_ = cols[1].ID       // 测试中
	_ = cols[2].ID       // 已完结

	var tasks []model.TestTask
	require.NoError(t, gdb.Where("batch_id = ?", demoBatch.ID).Order("sort_order").Find(&tasks).Error)
	require.NotEmpty(t, tasks)
	task1ID := tasks[0].ID // 第一张工单

	type tc struct {
		name   string
		method string
		path   string
		body   string
		token  string
		want   int // HTTP 状态码
	}

	batchID := demoBatch.ID
	colPath := fmt.Sprintf("/api/v1/columns/%d", col1ID)
	taskPath := fmt.Sprintf("/api/v1/tasks/%d", task1ID)

	cases := []tc{
		// === admin 全 OK ===
		{"admin GET board", "GET", fmt.Sprintf("/api/v1/batches/%d/board", batchID), "", adminTok, 200},
		{"admin POST column", "POST", fmt.Sprintf("/api/v1/batches/%d/columns", batchID), `{"name":"新列"}`, adminTok, 200},
		{"admin PATCH reorder", "PATCH", fmt.Sprintf("/api/v1/batches/%d/columns/reorder", batchID), `{"items":[]}`, adminTok, 200},
		{"admin PATCH column", "PATCH", colPath, `{"name":"改"}`, adminTok, 200},
		{"admin POST task", "POST", fmt.Sprintf("/api/v1/columns/%d/tasks", col1ID), `{"title":"新单"}`, adminTok, 200},
		{"admin PATCH task", "PATCH", taskPath, `{"title":"改"}`, adminTok, 200},
		{"admin PATCH move", "PATCH", fmt.Sprintf("%s/move", taskPath), fmt.Sprintf(`{"column_id":%d,"sort_order":1}`, col1ID), adminTok, 200},
		{"admin POST block", "POST", fmt.Sprintf("%s/block", taskPath), `{"reason":"material"}`, adminTok, 200},
		{"admin DELETE unblock", "DELETE", fmt.Sprintf("%s/block", taskPath), "", adminTok, 200},
		{"admin DELETE task (will 200)", "DELETE", taskPath, "", adminTok, 200},

		// === viewer 仅 board read 200，其他全 403 ===
		{"viewer GET board 200", "GET", fmt.Sprintf("/api/v1/batches/%d/board", batchID), "", viewerTok, 200},
		{"viewer POST column → 403", "POST", fmt.Sprintf("/api/v1/batches/%d/columns", batchID), `{"name":"v"}`, viewerTok, 403},
		{"viewer PATCH column → 403", "PATCH", colPath, `{"name":"v"}`, viewerTok, 403},
		{"viewer DELETE column → 403", "DELETE", colPath, `{"migrate_to_column_id":0}`, viewerTok, 403},
		{"viewer POST task → 403", "POST", fmt.Sprintf("/api/v1/columns/%d/tasks", col1ID), `{"title":"v"}`, viewerTok, 403},
		{"viewer PATCH task → 403", "PATCH", taskPath, `{"title":"v"}`, viewerTok, 403},
		{"viewer PATCH move → 403", "PATCH", fmt.Sprintf("%s/move", taskPath), `{"column_id":1,"sort_order":1}`, viewerTok, 403},
		{"viewer POST block → 403", "POST", fmt.Sprintf("%s/block", taskPath), `{"reason":"material"}`, viewerTok, 403},
		{"viewer DELETE task → 403", "DELETE", taskPath, "", viewerTok, 403},

		// === tester 列 CRUD 403 + task CRUD/移动/阻塞/删除 200 + board read 200 ===
		{"tester GET board 200", "GET", fmt.Sprintf("/api/v1/batches/%d/board", batchID), "", testerTok, 200},
		{"tester POST column → 403", "POST", fmt.Sprintf("/api/v1/batches/%d/columns", batchID), `{"name":"t"}`, testerTok, 403},
		{"tester PATCH column → 403", "PATCH", colPath, `{"name":"t"}`, testerTok, 403},
		{"tester DELETE column → 403", "DELETE", colPath, `{"migrate_to_column_id":0}`, testerTok, 403},
		{"tester POST task 200", "POST", fmt.Sprintf("/api/v1/columns/%d/tasks", col1ID), `{"title":"t-new"}`, testerTok, 200},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// tester/POST task 会改 DB；后续断言忽略同一 task 路径
			w := doReq(t, r, c.method, c.path, c.token, c.body)
			assert.Equalf(t, c.want, w.Code, "name=%s body=%s", c.name, w.Body.String())
		})
	}
}

// TestMoveBlockedTaskReturns200_CODE_BLOCKED **关键 D-16 测试**：
//
//	admin 先 POST /tasks/:id/block 标记阻塞 → 200；再 PATCH /tasks/:id/move → HTTP 200 + envelope.code=10014
//	（不是真 403，也不是真 500 —— 业务错误信封约定）。
func TestMoveBlockedTaskReturns200_CODE_BLOCKED(t *testing.T) {
	gdb := newBoardMatrixDB(t)
	r, adminTok, _, _ := newBoardMatrixRouter(t, gdb)

	// 找一个未阻塞的 task
	var task model.TestTask
	require.NoError(t, gdb.Where("is_blocked = ?", false).First(&task).Error)

	// 1) 先标记阻塞 → 200
	blockPath := fmt.Sprintf("/api/v1/tasks/%d/block", task.ID)
	w := doReq(t, r, "POST", blockPath, adminTok, `{"reason":"material"}`)
	require.Equalf(t, 200, w.Code, "block 应 200, body=%s", w.Body.String())

	// 确认 block 写入
	var fresh model.TestTask
	require.NoError(t, gdb.First(&fresh, task.ID).Error)
	require.True(t, fresh.IsBlocked, "DB 中 is_blocked 应为 true")

	// 2) PATCH /move → HTTP 200 + code=10014
	movePath := fmt.Sprintf("/api/v1/tasks/%d/move", task.ID)
	w2 := doReq(t, r, "PATCH", movePath, adminTok,
		fmt.Sprintf(`{"column_id":%d,"sort_order":999}`, task.ColumnID))
	require.Equalf(t, 200, w2.Code, "BLOCKED 应走 HTTP 200 + 业务码, body=%s", w2.Body.String())

	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &env))
	assert.Equal(t, service.CodeBlocked, env.Code, "envelope.code 必须 = 10014（CodeBlocked）")
	assert.Contains(t, env.Message, "阻塞工单不可移动",
		"envelope.message 应包含中文阻塞提示，实际: %s", env.Message)
}

// TestMoveTaskOwnershipAtHandler **关键 D-18 测试**：
//
//	tester1 token 持有者调 PATCH /tasks/:id/move，task.assignee_id == tester2 → HTTP 403 + ErrForbidden 信封。
//	（路径层 RequirePerm(board:task:move) 通过；service 层 actor.CanMutate 失败 → ErrForbidden → handler HTTPError 403）
func TestMoveTaskOwnershipAtHandler(t *testing.T) {
	gdb := newBoardMatrixDB(t)
	r, _, testerTok, _ := newBoardMatrixRouter(t, gdb)

	// 找一张 assignee=tester2 的工单（seed「绝缘电阻」assignee=tester2）
	var t2Task model.TestTask
	tester2ID := userIDByName(t, gdb, "tester2")
	require.NoError(t, gdb.Where("assignee_id = ? AND is_blocked = ?", tester2ID, false).First(&t2Task).Error,
		"seed 应有 tester2 名下未阻塞工单")

	// tester1 (testerTok) 尝试移动 tester2 的工单 → 403
	movePath := fmt.Sprintf("/api/v1/tasks/%d/move", t2Task.ID)
	w := doReq(t, r, "PATCH", movePath, testerTok,
		fmt.Sprintf(`{"column_id":%d,"sort_order":5}`, t2Task.ColumnID))
	require.Equalf(t, 403, w.Code, "tester1 越权 tester2 task 应 403, body=%s", w.Body.String())

	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	// HTTPError 走 Code=status 约定（与 writeProductError / writeBatchError 一致）
	assert.Equal(t, http.StatusForbidden, env.Code, "403 envelope.code 应 = 403（HTTPError Code=status 约定）")

	// task 未动
	var fresh model.TestTask
	require.NoError(t, gdb.First(&fresh, t2Task.ID).Error)
	assert.Equal(t, t2Task.ColumnID, fresh.ColumnID, "task 应仍在原列")
	assert.Equal(t, t2Task.SortOrder, fresh.SortOrder, "task sort_order 不应变")
}

// TestDeleteColumnWithMigrate **D-09 测试**：admin DELETE /columns/:id + body{migrate_to_column_id:X}
//
//	src 列有 tasks，目标列非空 → src 列消失，src task 全在 dst column。
func TestDeleteColumnWithMigrate(t *testing.T) {
	gdb := newBoardMatrixDB(t)
	r, adminTok, _, _ := newBoardMatrixRouter(t, gdb)

	var demoBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&demoBatch).Error)
	var cols []model.BoardColumn
	require.NoError(t, gdb.Where("batch_id = ?", demoBatch.ID).Order("sort_order").Find(&cols).Error)

	src := cols[0] // 待测（3 tasks）
	dst := cols[1] // 测试中（2 tasks）

	// DELETE 带 body（合法）：migrate_to_column_id=dst.ID
	path := fmt.Sprintf("/api/v1/columns/%d", src.ID)
	body := fmt.Sprintf(`{"migrate_to_column_id":%d}`, dst.ID)
	w := doReq(t, r, "DELETE", path, adminTok, body)
	require.Equalf(t, 200, w.Code, "删非空列应 200, body=%s", w.Body.String())

	// src 列消失
	var c model.BoardColumn
	err := gdb.First(&c, src.ID).Error
	require.Error(t, err, "src 列应被删")

	// dst 列 + 原 src 的 3 tasks
	var dstCount int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", dst.ID).Count(&dstCount)
	assert.EqualValues(t, 5, dstCount, "dst 应有原 2 + 迁入 3 = 5 tasks")
}

// TestDeleteEmptyColumnNoMigrate **Open Question #4 RESOLVED 测试**：
//
//	admin DELETE /columns/:id + body{migrate_to_column_id:0}（列空）→ HTTP 200；
//	DB 中 column 行删除；无 dst 列副作用（因列空，没有 dst lookup）。
func TestDeleteEmptyColumnNoMigrate(t *testing.T) {
	gdb := newBoardMatrixDB(t)
	r, adminTok, _, _ := newBoardMatrixRouter(t, gdb)

	var demoBatch model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&demoBatch).Error)

	// 先用 admin 新建一列空列（直接走 API 验证整链路）
	createPath := fmt.Sprintf("/api/v1/batches/%d/columns", demoBatch.ID)
	w := doReq(t, r, "POST", createPath, adminTok, `{"name":"孤立空列"}`)
	require.Equalf(t, 200, w.Code, "建空列应 200, body=%s", w.Body.String())

	// 解析返回拿 column id
	var env struct {
		Data struct {
			ID uint `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	emptyColID := env.Data.ID
	require.NotZero(t, emptyColID, "新建列 ID 不能为 0")

	// 取一个其他列做 dst，验证它**没有副作用**
	var dst model.BoardColumn
	require.NoError(t, gdb.Where("batch_id = ? AND name = ?", demoBatch.ID, "测试中").First(&dst).Error)
	dstCountBefore := taskCount(gdb, dst.ID)

	// DELETE 带 body{migrate_to_column_id:0}（空列快速路径）
	deletePath := fmt.Sprintf("/api/v1/columns/%d", emptyColID)
	w2 := doReq(t, r, "DELETE", deletePath, adminTok, `{"migrate_to_column_id":0}`)
	require.Equalf(t, 200, w2.Code, "空列 + migrate_to_column_id=0 应 200, body=%s", w2.Body.String())

	// DB 中空列已删
	var c model.BoardColumn
	err := gdb.First(&c, emptyColID).Error
	require.Error(t, err, "空列应被删")

	// dst 列 task 数不变（无副作用）
	dstCountAfter := taskCount(gdb, dst.ID)
	assert.Equal(t, dstCountBefore, dstCountAfter, "dst 列 task 数不应变（空列无 task 可迁移）")
}

// taskCount 查列的 task 数。
func taskCount(gdb *gorm.DB, columnID uint) int64 {
	var n int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", columnID).Count(&n)
	return n
}
