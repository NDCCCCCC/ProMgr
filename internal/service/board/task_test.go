package board

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

// taskByTitle 在 demo batch 找指定 title 的 task。
func taskByTitle(t *testing.T, gdb *gorm.DB, title string) model.TestTask {
	t.Helper()
	var task model.TestTask
	require.NoError(t, gdb.Where("title = ?", title).First(&task).Error)
	return task
}

// TestCreateTask 验证 admin 创建工单 → sort_order = 列 max+10。
func TestCreateTask(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col := columnByName(t, gdb, bid, "待测") // 已有 3 tasks (sort_order 0/1/2)

	assignee := userIDByName(t, gdb, "tester1")
	task, err := svc.Create(context.Background(), adminActor(), CreateTaskInput{
		ColumnID:   col.ID,
		Title:      "新单",
		Priority:   model.TaskPriorityHigh,
		AssigneeID: &assignee,
	})
	require.NoError(t, err)
	assert.Equal(t, "新单", task.Title)
	assert.Equal(t, 2+10, task.SortOrder, "原 max=2，新单应 = 2+10=12")

	// DB 真实落盘
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, task.ID).Error)
	assert.Equal(t, col.ID, dbTask.ColumnID)
	assert.Equal(t, "新单", dbTask.Title)
	assert.Equal(t, 12, dbTask.SortOrder)
	assert.Equal(t, model.TaskPriorityHigh, dbTask.Priority)
	require.NotNil(t, dbTask.AssigneeID)
	assert.Equal(t, assignee, *dbTask.AssigneeID)
}

// TestCreateTask_NotAdmin 验证 viewer 调创建工单 → ErrForbidden（D-17：viewer 无 TaskWrite）。
func TestCreateTask_NotAdmin(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col := columnByName(t, gdb, bid, "待测")

	_, err := svc.Create(context.Background(), viewerActorForTest(), CreateTaskInput{
		ColumnID: col.ID, Title: "viewer 不行",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestMoveTask 验证 admin 移动 task 到新列 + sort_order → DB 同步。
func TestMoveTask(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col1 := columnByName(t, gdb, bid, "待测")
	col2 := columnByName(t, gdb, bid, "测试中")
	src := taskByTitle(t, gdb, "电源纹波测试") // tester1 名下，待测列

	moved, err := svc.MoveTask(context.Background(), adminActor(), MoveTaskInput{
		TaskID: src.ID, ColumnID: col2.ID, SortOrder: 5,
	})
	require.NoError(t, err)
	assert.Equal(t, col2.ID, moved.ColumnID)

	// DB 同步（sort_order 被 renumber 成 10-based contiguous：col2 原 2 task + 新 task）
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, src.ID).Error)
	assert.Equal(t, col2.ID, dbTask.ColumnID)
	assert.Greater(t, dbTask.SortOrder, 0, "renumber 后 sort_order 应 > 0")

	// 原列应少一个 task
	var col1Count int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", col1.ID).Count(&col1Count)
	assert.EqualValues(t, 2, col1Count, "原列应剩 2 task")
}

// TestMoveTask_Idempotent **关键 D-13**：连续 PATCH 同 payload → 第二次不写库（UpdatedAt 不变）。
func TestMoveTask_Idempotent(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col1 := columnByName(t, gdb, bid, "待测")
	src := taskByTitle(t, gdb, "电源纹波测试")

	// 第一次移动到 col1 sort_order=99（明确改位置，触发 renumber）
	first, err := svc.MoveTask(context.Background(), adminActor(), MoveTaskInput{
		TaskID: src.ID, ColumnID: col1.ID, SortOrder: 99,
	})
	require.NoError(t, err)
	firstUpdated := first.UpdatedAt

	// 等一秒确保时间戳精度（sqlite 秒级）
	time.Sleep(1100 * time.Millisecond)

	// 第二次：payload == (first.ColumnID, first.SortOrder) → 幂等不写库
	second, err := svc.MoveTask(context.Background(), adminActor(), MoveTaskInput{
		TaskID: src.ID, ColumnID: first.ColumnID, SortOrder: first.SortOrder,
	})
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)
	assert.Equal(t, first.ColumnID, second.ColumnID)
	assert.Equal(t, first.SortOrder, second.SortOrder)

	// 关键：UpdatedAt 未变（证明未写库）
	assert.True(t, !second.UpdatedAt.After(firstUpdated),
		"幂等路径不应写库：first=%v second=%v", firstUpdated, second.UpdatedAt)

	// DB 中 UpdatedAt 与 first 一致
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, src.ID).Error)
	assert.True(t, !dbTask.UpdatedAt.After(firstUpdated),
		"DB UpdatedAt 应未变（幂等）：first=%v db=%v", firstUpdated, dbTask.UpdatedAt)
}

