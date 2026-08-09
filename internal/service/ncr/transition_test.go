package ncr

import (
	"errors"
	"fmt"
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

// TestIsAllowedTransition 用表驱动遍历全部 6 态 × 6 态组合：allowedTransitions[from]
// 中的 to → true，其余 → false。新增状态时自动覆盖，无需手补断言。
func TestIsAllowedTransition(t *testing.T) {
	for _, from := range model.AllNcrStatuses {
		allowed := map[model.NcrStatus]bool{}
		for _, to := range allowedTransitions[from] {
			allowed[to] = true
		}
		for _, to := range model.AllNcrStatuses {
			to := to
			t.Run(fmt.Sprintf("%s→%s", from, to), func(t *testing.T) {
				assert.Equal(t, allowed[to], IsAllowedTransition(from, to))
			})
		}
	}
}
