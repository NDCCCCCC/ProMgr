// Package report — excel.go 用 xuri/excelize/v2 把 ReportData 渲染为 .xlsx 字节。
//
// 设计决策（CLAUDE.md pre-approved excelize/v2 v2.8.1+；本 plan 实际装 v2.8.1）：
//   - 纯 Go，单二进制
//   - 模块路径用 xuri/excelize/v2（不是 CLAUDE.md 写的 qax-os/excelize/v2）—— 上游
//     qax-os 组织已迁移到 xuri 个人账号；qax-os/* 版本现在 go get 直接报错
//     "module declares its path as xuri/excelize/v2"（Rule 1 自动修正，详见 SUMMARY 偏差）
//   - Calibri 默认字体不含 CJK glyphs（中文会显示为 □□□）；本渲染给所有 cell 显式
//     设 Noto Sans SC 字体
//
// 输出布局（5 段，与 HTML/PDF 对齐）：
//  1. 公司抬头（A1:F1 merge，bold 16pt）
//  2. 产品 + 批次信息（A3 / A4）
//  3. 检验项表格（A6:F? header bold gray + 数据行）
//  4. 结论（合并 4 行高）
//  5. 签字栏（测试 / 审核 / 批准）
//
// 不变量：本文件不引 gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ExcelSheetName 是输出 sheet 名（与 plan acceptance 对齐：「first sheet "Report"」）。
const ExcelSheetName = "Report"

