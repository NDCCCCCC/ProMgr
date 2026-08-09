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
// 06-02a RED 阶段：本函数返 (nil, ErrPdfFontMissing) —— 让 RenderPDF 测试 RED。
// 06-02a GREEN 阶段：实装真实的 fpdf 渲染（AddUTF8FontFromBytes + cell drawing）。
func RenderPDF(data ReportData) ([]byte, error) {
	_ = data
	return nil, fmt.Errorf("render pdf: %w", ErrPdfFontMissing)
}

// Compile-time assertion：保证 fpdf 依赖被本文件引入（防止未来重构把 import 删了
// 却没发现 RenderPDF 走错了路径）。
var _ = fpdf.New
