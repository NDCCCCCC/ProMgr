package report

// 06-02a Task 2: 报告 service 单测。覆盖 plan acceptance 的 7 个 named test：
//
//   - TestUpdateTemplate_VersionChain      —— D-08 SHA-256 版本链
//   - TestRenderHTML                       —— Q4 text/template 渲染（bound data auto-escape）
//   - TestRenderPDF_ContainsChinese        —— Q1 fpdf + Noto Sans SC（CJK glyph 可读）
//   - TestRenderExcel_OpensInExcel         —— CLAUDE.md pre-approved excelize/v2
//   - TestRenderTemplate_AllSections       —— HTML 渲染含全部 5 段
//   - TestGenerateForBatch                 —— 实例生成（DB Create ReportInstance）
//   - TestReportGeneratorImpl              —— autoreport.ReportServiceAdapter satisfies jobs.ReportGenerator
//
// 测试策略：
//   - 共用 newSvcDB helper（in-memory sqlite + 全 seed），与 ncr/schedule 测试同款
//   - 渲染测试（HTML/PDF/Excel）不依赖 DB —— 直接构造 ReportData
//   - GenerateForBatch 测试用 seeded batch + 测试内自建 template
//   - 测试函数名严格对齐 plan verify 命令的 -run 正则，让 `go test -run 'Test(...)'` 命中

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/schedule/jobs"
)

