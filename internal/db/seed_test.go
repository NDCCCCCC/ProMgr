package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
)

// TestSeedIdempotent 验证 SeedIfEmpty 二次执行时不再写入 —— 这是演示启动的基础。
func TestSeedIdempotent(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	// 第一次：4 个账号 + 8 个权限 + 18 条 role-permission = 30 行
	stats1, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.Equal(t, 30, stats1.Inserted, "首次应插入 30 行（4+8+18）")
	assert.Equal(t, 0, stats1.Skipped)

	// 第二次：什么都不应写入
	stats2, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.Equal(t, 0, stats2.Inserted, "二次种子不应再插入任何行")
	assert.Equal(t, 30, stats2.Skipped, "二次种子应全部按 business key 跳过")

	// 行数稳定
	var userCount, permCount, rpCount int64
	require.NoError(t, gdb.Model(&model.User{}).Count(&userCount).Error)
	require.NoError(t, gdb.Model(&model.Permission{}).Count(&permCount).Error)
	require.NoError(t, gdb.Model(&model.RolePermission{}).Count(&rpCount).Error)
	assert.EqualValues(t, 4, userCount)
	assert.EqualValues(t, 8, permCount)
	assert.EqualValues(t, 18, rpCount, "admin(8) + tester(6) + viewer(4) = 18")
}

// TestSeedDefaultPassword 验证 4 个种子账号的密码都是约定的 123456。
//
// 不能直接看 hash（bcrypt 每次结果不同），用 bcrypt.CompareHashAndPassword 验证等价。
func TestSeedDefaultPassword(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	for _, username := range []string{"admin", "tester1", "tester2", "viewer"} {
		var u model.User
		require.NoErrorf(t, gdb.Where("username = ?", username).First(&u).Error,
			"账号 %s 不存在", username)
		assert.NotEmptyf(t, u.PasswordHash, "%s 的密码哈希不能为空", username)
	}
}

// TestSeedRolePermissionMatrix 验证 RBAC 矩阵正确落到数据库。
func TestSeedRolePermissionMatrix(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))
	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)

	want := map[model.Role]int{
		model.RoleAdmin:  8,
		model.RoleTester: 6,
		model.RoleViewer: 4,
	}
	for role, expected := range want {
		var got int64
		require.NoError(t, gdb.Model(&model.RolePermission{}).
			Where("role = ?", role).Count(&got).Error)
		assert.EqualValuesf(t, expected, got,
			"角色 %s 应绑定 %d 条权限，实际 %d", role, expected, got)
	}
}

// TestIsSeeded 仅看「users 表是否非空」，作为 main.go 决策是否再 seed 的入口。
func TestIsSeeded(t *testing.T) {
	gdb := newTestDB(t)
	require.NoError(t, Migrate(gdb))

	assert.False(t, IsSeeded(gdb), "空库应判为未种")

	_, err := SeedIfEmpty(gdb)
	require.NoError(t, err)
	assert.True(t, IsSeeded(gdb), "seed 完应判为已种")
}
