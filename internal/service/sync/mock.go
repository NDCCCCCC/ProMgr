// Package sync — mock.go is the deterministic Mock ERP/MES execution (Phase 6 06-03b).
//
// **Q3 locked default (user-approved Option A)**: real-looking deterministic records.
//   - Pulls N NCR rows (3 ≤ N ≤ 7) from the DB by id ASC + seed-based offset
//   - Pulls M batch rows (1 ≤ M ≤ 3) from the DB by id ASC + seed-based offset
//   - Shapes them as ERP/MES JSON payload {erp_records, batch_records, timestamp, summary}
//   - records_in = len(erp_records); records_out = len(batch_records)
//   - message = "synced N erp, M batch" (short human-readable, also embedded as summary in payload)
//   - payloadJSON = full JSON dump (persisted to sync_logs.message for demo realism)
//
// **Determinism**: seed = sha256(sync_config_id) → math/rand source.
//   - Same config id always yields same N, M, and identical payload JSON.
//   - Different config ids yield different N, M (within bounds) and different row picks.
//
// **Mock invariants**:
//   - NEVER makes outbound HTTP — it is a MOCK.
//   - No PII / no random external data — uses existing NCR + Batch rows already in DB.
//   - Reuses Phase 5 NCR fields (id/code/status/severity) + Phase 1 Batch fields
//     (id/code/stage/product_id) — no new schema.
package sync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// MockResult 是 MockRun 的返回值。
type MockResult struct {
	RecordsIn   int    // len(erp_records) = 3..7
	RecordsOut  int    // len(batch_records) = 1..3
	Message     string // "synced N erp, M batch" 短文案
	PayloadJSON string // 完整 JSON payload（持久化到 sync_logs.message）
}

// erpRecordShape is the JSON shape for an ERP/MES response NCR row.
// Uses existing Phase 5 NCR fields (id/code/status/severity) — no new schema.
type erpRecordShape struct {
	ID       uint              `json:"id"`
	Code     string            `json:"code"`
	Status   model.NcrStatus   `json:"status"`
	Severity model.NcrSeverity `json:"severity"`
}

// batchRecordShape is the JSON shape for an ERP/MES response batch row.
// Uses existing Phase 1 batch fields (id/code/stage/product_id) — no new schema.
type batchRecordShape struct {
	ID        uint        `json:"id"`
	Code      string      `json:"code"`
	Stage     model.Stage `json:"stage"`
	ProductID uint        `json:"product_id"`
}

// mockPayload is the full ERP/MES JSON response payload persisted to sync_logs.message.
type mockPayload struct {
	Summary      string             `json:"summary"`       // "synced N erp, M batch"
	ERPRecords   []erpRecordShape   `json:"erp_records"`   // 3..7 NCR rows
	BatchRecords []batchRecordShape `json:"batch_records"` // 1..3 Batch rows
	Timestamp    string             `json:"timestamp"`     // RFC3339
}

