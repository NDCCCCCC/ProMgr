package attachment_test

// 04-03 Upload service 单测：写盘 + state=temp + UUID stored_path + size/mime 白名单（T-PATH/T-SIZE/T-MIME）。

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
)

var uuidExtRe = regexp.MustCompile(`^[0-9a-fA-F-]{36}\.pdf$`)

// TestUpload_CreatesTempRow：admin 调 Upload → DB 行 state=temp + temp_until>now + UUID stored_path。
func TestUpload_CreatesTempRow(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	att, err := svc.Upload(ctx, admin, attachmentsvc.UploadInput{
		FileName:    "spec.pdf",
		ContentType: "application/pdf",
		SizeBytes:   1024,
		Reader:      strings.NewReader("%PDF-1.4 fake content"),
	})
	require.NoError(t, err)
	require.NotNil(t, att)
	assert.Equal(t, "temp", att.State, "新上传行 state 必须 temp")
	require.NotNil(t, att.TempUntil, "temp_until 必须非 nil")
	assert.True(t, att.TempUntil.After(timeNow()), "temp_until 必须 > now")
	require.NotNil(t, att.UploadedByID)
	assert.Equal(t, admin.UserID, *att.UploadedByID, "uploaded_by_id == actor.UserID")
	assert.Equal(t, uint(0), att.BizID, "未绑定 biz_id 应为 0")
	// stored_path 是 UUID + ext（T-PATH：禁用原文件名拼路径）
	base := filepath.Base(att.StoredPath)
	assert.Regexp(t, uuidExtRe, base, "stored_path 末段必须是 UUID+ext：got %s", base)
	assert.NotContains(t, att.StoredPath, "spec", "stored_path 不应含原文件名")
	// 物理文件落盘
	_, err = os.Stat(att.StoredPath)
	assert.NoError(t, err, "物理文件应已写盘：%s", att.StoredPath)
}

// TestUpload_FilenameSanitize：传 ../../etc/passwd → stored_path 仍是 UUID+ext（T-PATH 缓解）。
func TestUpload_FilenameSanitize(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	att, err := svc.Upload(ctx, admin, attachmentsvc.UploadInput{
		FileName:    "../../etc/passwd",
		ContentType: "application/pdf",
		SizeBytes:   8,
		Reader:      strings.NewReader("whatever"),
	})
	require.NoError(t, err)
	// stored_path 不含 .. / etc/passwd（原文件名仅存 att.FileName）
	assert.NotContains(t, att.StoredPath, "..", "stored_path 不应含路径穿越片段")
	assert.NotContains(t, att.StoredPath, "etc", "stored_path 不应含原文件名片段")
	assert.NotContains(t, att.StoredPath, "passwd", "stored_path 不应含原文件名片段")
	// 文件落在 uploadDir 内（不穿越到上级）
	rel, err := filepath.Rel(uploadDir, att.StoredPath)
	require.NoError(t, err)
	assert.False(t, strings.HasPrefix(rel, ".."), "文件必须落在 uploadDir 内，got rel=%s", rel)
	// 原文件名仅存 FileName 字段
	assert.Equal(t, "../../etc/passwd", att.FileName)
}

// TestUpload_SizeAndMimeGuards：>20MiB 拒收 ErrAttachmentTooLarge；非白名单 MIME 拒收 ErrAttachmentMime。
func TestUpload_SizeAndMimeGuards(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	// 超过 20 MiB + 1
	_, err := svc.Upload(ctx, admin, attachmentsvc.UploadInput{
		FileName:    "big.pdf",
		ContentType: "application/pdf",
		SizeBytes:   attachmentsvc.MaxUploadBytes + 1,
		Reader:      strings.NewReader("x"),
	})
	assert.True(t, errors.Is(err, service.ErrAttachmentTooLarge),
		"超限应返 ErrAttachmentTooLarge(code=10040)，got %v", err)

	// 非白名单 MIME
	_, err = svc.Upload(ctx, admin, attachmentsvc.UploadInput{
		FileName:    "weird.exe",
		ContentType: "application/octet-stream",
		SizeBytes:   16,
		Reader:      strings.NewReader("MZ fake exe"),
	})
	assert.True(t, errors.Is(err, service.ErrAttachmentMime),
		"非白名单 MIME 应返 ErrAttachmentMime(code=10041)，got %v", err)
}

// TestUpload_NoPerm_Fail：用一个**无 attachment:upload 权限**的 actor 验证权限校验生效。
func TestUpload_NoPerm_Fail(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	// 用 seed viewer 用户但只赋予 material:read（去掉 attachment:upload）
	noUpload := actorWithPerms(t, gdb, "viewer", model.RoleViewer, []string{model.PermMaterialRead})
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	_, err := svc.Upload(ctx, noUpload, attachmentsvc.UploadInput{
		FileName: "x.pdf", ContentType: "application/pdf", SizeBytes: 4, Reader: strings.NewReader("data"),
	})
	assert.True(t, errors.Is(err, service.ErrForbidden), "无 attachment:upload 应 ErrForbidden，got %v", err)
}
