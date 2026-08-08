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

// —— 04-02 物料关系（供应商 / 替代料 / 图谱）handler ——
// 业务委托 material.Service 的 ListSuppliers/UpdateSupplier/ListAlts/AddAlt/DeleteAlt/AggregateGraph；
// 04-01 的 5 个 Handle* 与 writeMaterialError 不动（D-27 append-only）。

// supplierDTO 是物料供应商关系的 JSON 序列化层（含关联 Supplier 聚合字段）。
type supplierDTO struct {
	ID            uint     `json:"id"`
	MaterialID    uint     `json:"material_id"`
	SupplierID    uint     `json:"supplier_id"`
	SupplierCode  string   `json:"supplier_code"`
	SupplierName  string   `json:"supplier_name"`
	IsSupplierAVL bool     `json:"is_supplier_avl"`
	SupplierPN    string   `json:"supplier_pn"`
	LeadTime      int      `json:"lead_time"`
	MOQ           int      `json:"moq"`
	Price         *float64 `json:"price,omitempty"`
	IsPrimary     bool     `json:"is_primary"`
}

func toSupplierDTO(ms *model.MaterialSupplier) supplierDTO {
	dto := supplierDTO{
		ID:         ms.ID,
		MaterialID: ms.MaterialID,
		SupplierID: ms.SupplierID,
		SupplierPN: ms.SupplierPN,
		LeadTime:   ms.LeadTime,
		MOQ:        ms.MOQ,
		Price:      ms.Price,
		IsPrimary:  ms.IsPrimary,
	}
	if ms.Supplier != nil {
		dto.SupplierCode = ms.Supplier.Code
		dto.SupplierName = ms.Supplier.Name
		dto.IsSupplierAVL = ms.Supplier.IsAVL
	}
	return dto
}

// altDTO 是替代料关系的 JSON 序列化层。
type altDTO struct {
	ID           uint   `json:"id"`
	SrcID        uint   `json:"src_id"`
	DstID        uint   `json:"dst_id"`
	DstCode      string `json:"dst_code"`
	DstName      string `json:"dst_name"`
	DstLifecycle string `json:"dst_lifecycle"`
	AltType      string `json:"alt_type"`
	Condition    string `json:"condition,omitempty"`
	Verified     bool   `json:"verified"`
}

func toAltDTO(alt *model.MaterialAlt) altDTO {
	dto := altDTO{
		ID:        alt.ID,
		SrcID:     alt.MaterialID,
		DstID:     alt.AltMaterialID,
		AltType:   string(alt.AltType),
		Condition: alt.Condition,
		Verified:  alt.Verified,
	}
	if alt.AltMaterial != nil {
		dto.DstCode = alt.AltMaterial.Code
		dto.DstName = alt.AltMaterial.Name
		dto.DstLifecycle = string(alt.AltMaterial.Lifecycle)
	}
	return dto
}

