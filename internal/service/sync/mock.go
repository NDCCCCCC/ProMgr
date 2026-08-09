// Package sync — mock.go is the deterministic Mock ERP/MES execution (Phase 6 06-03b).
//
// **Q3 locked default (user-approved Option A)**: real-looking deterministic records.
//   - Pulls N NCR rows (3 ≤ N ≤ 7) from the DB by id ASC
//   - Pulls M batch rows (1 ≤ M ≤ 3) from the DB by id ASC
//   - Shapes them as ERP/MES JSON payload {erp_records, batch_records, timestamp, summary}
//   - records_in = len(erp_records); records_out = len(batch_records)
//   - message = "synced N erp, M batch" (short human-readable)
//   - payloadJSON = full JSON dump (persisted to sync_logs.message for demo realism)
//
// **Determinism**: seed = sha256(sync_config_id) → math/rand source.
//   - Same config id always yields same N, M, and identical payload JSON.
//   - Different config ids yield different N, M (within bounds).
//
// **Mock invariants**:
//   - NEVER makes outbound HTTP — it is a MOCK.
//   - No PII / no random external data — uses existing NCR + Batch rows already in DB.
//   - Reuses Phase 5 NCR fields (id/code/status/severity) + Phase 1 Batch fields
//     (id/code/stage/product_id) — no new schema.
//
// RED stub：返 errRedPhase。GREEN 阶段实装真实 MockRun。
package sync

import (
	"context"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
)

// MockResult 是 MockRun 的返回值。
type MockResult struct {
	RecordsIn   int    // len(erp_records) = 3..7
	RecordsOut  int    // len(batch_records) = 1..3
	Message     string // "synced N erp, M batch" 短文案
	PayloadJSON string // 完整 JSON payload（持久化到 sync_logs.message）
}

// MockRun 执行一次 Mock ERP/MES 同步。
//
// 输入 cfg：调用方先从 DB 拉到 SyncConfig 行（含 Enabled 状态 + cfg.ID 用于 seed）。
// 输出 MockResult：counts + short message + full JSON payload。
//
// RED stub：返 errRedPhase。GREEN 阶段实装真实 mock 计算。
func (s *Service) MockRun(ctx context.Context, a actor.Actor, cfg model.SyncConfig) (MockResult, error) {
	_ = ctx
	_ = a
	_ = cfg
	return MockResult{}, errRedPhase
}
