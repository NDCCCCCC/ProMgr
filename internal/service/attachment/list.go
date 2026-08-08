package attachment

import (
	"context"
	"errors"
	"os"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ListByBiz 返某 biz_type+biz_id 的全部 confirmed 附件（state='confirmed' 过滤）。
// 读权限用 material:read 作为最低门槛（全员均有）。
func (s *Service) ListByBiz(ctx context.Context, a actor.Actor, bizType model.BizType, bizID uint) ([]model.Attachment, error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, service.ErrForbidden
	}
	var rows []model.Attachment
	if err := s.DB.WithContext(ctx).
		Where("biz_type = ? AND biz_id = ? AND state = ?", bizType, bizID, "confirmed").
		Order("id DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []model.Attachment{}
	}
	return rows, nil
}

// GetByID 返单条附件元信息。可见性：state='confirmed' OR att.UploadedByID==actor.UserID
// 任一为真（temp 态只有 owner 能 GET 自己的上传）。
func (s *Service) GetByID(ctx context.Context, a actor.Actor, id uint) (*model.Attachment, error) {
	if !a.HasPerm(model.PermAttachmentDownload) {
		return nil, service.ErrForbidden
	}
	var att model.Attachment
	if err := s.DB.WithContext(ctx).First(&att, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, err
	}
	// 可见性：confirmed 全员可见；temp 态仅 owner
	if att.State != "confirmed" {
		if att.UploadedByID == nil || *att.UploadedByID != a.UserID {
			return nil, service.ErrNotFound
		}
	}
	return &att, nil
}

// Delete 删 attachment 行（temp 与 confirmed 均可删）+ os.Remove 物理文件。
// owner 校验：att.UploadedByID==actor.UserID（admin 不豁免 ownership，T-ELEV，与 confirm/gc 一致）。
// 物理文件删除失败仅 slog.Warn 不阻塞（与 GC 一致）。
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermAttachmentUpload) {
		return service.ErrForbidden
	}
	var att model.Attachment
	if err := s.DB.WithContext(ctx).First(&att, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return err
	}
	// ownership 硬条件：仅 owner 可删（admin 不豁免）
	if att.UploadedByID == nil || *att.UploadedByID != a.UserID {
		return service.ErrForbidden
	}
	if err := s.DB.WithContext(ctx).Delete(&att).Error; err != nil {
		return err
	}
	// 物理文件删除失败不阻塞（孤儿文件由 GC 兜底）
	if rmErr := os.Remove(att.StoredPath); rmErr != nil && !os.IsNotExist(rmErr) {
		// 不报错；DB 已删，孤儿文件下次 GC 清理
		_ = rmErr
	}
	return nil
}
