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
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// GenerateReportInput 是 POST /reports/generate 的入参。
type GenerateReportInput struct {
	TemplateID uint              // 0 = 用默认模板
	BatchID    uint              // 必填
	NcrID      uint              // 可选（type=ncr 的模板用）
	Format     model.ReportFormat // "" / pdf / xlsx；空 = 用 template.Format
}

// GenerateForBatch 是 06-01a ReportGenerator 接口的具体实现方法。
//
// 由调度任务 auto_report_completed_batch 调用（通过 ReportServiceAdapter 适配器）。
// 入参 templateID=0 时按 batch.stage 选默认模板。
//
// 返回 instanceID —— 调度日志会记录。
func (s *Service) GenerateForBatch(ctx context.Context, a actor.Actor, batchID uint, templateID uint) (uint, error) {
	inst, err := s.GenerateReport(ctx, a, GenerateReportInput{
		TemplateID: templateID,
		BatchID:    batchID,
	})
	if err != nil {
		return 0, err
	}
	return inst.ID, nil
}

// GenerateReport 是 handler 调用路径（POST /reports/generate）：跟 GenerateForBatch
// 的差别在于接受 GenerateReportInput（含 format + ncr_id 灵活参数），返回完整 instance。
//
// 流程：
//  1. RBAC + 校验 batch 存在
//  2. resolveTemplate（按 templateID=0 → 默认 / 非 0 → 指定）
//  3. buildReportData（SQL 拉 batch + test_records + items → ReportData）
//  4. 决定 Format（in.Format > template.Format > pdf）
//  5. 写 ReportInstance 行（file_path 暂留空；PDF/XLSX 字节按需在 render 方法生成）
//  6. 返 *ReportInstance
func (s *Service) GenerateReport(ctx context.Context, a actor.Actor, in GenerateReportInput) (*model.ReportInstance, error) {
	if !a.HasPerm(model.PermReportGenerate) {
		return nil, service.ErrForbidden
	}
	if in.BatchID == 0 {
		return nil, service.Validation(map[string]string{"batch_id": "required"})
	}

	// 1. 加载 batch
	var batch model.Batch
	if err := s.DB.WithContext(ctx).First(&batch, in.BatchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.Validation(map[string]string{"batch_id": "batch not found"})
		}
		return nil, fmt.Errorf("lookup batch: %w", err)
	}

	// 2. resolveTemplate
	tpl, err := s.resolveTemplate(ctx, in.TemplateID, model.ReportTypeTest, batch.Stage)
	if err != nil {
		return nil, err
	}

	// 3. buildReportData —— 预拉数据校验：若 batch 数据组装失败（如 batch 不存在），
	// 直接返错；不预渲染 PDF/XLSX 字节（render 方法按需即时生成，避免占用大量内存）。
	if _, err = s.buildReportData(ctx, in.BatchID); err != nil {
		return nil, err
	}

	// 4. 决定 Format
	format := in.Format
	if format == "" {
		format = tpl.Format
	}
	if format == "" {
		format = model.ReportFormatPDF
	}
	if format != model.ReportFormatPDF && format != model.ReportFormatExcel && format != model.ReportFormatHTML {
		return nil, ErrUnsupportedFormat
	}

	// 5. 写 instance
	title := fmt.Sprintf("%s - %s %s 报告", batch.Code, tpl.Name, time.Now().Format("2006-01-02"))
	inst := model.ReportInstance{
		TemplateID: tpl.ID,
		BatchID:    &batch.ID,
		Title:      title,
		Format:     format,
		FilePath:   "", // PDF/XLSX 字节按需在 render 方法生成；此处仅落元数据行
		GeneratedAt: time.Now(),
	}
	// GeneratedByID 仅在 actor 有真实 UserID（>0）时填；UserID=0 是合成 admin
	// （测试 / 调度 system actor），写 0 会触发 FK constraint（users 表无 id=0）。
	if a.UserID > 0 {
		inst.GeneratedByID = &a.UserID
	}
	if in.NcrID != 0 {
		inst.NcrID = &in.NcrID
	}
	if err := s.DB.WithContext(ctx).Create(&inst).Error; err != nil {
		return nil, fmt.Errorf("create report instance: %w", err)
	}

	return &inst, nil
}

// GetInstance 取单条 instance（含 Preload Template/Batch）。
func (s *Service) GetInstance(ctx context.Context, a actor.Actor, id uint) (*model.ReportInstance, error) {
	if !a.HasPerm(model.PermReportRead) {
		return nil, service.ErrForbidden
	}
	var inst model.ReportInstance
	if err := s.DB.WithContext(ctx).
		Preload("Template").
		Preload("Batch").
		First(&inst, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInstanceNotFound
		}
		return nil, fmt.Errorf("get instance: %w", err)
	}
	return &inst, nil
}

