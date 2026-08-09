// Package report — pdf.go 用 go-pdf/fpdf 把 ReportData 渲染为纯 Go PDF 字节。
//
// 设计决策（Q1 go-pdf/fpdf，user-approved at checkpoint）：
//   - 纯 Go（CGO_ENABLED=0 适配），单二进制嵌入字体（CLAUDE.md 不变）
//   - AddUTF8FontFromBytes 接受 []byte TTF；本包从 internal/assets.NotoSansSCRegular()
//     一次性读入 TTF 字节并 package-level sync.Once 缓存（避免每次渲染重读 10 MB）
//   - 不走 HTML→PDF：pure-Go 生态里没有靠谱的 HTML 渲染器；这里用 fpdf 的 cell API
//     手绘 5 段（letterhead / product / table / conclusion / signature）
//
// 安全保证（threat model T-06-02-3 / T-06-02-4）：
//   - PDF 文件大小不做硬上限（fpdf 子集嵌入比全 TTF 小，<500KB 是 VALIDATION 的
//     manual smoke 项，不在 service 层强校验）
//   - 检验项数量超 MaxInspectionItems=1000 时返 ErrRenderFailed（T-06-02-4 DoS mitigation）
//   - 页数硬上限 50 页（T-06-02-4）：超过返 ErrRenderFailed
//
// 不变量：本文件不引 gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/CPIC/promgr/internal/assets"
	"github.com/go-pdf/fpdf"
)

// MaxPDFPages 是单次 PDF 渲染的页数上限（T-06-02-4 DoS mitigation）。
//
// 50 页 = 5 段内容 × 10 倍冗余，覆盖超大批（1000 项检验）的极端 case；
// 普通批次（10-50 项检验）撑死 3 页，正常使用 0 影响。
const MaxPDFPages = 50

// ttfBytes / ttfOnce 实现 Noto Sans SC TTF 字节的进程级单例缓存。
//
// sync.Once 而非 init() 的原因：失败时返 error 让调用方决定（init 里 panic 会让整个
// 程序启不来；而 PDF 渲染是按需调用，单次失败不该拖垮 server）。assets.NotoSansSCRegular()
// 在编译期已校验文件存在（//go:embed 指令），运行期 IO 错误概率极低 —— 但 Go 的 embed
// 仍可能在极端 case 报错（理论），保持 error 路径完整。
var (
	ttfBytes []byte
	ttfOnce  sync.Once
	ttfErr   error
)

// loadNotoSansSC 用 sync.Once 一次性把 vendored TTF 字节读入 ttfBytes。
// 后续 RenderPDF 直接用 ttfBytes，零 IO。
func loadNotoSansSC() ([]byte, error) {
	ttfOnce.Do(func() {
		ttfBytes, ttfErr = assets.NotoSansSCRegular()
	})
	return ttfBytes, ttfErr
}

