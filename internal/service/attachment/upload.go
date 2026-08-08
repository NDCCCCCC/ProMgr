package attachment

import (
	"context"
	"fmt"
	"io"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// errNotImplemented 是 RED 阶段的非哨兵占位错误（04-02 模式：避免 sentinel 巧合
// 让断言特定哨兵的测试假 GREEN；GREEN 阶段被真实实现替换）。
var errNotImplemented = fmt.Errorf("attachment: not implemented (RED stub)")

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
// RED stub：返 errNotImplemented。
func (s *Service) Upload(ctx context.Context, a actor.Actor, in UploadInput) (*model.Attachment, error) {
	_ = ctx
	_ = a
	_ = in
	return nil, errNotImplemented
}
