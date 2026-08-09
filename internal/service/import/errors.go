// Package materialimport — errors.go 把 internal/service 的物料导入哨兵 re-export
// 到本包，让 handler 层写 `errors.Is(err, materialimport.ErrImportInvalidExcel)` 而不必
// 跨包引用 service。
//
// 模式同 internal/service/ncr/errors.go（Phase 5 落地）+ report/errors.go（06-02a 落地）：
// BusinessError.Is 按 Code 匹配，所以 re-export 的 var 与原 var 等价。const 也一并
// re-export 让 handler 写 `Fail(c, materialimport.CodeImportJobNotFound, ...)` 而非裸数字 10083。
package materialimport

import "github.com/CPIC/promgr/internal/service"

// 06-03a 哨兵（数值 10080-10083；详见 internal/service/errors.go 注释）。
var (
	ErrImportInvalidExcel = service.ErrImportInvalidExcel
	ErrImportEmpty        = service.ErrImportEmpty
	ErrImportTooLarge     = service.ErrImportTooLarge
	ErrImportJobNotFound  = service.ErrImportJobNotFound
)

// 06-03a 业务码常量（与上方 var 段对齐）。
const (
	CodeImportInvalidExcel = service.CodeImportInvalidExcel
	CodeImportEmpty        = service.CodeImportEmpty
	CodeImportTooLarge     = service.CodeImportTooLarge
	CodeImportJobNotFound  = service.CodeImportJobNotFound
)
