package board

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// newBoardSvcDB 建 sqlite 内存库 + Migrate + SeedIfEmpty + SeedBusinessIfEmpty。
//
// 与 handler 的 newMatrixDB 同款，但放在 service 包内：service 单测**不能**引 gin
// （scripts/check_layering.sh 守卫），所以本 helper 只用 gorm + db 包。
func newBoardSvcDB(t *testing.T) *gorm.DB {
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

// 全 perms（14）— 用于构造 admin actor，确保所有路径级权限码都通过。
func allPermsForTest() []string {
	return append([]string{}, model.AllPermCodes...)
}

// tester perms（Phase 2 D-17：列 CRUD 不给；工单写/移/删 + 看板读给）。
func testerPermsForTest() []string {
	return []string{
		model.PermUserRead,
		model.PermProductRead, model.PermProductWrite,
		model.PermBatchRead, model.PermBatchWrite, model.PermBatchDetail,
		model.PermBoardRead,
		model.PermBoardTaskWrite,
		model.PermBoardTaskMove,
		model.PermBoardTaskDelete,
	}
}

// viewer perms（仅读）。
func viewerPermsForTest() []string {
	return []string{
		model.PermUserRead,
		model.PermProductRead,
		model.PermBatchRead, model.PermBatchDetail,
		model.PermBoardRead,
	}
}

// adminActor 构造一个拥有全部 perms 的 admin actor（UserID 1，与 seed admin 一致）。
func adminActor() actor.Actor {
	return actor.FromPerms(1, "admin", model.RoleAdmin, allPermsForTest())
}

// tester1Actor 构造 tester1（UserID 来自 seed），仅业务 perms。
//
// userID 在每个测试里通过 tester1UserID(t, gdb) 反查并替换。
func tester1ActorBase() actor.Actor {
	return actor.FromPerms(0, "tester1", model.RoleTester, testerPermsForTest())
}

// tester2Actor 同款。
func tester2ActorBase() actor.Actor {
	return actor.FromPerms(0, "tester2", model.RoleTester, testerPermsForTest())
}

// viewerActor 同款（无任何写 perm）。
func viewerActorForTest() actor.Actor {
	return actor.FromPerms(4, "viewer", model.RoleViewer, viewerPermsForTest())
}

// userIDByName 反查 user id（seed 写入后才有）。
func userIDByName(t *testing.T, gdb *gorm.DB, name string) uint {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", name).First(&u).Error)
	return u.ID
}

// columnByName 从 demo batch 找指定 name 的列。
func columnByName(t *testing.T, gdb *gorm.DB, batchID uint, name string) model.BoardColumn {
	t.Helper()
	var col model.BoardColumn
	require.NoError(t, gdb.Where("batch_id = ? AND name = ?", batchID, name).First(&col).Error)
	return col
}

// demoBatchID 返回 PRJ001-EVT-01 的 ID。
func demoBatchID(t *testing.T, gdb *gorm.DB) uint {
	t.Helper()
	var b model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ001-EVT-01").First(&b).Error)
	return b.ID
}

// emptyBatchID 返回 PRJ003-EVT-01（演示 D-20 没注入任何 column/task）的 ID。
func emptyBatchID(t *testing.T, gdb *gorm.DB) uint {
	t.Helper()
	var b model.Batch
	require.NoError(t, gdb.Where("code = ?", "PRJ003-EVT-01").First(&b).Error)
	return b.ID
}

// TestGetBoard_SeededBatch 验证 admin 看 PRJ001-EVT-01 时返 4 列，每列 task 数符合 seed 分布。
func TestGetBoard_SeededBatch(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewBoardService(gdb)
	bid := demoBatchID(t, gdb)

	cols, err := svc.GetBoard(context.Background(), adminActor(), bid)
	require.NoError(t, err)
	require.Len(t, cols, 4, "D-20 seed 应种 4 列")

	// 顺序：待测(0) / 测试中(1) / 已完结(2) / 阻塞(3)
	assert.Equal(t, "待测", cols[0].Name)
	assert.Equal(t, "测试中", cols[1].Name)
	assert.Equal(t, "已完结", cols[2].Name)
	assert.Equal(t, "阻塞", cols[3].Name)

	// sort_order 递增
	for i := 1; i < len(cols); i++ {
		assert.Greater(t, cols[i].SortOrder, cols[i-1].SortOrder,
			"cols[%d].SortOrder 应大于 cols[%d]", i, i-1)
	}

	// task 分布：待测=3 / 测试中=2 / 已完结=1 / 阻塞=2
	assert.Len(t, cols[0].Tasks, 3, "待测列 3 tasks")
	assert.Len(t, cols[1].Tasks, 2, "测试中列 2 tasks")
	assert.Len(t, cols[2].Tasks, 1, "已完结列 1 task")
	assert.Len(t, cols[3].Tasks, 2, "阻塞列 2 tasks")

	// 校验 is_terminal 标志（D-15）：仅「已完结」是 terminal
	assert.False(t, cols[0].IsTerminal)
	assert.False(t, cols[1].IsTerminal)
	assert.True(t, cols[2].IsTerminal)
	assert.False(t, cols[3].IsTerminal)

	// 校验阻塞列含 1 张 is_blocked=true（seed 显式种的「高低温循环」）
	var blocked int
	for _, task := range cols[3].Tasks {
		if task.IsBlocked {
			blocked++
		}
	}
	assert.Equal(t, 1, blocked, "阻塞列应有 1 张 is_blocked=true")
}

// TestGetBoard_EmptyBatch 验证空批次返 0 列（不是错误）。
func TestGetBoard_EmptyBatch(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewBoardService(gdb)
	bid := emptyBatchID(t, gdb)

	cols, err := svc.GetBoard(context.Background(), adminActor(), bid)
	require.NoError(t, err)
	assert.Empty(t, cols, "PRJ003-EVT-01 无列：返空切片")
}

// TestGetBoard_NoPerm 验证 actor 不带 PermBoardRead → ErrForbidden。
func TestGetBoard_NoPerm(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewBoardService(gdb)
	bid := demoBatchID(t, gdb)

	// 构造一个 admin 但 perms 为空（极端 viewer：完全无 perm）
	noPermActor := actor.FromPerms(99, "noperm", model.RoleViewer, nil)
	_, err := svc.GetBoard(context.Background(), noPermActor, bid)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"无 PermBoardRead 应返 ErrForbidden，实际: %v", err)
}

// TestGetBoard_BatchNotFound 验证 batchID 不存在 → ErrNotFound。
func TestGetBoard_BatchNotFound(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewBoardService(gdb)

	_, err := svc.GetBoard(context.Background(), adminActor(), 99999)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNotFound),
		"batch 不存在应返 ErrNotFound，实际: %v", err)
}

// TestGetBoard_ViewerCanRead 验证 viewer（带 PermBoardRead）也能读 → D-17 路径级 admin/tester/viewer 全员可读。
func TestGetBoard_ViewerCanRead(t *testing.T) {
	gdb := newBoardSvcDB(t)
	svc := NewBoardService(gdb)
	bid := demoBatchID(t, gdb)

	cols, err := svc.GetBoard(context.Background(), viewerActorForTest(), bid)
	require.NoError(t, err)
	assert.Len(t, cols, 4, "viewer 带 PermBoardRead 应能读看板")
}
