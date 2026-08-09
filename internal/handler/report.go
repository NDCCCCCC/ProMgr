// Package handler — report.go 是报告模板 / 实例 / 渲染 / 导出的 HTTP 边界（Phase 6 06-02a 实装）。
//
// 业务逻辑全部委托 internal/service/report.Service；本文件只做参数解析 + service 调用 +
// 信封序列化（同 schedule.go 的写法）。方法名已与 06-01b 的 router.go 注册对齐，本 plan
// 不改 router.go 或 api.go。
//
// 方法清单（9 个）：
//   - 模板 CRUD：HandleListReportTemplates / HandleCreateReportTemplate / HandleGetReportTemplate
//                / HandleUpdateReportTemplate / HandleDeleteReportTemplate
//   - 报告生成 + 预览 + 导出：HandleGenerateReport / HandleGetReportPreview
//                            / HandleExportPDF / HandleExportExcel
//
// 路由（06-01b 已注册）：
//   GET    /api/v1/report-templates           HandleListReportTemplates  (PermReportRead)
//   POST   /api/v1/report-templates           HandleCreateReportTemplate (PermReportWrite)
//   GET    /api/v1/report-templates/:id       HandleGetReportTemplate    (PermReportRead)
//   PUT    /api/v1/report-templates/:id       HandleUpdateReportTemplate (PermReportWrite)
//   DELETE /api/v1/report-templates/:id       HandleDeleteReportTemplate (PermReportWrite)
//   POST   /api/v1/reports/generate           HandleGenerateReport       (PermReportGenerate)
//   GET    /api/v1/reports/:id/preview        HandleGetReportPreview     (PermReportRead)
//   GET    /api/v1/reports/:id/pdf            HandleExportPDF            (PermReportGenerate)
//   GET    /api/v1/reports/:id/excel          HandleExportExcel          (PermReportGenerate)
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/report"
)

