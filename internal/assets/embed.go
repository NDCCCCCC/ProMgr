// Package assets 提供 vendored 字体等二进制资源，供 Phase 6 PDF 渲染使用。
//
// 设计目的（D-22）：
//   - 报告 PDF 渲染需要嵌入 CJK 字体（Noto Sans SC），否则中文 glyph 渲染为空白方块（tofu）
//   - 字体文件 ~10 MB，用 `//go:embed` 编译进单二进制（CLAUDE.md 不变：单进程单二进制部署）
//   - .gitattributes 已标记 `*.ttf binary`（02-03 落地，Phase 6 验证仍存在）——
//     Windows core.autocrlf=true 不会把 TTF 的 LF 字节扩展为 CRLF 损坏文件
//
// 不变量：本包不引 gin / net/http / gorm —— 它是纯资源包，可被任意层（service / handler / cmd）
// 安全引用。
package assets

import (
	"embed"
	"io/fs"
)

// fontsFS 由 go:embed 指令在编译期填充，包含 fonts/ 目录下的全部文件。
//
// 注：embed 路径相对于本 embed.go 所在目录（即 internal/assets/）；
// `//go:embed fonts/NotoSansSC-Regular.ttf` 不要写绝对路径，也不要写 `..`。
//
//go:embed fonts/NotoSansSC-Regular.ttf
var fontsFS embed.FS

// NotoSansSCRegular 返回 vendored Noto Sans SC Regular TTF 的原始字节。
//
// 调用方典型用法（fpdf）：
//
//	ttfBytes, err := assets.NotoSansSCRegular()
//	if err != nil { return err }
//	pdf.AddUTF8FontFromBytes("noto", "", ttfBytes)
//
// 字节返回（而非 fs.FS）的原因：
//   - fpdf.AddUTF8FontFromBytes 接受 []byte，无需 fs.FS 抽象
//   - 一次读入内存（~10 MB）即可，PDF 渲染本身就要把字体子集嵌入输出文件
//   - 调用方零运行期 I/O 错误路径（编译期已校验文件存在）
func NotoSansSCRegular() ([]byte, error) {
	return fs.ReadFile(fontsFS, "fonts/NotoSansSC-Regular.ttf")
}

// Fonts 返回 fonts/ 子树 fs.FS（包含 NotoSansSC-Regular.ttf）。
//
// 主要用于测试与调试（fs.WalkDir 枚举可用字体）；生产路径用 NotoSansSCRegular() 更直接。
func Fonts() (fs.FS, error) {
	return fs.Sub(fontsFS, "fonts")
}
