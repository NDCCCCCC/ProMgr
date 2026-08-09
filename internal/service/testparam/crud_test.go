package testparam_test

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
	testparamsvc "github.com/CPIC/promgr/internal/service/testparam"
)

func newTestParamDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	return gdb
}

func testParamAdmin(t *testing.T, gdb *gorm.DB) actor.Actor {
	t.Helper()
	var u model.User
	if err := gdb.Where("username = ?", "admin").First(&u).Error; err != nil {
		hash := "x"
		u = model.User{Username: "admin", PasswordHash: hash, DisplayName: "admin", Role: model.RoleAdmin, Status: model.UserStatusActive}
		require.NoError(t, gdb.Create(&u).Error)
	}
	return actor.FromPerms(u.ID, u.Username, u.Role, model.RolePermissionMatrix[model.RoleAdmin])
}

func testParamViewer(t *testing.T, gdb *gorm.DB) actor.Actor {
	t.Helper()
	var u model.User
	if err := gdb.Where("username = ?", "viewer").First(&u).Error; err != nil {
		hash := "x"
		u = model.User{Username: "viewer", PasswordHash: hash, DisplayName: "viewer", Role: model.RoleViewer, Status: model.UserStatusActive}
		require.NoError(t, gdb.Create(&u).Error)
	}
	return actor.FromPerms(u.ID, u.Username, u.Role, model.RolePermissionMatrix[model.RoleViewer])
}

func TestTestParamPermissionsAndCodes(t *testing.T) {
	assert.Equal(t, "testparam:read", model.PermTestParamRead)
	assert.Equal(t, "testparam:write", model.PermTestParamWrite)
	assert.Contains(t, model.RolePermissionMatrix[model.RoleAdmin], model.PermTestParamRead)
	assert.Contains(t, model.RolePermissionMatrix[model.RoleAdmin], model.PermTestParamWrite)
	assert.Contains(t, model.RolePermissionMatrix[model.RoleViewer], model.PermTestParamRead)
	assert.NotContains(t, model.RolePermissionMatrix[model.RoleViewer], model.PermTestParamWrite)
}

func TestListMerged_GlobalProductAndScope(t *testing.T) {
	gdb := newTestParamDB(t)
	svc := testparamsvc.NewService(gdb)
	admin := testParamAdmin(t, gdb)
	ctx := context.Background()

	product := model.Product{Code: "INSP-PRODUCT", Name: "检验产品", Status: model.ProductStatusActive}
	require.NoError(t, gdb.Create(&product).Error)
	global := model.TestParam{Code: "VOLT", Name: "全局电压", ParamType: model.ParamTypeNumber, ProductID: nil, Required: true, SortOrder: 20}
	productParam := model.TestParam{Code: "VOLT", Name: "产品电压", ParamType: model.ParamTypeNumber, ProductID: &product.ID, Required: true, SortOrder: 10}
	productOnly := model.TestParam{Code: "PCB", Name: "PCB 厚度", ParamType: model.ParamTypeNumber, ProductID: &product.ID, Required: true, SortOrder: 30}
	require.NoError(t, gdb.Create(&global).Error)
	require.NoError(t, gdb.Create(&productParam).Error)
	require.NoError(t, gdb.Create(&productOnly).Error)

	merged, err := svc.ListMerged(ctx, admin, product.ID, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"产品电压", "PCB 厚度"}, []string{merged[0].Name, merged[1].Name}, "product rows precede global rows and duplicate code is removed")
	assert.Len(t, merged, 2)

	globalItems, err := svc.ListMerged(ctx, admin, product.ID, "global")
	require.NoError(t, err)
	assert.Equal(t, []string{"全局电压"}, []string{globalItems[0].Name})
	productItems, err := svc.ListMerged(ctx, admin, product.ID, "product")
	require.NoError(t, err)
	assert.Equal(t, []string{"产品电压", "PCB 厚度"}, []string{productItems[0].Name, productItems[1].Name})

	_, err = svc.ListMerged(ctx, testParamViewer(t, gdb), product.ID, "")
	require.NoError(t, err, "viewer has read access")
}

