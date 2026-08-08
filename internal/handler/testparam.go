// Package handler — testparam.go provides /test-params endpoints (Phase 3 INSP-01).
//
// Service is responsible for parameter uniqueness and validation; this layer
// only wires HTTP DTOs to the service and translates sentinels into envelope
// codes.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/testparam"
)

// testParamDTO is the JSON envelope shape for inspection parameters.
type testParamDTO struct {
	ID         uint     `json:"id"`
	ProductID  *uint    `json:"product_id"`
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	ParamType  string   `json:"param_type"`
	Unit       string   `json:"unit"`
	USL        *float64 `json:"usl"`
	LSL        *float64 `json:"lsl"`
	Options    string   `json:"options"`
	Required   bool     `json:"required"`
	SortOrder  int      `json:"sort_order"`
	ScopeBadge string   `json:"scope_badge"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
}

func toTestParamDTO(p *model.TestParam) testParamDTO {
	dto := testParamDTO{
		ID:         p.ID,
		ProductID:  p.ProductID,
		Code:       p.Code,
		Name:       p.Name,
		ParamType:  string(p.ParamType),
		Unit:       p.Unit,
		USL:        p.USL,
		LSL:        p.LSL,
		Options:    p.Options,
		Required:   p.Required,
		SortOrder:  p.SortOrder,
		ScopeBadge: "产品级",
		CreatedAt:  p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if p.ProductID == nil {
		dto.ScopeBadge = "全局"
	}
	return dto
}

type createTestParamRequest struct {
	ProductID *uint   `json:"product_id"`
	Code      string  `json:"code" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	ParamType string  `json:"param_type" binding:"required"`
	Unit      string  `json:"unit"`
	USL       *float64 `json:"usl"`
	LSL       *float64 `json:"lsl"`
	Options   string  `json:"options"`
	Required  bool    `json:"required"`
	SortOrder int     `json:"sort_order"`
}

type updateTestParamRequest struct {
	Name      *string  `json:"name"`
	Unit      *string  `json:"unit"`
	USL       *float64 `json:"usl"`
	LSL       *float64 `json:"lsl"`
	Options   *string  `json:"options"`
	Required  *bool    `json:"required"`
	SortOrder *int     `json:"sort_order"`
}

// HandleListTestParams GET /api/v1/test-params
//
// @Summary    列出检验项（双层合并：全局 + 产品级）
// @Tags       TestParams
// @Security   BearerAuth
// @Produce    json
// @Param      product_id query int false "产品 ID（0 = 全局）"
// @Param      scope      query string false "global | product | 空（合并）"
// @Success    200  {object} Envelope{data=object{items=[]testParamDTO,total=int}}
// @Router     /test-params [get]
func (h *API) HandleListTestParams(c *gin.Context) {
	productID, _ := strconv.ParseUint(c.Query("product_id"), 10, 64)
	scope := c.Query("scope")
	a, _ := middleware.FromGin(c)
	items, err := h.TestParam.ListMerged(c.Request.Context(), a, uint(productID), scope)
	if err != nil {
		writeTestParamError(c, err)
		return
	}
	dtos := make([]testParamDTO, len(items))
	for i := range items {
		dtos[i] = toTestParamDTO(&items[i])
	}
	OK(c, gin.H{"items": dtos, "total": len(dtos)})
}

// HandleGetTestParam GET /api/v1/test-params/:id
//
// @Summary    查看检验项
// @Tags       TestParams
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "检验项 ID"
// @Success    200 {object} Envelope{data=testParamDTO}
// @Router     /test-params/{id} [get]
func (h *API) HandleGetTestParam(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	p, err := h.TestParam.Get(c.Request.Context(), a, uint(id))
	if err != nil {
		writeTestParamError(c, err)
		return
	}
	OK(c, toTestParamDTO(p))
}

// HandleCreateTestParam POST /api/v1/test-params
//
// @Summary    新建检验项（admin）
// @Tags       TestParams
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body  createTestParamRequest true "检验项入参"
// @Success    200   {object} Envelope{data=testParamDTO}
// @Router     /test-params [post]
func (h *API) HandleCreateTestParam(c *gin.Context) {
	var req createTestParamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	in := testparam.CreateInput{
		ProductID: req.ProductID,
		Code:      req.Code,
		Name:      req.Name,
		ParamType: model.ParamType(req.ParamType),
		Unit:      req.Unit,
		USL:       req.USL,
		LSL:       req.LSL,
		Options:   req.Options,
		Required:  req.Required,
		SortOrder: req.SortOrder,
	}
	a, _ := middleware.FromGin(c)
	p, err := h.TestParam.Create(c.Request.Context(), a, in)
	if err != nil {
		writeTestParamError(c, err)
		return
	}
	OK(c, toTestParamDTO(p))
}

// HandleUpdateTestParam PUT /api/v1/test-params/:id
//
// @Summary    更新检验项（admin）
// @Tags       TestParams
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path  int                     true  "检验项 ID"
// @Param      body  body  updateTestParamRequest  true "修改入参"
// @Success    200   {object} Envelope{data=testParamDTO}
// @Router     /test-params/{id} [put]
func (h *API) HandleUpdateTestParam(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req updateTestParamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	p, err := h.TestParam.Update(c.Request.Context(), a, uint(id), testparam.UpdateInput{
		Name: req.Name, Unit: req.Unit, USL: req.USL, LSL: req.LSL,
		Options: req.Options, Required: req.Required, SortOrder: req.SortOrder,
	})
	if err != nil {
		writeTestParamError(c, err)
		return
	}
	OK(c, toTestParamDTO(p))
}

// HandleDeleteTestParam DELETE /api/v1/test-params/:id
//
// @Summary    删除检验项（admin）
// @Tags       TestParams
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "检验项 ID"
// @Success    200 {object} Envelope
// @Router     /test-params/{id} [delete]
func (h *API) HandleDeleteTestParam(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.TestParam.Delete(c.Request.Context(), a, uint(id)); err != nil {
		writeTestParamError(c, err)
		return
	}
	OK(c, nil)
}

func writeTestParamError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, testparam.ErrTestParamCodeConflict):
		Fail(c, service.CodeTestParamCodeConflict, err.Error())
	case errors.Is(err, testparam.ErrTestParamNotFound):
		HTTPError(c, http.StatusNotFound, "检验项不存在")
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}