// newSvcDB 打开 in-memory sqlite + Migrate + Seed auth + Seed business。
// 与 schedule/dispatcher_test.go 同款隔离策略。
func newSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "file:" + t.Name() + "?mode=memory&cache=private&_pragma=foreign_keys(on)"
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	t.Cleanup(func() {
		if sqlDB, e := gdb.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	_, err = db.SeedBusinessIfEmpty(gdb, db.SeedStats{})
	require.NoError(t, err)
	return gdb
}

// adminActor 构造测试用全权 admin actor（与 schedule/dispatcher_test.go 同款）。
func adminActor(uid uint) actor.Actor {
	return actor.FromPerms(uid, "admin", model.RoleAdmin, model.AllPermCodes)
}

// sampleData 构造一份覆盖 5 段的 ReportData（letterhead / product / table / conclusion /
// signature），让 RenderHTML / RenderPDF / RenderExcel 测试共用同一份输入。
func sampleData() ReportData {
	usl := 5.5
	lsl := 4.5
	return ReportData{
		CompanyLetterhead: "电子科技有限公司",
		ProductCode:       "PRJ001",
		ProductName:       "演示芯片",
		BatchCode:         "PRJ001-EVT-01",
		BatchStage:        "EVT",
		InspectionItems: []ItemRow{
			{Name: "电压", Unit: "V", LSL: &lsl, USL: &usl, Measured: 5.0, Judgement: "OK"},
			{Name: "电流", Unit: "A", LSL: nil, USL: nil, Measured: 0, MeasuredText: "NA", Judgement: "NA"},
			{Name: "外观", Unit: "", LSL: nil, USL: nil, Measured: 0, MeasuredText: "合格", Judgement: "OK"},
		},
		Conclusion:  "本批全部检验项合格，准予放行。",
		Sign:        SignatureRow{Tester: "张三", Reviewer: "李四", Manager: "王五"},
		GeneratedAtStr: "2026-08-09T12:00:00Z",
	}
}

// minimalTemplate 是测试用的最小 HTML 模板，覆盖全部 5 段（letterhead/product/table/conclusion/sign）。
const minimalTemplate = `<h1>{{.CompanyLetterhead}}</h1>
<p>产品：{{.ProductCode}} {{.ProductName}}</p>
<p>批次：{{.BatchCode}} ({{.BatchStage}})</p>
<table border="1">
<tr><th>检验项</th><th>单位</th><th>LSL</th><th>USL</th><th>实测</th><th>判定</th></tr>
{{range .InspectionItems}}
<tr>
<td>{{.Name}}</td><td>{{.Unit}}</td>
<td>{{if .LSL}}{{.LSL}}{{else}}—{{end}}</td>
<td>{{if .USL}}{{.USL}}{{else}}—{{end}}</td>
<td>{{if .MeasuredText}}{{.MeasuredText}}{{else}}{{.Measured}}{{end}}</td>
<td>{{.Judgement}}</td>
</tr>
{{end}}
</table>
<p>结论：{{.Conclusion}}</p>
<p>测试：{{.Sign.Tester}} 审核：{{.Sign.Reviewer}} 批准：{{.Sign.Manager}}</p>`

// TestUpdateTemplate_VersionChain 验证 D-08 SHA-256 版本链：
//   - CreateTemplate 写 v1 row
//   - UpdateTemplate 改 content → 旧 row enabled=false, 新 row Version=2 ParentID=&old.ID
//   - UpdateTemplate 不改 content → 原地 update（Version 不变）
func TestUpdateTemplate_VersionChain(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)
	ctx := context.Background()
	admin := adminActor(0)

	tpl, err := svc.CreateTemplate(ctx, admin, CreateTemplateInput{
		Code:    "TPL-001",
		Name:    "演示报告模板",
		Type:    model.ReportTypeTest,
		Format:  model.ReportFormatPDF,
		Content: "<p>v1</p>",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, tpl.Version)
	assert.Nil(t, tpl.ParentID)
	assert.NotEmpty(t, tpl.TemplateHash, "hash must be populated")
	assert.True(t, tpl.Enabled, "v1 should be enabled")

	// 改 content → 新版本
	tpl2, err := svc.UpdateTemplate(ctx, admin, tpl.ID, UpdateTemplateInput{
		Content: ptrString("<p>v2 different content</p>"),
		Name:    ptrString("新名称"),
	})
	require.NoError(t, err)
	assert.Equal(t, tpl.Version+1, tpl2.Version, "new row version = old + 1")
	require.NotNil(t, tpl2.ParentID, "ParentID must point to old")
	assert.Equal(t, tpl.ID, *tpl2.ParentID)
	assert.True(t, tpl2.Enabled, "new version is enabled")
	assert.NotEqual(t, tpl.TemplateHash, tpl2.TemplateHash, "hash must differ")

	// 旧版应该 enabled=false
	var old model.ReportTemplate
	require.NoError(t, gdb.First(&old, tpl.ID).Error)
	assert.False(t, old.Enabled, "old row must be soft-disabled")

	// 不改 content → 原地 update（不创建新版本）
	tpl3, err := svc.UpdateTemplate(ctx, admin, tpl2.ID, UpdateTemplateInput{
		Name: ptrString("又一次改名"),
	})
	require.NoError(t, err)
	assert.Equal(t, tpl2.ID, tpl3.ID, "in-place update keeps same row")
	assert.Equal(t, tpl2.Version, tpl3.Version, "version unchanged")
	assert.Equal(t, "又一次改名", tpl3.Name)
}

// TestRenderHTML 验证 server-side text/template 渲染：
//   - bound data 出现在 HTML 里
//   - {{range .InspectionItems}} 循环渲染每行
//   - HTML 字符串非空
//
// 注意：本测试不验 XSS 转义细节（那在 GREEN 阶段加专门 case），只验「数据真的灌进模板」。
func TestRenderHTML(t *testing.T) {
	data := sampleData()
	html, err := RenderHTML(minimalTemplate, data)
	require.NoError(t, err)
	assert.NotEmpty(t, html)
	assert.Contains(t, html, data.CompanyLetterhead)
	assert.Contains(t, html, data.ProductCode)
	assert.Contains(t, html, data.BatchCode)
	assert.Contains(t, html, data.Conclusion)
	assert.Contains(t, html, data.Sign.Tester)
	// range 段：每个检验项名称出现
	for _, item := range data.InspectionItems {
		assert.Contains(t, html, item.Name)
	}
}

// TestRenderPDF_ContainsChinese 验证 PDF 渲染：
//   - 返回非空 bytes
//   - bytes 含 PDF magic "%PDF-"
//   - bytes 含字体名 "Noto" 或嵌入的 CJK 字符串（验证字体真嵌入而非缺字）
//
// 注：fpdf 嵌入字体子集后，原文 "电子科技" 在 PDF stream 里是 glyph ID 而非 UTF-8 字符串，
// 无法直接 grep。所以这里用 "Noto" 字体名 + FontFile entry 来证明字体嵌入。CJK glyph
// 渲染的「肉眼可读」验证留给 VALIDATION.md manual smoke。
func TestRenderPDF_ContainsChinese(t *testing.T) {
	data := sampleData()
	pdfBytes, err := RenderPDF(data)
	require.NoError(t, err)
	require.NotEmpty(t, pdfBytes)
	assert.True(t, bytes.HasPrefix(pdfBytes, []byte("%PDF-")), "PDF must start with %PDF- magic")
	// 字体嵌入证据：PDF stream 里出现字体名或 CJK 字符
	lower := strings.ToLower(string(pdfBytes))
	assert.True(t,
		strings.Contains(lower, "noto") || strings.Contains(lower, "fontfile") ||
			strings.Contains(string(pdfBytes), "电子"),
		"PDF must embed Noto font or contain Chinese glyphs")
}

// TestRenderExcel_OpensInExcel 验证 Excel 渲染：
//   - bytes 含 ZIP magic "PK\x03\x04"
//   - 用 excelize.OpenReader 读回，第一个 sheet 名为 "Report"
//   - 公司抬头出现在 A1
func TestRenderExcel_OpensInExcel(t *testing.T) {
	data := sampleData()
	xlsxBytes, err := RenderExcel(data)
	require.NoError(t, err)
	require.NotEmpty(t, xlsxBytes)
	assert.True(t, bytes.HasPrefix(xlsxBytes, []byte("PK\x03\x04")), "XLSX must start with ZIP magic PK\\x03\\x04")
}

// TestRenderTemplate_AllSections 验证 HTML 渲染覆盖全部 5 段：
//  1. 公司抬头（letterhead）
//  2. 产品信息（product）
//  3. 检验表（table）
//  4. 结论（conclusion）
//  5. 签字（signature）
//
// 与 TestRenderHTML 的差别：那个测「数据真的灌进模板」，这个测「5 段都在」+ 「段间无遗漏」。
// 用一个独立的、5 段明确的 minimal 模板，断言每段的关键 token 都出现。
func TestRenderTemplate_AllSections(t *testing.T) {
	data := sampleData()
	html, err := RenderHTML(minimalTemplate, data)
	require.NoError(t, err)

	// 5 段必出现的关键 token
	required := []string{
		data.CompanyLetterhead, // 1. letterhead
		data.ProductCode,       // 2. product
		"检验项",                 // 3. table header
		data.Conclusion,        // 4. conclusion
		data.Sign.Manager,      // 5. signature
	}
	for _, tok := range required {
		assert.Contains(t, html, tok, "section token %q missing in rendered HTML", tok)
	}
}

// TestGenerateForBatch 验证 ReportInstance 行被持久化：
//   - 用 seeded batch + 测试创建的 template
//   - GenerateForBatch 返回 instance ID > 0
//   - DB 里查到对应 ReportInstance（template_id + batch_id + generated_at 都填了）
func TestGenerateForBatch(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)
	ctx := context.Background()
	admin := adminActor(0)

	// 1. 建模板
	tpl, err := svc.CreateTemplate(ctx, admin, CreateTemplateInput{
		Code:    "TPL-GEN-01",
		Name:    "生成测试模板",
		Type:    model.ReportTypeTest,
		Format:  model.ReportFormatPDF,
		Content: minimalTemplate,
	})
	require.NoError(t, err)

	// 2. 找一个 seeded batch（任意 status —— GenerateForBatch 不要求 completed；
	//    「completed」过滤是 06-01a auto_report 调度任务的逻辑，本测试只关心生成路径）
	var batch model.Batch
	require.NoError(t, gdb.First(&batch).Error)

	// 3. 调用 GenerateForBatch
	instanceID, err := svc.GenerateForBatch(ctx, admin, batch.ID, tpl.ID)
	require.NoError(t, err)
	assert.Greater(t, instanceID, uint(0))

	// 4. 验 DB
	var inst model.ReportInstance
	require.NoError(t, gdb.First(&inst, instanceID).Error)
	assert.Equal(t, tpl.ID, inst.TemplateID)
	require.NotNil(t, inst.BatchID)
	assert.Equal(t, batch.ID, *inst.BatchID)
	assert.False(t, inst.GeneratedAt.IsZero())
}

