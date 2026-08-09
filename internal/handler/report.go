// Package handler — report.go 是报告模板 / 实例 / 渲染 / 导出的 HTTP 边界（Phase 6 06-02a 完整实装）。
//
// **06-01b stub 状态**：本文件所有方法返 HTTP 501 + 业务码占位 + 中文提示。06-02a 落地时
// 覆盖每个方法体为真实的 service 调用 + DTO 序列化（同 schedule.go 的写法）。方法名
// 已与 router.go 的引用对齐，06-02a 不需要再改 router.go 或 api.go。
//
// 方法清单（9 个，对齐 06-02a owning plan + PATTERNS.md §router canonical block）：
//   - 模板 CRUD：HandleListReportTemplates / HandleCreateReportTemplate / HandleGetReportTemplate
//                / HandleUpdateReportTemplate / HandleDeleteReportTemplate
//   - 报告生成 + 预览 + 导出：HandleGenerateReport / HandleGetReportPreview
//                            / HandleExportPDF / HandleExportExcel
//
// 注：06-01b 的 router.go 把 GET /:id/preview 命名为 HandleGetReportPreview（不是 plan 草述的
// HandleGetReportInstance），因为「取实例」与「预览 HTML」是两个不同操作，本 stub 只走预览路径。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 06-01b 占位业务码（06-02a 落地时由 internal/service/errors.go 10021-10029 段替换）。
const (
	codeReportStubNotImplemented = 10021 // 临时占位，与未来 CodeTemplateNotFound=10021 重叠是有意的（在 06-02a 落地前不会被真用）
)

// HandleListReportTemplates GET /api/v1/report-templates
func (h *API) HandleListReportTemplates(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report template list)",
	})
}

// HandleCreateReportTemplate POST /api/v1/report-templates
func (h *API) HandleCreateReportTemplate(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report template create)",
	})
}

// HandleGetReportTemplate GET /api/v1/report-templates/:id
func (h *API) HandleGetReportTemplate(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report template get)",
	})
}

// HandleUpdateReportTemplate PUT /api/v1/report-templates/:id
//
// 注意：plan 用 PUT 而非 PATCH（PATTERNS §router canonical block 显式标注 checker B1）。
func (h *API) HandleUpdateReportTemplate(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report template update)",
	})
}

// HandleDeleteReportTemplate DELETE /api/v1/report-templates/:id
func (h *API) HandleDeleteReportTemplate(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report template delete)",
	})
}

// HandleGenerateReport POST /api/v1/reports/generate
func (h *API) HandleGenerateReport(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report generate)",
	})
}

// HandleGetReportPreview GET /api/v1/reports/:id/preview（返 HTML，06-02a 落地）
func (h *API) HandleGetReportPreview(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report preview HTML)",
	})
}

// HandleExportPDF GET /api/v1/reports/:id/pdf（返 application/pdf blob，06-02a 落地）
func (h *API) HandleExportPDF(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report export PDF)",
	})
}

// HandleExportExcel GET /api/v1/reports/:id/excel（返 xlsx blob，06-02a 落地）
func (h *API) HandleExportExcel(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, Envelope{
		Code: codeReportStubNotImplemented,
		Message: "not implemented — pending 06-02a (report export Excel)",
	})
}
