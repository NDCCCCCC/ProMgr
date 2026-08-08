package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/service/actor"
)

// FromGin 是 gin 适配：从 c.Get("actor") 取 actor。
//
// 由 middleware 包提供（而非 actor 包），是为了让 actor 包不依赖 gin
// —— 配合 scripts/check_layering.sh 的不变量。
func FromGin(c *gin.Context) (actor.Actor, bool) {
	v, ok := c.Get("actor")
	if !ok {
		return actor.Actor{}, false
	}
	a, ok := v.(actor.Actor)
	return a, ok
}

// PutGin 把 actor 写入 gin.Context 与 c.Request.Context()，供后续 handler/service 取用。
func PutGin(c *gin.Context, a actor.Actor) {
	c.Set("actor", a)
	c.Set("user_id", a.UserID)
	ctx := actor.WithActor(c.Request.Context(), a)
	c.Request = c.Request.WithContext(ctx)
}