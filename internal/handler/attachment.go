// Package handler — attachment.go 提供 /attachments 的 HTTP 边界（Phase 4 04-03，ATT-01/02/03）。
//
// 业务逻辑全部委托 internal/service/attachment.Service；本文件只做参数解析 + service 调用 + 信封序列化。
// multipart 上传参考 c.Request.FormFile 模式；错误经 writeAttachmentError 映射哨兵到 HTTP 形状 / 业务码。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/attachment"
)

// attachmentDTO 是附件的 JSON 序列化层（去 GORM 内部字段）。
type attachmentDTO struct {
	ID          uint    `json:"id"`
	BizType     string  `json:"biz_type"`
	BizID       uint    `json:"biz_id"`
	State       string  `json:"state"`
	FileName    string  `json:"file_name"`
	StoredPath  string  `json:"stored_path"`
	InlineURL   string  `json:"inline_url"`
	ContentType string  `json:"content_type"`
	SizeBytes   int64   `json:"size_bytes"`
	TempUntil   *string `json:"temp_until,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

func toAttachmentDTO(att *model.Attachment, inlineURL string) attachmentDTO {
	dto := attachmentDTO{
		ID:          att.ID,
		BizType:     string(att.BizType),
		BizID:       att.BizID,
		State:       att.State,
		FileName:    att.FileName,
		StoredPath:  att.StoredPath,
		InlineURL:   inlineURL,
		ContentType: att.ContentType,
		SizeBytes:   att.SizeBytes,
		CreatedAt:   att.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if att.TempUntil != nil {
		s := att.TempUntil.Format("2006-01-02T15:04:05Z07:00")
		dto.TempUntil = &s
	}
	return dto
}

// confirmAttachmentsRequest 是 POST /attachments/confirm 的入参。
type confirmAttachmentsRequest struct {
	AttachmentIDs []uint `json:"attachment_ids" binding:"required"`
	BizType       string `json:"biz_type" binding:"required"`
	BizID         uint   `json:"biz_id" binding:"required"`
}

// HandleUploadAttachment POST /api/v1/attachments （multipart 单文件）
//
// @Summary    上传附件（multipart，state=temp）
// @Tags       Attachments
// @Security   BearerAuth
// @Accept     multipart/form-data
// @Produce    json
// @Param      file  formData  file  true  "附件文件（≤20MiB，pdf/image/xlsx/csv 白名单）"
// @Success    200   {object}  Envelope{data=attachmentDTO}
// @Failure    200   {object}  APIError  "ATTACHMENT_TOO_LARGE 10040 / ATTACHMENT_MIME 10041"
// @Router     /attachments [post]
func (h *API) HandleUploadAttachment(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		Fail(c, service.CodeValidation, "请选择文件")
		return
	}
	defer file.Close()

	a, _ := middleware.FromGin(c)
	att, err := h.Attachment.Upload(c.Request.Context(), a, attachment.UploadInput{
		FileName:    header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		SizeBytes:   header.Size,
		Reader:      file,
	})
	if err != nil {
		writeAttachmentError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toAttachmentDTO(att, h.Attachment.ResolveInlineURL(att))})
}

// HandleGetAttachment GET /api/v1/attachments/:id
//
// @Summary    查看附件元信息
// @Tags       Attachments
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "附件 ID"
// @Success    200 {object} Envelope{data=attachmentDTO}
// @Router     /attachments/{id} [get]
func (h *API) HandleGetAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	att, err := h.Attachment.GetByID(c.Request.Context(), a, uint(id))
	if err != nil {
		writeAttachmentError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toAttachmentDTO(att, h.Attachment.ResolveInlineURL(att))})
}

// HandleDeleteAttachment DELETE /api/v1/attachments/:id（owner-only，admin 不豁免）
//
// @Summary    删除附件（owner-only）
// @Tags       Attachments
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "附件 ID"
// @Success    200 {object} Envelope
// @Router     /attachments/{id} [delete]
func (h *API) HandleDeleteAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Attachment.Delete(c.Request.Context(), a, uint(id)); err != nil {
		writeAttachmentError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// HandleConfirmAttachments POST /api/v1/attachments/confirm（temp→confirmed，ownership 硬条件）
//
// @Summary    确认附件（绑定业务主单，temp→confirmed）
// @Tags       Attachments
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body  confirmAttachmentsRequest  true  "确认入参"
// @Success    200   {object}  Envelope
// @Router     /attachments/confirm [post]
func (h *API) HandleConfirmAttachments(c *gin.Context) {
	var req confirmAttachmentsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Attachment.ConfirmBatchTx(c.Request.Context(), nil, a, model.BizType(req.BizType), req.BizID, req.AttachmentIDs); err != nil {
		writeAttachmentError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "已确认 " + strconv.Itoa(len(req.AttachmentIDs)) + " 个附件"})
}

// HandleRunGC POST /api/v1/attachments/gc（admin only，PermAttachmentGC）
//
// @Summary    触发附件 GC（清理过期临时态，admin）
// @Tags       Attachments
// @Security   BearerAuth
// @Produce    json
// @Success    200 {object} Envelope{data=object{deleted=int,freed_bytes=int}}
// @Router     /attachments/gc [post]
func (h *API) HandleRunGC(c *gin.Context) {
	a, _ := middleware.FromGin(c)
	deleted, freed, err := h.Attachment.RunGC(c.Request.Context(), a)
	if err != nil {
		writeAttachmentError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"deleted":     deleted,
		"freed_bytes": freed,
	}})
}

// HandleListMaterialAttachments GET /api/v1/materials/:id/attachments（confirmed 列表，biz_type 硬编码 material）
//
// @Summary    列出物料的已确认附件
// @Tags       Attachments
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "物料 ID"
// @Success    200 {object} Envelope{data=object{items=[]attachmentDTO,total=int}}
// @Router     /materials/{id}/attachments [get]
func (h *API) HandleListMaterialAttachments(c *gin.Context) {
	bizID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	rows, err := h.Attachment.ListByBiz(c.Request.Context(), a, model.BizTypeMaterial, uint(bizID))
	if err != nil {
		writeAttachmentError(c, err)
		return
	}
	dtos := make([]attachmentDTO, len(rows))
	for i := range rows {
		dtos[i] = toAttachmentDTO(&rows[i], h.Attachment.ResolveInlineURL(&rows[i]))
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos,
		"total": len(dtos),
	}})
}

// writeAttachmentError 把 attachment service 错误翻译成统一信封（D-16 业务错误 HTTP 200 + code≠0）。
func writeAttachmentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "附件不存在")
	case errors.Is(err, service.ErrAttachmentTooLarge):
		Fail(c, service.CodeAttachmentTooLarge, err.Error())
	case errors.Is(err, service.ErrAttachmentMime):
		Fail(c, service.CodeAttachmentMime, err.Error())
	case errors.Is(err, service.ErrAttachmentTemp):
		Fail(c, service.CodeAttachmentTemp, err.Error())
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}
