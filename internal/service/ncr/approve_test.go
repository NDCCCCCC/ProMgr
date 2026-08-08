package ncr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestSign_Disposition(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	// Drive NCR1 forward into pending_disposition.
	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	_, err := svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusContainment, "")
	require.NoError(t, err)
	_, err = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusInvestigation, "")
	require.NoError(t, err)
	_, err = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusPendingDisposition, "")
	require.NoError(t, err)

	signed, err := svc.Sign(ctxWithActor(admin), admin, n, model.NcrDispositionRework, "评审通过")
	require.NoError(t, err)
	assert.Equal(t, model.NcrDispositionRework, signed.Disposition)
	require.NotNil(t, signed.SignedByID)
	require.NotNil(t, signed.SignedAt)
	assert.Equal(t, model.NcrStatusCorrective, signed.Status)
}

func TestSign_AlreadySigned(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	_, _ = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusContainment, "")
	_, _ = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusInvestigation, "")
	_, _ = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusPendingDisposition, "")
	_, err := svc.Sign(ctxWithActor(admin), admin, n, model.NcrDispositionRework, "first")
	require.NoError(t, err)

	_, err = svc.Sign(ctxWithActor(admin), admin, n, model.NcrDispositionScrap, "second")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrAlreadySigned))
}

func TestSign_NotPendingDisposition(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)
	_, err := svc.Sign(ctxWithActor(admin), admin, n, model.NcrDispositionRework, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrInvalidStatus))
}

func TestSign_ApproveAdminOnly(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	tester := actorWithPerms(lookupUser(t, gdb, "tester1").ID, "tester1", model.RoleTester, ncrPermsForTester()...)
	_, err := svc.Sign(ctxWithActor(tester), tester, n, model.NcrDispositionRework, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

func TestResetSign_Audit(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	_, _ = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusContainment, "")
	_, _ = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusInvestigation, "")
	_, _ = svc.TransitionStatus(ctxWithActor(admin), admin, n, model.NcrStatusPendingDisposition, "")
	_, err := svc.Sign(ctxWithActor(admin), admin, n, model.NcrDispositionUseAsIs, "首签")
	require.NoError(t, err)

	reset, err := svc.ResetSign(ctxWithActor(admin), admin, n, "客户投诉")
	require.NoError(t, err)
	assert.Equal(t, model.NcrStatusPendingDisposition, reset.Status)
	assert.Nil(t, reset.SignedByID)
	assert.Nil(t, reset.SignedAt)
}