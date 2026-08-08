package ncr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestAddCause_OK(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	cause, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "主轴磨损", nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cause.Level)
}

func TestAddCause_5WhyThreeLevels(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	l1, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "主轴磨损", nil)
	require.NoError(t, err)

	l2, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "润滑不足", &l1.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, l2.Level)

	l3, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "维护周期未按时", &l2.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, l3.Level)
}

func TestAddCause_FishboneTooLarge(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	categories := []model.CauseCategory{
		model.CauseCategoryMan, model.CauseCategoryMachine, model.CauseCategoryMaterial,
		model.CauseCategoryMethod, model.CauseCategoryMeasurement, model.CauseCategoryEnvironment,
	}

	// NCR1 seed team. AddCauses up to FishboneMaxNodes (50).
	for i := 0; i < FishboneMaxNodes; i++ {
		_, err := svc.AddCause(ctxWithActor(admin), admin, n, string(categories[i%len(categories)]), "reason", nil)
		require.NoError(t, err, "should accept up to 50 causes (i=%d)", i)
	}

	_, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "overflow", nil)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrFishboneTooLarge))
}

func TestToggleRootCause(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr2ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	causes, err := svc.ListCauses(ctxWithActor(admin), admin, n)
	require.NoError(t, err)
	require.NotEmpty(t, causes)
	target := causes[0]

	first, err := svc.ToggleRoot(ctxWithActor(admin), admin, n, target.ID)
	require.NoError(t, err)
	assert.True(t, first.IsRoot)

	second, err := svc.ToggleRoot(ctxWithActor(admin), admin, n, target.ID)
	require.NoError(t, err)
	assert.False(t, second.IsRoot)
}

func TestAddCause_NoPerm(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	viewer := actorWithPerms(lookupUser(t, gdb, "viewer").ID, "viewer", model.RoleViewer, ncrPermsForViewer()...)
	_, err := svc.AddCause(ctxWithActor(viewer), viewer, n, "machine", "no perm", nil)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

func TestDeleteCause_HasChildren(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	parent, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "parent", nil)
	require.NoError(t, err)
	child, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "child", &parent.ID)
	require.NoError(t, err)

	err = svc.DeleteCause(ctxWithActor(admin), admin, n, parent.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrCauseHasChildren))

	var count int64
	gdb.Model(&model.NcrCause{}).Where("id IN ?", []uint{parent.ID, child.ID}).Count(&count)
	assert.EqualValues(t, 2, count, "neither parent nor child should be deleted on refusal")

	require.NoError(t, svc.DeleteCause(ctxWithActor(admin), admin, n, child.ID))
	require.NoError(t, svc.DeleteCause(ctxWithActor(admin), admin, n, parent.ID))
}