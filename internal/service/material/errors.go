// Package material 提供物料优选库（Material）的业务用例。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http（scripts/check_layering.sh 守卫）。
// 错误用 sentinel（service.ErrForbidden / ErrCodeExists / ErrDSLInvalid），
// handler 层统一映射成 HTTP 状态码 + 信封体。
package material

import "github.com/CPIC/promgr/internal/service"

// ErrDSLInvalid 是 dsl.Compile 错误的包级哨兵（handler 用 errors.Is 判别）。
//
// dsl 子包返回 *dsl.CompileError（携带行号/建议），service.ListWithDSL 在编译失败时
// 把它包装为 service.ErrDSLInvalid（业务码 10030）以便 handler 走 CodeDSLInvalid 信封，
// 同时保留原始 *CompileError 供前端展示行号 + top-3 建议。
var ErrDSLInvalid = service.ErrDSLInvalid

// 04-02 关系子域哨兵 re-export（同 04-01 ErrDSLInvalid re-export 模式）。
// handler 用 errors.Is 判别；命名别名让 service 层代码可读。
var (
	ErrAltCycle       = service.ErrAltCycle       // 替代料成环（BFS 环检测，code=10032）
	ErrGraphTooLarge  = service.ErrGraphTooLarge  // 图谱节点 >50（D-24，code=10033）
	ErrSupplierNotFound = service.ErrNotFound     // 命名别名，errors.Is(err, service.ErrNotFound) 仍命中
	ErrAltNotFound      = service.ErrNotFound     // 命名别名，同上
)
