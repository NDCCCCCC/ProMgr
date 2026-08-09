// Package middleware 集中放 gin 中间件。
//
// 鉴权骨架（D-10/D-11/D-12 + STATE.md 不变量）：
//   - JWT() 解析 Bearer 头并把 Actor 注入 c.Set("actor") + ctx
//   - RequirePerm(permCode) 路径级权限码校验，失败返 403 + 信封
//   - RequestID() 给每个请求贴一个 X-Request-ID（便于日志聚合）
package middleware

import (
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/auth"
)

// jwtCache 用 sync.Map 缓存「userID → Actor」，避免每次请求打 DB 拿权限码。
//
// v1 不做运行时改权（D-10）：启动期由 LoadActorCache 一次性载入；进程期内不变。
// 如需热更新权限，重启即可（简单可控）。
var jwtCache sync.Map // map[uint]actor.Actor

// LoadActorCache 在进程启动时调一次，把全部用户 + 角色权限码载入缓存。
//
// 不存在 / 停用 的用户不进缓存，命中失败返 ErrUnauthorized。
func LoadActorCache(db *gorm.DB) error {
	var users []model.User
	if err := db.Find(&users).Error; err != nil {
		return err
	}
	// 预先按 role 把权限码 group 起来，再批量 map user → perms。
	var rps []model.RolePermission
	if err := db.Find(&rps).Error; err != nil {
		return err
	}
	rolePerms := make(map[model.Role][]string, 3)
	for _, rp := range rps {
		rolePerms[rp.Role] = append(rolePerms[rp.Role], rp.PermCode)
	}
	for _, u := range users {
		if u.Status != model.UserStatusActive {
			continue
		}
		a := actor.FromPerms(u.ID, u.Username, u.Role, rolePerms[u.Role])
		jwtCache.Store(u.ID, a)
	}
	slog.Info("jwt cache loaded", "users", len(users))
	return nil
}

// InvalidateCache 清缓存（主要用于测试）。
func InvalidateCache() {
	jwtCache.Range(func(k, _ any) bool {
		jwtCache.Delete(k)
		return true
	})
}

// LookupActor 按 userID 从 jwtCache 取 actor。
//
// 用途：06-03a SSE handler 的 EventSource auth 路径 —— 中间件层用 JWT()，但
// EventSource 不支持自定义 header，06-03a 把 token 放 ?token= query，handler 内部
// 解析后需要查同样的缓存以注入 actor。本函数是 jwtCache 的「只读 export」。
//
// 返回 (zeroActor, false) 当 userID 不在缓存（用户不存在 / 已停用）。
func LookupActor(userID uint) (actor.Actor, bool) {
	v, ok := jwtCache.Load(userID)
	if !ok {
		return actor.Actor{}, false
	}
	a, ok := v.(actor.Actor)
	return a, ok
}

// JWT gin.HandlerFunc —— 解析 Authorization: Bearer <token>，注入 actor。
//
// 失败统一 401 + 信封 `{code:10001, message:"未登录或登录已过期"}`。
// 缺头 / 格式错 / 过期 / 签名错 都走同一路径。
func JWT(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if raw == "" || !strings.HasPrefix(raw, "Bearer ") {
			writeUnauthorized(c, "缺少 Bearer token")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(raw, "Bearer ")
		claims, err := authSvc.ParseToken(tokenStr)
		if err != nil {
			writeUnauthorized(c, "token 无效或已过期")
			c.Abort()
			return
		}

		// 缓存命中
		var a actor.Actor
		if v, ok := jwtCache.Load(claims.Sub); ok {
			a = v.(actor.Actor)
		} else {
			// 缓存 miss（理论不应发生，LoadActorCache 已覆盖全部 active 用户）
			// —— 但若 DB 删过用户或缓存被外部清空，需兜底返 401。
			writeUnauthorized(c, "用户不存在或已停用")
			c.Abort()
			return
		}

		PutGin(c, a)
		c.Next()
	}
}

// IsAuthed 轻量变种：JWT 但不强制要求 token（兼容可选登录场景）。
// v1 不需要 —— 仅 JWT + RequirePerm 两档。
func IsAuthed(authSvc *auth.Service) gin.HandlerFunc {
	return JWT(authSvc)
}

// writeUnauthorized 写 401 + 信封（业务码 10001）。
func writeUnauthorized(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(401, gin.H{
		"code":    service.CodeUnauthorized,
		"message": msg,
		"data":    nil,
	})
}

// tokenTTLDuration 仅用于测试：调整 default TTL。
var tokenTTLDuration = 24 * time.Hour