// RenderInstanceHTMLForHandler 把指定 instance 的 batch 数据 + template 内容渲染为 HTML。
//
// 由 HandleGetReportPreview 调用（GET /reports/:id/preview 返 HTML 字符串）。
// 用合成 admin actor（system）来过 service 内部的 RBAC —— 真实 RBAC 已在 router 层
// middleware.RequirePerm(PermReportRead) 完成，service 层无需重复校验。
func (s *Service) RenderInstanceHTMLForHandler(ctx context.Context, id uint) (string, error) {
	return s.renderInstance(ctx, id, model.ReportFormatHTML)
}

// RenderInstancePDFForHandler 同 RenderInstanceHTMLForHandler 但走 PDF 路径。
//
// 由 HandleExportPDF 调用。每次调用都即时渲染（不缓存字节，避免占用大量内存）。
func (s *Service) RenderInstancePDFForHandler(ctx context.Context, id uint) ([]byte, error) {
	return s.renderInstanceBytes(ctx, id, "pdf")
}

// RenderInstanceExcelForHandler 同上但走 Excel。
//
// 由 HandleExportExcel 调用。
func (s *Service) RenderInstanceExcelForHandler(ctx context.Context, id uint) ([]byte, error) {
	return s.renderInstanceBytes(ctx, id, "excel")
}

// renderInstance 是 HTML 路径的内部实现：取 instance → buildReportData → RenderHTML。
func (s *Service) renderInstance(ctx context.Context, id uint, format model.ReportFormat) (string, error) {
	sysActor := actor.FromPerms(0, "system", model.RoleAdmin, model.AllPermCodes)
	inst, err := s.GetInstance(ctx, sysActor, id)
	if err != nil {
		return "", err
	}
	if inst.Template == nil {
		return "", ErrTemplateNotFound
	}
	if inst.BatchID == nil {
		return "", ErrInstanceFileMissing
	}
	data, err := s.buildReportData(ctx, *inst.BatchID)
	if err != nil {
		return "", err
	}
	_ = format // reserved：未来按 instance.Format 选不同 template path
	return RenderHTML(inst.Template.Content, data)
}

// renderInstanceBytes 是 PDF / Excel 路径的内部实现。
//
// kind: "pdf" 走 RenderPDF；"excel" 走 RenderExcel；其它返 ErrUnsupportedFormat。
func (s *Service) renderInstanceBytes(ctx context.Context, id uint, kind string) ([]byte, error) {
	sysActor := actor.FromPerms(0, "system", model.RoleAdmin, model.AllPermCodes)
	inst, err := s.GetInstance(ctx, sysActor, id)
	if err != nil {
		return nil, err
	}
	if inst.BatchID == nil {
		return nil, ErrInstanceFileMissing
	}
	data, err := s.buildReportData(ctx, *inst.BatchID)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "pdf":
		return RenderPDF(data)
	case "excel":
		return RenderExcel(data)
	default:
		return nil, ErrUnsupportedFormat
	}
}

