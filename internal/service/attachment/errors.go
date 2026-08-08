// Package attachment 提供附件子系统的业务用例（Phase 4 04-03）。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http（scripts/check_layering.sh 守卫）。
// 错误用 sentinel（service.ErrForbidden / ErrAttachmentTooLarge / ErrAttachmentMime），
// handler 层统一映射成 HTTP 状态码 + 信封体。
package attachment

import "github.com/CPIC/promgr/internal/service"

// 04-03 附件哨兵 re-export（同 04-01 ErrDSLInvalid / 04-02 ErrAltCycle re-export 模式）。
// handler 用 errors.Is 判别；命名别名让 service 层代码可读。
var (
	ErrAttachmentTooLarge = service.ErrAttachmentTooLarge // 文件超 20 MiB（code=10040）
	ErrAttachmentMime     = service.ErrAttachmentMime     // Content-Type 不在白名单（code=10041）
	ErrAttachmentTemp     = service.ErrAttachmentTemp     // 附件临时态不可操作（code=10042）
	ErrAttachmentNotFound = service.ErrNotFound           // 命名别名，errors.Is(err, service.ErrNotFound) 仍命中
)