// graphNodeDTO / graphEdgeDTO 是图谱聚合结果的 JSON 序列化层。
type graphNodeDTO struct {
	ID        uint   `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Lifecycle string `json:"lifecycle,omitempty"`
	IsAVL     bool   `json:"is_avl"`
	IsCenter  bool   `json:"is_center"`
	NodeType  string `json:"node_type"`
}

type graphEdgeDTO struct {
	Source uint   `json:"source"`
	Target uint   `json:"target"`
	Type   string `json:"type"`
	Label  string `json:"label,omitempty"`
}

// updateMaterialSupplierRequest 是 PUT /materials/:id/suppliers/:sid 的入参（全指针 partial update）。
type updateMaterialSupplierRequest struct {
	SupplierPN *string  `json:"supplier_pn"`
	LeadTime   *int     `json:"lead_time"`
	MOQ        *int     `json:"moq"`
	Price      *float64 `json:"price"`
	IsPrimary  *bool    `json:"is_primary"`
}

// addMaterialAltRequest 是 POST /materials/:id/alts 的入参。
type addMaterialAltRequest struct {
	AltMaterialID uint   `json:"alt_material_id" binding:"required"`
	AltType       string `json:"alt_type" binding:"required"`
	Condition     string `json:"condition"`
}

// validAltTypes 是 alt_type 白名单。
var validAltTypes = map[string]bool{
	string(model.AltTypeFull):      true,
	string(model.AltTypeCondition): true,
	string(model.AltTypeOneWay):    true,
}

// HandleListMaterialSuppliers GET /api/v1/materials/:id/suppliers
//
// @Summary    列出物料供应商
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "物料 ID"
// @Success    200 {object} Envelope{data=object{items=[]supplierDTO,total=int}}
// @Router     /materials/{id}/suppliers [get]
func (h *API) HandleListMaterialSuppliers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	rows, err := h.Material.ListSuppliers(c.Request.Context(), a, uint(id))
	if err != nil {
		writeMaterialRelationError(c, err)
		return
	}
	dtos := make([]supplierDTO, len(rows))
	for i := range rows {
		dtos[i] = toSupplierDTO(&rows[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos,
		"total": len(dtos),
	}})
}

// HandleUpdateMaterialSupplier PUT /api/v1/materials/:id/suppliers/:sid
//
// @Summary    修改物料供应商（is_primary 切换在 tx 内保单主供不变量）
// @Tags       Materials
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path  int                           true  "物料 ID"
// @Param      sid   path  int                           true  "供应商 ID"
// @Param      body  body  updateMaterialSupplierRequest true  "修改入参"
// @Success    200   {object} Envelope{data=supplierDTO}
// @Router     /materials/{id}/suppliers/{sid} [put]
func (h *API) HandleUpdateMaterialSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	sid, err := strconv.ParseUint(c.Param("sid"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "sid 非法")
		return
	}
	var req updateMaterialSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	ms, err := h.Material.UpdateSupplier(c.Request.Context(), a, uint(id), uint(sid), material.UpdateSupplierInput{
		SupplierPN: req.SupplierPN,
		LeadTime:   req.LeadTime,
		MOQ:        req.MOQ,
		Price:      req.Price,
		IsPrimary:  req.IsPrimary,
	})
	if err != nil {
		writeMaterialRelationError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toSupplierDTO(ms)})
}

// HandleListMaterialAlts GET /api/v1/materials/:id/alts
//
// @Summary    列出物料替代料（downstream 正向 + upstream 反向，D-08 同显）
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "物料 ID"
// @Success    200 {object} Envelope{data=object{downstream=[]altDTO,upstream=[]materialDTO}}
// @Router     /materials/{id}/alts [get]
func (h *API) HandleListMaterialAlts(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	downstream, upstream, err := h.Material.ListAlts(c.Request.Context(), a, uint(id))
	if err != nil {
		writeMaterialRelationError(c, err)
		return
	}
	downDTOs := make([]altDTO, len(downstream))
	for i := range downstream {
		downDTOs[i] = toAltDTO(&downstream[i])
	}
	upDTOs := make([]materialDTO, len(upstream))
	for i := range upstream {
		upDTOs[i] = toMaterialDTO(&upstream[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"downstream": downDTOs,
		"upstream":   upDTOs,
	}})
}

// HandleAddMaterialAlt POST /api/v1/materials/:id/alts
//
// @Summary    新增替代料关系（BFS 环检测拒收 ErrAltCycle）
// @Tags       Materials
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path  int                  true  "源物料 ID"
// @Param      body  body  addMaterialAltRequest true  "替代入参"
// @Success    200   {object} Envelope{data=altDTO}
// @Failure    200   {object} APIError "ALT_CYCLE 10032 / VALIDATION 10003"
// @Router     /materials/{id}/alts [post]
func (h *API) HandleAddMaterialAlt(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req addMaterialAltRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	if !validAltTypes[req.AltType] {
		FailWithData(c, service.CodeValidation, "alt_type 必须是 full/condition/one_way", gin.H{"alt_type": req.AltType})
		return
	}
	a, _ := middleware.FromGin(c)
	alt, err := h.Material.AddAlt(c.Request.Context(), a, uint(id), req.AltMaterialID, model.AltType(req.AltType), req.Condition)
	if err != nil {
		writeMaterialRelationError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toAltDTO(alt)})
}

// HandleDeleteMaterialAlt DELETE /api/v1/alts/:id
//
// @Summary    删除替代料关系（admin only）
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "替代关系 ID"
// @Success    200 {object} Envelope
// @Router     /alts/{id} [delete]
func (h *API) HandleDeleteMaterialAlt(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Material.DeleteAlt(c.Request.Context(), a, uint(id)); err != nil {
		writeMaterialRelationError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// HandleMaterialGraph GET /api/v1/materials/:id/graph?depth=2
//
// @Summary    物料关系图谱（服务端 BFS 聚合 {nodes,edges}，节点硬上限 50）
// @Tags       Materials
// @Security   BearerAuth
// @Produce    json
// @Param      id    path  int  false  "物料 ID"
// @Param      depth query int  false  "展开深度（默认 2，max 3）"
// @Success    200 {object} Envelope{data=object{nodes=[]graphNodeDTO,edges=[]graphEdgeDTO}}
// @Failure    200 {object} APIError "GRAPH_TOO_LARGE 10033"
// @Router     /materials/{id}/graph [get]
func (h *API) HandleMaterialGraph(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	depth := 2 // 默认
	if d := c.Query("depth"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			depth = parsed
		}
	}
	a, _ := middleware.FromGin(c)
	nodes, edges, err := h.Material.AggregateGraph(c.Request.Context(), a, uint(id), uint(depth))
	if err != nil {
		writeMaterialRelationError(c, err)
		return
	}
	nodeDTOs := make([]graphNodeDTO, len(nodes))
	for i := range nodes {
		nodeDTOs[i] = graphNodeDTO{
			ID: nodes[i].ID, Code: nodes[i].Code, Name: nodes[i].Name,
			Lifecycle: nodes[i].Lifecycle, IsAVL: nodes[i].IsAVL,
			IsCenter: nodes[i].IsCenter, NodeType: nodes[i].NodeType,
		}
	}
	edgeDTOs := make([]graphEdgeDTO, len(edges))
	for i := range edges {
		edgeDTOs[i] = graphEdgeDTO{
			Source: edges[i].Source, Target: edges[i].Target,
			Type: edges[i].Type, Label: edges[i].Label,
		}
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"nodes": nodeDTOs,
		"edges": edgeDTOs,
	}})
}

// writeMaterialRelationError 把 supplier/alt/graph service 错误翻译成统一信封。
//
// ErrAltCycle/ErrGraphTooLarge 走 D-16 业务错误信封（HTTP 200 + code≠0）；
// 权限/NotFound 走真 HTTP 状态码（与 04-01 writeMaterialError 一致）。
func writeMaterialRelationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "资源不存在")
	case errors.Is(err, material.ErrAltCycle):
		Fail(c, service.CodeAltCycle, err.Error())
	case errors.Is(err, material.ErrGraphTooLarge):
		Fail(c, service.CodeGraphTooLarge, err.Error())
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	case errors.Is(err, service.ErrConflict):
		Fail(c, service.CodeConflict, "替代关系已存在")
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}
