// Package service 承载业务用例层。
//
// 不变量（scripts/check_layering.sh 守卫）：
//   - 不得 import gin-gonic/gin
//   - 不得 import net/http
//
// 业务错误以「带 code 的 sentinel error」形式表达，handler 层负责把 sentinel
// 映射到 HTTP 形状 / 业务码。这样 service 不依赖具体传输层，可被 CLI / 调度任务复用。
package service

import "errors"

// 业务错误码（与 handler.APIError.code 字段约定一致）。
const (
	CodeUnauthorized         = 10001
	CodeForbidden            = 10002
	CodeValidation           = 10003
	CodeNotFound             = 10004
	CodeConflict             = 10005
	CodeProductInactive      = 10010
	CodeCodeExists           = 10011
	CodeStageGateBlocked     = 10012
	CodeWipLimitExceeded     = 10013
	CodeBlocked              = 10014 // D-16：阻塞工单不可移动（业务错误信封，HTTP 200 + code=10014）
	CodeInvalidBlockReason   = 10015 // 阻塞原因不在白名单（含 reason=other 但 note 为空）
	CodeReportTemplateOld    = 10020
	CodeDSLInvalid           = 10030 // Phase 4：DSL 表达式语法错误（D-04，MAT-04）
	CodeAltCycle             = 10032 // Phase 4：替代料会形成循环（T-TAMPER 缓解，MAT-07，BFS 环检测）
	CodeGraphTooLarge        = 10033 // Phase 4：关系图谱节点超 50 上限（T-DOS 缓解，MAT-08/D-24）
	// Phase 4 04-03：附件子系统（D-27：在 04-02 GraphTooLarge=10033 段后 append，不动既有码）
	CodeAttachmentTooLarge = 10040 // 附件超过 20 MiB 上限（T-SIZE 缓解）
	CodeAttachmentMime     = 10041 // 附件 Content-Type 不在白名单（T-MIME 缓解）
	CodeAttachmentTemp     = 10042 // 附件为临时态，无法操作
	// Phase 3 检验字典与记录（D-21/D-12），继续 append 不重排既有业务码。
	CodeRecordLocked         = 10050
	CodeTestParamCodeConflict = 10051
	CodeTestParamNotFound     = 10052
	// Phase 3 03-02 append（D-27：仅 append，不动 10050-10052）
	CodeTestRecordNotFound    = 10053

	// Phase 5 NCR / 8D. Phase 3 already occupied 10050-10053, so these
	// append from the next unused code to preserve all existing assignments.
	CodeNcrNotFound             = 10054
	CodeNcrInvalidStatus        = 10055
	CodeNcrTeamEmpty            = 10056
	CodeNcrNoLeader             = 10057
	CodeNcrNoRootCause          = 10058
	CodeNcrNoWhy5               = 10059
	CodeNcrIcaMissingSegment    = 10060
	CodeNcrNoVerificationRecord = 10061
	CodeNcrFishboneTooLarge     = 10062
	CodeNcrAlreadySigned        = 10063
	CodeNcrCauseHasChildren     = 10064

	// Phase 6 调度引擎（D-27：仅 append，NCR 10054-10064 / Report 10020 / Record 10050-10053 段全保留）。
	// SCHED 哨兵按 06-01a threat model T-06-01b/c 缓解路径使用：
	//   - 10072 cron 表达式非法（T-06-01c mitigation: ParseStandard 拒绝亚分钟粒度）
	//   - 10073 任务已禁用（manual trigger 路径双端校验：service + middleware）
	CodeScheduleJobNotFound     = 10070 // 定时任务不存在
	CodeScheduleJobAlreadyRun   = 10071 // 任务刚被其它路径触发（atomic claim 已被占用，本次跳过）
	CodeScheduleCronSpecInvalid = 10072 // cron 表达式非法或粒度过细（T-06-01c mitigation）
	CodeScheduleJobDisabled     = 10073 // 任务已禁用，无法手动触发（double-end 校验）
	CodeScheduleLogNotFound     = 10074 // 调度日志不存在

	// Phase 7 仪表盘 / 问题库（D-27 append-only）。
	// 注：原 plan 写 10070/10071，但 06-01a 已落地占用 10070-10074；此处改用 10075/10076
	// 避免冲突（Rule 1 自动修正：plan 写于 06-01a 之前，引用了过时的「下一空闲码」假设）。
	CodeAnalyticsEmpty      = 10075 // 仪表盘聚合无数据（业务错误信封，HTTP 200 + code=10075）
	CodeLibrarySearchFailed = 10076 // 问题库检索失败（LIKE 语法错或 DB 异常）

	// Phase 6 报告 / 模板（D-27 append-only；数值 10021-10029 是 06-02a 落地前唯一空闲段：
	// 10020 已被 CodeReportTemplateOld 占，10030-10033 Phase 4，10040-10042 附件，
	// 10050-10064 检验/NCR，10070-10076 调度/仪表盘 —— 都跳过；10021-10029 连续空闲 9 个码，
	// 恰好对应 06-02a 9 个 sentinel。代码上仍 append 在块尾以保留 D-27 不动既有码的不变量，
	// 与 Phase 7 10075/10076 同款「数值跳序，源码 append-only」模式）。
	CodeTemplateNotFound      = 10021 // 报告模板不存在
	CodeTemplateHashMismatch  = 10022 // 模板内容 hash 不匹配（version chain 异常）
	CodeTemplateContentInvalid = 10023 // 模板内容校验失败（含禁用指令 T-06-02-2）
	CodeTemplateTooLarge      = 10024 // 模板内容超过 64KB（T-06-02-4 DoS 缓解）
	CodeInstanceNotFound      = 10025 // 报告实例不存在
	CodeInstanceFileMissing   = 10026 // 报告二进制文件丢失
	CodeRenderFailed          = 10027 // 模板渲染失败（text/template execute 错）
	CodePdfFontMissing        = 10028 // PDF 渲染字体缺失
	CodeUnsupportedFormat     = 10029 // 不支持的导出格式

	// Phase 6 物料 Excel 导入（D-27 append-only；10077-10079 预留）。
	// 占用 10080-10083 4 个连续码：10080 文件非法 / 10081 空表 / 10082 超行上限 / 10083 任务不存在。
	// 选 10080 起因：10021-10029 报告 / 10030-10033 物料 / 10040-10042 附件 / 10050-10064 检验+NCR /
	// 10070-10076 调度+仪表盘均已占；10077-10079 留作下一个新增模块的余量。
	CodeImportInvalidExcel = 10080 // 上传文件不是合法 Excel（excelize.OpenReader 失败）
	CodeImportEmpty        = 10081 // Excel 无数据行（仅表头或全空）
	CodeImportTooLarge     = 10082 // 超过单次导入行数上限（默认 10000；T-06-03a-4 mitigation）
	CodeImportJobNotFound  = 10083 // 导入任务 ID 不存在（in-memory job 表查不到）

	// Phase 6 Mock ERP/MES 同步（D-27 append-only；10084-10085 预留给下一个新增模块）。
	// 占用 10086-10088 3 个连续码：10086 配置不存在 / 10087 配置已禁用 / 10088 日志不存在。
	// 选 10086 起因：10021-10029 报告 / 10030-10033 物料 / 10040-10042 附件 / 10050-10064 检验+NCR /
	// 10070-10076 调度+仪表盘 / 10080-10083 导入均已占；10084-10085 留作余量。
	CodeSyncConfigNotFound = 10086 // 同步配置不存在
	CodeSyncConfigDisabled = 10087 // 同步配置已禁用，无法触发（POST /run 路径双端校验）
	CodeSyncLogNotFound    = 10088 // 同步日志不存在（POST /retry 路径查不到 logID）
)

