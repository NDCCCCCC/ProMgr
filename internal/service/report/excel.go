// Package report — excel.go 用 xuri/excelize/v2 把 ReportData 渲染为 .xlsx 字节。
//
// 设计决策（CLAUDE.md pre-approved excelize/v2 v2.8.1+；本 plan 实际装 v2.10.1）：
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
	"fmt"

	"github.com/xuri/excelize/v2"
)

// RenderExcel 把 ReportData 渲染为 .xlsx 字节流。
//
// 06-02a RED 阶段：本函数返 (nil, ErrRenderFailed) —— 让 RenderExcel 测试 RED。
// 06-02a GREEN 阶段：实装真实的 excelize 渲染。
func RenderExcel(data ReportData) ([]byte, error) {
	_ = data
	return nil, fmt.Errorf("render excel: %w", ErrRenderFailed)
}

// Compile-time assertion：保证 excelize 依赖被本文件引入。
var _ = excelize.NewFile
