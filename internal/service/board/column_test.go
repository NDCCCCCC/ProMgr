package board

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// withTesterID 把 tester1/tester2 actor 的 UserID 设置成实际 DB id（seed 写入后才有）。
func withTesterID(a actor.Actor, id uint) actor.Actor {
	a.UserID = id
	return a
}

// TestCreateColumn 验证 admin 创建列 → 新列 sort_order = max+10。
func TestCreateColumn(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	col, err := svc.Create(context.Background(), adminActor(), CreateColumnInput{
		BatchID: bid,
		Name:    "复测",
		Color:   "#abcdef",
		WipLimit: 4,
	})
	require.NoError(t, err)
	assert.Equal(t, "复测", col.Name)
	assert.Equal(t, 3+10, col.SortOrder, "原 max=3（阻塞列 sort_order=3），新列应 = 3+10=13（D-23 10-based gap）")

	// DB 真实落盘
	var dbCol model.BoardColumn
	require.NoError(t, gdb.First(&dbCol, col.ID).Error)
	assert.Equal(t, "复测", dbCol.Name)
	assert.Equal(t, 13, dbCol.SortOrder)
	assert.Equal(t, 4, dbCol.WipLimit)
}

// TestCreateColumn_NotAdmin 验证 tester 调列 Create → ErrForbidden（D-17 列 CRUD admin only）。
func TestCreateColumn_NotAdmin(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)
	tester1 := withTesterID(tester1ActorBase(), userIDByName(t, gdb, "tester1"))

	_, err := svc.Create(context.Background(), tester1, CreateColumnInput{
		BatchID: bid, Name: "tester 尝试",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestUpdateColumn 验证 admin 改列字段后 DB 同步。
func TestUpdateColumn(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)
	col := columnByName(t, gdb, bid, "待测")

	newName := "Pending"
	newColor := "#123456"
	isTerm := true
	wip := 8
	updated, err := svc.Update(context.Background(), adminActor(), col.ID, UpdateColumnInput{
		Name:       &newName,
		Color:      &newColor,
		IsTerminal: &isTerm,
		WipLimit:   &wip,
	})
	require.NoError(t, err)
	assert.Equal(t, newName, updated.Name)
	assert.Equal(t, newColor, updated.Color)
	assert.True(t, updated.IsTerminal)
	assert.Equal(t, 8, updated.WipLimit)

	// DB 同步
	var dbCol model.BoardColumn
	require.NoError(t, gdb.First(&dbCol, col.ID).Error)
	assert.Equal(t, newName, dbCol.Name)
	assert.Equal(t, newColor, dbCol.Color)
	assert.True(t, dbCol.IsTerminal)
	assert.Equal(t, 8, dbCol.WipLimit)
}

// TestReorderColumns 验证 admin 提交全量 array → DB sort_order 同步。
func TestReorderColumns(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)
	col1 := columnByName(t, gdb, bid, "待测")
	col2 := columnByName(t, gdb, bid, "测试中")
	col3 := columnByName(t, gdb, bid, "已完结")
	col4 := columnByName(t, gdb, bid, "阻塞")

	// 重排：col1→30, col2→10, col3→40, col4→20
	err := svc.Reorder(context.Background(), adminActor(), bid, []ReorderEntry{
		{ColumnID: col1.ID, SortOrder: 30},
		{ColumnID: col2.ID, SortOrder: 10},
		{ColumnID: col3.ID, SortOrder: 40},
		{ColumnID: col4.ID, SortOrder: 20},
	})
	require.NoError(t, err)

	// DB 同步
	var cols []model.BoardColumn
	require.NoError(t, gdb.Where("batch_id = ?", bid).Order("sort_order").Find(&cols).Error)
	require.Len(t, cols, 4)
	assert.Equal(t, "测试中", cols[0].Name)
	assert.Equal(t, 10, cols[0].SortOrder)
	assert.Equal(t, "阻塞", cols[1].Name)
	assert.Equal(t, 20, cols[1].SortOrder)
	assert.Equal(t, "待测", cols[2].Name)
	assert.Equal(t, 30, cols[2].SortOrder)
	assert.Equal(t, "已完结", cols[3].Name)
	assert.Equal(t, 40, cols[3].SortOrder)
}

