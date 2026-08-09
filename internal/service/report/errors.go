// Package report — errors.go 把 internal/service 的报告哨兵 re-export 到本包，
// 让 handler 层写 `errors.Is(err, report.ErrTemplateNotFound)` 而不必跨包引用 service。
//
// 模式同 internal/service/ncr/errors.go（Phase 5 落地）：BusinessError.Is 按 Code 匹配，
// 所以 re-export 的 var 与原 var 等价。const 也一并 re-export 让 handler 写
// `Fail(c, report.CodeTemplateNotFound, ...)` 而非裸数字 10021。
package report

import "github.com/CPIC/promgr/internal/service"

// 06-02a 哨兵（数值 10021-10029；详见 internal/service/errors.go 注释）。
var (
	ErrTemplateNotFound       = service.ErrTemplateNotFound
	ErrTemplateHashMismatch   = service.ErrTemplateHashMismatch
	ErrTemplateContentInvalid = service.ErrTemplateContentInvalid
	ErrTemplateTooLarge       = service.ErrTemplateTooLarge
	ErrInstanceNotFound       = service.ErrInstanceNotFound
	ErrInstanceFileMissing    = service.ErrInstanceFileMissing
	ErrRenderFailed           = service.ErrRenderFailed
	ErrPdfFontMissing         = service.ErrPdfFontMissing
	ErrUnsupportedFormat      = service.ErrUnsupportedFormat
)

// 06-02a 业务码常量（与上方 var 段对齐）。
const (
	CodeTemplateNotFound       = service.CodeTemplateNotFound
	CodeTemplateHashMismatch   = service.CodeTemplateHashMismatch
	CodeTemplateContentInvalid = service.CodeTemplateContentInvalid
	CodeTemplateTooLarge       = service.CodeTemplateTooLarge
	CodeInstanceNotFound       = service.CodeInstanceNotFound
	CodeInstanceFileMissing    = service.CodeInstanceFileMissing
	CodeRenderFailed           = service.CodeRenderFailed
	CodePdfFontMissing         = service.CodePdfFontMissing
	CodeUnsupportedFormat      = service.CodeUnsupportedFormat
)
