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
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/attachment"
)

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

// importBatchSize 是 CreateInBatches 的批大小（DATA-01 plan acceptance）。
const importBatchSize = 100

// defaultSheetName 是 sheetName 参数为空时的默认值。
const defaultSheetName = "Sheet1"

// materialColumnOrder 是 XLSX 表头到 Material 字段的固定映射顺序。
//
// 顺序与 material.Service.Create 的 CreateMaterialInput 一致：
// A=code, B=name, C=category, D=spec, E=unit, F=manufacturer, G=lifecycle, H=rohs_compliant
// 缺失列按空值处理；多余列忽略（向前兼容用户加备注列）。
var materialColumnOrder = []string{"code", "name", "category", "spec", "unit", "manufacturer", "lifecycle", "rohs_compliant"}

// formulaInjectionChars 是公式注入起始字符黑名单（T-06-03a-2 mitigation）。
//
// 来自 OWASP Excel formula injection guidance：
// =（公式） / + - （公式简写） / @（Excel 引用） / TAB / CR（CSV 注入变体）
var formulaInjectionChars = "=+-@\t\r"

// ============================================================
// StreamMaterials —— 物料 Excel 流式导入主流程
// ============================================================

// StreamMaterials 把 reader 中的 Excel 流式导入 materials 表。
//
// 流程（详见包注释）：
//  1. 分配 jobID + 初始化 ImportJob{Status:running}
//  2. excelize.OpenReader(reader) + Rows(sheetName)
//  3. 跳过表头 + 逐行解析 + 公式注入防御
//  4. 100 行 / 批 CreateInBatches + publish progress
//  5. 失败行 ≥ 1 → BuildFailureReport 上传 XLSX attachment
//  6. 完成 → Status:completed (or failed if ProcessedRows==0)
//
// sheetName="" → 默认 "Sheet1"（excelize 默认表名）。
//
// 返回 jobID：调用方（handler）用此 ID 调 HandleImportStream / HandleGetImportJob /
// HandleDownloadImportFailures。即使中途出错（如无效 Excel），jobID 也已分配并记录
// 失败原因，前端 GET /import/materials/:job_id 能拿到 error 摘要。
func (s *Service) StreamMaterials(ctx context.Context, a actor.Actor, reader io.Reader, sheetName string) (uint, error) {
	if sheetName == "" {
		sheetName = defaultSheetName
	}

	// 1. 分配 jobID + 初始化内存态
	jobID := s.allocJobID()
	s.setJob(jobID, &ImportJob{
		ID:        jobID,
		Status:    ImportJobRunning,
		StartedAt: time.Now(),
	})
	s.publishProgress(jobID, ImportJobRunning, 0, 0, 0)

	// 2. OpenReader + 流式 rows iterator
	f, err := excelize.OpenReader(reader)
	if err != nil {
		s.failJob(jobID, "无效 Excel 文件: "+err.Error())
		s.publishProgress(jobID, ImportJobFailed, 0, 0, 0)
		return jobID, fmt.Errorf("%w: %v", service.ErrImportInvalidExcel, err)
	}
	defer f.Close()

	rows, err := f.Rows(sheetName)
	if err != nil {
		// sheet 名不存在
		s.failJob(jobID, fmt.Sprintf("sheet %q 不存在: %v", sheetName, err))
		s.publishProgress(jobID, ImportJobFailed, 0, 0, 0)
		return jobID, fmt.Errorf("%w: sheet %q: %v", service.ErrImportInvalidExcel, sheetName, err)
	}
	defer rows.Close()

	// 3. 跳过表头（默认第一行）
	if !rows.Next() {
		// 完全空表
		s.failJob(jobID, "Excel 无任何数据行")
		s.publishProgress(jobID, ImportJobFailed, 0, 0, 0)
		return jobID, service.ErrImportEmpty
	}

	// 4. 主循环：逐行解析 + 攒批 + 100 行提交
	var (
		failures   []RowError
		batch      []model.Material
		processed  int
		failed     int
		rowIdx     = 1 // 当前行号（1=表头已读，下一行从 2 开始）
	)
	for rows.Next() {
		// ctx 取消检测（client disconnect）
		select {
		case <-ctx.Done():
			s.cancelJob(jobID, "client cancelled: "+ctx.Err().Error())
			s.publishProgress(jobID, ImportJobCancelled, processed+failed, processed, failed)
			return jobID, ctx.Err()
		default:
		}

		rowIdx++
		cols, err := rows.Columns()
		if err != nil {
			s.failJob(jobID, fmt.Sprintf("读行 %d: %v", rowIdx, err))
			return jobID, fmt.Errorf("read row %d: %w", rowIdx, err)
		}

		// 行数上限（T-06-03a-4 mitigation）
		if processed+failed >= s.MaxRows {
			s.failJob(jobID, fmt.Sprintf("行数超过上限 %d", s.MaxRows))
			s.publishProgress(jobID, ImportJobFailed, processed+failed, processed, failed)
			return jobID, service.ErrImportTooLarge
		}

		mat, rowFailures := parseMaterialRow(rowIdx, cols)
		if len(rowFailures) > 0 {
			failures = append(failures, rowFailures...)
			failed++
			// 进度仍 publish（让前端看到计数变化）
			s.publishProgress(jobID, ImportJobRunning, processed+failed, processed, failed)
			continue
		}
		batch = append(batch, mat)

		// 攒到批大小 → 提交
		if len(batch) >= importBatchSize {
			if err := s.DB.CreateInBatches(batch, importBatchSize).Error; err != nil {
				s.failJob(jobID, "批量插入失败: "+err.Error())
				s.publishProgress(jobID, ImportJobFailed, processed+failed, processed, failed)
				return jobID, fmt.Errorf("create batch: %w", err)
			}
			processed += len(batch)
			s.publishProgress(jobID, ImportJobRunning, processed+failed, processed, failed)
			batch = batch[:0]
		}
	}
	// rows loop 结束后检查迭代错误（Excel trailing corruption）
	if err := rows.Error(); err != nil {
		s.failJob(jobID, "Excel 读取错误: "+err.Error())
		s.publishProgress(jobID, ImportJobFailed, processed+failed, processed, failed)
		return jobID, fmt.Errorf("rows iteration: %w", err)
	}

	// 5. Flush 残余批
	if len(batch) > 0 {
		if err := s.DB.CreateInBatches(batch, importBatchSize).Error; err != nil {
			s.failJob(jobID, "批量插入（残余）失败: "+err.Error())
			s.publishProgress(jobID, ImportJobFailed, processed+failed, processed, failed)
			return jobID, fmt.Errorf("create final batch: %w", err)
		}
		processed += len(batch)
		s.publishProgress(jobID, ImportJobRunning, processed+failed, processed, failed)
	}

	// 6. 失败行 ≥ 1 → 生成失败报告 XLSX attachment
	var failureAttID *uint
	if len(failures) > 0 {
		attID, attErr := s.BuildFailureReport(ctx, a, jobID, failures)
		if attErr != nil {
			// 不阻塞主流程：用户从 failure_attachment_id=null 看到无报告可下载
			slog.Error("materialimport: build failure report", "job_id", jobID, "err", attErr)
		} else {
			failureAttID = &attID
		}
	}

	// 7. 完成 → Status:completed (or failed if ProcessedRows==0)
	finalStatus := ImportJobCompleted
	if processed == 0 {
		finalStatus = ImportJobFailed
	}
	s.completeJob(jobID, finalStatus, processed, failed, failureAttID)
	total := processed + failed
	s.publishProgress(jobID, finalStatus, total, processed, failed)

	return jobID, nil
}

