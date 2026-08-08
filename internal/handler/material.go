// Package handler — material.go 提供 /materials 的 HTTP 边界（Phase 4 MAT-01/04/05）。
//
// 业务逻辑全部委托 internal/service/material.Service；本文件只做参数解析 + service 调用 + 信封序列化。
// DSL 表达式由 handler 透传 expr 字符串给 service.ListWithDSL，service 层编译并翻译为参数化 GORM WHERE。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/material"
)

// materialDTO 是 JSON 序列化层（去 GORM 内部字段）。
type materialDTO struct {
	ID           uint   `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	Spec         string `json:"spec"`
	Unit         string `json:"unit"`
	Manufacturer string `json:"manufacturer"`
	Lifecycle    string `json:"lifecycle"`
	LtbDeadline  string `json:"ltb_deadline,omitempty"`
	EolDate      string `json:"eol_date,omitempty"`
	RohsCompliant bool  `json:"rohs_compliant"`
	Remark       string `json:"remark,omitempty"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func toMaterialDTO(m *model.Material) materialDTO {
	dto := materialDTO{
		ID:            m.ID,
		Code:          m.Code,
		Name:          m.Name,
		Category:      m.Category,
		Spec:          m.Spec,
		Unit:          m.Unit,
		Manufacturer:  m.Manufacturer,
		Lifecycle:     string(m.Lifecycle),
		RohsCompliant: m.RohsCompliant,
		Remark:        m.Remark,
		CreatedAt:     m.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     m.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if m.LtbDeadline != nil {
		dto.LtbDeadline = m.LtbDeadline.Format("2006-01-02T15:04:05Z07:00")
	}
	if m.EolDate != nil {
		dto.EolDate = m.EolDate.Format("2006-01-02T15:04:05Z07:00")
	}
	return dto
}

// createMaterialRequest 是 POST /materials 的入参。
type createMaterialRequest struct {
	Code          string `json:"code" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Category      string `json:"category"`
	Spec          string `json:"spec"`
	Unit          string `json:"unit"`
	Manufacturer  string `json:"manufacturer"`
	Lifecycle     string `json:"lifecycle"`
	RohsCompliant *bool  `json:"rohs_compliant"`
	Remark        string `json:"remark"`
}

// updateMaterialRequest 是 PUT /materials/:id 的入参。指针字段做 partial update。
type updateMaterialRequest struct {
	Name          *string `json:"name"`
	Category      *string `json:"category"`
	Spec          *string `json:"spec"`
	Unit          *string `json:"unit"`
	Manufacturer  *string `json:"manufacturer"`
	Lifecycle     *string `json:"lifecycle"`
	RohsCompliant *bool   `json:"rohs_compliant"`
	Remark        *string `json:"remark"`
}

// HandleListMaterials GET /api/v1/materials
//
// @Summary    列出物料（DSL 表达式筛选 + 分页）
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      expr       query     string  false  "DSL 表达式，如 lifecycle=ltb"
// @Param      page       query     int     false  "页码（默认 1）"
// @Param      page_size  query     int     false  "页大小（默认 50，最大 200）"
// @Success    200        {object}  Envelope{data=object{items=[]materialDTO,total=int,page=int,page_size=int}}
// @Failure    200        {object}  APIError  "DSL 语法错误 code=10030"
// @Router     /materials [get]
func (h *API) HandleListMaterials(c *gin.Context) {
	expr := c.Query("expr")
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))

	a, _ := middleware.FromGin(c)
	items, total, err := h.Material.ListWithDSL(c.Request.Context(), a, expr, page, pageSize)
	if err != nil {
		writeMaterialError(c, err)
		return
	}
	dtos := make([]materialDTO, len(items))
	for i := range items {
		dtos[i] = toMaterialDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items":     dtos,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}})
}

// HandleGetMaterial GET /api/v1/materials/:id
//
// @Summary    查看物料详情
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "物料 ID"
// @Success    200 {object} Envelope{data=materialDTO}
// @Router     /materials/{id} [get]
func (h *API) HandleGetMaterial(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	m, err := h.Material.Get(c.Request.Context(), a, uint(id))
	if err != nil {
		writeMaterialError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toMaterialDTO(m)})
}

// HandleCreateMaterial POST /api/v1/materials
//
// @Summary    创建物料
// @Tags       Materials
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body      createMaterialRequest  true  "物料入参"
// @Success    200   {object}  Envelope{data=materialDTO}
// @Failure    200   {object}  APIError  "FORBIDDEN/CODE_EXISTS/VALIDATION"
// @Router     /materials [post]
func (h *API) HandleCreateMaterial(c *gin.Context) {
	var req createMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	in := material.CreateMaterialInput{
		Code:         req.Code,
		Name:         req.Name,
		Category:     req.Category,
		Spec:         req.Spec,
		Unit:         req.Unit,
		Manufacturer: req.Manufacturer,
	}
	if req.Lifecycle != "" {
		in.Lifecycle = model.Lifecycle(req.Lifecycle)
	}
	if req.RohsCompliant != nil {
		in.RohsCompliant = *req.RohsCompliant
	}
	a, _ := middleware.FromGin(c)
	m, err := h.Material.Create(c.Request.Context(), a, in)
	if err != nil {
		writeMaterialError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toMaterialDTO(m)})
}

// HandleUpdateMaterial PUT /api/v1/materials/:id
//
// @Summary    修改物料
// @Tags       Materials
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path      int                   true  "物料 ID"
// @Param      body  body      updateMaterialRequest true  "修改入参"
// @Success    200   {object}  Envelope{data=materialDTO}
// @Router     /materials/{id} [put]
func (h *API) HandleUpdateMaterial(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req updateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	in := material.UpdateMaterialInput{
		Name:          req.Name,
		Category:      req.Category,
		Spec:          req.Spec,
		Unit:          req.Unit,
		Manufacturer:  req.Manufacturer,
		RohsCompliant: req.RohsCompliant,
		Remark:        req.Remark,
	}
	if req.Lifecycle != nil {
		lc := model.Lifecycle(*req.Lifecycle)
		in.Lifecycle = &lc
	}
	a, _ := middleware.FromGin(c)
	m, err := h.Material.Update(c.Request.Context(), a, uint(id), in)
	if err != nil {
		writeMaterialError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toMaterialDTO(m)})
}

// HandleDeleteMaterial DELETE /api/v1/materials/:id
//
// @Summary    删除物料（admin）
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "物料 ID"
// @Success    200 {object} Envelope
// @Router     /materials/{id} [delete]
func (h *API) HandleDeleteMaterial(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Material.Delete(c.Request.Context(), a, uint(id)); err != nil {
		writeMaterialError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// writeMaterialError 把 service 错误翻译成统一信封（D-16 业务错误 HTTP 200 + code≠0）。
func writeMaterialError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrCodeExists):
		Fail(c, service.CodeCodeExists, "物料编码已存在")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "物料不存在")
	case errors.Is(err, service.ErrDSLInvalid):
		// DSL 错误：业务码 10030 + 可读文案（含行号 + top-3 建议透传给前端）
		Fail(c, service.CodeDSLInvalid, err.Error())
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}
