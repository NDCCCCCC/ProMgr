package ncr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestTransitionStatus_Allowed(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n1 := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	ncr, err := svc.TransitionStatus(ctxWithActor(admin), admin, n1, model.NcrStatusContainment, "推进")
	require.NoError(t, err)
	assert.Equal(t, model.NcrStatusContainment, ncr.Status)

	var audits int64
	gdb.Model(&model.NcrStep{}).
		Where("ncr_id = ? AND content LIKE ?", n1, "[AUDIT]%").
		Count(&audits)
	assert.GreaterOrEqual(t, audits, int64(1))
}

func TestTransitionStatus_Invalid(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n1 := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	_, err := svc.TransitionStatus(ctxWithActor(admin), admin, n1, model.NcrStatusClosed, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrInvalidStatus))
}

func TestTransitionStatus_AdminOnly(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n1 := ncr1ID(t, gdb)
	tester := actorWithPerms(lookupUser(t, gdb, "tester1").ID, "tester1", model.RoleTester, ncrPermsForTester()...)
	_, err := svc.TransitionStatus(ctxWithActor(tester), tester, n1, model.NcrStatusContainment, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

func TestIsAllowedTransition(t *testing.T) {
	assert.True(t, IsAllowedTransition(model.NcrStatusOpen, model.NcrStatusContainment))
	assert.False(t, IsAllowedTransition(model.NcrStatusOpen, model.NcrStatusClosed))
	assert.False(t, IsAllowedTransition(model.NcrStatusClosed, model.NcrStatusCorrective))
}