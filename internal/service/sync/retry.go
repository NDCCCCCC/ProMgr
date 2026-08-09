// Package sync — retry.go is the manual retry endpoint service (Phase 6 06-03b).
//
// RetryLog re-executes a prior sync_log:
//  1. Load the prior SyncLog row by logID
//  2. Fetch its SyncConfig (rejects if not found)
//  3. Call MockRun with the same config (deterministic — yields identical counts/payload)
//  4. Persist a new SyncLog row whose Message field encodes the linkage to the original
//     via prefix "[retry of #X] " (NO new column — honors "no new GORM models" invariant
//     per 06-03b resume_context: model/sync.go SyncLog has NO retry_of_log_id column)
//
// **Threat model T-06-03b-1 mitigation**: admin-gated manual retry is UNBOUNDED per plan
// ("unbounded manual retry allowed; admin gated"). The exponential backoff (1s/4s/16s) cap
// applies to AUTOMATIC retry scheduling which does NOT exist in this mock — there is no
// cron-driven retry. The cap is moot; documented as deviation in SUMMARY.
package sync

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// RetryLog re-executes a prior sync_log; returns the new SyncLog ID.
//
// 流程：
//  1. ctx + actor perm check (sync:write)
//  2. Load prior SyncLog(logID)；不存在 → ErrSyncLogNotFound
//  3. Load its SyncConfig；不存在 → ErrSyncConfigNotFound
//  4. MockRun with same config → 新的 MockResult
//  5. Persist new SyncLog row with:
//     - ConfigID = original.ConfigID
//     - Result = success (mock 永远成功；如需演示 failed 可由 admin 手动 INSERT)
//     - RecordsIn/RecordsOut = MockRun counts
//     - Message = "[retry of #X] " + MockRun.PayloadJSON（编码 retry 链接）
//     - StartedAt/FinishedAt = now（mock 是同步执行）
//  6. Return new log ID
func (s *Service) RetryLog(ctx context.Context, a actor.Actor, logID uint) (uint, error) {
	if !a.HasPerm(model.PermSyncWrite) {
		return 0, service.ErrForbidden
	}

	// 1. Load prior log
	var orig model.SyncLog
	if err := s.DB.WithContext(ctx).First(&orig, logID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, service.ErrSyncLogNotFound
		}
		return 0, fmt.Errorf("lookup sync_log: %w", err)
	}

	// 2. Load its config
	var cfg model.SyncConfig
	if err := s.DB.WithContext(ctx).First(&cfg, orig.ConfigID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, service.ErrSyncConfigNotFound
		}
		return 0, fmt.Errorf("lookup sync_config: %w", err)
	}
	// WR-09: 与 RunConfig 一致 —— 禁用的配置不允许通过 retry 路径绕过。原 RetryLog
	// 无条件 re-execute，admin 把配置置为 disabled 期望「不再跑」，但 retry 仍能触发
	// 新的运行，行为不一致。plan 注释里的「unbounded retry」只针对次数，不针对 enabled 开关。
	if !cfg.Enabled {
		return 0, service.ErrSyncConfigDisabled
	}

	// 3. Re-run mock（deterministic — 同一 cfg.ID 必产生相同 counts/payload）
	result, err := s.MockRun(ctx, a, cfg)
	if err != nil {
		return 0, err
	}

	// 4. Persist new log row with retry linkage encoded in Message field
	now := time.Now()
	newLog := model.SyncLog{
		ConfigID:   orig.ConfigID,
		Result:     model.SyncResultSuccess,
		RecordsIn:  result.RecordsIn,
		RecordsOut: result.RecordsOut,
		Message:    fmt.Sprintf("[retry of #%d] %s", orig.ID, result.PayloadJSON),
		StartedAt:  now,
		FinishedAt: &now,
	}
	if err := s.DB.WithContext(ctx).Create(&newLog).Error; err != nil {
		return 0, fmt.Errorf("create retry sync_log: %w", err)
	}
	return newLog.ID, nil
}

