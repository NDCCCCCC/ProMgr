// Package handler — testrecord.go 提供 /test-records endpoints (Phase 3 INSP-02..07)。
//
// 服务层 (internal/service/testrecord) 负责业务用例；本文件做参数解析 + service 调用 +
// 信封序列化。错误翻译集中在 writeTestRecordError：ErrForbidden → 403，ErrRecordLocked →
// 200 + code=10050（业务错误信封），ErrValidation → 200 + code=10003，ErrNotFound → 404。
//
// 路径层 RBAC（D-21）：
//   - 读（list/detail/handoff）→ 全角色：PermTestRecordRead
//   - 写（submit/update）        → admin + tester：PermTestRecordSubmit / PermTestRecordUpdate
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
	testrecordsvc "github.com/CPIC/promgr/internal/service/testrecord"
)

// —— DTO ——

// testRecordDTO 是 TestRecord 的 JSON 序列化层。
type testRecordDTO struct {
	ID         uint             `json:"id"`
	TaskID     uint             `json:"task_id"`
	BatchID    uint             `json:"batch_id"`
	SampleNo   string           `json:"sample_no"`
	Result     model.Judgement  `json:"result"`
	Remark     string           `json:"remark"`
	TestedByID *uint            `json:"tested_by_id"`
	TestedAt   string           `json:"tested_at"`
	LockedAt   *string          `json:"locked_at"`
	CreatedAt  string           `json:"created_at"`
	UpdatedAt  string           `json:"updated_at"`
}

func toTestRecordDTO(r *model.TestRecord) testRecordDTO {
	dto := testRecordDTO{
		ID:         r.ID,
		TaskID:     r.TaskID,
		BatchID:    r.BatchID,
		SampleNo:   r.SampleNo,
		Result:     r.Result,
		Remark:     r.Remark,
		TestedByID: r.TestedByID,
		TestedAt:   r.TestedAt.Format("2006-01-02T15:04:05Z07:00"),
		CreatedAt:  r.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  r.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if r.LockedAt != nil {
		s := r.LockedAt.Format("2006-01-02T15:04:05Z07:00")
		dto.LockedAt = &s
	}
	return dto
}

// testRecordItemDTO 是 TestRecordItem 的 JSON 序列化层。
type testRecordItemDTO struct {
	ID          uint            `json:"id"`
	RecordID    uint            `json:"record_id"`
	ParamID     uint            `json:"param_id"`
	ValueNum    *float64        `json:"value_num"`
	ValueText   string          `json:"value_text"`
	Judgement   model.Judgement `json:"judgement"`
	DefectCode  string          `json:"defect_code"`
	DefectNote  string          `json:"defect_note"`
	SnapshotUSL *float64        `json:"snapshot_usl"`
	SnapshotLSL *float64        `json:"snapshot_lsl"`
}

func toTestRecordItemDTO(it *model.TestRecordItem) testRecordItemDTO {
	return testRecordItemDTO{
		ID:          it.ID,
		RecordID:    it.RecordID,
		ParamID:     it.ParamID,
		ValueNum:    it.ValueNum,
		ValueText:   it.ValueText,
		Judgement:   it.Judgement,
		DefectCode:  it.DefectCode,
		DefectNote:  it.DefectNote,
		SnapshotUSL: it.SnapshotUSL,
		SnapshotLSL: it.SnapshotLSL,
	}
}

// testRecordAttachmentDTO 是 testrecord 详情视图的附件序列化层。
//
// 与 attachment.go 的 attachmentDTO 区分：详情视图不暴露 stored_path（安全：附件列表只暴露元数据，
// 实际下载走 /attachments/:id 走 JWT 守卫）。
type testRecordAttachmentDTO struct {
	ID           uint   `json:"id"`
	BizType      string `json:"biz_type"`
	BizID        uint   `json:"biz_id"`
	State        string `json:"state"`
	FileName     string `json:"file_name"`
	ContentType  string `json:"content_type"`
	SizeBytes    int64  `json:"size_bytes"`
	UploadedByID *uint  `json:"uploaded_by_id"`
	CreatedAt    string `json:"created_at"`
}

func toTestRecordAttachmentDTO(a *model.Attachment) testRecordAttachmentDTO {
	return testRecordAttachmentDTO{
		ID:           a.ID,
		BizType:      string(a.BizType),
		BizID:        a.BizID,
		State:        a.State,
		FileName:     a.FileName,
		ContentType:  a.ContentType,
		SizeBytes:    a.SizeBytes,
		UploadedByID: a.UploadedByID,
		CreatedAt:    a.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// —— Request DTOs ——

// submitTestRecordItemRequest 是 POST /tasks/:task_id/test-records items 元素。
type submitTestRecordItemRequest struct {
	ParamID         uint             `json:"param_id" binding:"required"`
	ValueNum        *float64         `json:"value_num"`
	ValueText       string           `json:"value_text"`
	ManualJudgement *model.Judgement `json:"manual_judgement"`
	DefectCode      string           `json:"defect_code"`
	DefectNote      string           `json:"defect_note"`
}

// submitTestRecordRequest 是 POST /tasks/:task_id/test-records 入参。
type submitTestRecordRequest struct {
	BatchID       uint                           `json:"batch_id" binding:"required"`
	SampleNo      string                         `json:"sample_no"`
	Remark        string                         `json:"remark"`
	Items         []submitTestRecordItemRequest  `json:"items" binding:"required"`
	AttachmentIDs []uint                         `json:"attachment_ids"`
	TestedAt      string                         `json:"tested_at"`
}

// updateTestRecordRequest 是 PATCH /test-records/:id 入参（指针区分零值）。
type updateTestRecordRequest struct {
	Remark   *string `json:"remark"`
	SampleNo *string `json:"sample_no"`
}

// —— Handlers ——

// HandleSubmitTestRecord POST /api/v1/tasks/:task_id/test-records
//
//	@Summary    提交检验记录（带 items + 附件 confirm，单事务；提交后 record 自动锁定）
//	@Tags       TestRecords
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      task_id path int                       true "工单 ID"
//	@Param      body    body submitTestRecordRequest   true "提交入参"
//	@Success    200     {object} Envelope{data=object{record_id=int,items_created=int,result=string,locked_at=string}}
//	@Failure    403     {object} APIError              "无 testrecord:submit 权限 / 非指派人"
//	@Failure    404     {object} APIError              "工单不存在"
//	@Router     /tasks/{task_id}/test-records [post]
func (h *API) HandleSubmitTestRecord(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	var req submitTestRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}

	items := make([]testrecordsvc.SubmitItemInput, len(req.Items))
	for i, it := range req.Items {
		items[i] = testrecordsvc.SubmitItemInput{
			ParamID:         it.ParamID,
			ValueNum:        it.ValueNum,
			ValueText:       it.ValueText,
			ManualJudgement: it.ManualJudgement,
			DefectCode:      it.DefectCode,
			DefectNote:      it.DefectNote,
		}
	}

	in := testrecordsvc.SubmitRecordInput{
		TaskID:        uint(taskID),
		BatchID:       req.BatchID,
		SampleNo:      req.SampleNo,
		Remark:        req.Remark,
		Items:         items,
		AttachmentIDs: req.AttachmentIDs,
	}
	if req.TestedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.TestedAt); err == nil {
			in.TestedAt = t
		}
	}

	a, _ := middleware.FromGin(c)
	out, err := h.TestRecord.SubmitRecordTx(c.Request.Context(), a, in)
	if err != nil {
		writeTestRecordError(c, err)
		return
	}

	data := gin.H{
		"record_id":     out.RecordID,
		"items_created": out.ItemsCreated,
		"result":        string(out.Result),
	}
	if out.LockedAt != nil {
		data["locked_at"] = out.LockedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		data["locked_at"] = nil
	}
	OK(c, data)
}