// 通用 sentinel 错误。Service 层用 errors.Is 判别，handler 层翻译成 JSON。
var (
	ErrUnauthorized        = BusinessError{Code: CodeUnauthorized, Msg: "未登录或登录已过期"}
	ErrForbidden           = BusinessError{Code: CodeForbidden, Msg: "无权限"}
	ErrValidation          = BusinessError{Code: CodeValidation, Msg: "请求参数校验失败"}
	ErrNotFound            = BusinessError{Code: CodeNotFound, Msg: "资源不存在"}
	ErrConflict            = BusinessError{Code: CodeConflict, Msg: "数据冲突"}
	ErrProductInactive     = BusinessError{Code: CodeProductInactive, Msg: "产品已停用，无法继续操作"}
	ErrCodeExists          = BusinessError{Code: CodeCodeExists, Msg: "业务编码已存在"}
	ErrStageGateBlocked    = BusinessError{Code: CodeStageGateBlocked, Msg: "当前阶段门未通过，禁止进入下一阶段"}
	ErrWipLimitExceeded    = BusinessError{Code: CodeWipLimitExceeded, Msg: "列在制品数量已达上限"}
	ErrBlocked             = BusinessError{Code: CodeBlocked, Msg: "阻塞工单不可移动"}
	ErrInvalidBlockReason  = BusinessError{Code: CodeInvalidBlockReason, Msg: "阻塞原因无效"}
	ErrReportTemplateOld   = BusinessError{Code: CodeReportTemplateOld, Msg: "模板版本已过期，请刷新后重试"}
	ErrDSLInvalid          = BusinessError{Code: CodeDSLInvalid, Msg: "DSL 表达式语法错误"}
	ErrAltCycle            = BusinessError{Code: CodeAltCycle, Msg: "替代关系会形成循环"}
	ErrGraphTooLarge       = BusinessError{Code: CodeGraphTooLarge, Msg: "关系节点超过 50 上限"}
	// Phase 4 04-03 附件哨兵（D-27 append-only）
	ErrAttachmentTooLarge = BusinessError{Code: CodeAttachmentTooLarge, Msg: "文件超过 20 MB 上限"}
	ErrAttachmentMime     = BusinessError{Code: CodeAttachmentMime, Msg: "文件类型不支持"}
	ErrAttachmentTemp     = BusinessError{Code: CodeAttachmentTemp, Msg: "附件为临时态，无法操作"}
	// Phase 3 检验字典与记录哨兵（continue append-only pattern）。
	ErrRecordLocked          = BusinessError{Code: CodeRecordLocked, Msg: "检验记录已锁定，无法修改"}
	ErrTestParamCodeConflict = BusinessError{Code: CodeTestParamCodeConflict, Msg: "检验项编码已存在"}
	ErrTestParamNotFound     = BusinessError{Code: CodeTestParamNotFound, Msg: "检验项不存在"}
	ErrTestRecordNotFound    = BusinessError{Code: CodeTestRecordNotFound, Msg: "检验记录不存在"}

	// Phase 5 NCR / 8D sentinels (append-only).
	ErrNcrNotFound             = BusinessError{Code: CodeNcrNotFound, Msg: "异常单不存在"}
	ErrNcrInvalidStatus        = BusinessError{Code: CodeNcrInvalidStatus, Msg: "状态机非法跳转"}
	ErrNcrTeamEmpty            = BusinessError{Code: CodeNcrTeamEmpty, Msg: "D1 必填：至少 1 个小组成员"}
	ErrNcrNoLeader             = BusinessError{Code: CodeNcrNoLeader, Msg: "D1 必填：至少 1 个组长"}
	ErrNcrNoRootCause          = BusinessError{Code: CodeNcrNoRootCause, Msg: "D4 必填：至少 1 个根本原因"}
	ErrNcrNoWhy5               = BusinessError{Code: CodeNcrNoWhy5, Msg: "D4 必填：至少 1 个 5Why 追问"}
	ErrNcrIcaMissingSegment    = BusinessError{Code: CodeNcrIcaMissingSegment, Msg: "D3 必填：三段影响（库存/在制/已出货）每段至少 1 行"}
	ErrNcrNoVerificationRecord = BusinessError{Code: CodeNcrNoVerificationRecord, Msg: "D6 必填：效果验证关联检验记录"}
	ErrNcrFishboneTooLarge     = BusinessError{Code: CodeNcrFishboneTooLarge, Msg: "鱼骨图节点超过 50 上限"}
	ErrNcrAlreadySigned        = BusinessError{Code: CodeNcrAlreadySigned, Msg: "处置会签已签核，不可重复签"}
	ErrNcrCauseHasChildren     = BusinessError{Code: CodeNcrCauseHasChildren, Msg: "该原因下仍有子原因，请先删除子原因"}

	// 命名别名：业务上「同一 NCR 用户重复」「段位非法」映射到既有 ErrConflict / ErrValidation。
	ErrNcrTeamMemberExists = BusinessError{Code: CodeConflict, Msg: "该用户已在小组中"}
	ErrNcrIcaSegmentInvalid = BusinessError{Code: CodeValidation, Msg: "ICA 段位非法"}

	// Phase 6 调度引擎哨兵（D-27：append-only，错误码与上方 const 段对齐）。
	ErrScheduleJobNotFound     = BusinessError{Code: CodeScheduleJobNotFound, Msg: "定时任务不存在"}
	ErrScheduleJobAlreadyRun   = BusinessError{Code: CodeScheduleJobAlreadyRun, Msg: "任务刚被触发，已跳过本次执行"}
	ErrScheduleCronSpecInvalid = BusinessError{Code: CodeScheduleCronSpecInvalid, Msg: "cron 表达式非法"}
	ErrScheduleJobDisabled     = BusinessError{Code: CodeScheduleJobDisabled, Msg: "任务已禁用，无法手动触发"}
	ErrScheduleLogNotFound     = BusinessError{Code: CodeScheduleLogNotFound, Msg: "调度日志不存在"}

	// Phase 7 仪表盘 / 问题库哨兵（D-27 append-only；与上方 const 段对齐）。
	ErrAnalyticsEmpty      = BusinessError{Code: CodeAnalyticsEmpty, Msg: "仪表盘无数据"}
	ErrLibrarySearchFailed = BusinessError{Code: CodeLibrarySearchFailed, Msg: "问题库检索失败"}

	// Phase 6 报告 / 模板哨兵（D-27 append-only；与上方 const 段对齐）。
	ErrTemplateNotFound       = BusinessError{Code: CodeTemplateNotFound, Msg: "报告模板不存在"}
	ErrTemplateHashMismatch   = BusinessError{Code: CodeTemplateHashMismatch, Msg: "模板内容 hash 不匹配"}
	ErrTemplateContentInvalid = BusinessError{Code: CodeTemplateContentInvalid, Msg: "模板内容校验失败"}
	ErrTemplateTooLarge       = BusinessError{Code: CodeTemplateTooLarge, Msg: "模板内容超过 64KB"}
	ErrInstanceNotFound       = BusinessError{Code: CodeInstanceNotFound, Msg: "报告实例不存在"}
	ErrInstanceFileMissing    = BusinessError{Code: CodeInstanceFileMissing, Msg: "报告文件丢失"}
	ErrRenderFailed           = BusinessError{Code: CodeRenderFailed, Msg: "模板渲染失败"}
	ErrPdfFontMissing         = BusinessError{Code: CodePdfFontMissing, Msg: "PDF 字体缺失"}
	ErrUnsupportedFormat      = BusinessError{Code: CodeUnsupportedFormat, Msg: "不支持的导出格式"}

	// Phase 6 物料 Excel 导入哨兵（D-27 append-only；与上方 const 段对齐）。
	ErrImportInvalidExcel = BusinessError{Code: CodeImportInvalidExcel, Msg: "文件不是合法 Excel"}
	ErrImportEmpty        = BusinessError{Code: CodeImportEmpty, Msg: "Excel 无数据行"}
	ErrImportTooLarge     = BusinessError{Code: CodeImportTooLarge, Msg: "导入行数超过上限"}
	ErrImportJobNotFound  = BusinessError{Code: CodeImportJobNotFound, Msg: "导入任务不存在"}

	// Phase 6 Mock ERP/MES 同步哨兵（D-27 append-only；与上方 const 段对齐）。
	ErrSyncConfigNotFound = BusinessError{Code: CodeSyncConfigNotFound, Msg: "同步配置不存在"}
	ErrSyncConfigDisabled = BusinessError{Code: CodeSyncConfigDisabled, Msg: "同步配置已禁用，无法触发"}
	ErrSyncLogNotFound    = BusinessError{Code: CodeSyncLogNotFound, Msg: "同步日志不存在"}
)

// BusinessError 是带业务码的 error，能沿途携带数据。
type BusinessError struct {
	Code int
	Msg  string
	Data any
}

func (e BusinessError) Error() string { return e.Msg }

// Is 让 errors.Is(e, ErrFoo) 能匹配「同 Code」的任意 BusinessError。
//
// 实现要点：判断目标也是 BusinessError，且 Code 相同；
// 不强依赖**完全相同**的实例（development 期间重命名 sentinel 时不会立刻全炸）。
func (e BusinessError) Is(target error) bool {
	var t BusinessError
	if errors.As(target, &t) {
		return e.Code == t.Code
	}
	return false
}

// Validation 构造一个带字段级错误的验证错误。
func Validation(fields map[string]string) BusinessError {
	return BusinessError{Code: CodeValidation, Msg: "请求参数校验失败", Data: fields}
}
