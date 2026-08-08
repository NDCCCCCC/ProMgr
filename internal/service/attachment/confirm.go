package attachment

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ConfirmBatchTx 在单 UPDATE 内把 id IN ? AND biz_type=? AND state='temp'
// AND uploaded_by_id=actor.UserID 的行 state→'confirmed' + biz_id=绑定（T-ELEV ownership 硬条件）。
//
// RED stub：返 errNotImplemented。
func (s *Service) ConfirmBatchTx(ctx context.Context, a actor.Actor, bizType model.BizType, bizID uint, attachmentIDs []uint) error {
	_ = ctx
	_ = a
	_ = bizType
	_ = bizID
	_ = attachmentIDs
	return errNotImplemented
}