// RenderPDF 把 ReportData 渲染为 A4 PDF 字节流。
//
// 5 段布局（与 HTML/Excel 对齐）：
//  1. 公司抬头（20pt 居中粗体）
//  2. 产品 + 批次信息（11pt 两行）
//  3. 检验项表格（10pt 表头 + 数据行；表头 bold gray fill）
//  4. 结论（11pt bold 标签 + MultiCell 10pt 内容）
//  5. 签字栏（测试 / 审核 / 批准，10pt，三列均分）
//
// 页边距：默认 10mm（fpdf 默认）；A4 = 210×297mm。
// 页中断：每个数据行后检查 GetY() > 280，超则 AddPage（保护 footer 不溢出）。
// 页数上限：超过 50 页返 ErrRenderFailed（防 DoS）。
func RenderPDF(data ReportData) ([]byte, error) {
	// T-06-02-4 DoS mitigation
	if len(data.InspectionItems) > MaxInspectionItems {
		return nil, fmt.Errorf("render pdf: inspection items %d > cap %d: %w",
			len(data.InspectionItems), MaxInspectionItems, ErrRenderFailed)
	}

	// 字体加载（一次性，进程级缓存）
	ttf, err := loadNotoSansSC()
	if err != nil {
		return nil, fmt.Errorf("render pdf: load noto sans sc: %w: %v", ErrPdfFontMissing, err)
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(true, 15)

	// 注册 Noto Sans SC TTF 字体（必填，否则中文 glyph 渲染为空白）
	// 同一份 Regular TTF 注册为 ""（regular）和 "B"（bold）—— fpdf 会用 synthetic bold
	// （描边加粗）渲染，无需额外 Bold TTF 字体。CJK 字体大部分场景都用 synthetic bold，
	// 因为 Noto Sans SC Bold 是另一个独立 TTF 文件（10 MB × 2 = 20 MB，本 MVP 不值得）。
	pdf.AddUTF8FontFromBytes("noto", "", ttf)
	pdf.AddUTF8FontFromBytes("noto", "B", ttf)
	pdf.SetFont("noto", "", 12)

	if pdf.Error() != nil {
		return nil, fmt.Errorf("render pdf: setup font: %w: %v", ErrPdfFontMissing, pdf.Error())
	}

	pageCount := 0
	addPage := func() error {
		if pageCount >= MaxPDFPages {
			return fmt.Errorf("render pdf: page count %d > cap %d: %w", pageCount, MaxPDFPages, ErrRenderFailed)
		}
		pdf.AddPage()
		pageCount++
		return nil
	}
	if err := addPage(); err != nil {
		return nil, err
	}

	// 1. 公司抬头
	pdf.SetFontSize(20)
	pdf.SetTextColor(0, 0, 0)
	pdf.MultiCell(0, 12, data.CompanyLetterhead, "", "C", false)
	pdf.Ln(4)

	// 2. 产品信息
	pdf.SetFontSize(11)
	pdf.MultiCell(0, 7, fmt.Sprintf("产品：%s %s", data.ProductCode, data.ProductName), "", "L", false)
	pdf.MultiCell(0, 7, fmt.Sprintf("批次：%s (%s)", data.BatchCode, data.BatchStage), "", "L", false)
	pdf.Ln(3)

	// 3. 检验项表格
	tableTop := pdf.GetY()
	// 表头：6 列 widths（mm），合计 190mm（A4 减边距 10+10=190）
	widths := []float64{50, 20, 25, 25, 30, 40}
	headers := []string{"检验项", "单位", "LSL", "USL", "实测", "判定"}

	pdf.SetFont("noto", "B", 10)
	pdf.SetFillColor(230, 230, 230)
	for i, h := range headers {
		pdf.CellFormat(widths[i], 8, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// 数据行
	pdf.SetFont("noto", "", 10)
	pdf.SetFillColor(255, 255, 255)
	for _, item := range data.InspectionItems {
		if pdf.GetY() > 280 {
			if err := addPage(); err != nil {
				return nil, err
			}
		}
		measured := item.MeasuredText
		if measured == "" {
			measured = formatFloat(item.Measured)
		}
		cells := []string{
			item.Name,
			item.Unit,
			formatFloatPtr(item.LSL),
			formatFloatPtr(item.USL),
			measured,
			item.Judgement,
		}
		for i, c := range cells {
			pdf.CellFormat(widths[i], 7, c, "1", 0, "L", false, 0, "")
		}
		pdf.Ln(-1)
	}
	pdf.Ln(5)
	_ = tableTop

	// 4. 结论
	if pdf.GetY() > 270 {
		if err := addPage(); err != nil {
			return nil, err
		}
	}
	pdf.SetFont("noto", "B", 11)
	pdf.CellFormat(0, 8, "结论", "", 1, "L", false, 0, "")
	pdf.SetFont("noto", "", 10)
	pdf.MultiCell(0, 6, data.Conclusion, "", "L", false)
	pdf.Ln(8)

	// 5. 签字栏
	if pdf.GetY() > 275 {
		if err := addPage(); err != nil {
			return nil, err
		}
	}
	pdf.SetFont("noto", "", 10)
	colW := 60.0
	pdf.CellFormat(colW, 8, "测试："+data.Sign.Tester, "", 0, "L", false, 0, "")
	pdf.CellFormat(colW, 8, "审核："+data.Sign.Reviewer, "", 0, "L", false, 0, "")
	pdf.CellFormat(colW, 8, "批准："+data.Sign.Manager, "", 1, "L", false, 0, "")

	// 生成时刻（页脚）
	pdf.Ln(3)
	if data.GeneratedAtStr != "" {
		pdf.SetFont("noto", "", 8)
		pdf.SetTextColor(120, 120, 120)
		pdf.CellFormat(0, 5, "生成时间："+data.GeneratedAtStr, "", 1, "L", false, 0, "")
	}

	if pdf.Error() != nil {
		return nil, fmt.Errorf("render pdf: post-render: %w: %v", ErrRenderFailed, pdf.Error())
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render pdf: output: %w: %v", ErrRenderFailed, err)
	}
	return buf.Bytes(), nil
}
