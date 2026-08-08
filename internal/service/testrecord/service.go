package testrecord

// 03-02 service.go — TestRecord service 聚合根 + 入参/出参 类型。
//
// 实际实现分布在各文件：
//   - judge.go:    JudgeItem 函数（D-05/D-06/D-07）
//   - aggregate.go: AggregateResult 函数（D-08）
//   - submit.go:   SubmitRecordTx（D-09/D-10/D-11 + lock）
//   - update.go:   UpdateTestRecord（D-12 锁拦截）
//   - list.go:     ListByTask / ListByBatch / GetDetail（D-17）
//   - ncr_handoff.go: BuildNcrHandoffURL（D-13/D-14/D-16）

import (
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/attachment"
)

// Service 是 TestRecord 业务用例的聚合根。
//
// 设计要点（与 board.TaskService / material.Service 同模式）：
//   - DI 注入 Attachment 服务 —— SubmitRecordTx 单事务内 confirm 附件
//   - service 不 import gin/net/http（架构不变量 #4）
//   - 用 sentinel error（service.ErrRecordLocked / service.ErrValidation /
//     service.ErrForbidden / service.ErrNotFound）+ 业务码信封
type Service struct {
	DB                *gorm.DB
	AttachmentService *attachment.Service
}

// NewService 构造 Service。
func NewService(db *gorm.DB, attachmentSvc *attachment.Service) *Service {
	return &Service{DB: db, AttachmentService: attachmentSvc}
}

// SubmitItemInput 是 SubmitRecordTx 的 items 数组元素。
type SubmitItemInput struct {
	ParamID         uint
	ValueNum        *float64
	ValueText       string
	ManualJudgement *model.Judgement
	DefectCode      string
	DefectNote      string
}

// SubmitRecordInput 是 SubmitRecordTx 的入参。
type SubmitRecordInput struct {
	TaskID        uint
	BatchID       uint
	SampleNo      string
	Remark        string
	Items         []SubmitItemInput
	AttachmentIDs []uint
	TestedAt      time.Time
}

// SubmitRecordOutput 是 SubmitRecordTx 的出参。
type SubmitRecordOutput struct {
	RecordID     uint
	ItemsCreated int
	Result       model.Judgement
	LockedAt     *time.Time
}

// UpdateTestRecordInput 是 Update 的入参。指针区分零值。
type UpdateTestRecordInput struct {
	Remark   *string
	SampleNo *string
}

// TestRecordDetail 是 GetDetail 的聚合返回。
type TestRecordDetail struct {
	Record      model.TestRecord
	Items       []model.TestRecordItem
	Attachments []model.Attachment
}