// TestMoveBlockedTaskRejected **关键 D-16**：阻塞 task 移动 → ErrBlocked。
func TestMoveBlockedTaskRejected(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col1 := columnByName(t, gdb, bid, "待测")
	blocked := taskByTitle(t, gdb, "高低温循环") // seed 显式 is_blocked=true

	_, err := svc.MoveTask(context.Background(), adminActor(), MoveTaskInput{
		TaskID: blocked.ID, ColumnID: col1.ID, SortOrder: 50,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrBlocked),
		"is_blocked=true 应返 ErrBlocked（D-16），实际: %v", err)

	// task 仍在原列（移动被拒）
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, blocked.ID).Error)
	assert.True(t, dbTask.IsBlocked)
}

// TestMoveTaskOwnership **关键 D-18**：tester 移他人工单 → ErrForbidden；
// tester 移自己工单 → OK。
func TestMoveTaskOwnership(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col1 := columnByName(t, gdb, bid, "待测")
	col2 := columnByName(t, gdb, bid, "测试中")

	tester1ID := userIDByName(t, gdb, "tester1")
	tester1 := withTesterID(tester1ActorBase(), tester1ID)

	// seed：「电源纹波测试」assignee=tester1；「绝缘电阻」assignee=tester2
	t1Task := taskByTitle(t, gdb, "电源纹波测试")
	t2Task := taskByTitle(t, gdb, "绝缘电阻")

	// tester1 移自己 → OK
	_, err := svc.MoveTask(context.Background(), tester1, MoveTaskInput{
		TaskID: t1Task.ID, ColumnID: col2.ID, SortOrder: 5,
	})
	require.NoError(t, err, "tester 移自己工单应成功")

	// tester1 移 tester2 工单 → ErrForbidden
	_, err = svc.MoveTask(context.Background(), tester1, MoveTaskInput{
		TaskID: t2Task.ID, ColumnID: col2.ID, SortOrder: 5,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"tester 移他人工单应 ErrForbidden，实际: %v", err)

	// tester2 工单未动
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, t2Task.ID).Error)
	assert.Equal(t, col1.ID, dbTask.ColumnID, "被拒后 task 应仍在原列")
}

// TestMoveTaskAdminBypass 验证 admin 移任意 tester 的工单 → OK（D-18 admin 旁路）。
func TestMoveTaskAdminBypass(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	col2 := columnByName(t, gdb, bid, "测试中")
	t2Task := taskByTitle(t, gdb, "绝缘电阻") // tester2 名下

	moved, err := svc.MoveTask(context.Background(), adminActor(), MoveTaskInput{
		TaskID: t2Task.ID, ColumnID: col2.ID, SortOrder: 5,
	})
	require.NoError(t, err)
	assert.Equal(t, col2.ID, moved.ColumnID)
}

// TestMoveTaskCrossBatchRejected 验证 admin 移 task 到异 batch 列 → ErrValidation。
func TestMoveTaskCrossBatchRejected(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	bid := demoBatchID(t, gdb)
	src := taskByTitle(t, gdb, "电源纹波测试")

	// 在异 batch (PRJ003-EVT-01) 下手动建一列
	ebid := emptyBatchID(t, gdb)
	otherCol := model.BoardColumn{BatchID: ebid, Name: "异列", SortOrder: 10}
	require.NoError(t, gdb.Create(&otherCol).Error)

	_, err := svc.MoveTask(context.Background(), adminActor(), MoveTaskInput{
		TaskID: src.ID, ColumnID: otherCol.ID, SortOrder: 5,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrValidation),
		"跨 batch 移动应 ErrValidation，实际: %v", err)

	// task 仍在原 batch / 列
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, src.ID).Error)
	assert.Equal(t, bid, dbTask.BatchID, "task 应保留原 batch")
}

