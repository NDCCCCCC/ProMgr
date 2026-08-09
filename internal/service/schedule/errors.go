// Package schedule 承载调度引擎业务用例层（Phase 6 06-01a）。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http（scripts/check_layering.sh 守卫）。
// 业务错误以 sentinel（service.ErrScheduleXxx）形式表达，handler 层用 errors.Is 按 Code
// 命中后映射 HTTP 状态码 + 业务码信封体。
//
// 哨兵 re-export 模式与 ncr/errors.go / material/errors.go 一致：本包通过命名别名
// 把 internal/service 的 sentinel 暴露给 handler，handler 用 errors.Is(err, schedule.ErrXxx)
// 即可匹配。
package schedule

import "github.com/CPIC/promgr/internal/service"

// 06-01a 调度哨兵 re-export（同 04-01 ErrDSLInvalid / 05-01 ErrNcrNotFound re-export 模式）。
// handler 用 errors.Is 判别；命名别名让 service 层代码可读，errors.Is(err, service.ErrXxx)
// 仍能命中（BusinessError.Is 按 Code 比较）。
var (
	ErrScheduleJobNotFound     = service.ErrScheduleJobNotFound     // 任务不存在（code=10070）
	ErrScheduleJobAlreadyRun   = service.ErrScheduleJobAlreadyRun   // 任务刚被其它路径触发（code=10071）
	ErrScheduleCronSpecInvalid = service.ErrScheduleCronSpecInvalid // cron 表达式非法（code=10072）
	ErrScheduleJobDisabled     = service.ErrScheduleJobDisabled     // 任务已禁用（code=10073）
	ErrScheduleLogNotFound     = service.ErrScheduleLogNotFound     // 日志不存在（code=10074）
	// 命名别名：调度任务的「无权限」与「资源不存在」复用通用 sentinel
	ErrForbidden = service.ErrForbidden
	ErrNotFound  = service.ErrNotFound
)

const (
	CodeScheduleJobNotFound     = service.CodeScheduleJobNotFound
	CodeScheduleJobAlreadyRun   = service.CodeScheduleJobAlreadyRun
	CodeScheduleCronSpecInvalid = service.CodeScheduleCronSpecInvalid
	CodeScheduleJobDisabled     = service.CodeScheduleJobDisabled
	CodeScheduleLogNotFound     = service.CodeScheduleLogNotFound
)
