// Package auth 提供「登录 / 当前用户 / 密码哈希 / JWT 签发与解析」业务用例。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http。
// 错误用 sentinel（service.ErrUnauthorized / ErrForbidden / ErrValidation），
// 由 handler 层统一映射成 HTTP 状态码 + 信封体。
package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

// Service 是 auth 用例的聚合根。
type Service struct {
	DB     *gorm.DB
	Secret []byte
	// TokenTTL 是 access token 有效期；默认 24h（D-18 决策：单 token，refresh 延后 v2）。
	TokenTTL time.Duration
}

// NewService 构造 Service；secret 必须非空。
func NewService(db *gorm.DB, secret []byte) *Service {
	return &Service{DB: db, Secret: secret, TokenTTL: 24 * time.Hour}
}

// Login 入参。
type LoginInput struct {
	Username string
	Password string
}

// LoginResult 出参。
type LoginResult struct {
	Token     string
	ExpiresIn int64 // 秒
	UserID    uint
	Role      model.Role
}

// ErrBadCredentials 是「用户名或密码错误」的 sentinel —— service 通用包外暴露，
// handler 翻译为 401 + 信封。
var ErrBadCredentials = errors.New("用户名或密码错误")

// Login 校验用户名+密码，成功后签发 JWT。
//
// 校验顺序（D-12 + D-14）：
//   - 找不到用户名 → ErrBadCredentials（避免暴露用户名是否存在）
//   - 账号已停用   → ErrBadCredentials（避免暴露账号状态）
//   - 密码 bcrypt 不匹配 → ErrBadCredentials
//   - 成功 → IssueToken + 返 LoginResult
func (s *Service) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	if in.Username == "" || in.Password == "" {
		return nil, fmt.Errorf("%w: username/password required", service.ErrValidation)
	}

	var u model.User
	if err := s.DB.WithContext(ctx).Where("username = ?", in.Username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBadCredentials
		}
		return nil, fmt.Errorf("lookup user: %w", err)
	}
	if u.Status != model.UserStatusActive {
		return nil, ErrBadCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)); err != nil {
		return nil, ErrBadCredentials
	}

	role := u.Role
	tok, err := s.IssueToken(u.ID, role)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}
	return &LoginResult{
		Token:     tok,
		ExpiresIn: int64(s.TokenTTL.Seconds()),
		UserID:    u.ID,
		Role:      role,
	}, nil
}

// ListUsersFilter 是 ListUsers 的可选过滤条件（空 = 全部用户）。
//
// Role 与 ActiveOnly 都是可选的；零值 ListUsersFilter{} 返回全部用户。
// 用于 8D D1/D5/D7 picker 等场景：UI 一般传 ActiveOnly=true 仅拉可用账号。
type ListUsersFilter struct {
	Role       model.Role
	ActiveOnly bool
}

// ListUsers 按 id ASC 列出用户，可选用 Role / ActiveOnly 收窄。
//
// 不分页：picker 列表需要全部 active 用户（演示库 4 条；线上规模亦有限，全员可见才便于组队）。
// PasswordHash 字段在 model 已 `json:"-"`，本方法返回的 *model.User 由 handler 层 DTO 再剥一遍
// （defense-in-depth：handler 显式不映射 PasswordHash 到响应 DTO）。
func (s *Service) ListUsers(ctx context.Context, f ListUsersFilter) ([]model.User, error) {
	q := s.DB.WithContext(ctx).Order("id ASC")
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.ActiveOnly {
		q = q.Where("status = ?", model.UserStatusActive)
	}
	var users []model.User
	if err := q.Find(&users).Error; err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}

// Me 返回当前用户信息（含权限码），供 /api/v1/me 使用。
type MeInfo struct {
	UserID      uint        `json:"user_id"`
	Username    string      `json:"username"`
	DisplayName string      `json:"display_name"`
	Role        model.Role  `json:"role"`
	Perms       []string    `json:"perms"`
}

// Me 通过 userID 取用户信息 + 权限码。
func (s *Service) Me(ctx context.Context, userID uint) (*MeInfo, error) {
	var u model.User
	if err := s.DB.WithContext(ctx).First(&u, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrUnauthorized
		}
		return nil, fmt.Errorf("lookup user: %w", err)
	}
	if u.Status != model.UserStatusActive {
		return nil, service.ErrUnauthorized
	}

	perms, err := s.permsForRole(ctx, u.Role)
	if err != nil {
		return nil, err
	}
	return &MeInfo{
		UserID:      u.ID,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		Role:        u.Role,
		Perms:       perms,
	}, nil
}

func (s *Service) permsForRole(ctx context.Context, role model.Role) ([]string, error) {
	var rows []model.RolePermission
	if err := s.DB.WithContext(ctx).Where("role = ?", role).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("lookup role perms: %w", err)
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.PermCode)
	}
	return out, nil
}

// HashPassword 暴露给 seed / 后续管理 API 用；seed 走 bcrypt.MinCost 提速。
func HashPassword(plain string, cost int) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

// VerifyPassword 暴露给登录以外的密码校验场景（如 admin 改自己密码）。
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// customClaims 是我们使用的 JWT claims 体（D-18 决策）。
type customClaims struct {
	Sub  uint        `json:"sub"`
	Role model.Role  `json:"role"`
	jwt.RegisteredClaims
}

// IssueToken 用 HS256 + secret 签发 token；过期时间 = now + TokenTTL。
func (s *Service) IssueToken(userID uint, role model.Role) (string, error) {
	now := time.Now()
	claims := customClaims{
		Sub:  userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.TokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(s.Secret)
}

// ParseToken 解析并验签；过期 / 签名错 / 格式错都返 ErrUnauthorized。
//
// v5 已用 NumericDate 实现 exp/nbf/iat 自动校验；err 直接透传，由调用方 Is 判别。
func (s *Service) ParseToken(tokenStr string) (*customClaims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &customClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Method.Alg())
		}
		return s.Secret, nil
	})
	if err != nil {
		// 过期 / 签名错 / 格式错统一映射为 ErrUnauthorized。
		return nil, fmt.Errorf("%w: %v", service.ErrUnauthorized, err)
	}
	claims, ok := tok.Claims.(*customClaims)
	if !ok || !tok.Valid {
		return nil, service.ErrUnauthorized
	}
	return claims, nil
}