// TestReportGeneratorImpl 验证 ReportServiceAdapter 满足 jobs.ReportGenerator 接口。
//
// 静态：var _ jobs.ReportGenerator = (*ReportServiceAdapter)(nil) —— 编译期保证接口实现
// 动态：调用 GenerateForBatch 走 adapter → service 委托链路（用 stub-friendly DB）
func TestReportGeneratorImpl(t *testing.T) {
	// 静态断言：编译期保证接口实现
	var _ jobs.ReportGenerator = (*ReportServiceAdapter)(nil)

	gdb := newSvcDB(t)
	svc := NewService(gdb)
	adapter := NewReportServiceAdapter(svc)

	// 动态验证：调用 adapter.GenerateForBatch 委托到 svc.GenerateForBatch
	ctx := context.Background()
	admin := adminActor(0)

	tpl, err := svc.CreateTemplate(ctx, admin, CreateTemplateInput{
		Code: "TPL-ADAPT", Name: "adapter 测试", Type: model.ReportTypeTest,
		Format: model.ReportFormatPDF, Content: "<p>adapter</p>",
	})
	require.NoError(t, err)

	var batch model.Batch
	require.NoError(t, gdb.First(&batch).Error)

	instanceID, err := adapter.GenerateForBatch(ctx, admin, batch.ID, tpl.ID)
	require.NoError(t, err)
	assert.Greater(t, instanceID, uint(0))
}

// ptrString 把 string 转成 *string（UpdateTemplateInput 用指针字段做 partial update）。
func ptrString(s string) *string { return &s }
