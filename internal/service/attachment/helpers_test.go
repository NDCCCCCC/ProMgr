package attachment_test

// 04-03 attachment service 单测（RED → GREEN）。
//
// 测试 setup 用直接 DB 插入（不依赖被测的 service.Upload，避免 setup 依赖被测方法），
// 仅对「被测方法」调 service，保证 RED 阶段断言失败而非 setup 失败（同 04-02 模式）。

import (
	"context"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

func init() { gin.SetMode(gin.TestMode) }

// newAttachmentSvcDB 打开内存 SQLite + Migrate + Seed（与 04-01/04-02 同款隔离）。
func newAttachmentSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=private&_pragma=foreign_keys(on)", t.Name())
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)
	return gdb
}

// actorByName 从 seed 用户构造 actor（带角色全量 perms）。
func actorByName(t *testing.T, gdb *gorm.DB, name string) (actor.Actor, model.User) {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", name).First(&u).Error)
	role := u.Role
	return actor.FromPerms(u.ID, u.Username, role, model.RolePermissionMatrix[role]), u
}

// writeFileToDisk 在 uploadDir 写一个测试物理文件（用于 GC 测试的「文件双删」断言）。
func writeFileToDisk(t *testing.T, path string, content []byte) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, content, 0o644))
}

// directInsertAttachment 直接 DB 插入一条附件（覆盖 state/temp_until，用于 GC/confirm 测试）。
func directInsertAttachment(t *testing.T, gdb *gorm.DB, state string, tempUntil *time.Time, storedPath string, size int64, uploaderID uint) *model.Attachment {
	t.Helper()
	att := model.Attachment{
		BizType:      model.BizTypeMaterial,
		FileName:     "seed.pdf",
		StoredPath:   storedPath,
		ContentType:  "application/pdf",
		SizeBytes:    size,
		UploadedByID: &uploaderID,
		State:        state,
		TempUntil:    tempUntil,
	}
	require.NoError(t, gdb.Create(&att).Error)
	return &att
}

// actorWithPerms 用 seed 用户（按 name）的 UserID 构造一个自定义 perm 集合的 actor。
// 用于权限缺失场景测试（如去掉 attachment:upload 后调 Upload 应 ErrForbidden）。
func actorWithPerms(t *testing.T, gdb *gorm.DB, name string, role model.Role, perms []string) actor.Actor {
	t.Helper()
	var u model.User
	require.NoError(t, gdb.Where("username = ?", name).First(&u).Error)
	return actor.FromPerms(u.ID, name, role, perms)
}

func timeHour() time.Duration { return time.Hour }
func timeNow() time.Time      { return time.Now() }

// stringReader 构造一个 io.Reader（避免每个测试文件单独 import strings）。
func stringReader(s string) io.Reader { return &stringReadCloser{s: s} }

// stringReadCloser 既是 Reader 又是 Closer（兼容 multipart file.Close()）。
type stringReadCloser struct {
	s   string
	pos int
}

func (r *stringReadCloser) Read(p []byte) (int, error) {
	if r.pos >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.pos:])
	r.pos += n
	return n, nil
}

func (r *stringReadCloser) Close() error { return nil }

var ctx = context.Background()
