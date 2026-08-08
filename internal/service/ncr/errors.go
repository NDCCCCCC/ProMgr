// Package ncr 承载 NCR/8D 业务用例层。错误哨兵 re-export 来自 internal/service 的 BusinessError，
// 通过 errors.Is 即可按 Code 匹配（service.BusinessError.Is 实现）。
package ncr

import "github.com/CPIC/promgr/internal/service"

var (
	ErrNcrNotFound             = service.ErrNcrNotFound
	ErrNcrInvalidStatus        = service.ErrNcrInvalidStatus
	ErrNcrTeamEmpty            = service.ErrNcrTeamEmpty
	ErrNcrNoLeader             = service.ErrNcrNoLeader
	ErrNcrNoRootCause          = service.ErrNcrNoRootCause
	ErrNcrNoWhy5               = service.ErrNcrNoWhy5
	ErrNcrIcaMissingSegment    = service.ErrNcrIcaMissingSegment
	ErrNcrNoVerificationRecord = service.ErrNcrNoVerificationRecord
	ErrNcrFishboneTooLarge     = service.ErrNcrFishboneTooLarge
	ErrNcrAlreadySigned        = service.ErrNcrAlreadySigned
	ErrNcrCauseHasChildren     = service.ErrNcrCauseHasChildren
	// 命名别名：业务上「同一 NCR 用户重复」走 ErrConflict，便于业务理解。
	ErrNcrTeamMemberExists  = service.ErrConflict
	ErrNcrIcaSegmentInvalid = service.ErrValidation
)

const (
	CodeNcrNotFound             = service.CodeNcrNotFound
	CodeNcrInvalidStatus        = service.CodeNcrInvalidStatus
	CodeNcrTeamEmpty            = service.CodeNcrTeamEmpty
	CodeNcrNoLeader             = service.CodeNcrNoLeader
	CodeNcrNoRootCause          = service.CodeNcrNoRootCause
	CodeNcrNoWhy5               = service.CodeNcrNoWhy5
	CodeNcrIcaMissingSegment    = service.CodeNcrIcaMissingSegment
	CodeNcrNoVerificationRecord = service.CodeNcrNoVerificationRecord
	CodeNcrFishboneTooLarge     = service.CodeNcrFishboneTooLarge
	CodeNcrAlreadySigned        = service.CodeNcrAlreadySigned
	CodeNcrCauseHasChildren     = service.CodeNcrCauseHasChildren
)