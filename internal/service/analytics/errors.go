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
	ErrAnalyticsEmpty = service.ErrAnalyticsEmpty
	// ErrLibrarySearchFailed 问题库检索失败（LIKE 语法错或 DB 异常）。
	ErrLibrarySearchFailed = service.ErrLibrarySearchFailed
)

const (
	// CodeAnalyticsEmpty 与 service.CodeAnalyticsEmpty 对齐。
	CodeAnalyticsEmpty = service.CodeAnalyticsEmpty
	// CodeLibrarySearchFailed 与 service.CodeLibrarySearchFailed 对齐。
	CodeLibrarySearchFailed = service.CodeLibrarySearchFailed
)