// buildReportData 把 Batch + TestRecord + TestRecordItem 组装为 ReportData（PDF/Excel/HTML 共用）。
//
// SQL 策略：
//   - batch：含 Preload Product（拿产品编码/名称）
//   - test_records：按 batch_id 拉，按 tested_at DESC 排
//   - test_record_items：按 record_id 拉，Preload Param（拿 name + unit + lsl/usl）
//
// ReportData 组装：
//   - CompanyLetterhead 暂固定为 "ProMgr 试制管理平台"（无 Company 表，MVP 简化）
//   - InspectionItems = 每个 test_record_item 投影一行（不去重 —— 多 sample 多行）
//   - Sign 三联：从 batch.Owner / record.TestedBy / 空（MVP 无审批流，第二/三签留空）
func (s *Service) buildReportData(ctx context.Context, batchID uint) (ReportData, error) {
	// 1. Batch + Product
	var batch model.Batch
	if err := s.DB.WithContext(ctx).Preload("Product").First(&batch, batchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ReportData{}, service.Validation(map[string]string{"batch_id": "batch not found"})
		}
		return ReportData{}, fmt.Errorf("load batch: %w", err)
	}

	// 2. TestRecords + Items
	var records []model.TestRecord
	if err := s.DB.WithContext(ctx).
		Where("batch_id = ?", batchID).
		Order("tested_at DESC").
		Find(&records).Error; err != nil {
		return ReportData{}, fmt.Errorf("list test records: %w", err)
	}

	// 收集所有 record_id 一次性拉 items，避免 N+1
	recordIDs := make([]uint, 0, len(records))
	for _, r := range records {
		recordIDs = append(recordIDs, r.ID)
	}
	var rawItems []model.TestRecordItem
	if len(recordIDs) > 0 {
		if err := s.DB.WithContext(ctx).
			Where("record_id IN ?", recordIDs).
			Order("record_id DESC, id ASC").
			Find(&rawItems).Error; err != nil {
			return ReportData{}, fmt.Errorf("list test record items: %w", err)
		}
	}
	paramIDs := make(map[uint]struct{})
	for _, it := range rawItems {
		paramIDs[it.ParamID] = struct{}{}
	}
	params := make(map[uint]model.TestParam, len(paramIDs))
	if len(paramIDs) > 0 {
		ids := make([]uint, 0, len(paramIDs))
		for id := range paramIDs {
			ids = append(ids, id)
		}
		var paramRows []model.TestParam
		if err := s.DB.WithContext(ctx).Where("id IN ?", ids).Find(&paramRows).Error; err != nil {
			return ReportData{}, fmt.Errorf("list test params: %w", err)
		}
		for _, p := range paramRows {
			params[p.ID] = p
		}
	}

	items := make([]ItemRow, 0, len(rawItems))
	for _, it := range rawItems {
		p := params[it.ParamID]
		row := ItemRow{
			Name:      p.Name,
			Unit:      p.Unit,
			LSL:       it.SnapshotLSL,
			USL:       it.SnapshotUSL,
			Judgement: string(it.Judgement),
		}
		if it.ValueNum != nil {
			row.Measured = *it.ValueNum
		}
		if it.ValueText != "" {
			row.MeasuredText = it.ValueText
		}
		items = append(items, row)
	}

	// 整批结论：所有 item 全 OK → 「合格」；任一 NG → 「不合格（含 NG 检验项）」；空 → 「无数据」
	conclusion := "无检验数据"
	if len(items) > 0 {
		hasNG := false
		for _, it := range items {
			if it.Judgement == string(model.JudgementNG) {
				hasNG = true
				break
			}
		}
		if hasNG {
			conclusion = fmt.Sprintf("本批含 NG 检验项，共 %d 项数据，请审阅详情。", len(items))
		} else {
			conclusion = fmt.Sprintf("本批全部检验项合格，共 %d 项数据。", len(items))
		}
	}

	// 签字栏：tester = 最近一条 record 的 tested_by；reviewer / manager 留空（MVP）
	sign := SignatureRow{}
	if len(records) > 0 {
		// 加载 tester 用户名（如果有）
		if records[0].TestedByID != nil {
			var u model.User
			if err := s.DB.WithContext(ctx).First(&u, *records[0].TestedByID).Error; err == nil {
				sign.Tester = u.Username
			}
		}
	}

	data := ReportData{
		CompanyLetterhead: "ProMgr 试制管理平台",
		ProductCode:       "",
		ProductName:       "",
		BatchCode:         batch.Code,
		BatchStage:        string(batch.Stage),
		InspectionItems:   items,
		Conclusion:        conclusion,
		Sign:              sign,
		GeneratedAt:       time.Now(),
		GeneratedAtStr:    time.Now().Format("2006-01-02T15:04:05Z07:00"),
	}
	if batch.Product != nil {
		data.ProductCode = batch.Product.Code
		data.ProductName = batch.Product.Name
	}
	return data, nil
}

// resolveTemplate 解析 templateID（0 = 按 stage/type 选默认）。
//
// 默认策略：找 type=test + enabled=true 中按 updated_at DESC 的第一条。
// stage 当前不参与筛选（MVP 简化：所有 stage 共用 test 模板；未来若按 stage 分模板，
// 可在 ReportTemplate 加 stage 列或在 Content 用 {{.BatchStage}} 分支）。
func (s *Service) resolveTemplate(ctx context.Context, templateID uint, defaultType model.ReportType, _ model.Stage) (*model.ReportTemplate, error) {
	if templateID != 0 {
		var t model.ReportTemplate
		if err := s.DB.WithContext(ctx).First(&t, templateID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrTemplateNotFound
			}
			return nil, fmt.Errorf("resolve template by id: %w", err)
		}
		if !t.Enabled {
			return nil, ErrTemplateNotFound
		}
		return &t, nil
	}
	// 默认模板
	var t model.ReportTemplate
	if err := s.DB.WithContext(ctx).
		Where("type = ? AND enabled = ?", defaultType, true).
		Order("updated_at DESC").
		First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTemplateNotFound
		}
		return nil, fmt.Errorf("resolve default template: %w", err)
	}
	return &t, nil
}

// Compile-time assertion：保证 time/gorm/service/actor 都被引入。
var (
	_ = time.Now
	_ = gorm.ErrRecordNotFound
	_ = service.ErrForbidden
	_ = actor.Actor{}
)
