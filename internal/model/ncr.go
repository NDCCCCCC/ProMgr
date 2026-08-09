package model

import "time"

// NcrStatus 是异常单（NCR, Non-Conformance Report）的状态机枚举。
//
// **六态**（Phase 1 只落 schema 与常量；实际流转在 Phase 5 实现）：
//
//	open                  已开立 —— NG 数据一键生成，尚未处置
//	containment           围堵中 —— D3 ICA 临时措施执行中（隔离/挑选/返工）
//	investigation         调查中 —— D4 根因分析（鱼骨图 5M1E + 5Why）
//	pending_disposition   待处置 —— **会签卡点**：让步接收 / 返工 / 报废需跨部门评审签核
//	corrective            纠正中 —— D5/D6 PCA 永久对策执行与效果验证
//	closed                已结案 —— D7/D8 标准化并沉淀进问题库
//
// pending_disposition 是经典 NCR 流程中不可省略的一环（STATE.md 术语修正）：
// 围堵之后、永久对策之前，material review board 必须先对不良品本身做处置决议。
type NcrStatus string

const (
	NcrStatusOpen               NcrStatus = "open"
	NcrStatusContainment        NcrStatus = "containment"
	NcrStatusInvestigation      NcrStatus = "investigation"
	NcrStatusPendingDisposition NcrStatus = "pending_disposition"
	NcrStatusCorrective         NcrStatus = "corrective"
	NcrStatusClosed             NcrStatus = "closed"
)

// AllNcrStatuses 是六态全集，按流转先后顺序排列。
var AllNcrStatuses = []NcrStatus{
	NcrStatusOpen,
	NcrStatusContainment,
	NcrStatusInvestigation,
	NcrStatusPendingDisposition,
	NcrStatusCorrective,
	NcrStatusClosed,
}

// NcrSeverity 是异常严重度枚举。
type NcrSeverity string

const (
	NcrSeverityCritical NcrSeverity = "critical"
	NcrSeverityMajor    NcrSeverity = "major"
	NcrSeverityMinor    NcrSeverity = "minor"
)

// NcrDisposition 是不良品处置决议枚举（pending_disposition 状态下的会签结论）。
type NcrDisposition string

const (
	NcrDispositionRework    NcrDisposition = "rework"     // 返工
	NcrDispositionRepair    NcrDisposition = "repair"     // 返修
	NcrDispositionUseAsIs   NcrDisposition = "use_as_is"  // 让步接收
	NcrDispositionScrap     NcrDisposition = "scrap"      // 报废
	NcrDispositionReturn    NcrDisposition = "return"     // 退供应商
	NcrDispositionUndecided NcrDisposition = "undecided"  // 未决
)

// DStep 是 8D 步骤枚举（D1~D8）。
//
// D5（PCA 制定）与 D6（效果验证）保持分立 —— 制定永久对策 ≠ 验证其有效性。
// D8 经典定义为「团队祝贺」，本系统以「结案 + 沉淀进问题库」实现（README 有说明）。
type DStep string

const (
	DStepD1 DStep = "D1" // 成立小组
	DStepD2 DStep = "D2" // 描述问题
	DStepD3 DStep = "D3" // 临时对策 ICA
	DStepD4 DStep = "D4" // 根本原因分析
	DStepD5 DStep = "D5" // 永久对策 PCA
	DStepD6 DStep = "D6" // 效果验证
	DStepD7 DStep = "D7" // 标准化与预防再发
	DStepD8 DStep = "D8" // 结案与沉淀
)

// Ncr 是异常单（对标禅道的 Bug，但走 8D 不良处理流程）。
//
// Code 生成规则 NCR-YYYYMMDD-NNN，与 Batch.code 复用同一套 generator（D-23）。
type Ncr struct {
	BaseModel
	Code         string         `gorm:"type:varchar(64);not null;uniqueIndex:idx_ncr_code" json:"code"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	Status       NcrStatus      `gorm:"type:varchar(32);not null;default:open;index:idx_ncr_status" json:"status"`
	Severity     NcrSeverity    `gorm:"type:varchar(16);not null;default:major;index:idx_ncr_severity" json:"severity"`
	Disposition  NcrDisposition `gorm:"type:varchar(16);not null;default:undecided" json:"disposition"`
	BatchID      *uint          `gorm:"index:idx_ncr_batch" json:"batch_id"`
	TaskID       *uint          `gorm:"index:idx_ncr_task" json:"task_id"`
	RecordID     *uint          `gorm:"index:idx_ncr_record" json:"record_id"`
	DefectCode   string         `gorm:"type:varchar(64);index:idx_ncr_defect" json:"defect_code"`
	OwnerID      *uint          `gorm:"index:idx_ncr_owner" json:"owner_id"`
	ReportedByID *uint          `gorm:"index:idx_ncr_reporter" json:"reported_by_id"`
	DueAt        *time.Time     `json:"due_at"`
	ClosedAt     *time.Time     `json:"closed_at"`
	VerificationRecordID *uint     `gorm:"index:idx_ncr_verification" json:"verification_record_id"`
	SignedByID          *uint     `gorm:"index:idx_ncr_signed_by" json:"signed_by_id"`
	SignedAt            *time.Time `json:"signed_at"`

	Batch      *Batch      `gorm:"foreignKey:BatchID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"batch,omitempty"`
	Task       *TestTask   `gorm:"foreignKey:TaskID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"task,omitempty"`
	Record     *TestRecord `gorm:"foreignKey:RecordID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"record,omitempty"`
	Owner      *User       `gorm:"foreignKey:OwnerID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"owner,omitempty"`
	ReportedBy *User       `gorm:"foreignKey:ReportedByID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"reported_by,omitempty"`
	VerificationRecord *TestRecord `gorm:"foreignKey:VerificationRecordID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"verification_record,omitempty"`
	SignedBy *User `gorm:"foreignKey:SignedByID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"signed_by,omitempty"`
}