// parseMaterialRow 把一行 cells 解析为 model.Material + 失败列表。
//
// 解析逻辑：
//   - 按 materialColumnOrder 顺序读取；缺失列按 "" 处理
//   - cell value 起始字符 ∈ formulaInjectionChars → 整行拒绝 + 失败原因记录
//   - code/name 必填；其它字段空 = 默认值（lifecycle=mass_production, rohs=true）
//
// 返回 (zero Material, []RowError) 表示整行拒绝；调用方计入 FailedRows。
func parseMaterialRow(rowNum int, cols []string) (model.Material, []RowError) {
	getCell := func(idx int) (string, string) {
		// 返回 (trimmed value, column letter)
		if idx >= len(cols) {
			return "", ""
		}
		v := strings.TrimSpace(cols[idx])
		colLetter := string(rune('A' + idx))
		return v, colLetter
	}

	// T-06-03a-2 公式注入检测：任一 cell 起始字符在黑名单 → 整行拒绝
	for i := 0; i < len(cols); i++ {
		v, colLetter := getCell(i)
		if v == "" {
			continue
		}
		if isFormulaInjection(v) {
			return model.Material{}, []RowError{{
				RowNum: rowNum,
				Column: colLetter,
				Value:  "'" + v, // 防御性前缀（即便失败报告也加 '）
				Reason: "公式注入风险：cell 起始字符 ∈ =/+/-/@/TAB/CR，已拒绝并加 ' 前缀",
			}}
		}
	}

	// 按列序读取
	code, _ := getCell(0)
	name, _ := getCell(1)
	category, _ := getCell(2)
	spec, _ := getCell(3)
	unit, _ := getCell(4)
	manufacturer, _ := getCell(5)
	lifecycleStr, _ := getCell(6)
	rohsStr, _ := getCell(7)

	// 必填校验
	var failures []RowError
	if code == "" {
		failures = append(failures, RowError{RowNum: rowNum, Column: "A", Value: code, Reason: "code 必填"})
	}
	if name == "" {
		failures = append(failures, RowError{RowNum: rowNum, Column: "B", Value: name, Reason: "name 必填"})
	}
	if len(failures) > 0 {
		return model.Material{}, failures
	}

	m := model.Material{
		Code:         code,
		Name:         name,
		Category:     category,
		Spec:         spec,
		Unit:         unit,
		Manufacturer: manufacturer,
		Lifecycle:    model.LifecycleMassProduction,
		RohsCompliant: true,
	}
	if lifecycleStr != "" {
		m.Lifecycle = model.Lifecycle(lifecycleStr)
	}
	if rohsStr == "false" || rohsStr == "0" {
		m.RohsCompliant = false
	}
	return m, nil
}