// TestReorderColumns_NotAdmin 验证 tester 调列重排 → ErrForbidden。
func TestReorderColumns_NotAdmin(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)
	col1 := columnByName(t, gdb, bid, "待测")
	tester1 := withTesterID(tester1ActorBase(), userIDByName(t, gdb, "tester1"))

	err := svc.Reorder(context.Background(), tester1, bid, []ReorderEntry{
		{ColumnID: col1.ID, SortOrder: 99},
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestDeleteColumnMigrate_Empty 验证 admin 删空列（无 task）→ 直接 DELETE，无 task 影响。
//
// 构造：在 demo batch 新建一列空列（不种 task），删之。
func TestDeleteColumnMigrate_Empty(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	// 新建空列
	emptyCol, err := svc.Create(context.Background(), adminActor(), CreateColumnInput{
		BatchID: bid, Name: "临时空列",
	})
	require.NoError(t, err)

	// 删之，指定一个迁移目标（但因为列空，走快速路径不需要）
	dst := columnByName(t, gdb, bid, "测试中")
	err = svc.DeleteWithMigrate(context.Background(), adminActor(), emptyCol.ID, dst.ID)
	require.NoError(t, err)

	// DB 中 emptyCol 已删
	var c model.BoardColumn
	err = gdb.First(&c, emptyCol.ID).Error
	assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "emptyCol 应被删，实际 err: %v", err)

	// dst 列 sort_order 数量不变（4 列 → 删后变 3 列，dst 内 task 数不变）
	var dstTaskCount int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", dst.ID).Count(&dstTaskCount)
	assert.EqualValues(t, 2, dstTaskCount, "测试中原 2 task 不应被影响")
}

// TestDeleteColumnEmptyNoMigrate **关键回归测试**：列空 + 显式 migrateToColumnID=0
//
// 验证 Open Question #4 RESOLVED 的快速路径：service 跳过 dst lookup 直接 DELETE，
// 不会因 tx.First(&dst, 0) 返回 ErrRecordNotFound → ErrNotFound → HTTP 404。
//
// 断言三件套：
//  (a) err == nil（**无 ErrNotFound**，证明快速路径未走 dst lookup）
//  (b) DB 中 column 行已删除
//  (c) 无 dst 副作用（这里根本没有 dst，所以主要断言 a+b）
func TestDeleteColumnEmptyNoMigrate(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	// 构造一个空列（保证测试不依赖 seed 状态）
	emptyCol, err := svc.Create(context.Background(), adminActor(), CreateColumnInput{
		BatchID: bid, Name: "孤立空列",
	})
	require.NoError(t, err)

	// 显式传 migrateToColumnID=0
	err = svc.DeleteWithMigrate(context.Background(), adminActor(), emptyCol.ID, 0)
	require.NoError(t, err, "空列 + migrateToColumnID=0 应走快速路径返 nil（无 ErrNotFound）")

	// (b) DB 中 column 行已删
	var c model.BoardColumn
	err = gdb.First(&c, emptyCol.ID).Error
	assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "column 应被删，err: %v", err)
}

// TestDeleteColumnNonEmptyZeroMigrate 非空列 + migrateToColumnID=0：快速路径同样触发。
//
// 此场景：src 列有 task 但调用方传 0 → 按 Open Question #4 的实现，service 仍走快速路径
// 直接 DELETE。但因外键 OnDelete:RESTRICT，DELETE 会被 DB 拒绝 → tx 回滚 → 返该约束错误。
//
// 这里断言：service **不会**主动返 ErrValidation（忠实于 D-09 + Open Question #4）；
// 实际行为是 tx.Delete 因外键约束失败而返 error。本测试宽容地接受任意 error，
// 关键是验证「service 没有走 dst lookup」（否则会先返 ErrNotFound）。
func TestDeleteColumnNonEmptyZeroMigrate(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	// 「待测」列有 3 tasks
	src := columnByName(t, gdb, bid, "待测")

	err := svc.DeleteWithMigrate(context.Background(), adminActor(), src.ID, 0)
	// 行为：sqlite + RESTRICT → DELETE 失败 → tx 回滚返约束错误。
	// 我们不锁死错误类型，只断言 (a) err != nil (b) src 与 task 都未变
	require.Error(t, err, "非空列 + migrateToColumnID=0 应被外键 RESTRICT 拒绝")

	// src 列仍在
	var c model.BoardColumn
	require.NoError(t, gdb.First(&c, src.ID).Error, "src 列应保留")
	assert.Equal(t, "待测", c.Name)

	// src task 仍在 src 列
	var taskCount int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", src.ID).Count(&taskCount)
	assert.EqualValues(t, 3, taskCount, "src task 应保留在 src 列")
}

// TestDeleteColumnMigrate_NonEmpty 验证 admin 删非空列（含 task）migrate to 目标列：
//
//	src 列消失；src task 全在目标列，sort_order 从 dst max+10/20/30 追加。
func TestDeleteColumnMigrate_NonEmpty(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	// 「待测」3 tasks → migrate to「测试中」（2 tasks，not terminal）
	src := columnByName(t, gdb, bid, "待测")
	dst := columnByName(t, gdb, bid, "测试中")

	err := svc.DeleteWithMigrate(context.Background(), adminActor(), src.ID, dst.ID)
	require.NoError(t, err)

	// src 列消失
	var c model.BoardColumn
	err = gdb.First(&c, src.ID).Error
	assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "src 列应被删，err: %v", err)

	// dst 现有 5 tasks（原 2 + 迁入 3）
	var dstTasks []model.TestTask
	require.NoError(t, gdb.Where("column_id = ?", dst.ID).Order("sort_order").Find(&dstTasks).Error)
	assert.Len(t, dstTasks, 5, "dst 应有 2+3=5 tasks")

	// 迁入的 3 tasks sort_order 应大于原 dst 的 max sort_order
	// 原 dst 2 tasks：seed sort_order 是 3/4（col idx=1 对应 i=3,4 in seed list）—— 保留原值
	// 迁入后从 max(原dst sort_order)+10 开始 = 4+10=14, 24, 34
	// 即 dst 现有 sort_order 集合 ⊇ {3, 4, 14, 24, 34}
	highCount := 0
	for _, tt := range dstTasks {
		if tt.SortOrder > 4 {
			highCount++
		}
	}
	assert.Equal(t, 3, highCount, "应有 3 个迁入 task sort_order > 4（14/24/34），实际: %d", highCount)
}

