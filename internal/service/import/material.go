// Package materialimport — material.go 物料 Excel 流式导入业务用例（Phase 6 06-03a）。
//
// 业务流（DATA-01）：
//   - 上传 Excel → excelize.OpenReader + Rows iterator（流式，避免一次性 load 全表 OOM）
//   - 每 100 行一批，gorm CreateInBatches；逐行收集 RowError（不阻塞批量插入）
//   - 每批 publish ProgressEvent（含 processed/failed 计数 + status）
//   - 失败行 ≥ 1 时调 BuildFailureReport 生成 XLSX + 上传为 attachment
//   - ctx.Done() 触发 → 立即停止迭代，publish cancelled 事件
//
// 安全不变量：
//   - T-06-03a-2 formula injection：cell value 起始字符 ∈ {=,+,-,@,\t,\r} → 整行拒绝进 failure report
//   - T-06-03a-4 row cap：默认 10000 行上限（防 DoS）
//   - 数据落 materials 表（复用 material.Service.Create 的字段约定）
package materialimport

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/attachment"
)

// ============================================================
// RED-phase sentinel —— 06-03a RED 阶段所有未实装方法返此 error
// ============================================================

// errRedPhase 是 06-03a RED 阶段未实装方法的占位 sentinel。
// GREEN 阶段所有方法实装后此 var 不再被引用（编译器会标 unused；GREEN 时删除）。
var errRedPhase = fmt.Errorf("materialimport: red-phase stub")

// ============================================================
// ImportJob —— 内存态导入任务（无 GORM 表）
// ============================================================

// ImportJobStatus 是导入任务状态枚举（字符串，与前端 ProgressEvent.status 对齐）。
type ImportJobStatus string

const (
	ImportJobRunning   ImportJobStatus = "running"
	ImportJobCompleted ImportJobStatus = "completed"
	ImportJobFailed    ImportJobStatus = "failed"
	ImportJobCancelled ImportJobStatus = "cancelled"
)

// ImportJob 是单个导入任务的内存态真相表（in-memory；不落 DB）。
//
// 字段说明：
//   - TotalRows 是「数据行总数」（不含表头）
//   - ProcessedRows + FailedRows = TotalRows（终态时；运行中可能小于）
//   - FailureAttachmentID 在 FailedRows > 0 且 BuildFailureReport 成功时设置
//   - Err 在 Status=failed 时填错误摘要（用于 HandleGetImportJob 显示）
type ImportJob struct {
	ID                  uint
	Status              ImportJobStatus
	TotalRows           int
	ProcessedRows       int
	FailedRows          int
	FailureAttachmentID *uint
	StartedAt           time.Time
	FinishedAt          *time.Time
	Err                 string
}

// ============================================================
// RowError —— 失败行记录（输入到 BuildFailureReport）
// ============================================================

// RowError 是单行解析失败的细节，最终落到 failure report XLSX 的一行。
type RowError struct {
	RowNum int    // Excel 行号（1=表头，数据行从 2 开始）
	Column string // 列字母（A/B/...）或字段名（code/name/...）
	Value  string // 触发失败的原始值（formula-injection 时已加 ' 前缀）
	Reason string // 失败原因（中文，前端可读）
}

// ============================================================
// Service —— 导入业务聚合根
// ============================================================

// Service 是物料 Excel 导入业务聚合根。
//
// 字段：
//   - DB：GORM handle，CreateInBatches 写 materials 表
//   - Hub：SSE pub/sub（与 handler 共享同一引用，import 主流程 publish 进度事件）
//   - AttachmentSvc：失败报告 XLSX 上传用（biz_type=import_task, state=confirmed）
//   - MaxRows：单次导入行数硬上限（默认 10000；T-06-03a-4 mitigation）
//   - mu + jobs + nextJobID：内存态任务表（jobID 单调递增；进程重启丢失，可接受）
type Service struct {
	DB            *gorm.DB
	Hub           *Hub
	AttachmentSvc *attachment.Service
	MaxRows       int

	mu        sync.RWMutex
	jobs      map[uint]*ImportJob
	nextJobID uint
}

