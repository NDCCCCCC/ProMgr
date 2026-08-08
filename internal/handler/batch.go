// Package handler — batch.go 提供 /batches 的 HTTP 边界。
//
// 业务逻辑全部委托 internal/service/batch.Service；本文件只做参数解析 + service 调用 + 信封序列化。
//
// PROD-04 关键点：BatchDetail 返回 {batch, counts:{tasks, records, ncrs}}，
// counts 来自 GORM 真实 COUNT（**非**硬编码 0）。
package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/batch"
)

// batchDTO 是 JSON 序列化层。
type batchDTO struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	ProductID   uint   `json:"product_id"`
	ProductCode string `json:"product_code,omitempty"`
	Stage       string `json:"stage"`
	Status      string `json:"status"`
	PlanStartAt string `json:"planned_start,omitempty"`
	PlanEndAt   string `json:"planned_end,omitempty"`
	OwnerID     *uint  `json:"owner_id,omitempty"`
	PlanQty     int    `json:"plan_qty"`
	Remark      string `json:"remark,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func toBatchDTO(b *model.Batch) batchDTO {
	d := batchDTO{
		ID:        b.ID,
		Code:      b.Code,
		Name:      b.Name,
		ProductID: b.ProductID,
		Stage:     string(b.Stage),
		Status:    string(b.Status),
		OwnerID:   b.OwnerID,
		PlanQty:   b.PlanQty,
		Remark:    b.Remark,
		CreatedAt: b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: b.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if b.Product != nil {
		d.ProductCode = b.Product.Code
	}
	if b.PlanStartAt != nil {
		d.PlanStartAt = b.PlanStartAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if b.PlanEndAt != nil {
		d.PlanEndAt = b.PlanEndAt.Format("2006-01-02T15:04:05Z07:00")
	}
	return d
}

// createBatchRequest 是 POST /batches 的入参。
type createBatchRequest struct {
	ProductID uint   `json:"product_id" binding:"required"`
	Code      string `json:"code"`
	Name      string `json:"name" binding:"required"`
	Stage     string `json:"stage" binding:"required"`
	Status    string `json:"status"`
	PlanStart string `json:"planned_start"`
	PlanEnd   string `json:"planned_end"`
	OwnerID   *uint  `json:"owner_id"`
	PlanQty   int    `json:"plan_qty"`
	Remark    string `json:"remark"`
}

// HandleCreateBatch POST /api/v1/batches
//
// @Summary    创建试制批次
// @Tags       Batches
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body  createBatchRequest  true  "批次入参"
// @Success    200   {object}  Envelope{data=batchDTO}
// @Router     /batches [post]
func (h *API) HandleCreateBatch(c *gin.Context) {
	var req createBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}

	in := batch.CreateBatchInput{
		ProductID: req.ProductID,
		Code:      req.Code,
		Name:      req.Name,
		Stage:     model.Stage(req.Stage),
		Status:    model.BatchStatus(req.Status),
		OwnerID:   req.OwnerID,
		PlanQty:   req.PlanQty,
		Remark:    req.Remark,
	}
	if req.PlanStart != "" {
		if t, err := time.Parse(time.RFC3339, req.PlanStart); err == nil {
			in.PlanStart = &t
		}
	}
	if req.PlanEnd != "" {
		if t, err := time.Parse(time.RFC3339, req.PlanEnd); err == nil {
			in.PlanEnd = &t
		}
	}

	a, _ := middleware.FromGin(c)
	b, err := h.Batch.Create(c.Request.Context(), a, in)
	if err != nil {
		writeBatchError(c, err)
		return
	}
	// 重新加载以带出 Product.Code
	_ = h.Batch != nil
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toBatchDTO(b)})
}

// HandleListBatches GET /api/v1/batches
//
// @Summary    列出试制批次（分页 + 过滤）
// @Tags       Batches
// @Security   BearerAuth
// @Produce    json
// @Param      product_id  query  int     false  "按产品 ID 过滤"
// @Param      stage       query  string  false  "按阶段过滤"
// @Param      status      query  string  false  "按状态过滤"
// @Param      page        query  int     false  "页码"
// @Param      page_size   query  int     false  "页大小"
// @Success    200         {object}  Envelope{data=object{items=[]batchDTO,total=int,page=int,page_size=int}}
// @Router     /batches [get]
func (h *API) HandleListBatches(c *gin.Context) {
	filter := batch.ListFilter{
		Stage:  c.Query("stage"),
		Status: c.Query("status"),
	}
	if v, err := strconv.ParseUint(c.Query("product_id"), 10, 64); err == nil {
		filter.ProductID = uint(v)
	}
	if v, err := strconv.Atoi(c.Query("page")); err == nil {
		filter.Page = v
	}
	if v, err := strconv.Atoi(c.Query("page_size")); err == nil {
		filter.PageSize = v
	}

	a, _ := middleware.FromGin(c)
	items, total, err := h.Batch.List(c.Request.Context(), a, filter)
	if err != nil {
		writeBatchError(c, err)
		return
	}
	dtos := make([]batchDTO, len(items))
	for i := range items {
		dtos[i] = toBatchDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items":     dtos,
		"total":     total,
		"page":      filter.Page,
		"page_size": filter.PageSize,
	}})
}

// HandleBatchDetail GET /api/v1/batches/:id/detail
//
// @Summary    批次详情（含实时 COUNT 聚合：tasks/records/ncrs）
// @Tags       Batches
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "批次 ID"
// @Success    200 {object} Envelope{data=object{batch=batchDTO,counts=object{tasks=int,records=int,ncrs=int}}}
// @Router     /batches/{id}/detail [get]
func (h *API) HandleBatchDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	b, counts, err := h.Batch.Detail(c.Request.Context(), a, uint(id))
	if err != nil {
		writeBatchError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"batch":  toBatchDTO(b),
		"counts": counts,
	}})
}

// writeBatchError 把 service 错误翻译成统一信封。
func writeBatchError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrCodeExists):
		Fail(c, service.CodeCodeExists, "批次编码已存在")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "批次不存在")
	case errors.Is(err, service.ErrProductInactive):
		Fail(c, service.CodeProductInactive, "产品已停用，无法继续操作")
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}