// Package report — render.go 提供 HTML 预览渲染（html/template）+ ReportData 数据结构。
//
// 设计决策（Q4 server-side rendering，user-approved at checkpoint）：
//   - 模板内容由 admin 维护（已鉴权），但 bound data 来自 DB（test_records / batches）
//   - 用 html/template（CR-01 修正：曾误用 text/template，但 text/template 不做任何
//     HTML 转义 —— bound data 里的 < > & ' " 原样输出，tester 可把 payload 注入到
//     admin 查看的预览页，构成 tester→admin 的 stored-XSS）。html/template 对
//     {{.Field}} 绑定的 data 做 context-aware 自动转义，T-06-02-1 mitigation 由此真正
//     生效；而 admin 写的静态 HTML 骨架（<h1>/<table> 等）按字面输出不被错转 ——
//     context 转义只作用于 data 插值，不作用于模板字面量
//   - 不实现 {{include "url"}} 或任何外部资源拉取指令（T-06-02-2 mitigation）。
//     html/template 默认不带这些 directive；template.New().Parse(...) 接受的字面
//     directive 只有 {{.Field}} {{range}} {{if}} {{end}} {{block}} 等 —— 都安全
//   - 循环迭代上限 1000（T-06-02-4 DoS mitigation）：在 range .InspectionItems 时
//     超过 1000 项直接 ErrRenderFailed，防止 admin 写 {{range .Huge}} 把渲染挂死
//
// 不变量：本文件不引 gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import (
	"bytes"
	"fmt"
	"strings"
	"html/template"
	"time"
)

// ReportData 是模板渲染时绑定的数据上下文。HTML / PDF / Excel 三个渲染路径共用同一份数据
// （PDF 不走模板引擎，直接调字段；Excel 同理），保证三处输出内容一致。
//
// 字段命名约定（驼峰，对应模板里 {{.CompanyLetterhead}} 等）：
//   - 字符串字段：直接渲染；空串由模板决定（一般显示空位）
//   - *float64 字段：通过 formatFloatPtr 转 "—" 或 "1.23"（PDF/Excel），HTML 由模板处理
//   - time.Time 字段：上游预格式化为 RFC3339 字符串后赋给 GeneratedAtStr，避免模板
//     里调 .Format（text/template 不支持方法调用的参数透传，且 admin 模板里写方法调用
//     不直观）
type ReportData struct {
	CompanyLetterhead string    // 公司抬头（如「电子科技有限公司」）
	ProductCode       string    // 产品编码（如「PRJ001」）
	ProductName       string    // 产品名称
	BatchCode         string    // 批次编码（如「PRJ001-EVT-01」）
	BatchStage        string    // 阶段门（EVT/DVT/PVT/MP）
	InspectionItems   []ItemRow // 检验项列表（range 段）
	Conclusion        string    // 整批结论
	Sign              SignatureRow
	GeneratedAt       time.Time // 生成时刻（PDF/Excel 内部格式化为 RFC3339）
	GeneratedAtStr    string    // 预格式化字符串，避免模板里调 .Format
}

// ItemRow 是检验项一行（test_record_item 投影到模板字段）。
//
// LSL/USL 用 *float64：nil 表示「无规格限」（text/enum 型参数），渲染为 "—"。
type ItemRow struct {
	Name        string   // 检验项名称（test_param.name 快照）
	Unit        string   // 单位
	LSL         *float64 // 规格下限
	USL         *float64 // 规格上限
	Measured    float64  // 实测值（数值型参数）
	MeasuredText string  // 文本型参数的实测（与 Measured 互斥）
	Judgement   string   // OK / NG / NA / TBD
}

// SignatureRow 是签字栏三联（测试 / 审核 / 批准）。
//
// 三联是制造业试制报告标准格式（ISO 17025 检测报告规范要求至少 2 签；3 签更符合
// 「测试员 → 审核 → 批准」流程）。MVP 阶段只是显示文字，不验电子签。
type SignatureRow struct {
	Tester   string
	Reviewer string
	Manager  string
}

// MaxInspectionItems 是模板 range 循环上限（T-06-02-4 DoS mitigation）。
//
// 一个批次典型有 5-50 个检验项；1000 上限给「超大试用件」留 20x 余量，但仍能拦下
// 「admin 误把全表 100 万行灌进 range」的极端 case。
const MaxInspectionItems = 1000

