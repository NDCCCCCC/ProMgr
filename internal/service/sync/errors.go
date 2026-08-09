// Package sync — errors.go re-exports service-layer sync sentinels (Phase 6 06-03b).
//
// Mirror ncr/errors.go re-export pattern: handler 用 errors.Is(err, sync.ErrSyncConfigNotFound)
// 即可命中（service.BusinessError.Is 按 Code 匹配）；本包别名让 handler 不需要 import
// 两个包（service + sync）就能拿到 sentinel + Code 常量。
package sync

import "github.com/CPIC/promgr/internal/service"

var (
	ErrSyncConfigNotFound = service.ErrSyncConfigNotFound
	ErrSyncConfigDisabled = service.ErrSyncConfigDisabled
	ErrSyncLogNotFound    = service.ErrSyncLogNotFound
)

const (
	CodeSyncConfigNotFound = service.CodeSyncConfigNotFound
	CodeSyncConfigDisabled = service.CodeSyncConfigDisabled
	CodeSyncLogNotFound    = service.CodeSyncLogNotFound
)
