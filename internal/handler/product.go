// Package handler — product.go 提供 /products 的 HTTP 边界。
//
// 业务逻辑全部委托 internal/service/product.Service；本文件只做参数解析 + service 调用 + 信封序列化。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/product"
)

// productDTO 是 JSON 序列化层（去 GORM 内部字段）。
type productDTO struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func toProductDTO(p *model.Product) productDTO {
	return productDTO{
		ID:          p.ID,
		Code:        p.Code,
		Name:        p.Name,
		Category:    p.Category,
		Description: p.Description,
		Status:      string(p.Status),
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// createProductRequest 是 POST /products 的入参。
type createProductRequest struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

// HandleCreateProduct POST /api/v1/products
//
// @Summary    创建产品型号
// @Tags       Products
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body      createProductRequest  true  "产品入参"
// @Success    200   {object}  Envelope{data=productDTO}
// @Failure    200   {object}  APIError  "业务错误（code 非 0，例如 FORBIDDEN/CODE_EXISTS）"
// @Router     /products [post]
func (h *API) HandleCreateProduct(c *gin.Context) {
	var req createProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}

	a, _ := middleware.FromGin(c)
	p, err := h.Product.Create(c.Request.Context(), a, product.CreateProductInput{
		Code:        req.Code,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
	})
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toProductDTO(p)})
}

// HandleListProducts GET /api/v1/products
//
// @Summary    列出产品型号（分页 + 过滤）
// @Tags       Products
// @Security   BearerAuth
// @Produce    json
// @Param      status    query     string  false  "active|inactive"
// @Param      category  query     string  false  "类别"
// @Param      page      query     int     false  "页码（默认 1）"
// @Param      page_size query     int     false  "页大小（默认 20，最大 100）"
// @Success    200       {object}  Envelope{data=object{items=[]productDTO,total=int,page=int,page_size=int}}
// @Router     /products [get]
func (h *API) HandleListProducts(c *gin.Context) {
	filter := product.ListFilter{
		Status:   c.Query("status"),
		Category: c.Query("category"),
	}
	if v, err := strconv.Atoi(c.Query("page")); err == nil {
		filter.Page = v
	}
	if v, err := strconv.Atoi(c.Query("page_size")); err == nil {
		filter.PageSize = v
	}

	a, _ := middleware.FromGin(c)
	items, total, err := h.Product.List(c.Request.Context(), a, filter)
	if err != nil {
		writeProductError(c, err)
		return
	}
	dtos := make([]productDTO, len(items))
	for i := range items {
		dtos[i] = toProductDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items":     dtos,
		"total":     total,
		"page":      filter.Page,
		"page_size": filter.PageSize,
	}})
}

// HandleGetProduct GET /api/v1/products/:id
//
// @Summary    获取产品型号详情
// @Tags       Products
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "产品 ID"
// @Success    200 {object} Envelope{data=productDTO}
// @Failure    200 {object} APIError  "业务错误（FORBIDDEN/VALIDATION 等）"
// @Router     /products/{id} [get]
func (h *API) HandleGetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	p, err := h.Product.Get(c.Request.Context(), a, uint(id))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toProductDTO(p)})
}

// updateProductRequest 是 PUT /products/:id 的入参。
type updateProductRequest struct {
	Name        *string `json:"name"`
	Category    *string `json:"category"`
	Description *string `json:"description"`
}

// HandleUpdateProduct PUT /api/v1/products/:id
//
// @Summary    修改产品型号
// @Tags       Products
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path      int                     true  "产品 ID"
// @Param      body  body      updateProductRequest    true  "修改入参"
// @Success    200   {object}  Envelope{data=productDTO}
// @Router     /products/{id} [put]
func (h *API) HandleUpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req updateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}

	a, _ := middleware.FromGin(c)
	p, err := h.Product.Update(c.Request.Context(), a, uint(id), product.UpdateProductInput{
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
	})
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toProductDTO(p)})
}

// HandleDeactivateProduct POST /api/v1/products/:id/deactivate
//
// @Summary    停用产品型号
// @Tags       Products
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "产品 ID"
// @Success    200 {object} Envelope{data=productDTO}
// @Router     /products/{id}/deactivate [post]
func (h *API) HandleDeactivateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	p, err := h.Product.Deactivate(c.Request.Context(), a, uint(id))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toProductDTO(p)})
}

// HandleActivateProduct POST /api/v1/products/:id/activate
//
// @Summary    重新启用产品型号
// @Tags       Products
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "产品 ID"
// @Success    200 {object} Envelope{data=productDTO}
// @Router     /products/{id}/activate [post]
func (h *API) HandleActivateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	p, err := h.Product.Activate(c.Request.Context(), a, uint(id))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toProductDTO(p)})
}

// writeProductError 把 service 错误翻译成统一信封。
func writeProductError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrCodeExists):
		Fail(c, service.CodeCodeExists, "产品编码已存在")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "产品不存在")
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}