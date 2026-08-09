package analytics

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// ParetoByDefect is a TDD RED stub returning (nil,nil); real impl lands in GREEN commit.
//
// 签名与最终实现一致，让 RED 测试可编译并失败（而非 build error）。
func (s *Service) ParetoByDefect(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]ParetoPoint, error) {
	_ = ctx
	_ = a
	_ = filter
	return nil, nil
}