// HandleListTestRecordsByTask GET /api/v1/tasks/:task_id/test-records
//
//	@Summary    按工单列出检验记录（TestedAt DESC）
//	@Tags       TestRecords
//	@Security   BearerAuth
//	@Produce    json
//	@Param      task_id path int true "工单 ID"
//	@Success    200     {object} Envelope{data=object{items=[]testRecordDTO,total=int}}
//	@Router     /tasks/{task_id}/test-records [get]
func (h *API) HandleListTestRecordsByTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	items, err := h.TestRecord.ListByTask(c.Request.Context(), a, uint(taskID))
	if err != nil {
		writeTestRecordError(c, err)
		return
	}
	dtos := make([]testRecordDTO, len(items))
	for i := range items {
		dtos[i] = toTestRecordDTO(&items[i])
	}
	OK(c, gin.H{"items": dtos, "total": len(dtos)})
}

// HandleListTestRecordsByBatch GET /api/v1/batches/:batch_id/test-records
//
//	@Summary    按批次列出检验记录（TestedAt DESC，跨工单）
//	@Tags       TestRecords
//	@Security   BearerAuth
//	@Produce    json
//	@Param      batch_id path int true "批次 ID"
//	@Success    200      {object} Envelope{data=object{items=[]testRecordDTO,total=int}}
//	@Router     /batches/{batch_id}/test-records [get]
func (h *API) HandleListTestRecordsByBatch(c *gin.Context) {
	// 路由注册为 batches/:id/test-records（架构不变量：同前缀同 param 名），
	// 因此这里读 c.Param("id")。早期版本误读 "batch_id"，导致 path param 取空 →
	// ParseUint 失败 → 永远回 "batch_id 非法"，按批次列检验记录整条路径不可用。
	batchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "batch_id 非法")
		return
	}
	// 注意 gin param name 必须与既有 batches/:id/* 一致（架构不变量：同前缀同 param 名）
	a, _ := middleware.FromGin(c)
	items, err := h.TestRecord.ListByBatch(c.Request.Context(), a, uint(batchID))
	if err != nil {
		writeTestRecordError(c, err)
		return
	}
	dtos := make([]testRecordDTO, len(items))
	for i := range items {
		dtos[i] = toTestRecordDTO(&items[i])
	}
	OK(c, gin.H{"items": dtos, "total": len(dtos)})
}

