// Package sync — retry.go is the manual retry endpoint service (Phase 6 06-03b).
//
// RetryLog re-executes a prior sync_log:
//   1. Load the prior SyncLog row by logID
//   2. Fetch its SyncConfig (rejects if disabled)
//   3. Call MockRun with the same config (deterministic — yields identical counts/payload)
//   4. Persist a new SyncLog row whose Message field encodes the linkage to the original
//      via prefix "[retry of #X] " (NO new column — honors "no new GORM models" invariant)
//
// **Threat model T-06-03b-1 mitigation**: admin-gated manual retry is UNBOUNDED per plan
// (admin clicks Retry N times → N new log rows). The exponential backoff (1s/4s/16s) cap
// applies to AUTOMATIC retry scheduling which does NOT exist in this mock — there is no
// cron-driven retry. Documented as deviation: plan describes a feature (auto-retry with
// backoff) that doesn't apply to the mock slice.
//
// RED stub：返 errRedPhase。GREEN 阶段实装真实重试逻辑。
package sync

import (
	"context"

	"github.com/CPIC/promgr/internal/service/actor"
)

// RetryLog re-executes a prior sync_log; returns the new SyncLog ID.
//
// RED stub：返 errRedPhase。
func (s *Service) RetryLog(ctx context.Context, a actor.Actor, logID uint) (newLogID uint, err error) {
	_ = ctx
	_ = a
	_ = logID
	return 0, errRedPhase
}
