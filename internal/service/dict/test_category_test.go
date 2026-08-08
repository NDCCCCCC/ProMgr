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
	stats, err := db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, stats)
	require.NoError(t, err)
	return gdb
}

func dictActor(t *testing.T, gdb *gorm.DB, username string) actor.Actor {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", username).First(&u).Error)
	return actor.FromPerms(u.ID, u.Username, u.Role, model.RolePermissionMatrix[u.Role])
}

func TestDictTestCategoryIndependentTableAndTree(t *testing.T) {
	assert.Equal(t, "dict_test_categories", (model.DictTestCategory{}).TableName())

	gdb := newDictTestDB(t)
	svc := dictsvc.NewService(gdb)
	admin := dictActor(t, gdb, "admin")
	ctx := context.Background()

	parent, err := svc.Create(ctx, admin, dictsvc.CreateInput{Code: "SIZE", Name: "尺寸", SortOrder: 10, Enabled: true})
	require.NoError(t, err)
	_, err = svc.Create(ctx, admin, dictsvc.CreateInput{Code: "SIZE-LEN", Name: "长度", ParentCode: parent.Code, SortOrder: 11, Enabled: true})
	require.NoError(t, err)

	tree, err := svc.ListTree(ctx, dictActor(t, gdb, "viewer"))
	require.NoError(t, err, "categories are readable by viewer")
	require.Len(t, tree, 1)
	assert.Equal(t, "SIZE", tree[0].Category.Code)
	require.Len(t, tree[0].Children, 1)
	assert.Equal(t, "SIZE-LEN", tree[0].Children[0].Code)

	_, err = svc.Create(ctx, dictActor(t, gdb, "viewer"), dictsvc.CreateInput{Code: "VIEWER-CAT", Name: "越权"})
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

func TestDictTestCategoryCRUD(t *testing.T) {
	gdb := newDictTestDB(t)
	svc := dictsvc.NewService(gdb)
	admin := dictActor(t, gdb, "admin")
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
