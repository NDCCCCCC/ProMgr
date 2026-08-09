package analytics

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// NGTrend is a TDD RED stub returning (nil,nil); real impl lands in GREEN commit.
func (s *Service) NGTrend(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]TrendPoint, error) {
	_ = ctx
	_ = a
	_ = filter
	return nil, nil
}