func (Ncr) TableName() string { return "ncrs" }

// NcrStep 是 8D 各步骤的执行记录。
//
// Step 的 gorm 类型为 varchar(48)：除 D1..D8 之外，NcrStepKeyAudit 会写入形如
// `AUDIT-corrective` / `AUDIT-RESET-pending_disposition` 的复合键用于状态流转/会签/重置
// 的审计行（最长 31 字符）。SQLite 会静默忽略声明的 varchar 长度，但 MySQL 在 strict
// 模式下会按声明长度截断/拒收——因此必须留足余量，否则切 MySQL 时这些审计行会被拒
// （详见 Phase 5 code-review CR-01）。
type NcrStep struct {
	BaseModel
	NcrID       uint       `gorm:"not null;uniqueIndex:idx_ncr_step,priority:1" json:"ncr_id"`
	Step        DStep      `gorm:"type:varchar(48);not null;uniqueIndex:idx_ncr_step,priority:2" json:"step"`
	Content     string     `gorm:"type:text" json:"content"`
	Conclusion  string     `gorm:"type:text" json:"conclusion"`
	OwnerID     *uint      `gorm:"index:idx_ncr_step_owner" json:"owner_id"`
	// DueAt 是该步骤的计划完成日（D-11：D5 = Content + owner + 计划完成日）。Phase 5
	// code-review CR-05：之前前端收集 + 校验了 due_at 却从不出现在 payload 里，UI 死字段。
	DueAt       *time.Time `json:"due_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at"`

	Ncr   *Ncr  `gorm:"foreignKey:NcrID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"ncr,omitempty"`
	Owner *User `gorm:"foreignKey:OwnerID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"owner,omitempty"`
}

func (NcrStep) TableName() string { return "ncr_steps" }

// NcrStepKeyAudit returns a unique step key for an audit row tied to a target
// status (or arbitrary suffix). This avoids the (ncr_id, step) unique-index
// collision when multiple status transitions / sign / reset events target the
// same end state.
func NcrStepKeyAudit(target string) DStep {
	return DStep("AUDIT-" + target)
}

// CauseCategory 是 5M1E 鱼骨图的主骨分类。
type CauseCategory string

const (
	CauseCategoryMan         CauseCategory = "man"         // 人
	CauseCategoryMachine     CauseCategory = "machine"     // 机
	CauseCategoryMaterial    CauseCategory = "material"    // 料
	CauseCategoryMethod      CauseCategory = "method"      // 法
	CauseCategoryMeasurement CauseCategory = "measurement" // 测
	CauseCategoryEnvironment CauseCategory = "environment" // 环
)

// NcrCause 是鱼骨图上的一条原因（D4 根因分析）。
//
// ParentID 支持 5Why 逐层下钻：一条主骨原因可挂多层子原因。
type NcrCause struct {
	BaseModel
	NcrID     uint          `gorm:"not null;index:idx_ncr_cause_ncr" json:"ncr_id"`
	Category  CauseCategory `gorm:"type:varchar(16);not null;index:idx_ncr_cause_category" json:"category"`
	Content   string        `gorm:"type:text;not null" json:"content"`
	ParentID  *uint         `gorm:"index:idx_ncr_cause_parent" json:"parent_id"`
	Level     int           `gorm:"not null;default:1" json:"level"`
	IsRoot    bool          `gorm:"not null;default:false" json:"is_root"`
	SortOrder int           `gorm:"not null;default:0" json:"sort_order"`

	Ncr *Ncr `gorm:"foreignKey:NcrID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"ncr,omitempty"`
}

func (NcrCause) TableName() string { return "ncr_causes" }

// NcrTeamMember 是 8D 的 D1「成立小组」成员。
type NcrTeamMember struct {
	BaseModel
	NcrID    uint   `gorm:"not null;uniqueIndex:idx_ncr_team,priority:1" json:"ncr_id"`
	UserID   uint   `gorm:"not null;uniqueIndex:idx_ncr_team,priority:2" json:"user_id"`
	RoleInD8 string `gorm:"type:varchar(32)" json:"role_in_d8"`

	Ncr  *Ncr  `gorm:"foreignKey:NcrID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"ncr,omitempty"`
	User *User `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"user,omitempty"`
}

func (NcrTeamMember) TableName() string { return "ncr_team_members" }
