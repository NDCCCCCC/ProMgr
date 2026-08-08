package dict_test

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
	dictsvc "github.com/CPIC/promgr/internal/service/dict"
)

func newDictTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	return gdb
}

func dictActor(t *testing.T, gdb *gorm.DB, username string, role model.Role) actor.Actor {
	t.Helper()
	var u model.User
	if err := gdb.Where("username = ?", username).First(&u).Error; err != nil {
		u = model.User{Username: username, PasswordHash: "x", DisplayName: username, Role: role, Status: model.UserStatusActive}
		require.NoError(t, gdb.Create(&u).Error)
	}
	return actor.FromPerms(u.ID, u.Username, u.Role, model.RolePermissionMatrix[role])
}

func dictAdmin(t *testing.T, gdb *gorm.DB) actor.Actor { return dictActor(t, gdb, "admin", model.RoleAdmin) }
func dictViewer(t *testing.T, gdb *gorm.DB) actor.Actor {
	return dictActor(t, gdb, "viewer", model.RoleViewer)
}

func TestDictTestCategoryIndependentTableAndTree(t *testing.T) {
	assert.Equal(t, "dict_test_categories", (model.DictTestCategory{}).TableName())

	gdb := newDictTestDB(t)
	svc := dictsvc.NewService(gdb)
	admin := dictAdmin(t, gdb)
	ctx := context.Background()

	parent, err := svc.Create(ctx, admin, dictsvc.CreateInput{Code: "SIZE", Name: "尺寸", SortOrder: 10, Enabled: true})
	require.NoError(t, err)
	_, err = svc.Create(ctx, admin, dictsvc.CreateInput{Code: "SIZE-LEN", Name: "长度", ParentCode: parent.Code, SortOrder: 11, Enabled: true})
	require.NoError(t, err)
	_, err = svc.Create(ctx, admin, dictsvc.CreateInput{Code: "OTHER", Name: "其他", SortOrder: 99, Enabled: true})
	require.NoError(t, err)

	tree, err := svc.ListTree(ctx, dictViewer(t, gdb))
	require.NoError(t, err, "categories are readable by viewer")
	require.Len(t, tree, 2)
	assert.Equal(t, "SIZE", tree[0].Category.Code, "tree sorts by sort_order then id")
	require.Len(t, tree[0].Children, 1)
	assert.Equal(t, "SIZE-LEN", tree[0].Children[0].Category.Code)

	_, err = svc.Create(ctx, dictViewer(t, gdb), dictsvc.CreateInput{Code: "VIEWER-CAT", Name: "越权"})
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

func TestDictTestCategoryCRUD(t *testing.T) {
	gdb := newDictTestDB(t)
	svc := dictsvc.NewService(gdb)
	admin := dictAdmin(t, gdb)
	ctx := context.Background()

	created, err := svc.Create(ctx, admin, dictsvc.CreateInput{Code: "PERF", Name: "性能", SortOrder: 20, Enabled: true})
	require.NoError(t, err)
	updated, err := svc.Update(ctx, admin, created.ID, dictsvc.UpdateInput{Name: stringPtr("性能类")})
	require.NoError(t, err)
	assert.Equal(t, "性能类", updated.Name)
	require.NoError(t, svc.Delete(ctx, admin, created.ID))
	assert.True(t, errors.Is(svc.Delete(ctx, admin, created.ID), service.ErrNotFound))
}

func stringPtr(v string) *string { return &v }
