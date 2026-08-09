// Package materialimport — failure_report.go 失败行 XLSX 报告生成 + 上传（Phase 6 06-03a DATA-03）。
//
// 业务流：
//   - StreamMaterials 收集 []RowError 后调用 BuildFailureReport
//   - 用 excelize.NewFile 生成 XLSX：4 列（行号 / 列 / 原始值 / 失败原因）
//   - 写入 bytes.Buffer → attachment.Service.Upload（state=temp）
//   - 调 attachment.Service.ConfirmBatchTx 把 state 改 confirmed + 绑定 biz_type=import_task
//     + biz_id=jobID（plan acceptance：state=confirmed，import task IS the biz owner）
//
// 安全不变量：
//   - biz_id=jobID 是内存态 uint，无 FK 约束（attachments 扁平多态，service 层保证关系）
//   - confirmed 状态不会被 attachment GC 回收（gc.go WHERE state='temp' 硬编码）
//   - 失败报告写盘失败不阻塞主流程（StreamMaterials 仅 slog.Warn，继续推进到 Status=completed）
package materialimport

import (
	"bytes"
	"context"
	"fmt"

	"github.com/xuri/excelize/v2"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/attachment"
)

// failureReportSheet 是生成的 XLSX 中数据所在的 sheet 名。
const failureReportSheet = "Failures"

// failureReportBizType 是失败报告 attachment 的 biz_type 值。
//
// 与 attachments 表的 model.BizType 字符串值对齐 —— 取 "import_task"（非既有 model.BizType*
// 常量；Phase 6 06-03a 引入此新 biz 关系，attachments.biz_type 是 free-form string）。
const failureReportBizType model.BizType = "import_task"

// failureReportContentType 是失败报告 XLSX 的 MIME 类型（让 attachment.Upload 通过白名单）。
const failureReportContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// failureReportFileName 是失败报告 XLSX 的文件名（attachment.FileName 字段值）。
const failureReportFileName = "import-failures.xlsx"

// failureReportHeaders 是失败报告 XLSX 的表头（4 列）。
var failureReportHeaders = []string{"行号", "列", "原始值", "失败原因"}

// BuildFailureReport 把失败行列表序列化为 XLSX，上传为 attachment，返回 attachment ID。
//
// 失败报告 XLSX 4 列（行号 / 列 / 原始值 / 失败原因），每行对应一条 RowError。
// 上传后立即 ConfirmBatchTx 改 state=confirmed + 绑 biz_type=import_task + biz_id=jobID
// （jobID 是 in-memory uint，attachments 表扁平多态无 FK 约束，biz_id 仅做语义关联）。
//
// 调用方：StreamMaterials 在 len(failures) > 0 时调用；失败时 slog.Warn 但不阻塞主流程
// （用户从 GET /import/materials/:job_id 的 failure_attachment_id=null 看到无报告可下载）。
func (s *Service) BuildFailureReport(ctx context.Context, a actor.Actor, jobID uint, failures []RowError) (uint, error) {
	if s.AttachmentSvc == nil {
		return 0, fmt.Errorf("materialimport: AttachmentSvc not configured")
	}

	// 1. 生成 XLSX bytes
	xlsxBytes, err := buildFailureXLSX(failures)
	if err != nil {
		return 0, fmt.Errorf("build failure xlsx: %w", err)
	}

	// 2. 上传为 attachment（state=temp）
	att, err := s.AttachmentSvc.Upload(ctx, a, attachment.UploadInput{
		FileName:    failureReportFileName,
		ContentType: failureReportContentType,
		SizeBytes:   int64(len(xlsxBytes)),
		Reader:      bytes.NewReader(xlsxBytes),
	})
	if err != nil {
		return 0, fmt.Errorf("upload failure report: %w", err)
	}

	// 3. Confirm：state=temp → confirmed + 绑 biz_type=import_task + biz_id=jobID
	//    （plan acceptance：state=confirmed，import task IS the biz owner）
	if err := s.AttachmentSvc.ConfirmBatchTx(ctx, nil, a, failureReportBizType, jobID, []uint{att.ID}); err != nil {
		return 0, fmt.Errorf("confirm failure report: %w", err)
	}

	return att.ID, nil
}

// buildFailureXLSX 把失败行列表序列化为 XLSX 字节。
//
// sheet="Failures"；删除默认 Sheet1；表头加粗 + 浅色填充；4 列对应 failureReportHeaders。
func buildFailureXLSX(failures []RowError) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := failureReportSheet
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, fmt.Errorf("NewSheet: %w", err)
	}
	f.SetActiveSheet(idx)
	// 删除默认 Sheet1
	if defIdx, gErr := f.GetSheetIndex("Sheet1"); gErr == nil && defIdx >= 0 {
		f.DeleteSheet("Sheet1")
	}

	// 写表头
	for c, h := range failureReportHeaders {
		cell, _ := excelize.CoordinatesToCellName(c+1, 1)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return nil, fmt.Errorf("set header %s: %w", cell, err)
		}
	}

	// 表头样式（粗体 + 灰色填充）
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Family: "Noto Sans SC"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#EEEEEE"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	if err == nil {
		_ = f.SetCellStyle(sheet, "A1", "D1", headerStyle)
	}

	// 写数据行
	for i, fail := range failures {
		row := i + 2
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fail.RowNum)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), fail.Column)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", row), fail.Value)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", row), fail.Reason)
	}

	// 列宽
	_ = f.SetColWidth(sheet, "A", "A", 8)
	_ = f.SetColWidth(sheet, "B", "B", 8)
	_ = f.SetColWidth(sheet, "C", "C", 36)
	_ = f.SetColWidth(sheet, "D", "D", 48)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("write xlsx: %w", err)
	}
	return buf.Bytes(), nil
}
