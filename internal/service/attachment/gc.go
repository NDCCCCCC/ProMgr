package attachment

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// RunGC 扫 state='temp' AND temp_until<now 的行 → DB Delete + os.Remove 物理文件。
// WHERE 硬编码 state='temp'，**永不删 confirmed**（T-REP 缓解）。
//
// RED stub：返 errNotImplemented。
func (s *Service) RunGC(ctx context.Context, a actor.Actor) (deleted int, freedBytes int64, err error) {
	_ = ctx
	_ = a
	return 0, 0, errNotImplemented
}
