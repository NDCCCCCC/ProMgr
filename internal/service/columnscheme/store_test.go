package columnscheme_test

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
	csvc "github.com/CPIC/promgr/internal/service/columnscheme"
)

func newColumnSchemeDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	return gdb
}

func adminActor(t *testing.T, gdb *gorm.DB) actor.Actor {
	var u model.User
	require.NoError(t, gdb.Where("username = ?", "admin").First(&u).Error)
	return actor.FromPerms(u.ID, "admin", model.RoleAdmin, model.RolePermissionMatrix[model.RoleAdmin])
}

func testerActor(t *testing.T, gdb *gorm.DB, username string) actor.Actor {
	var u model.User
	require.NoError(t, gdb.Where("username = ?", username).First(&u).Error)
	return actor.FromPerms(u.ID, username, model.RoleTester, model.RolePermissionMatrix[model.RoleTester])
}

// TestSaveAndReloadScheme 验证 Save 后 List 能读到；同名再 Save 走 UPDATE 不重复 INSERT。
func TestSaveAndReloadScheme(t *testing.T) {
	gdb := newColumnSchemeDB(t)
	svc := csvc.NewService(gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	saved, err := svc.Save(ctx, a, csvc.SaveInput{
		Scope: "material", Name: "方案A",
		ColumnsJSON: `[{"key":"code","width":160}]`, IsDefault: true,
	})
	require.NoError(t, err)
	assert.True(t, saved.IsDefault)

	list, err := svc.List(ctx, a, "material")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "方案A", list[0].Name)
	assert.True(t, list[0].IsDefault)

	// 同 user+scope+name 不同 ColumnsJSON → UPDATE 同一行
	_, err = svc.Save(ctx, a, csvc.SaveInput{
		Scope: "material", Name: "方案A",
		ColumnsJSON: `[{"key":"name","width":200}]`, IsDefault: true,
	})
	require.NoError(t, err)
	list2, err := svc.List(ctx, a, "material")
	require.NoError(t, err)
	assert.Len(t, list2, 1, "同名方案应 UPDATE 不重复 INSERT")
	assert.Contains(t, list2[0].ColumnsJSON, "name")
}

// TestApplyScheme_ToggleVisibility 验证 is_default 切换：先 A default 再 B default → 仅 B default（Pitfall #12）。
func TestApplyScheme_ToggleVisibility(t *testing.T) {
	gdb := newColumnSchemeDB(t)
	svc := csvc.NewService(gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	_, err := svc.Save(ctx, a, csvc.SaveInput{Scope: "material", Name: "A", ColumnsJSON: "[]", IsDefault: true})
	require.NoError(t, err)
	_, err = svc.Save(ctx, a, csvc.SaveInput{Scope: "material", Name: "B", ColumnsJSON: "[]", IsDefault: true})
	require.NoError(t, err)

	list, err := svc.List(ctx, a, "material")
	require.NoError(t, err)
	require.Len(t, list, 2)
	defaultCount := 0
	var defaultName string
	for _, s := range list {
		if s.IsDefault {
			defaultCount++
			defaultName = s.Name
		}
	}
	assert.Equal(t, 1, defaultCount, "同 user+scope 仅一行 is_default=true（Pitfall #12）")
	assert.Equal(t, "B", defaultName, "最近设 default 的 B 应为唯一 default")
}

// TestColumnSchemeOwnershipEnforced 验证 ownership：admin 删 tester1 方案 → ErrForbidden（admin 不豁免）。
func TestColumnSchemeOwnershipEnforced(t *testing.T) {
	gdb := newColumnSchemeDB(t)
	svc := csvc.NewService(gdb)
	t1 := testerActor(t, gdb, "tester1")
	admin := adminActor(t, gdb)
	ctx := context.Background()

	// tester1 存自己的方案
	saved, err := svc.Save(ctx, t1, csvc.SaveInput{Scope: "material", Name: "t1方案", ColumnsJSON: "[]"})
	require.NoError(t, err)

	// tester1 删自己的 → OK
	err = svc.Delete(ctx, t1, saved.ID)
	require.NoError(t, err)

	// 再种一条 tester1 的，让 admin 试图删
	saved2, err := svc.Save(ctx, t1, csvc.SaveInput{Scope: "material", Name: "t1方案2", ColumnsJSON: "[]"})
	require.NoError(t, err)

	// admin 删 tester1 的方案 → ErrForbidden（D-22 column_scheme:write 本人 ownership，admin 不豁免）
	err = svc.Delete(ctx, admin, saved2.ID)
	assert.True(t, errors.Is(err, service.ErrForbidden),
		"admin 删他人列方案应 ErrForbidden（ownership 严格），got %v", err)

	// tester1 删不存在的 id → NotFound
	err = svc.Delete(ctx, t1, 99999)
	assert.True(t, errors.Is(err, service.ErrNotFound))
}

// TestColumnSchemeList_Scoped 验证 List 按 scope 隔离。
func TestColumnSchemeList_Scoped(t *testing.T) {
	gdb := newColumnSchemeDB(t)
	svc := csvc.NewService(gdb)
	a := adminActor(t, gdb)
	ctx := context.Background()

	_, err := svc.Save(ctx, a, csvc.SaveInput{Scope: "material", Name: "M1", ColumnsJSON: "[]"})
	require.NoError(t, err)
	_, err = svc.Save(ctx, a, csvc.SaveInput{Scope: "test_record", Name: "T1", ColumnsJSON: "[]"})
	require.NoError(t, err)

	mats, err := svc.List(ctx, a, "material")
	require.NoError(t, err)
	assert.Len(t, mats, 1)
	assert.Equal(t, "M1", mats[0].Name)

	trs, err := svc.List(ctx, a, "test_record")
	require.NoError(t, err)
	assert.Len(t, trs, 1)
	assert.Equal(t, "T1", trs[0].Name)
}