func TestTestParamCRUD_ValidationConflictAndRBAC(t *testing.T) {
	gdb := newTestParamDB(t)
	svc := testparamsvc.NewService(gdb)
	admin := testParamAdmin(t, gdb)
	viewer := testParamViewer(t, gdb)
	ctx := context.Background()

	created, err := svc.Create(ctx, admin, testparamsvc.CreateInput{
		Code: "PRESSURE", Name: "压力", ParamType: model.ParamTypeNumber, Unit: "kPa", USL: floatPtr(110), LSL: floatPtr(90), Required: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "PRESSURE", created.Code)

	_, err = svc.Create(ctx, admin, testparamsvc.CreateInput{Code: "PRESSURE", Name: "重复编码", ParamType: model.ParamTypeText})
	assert.True(t, errors.Is(err, testparamsvc.ErrTestParamCodeConflict), "duplicate code must return the dedicated conflict sentinel")

	_, err = svc.Create(ctx, admin, testparamsvc.CreateInput{Code: "BAD-NUMBER", Name: "无规格数值", ParamType: model.ParamTypeNumber})
	assert.True(t, errors.Is(err, service.ErrValidation), "number parameters require LSL or USL")
	_, err = svc.Create(ctx, admin, testparamsvc.CreateInput{Code: "BAD-ENUM", Name: "无选项枚举", ParamType: model.ParamTypeEnum})
	assert.True(t, errors.Is(err, service.ErrValidation), "enum parameters require options")

	_, err = svc.Create(ctx, viewer, testparamsvc.CreateInput{Code: "VIEWER-WRITE", Name: "越权", ParamType: model.ParamTypeText})
	assert.True(t, errors.Is(err, service.ErrForbidden))
	_, err = svc.Update(ctx, viewer, created.ID, testparamsvc.UpdateInput{Name: stringPtr("越权修改")})
	assert.True(t, errors.Is(err, service.ErrForbidden))
	assert.True(t, errors.Is(svc.Delete(ctx, viewer, created.ID), service.ErrForbidden))

	updated, err := svc.Update(ctx, admin, created.ID, testparamsvc.UpdateInput{Name: stringPtr("更新压力")})
	require.NoError(t, err)
	assert.Equal(t, "更新压力", updated.Name)
	require.NoError(t, svc.Delete(ctx, admin, created.ID))
	assert.True(t, errors.Is(svc.Delete(ctx, admin, created.ID), testparamsvc.ErrTestParamNotFound))
}

// TestTestParamLimitsOrder guards WR-09: an inverted numeric spec (USL < LSL)
// produces an empty closed interval and would make JudgeItem reject every
// value as NG. Both Create and the merged-Update path must refuse it.
func TestTestParamLimitsOrder(t *testing.T) {
	gdb := newTestParamDB(t)
	svc := testparamsvc.NewService(gdb)
	admin := testParamAdmin(t, gdb)
	ctx := context.Background()

	// Create with inverted limits → rejected.
	_, err := svc.Create(ctx, admin, testparamsvc.CreateInput{
		Code: "INVERTED", Name: "反转规格", ParamType: model.ParamTypeNumber,
		USL: floatPtr(5), LSL: floatPtr(10),
	})
	assert.True(t, errors.Is(err, service.ErrValidation), "Create with USL<LSL must be rejected")

	// Create a valid param, then flip it to inverted via Update → rejected.
	valid, err := svc.Create(ctx, admin, testparamsvc.CreateInput{
		Code: "VALID", Name: "合法规格", ParamType: model.ParamTypeNumber,
		USL: floatPtr(100), LSL: floatPtr(0),
	})
	require.NoError(t, err)
	_, err = svc.Update(ctx, admin, valid.ID, testparamsvc.UpdateInput{USL: floatPtr(-1)})
	assert.True(t, errors.Is(err, service.ErrValidation), "Update flipping USL<LSL must be rejected")

	// Single-sided limits remain legal (no comparison).
	_, err = svc.Create(ctx, admin, testparamsvc.CreateInput{
		Code: "USL-ONLY", Name: "仅上限", ParamType: model.ParamTypeNumber, USL: floatPtr(50),
	})
	require.NoError(t, err)
}

func floatPtr(v float64) *float64 { return &v }
func stringPtr(v string) *string   { return &v }
