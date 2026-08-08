package ncr

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestRequiredFields_D1(t *testing.T) {
	gdb := newSvcDB(t)
	_ = NewService(gdb)

	var n model.Ncr
	require.NoError(t, gdb.Where("id = ?", ncr1ID(t, gdb)).First(&n).Error)
	err := RequiredFields[model.DStepD1].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.NoError(t, err, "NCR1 has admin leader per seed")

	// Drop team membership and re-evaluate.
	gdb.Where("ncr_id = ?", n.ID).Delete(&model.NcrTeamMember{})
	err = RequiredFields[model.DStepD1].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrTeamEmpty))
}

func TestRequiredFields_D3_AllThreeSegments(t *testing.T) {
	gdb := newSvcDB(t)

	var n model.Ncr
	require.NoError(t, gdb.Where("id = ?", ncr2ID(t, gdb)).First(&n).Error)
	err := RequiredFields[model.DStepD3].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.NoError(t, err, "NCR2 ships with all 3 segments")

	// Delete the wip segment and re-evaluate.
	gdb.Where("ncr_id = ? AND segment = ?", n.ID, model.IcaSegmentWip).Delete(&model.NcrIcaScope{})
	err = RequiredFields[model.DStepD3].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrIcaMissingSegment))
}

func TestRequiredFields_D4(t *testing.T) {
	gdb := newSvcDB(t)

	var n model.Ncr
	require.NoError(t, gdb.Where("id = ?", ncr2ID(t, gdb)).First(&n).Error)
	err := RequiredFields[model.DStepD4].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.NoError(t, err, "NCR2 has causes with is_root + level=2")

	// Drop all causes and re-evaluate.
	gdb.Where("ncr_id = ?", n.ID).Delete(&model.NcrCause{})
	err = RequiredFields[model.DStepD4].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrNoRootCause))
}

func TestRequiredFields_D6(t *testing.T) {
	gdb := newSvcDB(t)

	var n model.Ncr
	require.NoError(t, gdb.Where("id = ?", ncr2ID(t, gdb)).First(&n).Error)
	err := RequiredFields[model.DStepD6].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrNcrNoVerificationRecord))

	// Set verification record id.
	require.NoError(t, gdb.Model(&model.Ncr{}).Where("id = ?", n.ID).Update("verification_record_id", uint(1)).Error)
	require.NoError(t, gdb.First(&n, n.ID).Error)
	err = RequiredFields[model.DStepD6].Validate(ctxWithActor(adminActor(0)), gdb, &n)
	require.NoError(t, err)
}