// TestBlockTask 验证 admin 标记阻塞 → DB is_blocked=true。
func TestBlockTask(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	src := taskByTitle(t, gdb, "电源纹波测试") // 未阻塞

	blocked, err := svc.BlockTask(context.Background(), adminActor(), src.ID,
		string(BlockReasonMaterial), "缺料 200 颗")
	require.NoError(t, err)
	assert.True(t, blocked.IsBlocked)
	assert.Equal(t, string(BlockReasonMaterial), blocked.BlockReason)
	assert.Equal(t, "缺料 200 颗", blocked.BlockNote)

	// DB 同步
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, src.ID).Error)
	assert.True(t, dbTask.IsBlocked)
	assert.Equal(t, "material", dbTask.BlockReason)
}

// TestBlockTaskOtherRequiresNote **关键 D-06**：reason=other + note="" → ErrValidation。
func TestBlockTaskOtherRequiresNote(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	src := taskByTitle(t, gdb, "电源纹波测试")

	// reason=other + note="" → 拒绝
	_, err := svc.BlockTask(context.Background(), adminActor(), src.ID,
		string(BlockReasonOther), "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrValidation),
		"reason=other + note 空应 ErrValidation，实际: %v", err)

	// reason=other + note 非空 → OK
	_, err = svc.BlockTask(context.Background(), adminActor(), src.ID,
		string(BlockReasonOther), "供应商断供")
	require.NoError(t, err)

	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, src.ID).Error)
	assert.True(t, dbTask.IsBlocked)
	assert.Equal(t, "other", dbTask.BlockReason)
	assert.Equal(t, "供应商断供", dbTask.BlockNote)
}

// TestBlockTaskInvalidReason 验证非白名单 reason → ErrInvalidBlockReason。
func TestBlockTaskInvalidReason(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	src := taskByTitle(t, gdb, "电源纹波测试")

	_, err := svc.BlockTask(context.Background(), adminActor(), src.ID,
		"not_a_real_reason", "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidBlockReason),
		"非白名单 reason 应 ErrInvalidBlockReason，实际: %v", err)
}

// TestUnblockTask 验证 unblock 后 is_blocked=false。
func TestUnblockTask(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	src := taskByTitle(t, gdb, "高低温循环") // seed 已 is_blocked=true

	// 先断言初始阻塞
	var before model.TestTask
	require.NoError(t, gdb.First(&before, src.ID).Error)
	require.True(t, before.IsBlocked, "初始应阻塞")

	// unblock
	unblocked, err := svc.UnblockTask(context.Background(), adminActor(), src.ID)
	require.NoError(t, err)
	assert.False(t, unblocked.IsBlocked)
	assert.Empty(t, unblocked.BlockReason)
	assert.Empty(t, unblocked.BlockNote)
}

// TestDeleteTask 验证 admin 删 task → DB 消失。
func TestDeleteTask(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	src := taskByTitle(t, gdb, "外观检验") // viewer 名下，已完结列

	err := svc.Delete(context.Background(), adminActor(), src.ID)
	require.NoError(t, err)

	// DB 消失
	var dbTask model.TestTask
	err = gdb.First(&dbTask, src.ID).Error
	assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "task 应被删，err: %v", err)
}

// TestDeleteTask_NotAdmin 验证 viewer 调删 task → ErrForbidden。
func TestDeleteTask_NotAdmin(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	src := taskByTitle(t, gdb, "电源纹波测试")

	err := svc.Delete(context.Background(), viewerActorForTest(), src.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestUpdateTaskOwnership **安全审计 T-2**：tester 改自己工单 OK；改他人工单 → ErrForbidden。
func TestUpdateTaskOwnership(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	tester1ID := userIDByName(t, gdb, "tester1")
	tester1 := withTesterID(tester1ActorBase(), tester1ID)
	t1Task := taskByTitle(t, gdb, "电源纹波测试") // tester1 名下
	t2Task := taskByTitle(t, gdb, "绝缘电阻")     // tester2 名下

	// tester1 改自己 → OK
	title := "tester1 改的标题"
	updated, err := svc.Update(context.Background(), tester1, t1Task.ID, UpdateTaskInput{Title: &title})
	require.NoError(t, err)
	assert.Equal(t, title, updated.Title)

	// tester1 改 tester2 工单 → ErrForbidden
	otherTitle := "越权改写"
	_, err = svc.Update(context.Background(), tester1, t2Task.ID, UpdateTaskInput{Title: &otherTitle})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"tester 改他人工单应 ErrForbidden，实际: %v", err)

	// tester2 工单标题未变
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, t2Task.ID).Error)
	assert.Equal(t, t2Task.Title, dbTask.Title, "被拒后他人工单不应被改")
}

