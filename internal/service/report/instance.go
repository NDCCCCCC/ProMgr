// Package report — instance.go 落 ReportInstance 行：按批次拉数据 → 构 ReportData →
// 调 RenderPDF/RenderExcel 生成字节 → 写 ReportInstance（file_path 暂留空，二进制
// 由 /reports/:id/{pdf,excel} 端点按 instance.ID 即时生成）。
//
// 与 06-01a ReportGenerator 接口的对接：
//   - jobs.ReportGenerator.GenerateForBatch(ctx, actor, batchID, templateID) (uint, error)
//   - 本包的 Service.GenerateForBatch 满足该接口（duck typing）
//   - autoreport.ReportServiceAdapter 包装 Service 让 main.go 显式注入到 dispatcher
//
// templateID 解析规则：
//   - 0 = 用「该批 stage 的默认模板」（按 batch.stage + type=test 找第一条 enabled）
//   - 非 0 = 用指定 ID（必须 enabled，否则 ErrTemplateNotFound）
//
// 不变量：本文件不引 gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// GenerateReportInput 是 POST /reports/generate 的入参。
type GenerateReportInput struct {
	TemplateID uint // 0 = 用默认模板
	BatchID    uint // 必填
	NcrID      uint // 可选（type=ncr 的模板用）
	Format     model.ReportFormat // "" / pdf / xlsx；空 = 用 template.Format
}

// GenerateForBatch 是 06-01a ReportGenerator 接口的具体实现方法。
//
// 由调度任务 auto_report_completed_batch 调用（通过 ReportServiceAdapter 适配器）。
// 入参 templateID=0 时按 batch.stage 选默认模板。
//
// 返回 instanceID —— 调度日志会记录。
//
// 06-02a RED 阶段：返 (0, ErrInstanceNotFound)。
// 06-02a GREEN 阶段：实装真实数据组装 + DB Create。
func (s *Service) GenerateForBatch(ctx context.Context, a actor.Actor, batchID uint, templateID uint) (uint, error) {
	_ = ctx
	_ = a
	_ = batchID
	_ = templateID
	return 0, fmt.Errorf("generate for batch: %w", ErrInstanceNotFound)
}

// GenerateReport 是 handler 调用路径（POST /reports/generate）：跟 GenerateForBatch
// 的差别在于接受 GenerateReportInput（含 format + ncr_id 灵活参数），返回完整 instance。
//
// 06-02a RED 阶段：返 (nil, ErrInstanceNotFound)。
// 06-02a GREEN 阶段：实装真实生成。
func (s *Service) GenerateReport(ctx context.Context, a actor.Actor, in GenerateReportInput) (*model.ReportInstance, error) {
	_ = ctx
	_ = a
	_ = in
	return nil, fmt.Errorf("generate report: %w", ErrInstanceNotFound)
}

// GetInstance 取单条 instance（含 Preload Template/Batch）。
//
// 06-02a RED 阶段：返 (nil, ErrInstanceNotFound)。
// 06-02a GREEN 阶段：实装 First + Preload。
func (s *Service) GetInstance(ctx context.Context, a actor.Actor, id uint) (*model.ReportInstance, error) {
	_ = ctx
	_ = a
	_ = id
	return nil, fmt.Errorf("get instance: %w", ErrInstanceNotFound)
}

// renderInstanceHTML 把指定 instance 的 batch 数据 + template 内容渲染为 HTML。
//
// 由 HandleGetReportPreview 调用（GET /reports/:id/preview 返 HTML 字符串）。
// 06-02a RED 阶段：返 ("", ErrInstanceNotFound)。
// 06-02a GREEN 阶段：实装真实数据组装 + RenderHTML。
func (s *Service) renderInstanceHTML(ctx context.Context, id uint) (string, error) {
	_ = ctx
	_ = id
	return "", fmt.Errorf("render instance html: %w", ErrInstanceNotFound)
}

// renderInstancePDF 同 renderInstanceHTML 但走 PDF 路径。
//
// 由 HandleExportPDF 调用。06-02a RED 阶段：返 (nil, ErrInstanceNotFound)。
func (s *Service) renderInstancePDF(ctx context.Context, id uint) ([]byte, error) {
	_ = ctx
	_ = id
	return nil, fmt.Errorf("render instance pdf: %w", ErrInstanceNotFound)
}

// renderInstanceExcel 同上但走 Excel。
//
// 由 HandleExportExcel 调用。06-02a RED 阶段：返 (nil, ErrInstanceNotFound)。
func (s *Service) renderInstanceExcel(ctx context.Context, id uint) ([]byte, error) {
	_ = ctx
	_ = id
	return nil, fmt.Errorf("render instance excel: %w", ErrInstanceNotFound)
}

// buildReportData 把 Batch + TestRecord + TestRecordItem 组装为 ReportData（PDF/Excel/HTML 共用）。
//
// 06-02a RED 阶段：返空 ReportData。
// 06-02a GREEN 阶段：实装真实 SQL + 字段映射。
func (s *Service) buildReportData(ctx context.Context, batchID uint) (ReportData, error) {
	_ = ctx
	_ = batchID
	return ReportData{}, nil
}

// resolveTemplate 解析 templateID（0 = 按 stage/type 选默认）。
//
// 06-02a RED 阶段：返 (nil, ErrTemplateNotFound)。
// 06-02a GREEN 阶段：实装真实查询。
func (s *Service) resolveTemplate(ctx context.Context, templateID uint, defaultType model.ReportType, stage model.Stage) (*model.ReportTemplate, error) {
	_ = ctx
	_ = templateID
	_ = defaultType
	_ = stage
	return nil, fmt.Errorf("resolve template: %w", ErrTemplateNotFound)
}

// Compile-time assertion：保证 time/gorm/service/actor 都被引入。
var (
	_ = time.Now
	_ = gorm.ErrRecordNotFound
	_ = service.ErrForbidden
	_ = actor.Actor{}
)