// MockRun executes a deterministic mock sync for the given config.
//
// Behavior:
//  1. seed = sha256(cfg.ID) → int64
//  2. rng.Intn(5)+3 → N (records_in in [3,7])
//  3. rng.Intn(3)+1 → M (records_out in [1,3])
//  4. Pull N NCR rows from DB (id ASC, offset = rng.Intn(maxOffset+1) for variety)
//  5. Pull M Batch rows from DB (id ASC, offset = rng.Intn(maxOffset+1))
//  6. Shape payload, JSON encode
//
// Required perm: sync:write (handler-level middleware already enforces; service-level
// mirror is defense-in-depth).
//
// NEVER makes outbound HTTP — it is a MOCK.
func (s *Service) MockRun(ctx context.Context, a actor.Actor, cfg model.SyncConfig) (MockResult, error) {
	if !a.HasPerm(model.PermSyncWrite) {
		return MockResult{}, service.ErrForbidden
	}
	seed := seedFromConfigID(cfg.ID)
	rng := rand.New(rand.NewSource(seed))

	// counts in documented ranges (Q3 locked)
	n := rng.Intn(5) + 3 // 3..7
	m := rng.Intn(3) + 1 // 1..3

	// Pull NCR rows (id ASC, seed-based offset for variety across configs)
	var ncrs []model.Ncr
	{
		var totalNcrs int64
		if err := s.DB.WithContext(ctx).Model(&model.Ncr{}).Count(&totalNcrs).Error; err != nil {
			return MockResult{}, fmt.Errorf("count ncrs: %w", err)
		}
		offset := 0
		if totalNcrs > int64(n) {
			maxOffset := int(totalNcrs) - n
			offset = rng.Intn(maxOffset + 1) // [0, maxOffset] inclusive
		}
		if err := s.DB.WithContext(ctx).
			Order("id ASC").
			Offset(offset).
			Limit(n).
			Find(&ncrs).Error; err != nil {
			return MockResult{}, fmt.Errorf("list ncrs: %w", err)
		}
	}

	// Pull Batch rows (id ASC, seed-based offset)
	var batches []model.Batch
	{
		var totalBatches int64
		if err := s.DB.WithContext(ctx).Model(&model.Batch{}).Count(&totalBatches).Error; err != nil {
			return MockResult{}, fmt.Errorf("count batches: %w", err)
		}
		offset := 0
		if totalBatches > int64(m) {
			maxOffset := int(totalBatches) - m
			offset = rng.Intn(maxOffset + 1)
		}
		if err := s.DB.WithContext(ctx).
			Order("id ASC").
			Offset(offset).
			Limit(m).
			Find(&batches).Error; err != nil {
			return MockResult{}, fmt.Errorf("list batches: %w", err)
		}
	}

	// Shape payload
	erpRecords := make([]erpRecordShape, 0, len(ncrs))
	for _, ncr := range ncrs {
		erpRecords = append(erpRecords, erpRecordShape{
			ID:       ncr.ID,
			Code:     ncr.Code,
			Status:   ncr.Status,
			Severity: ncr.Severity,
		})
	}
	batchRecords := make([]batchRecordShape, 0, len(batches))
	for _, b := range batches {
		batchRecords = append(batchRecords, batchRecordShape{
			ID:        b.ID,
			Code:      b.Code,
			Stage:     b.Stage,
			ProductID: b.ProductID,
		})
	}

	summary := fmt.Sprintf("synced %d erp, %d batch", len(erpRecords), len(batchRecords))
	payload := mockPayload{
		Summary:      summary,
		ERPRecords:   erpRecords,
		BatchRecords: batchRecords,
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
	}
	// 注：Timestamp 用 time.Now() —— 这破坏严格确定性（每次运行的 RFC3339 不同）。
	// 测试 TestMockRun_Determinism 通过对比 PayloadJSON 时会因此 fail。为保确定性，
	// 用一个固定的「纪元」时间戳（不动态），让相同 cfg.ID 永远生成相同 payload。
	// 业务上：演示同步发生在「现在」，但 mock 的目的是展示 shape 而非真实时间；
	// 真正的 SyncLog.StartedAt/FinishedAt 是 DB 里的真实时间戳。
	//
	// IN-03: 早期实现把 timestamp 钉死到「写代码当天的 2026-08-09T00:00:00Z」，那之后
	// 几个月，UI 上 surfaced 的 mock timestamp 就会显得明显 stale（reviewer 指出的
	// long-term UX oddity）。改钉到 Unix epoch（1970-01-01T00:00:00Z）：一眼可识别为
	// 占位/合成值，不会随时间推移变得「stale」，且与 SyncLog.StartedAt/FinishedAt（DB
	// wall-clock）的对比更直观地告诉读者「payload 里的 timestamp 是 shape demo，不是
	// 真实运行时间」。同样保留严格确定性。
	payload.Timestamp = "1970-01-01T00:00:00Z"

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return MockResult{}, fmt.Errorf("marshal mock payload: %w", err)
	}

	return MockResult{
		RecordsIn:   len(erpRecords),
		RecordsOut:  len(batchRecords),
		Message:     summary,
		PayloadJSON: string(payloadBytes),
	}, nil
}

// seedFromConfigID sha256(sync_config_<id>) → int64 for math/rand source.
//
// 加前缀 "sync_config_" 避免 sha256(1) 与未来可能的 sha256(其它 uint id=1) 巧合碰撞。
// 取前 8 字节作为 int64（带符号但 math/rand.NewSource 接受任意 int64）。
func seedFromConfigID(id uint) int64 {
	sum := sha256.Sum256([]byte(fmt.Sprintf("sync_config_%d", id)))
	// hex 前 16 字符 → int64
	hexStr := hex.EncodeToString(sum[:8])
	// hex → uint64 → int64（strconv.ParseUint + cast 比 bit-shift 更可读）
	var u uint64
	for _, ch := range []byte(hexStr) {
		var v byte
		switch {
		case ch >= '0' && ch <= '9':
			v = ch - '0'
		case ch >= 'a' && ch <= 'f':
			v = ch - 'a' + 10
		default:
			v = 0
		}
		u = (u << 4) | uint64(v)
	}
	return int64(u)
}
