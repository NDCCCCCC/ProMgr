// Package handler — ncr.go 提供 NCR/8D 的 HTTP 边界（Phase 5 NCR-01..14）。
//
// 业务逻辑全部委托 internal/service/ncr.Service；本文件只做参数解析 + service 调用 + 信封序列化。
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
	"github.com/CPIC/promgr/internal/service/ncr"
)

// ncrDTO is the JSON shape returned to clients.
type ncrDTO struct {
	ID                   uint                 `json:"id"`
	Code                 string               `json:"code"`
	Title                string               `json:"title"`
	Description          string               `json:"description"`
	Status               string               `json:"status"`
	Severity                 string               `json:"severity"`
	Disposition          string               `json:"disposition"`
	BatchID              *uint                `json:"batch_id"`
	TaskID               *uint                `json:"task_id"`
	RecordID             *uint                `json:"record_id"`
	DefectCode           string               `json:"defect_code"`
	OwnerID              *uint                `json:"owner_id"`
	ReportedByID         *uint                `json:"reported_by_id"`
	DueAt                string               `json:"due_at,omitempty"`
	ClosedAt             string               `json:"closed_at,omitempty"`
	VerificationRecordID *uint                `json:"verification_record_id"`
	SignedByID           *uint                `json:"signed_by_id"`
	SignedAt             string               `json:"signed_at,omitempty"`
	CreatedAt            string               `json:"created_at"`
	UpdatedAt            string               `json:"updated_at"`
}