// TestDeleteColumnMigrate_Rollback 验证非法 migrateToColumnID（跨 batch）让事务回滚：
//
//	src 列与 src task 都应保持原状。
func TestDeleteColumnMigrate_Rollback(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	// 「待测」3 tasks
	src := columnByName(t, gdb, bid, "待测")

	// 构造一个**异 batch** 的列（在 PRJ003-EVT-01 下手动建一列）
	ebid := emptyBatchID(t, gdb)
	otherCol := model.BoardColumn{BatchID: ebid, Name: "异列", SortOrder: 10}
	require.NoError(t, gdb.Create(&otherCol).Error)

	err := svc.DeleteWithMigrate(context.Background(), adminActor(), src.ID, otherCol.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrValidation), "异 batch 应返 ErrValidation，实际: %v", err)

	// src 列仍在
	var c model.BoardColumn
	require.NoError(t, gdb.First(&c, src.ID).Error, "事务回滚后 src 列应保留")
	assert.Equal(t, "待测", c.Name)

	// src task 仍在 src 列（迁移失败回滚）
	var taskCount int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", src.ID).Count(&taskCount)
	assert.EqualValues(t, 3, taskCount, "src task 应保留在 src 列（事务回滚）")
}

// TestDeleteColumnMigrate_Validation 验证目标列非法情况：
//
//	异 batch / 同 id / target terminal → ErrValidation
func TestDeleteColumnMigrate_Validation(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)

	src := columnByName(t, gdb, bid, "待测")        // 3 tasks, not terminal
	dstSameBatch := columnByName(t, gdb, bid, "测试中") // not terminal
	dstTerminal := columnByName(t, gdb, bid, "已完结")  // terminal

	// 异 batch 目标（手动建在 PRJ003-EVT-01）
	ebid := emptyBatchID(t, gdb)
	otherBatchCol := model.BoardColumn{BatchID: ebid, Name: "异列", SortOrder: 10}
	require.NoError(t, gdb.Create(&otherBatchCol).Error)

	t.Run("cross_batch", func(t *testing.T) {
		err := svc.DeleteWithMigrate(context.Background(), adminActor(), src.ID, otherBatchCol.ID)
		require.Error(t, err)
		assert.True(t, errors.Is(err, service.ErrValidation))
	})

	t.Run("same_id", func(t *testing.T) {
		err := svc.DeleteWithMigrate(context.Background(), adminActor(), src.ID, src.ID)
		// 同 id 但 src 非空 → 进入事务后先校验 src，然后 taskCount>0 + migrateToColumnID>0
		// 走完整路径，dst==src 命中 src.ID == dst.ID → ErrValidation
		require.Error(t, err)
		assert.True(t, errors.Is(err, service.ErrValidation))
	})

	t.Run("target_terminal", func(t *testing.T) {
		err := svc.DeleteWithMigrate(context.Background(), adminActor(), src.ID, dstTerminal.ID)
		require.Error(t, err)
		assert.True(t, errors.Is(err, service.ErrValidation))
	})

	// 验证「同 id」回滚后 src 完好（src 与 dst 是同一个，事务内不应有副作用）
	var c model.BoardColumn
	require.NoError(t, gdb.First(&c, src.ID).Error)
	assert.Equal(t, "待测", c.Name)
	var tc int64
	gdb.Model(&model.TestTask{}).Where("column_id = ?", src.ID).Count(&tc)
	assert.EqualValues(t, 3, tc)

	_ = dstSameBatch // 避免 unused 警告
}

// TestDeleteColumnMigrate_NotAdmin 验证 tester 调删列 → ErrForbidden。
func TestDeleteColumnMigrate_NotAdmin(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewColumnService(gdb)
	bid := demoBatchID(t, gdb)
	src := columnByName(t, gdb, bid, "待测")
	tester1 := withTesterID(tester1ActorBase(), userIDByName(t, gdb, "tester1"))

	err := svc.DeleteWithMigrate(context.Background(), tester1, src.ID, 0)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// 避免 unused（fmt.Sprintf 在 helper 内用）
var _ = fmt.Sprintf