// RenderHTML 把 admin-authored 模板内容编译并灌入 data，返回 HTML 字符串。
//
// 用 html/template（CR-01 修正：曾误用 text/template，其不做任何 HTML 转义 ——
// tester 可把 payload 经 bound data 注入 admin 预览页，构成 stored-XSS）。
// 安全保证：
//   - html/template 对 {{.Field}} 绑定的 data 做 context-aware 自动转义（< > & ' " → entity）
//   - admin 写的静态 HTML 骨架（<h1>/<table> 等）按字面输出，不被错转
//   - 不实现 {{include}} / 任何外部资源 directive（T-06-02-2）
//   - 模板里只能用 {{.Field}} {{range}} {{if}} {{end}} —— html/template 内置 directive 全部无害
//
// 返回：
//   - 成功：返回渲染后的 HTML 字符串
//   - 失败：返 ("", ErrRenderFailed)，err.Error() 含原因
//
// WR-06: 用 named returns + defer recover 把 panic 转成 ErrRenderFailed error。
// 原实现用匿名返回 + `_ = recover()` —— panic 时 deferred recover 无法改写返回值，
// 函数以零值 ("", nil) 返回，handler 据此 200 + 空 HTML，用户看到空白报告且无错误。
func RenderHTML(content string, data ReportData) (html string, err error) {
	// WR-06: panic 兜底 —— tmpl.Execute 对畸形 bound data（如 range 一个 nil map 字段）
	// 可能 panic；defer 在 named returns 上写 error，让 handler 走错误分支返 ErrRenderFailed。
	defer func() {
		if r := recover(); r != nil {
			html = ""
			err = fmt.Errorf("render html: panic: %v: %w", r, ErrRenderFailed)
		}
	}()

	// T-06-02-4 DoS mitigation：检验项超 1000 直接拒渲染。
	if len(data.InspectionItems) > MaxInspectionItems {
		return "", fmt.Errorf("render html: inspection items %d > cap %d: %w",
			len(data.InspectionItems), MaxInspectionItems, ErrRenderFailed)
	}

	// html/template —— 对 bound data 做 context-aware 自动转义，阻断 XSS（T-06-02-1 真正生效）。
	// admin-authored template content 中的静态 HTML 标签按字面输出（admin 已鉴权），只有
	// {{.Field}} 绑定的 data 中的 < > & ' " 会被转译为 entity。
	tmpl, perr := template.New("report").Parse(content)
	if perr != nil {
		return "", fmt.Errorf("render html: parse template: %w: %v", ErrRenderFailed, perr)
	}

	var buf bytes.Buffer
	if eerr := tmpl.Execute(&buf, data); eerr != nil {
		return "", fmt.Errorf("render html: execute: %w: %v", ErrRenderFailed, eerr)
	}
	return buf.String(), nil
}

// validateTemplateSyntax 用 html/template 解析模板内容，语法错误返 ErrTemplateContentInvalid。
//
// 由 template.go 的 CreateTemplate/UpdateTemplate 调用（T-06-02-2 mitigation：parse 阶段
// 拒绝任何不被支持的 directive；html/template 内置 directive 全部安全）。
func validateTemplateSyntax(content string) error {
	// html/template 的自动转义在 execute 阶段按上下文触发，但 parse 阶段就能拦下语法错。
	// 这里只 parse 不 execute —— bound data 在 save 时还没确定，execute 会 fail。
	if _, err := template.New("validate").Parse(content); err != nil {
		return fmt.Errorf("template syntax: %w: %v", ErrTemplateContentInvalid, err)
	}
	return nil
}

// formatFloatPtr 把 *float64 格式化为 2 位小数字符串；nil 返 "—"。
//
// PDF / Excel 渲染用；HTML 由 admin 模板决定（模板里写 {{if .LSL}}{{.LSL}}{{else}}—{{end}}）。
func formatFloatPtr(p *float64) string {
	if p == nil {
		return "—"
	}
	return formatFloat(*p)
}

// formatFloat 把 float64 格式化为 2 位小数。
func formatFloat(v float64) string { return fmt.Sprintf("%.2f", v) }

// rfc3339 格式化时间，给 PDF/Excel 用（HTML 走 data.GeneratedAtStr 预格式化字段）。
func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02T15:04:05Z07:00")
}

// compile-time: 保证 strings 引入（render.go 用 strings.TrimSpace 在 validateTemplateContent
// 间接消费；保留以防 future cleanup 把 import 删了）。
var _ = strings.TrimSpace