// ListLogsFilter is the filter + pagination input for ListLogs.
type ListLogsFilter struct {
	ConfigID *uint   // optional filter by config_id
	Result   string  // optional filter by result (success / partial / failed)
	Page     int
	PageSize int
}

// ListLogs lists sync logs with optional filter + pagination. Returns (items, total, err).
//
// 权限 sync:read（middleware 已 enforce；service 层做防御性 double-check）。
// 不在 SyncLog 上做任何状态机修改 —— read-only 路径。
func (s *Service) ListLogs(ctx context.Context, a actor.Actor, filter ListLogsFilter) ([]model.SyncLog, int64, error) {
	if !a.HasPerm(model.PermSyncRead) {
		return nil, 0, service.ErrForbidden
	}
	q := s.DB.WithContext(ctx).Model(&model.SyncLog{}).Order("id DESC")
	if filter.ConfigID != nil {
		q = q.Where("config_id = ?", *filter.ConfigID)
	}
	if filter.Result != "" {
		q = q.Where("result = ?", filter.Result)
	}

	page := filter.Page
	pageSize := filter.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count sync_logs: %w", err)
	}
	var items []model.SyncLog
	if err := q.Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list sync_logs: %w", err)
	}
	return items, total, nil
}

// GetLog fetches a single sync log row by id. Used by handler after RetryLog returns newLogID.
func (s *Service) GetLog(ctx context.Context, a actor.Actor, logID uint) (*model.SyncLog, error) {
	if !a.HasPerm(model.PermSyncRead) {
		return nil, service.ErrForbidden
	}
	var log model.SyncLog
	if err := s.DB.WithContext(ctx).First(&log, logID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrSyncLogNotFound
		}
		return nil, fmt.Errorf("lookup sync_log: %w", err)
	}
	return &log, nil
}

// RunConfig is the convenience wrapper called by HandleRunSync:
//  1. ctx + actor perm check (sync:write)
//  2. Load SyncConfig(id)；不存在 → ErrSyncConfigNotFound；禁用 → ErrSyncConfigDisabled
//  3. MockRun with same config
//  4. Persist new SyncLog row（Message = MockRun.PayloadJSON，无 retry 前缀）
//  5. Update SyncConfig.LastSyncAt
//  6. Return the new SyncLog row（handler 序列化为 syncLogDTO）
func (s *Service) RunConfig(ctx context.Context, a actor.Actor, cfgID uint) (*model.SyncLog, error) {
	if !a.HasPerm(model.PermSyncWrite) {
		return nil, service.ErrForbidden
	}

	// Load config（双端校验：service 层 + middleware RequirePerm 都查 sync:write；
	// T-06-03b-2 mitigation：enabled=false 拒绝运行，admin 想跑必须先 PATCH enabled=true）
	var cfg model.SyncConfig
	if err := s.DB.WithContext(ctx).First(&cfg, cfgID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrSyncConfigNotFound
		}
		return nil, fmt.Errorf("lookup sync_config: %w", err)
	}
	if !cfg.Enabled {
		return nil, service.ErrSyncConfigDisabled
	}

	// Run mock
	result, err := s.MockRun(ctx, a, cfg)
	if err != nil {
		return nil, err
	}

	// Persist log row
	now := time.Now()
	logRow := model.SyncLog{
		ConfigID:   cfg.ID,
		Result:     model.SyncResultSuccess,
		RecordsIn:  result.RecordsIn,
		RecordsOut: result.RecordsOut,
		Message:    result.PayloadJSON,
		StartedAt:  now,
		FinishedAt: &now,
	}
	if err := s.DB.WithContext(ctx).Create(&logRow).Error; err != nil {
		return nil, fmt.Errorf("create sync_log: %w", err)
	}

	// Update config.LastSyncAt
	cfg.LastSyncAt = &now
	if err := s.DB.WithContext(ctx).Model(&cfg).Update("last_sync_at", now).Error; err != nil {
		// 非致命：log 已写入；LastSyncAt 失败不影响演示
		// 不返错，只 log（service 层不便 log；留空交由调用方决定）
	}

	return &logRow, nil
}
