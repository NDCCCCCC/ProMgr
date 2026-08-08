package service

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
)

// Actor 是当前请求的「人」抽象。
//
// service 层不感知 gin.Context / http.Request —— 鉴权信息由 handler 抽出后
// 透传进来。这样 service 既能在 HTTP 路径里跑，也能在 cron / CLI 路径里跑。
type Actor struct {
	UserID   uint
	Username string
	Role     model.Role
	// Perms 是该用户实际拥有的权限码（已合并 role default + 后续 user-specific 扩展）。
	Perms map[string]struct{}
}

// HasPerm 检查 actor 是否拥有给定权限码。
func (a Actor) HasPerm(code string) bool {
	if _, ok := a.Perms[code]; ok {
		return true
	}
	return false
}

// IsAdmin 快速判断，避免在 service 里反复写 a.Role == model.RoleAdmin。
func (a Actor) IsAdmin() bool { return a.Role == model.RoleAdmin }

// ctxKey 是不可导出的 context key 类型，避免与其它包串扰。
type ctxKey string

const actorCtxKey ctxKey = "actor"

// WithActor 把 actor 塞进 ctx。handler 层从 JWT 解析后调用。
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorCtxKey, a)
}

// ActorFromCtx 从 ctx 取出 actor。取不到时返回零值（UserID==0），由 use case 自行判别。
func ActorFromCtx(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorCtxKey).(Actor)
	return a, ok
}

// Deps 是所有业务 service 聚合根（main.go 装配后注入 handler.API）。
//
// 历史包袱：之前用 Services{} 空结构体是占位。01-03 起需要装 Product/Batch/Auth 等
// 具体 service。改用 Deps{} 让 main.go 显式传依赖。
type Deps struct {
	Auth    any // *auth.Service — 用 any 避免 service 包导入 auth 子包破坏分层
	Product any // *product.Service
	Batch   any // *batch.Service
	// Phase 2：看板聚合根。handler 用 *handler.BoardAggregate（board 包的三个 service
	// 聚合体）；这里仍用 any 避免 service 包反向依赖 handler 或 board 子包。
	Board any
}