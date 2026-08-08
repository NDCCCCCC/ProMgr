package testrecord

// 03-02 service.go — TestRecord service 聚合根 + SubmitRecordTx / ListByTask / ListByBatch /
// GetDetail / UpdateTestRecord / BuildNcrHandoffURL 的 stub 实现。
//
// GREEN 阶段在 Task 2 用真实实现替换。

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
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

// SubmitRecordTx 单事务：record + items + confirm attachments + lock。
//
// 单事务顺序（D-09）：
//  1. INSERT test_records → record.ID
//  2. INSERT test_record_items（含 SnapshotUSL/LSL 快照）
//  3. attachment.ConfirmBatchTx(ctx, tx, "test_record", record.ID, ids) 共享 tx
//  4. 聚合 record.Result
//  5. UPDATE test_records SET locked_at=now, result=...
//
// 失败回滚（D-10）：DB 整体回滚；附件物理文件**不删**（由 cron GC 24h 后清）。
func (s *Service) SubmitRecordTx(ctx context.Context, a actor.Actor, in SubmitRecordInput) (*SubmitRecordOutput, error) {
	return nil, errNotImplemented
}

// UpdateTestRecordInput 是 Update 的入参。指针区分零值。
type UpdateTestRecordInput struct {
	Remark   *string
	SampleNo *string
}

// UpdateTestRecord 修改未锁定的 record。
//
// D-12：record.LockedAt != nil → 一律 ErrRecordLocked（admin 不豁免）。
func (s *Service) UpdateTestRecord(ctx context.Context, a actor.Actor, recordID uint, in UpdateTestRecordInput) (*model.TestRecord, error) {
	return nil, errNotImplemented
}

// ListByTask 返某 task 下所有 record，按 TestedAt DESC。
func (s *Service) ListByTask(ctx context.Context, a actor.Actor, taskID uint) ([]model.TestRecord, error) {
	return nil, errNotImplemented
}

// ListByBatch 返某 batch 下所有 record，按 TestedAt DESC。
func (s *Service) ListByBatch(ctx context.Context, a actor.Actor, batchID uint) ([]model.TestRecord, error) {
	return nil, errNotImplemented
}

// TestRecordDetail 是 GetDetail 的聚合返回。
type TestRecordDetail struct {
	Record      model.TestRecord
	Items       []model.TestRecordItem
	Attachments []model.Attachment
}

// GetDetail 返 record + items + confirmed attachments。
func (s *Service) GetDetail(ctx context.Context, a actor.Actor, recordID uint) (*TestRecordDetail, error) {
	return nil, errNotImplemented
}

// BuildNcrHandoffURL 生成 NCR 跳转 URL 的 11 字段 query（from=test_record）。
//
// D-13/D-14/D-16：
//   - 仅 NG item 触发（OK item 返 ErrValidation）
//   - 不创建 NCR 行
//   - Phase 5 NCR 创建页识别 from=test_record 后展开 banner
func (s *Service) BuildNcrHandoffURL(ctx context.Context, a actor.Actor, itemID uint) (map[string]string, error) {
	return nil, errNotImplemented
}