package attachment

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// RunGC 扫 state='temp' AND temp_until<now 的行 → DB Delete + os.Remove 物理文件。
//
// 安全不变量：
//   - T-REP：WHERE 硬编码 state='temp'，**永不删 confirmed**（哪怕 confirmed 行 temp_until 过期也不动）
//
// 顺序保证：DB Delete 在前 os.Remove 在后。os.Remove 失败时 DB 已删不回滚（避免孤儿行）；
// 孤儿文件由下次 GC 重试，可接受（PITFALLS §10）。
func (s *Service) RunGC(ctx context.Context, a actor.Actor) (deleted int, freedBytes int64, err error) {
	if !a.HasPerm(model.PermAttachmentGC) {
		return 0, 0, service.ErrForbidden
	}
	// T-REP：WHERE 硬编码 state='temp'（永不删 confirmed）。
	var expired []model.Attachment
	if err := s.DB.WithContext(ctx).
		Where("state = ? AND temp_until < ?", "temp", time.Now()).
		Find(&expired).Error; err != nil {
		return 0, 0, err
	}
	if len(expired) == 0 {
		return 0, 0, nil
	}
	for i := range expired {
		att := expired[i]
		// 先 DB 删（err 仅 log，不阻塞其他行）
		if delErr := s.DB.WithContext(ctx).Delete(&att).Error; delErr != nil {
			slog.Error("attachment gc: db delete failed", "id", att.ID, "err", delErr)
			continue
		}
		// 再 os.Remove 物理文件（err 仅 warn，DB 已删不回滚 —— 孤儿文件由下次 GC 重试）
		if rmErr := os.Remove(att.StoredPath); rmErr != nil && !os.IsNotExist(rmErr) {
			slog.Warn("attachment gc: file remove failed (orphan)", "id", att.ID, "path", att.StoredPath, "err", rmErr)
		}
		freedBytes += att.SizeBytes
		deleted++
	}
	slog.Info("attachment gc done", "deleted", deleted, "freed_bytes", freedBytes)
	return deleted, freedBytes, nil
}
