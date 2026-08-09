package analytics

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// SearchLibrary is a TDD RED stub returning (nil,nil); real impl lands in GREEN commit.
func (s *Service) SearchLibrary(ctx context.Context, a actor.Actor, filter AnalyticsFilter, kw string) ([]LibraryEntry, error) {
	_ = ctx
	_ = a
	_ = filter
	_ = kw
	return nil, nil
}