// reportTemplateDTO 是模板的 JSON 序列化层（snake_case）。
type reportTemplateDTO struct {
	ID           uint   `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Format       string `json:"format"`
	Content      string `json:"content"`
	Enabled      bool   `json:"enabled"`
	Version      int    `json:"version"`
	ParentID     *uint  `json:"parent_id,omitempty"`
	TemplateHash string `json:"template_hash"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func toReportTemplateDTO(t *model.ReportTemplate) reportTemplateDTO {
	return reportTemplateDTO{
		ID:           t.ID,
		Code:         t.Code,
		Name:         t.Name,
		Type:         string(t.Type),
		Format:       string(t.Format),
		Content:      t.Content,
		Enabled:      t.Enabled,
		Version:      t.Version,
		ParentID:     t.ParentID,
		TemplateHash: t.TemplateHash,
		CreatedAt:    t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// reportInstanceDTO 是实例的 JSON 序列化层。
type reportInstanceDTO struct {
	ID            uint   `json:"id"`
	TemplateID    uint   `json:"template_id"`
	BatchID       *uint  `json:"batch_id,omitempty"`
	NcrID         *uint  `json:"ncr_id,omitempty"`
	Title         string `json:"title"`
	Format        string `json:"format"`
	FilePath      string `json:"file_path,omitempty"`
	GeneratedByID *uint  `json:"generated_by_id,omitempty"`
	GeneratedAt   string `json:"generated_at"`
}

func toReportInstanceDTO(i *model.ReportInstance) reportInstanceDTO {
	dto := reportInstanceDTO{
		ID:            i.ID,
		TemplateID:    i.TemplateID,
		BatchID:       i.BatchID,
		NcrID:         i.NcrID,
		Title:         i.Title,
		Format:        string(i.Format),
		FilePath:      i.FilePath,
		GeneratedByID: i.GeneratedByID,
		GeneratedAt:   i.GeneratedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	return dto
}

// writeReportError 把 report 包 sentinel 映射到业务码信封或 HTTP 状态码。
//
// 映射规则（D-27：仅 append 10021-10029；不重排既有码）：
//   - ErrForbidden → 403
//   - ErrTemplateNotFound / ErrInstanceNotFound → 404
//   - ErrTemplateTooLarge / ErrTemplateContentInvalid → 对应业务码
//   - ErrValidation → code=10003（带字段级 data）
//   - 其它 → 500
func writeReportError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, report.ErrTemplateNotFound):
		HTTPError(c, http.StatusNotFound, "报告模板不存在")
	case errors.Is(err, report.ErrInstanceNotFound):
		HTTPError(c, http.StatusNotFound, "报告实例不存在")
	case errors.Is(err, report.ErrInstanceFileMissing):
		HTTPError(c, http.StatusNotFound, "报告文件丢失")
	case errors.Is(err, report.ErrTemplateTooLarge):
		Fail(c, report.CodeTemplateTooLarge, err.Error())
	case errors.Is(err, report.ErrTemplateContentInvalid):
		Fail(c, report.CodeTemplateContentInvalid, err.Error())
	case errors.Is(err, report.ErrTemplateHashMismatch):
		Fail(c, report.CodeTemplateHashMismatch, err.Error())
	case errors.Is(err, report.ErrPdfFontMissing):
		Fail(c, report.CodePdfFontMissing, err.Error())
	case errors.Is(err, report.ErrUnsupportedFormat):
		Fail(c, report.CodeUnsupportedFormat, err.Error())
	case errors.Is(err, report.ErrRenderFailed):
		Fail(c, report.CodeRenderFailed, err.Error())
	case errors.Is(err, service.ErrValidation):
		FailWithData(c, service.CodeValidation, err.Error(), nil)
	case errors.Is(err, service.ErrCodeExists):
		Fail(c, service.CodeConflict, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}

// HandleListReportTemplates GET /api/v1/report-templates?type=&include_disabled=&page=&page_size=
func (h *API) HandleListReportTemplates(c *gin.Context) {
	filter := report.ListTemplatesFilter{
		Type:            c.Query("type"),
		IncludeDisabled: c.Query("include_disabled") == "true",
		Page:            atoiDefault(c.Query("page"), 0),
		PageSize:        atoiDefault(c.Query("page_size"), 0),
	}
	a, _ := middleware.FromGin(c)
	items, total, err := h.ReportTemplate.ListTemplates(c.Request.Context(), a, filter)
	if err != nil {
		writeReportError(c, err)
		return
	}
	dtos := make([]reportTemplateDTO, len(items))
	for i := range items {
		dtos[i] = toReportTemplateDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos, "total": total, "page": filter.Page, "page_size": filter.PageSize,
	}})
}

// createReportTemplatePayload 是 POST 入参。
type createReportTemplatePayload struct {
	Code    string `json:"code" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Type    string `json:"type"`
	Format  string `json:"format"`
	Content string `json:"content"`
}

// HandleCreateReportTemplate POST /api/v1/report-templates
func (h *API) HandleCreateReportTemplate(c *gin.Context) {
	var in createReportTemplatePayload
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, service.CodeValidation, "请求体非法: "+err.Error())
		return
	}
	a, _ := middleware.FromGin(c)
	t, err := h.ReportTemplate.CreateTemplate(c.Request.Context(), a, report.CreateTemplateInput{
		Code:    in.Code,
		Name:    in.Name,
		Type:    model.ReportType(in.Type),
		Format:  model.ReportFormat(in.Format),
		Content: in.Content,
	})
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toReportTemplateDTO(t)})
}

// HandleGetReportTemplate GET /api/v1/report-templates/:id
func (h *API) HandleGetReportTemplate(c *gin.Context) {
	id, ok := parseReportUintParam(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	t, err := h.ReportTemplate.GetTemplate(c.Request.Context(), a, id)
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toReportTemplateDTO(t)})
}

// updateReportTemplatePayload 是 PUT 入参（指针字段 partial update）。
type updateReportTemplatePayload struct {
	Name    *string `json:"name,omitempty"`
	Type    *string `json:"type,omitempty"`
	Format  *string `json:"format,omitempty"`
	Content *string `json:"content,omitempty"`
}

// HandleUpdateReportTemplate PUT /api/v1/report-templates/:id
//
// 注：plan 用 PUT 而非 PATCH（PATTERNS §router canonical block 显式标注 checker B1）。
func (h *API) HandleUpdateReportTemplate(c *gin.Context) {
	id, ok := parseReportUintParam(c, "id")
	if !ok {
		return
	}
	var in updateReportTemplatePayload
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, service.CodeValidation, "请求体非法: "+err.Error())
		return
	}
	svcIn := report.UpdateTemplateInput{Name: in.Name, Content: in.Content}
	if in.Type != nil {
		t := model.ReportType(*in.Type)
		svcIn.Type = &t
	}
	if in.Format != nil {
		f := model.ReportFormat(*in.Format)
		svcIn.Format = &f
	}
	a, _ := middleware.FromGin(c)
	t, err := h.ReportTemplate.UpdateTemplate(c.Request.Context(), a, id, svcIn)
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toReportTemplateDTO(t)})
}

// HandleDeleteReportTemplate DELETE /api/v1/report-templates/:id
func (h *API) HandleDeleteReportTemplate(c *gin.Context) {
	id, ok := parseReportUintParam(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.ReportTemplate.DeleteTemplate(c.Request.Context(), a, id); err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// generateReportPayload 是 POST /reports/generate 入参。
type generateReportPayload struct {
	TemplateID uint   `json:"template_id"`
	BatchID    uint   `json:"batch_id" binding:"required"`
	NcrID      uint   `json:"ncr_id"`
	Format     string `json:"format"`
}

// HandleGenerateReport POST /api/v1/reports/generate
func (h *API) HandleGenerateReport(c *gin.Context) {
	var in generateReportPayload
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, service.CodeValidation, "请求体非法: "+err.Error())
		return
	}
	a, _ := middleware.FromGin(c)
	inst, err := h.ReportInstance.GenerateReport(c.Request.Context(), a, report.GenerateReportInput{
		TemplateID: in.TemplateID,
		BatchID:    in.BatchID,
		NcrID:      in.NcrID,
		Format:     model.ReportFormat(in.Format),
	})
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toReportInstanceDTO(inst)})
}

// HandleGetReportPreview GET /api/v1/reports/:id/preview（返 HTML 字符串）
//
// 注：06-01b 的 router.go 把 :id/preview 命名为 HandleGetReportPreview（不是 plan 草述的
// HandleGetReportInstance），因为「取实例」与「预览 HTML」是两个不同操作。本实装走预览路径。
func (h *API) HandleGetReportPreview(c *gin.Context) {
	id, ok := parseReportUintParam(c, "id")
	if !ok {
		return
	}
	html, err := h.ReportInstance.RenderInstanceHTMLForHandler(c.Request.Context(), id)
	if err != nil {
		writeReportError(c, err)
		return
	}
	// 返 HTML 字符串包在 Envelope 里（前端 iframe srcdoc 直接消费）
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{"html": html}})
}

// HandleExportPDF GET /api/v1/reports/:id/pdf（返 application/pdf blob）
func (h *API) HandleExportPDF(c *gin.Context) {
	id, ok := parseReportUintParam(c, "id")
	if !ok {
		return
	}
	pdfBytes, err := h.ReportInstance.RenderInstancePDFForHandler(c.Request.Context(), id)
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="report-`+strconv.FormatUint(uint64(id), 10)+`.pdf"`)
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

// HandleExportExcel GET /api/v1/reports/:id/excel（返 xlsx blob）
func (h *API) HandleExportExcel(c *gin.Context) {
	id, ok := parseReportUintParam(c, "id")
	if !ok {
		return
	}
	xlsxBytes, err := h.ReportInstance.RenderInstanceExcelForHandler(c.Request.Context(), id)
	if err != nil {
		writeReportError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="report-`+strconv.FormatUint(uint64(id), 10)+`.xlsx"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", xlsxBytes)
}

// parseReportUintParam 是 parseUintParam 的 report 专用别名（避免与 schedule.go 的同名
// helper 重复定义冲突 —— Go 不允许同包内同名 func）。
//
// 失败时写 code=10003 信封并返 false；调用方应即时 return。
func parseReportUintParam(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, name+" 非法")
		return 0, false
	}
	return uint(v), true
}