// isFormulaInjection 检测 cell value 是否以公式注入黑名单字符开头（T-06-03a-2 mitigation）。
func isFormulaInjection(v string) bool {
	if v == "" {
		return false
	}
	return strings.ContainsRune(formulaInjectionChars, rune(v[0]))
}

// ============================================================
// GetJob / GetFailureAttachment —— 读路径（handler 调）
// ============================================================

// GetJob 返回任务当前快照（线程安全拷贝）。
//
// 返回 (nil, ErrImportJobNotFound) 当 jobID 不存在（已被 GC / 进程重启 / 拼错 ID）。
func (s *Service) GetJob(jobID uint) (*ImportJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.jobs[jobID]
	if !ok {
		return nil, service.ErrImportJobNotFound
	}
	snapshot := *j
	return &snapshot, nil
}

// GetFailureAttachment 返回某 jobID 关联的失败报告 attachment 行（biz_type=import_task）。
//
// 返回 (nil, nil) 当任务无失败报告（ProcessedRows==TotalRows 全成功 OR
// BuildFailureReport 自身失败）。
func (s *Service) GetFailureAttachment(ctx context.Context, a actor.Actor, jobID uint) (*model.Attachment, error) {
	if s.AttachmentSvc == nil {
		return nil, nil
	}
	rows, err := s.AttachmentSvc.ListByBiz(ctx, a, failureReportBizType, jobID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	// 取最新一条（DESC order 由 ListByBiz 保证）
	att := rows[0]
	return &att, nil
}

// ============================================================
// 内存态 job 表 helpers（内部）
// ============================================================

// allocJobID 分配一个单调递增的 jobID。
func (s *Service) allocJobID() uint {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextJobID++
	return s.nextJobID
}

// setJob 写入 / 覆盖 job。
func (s *Service) setJob(jobID uint, j *ImportJob) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[jobID] = j
}

// publishProgress 是 Hub.Publish 的便捷 wrapper（构造 ProgressEvent 后调用）。
func (s *Service) publishProgress(jobID uint, status ImportJobStatus, total, processed, failed int) {
	if s.Hub == nil {
		return
	}
	ev := newProgressEvent(jobID, string(status), total, processed, failed)
	s.Hub.Publish(jobID, ev)
}

// failJob 把 job 标记为 failed + 记录错误摘要。
func (s *Service) failJob(jobID uint, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if j, ok := s.jobs[jobID]; ok {
		j.Status = ImportJobFailed
		j.Err = reason
		j.FinishedAt = &now
	}
}

// cancelJob 把 job 标记为 cancelled。
func (s *Service) cancelJob(jobID uint, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if j, ok := s.jobs[jobID]; ok {
		j.Status = ImportJobCancelled
		j.Err = reason
		j.FinishedAt = &now
	}
}

// completeJob 把 job 标记为 completed 并写最终计数。
func (s *Service) completeJob(jobID uint, status ImportJobStatus, processed, failed int, attID *uint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if j, ok := s.jobs[jobID]; ok {
		j.Status = status
		j.ProcessedRows = processed
		j.FailedRows = failed
		j.TotalRows = processed + failed
		j.FailureAttachmentID = attID
		j.FinishedAt = &now
	}
}

// 兼容性引用：让 lint 不报「errors 引入未使用」（GREEN 阶段可能不再使用 errors.Is）
var _ = errors.Is
