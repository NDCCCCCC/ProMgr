package analytics

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// StageDistribution is a TDD RED stub returning (nil,nil); real impl lands in GREEN commit.
func (s *Service) StageDistribution(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]StageBucket, error) {
	_ = ctx
	_ = a
	_ = filter
	return nil, nil
}
