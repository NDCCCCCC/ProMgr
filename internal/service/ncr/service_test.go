package ncr

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

func TestGenerateCode_Daily(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	day := now()
	prefix := "NCR-" + day.Format("20060102") + "-"
	var preCount int64
	require.NoError(t, gdb.Model(&model.Ncr{}).Where("code LIKE ?", prefix+"%").Count(&preCount).Error)

	code1, err := svc.GenerateCode(ctxWithActor(adminActor(0)), day)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(code1, prefix), "code1 should carry date prefix: %s", code1)
	want := prefix + fmt.Sprintf("%03d", preCount+1)
	assert.Equal(t, want, code1)

	code2, err := svc.GenerateCode(ctxWithActor(adminActor(0)), day)
	require.NoError(t, err)
	// Service GenerateCode reads the current DB count each call — after the first
	// call returns, no row has been written yet, so preCount is unchanged.
	assert.Equal(t, want, code2, "GenerateCode is non-mutating; second call should yield the same code")
}

func TestCreateFromRecord_AutoFields(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	// Find a seeded TestRecord / Item by walking the demo batch first.
	batchID := ncrBatch(t, gdb)
	var rec model.TestRecord
	require.NoError(t, gdb.Where("batch_id = ?", batchID).First(&rec).Error)
	var item model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", rec.ID).First(&item).Error)

	admin := lookupUser(t, gdb, "admin")
	ncr, err := svc.CreateFromRecord(ctxWithActor(adminActor(admin.ID)), adminActor(admin.ID), rec.ID, item.ID, CreateFromRecordInput{
		Title:       "演示 NCR",
		Description: "fixture",
		Severity:    ptrSev(model.NcrSeverityCritical),
	})
	require.NoError(t, err)
	require.NotNil(t, ncr)
	assert.Equal(t, model.NcrStatusOpen, ncr.Status)
	assert.Equal(t, item.DefectCode, ncr.DefectCode)
	require.NotNil(t, ncr.BatchID)
	assert.Equal(t, batchID, *ncr.BatchID)
}

func TestGetDetail_OwnershipFlags(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	tester1 := lookupUser(t, gdb, "tester1")
	tester2 := lookupUser(t, gdb, "tester2")
	viewer := lookupUser(t, gdb, "viewer")
	admin := lookupUser(t, gdb, "admin")

	// NCR2 — admin is leader
	adminA := adminActor(admin.ID)
	dAdmin, err := svc.GetDetail(ctxWithActor(adminA), adminA, ncr2ID(t, gdb))
	require.NoError(t, err)
	assert.True(t, dAdmin.IsTeamMember)

	// NCR2 — tester1 is on team (D1 seed)
	t1A := actorWithPerms(tester1.ID, "tester1", model.RoleTester, ncrPermsForTester()...)
	dT1, err := svc.GetDetail(ctxWithActor(t1A), t1A, ncr2ID(t, gdb))
	require.NoError(t, err)
	assert.True(t, dT1.IsTeamMember)
	// tester1 is a team member → CanMutate true (admin || team || reporter-or-owner).
	assert.True(t, dT1.CanMutate)

	// NCR1 — tester2 is reporter (seed), not team
	t2A := actorWithPerms(tester2.ID, "tester2", model.RoleTester, ncrPermsForTester()...)
	dT2, err := svc.GetDetail(ctxWithActor(t2A), t2A, ncr1ID(t, gdb))
	require.NoError(t, err)
	// tester2 is in team AND reporter (NCR1 has full team + tester2 reporter);
	// CanMutate folds both (plus admin) into one flag.
	assert.True(t, dT2.CanMutate)

	// NCR1 — viewer: not team, not reporter, not admin → CanMutate false
	vA := actorWithPerms(viewer.ID, "viewer", model.RoleViewer, ncrPermsForViewer()...)
	dViewer, err := svc.GetDetail(ctxWithActor(vA), vA, ncr1ID(t, gdb))
	require.NoError(t, err)
	assert.False(t, dViewer.IsTeamMember)
	assert.False(t, dViewer.CanMutate)
}

func TestUpdate_OwnershipRefusesOutsideTeam(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	viewer := lookupUser(t, gdb, "viewer")
	n2 := ncr2ID(t, gdb)
	actorViewer := actorWithPerms(viewer.ID, "viewer", model.RoleViewer, ncrPermsForViewer()...)
	_, err := svc.Update(ctxWithActor(actorViewer), actorViewer, n2, UpdateInput{Title: ptrStr("hijack")})
	require.Error(t, err)
	assert.Truef(t, errors.Is(err, service.ErrForbidden), "expected ErrForbidden, got %v", err)
}

func TestList_FilterStatus(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	openA := adminActor(0)
	open, _, err := svc.List(ctxWithActor(openA), openA, ListFilter{Status: string(model.NcrStatusOpen)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(open), 1)
	for _, n := range open {
		assert.Equal(t, model.NcrStatusOpen, n.Status)
	}
}

func TestUpdateVerificationRecord_FKCheck(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n1 := ncr1ID(t, gdb)

	// Non-existent record id should fail validation.
	admA := adminActor(0)
	_, err := svc.UpdateVerificationRecord(ctxWithActor(admA), admA, n1, 9999)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrValidation))

	// Find a record on a different batch.
	var otherRec model.TestRecord
	require.NoError(t, gdb.Where("batch_id <> ?", ncrBatch(t, gdb)).First(&otherRec).Error)
	_, err = svc.UpdateVerificationRecord(ctxWithActor(admA), admA, n1, otherRec.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrValidation))
}