// RenderExcel 把 ReportData 渲染为 .xlsx 字节流。
//
// sheet 名 "Report"（plan acceptance）。布局见文件头注释。
func RenderExcel(data ReportData) ([]byte, error) {
	// T-06-02-4 DoS mitigation
	if len(data.InspectionItems) > MaxInspectionItems {
		return nil, fmt.Errorf("render excel: inspection items %d > cap %d: %w",
			len(data.InspectionItems), MaxInspectionItems, ErrRenderFailed)
	}

	f := excelize.NewFile()
	defer f.Close()

	// 把默认 sheet 改名为 "Report"（plan acceptance：「first sheet "Report"」）
	defaultSheet := f.GetSheetName(0)
	if defaultSheet != ExcelSheetName {
		idx, err := f.NewSheet(ExcelSheetName)
		if err != nil {
			return nil, fmt.Errorf("render excel: new sheet: %w: %v", ErrRenderFailed, err)
		}
		// 设 Report 为 active sheet（idx 来自 NewSheet 返回值，避免二次查找）
		f.SetActiveSheet(idx)
		// 删默认 Sheet1（NewSheet 不会自动删默认 sheet）
		if defIdx, gErr := f.GetSheetIndex(defaultSheet); gErr == nil && defIdx >= 0 {
			if delErr := f.DeleteSheet(defaultSheet); delErr != nil {
				// 删失败非致命（默认 sheet 仍在但不会影响主输出）；只记录
				_ = delErr
			}
		}
	}

	// 通用样式：Noto Sans SC（CJK 友好；Calibri 默认不含 CJK glyph）
	cjkFont := &excelize.Font{Family: "Noto Sans SC", Size: 11, Color: "000000"}

	// 1. 公司抬头（A1:F1 merge，bold 16pt 居中）
	if err := f.SetCellValue(ExcelSheetName, "A1", data.CompanyLetterhead); err != nil {
		return nil, fmt.Errorf("render excel: A1 letterhead: %w: %v", ErrRenderFailed, err)
	}
	if err := f.MergeCell(ExcelSheetName, "A1", "F1"); err != nil {
		return nil, fmt.Errorf("render excel: merge A1:F1: %w: %v", ErrRenderFailed, err)
	}
	letterheadStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "Noto Sans SC", Size: 16, Bold: true, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, fmt.Errorf("render excel: letterhead style: %w: %v", ErrRenderFailed, err)
	}
	if err := f.SetCellStyle(ExcelSheetName, "A1", "F1", letterheadStyle); err != nil {
		return nil, fmt.Errorf("render excel: apply letterhead style: %w: %v", ErrRenderFailed, err)
	}

	// 2. 产品 + 批次信息（A3 / A4）
	productLine := fmt.Sprintf("产品：%s %s", data.ProductCode, data.ProductName)
	batchLine := fmt.Sprintf("批次：%s (%s)", data.BatchCode, data.BatchStage)
	if err := f.SetCellValue(ExcelSheetName, "A3", productLine); err != nil {
		return nil, fmt.Errorf("render excel: A3: %w: %v", ErrRenderFailed, err)
	}
	if err := f.SetCellValue(ExcelSheetName, "A4", batchLine); err != nil {
		return nil, fmt.Errorf("render excel: A4: %w: %v", ErrRenderFailed, err)
	}
	infoStyle, err := f.NewStyle(&excelize.Style{Font: cjkFont})
	if err == nil {
		_ = f.SetCellStyle(ExcelSheetName, "A3", "A4", infoStyle)
	}

	// 3. 检验项表格
	headerRow := 6
	headers := []string{"检验项", "单位", "LSL", "USL", "实测", "判定"}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Family: "Noto Sans SC", Size: 11, Bold: true, Color: "000000"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("render excel: header style: %w: %v", ErrRenderFailed, err)
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, headerRow)
		if err := f.SetCellValue(ExcelSheetName, cell, h); err != nil {
			return nil, fmt.Errorf("render excel: header %s: %w: %v", cell, ErrRenderFailed, err)
		}
	}
	headerEnd, _ := excelize.CoordinatesToCellName(len(headers), headerRow)
	headerStart, _ := excelize.CoordinatesToCellName(1, headerRow)
	if err := f.SetCellStyle(ExcelSheetName, headerStart, headerEnd, headerStyle); err != nil {
		return nil, fmt.Errorf("render excel: apply header style: %w: %v", ErrRenderFailed, err)
	}

	// 数据行
	bodyStyle, err := f.NewStyle(&excelize.Style{
		Font: cjkFont,
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("render excel: body style: %w: %v", ErrRenderFailed, err)
	}
	row := headerRow + 1
	for _, item := range data.InspectionItems {
		measured := item.MeasuredText
		if measured == "" {
			measured = formatFloat(item.Measured)
		}
		values := []string{
			item.Name, item.Unit,
			formatFloatPtr(item.LSL), formatFloatPtr(item.USL),
			measured, item.Judgement,
		}
		for i, v := range values {
			cell, _ := excelize.CoordinatesToCellName(i+1, row)
			if err := f.SetCellValue(ExcelSheetName, cell, v); err != nil {
				return nil, fmt.Errorf("render excel: cell %s: %w: %v", cell, ErrRenderFailed, err)
			}
		}
		bodyEnd, _ := excelize.CoordinatesToCellName(len(values), row)
		bodyStart, _ := excelize.CoordinatesToCellName(1, row)
		_ = f.SetCellStyle(ExcelSheetName, bodyStart, bodyEnd, bodyStyle)
		row++
	}

	// 4. 结论
	row += 1
	conclusionLabelCell, _ := excelize.CoordinatesToCellName(1, row)
	if err := f.SetCellValue(ExcelSheetName, conclusionLabelCell, "结论"); err != nil {
		return nil, fmt.Errorf("render excel: conclusion label: %w: %v", ErrRenderFailed, err)
	}
	conclusionLabelStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Family: "Noto Sans SC", Size: 11, Bold: true, Color: "000000"},
	})
	_ = f.SetCellStyle(ExcelSheetName, conclusionLabelCell, conclusionLabelCell, conclusionLabelStyle)
	row++
	conclusionStart, _ := excelize.CoordinatesToCellName(1, row)
	conclusionEnd, _ := excelize.CoordinatesToCellName(6, row+3)
	if err := f.SetCellValue(ExcelSheetName, conclusionStart, data.Conclusion); err != nil {
		return nil, fmt.Errorf("render excel: conclusion value: %w: %v", ErrRenderFailed, err)
	}
	if err := f.MergeCell(ExcelSheetName, conclusionStart, conclusionEnd); err != nil {
		return nil, fmt.Errorf("render excel: merge conclusion: %w: %v", ErrRenderFailed, err)
	}
	_ = f.SetCellStyle(ExcelSheetName, conclusionStart, conclusionStart, infoStyle)
	row += 5

	// 5. 签字栏
	signTesterCell, _ := excelize.CoordinatesToCellName(1, row)
	signReviewerCell, _ := excelize.CoordinatesToCellName(3, row)
	signManagerCell, _ := excelize.CoordinatesToCellName(5, row)
	_ = f.SetCellValue(ExcelSheetName, signTesterCell, "测试："+data.Sign.Tester)
	_ = f.SetCellValue(ExcelSheetName, signReviewerCell, "审核："+data.Sign.Reviewer)
	_ = f.SetCellValue(ExcelSheetName, signManagerCell, "批准："+data.Sign.Manager)
	_ = f.SetCellStyle(ExcelSheetName, signTesterCell, signManagerCell, infoStyle)
	row++

	// 生成时刻（页脚）
	if data.GeneratedAtStr != "" {
		genCell, _ := excelize.CoordinatesToCellName(1, row)
		_ = f.SetCellValue(ExcelSheetName, genCell, "生成时间："+data.GeneratedAtStr)
	}

	// 列宽
	_ = f.SetColWidth(ExcelSheetName, "A", "A", 28)
	_ = f.SetColWidth(ExcelSheetName, "B", "B", 10)
	_ = f.SetColWidth(ExcelSheetName, "C", "F", 14)

	// 写到 buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("render excel: write to buffer: %w: %v", ErrRenderFailed, err)
	}
	return buf.Bytes(), nil
}

// Compile-time：保证 bytes 引入（pdf.go 同款 buf.Bytes() 模式）。
var _ = bytes.NewBuffer
