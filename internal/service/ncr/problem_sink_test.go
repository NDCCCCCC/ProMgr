package ncr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestSinkToLibrary_NoRootCause(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	// Drive NCR1 forward, close it, then drop all is_root causes and try sink.
	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	// Add a cause but do NOT mark as root.
	_, err := svc.AddCause(ctxWithActor(admin), admin, n, "machine", "non-root", nil)
	require.NoError(t, err)

	// Bypass state machine — directly write closed status for the test.
	require.NoError(t, gdb.Model(&model.Ncr{}).Where("id = ?", n).Update("status", string(model.NcrStatusClosed)).Error)

	_, err = svc.SinkToLibrary(ctxWithActor(admin), admin, n)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrNoRootCause))
}

func TestSinkToLibrary_NotClosed(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)
	_, err := svc.SinkToLibrary(ctxWithActor(admin), admin, n)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrInvalidStatus))
}

func TestSinkToLibrary_Idempotent(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr2ID(t, gdb)
	admin := adminActor(lookupUser(t, gdb, "admin").ID)

	// NCR2 is corrective with seed causes + ICA; flip status to closed.
	require.NoError(t, gdb.Model(&model.Ncr{}).Where("id = ?", n).Update("status", string(model.NcrStatusClosed)).Error)

	first, err := svc.SinkToLibrary(ctxWithActor(admin), admin, n)
	require.NoError(t, err)
	second, err := svc.SinkToLibrary(ctxWithActor(admin), admin, n)
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID, "idempotent call must return the same row id")

	var count int64
	gdb.Model(&model.ProblemLibrary{}).Where("ncr_id = ?", n).Count(&count)
	assert.EqualValues(t, 1, count, "only one problem_library row should exist")

	third, err := svc.SinkToLibrary(ctxWithActor(admin), admin, n)
	require.NoError(t, err)
	assert.Equal(t, first.ID, third.ID)
}