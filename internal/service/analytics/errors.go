// Package analytics 错误哨兵 re-export，与 ncr/errors.go 同模式。
//
// 设计目的（参考 internal/service/ncr/errors.go）：
//   - handler 层 `errors.Is(err, analytics.ErrAnalyticsEmpty)` 即可按 Code 匹配（service.BusinessError.Is 实现）；
//   - 子包不重新定义 BusinessError，仅 re-export 内层 service 包的同一份 sentinel；
//   - 错误码 const 也 re-export，handler 用 analytics.CodeAnalyticsEmpty 而非裸数字。
package analytics

import "github.com/CPIC/promgr/internal/service"

var (
	// ErrAnalyticsEmpty 仪表盘聚合无数据（业务错误信封，HTTP 200 + code=10075）。
	//
	// Phase 7 07-REVIEW WR-01：当前 5 个聚合方法按 D-12 契约对空集返 []T{}（非 nil），
	// 因此本哨兵在 service 方法中**不会**被返回 —— 5M1E/Stage 必须 always-return-6/2，
	// Pareto/Trend/Library 的空结果让前端 chart/el-empty 直接渲染最自然。本哨兵 + 对应
	// handler 分支为未来「dashboard health-check」「NCR 全表空时给前端显式提示」类
	// 端点预留，避免再回头加新码（D-27 append-only 不变量）。errors.Is 仍按 Code 匹配，
	// 未来任一方法决定返回 BusinessError{Code: CodeAnalyticsEmpty} 即走 10075 分支。
	ErrAnalyticsEmpty = service.ErrAnalyticsEmpty
	// ErrLibrarySearchFailed analytics 子域 DB 异常统一信封码（HTTP 200 + code=10076）。
	//
	// 命名带 "Library" 是历史遗留（原计划仅覆盖 SearchLibrary），但 07-REVIEW WR-01
	// fix 把所有 5 个聚合方法的 DB 错误都映射到本 Code —— 让 handler 走 10076 而非
	// default HTTP 500，便于前端区分「业务空」与「DB 异常」。
	ErrLibrarySearchFailed = service.ErrLibrarySearchFailed
)

const (
	// CodeAnalyticsEmpty 与 service.CodeAnalyticsEmpty 对齐。
	CodeAnalyticsEmpty = service.CodeAnalyticsEmpty
	// CodeLibrarySearchFailed 与 service.CodeLibrarySearchFailed 对齐。
	CodeLibrarySearchFailed = service.CodeLibrarySearchFailed
)