// TestBlockTaskOwnership **安全审计 T-2**：tester 阻塞自己工单 OK；阻塞他人工单 → ErrForbidden。
func TestBlockTaskOwnership(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	tester1ID := userIDByName(t, gdb, "tester1")
	tester1 := withTesterID(tester1ActorBase(), tester1ID)
	t1Task := taskByTitle(t, gdb, "电源纹波测试") // tester1 名下
	t2Task := taskByTitle(t, gdb, "绝缘电阻")     // tester2 名下

	// tester1 阻塞自己 → OK
	blocked, err := svc.BlockTask(context.Background(), tester1, t1Task.ID,
		string(BlockReasonMaterial), "缺料")
	require.NoError(t, err)
	assert.True(t, blocked.IsBlocked)

	// tester1 阻塞 tester2 工单 → ErrForbidden
	_, err = svc.BlockTask(context.Background(), tester1, t2Task.ID,
		string(BlockReasonMaterial), "越权阻塞")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"tester 阻塞他人工单应 ErrForbidden，实际: %v", err)

	// tester2 工单未被阻塞
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, t2Task.ID).Error)
	assert.False(t, dbTask.IsBlocked, "被拒后他人工单不应被阻塞")
}

// TestUnblockTaskOwnership **安全审计 T-2**：非 owner 解除他人阻塞 → ErrForbidden；owner OK。
func TestUnblockTaskOwnership(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	tester1ID := userIDByName(t, gdb, "tester1")
	tester2ID := userIDByName(t, gdb, "tester2")
	tester1 := withTesterID(tester1ActorBase(), tester1ID)
	tester2 := withTesterID(tester2ActorBase(), tester2ID)
	t2Task := taskByTitle(t, gdb, "绝缘电阻") // tester2 名下

	// admin 先把 tester2 工单阻塞
	_, err := svc.BlockTask(context.Background(), adminActor(), t2Task.ID,
		string(BlockReasonMaterial), "缺料")
	require.NoError(t, err)

	// tester1（非 owner）解除 tester2 的阻塞 → ErrForbidden
	_, err = svc.UnblockTask(context.Background(), tester1, t2Task.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"非 owner 解除他人阻塞应 ErrForbidden，实际: %v", err)

	// tester2（owner）解除自己工单的阻塞 → OK
	unblocked, err := svc.UnblockTask(context.Background(), tester2, t2Task.ID)
	require.NoError(t, err)
	assert.False(t, unblocked.IsBlocked)
}

// TestDeleteTaskOwnership **安全审计 T-2**：tester 删自己工单 OK；删他人工单 → ErrForbidden。
func TestDeleteTaskOwnership(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewTaskService(gdb)
	tester1ID := userIDByName(t, gdb, "tester1")
	tester1 := withTesterID(tester1ActorBase(), tester1ID)
	t1Task := taskByTitle(t, gdb, "电源纹波测试") // tester1 名下
	t2Task := taskByTitle(t, gdb, "绝缘电阻")     // tester2 名下

	// tester1 删 tester2 工单 → ErrForbidden（最严重路径，先测）
	err := svc.Delete(context.Background(), tester1, t2Task.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"tester 删他人工单应 ErrForbidden，实际: %v", err)

	// tester2 工单仍在
	var dbTask model.TestTask
	require.NoError(t, gdb.First(&dbTask, t2Task.ID).Error, "被拒后他人工单不应被删")

	// tester1 删自己工单 → OK
	err = svc.Delete(context.Background(), tester1, t1Task.ID)
	require.NoError(t, err)
	err = gdb.First(&dbTask, t1Task.ID).Error
	assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "自己的工单应被删，err: %v", err)
}
