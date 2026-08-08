package db

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDSNPragmasApplied 验证六项 pragma **实际生效**，而不只是拼进了 DSN 字符串。
//
// 这条测试存在的理由：modernc/glebarez 驱动对不认识的 DSN 参数是**静默忽略**的 ——
// 写了 `?_foreign_keys=on` 却不生效，外键约束全是摆设，而且没有任何报错提示。
// 只断言字符串拼接会漏掉这个失败模式，必须回查 PRAGMA 实际值。
//
// 用临时文件而非内存库：内存库不支持 WAL，PRAGMA journal_mode 恒返回 "memory"。
func TestDSNPragmasApplied(t *testing.T) {
	dsn := filepath.ToSlash(filepath.Join(t.TempDir(), "pragma.db"))
	gdb, err := Open(dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	var journalMode string
	require.NoError(t, gdb.Raw("PRAGMA journal_mode").Scan(&journalMode).Error)
	assert.Equal(t, "wal", strings.ToLower(journalMode),
		"journal_mode 必须是 WAL —— 否则读写互斥，并发请求直接 SQLITE_BUSY")

	var foreignKeys int
	require.NoError(t, gdb.Raw("PRAGMA foreign_keys").Scan(&foreignKeys).Error)
	assert.Equal(t, 1, foreignKeys,
		"foreign_keys 必须打开 —— SQLite 默认关闭，不开则 OnDelete:RESTRICT 全是注释")

	var busyTimeout int
	require.NoError(t, gdb.Raw("PRAGMA busy_timeout").Scan(&busyTimeout).Error)
	assert.GreaterOrEqual(t, busyTimeout, 5000,
		"busy_timeout 至少 5000ms —— 锁竞争时要等待重试而非立刻失败")

	var synchronous int
	require.NoError(t, gdb.Raw("PRAGMA synchronous").Scan(&synchronous).Error)
	assert.Equal(t, 1, synchronous, "synchronous 应为 NORMAL(1)，WAL 模式下的推荐值")

	// 外键真约束应实际拦截非法引用（DB 级，不依赖应用层校验）。
	require.NoError(t, Migrate(gdb))
	err = gdb.Exec("INSERT INTO batches (code, name, product_id, stage, status, plan_qty, created_at, updated_at) "+
		"VALUES (?,?,?,?,?,?,datetime('now'),datetime('now'))",
		"ORPHAN-EVT-01", "孤儿批次", 999999, "EVT", "planned", 0).Error
	assert.Error(t, err, "引用不存在的 product_id 应被 DB 级外键拒绝")
}

// TestWithPragmasComposition 验证 DSN 拼接对「已带 query 串」的输入也正确。
func TestWithPragmasComposition(t *testing.T) {
	assert.Equal(t, "data.db?"+pragmaDSNSuffix, WithPragmas("data.db"),
		"无 query 的 DSN 应以 ? 起始拼接")

	got := WithPragmas("file::memory:?cache=shared")
	assert.True(t, strings.HasPrefix(got, "file::memory:?cache=shared&"),
		"已带 ? 的 DSN 应以 & 续接，实际: %s", got)
	assert.Contains(t, got, "_pragma=foreign_keys(on)")

	custom := "data.db?_pragma=foreign_keys(off)"
	assert.Equal(t, custom, WithPragmas(custom),
		"调用方已显式配置 pragma 时不应被覆盖")
}

// TestConnectionPoolLimits 验证连接池上限按架构不变量 #3 设置。
func TestConnectionPoolLimits(t *testing.T) {
	dsn := filepath.ToSlash(filepath.Join(t.TempDir(), "pool.db"))
	gdb, err := Open(dsn)
	require.NoError(t, err)

	sqlDB, err := gdb.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	assert.Equal(t, 8, sqlDB.Stats().MaxOpenConnections,
		"SQLite 单写者模型下，连接数上限刻意压到 8")
}

// TestLegacyPragmaSuffixIsNotUsed 把「实测结论」钉进测试里：
// mattn 语法（_journal_mode=WAL）在纯 Go 驱动下不生效，绝不能被误当成主路径。
func TestLegacyPragmaSuffixIsNotUsed(t *testing.T) {
	assert.NotContains(t, WithPragmas("data.db"), "_journal_mode=",
		"生效路径必须用 _pragma=name(value) 语法，而非 mattn 的 _journal_mode= 语法")
	assert.Contains(t, legacyPragmaDSNSuffix, "_journal_mode=",
		"legacy 常量保留作对照文档")
}
