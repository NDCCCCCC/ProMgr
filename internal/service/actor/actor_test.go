// actor_test.go —— HasPerm / CanMutate 单测。
package actor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
)

func TestActorHasPerm(t *testing.T) {
	a := FromPerms(1, "u", model.RoleTester, []string{"product:read", "product:write"})
	require.True(t, a.HasPerm("product:read"))
	require.True(t, a.HasPerm("product:write"))
	require.False(t, a.HasPerm("product:deactivate"))
}

func TestActorCanMutate(t *testing.T) {
	admin := FromPerms(1, "admin", model.RoleAdmin, []string{"x"})
	tester := FromPerms(2, "t", model.RoleTester, []string{"x"})
	viewer := FromPerms(3, "v", model.RoleViewer, []string{"x"})

	require.True(t, admin.CanMutate(999))
	require.False(t, admin.IsTester())

	require.True(t, tester.CanMutate(2))
	require.False(t, tester.CanMutate(3))

	require.False(t, viewer.CanMutate(3))
	require.False(t, viewer.CanMutate(0))
}