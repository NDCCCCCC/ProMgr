package attachment

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ListByBiz 返某 biz_type+biz_id 的全部 confirmed 附件（state='confirmed' 过滤）。
//
// RED stub：返 errNotImplemented。
func (s *Service) ListByBiz(ctx context.Context, a actor.Actor, bizType model.BizType, bizID uint) ([]model.Attachment, error) {
	_ = ctx
	_ = a
	_ = bizType
	_ = bizID
	return nil, errNotImplemented
}

// GetByID 返单条附件元信息。可见性：state='confirmed' OR att.UploadedByID==actor.UserID
// 任一为真（temp 态只有 owner 能 GET 自己的上传）。
//
// RED stub：返 errNotImplemented。
func (s *Service) GetByID(ctx context.Context, a actor.Actor, id uint) (*model.Attachment, error) {
	_ = ctx
	_ = a
	_ = id
	return nil, errNotImplemented
}

// Delete 删 attachment 行（temp 与 confirmed 均可删）+ os.Remove 物理文件。
// owner 校验：att.UploadedByID==actor.UserID（admin 不豁免 ownership，T-ELEV）。
//
// RED stub：返 errNotImplemented。
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
	_ = ctx
	_ = a
	_ = id
	return errNotImplemented
}