// NewService 构造 Service。
//
// **06-03a 改造**：06-01b 阶段 NewService(db) 仅接 db；本 plan 扩展为
// `NewService(db, hub, attachmentSvc, maxRows)` 以注入 SSE hub + 附件服务。
// main.go 装配点相应从 `importSvc.NewService(gdb)` 改为完整 4 参形式
// （Rule 3 blocking fix：扩展构造器签名以保 build pass；与 attachment.NewService
// 的 3 参形式同一模式）。
func NewService(db *gorm.DB, hub *Hub, attachmentSvc *attachment.Service, maxRows int) *Service {
	if maxRows <= 0 {
		maxRows = defaultMaxRows
	}
	return &Service{
		DB:            db,
		Hub:           hub,
		AttachmentSvc: attachmentSvc,
		MaxRows:       maxRows,
		jobs:          make(map[uint]*ImportJob),
	}
}

// defaultMaxRows 是单次导入行数默认上限（T-06-03a-4 mitigation）。
const defaultMaxRows = 10000

// ============================================================
// StreamMaterials —— 物料 Excel 流式导入主流程
// ============================================================

// StreamMaterials 把 reader 中的 Excel 流式导入 materials 表。
//
// 流程（详见包注释）：
//   1. 分配 jobID + 初始化 ImportJob{Status:running}
//   2. excelize.OpenReader(reader) + Rows(sheetName)
//   3. 跳过表头 + 逐行解析 + 公式注入防御
//   4. 100 行 / 批 CreateInBatches + publish progress
//   5. 失败行 ≥ 1 → BuildFailureReport 上传 XLSX attachment
//   6. 完成 → Status:completed (or failed if ProcessedRows==0)
//
// sheetName="" → 默认 "Sheet1"（excelize 默认表名）。
//
// 返回 jobID：调用方（handler）用此 ID 调 HandleImportStream / HandleGetImportJob /
// HandleDownloadImportFailures。即使中途出错（如无效 Excel），jobID 也已分配并记录
// 失败原因，前端 GET /import/materials/:job_id 能拿到 error 摘要。
//
// **06-03a RED stub**：返回 errRedPhase，所有 RED 测试因此失败。
func (s *Service) StreamMaterials(ctx context.Context, a actor.Actor, reader interface{ Read([]byte) (int, error) }, sheetName string) (uint, error) {
	_ = ctx
	_ = a
	_ = reader
	_ = sheetName
	return 0, errRedPhase
}

// ============================================================
// GetJob —— 读取内存态任务详情（HandleGetImportJob 调用）
// ============================================================

// GetJob 返回任务当前快照（线程安全拷贝）。
//
// 返回 (nil, ErrImportJobNotFound) 当 jobID 不存在（已被 GC / 进程重启 / 拼错 ID）。
func (s *Service) GetJob(jobID uint) (*ImportJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.jobs[jobID]
	if !ok {
		return nil, errRedPhase // RED stub —— 改为 ErrImportJobNotFound in GREEN
	}
	snapshot := *j
	return &snapshot, nil
}

// ============================================================
// ListFailures —— 给 HandleDownloadImportFailures 用
// ============================================================

// GetFailureAttachment 返回某 jobID 关联的失败报告 attachment 行（biz_type=import_task）。
//
// 返回 (nil, nil) 当任务无失败报告（ProcessedRows==TotalRows 全成功 OR
// BuildFailureReport 自身失败）。
//
// **06-03a RED stub**：返回 errRedPhase。
func (s *Service) GetFailureAttachment(ctx context.Context, a actor.Actor, jobID uint) (*model.Attachment, error) {
	_ = ctx
	_ = a
	_ = jobID
	return nil, errRedPhase
}
