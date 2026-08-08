package attachment_test

// 04-03 RunGC 单测：temp+expired 行 DB+文件双删；confirmed 行永不删（WHERE 硬编码 state='temp'，T-REP）。

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
)

// TestRunGC_DeletesExpiredAndFiles：temp+expired 双删；temp+fresh 保留。
func TestRunGC_DeletesExpiredAndFiles(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	// expired: temp + temp_until=now-1h + 物理文件
	expiredPath := uploadDir + "/expired-uuid.pdf"
	writeFileToDisk(t, expiredPath, []byte("expired-content"))
	directInsertAttachment(t, gdb, "temp", ptrTime(timeNow().Add(-time.Hour)), expiredPath, 1024, admin.UserID)

	// fresh: temp + temp_until=now+1h + 物理文件
	freshPath := uploadDir + "/fresh-uuid.pdf"
	writeFileToDisk(t, freshPath, []byte("fresh-content"))
	directInsertAttachment(t, gdb, "temp", ptrTime(timeNow().Add(time.Hour)), freshPath, 2048, admin.UserID)

	deleted, freed, err := svc.RunGC(ctx, admin)
	require.NoError(t, err)
	assert.Equal(t, 1, deleted, "仅删 1 条过期行")
	assert.Equal(t, int64(1024), freed, "freed_bytes == 过期行 size")

	// expired 行已从 DB 删除 / 物理文件已删
	var count int64
	require.NoError(t, gdb.Model(&model.Attachment{}).Where("stored_path = ?", expiredPath).Count(&count).Error)
	assert.EqualValues(t, 0, count, "expired 行应已从 DB 删除")
	_, statErr := os.Stat(expiredPath)
	assert.True(t, os.IsNotExist(statErr), "expired 物理文件应已删除")

	// fresh 行保留 / 物理文件保留
	require.NoError(t, gdb.Model(&model.Attachment{}).Where("stored_path = ?", freshPath).Count(&count).Error)
	assert.EqualValues(t, 1, count, "fresh 行应保留")
	_, statErr = os.Stat(freshPath)
	assert.NoError(t, statErr, "fresh 物理文件应保留")
}

// TestRunGC_NeverDeletesConfirmed：state='confirmed' + temp_until 过期 也不被删（WHERE 硬编码 state='temp'，T-REP）。
func TestRunGC_NeverDeletesConfirmed(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	// confirmed 但 temp_until 已过期（违反 TTL 但已确认 —— 不应被 GC）
	confirmedPath := uploadDir + "/confirmed-uuid.pdf"
	writeFileToDisk(t, confirmedPath, []byte("confirmed-content"))
	directInsertAttachment(t, gdb, "confirmed", ptrTime(timeNow().Add(-time.Hour)), confirmedPath, 4096, admin.UserID)

	// temp + 过期（应被删）
	tempPath := uploadDir + "/temp-uuid.pdf"
	writeFileToDisk(t, tempPath, []byte("temp-content"))
	directInsertAttachment(t, gdb, "temp", ptrTime(timeNow().Add(-time.Hour)), tempPath, 512, admin.UserID)

	deleted, _, err := svc.RunGC(ctx, admin)
	require.NoError(t, err)
	assert.Equal(t, 1, deleted, "仅删 temp+expired，confirmed 不动")

	// confirmed 行 + 文件双存
	var confirmedRow model.Attachment
	require.NoError(t, gdb.Where("stored_path = ?", confirmedPath).First(&confirmedRow).Error)
	assert.Equal(t, "confirmed", confirmedRow.State, "confirmed 行不被 GC")
	_, statErr := os.Stat(confirmedPath)
	assert.NoError(t, statErr, "confirmed 物理文件保留")
}

// TestRunGC_NoPerm：非 admin（无 attachment:gc）调 RunGC → ErrForbidden（GC admin only per D-22）。
func TestRunGC_NoPerm(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	tester, _ := actorByName(t, gdb, "tester1") // tester 无 attachment:gc
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	_, _, err := svc.RunGC(ctx, tester)
	assert.True(t, err == service.ErrForbidden || (err != nil && err.Error() == service.ErrForbidden.Error()),
		"非 admin 调 GC 应 ErrForbidden，got %v", err)
}

func ptrTime(t time.Time) *time.Time { return &t }
