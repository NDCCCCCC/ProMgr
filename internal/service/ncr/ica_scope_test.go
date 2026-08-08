package ncr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestAddScope_OK(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	scope, err := svc.AddScope(ctxWithActor(admin), admin, n, model.IcaSegmentPostPca, 3, model.IcaActionUseAsIs, now(), "PCA 后入库")
	require.NoError(t, err)
	assert.Equal(t, model.IcaSegmentPostPca, scope.Segment)
}

func TestAddScope_QtyZeroRejected(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	_, err := svc.AddScope(ctxWithActor(admin), admin, n, model.IcaSegmentStock, 0, model.IcaActionRework, now(), "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrValidation))
}

func TestAddScope_SegmentInvalid(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	_, err := svc.AddScope(ctxWithActor(admin), admin, n, model.NcrIcaSegment("bogus"), 1, model.IcaActionRework, now(), "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrIcaSegmentInvalid))
}

func TestRequiredFields_D3_QtyZero(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	// Add a 0-qty scope and verify validation trips on the qty guard.
	n := ncr2ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)
	_, err := svc.AddScope(ctxWithActor(admin), admin, n, model.IcaSegmentPostPca, 0, model.IcaActionRework, now(), "")
	require.Error(t, err)
}