// auth_test.go —— Login / Password / Token 单测。
package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
)

// openTestDB 返回「内存 SQLite + Migrate + SeedIfEmpty」的 DB，供 service 测试复用。
func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "file::memory:?cache=shared&_pragma=foreign_keys(on)"
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	return gdb
}

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("hello", bcrypt.MinCost)
	require.NoError(t, err)
	require.True(t, VerifyPassword(hash, "hello"))
	require.False(t, VerifyPassword(hash, "world"))
}

func TestIssueAndParseToken(t *testing.T) {
	s := NewService(nil, []byte("secret"))
	tok, err := s.IssueToken(42, model.RoleAdmin)
	require.NoError(t, err)
	require.NotEmpty(t, tok)

	claims, err := s.ParseToken(tok)
	require.NoError(t, err)
	require.Equal(t, uint(42), claims.Sub)
	require.Equal(t, model.RoleAdmin, claims.Role)
	require.True(t, claims.ExpiresAt.After(time.Now()))
}

func TestParseTokenExpired(t *testing.T) {
	s := &Service{Secret: []byte("s"), TokenTTL: -time.Minute}
	tok, err := s.IssueToken(7, model.RoleTester)
	require.NoError(t, err)
	_, err = s.ParseToken(tok)
	require.Error(t, err)
	require.True(t, errors.Is(err, service.ErrUnauthorized))
}

func TestParseTokenBadSignature(t *testing.T) {
	s1 := NewService(nil, []byte("secret1"))
	s2 := NewService(nil, []byte("secret2"))
	tok, _ := s1.IssueToken(1, model.RoleAdmin)
	_, err := s2.ParseToken(tok)
	require.Error(t, err)
	require.True(t, errors.Is(err, service.ErrUnauthorized))
}

func TestLoginAndMe(t *testing.T) {
	gdb := openTestDB(t)
	s := NewService(gdb, []byte("test-secret"))

	// 错误密码
	_, err := s.Login(context.Background(), LoginInput{Username: "admin", Password: "wrong"})
	require.ErrorIs(t, err, ErrBadCredentials)

	// 正确密码
	res, err := s.Login(context.Background(), LoginInput{Username: "admin", Password: "123456"})
	require.NoError(t, err)
	require.NotEmpty(t, res.Token)
	require.Equal(t, model.RoleAdmin, res.Role)

	// /me
	me, err := s.Me(context.Background(), res.UserID)
	require.NoError(t, err)
	require.Equal(t, "admin", me.Username)
	require.Equal(t, model.RoleAdmin, me.Role)
	require.NotEmpty(t, me.Perms)
	require.Contains(t, me.Perms, model.PermProductWrite)
}

func TestLoginUnknownUser(t *testing.T) {
	gdb := openTestDB(t)
	s := NewService(gdb, []byte("s"))
	_, err := s.Login(context.Background(), LoginInput{Username: "nope", Password: "x"})
	require.ErrorIs(t, err, ErrBadCredentials)
}

func TestLoginValidation(t *testing.T) {
	gdb := openTestDB(t)
	s := NewService(gdb, []byte("s"))
	_, err := s.Login(context.Background(), LoginInput{Username: "", Password: "x"})
	require.True(t, errors.Is(err, service.ErrValidation))
}