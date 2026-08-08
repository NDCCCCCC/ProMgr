package attachment

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// ConfirmBatchTx 在单 UPDATE 内把 id IN ? AND state='temp' AND uploaded_by_id=actor.UserID
// 的行 state→'confirmed' + biz_type/biz_id 绑定。
//
// 参数约定（Phase 3 03-02 扩展）：
//   - tx：调用方传入的事务 handle（可为 nil；nil 时走 s.DB 独立连接）。
//     在 nested call（testrecord.SubmitRecordTx）场景下必须传外层 tx，否则会跨连接竞争
//     SQLite WAL 单写锁 → 死锁。独立调用场景（HandleConfirmAttachments）传 nil → 内部走 s.DB。
//
// 安全不变量：
//   - T-ELEV：WHERE 含 uploaded_by_id=actor.UserID 硬条件（非 owner 行不 confirm；admin 不豁免 ownership）
//
// 实现注记（Rule-1 修正 plan 草图）：plan 的 WHERE 含 `biz_type = ?` 条件，但新上传的 temp
// 行 biz_type="" （Upload 显式置空，待 confirm 时才绑定），用目标 bizType（如 "material"）过滤
// 会匹配零行 → ATT-02 主流程不可用。ownership（uploaded_by_id）才是 T-ELEV 的真实不变量；
// biz_type 在 SET 中赋值即可完成绑定。
//
// 部分成功语义：RowsAffected != len(attachmentIDs) 时 slog.Warn 但不报错
//（前端按 ID 回查状态；owner mismatch / 状态非 temp 等均算「跳过」）。
func (s *Service) ConfirmBatchTx(ctx context.Context, tx *gorm.DB, a actor.Actor, bizType model.BizType, bizID uint, attachmentIDs []uint) error {
	if !a.HasPerm(model.PermAttachmentUpload) {
		return service.ErrForbidden
	}
	if len(attachmentIDs) == 0 {
		return nil
	}
	exec := s.DB
	if tx != nil {
		exec = tx
	}
	res := exec.WithContext(ctx).
		Model(&model.Attachment{}).
		Where("id IN ? AND state = ? AND uploaded_by_id = ?", attachmentIDs, "temp", a.UserID).
		Updates(map[string]any{
			"state":    "confirmed",
			"biz_type": string(bizType),
			"biz_id":   bizID,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != int64(len(attachmentIDs)) {
		slog.Warn("attachment confirm partial",
			"expected", len(attachmentIDs), "affected", res.RowsAffected,
			"biz_type", bizType, "biz_id", bizID, "actor", a.UserID)
	}
	return nil
}