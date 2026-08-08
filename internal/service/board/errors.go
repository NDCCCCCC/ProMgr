package board

import "github.com/CPIC/promgr/internal/service"

// ErrBlocked 是「阻塞工单不可移动」哨兵。
//
// Re-export 自 service 包：本包内代码用 boardsvc.ErrBlocked 引用，
// handler 层用 errors.Is(err, boardsvc.ErrBlocked) 判别后映射 HTTP 200 + code=10014
// （业务错误信封约定，D-16）。
//
// 注意：本 var 与 service.ErrBlocked 指向**同一个 BusinessError 实例**，
// errors.Is 比较走 BusinessError.Is（按 Code 匹配），所以即便有人重新构造
// BusinessError{Code:10014,...} 也能命中。
var (
	ErrBlocked            = service.ErrBlocked
	ErrInvalidBlockReason = service.ErrInvalidBlockReason
)
