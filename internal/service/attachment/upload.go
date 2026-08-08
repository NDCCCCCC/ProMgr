package attachment

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Service 是附件业务用例的聚合根（1:1 镜像 product.Service + auth.Service 模式）。
type Service struct {
	DB        *gorm.DB
	UploadDir string
	TempTTL   time.Duration
}

// NewService 构造 Service。
func NewService(db *gorm.DB, uploadDir string, tempTTL time.Duration) *Service {
	return &Service{DB: db, UploadDir: uploadDir, TempTTL: tempTTL}
}

// MaxUploadBytes 是单文件大小上限（20 MiB，T-SIZE 缓解）。
const MaxUploadBytes = 20 * 1024 * 1024

// allowedMimeTypes 是允许上传的 Content-Type 白名单（T-MIME 缓解）。
var allowedMimeTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
	"application/vnd.ms-excel": true,
	"text/csv": true,
}

// UploadInput 是 Upload 的入参。
type UploadInput struct {
	FileName    string
	ContentType string
	SizeBytes   int64
	Reader      io.Reader
}

// Upload 接收单文件，写盘 + 写 DB（state=temp，D-12/D-17/D-18）。
//
// 安全不变量：
//   - T-PATH：stored_name := uuid + ext（**禁用原文件名拼路径**）；原文件名仅存 att.FileName
//   - T-SIZE：SizeBytes > MaxUploadBytes → ErrAttachmentTooLarge
//   - T-MIME：ContentType 不在白名单 → ErrAttachmentMime
//
// 写盘与写 DB 不在同一 tx（文件系统非事务资源）：写盘成功后写 DB，DB 失败则 os.Remove 清理物理文件。
func (s *Service) Upload(ctx context.Context, a actor.Actor, in UploadInput) (*model.Attachment, error) {
	if !a.HasPerm(model.PermAttachmentUpload) {
		return nil, service.ErrForbidden
	}
	if in.SizeBytes > MaxUploadBytes {
		return nil, service.ErrAttachmentTooLarge
	}
	if !allowedMimeTypes[in.ContentType] {
		return nil, service.ErrAttachmentMime
	}

	// T-PATH：stored_name 用 UUID + 原扩展名；原文件名不参与路径拼接。
	ext := filepath.Ext(in.FileName)
	storedName := uuid.New().String() + ext
	storedPath := filepath.Join(s.UploadDir, storedName)

	// 首次启动兜底：确保 uploadDir 存在（0755）。
	if err := os.MkdirAll(s.UploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("attachment: mkdir upload dir: %w", err)
	}
	// O_EXCL 防覆盖（UUID 碰撞理论上不可能，深度防御）。
	f, err := os.OpenFile(storedPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("attachment: create stored file: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, in.Reader); err != nil {
		// 写盘失败清理半成品文件
		_ = os.Remove(storedPath)
		return nil, fmt.Errorf("attachment: write stored file: %w", err)
	}

	tu := time.Now().Add(s.TempTTL)
	att := &model.Attachment{
		BizType:      "",
		BizID:        0,
		FileName:     in.FileName,
		StoredPath:   storedPath,
		ContentType:  in.ContentType,
		SizeBytes:    in.SizeBytes,
		UploadedByID: &a.UserID,
		State:        "temp",
		TempUntil:    &tu,
	}
	if err := s.DB.WithContext(ctx).Create(att).Error; err != nil {
		// DB 写失败清理物理文件（避免孤儿文件）
		_ = os.Remove(storedPath)
		return nil, fmt.Errorf("attachment: create db row: %w", err)
	}
	return att, nil
}