// HandleGetTestRecordDetail GET /api/v1/test-records/:id
//
//	@Summary    检验记录详情（record + items + confirmed attachments）
//	@Tags       TestRecords
//	@Security   BearerAuth
//	@Produce    json
//	@Param      id path int true "检验记录 ID"
//	@Success    200 {object} Envelope{data=object{record=testRecordDTO,items=[]testRecordItemDTO,attachments=[]attachmentDTO}}
//	@Router     /test-records/{id} [get]
func (h *API) HandleGetTestRecordDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	detail, err := h.TestRecord.GetDetail(c.Request.Context(), a, uint(id))
	if err != nil {
		writeTestRecordError(c, err)
		return
	}
	itemDTOs := make([]testRecordItemDTO, len(detail.Items))
	for i := range detail.Items {
		itemDTOs[i] = toTestRecordItemDTO(&detail.Items[i])
	}
	attDTOs := make([]testRecordAttachmentDTO, len(detail.Attachments))
	for i := range detail.Attachments {
		attDTOs[i] = toTestRecordAttachmentDTO(&detail.Attachments[i])
	}
	OK(c, gin.H{
		"record":      toTestRecordDTO(&detail.Record),
		"items":       itemDTOs,
		"attachments": attDTOs,
	})
}

// HandleUpdateTestRecord PATCH /api/v1/test-records/:id
//
//	@Summary    修改未锁定的检验记录（admin / tester）
//	@Tags       TestRecords
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      id   path int                       true "检验记录 ID"
//	@Param      body body updateTestRecordRequest   true "修改入参"
//	@Success    200  {object} Envelope{data=testRecordDTO}
//	@Router     /test-records/{id} [patch]
func (h *API) HandleUpdateTestRecord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req updateTestRecordRequest
	_ = c.ShouldBindJSON(&req)
	a, _ := middleware.FromGin(c)
	rec, err := h.TestRecord.UpdateTestRecord(c.Request.Context(), a, uint(id), testrecordsvc.UpdateTestRecordInput{
		Remark:   req.Remark,
		SampleNo: req.SampleNo,
	})
	if err != nil {
		writeTestRecordError(c, err)
		return
	}
	OK(c, toTestRecordDTO(rec))
}

// HandleBuildNcrHandoffURL GET /api/v1/test-record-items/:id/handoff
//
//	@Summary    生成 NCR 跳转 URL 的 11 字段 query（仅 NG item 触发；不创建 NCR）
//	@Tags       TestRecords
//	@Security   BearerAuth
//	@Produce    json
//	@Param      id path int true "检验记录 item ID"
//	@Success    200 {object} Envelope{data=object{from=string,product_id=string,batch_id=string,task_id=string,record_id=string,item_id=string,param_id=string,defect_code=string,measured_value=string,lsl=string,usl=string,sample_no=string}}
//	@Router     /test-record-items/{id}/handoff [get]
func (h *API) HandleBuildNcrHandoffURL(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	q, err := h.TestRecord.BuildNcrHandoffURL(c.Request.Context(), a, uint(id))
	if err != nil {
		writeTestRecordError(c, err)
		return
	}
	OK(c, q)
}

// writeTestRecordError 把 testrecord service 错误翻译成统一信封。
func writeTestRecordError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrRecordLocked):
		// D-12：已锁定 record → 业务错误信封（HTTP 200 + code=10050）
		Fail(c, service.CodeRecordLocked, err.Error())
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	case errors.Is(err, service.ErrTestRecordNotFound):
		HTTPError(c, http.StatusNotFound, "检验记录不存在")
	case errors.Is(err, service.ErrNotFound):
		// submit 路径在 task/batch 不存在时返回通用 ErrNotFound（WR-02）：
		// 早期版本只处理 ErrTestRecordNotFound，导致 task-not-found 落到 500。
		HTTPError(c, http.StatusNotFound, "关联工单或批次不存在")
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}