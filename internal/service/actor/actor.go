// Package actor 提供「当前请求的人」的载体与判权工具。
//
// 设计目的（D-11 + 架构不变量 #4）：
//   - service 层不感知 gin.Context/http.Request；
//   - 鉴权信息由 handler 抽出后通过 context.Context 传入；
//   - service 单测只需 actor.WithActor(ctx, adminActor)；
//   - 路径级权限（product:write）在 middleware 层判，数据级 ownership（tester 仅改自己
//     名下工单）在 service 层用 CanMutate 判，二者职责清晰。
//
// gin 适配函数（FromGin / PutGin）由 internal/middleware/actor_gin.go 提供，
// 因为本包必须保持「不引 gin」以过 scripts/check_layering.sh。
package actor

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
)

// Actor 是「当前请求人」的不可变快照。
type Actor struct {
	UserID   uint
	Username string
	Role     model.Role
	Perms    map[string]struct{}
}

// HasPerm 判权限码。
func (a Actor) HasPerm(code string) bool {
	if a.Perms == nil {
		return false
	}
	_, ok := a.Perms[code]
	return ok
}

// IsAdmin 快速判 admin。
func (a Actor) IsAdmin() bool { return a.Role == model.RoleAdmin }

// IsViewer 快速判 viewer。
func (a Actor) IsViewer() bool { return a.Role == model.RoleViewer }

// IsTester 快速判 tester。
func (a Actor) IsTester() bool { return a.Role == model.RoleTester }

// CanMutate 判「能否修改 ownerID 名下的数据」。
//
//   - admin  → 任意都 true
//   - tester → ownerID == UserID 时 true（数据级 ownership）
//   - viewer → 一律 false（只读）
func (a Actor) CanMutate(ownerID uint) bool {
	switch a.Role {
	case model.RoleAdmin:
		return true
	case model.RoleTester:
		return a.UserID == ownerID
	default:
		return false
	}
}

// FromPerms 工厂：给一组权限码构造 Actor。
func FromPerms(userID uint, username string, role model.Role, perms []string) Actor {
	set := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		set[p] = struct{}{}
	}
	return Actor{UserID: userID, Username: username, Role: role, Perms: set}
}

// ctxKey 不可导出，避免与其它包串扰。
type ctxKey int

const actorKey ctxKey = iota

// WithActor 把 actor 塞进 ctx。
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey, a)
}

// FromCtx 从 ctx 取 actor；取不到时返回零值与 false。
func FromCtx(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey).(Actor)
	return a, ok
}

// MustFromCtx 强制取 actor；取不到 panic（仅限「鉴权后必有的中间件/handler」路径使用）。
func MustFromCtx(ctx context.Context) Actor {
	a, ok := FromCtx(ctx)
	if !ok {
		panic("actor: not found in context (RequireJWT must run before)")
	}
	return a
}