func toNcrDTO(n *model.Ncr) ncrDTO {
	dto := ncrDTO{
		ID:                   n.ID,
		Code:                 n.Code,
		Title:                n.Title,
		Description:          n.Description,
		Status:               string(n.Status),
		Severity:             string(n.Severity),
		Disposition:          string(n.Disposition),
		BatchID:              n.BatchID,
		TaskID:               n.TaskID,
		RecordID:             n.RecordID,
		DefectCode:           n.DefectCode,
		OwnerID:              n.OwnerID,
		ReportedByID:         n.ReportedByID,
		VerificationRecordID: n.VerificationRecordID,
		SignedByID:           n.SignedByID,
		CreatedAt:            n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:            n.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if n.DueAt != nil {
		dto.DueAt = n.DueAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if n.ClosedAt != nil {
		dto.ClosedAt = n.ClosedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if n.SignedAt != nil {
		dto.SignedAt = n.SignedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	return dto
}

// stepDTO describes one 8D step.
type stepDTO struct {
	Step        string `json:"step"`
	Content     string `json:"content"`
	Conclusion  string `json:"conclusion"`
	DueAt       string `json:"due_at,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
}

func toStepDTO(s *model.NcrStep) stepDTO {
	dto := stepDTO{Step: string(s.Step), Content: s.Content, Conclusion: s.Conclusion}
	if s.DueAt != nil {
		dto.DueAt = s.DueAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if s.CompletedAt != nil {
		dto.CompletedAt = s.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
	}
	return dto
}

// causeDTO is the JSON shape for fishbone causes.
type causeDTO struct {
	ID        uint   `json:"id"`
	NcrID     uint   `json:"ncr_id"`
	Category  string `json:"category"`
	Content   string `json:"content"`
	ParentID  *uint  `json:"parent_id"`
	Level     int    `json:"level"`
	IsRoot    bool   `json:"is_root"`
	SortOrder int    `json:"sort_order"`
}

func toCauseDTO(c *model.NcrCause) causeDTO {
	return causeDTO{
		ID: c.ID, NcrID: c.NcrID, Category: string(c.Category), Content: c.Content,
		ParentID: c.ParentID, Level: c.Level, IsRoot: c.IsRoot, SortOrder: c.SortOrder,
	}
}

// teamMemberDTO describes one D1 team member.
type teamMemberDTO struct {
	ID              uint   `json:"id"`
	NcrID           uint   `json:"ncr_id"`
	UserID          uint   `json:"user_id"`
	UserDisplayName string `json:"user_display_name"`
	RoleInD8        string `json:"role_in_d8"`
	IsLeader        bool   `json:"is_leader"`
}

func toTeamDTO(m *model.NcrTeamMember) teamMemberDTO {
	// WR-04: serialize display_name (from Preloaded User; fall back to username)
	// and derive is_leader from role_in_d8 == "leader". Without these the D1
	// table rendered "用户 #id" and the leader badge never showed.
	name := ""
	if m.User != nil {
		name = m.User.DisplayName
		if name == "" {
			name = m.User.Username
		}
	}
	return teamMemberDTO{
		ID: m.ID, NcrID: m.NcrID, UserID: m.UserID,
		UserDisplayName: name, RoleInD8: m.RoleInD8,
		IsLeader: m.RoleInD8 == "leader",
	}
}

// icaScopeDTO describes one D3 ICA scope.
type icaScopeDTO struct {
	ID          uint   `json:"id"`
	NcrID       uint   `json:"ncr_id"`
	Segment     string `json:"segment"`
	Qty         int    `json:"qty"`
	Action      string `json:"action"`
	EffectiveAt string `json:"effective_at"`
	Note        string `json:"note"`
}

func toScopeDTO(s *model.NcrIcaScope) icaScopeDTO {
	return icaScopeDTO{
		ID: s.ID, NcrID: s.NcrID, Segment: string(s.Segment),
		Qty: s.Qty, Action: string(s.Action),
		EffectiveAt: s.EffectiveAt.Format("2006-01-02T15:04:05Z07:00"),
		Note:        s.Note,
	}
}

// handoffDTO is the 11-field prefill response (Fix 2.2).
type handoffDTO struct {
	ProductID     *uint    `json:"product_id"`
	BatchID       uint     `json:"batch_id"`
	TaskID        uint     `json:"task_id"`
	RecordID      uint     `json:"record_id"`
	ItemID        uint     `json:"item_id"`
	ParamID       uint     `json:"param_id"`
	DefectCode    string   `json:"defect_code"`
	MeasuredValue *float64 `json:"measured_value"`
	LSL           *float64 `json:"lsl"`
	USL           *float64 `json:"usl"`
	SampleNo      string   `json:"sample_no"`
}

func toHandoffDTO(h *ncr.HandoffContext) handoffDTO {
	return handoffDTO{
		ProductID: h.ProductID, BatchID: h.BatchID, TaskID: h.TaskID,
		RecordID: h.RecordID, ItemID: h.ItemID, ParamID: h.ParamID,
		DefectCode: h.DefectCode, MeasuredValue: h.MeasuredValue,
		LSL: h.LSL, USL: h.USL, SampleNo: h.SampleNo,
	}
}

// defectCategoryDTO is the dict defect row.
type handoffDefectCategoryDTO struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	ParentCode string `json:"parent_code"`
	Severity   string `json:"severity"`
	SortOrder  int    `json:"sort_order"`
}

func toDefectCategoryDTO(c *model.DictDefectCategory) handoffDefectCategoryDTO {
	return handoffDefectCategoryDTO{
		Code: c.Code, Name: c.Name, ParentCode: c.ParentCode,
		Severity: c.Severity, SortOrder: c.SortOrder,
	}
}

// writeNcrError maps service-level sentinels to the envelope shape.
func writeNcrError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, ncr.ErrNcrNotFound):
		HTTPError(c, http.StatusNotFound, "异常单不存在")
	case errors.Is(err, ncr.ErrNcrInvalidStatus):
		Fail(c, ncr.CodeNcrInvalidStatus, err.Error())
	case errors.Is(err, ncr.ErrNcrTeamEmpty):
		Fail(c, ncr.CodeNcrTeamEmpty, err.Error())
	case errors.Is(err, ncr.ErrNcrNoLeader):
		Fail(c, ncr.CodeNcrNoLeader, err.Error())
	case errors.Is(err, ncr.ErrNcrNoRootCause):
		Fail(c, ncr.CodeNcrNoRootCause, err.Error())
	case errors.Is(err, ncr.ErrNcrNoWhy5):
		Fail(c, ncr.CodeNcrNoWhy5, err.Error())
	case errors.Is(err, ncr.ErrNcrIcaMissingSegment):
		Fail(c, ncr.CodeNcrIcaMissingSegment, err.Error())
	case errors.Is(err, ncr.ErrNcrNoVerificationRecord):
		Fail(c, ncr.CodeNcrNoVerificationRecord, err.Error())
	case errors.Is(err, ncr.ErrNcrFishboneTooLarge):
		Fail(c, ncr.CodeNcrFishboneTooLarge, err.Error())
	case errors.Is(err, ncr.ErrNcrAlreadySigned):
		Fail(c, ncr.CodeNcrAlreadySigned, err.Error())
	case errors.Is(err, ncr.ErrNcrCauseHasChildren):
		Fail(c, ncr.CodeNcrCauseHasChildren, err.Error())
	case errors.Is(err, service.ErrConflict):
		Fail(c, service.CodeConflict, err.Error())
	case errors.Is(err, service.ErrValidation):
		FailWithData(c, service.CodeValidation, err.Error(), nil)
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "资源不存在")
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}

func parseUint64Param(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return 0, false
	}
	return uint(v), true
}

// HandleListNcrs GET /api/v1/ncrs?status=&severity=&defect=&owner=&batch=&page=&page_size=
//
// @Summary    列出异常单（多维筛选 + 分页）
// @Tags       Ncrs
// @Security   BearerAuth
// @Produce    json
// @Param      status     query  string  false  "状态过滤"
// @Param      severity   query  string  false  "严重度过滤"
// @Param      defect     query  string  false  "不良代码过滤"
// @Param      owner      query  int     false  "owner 用户 ID"
// @Param      batch      query  int     false  "批次 ID"
// @Param      page       query  int     false  "页码"
// @Param      page_size  query  int     false  "页大小"
// @Success    200  {object}  Envelope
// @Router     /ncrs [get]
func (h *API) HandleListNcrs(c *gin.Context) {
	filter := ncr.ListFilter{
		Status:     c.Query("status"),
		Severity:   c.Query("severity"),
		DefectCode: c.Query("defect"),
	}
	if o := c.Query("owner"); o != "" {
		v, err := strconv.ParseUint(o, 10, 64)
		if err == nil {
			u := uint(v)
			filter.OwnerID = &u
		}
	}
	if b := c.Query("batch"); b != "" {
		v, err := strconv.ParseUint(b, 10, 64)
		if err == nil {
			u := uint(v)
			filter.BatchID = &u
		}
	}
	filter.Page, _ = strconv.Atoi(c.Query("page"))
	filter.PageSize, _ = strconv.Atoi(c.Query("page_size"))

	a, _ := middleware.FromGin(c)
	items, total, err := h.Ncr.List(c.Request.Context(), a, filter)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	dtos := make([]ncrDTO, len(items))
	for i := range items {
		dtos[i] = toNcrDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": dtos, "total": total, "page": filter.Page, "page_size": filter.PageSize,
	}})
}

// HandleCreateNcr POST /api/v1/ncrs
//
// @Summary    从 NG 检验项一键创建异常单
// @Tags       Ncrs
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Success    200  {object}  Envelope
// @Router     /ncrs [post]
func (h *API) HandleCreateNcr(c *gin.Context) {
	var req struct {
		RecordID      uint                  `json:"record_id" binding:"required"`
		ItemID        uint                  `json:"item_id" binding:"required"`
		Title         string                `json:"title" binding:"required"`
		Description   string                `json:"description"`
		OwnerID       *uint                 `json:"owner_id"`
		ReportedByID  *uint                 `json:"reported_by_id"`
		DueAt         string                `json:"due_at"`
		Severity      *model.NcrSeverity    `json:"severity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	in := ncr.CreateFromRecordInput{
		Title:        req.Title,
		Description:  req.Description,
		OwnerID:      req.OwnerID,
		ReportedByID: req.ReportedByID,
		Severity:     req.Severity,
	}
	if req.DueAt != "" {
		t, err := time.Parse(time.RFC3339, req.DueAt)
		if err != nil {
			Fail(c, service.CodeValidation, "due_at 格式非法")
			return
		}
		in.DueAt = &t
	}

	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.CreateFromRecord(c.Request.Context(), a, req.RecordID, req.ItemID, in)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleGetNcr GET /api/v1/ncrs/:id
//
// @Summary    异常单详情（含 causes/team/ica/steps/verification/available_transitions）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id} [get]
func (h *API) HandleGetNcr(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	d, err := h.Ncr.GetDetail(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	dto := toNcrDTO(d.Ncr)
	causes := make([]causeDTO, len(d.Causes))
	for i := range d.Causes {
		causes[i] = toCauseDTO(&d.Causes[i])
	}
	members := make([]teamMemberDTO, len(d.TeamMembers))
	for i := range d.TeamMembers {
		members[i] = toTeamDTO(&d.TeamMembers[i])
	}
	scopes := make([]icaScopeDTO, len(d.IcaScopes))
	for i := range d.IcaScopes {
		scopes[i] = toScopeDTO(&d.IcaScopes[i])
	}
	steps := make([]stepDTO, len(d.Steps))
	for i := range d.Steps {
		steps[i] = toStepDTO(&d.Steps[i])
	}
	avail := make([]string, len(d.AvailableTransitions))
	for i, s := range d.AvailableTransitions {
		avail[i] = string(s)
	}
	completed := make([]string, len(d.CompletedSteps))
	for i, s := range d.CompletedSteps {
		completed[i] = string(s)
	}

	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"ncr":                  dto,
		"causes":               causes,
		"team_members":         members,
		"ica_scopes":           scopes,
		"steps":                steps,
		"available_transitions": avail,
		"completed_steps":      completed,
		"is_team_member":       d.IsTeamMember,
		"is_reporter":          d.IsReporter,
	}})
}

// HandleUpdateNcr PATCH /api/v1/ncrs/:id
//
// @Summary    修改异常单基础字段
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id} [patch]
func (h *API) HandleUpdateNcr(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		Title        *string             `json:"title"`
		Description  *string             `json:"description"`
		OwnerID      *uint               `json:"owner_id"`
		ReportedByID *uint               `json:"reported_by_id"`
		DueAt        string              `json:"due_at"`
		Severity     *model.NcrSeverity  `json:"severity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	in := ncr.UpdateInput{
		Title: req.Title, Description: req.Description,
		OwnerID: req.OwnerID, ReportedByID: req.ReportedByID,
		Severity: req.Severity,
	}
	if req.DueAt != "" {
		t, err := time.Parse(time.RFC3339, req.DueAt)
		if err != nil {
			Fail(c, service.CodeValidation, "due_at 格式非法")
			return
		}
		in.DueAt = &t
	}

	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.Update(c.Request.Context(), a, id, in)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleCloseNcr POST /api/v1/ncrs/:id/close
//
// @Summary    D8 结案并沉淀进问题库
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/close [post]
func (h *API) HandleCloseNcr(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		Conclusion string `json:"conclusion" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.Close(c.Request.Context(), a, id, req.Conclusion)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleTransitionNcr POST /api/v1/ncrs/:id/transition
//
// @Summary    推进 NCR 状态（admin only）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/transition [post]
func (h *API) HandleTransitionNcr(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		ToStatus model.NcrStatus `json:"to_status" binding:"required"`
		Reason   string          `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.TransitionStatus(c.Request.Context(), a, id, req.ToStatus, req.Reason)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleApproveNcr POST /api/v1/ncrs/:id/approve
//
// @Summary    处置会签（admin only）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/approve [post]
func (h *API) HandleApproveNcr(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		Disposition model.NcrDisposition `json:"disposition" binding:"required"`
		SignNote    string               `json:"sign_note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.Sign(c.Request.Context(), a, id, req.Disposition, req.SignNote)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleResetSign POST /api/v1/ncrs/:id/reset-sign — admin only.
//
// @Summary    admin 强制重置会签（写 audit）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/reset-sign [post]
func (h *API) HandleResetSign(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.ResetSign(c.Request.Context(), a, id, req.Reason)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleListSteps GET /api/v1/ncrs/:id/steps
//
// @Summary    列出 8D 步骤
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/steps [get]
func (h *API) HandleListSteps(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	d, err := h.Ncr.GetDetail(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	out := make([]stepDTO, len(d.Steps))
	for i := range d.Steps {
		out[i] = toStepDTO(&d.Steps[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{"items": out, "total": len(out)}})
}

// HandleUpdateStep PUT /api/v1/ncrs/:id/steps/:step
//
// @Summary    写本步内容（service 校验 D-11 必填）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id    path  int     true  "NCR ID"
// @Param      step  path  string  true  "D-Step key (D1..D8)"
// @Success    200   {object}  Envelope
// @Router     /ncrs/{id}/steps/{step} [put]
func (h *API) HandleUpdateStep(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	stepKey := c.Param("step")
	var req struct {
		Content    string `json:"content"`
		Conclusion string `json:"conclusion"`
		DueAt      string `json:"due_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	// CR-05: persist D5 计划完成日. Accept date-only (YYYY-MM-DD, from the
	// el-date-picker) or full RFC3339.
	var dueAt *time.Time
	if req.DueAt != "" {
		t, perr := time.Parse("2006-01-02", req.DueAt)
		if perr != nil {
			t, perr = time.Parse(time.RFC3339, req.DueAt)
			if perr != nil {
				Fail(c, service.CodeValidation, "due_at 格式非法")
				return
			}
		}
		dueAt = &t
	}
	a, _ := middleware.FromGin(c)
	// Delegated to Service.SaveStep: whitelist {D1..D8}, D-26 ownership, tx with
	// validate-before-complete so a failing RequiredFields check rolls the write
	// back instead of persisting a half-finished step as complete (CR-02).
	step, err := h.Ncr.SaveStep(c.Request.Context(), a, id, stepKey, req.Content, req.Conclusion, dueAt)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toStepDTO(step)})
}

// HandleListCauses GET /api/v1/ncrs/:id/causes
//
// @Summary    列出鱼骨图原因
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/causes [get]
func (h *API) HandleListCauses(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	causes, err := h.Ncr.ListCauses(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	out := make([]causeDTO, len(causes))
	for i := range causes {
		out[i] = toCauseDTO(&causes[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{"items": out, "total": len(out)}})
}

// HandleAddCause POST /api/v1/ncrs/:id/causes
//
// @Summary    新增鱼骨图原因
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/causes [post]
func (h *API) HandleAddCause(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		Category string `json:"category" binding:"required"`
		Content  string `json:"content" binding:"required"`
		ParentID *uint  `json:"parent_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	cause, err := h.Ncr.AddCause(c.Request.Context(), a, id, req.Category, req.Content, req.ParentID)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toCauseDTO(cause)})
}

// HandleUpdateCause PATCH /api/v1/ncrs/:id/causes/:cid
//
// @Summary    修改鱼骨图原因
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id    path  int  true  "NCR ID"
// @Param      cid   path  int  true  "cause ID"
// @Success    200   {object}  Envelope
// @Router     /ncrs/{id}/causes/{cid} [patch]
func (h *API) HandleUpdateCause(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	cid, ok := parseUint64Param(c, "cid")
	if !ok {
		return
	}
	var req struct {
		Content   *string `json:"content"`
		IsRoot    *bool   `json:"is_root"`
		SortOrder *int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	cause, err := h.Ncr.UpdateCause(c.Request.Context(), a, id, cid, req.Content, req.IsRoot, req.SortOrder)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toCauseDTO(cause)})
}

// HandleDeleteCause DELETE /api/v1/ncrs/:id/causes/:cid
//
// @Summary    删除鱼骨图原因（有子节点则返 10060）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id    path  int  true  "NCR ID"
// @Param      cid   path  int  true  "cause ID"
// @Success    200   {object}  Envelope
// @Router     /ncrs/{id}/causes/{cid} [delete]
func (h *API) HandleDeleteCause(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	cid, ok := parseUint64Param(c, "cid")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Ncr.DeleteCause(c.Request.Context(), a, id, cid); err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// HandleToggleCauseRoot POST /api/v1/ncrs/:id/causes/:cid/toggle-root
//
// @Summary    切换根因标记
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id    path  int  true  "NCR ID"
// @Param      cid   path  int  true  "cause ID"
// @Success    200   {object}  Envelope
// @Router     /ncrs/{id}/causes/{cid}/toggle-root [post]
func (h *API) HandleToggleCauseRoot(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	cid, ok := parseUint64Param(c, "cid")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	cause, err := h.Ncr.ToggleRoot(c.Request.Context(), a, id, cid)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toCauseDTO(cause)})
}

// HandleListTeam GET /api/v1/ncrs/:id/team
//
// @Summary    列出 NCR 小组
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/team [get]
func (h *API) HandleListTeam(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	members, err := h.Ncr.ListTeam(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	out := make([]teamMemberDTO, len(members))
	for i := range members {
		out[i] = toTeamDTO(&members[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{"items": out, "total": len(out)}})
}

// HandleAddTeamMember POST /api/v1/ncrs/:id/team
//
// @Summary    添加小组成员
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/team [post]
func (h *API) HandleAddTeamMember(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		UserID   uint   `json:"user_id" binding:"required"`
		Role     string `json:"role"`
		IsLeader bool   `json:"is_leader"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	m, err := h.Ncr.AddTeamMember(c.Request.Context(), a, id, ncr.AddTeamInput{
		UserID: req.UserID, Role: req.Role, IsLeader: req.IsLeader,
	})
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toTeamDTO(m)})
}

// HandleDeleteTeamMember DELETE /api/v1/ncrs/:id/team/:mid
//
// @Summary    移除小组成员
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id    path  int  true  "NCR ID"
// @Param      mid   path  int  true  "member ID"
// @Success    200   {object}  Envelope
// @Router     /ncrs/{id}/team/{mid} [delete]
func (h *API) HandleDeleteTeamMember(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	mid, ok := parseUint64Param(c, "mid")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Ncr.DeleteTeamMember(c.Request.Context(), a, id, mid); err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// HandleListIcaScopes GET /api/v1/ncrs/:id/ica-scopes
//
// @Summary    列出 ICA 影响范围
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/ica-scopes [get]
func (h *API) HandleListIcaScopes(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	scopes, err := h.Ncr.ListScopes(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	out := make([]icaScopeDTO, len(scopes))
	for i := range scopes {
		out[i] = toScopeDTO(&scopes[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{"items": out, "total": len(out)}})
}

// HandleAddIcaScope POST /api/v1/ncrs/:id/ica-scopes
//
// @Summary    新增 ICA 影响范围
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/ica-scopes [post]
func (h *API) HandleAddIcaScope(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		Segment     model.NcrIcaSegment `json:"segment" binding:"required"`
		Qty         int                 `json:"qty" binding:"required"`
		Action      model.NcrIcaAction  `json:"action" binding:"required"`
		EffectiveAt string              `json:"effective_at" binding:"required"`
		Note        string              `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	t, err := time.Parse(time.RFC3339, req.EffectiveAt)
	if err != nil {
		Fail(c, service.CodeValidation, "effective_at 格式非法")
		return
	}
	a, _ := middleware.FromGin(c)
	scope, err := h.Ncr.AddScope(c.Request.Context(), a, id, req.Segment, req.Qty, req.Action, t, req.Note)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toScopeDTO(scope)})
}

// HandleDeleteIcaScope DELETE /api/v1/ncrs/:id/ica-scopes/:sid
//
// @Summary    删除 ICA 影响范围
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id    path  int  true  "NCR ID"
// @Param      sid   path  int  true  "scope ID"
// @Success    200   {object}  Envelope
// @Router     /ncrs/{id}/ica-scopes/{sid} [delete]
func (h *API) HandleDeleteIcaScope(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	sid, ok := parseUint64Param(c, "sid")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Ncr.DeleteScope(c.Request.Context(), a, id, sid); err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// HandleSinkToLibrary POST /api/v1/ncrs/:id/sink-to-library
//
// @Summary    D8 沉淀至问题库
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/sink-to-library [post]
func (h *API) HandleSinkToLibrary(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	entry, err := h.Ncr.SinkToLibrary(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"id":              entry.ID,
		"ncr_id":          entry.NcrID,
		"defect_code":     entry.DefectCode,
		"severity":        entry.Severity,
		"root_causes":     entry.RootCausesJSON,
		"pca_summary":     entry.PCASummary,
	}})
}

// HandleUpdateVerificationRecord POST /api/v1/ncrs/:id/verification-record
//
// @Summary    关联效果验证检验记录（D6）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/verification-record [post]
func (h *API) HandleUpdateVerificationRecord(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	var req struct {
		RecordID uint `json:"record_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, service.CodeValidation, "请求参数校验失败")
		return
	}
	a, _ := middleware.FromGin(c)
	res, err := h.Ncr.UpdateVerificationRecord(c.Request.Context(), a, id, req.RecordID)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toNcrDTO(res)})
}

// HandleListNcrAttachments GET /api/v1/ncrs/:id/attachments
//
// @Summary    列出 NCR 已确认附件（biz_type 硬编码 "ncr"）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "NCR ID"
// @Success    200  {object}  Envelope
// @Router     /ncrs/{id}/attachments [get]
func (h *API) HandleListNcrAttachments(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	rows, err := h.Ncr.ListAttachments(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	out := make([]attachmentDTO, len(rows))
	for i := range rows {
		out[i] = toAttachmentDTO(&rows[i], "")
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": out, "total": len(out),
	}})
}

// HandleGetTestRecordItemHandoff GET /api/v1/test-record-items/:id
//
// @Summary    NCR 创建预填上下文（11 字段）
// @Tags       Ncrs
// @Security   BearerAuth
// @Param      id  path  int  true  "TestRecordItem ID"
// @Success    200  {object}  Envelope
// @Router     /test-record-items/{id} [get]
func (h *API) HandleGetTestRecordItemHandoff(c *gin.Context) {
	id, ok := parseUint64Param(c, "id")
	if !ok {
		return
	}
	a, _ := middleware.FromGin(c)
	hc, err := h.Ncr.GetTestRecordItemHandoff(c.Request.Context(), a, id)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toHandoffDTO(hc)})
}

// HandleListDefectCategories GET /api/v1/dict/defect-categories
//
// @Summary    不良分类字典
// @Tags       Ncrs
// @Security   BearerAuth
// @Success    200  {object}  Envelope
// @Router     /dict/defect-categories [get]
func (h *API) HandleListDefectCategories(c *gin.Context) {
	a, _ := middleware.FromGin(c)
	cats, err := h.Ncr.ListDefectCategories(c.Request.Context(), a)
	if err != nil {
		writeNcrError(c, err)
		return
	}
	out := make([]handoffDefectCategoryDTO, len(cats))
	for i := range cats {
		out[i] = toDefectCategoryDTO(&cats[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": out, "total": len(out),
	}})
}