// Package handler — board.go 提供看板（列 CRUD + 工单 CRUD/移动/阻塞）的 HTTP 边界。
//
// 业务逻辑全部委托 internal/service/board 三个 service（BoardService / ColumnService / TaskService）；
// 本文件只做参数解析 + service 调用 + 信封序列化（与 batch.go / product.go 同风格）。
//
// 错误翻译集中走 writeBoardError：
//   - ErrForbidden → HTTP 403
//   - ErrBlocked → HTTP 200 + code=10014（业务错误信封约定，D-16）
//   - ErrInvalidBlockReason → HTTP 200 + code=10015
//   - ErrValidation → HTTP 200 + code=10003 + data 字段错误
//   - ErrNotFound → HTTP 404
//   - 其他 → HTTP 500
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	boardsvc "github.com/CPIC/promgr/internal/service/board"
)

// —— DTO ——

// columnDTO 是 BoardColumn 的 JSON 序列化层（去 GORM 内部字段）。
type columnDTO struct {
	ID         uint   `json:"id"`
	BatchID    uint   `json:"batch_id"`
	Name       string `json:"name"`
	SortOrder  int    `json:"sort_order"`
	Color      string `json:"color"`
	IsTerminal bool   `json:"is_terminal"`
	WipLimit   int    `json:"wip_limit"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

func toColumnDTO(c *model.BoardColumn) columnDTO {
	return columnDTO{
		ID:         c.ID,
		BatchID:    c.BatchID,
		Name:       c.Name,
		SortOrder:  c.SortOrder,
		Color:      c.Color,
		IsTerminal: c.IsTerminal,
		WipLimit:   c.WipLimit,
		CreatedAt:  c.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  c.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// taskDTO 是 TestTask 的 JSON 序列化层。
type taskDTO struct {
	ID           uint                `json:"id"`
	BatchID      uint                `json:"batch_id"`
	ColumnID     uint                `json:"column_id"`
	SortOrder    int                 `json:"sort_order"`
	Title        string              `json:"title"`
	ProductModel string              `json:"product_model"`
	Description  string              `json:"description"`
	Priority     model.TaskPriority  `json:"priority"`
	AssigneeID   *uint               `json:"assignee_id"`
	IsBlocked    bool                `json:"is_blocked"`
	BlockReason  string              `json:"block_reason"`
	BlockNote    string              `json:"block_note"`
	CreatedAt    string              `json:"created_at"`
	UpdatedAt    string              `json:"updated_at"`
}

func toTaskDTO(t *model.TestTask) taskDTO {
	return taskDTO{
		ID:           t.ID,
		BatchID:      t.BatchID,
		ColumnID:     t.ColumnID,
		SortOrder:    t.SortOrder,
		Title:        t.Title,
		ProductModel: t.ProductModel,
		Description:  t.Description,
		Priority:     t.Priority,
		AssigneeID:   t.AssigneeID,
		IsBlocked:    t.IsBlocked,
		BlockReason:  t.BlockReason,
		BlockNote:    t.BlockNote,
		CreatedAt:    t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// —— Handler ——

// HandleGetBoard GET /api/v1/batches/:batch_id/board
//
//	@Summary    获取批次看板（columns + tasks_by_column 聚合）
//	@Tags       Board
//	@Security   BearerAuth
//	@Produce    json
//	@Param      batch_id  path  int  true  "批次 ID"
//	@Success    200 {object} Envelope{data=object{columns=[]board.ColumnWithTasks}}
//	@Failure    403 {object} APIError  "无 board:read 权限"
//	@Failure    404 {object} APIError  "批次不存在"
//	@Router     /batches/{batch_id}/board [get]
func (h *API) HandleGetBoard(c *gin.Context) {
	batchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "batch_id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	cols, err := h.Board.Board.GetBoard(c.Request.Context(), a, uint(batchID))
	if err != nil {
		writeBoardError(c, err)
		return
	}
	OK(c, gin.H{"columns": cols})
}

// createColumnRequest POST /columns 入参
type createColumnRequest struct {
	Name       string `json:"name" binding:"required"`
	Color      string `json:"color"`
	IsTerminal bool   `json:"is_terminal"`
	WipLimit   int    `json:"wip_limit"`
}

// HandleCreateColumn POST /api/v1/batches/:batch_id/columns
//
//	@Summary    新建看板列
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      batch_id  path  int                  true  "批次 ID"
//	@Param      body      body  createColumnRequest  true  "列入参"
//	@Success    200 {object} Envelope{data=columnDTO}
//	@Router     /batches/{batch_id}/columns [post]
func (h *API) HandleCreateColumn(c *gin.Context) {
	batchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "batch_id 非法")
		return
	}
	var req createColumnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	col, err := h.Board.Column.Create(c.Request.Context(), a, boardsvc.CreateColumnInput{
		BatchID:    uint(batchID),
		Name:       req.Name,
		Color:      req.Color,
		IsTerminal: req.IsTerminal,
		WipLimit:   req.WipLimit,
	})
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toColumnDTO(col)})
}

// reorderColumnsRequest PATCH /columns/reorder 入参
type reorderColumnsRequest struct {
	Items []boardsvc.ReorderEntry `json:"items" binding:"required"`
}

// HandleReorderColumns PATCH /api/v1/batches/:batch_id/columns/reorder
//
//	@Summary    重排看板列（全量数组，D-23）
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      batch_id  path  int                    true  "批次 ID"
//	@Param      body      body  reorderColumnsRequest  true  "全量数组"
//	@Success    200 {object} Envelope{data=object{ok=bool}}
//	@Router     /batches/{batch_id}/columns/reorder [patch]
func (h *API) HandleReorderColumns(c *gin.Context) {
	batchID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "batch_id 非法")
		return
	}
	var req reorderColumnsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Board.Column.Reorder(c.Request.Context(), a, uint(batchID), req.Items); err != nil {
		writeBoardError(c, err)
		return
	}
	OK(c, gin.H{"ok": true})
}

// updateColumnRequest PATCH /columns/:id 入参（指针区分零值）
type updateColumnRequest struct {
	Name       *string `json:"name"`
	Color      *string `json:"color"`
	IsTerminal *bool   `json:"is_terminal"`
	WipLimit   *int    `json:"wip_limit"`
}

// HandleUpdateColumn PATCH /api/v1/columns/:column_id
//
//	@Summary    修改看板列（name/color/is_terminal/wip_limit）
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      column_id  path  int                   true  "列 ID"
//	@Param      body       body  updateColumnRequest   true  "修改入参"
//	@Success    200 {object} Envelope{data=columnDTO}
//	@Router     /columns/{column_id} [patch]
func (h *API) HandleUpdateColumn(c *gin.Context) {
	columnID, err := strconv.ParseUint(c.Param("column_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "column_id 非法")
		return
	}
	var req updateColumnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	col, err := h.Board.Column.Update(c.Request.Context(), a, uint(columnID), boardsvc.UpdateColumnInput{
		Name:       req.Name,
		Color:      req.Color,
		IsTerminal: req.IsTerminal,
		WipLimit:   req.WipLimit,
	})
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toColumnDTO(col)})
}

// deleteColumnRequest DELETE /columns/:id 入参
//
// migrate_to_column_id = 0 表示删空列（service 走快速路径）；
// > 0 表示迁移目标列。
type deleteColumnRequest struct {
	MigrateToColumnID uint `json:"migrate_to_column_id"`
}

// HandleDeleteColumn DELETE /api/v1/columns/:column_id
//
//	@Summary    删除看板列（含事务迁移 + 空列快速路径）
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      column_id  path  int                   true  "列 ID"
//	@Param      body       body  deleteColumnRequest   true  "迁移目标"
//	@Success    200 {object} Envelope{data=object{ok=bool}}
//	@Router     /columns/{column_id} [delete]
func (h *API) HandleDeleteColumn(c *gin.Context) {
	columnID, err := strconv.ParseUint(c.Param("column_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "column_id 非法")
		return
	}
	var req deleteColumnRequest
	// DELETE 带 body 是合法的（vuedraggable / axios 都支持）；不强 binding 让 0 值通过
	_ = c.ShouldBindJSON(&req)
	a, _ := middleware.FromGin(c)
	if err := h.Board.Column.DeleteWithMigrate(c.Request.Context(), a, uint(columnID), req.MigrateToColumnID); err != nil {
		writeBoardError(c, err)
		return
	}
	OK(c, gin.H{"ok": true})
}

// createTaskRequest POST /columns/:id/tasks 入参
type createTaskRequest struct {
	Title        string             `json:"title" binding:"required"`
	ProductModel string             `json:"product_model"`
	Description  string             `json:"description"`
	Priority     model.TaskPriority `json:"priority"`
	AssigneeID   *uint              `json:"assignee_id"`
}

// HandleCreateTask POST /api/v1/columns/:column_id/tasks
//
//	@Summary    创建测试工单
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      column_id  path  int                true  "列 ID"
//	@Param      body       body  createTaskRequest  true  "工单入参"
//	@Success    200 {object} Envelope{data=taskDTO}
//	@Router     /columns/{column_id}/tasks [post]
func (h *API) HandleCreateTask(c *gin.Context) {
	columnID, err := strconv.ParseUint(c.Param("column_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "column_id 非法")
		return
	}
	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	task, err := h.Board.Task.Create(c.Request.Context(), a, boardsvc.CreateTaskInput{
		ColumnID:     uint(columnID),
		Title:        req.Title,
		ProductModel: req.ProductModel,
		Description:  req.Description,
		Priority:     req.Priority,
		AssigneeID:   req.AssigneeID,
	})
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toTaskDTO(task)})
}

// updateTaskRequest PATCH /tasks/:id 入参（指针区分零值）
type updateTaskRequest struct {
	Title        *string             `json:"title"`
	ProductModel *string             `json:"product_model"`
	Description  *string             `json:"description"`
	Priority     *model.TaskPriority `json:"priority"`
	AssigneeID   *uint               `json:"assignee_id"`
}

// HandleUpdateTask PATCH /api/v1/tasks/:task_id
//
//	@Summary    修改测试工单（title/product_model/description/priority/assignee_id）
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      task_id  path  int                true  "工单 ID"
//	@Param      body     body  updateTaskRequest  true  "修改入参"
//	@Success    200 {object} Envelope{data=taskDTO}
//	@Router     /tasks/{task_id} [patch]
func (h *API) HandleUpdateTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	var req updateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	task, err := h.Board.Task.Update(c.Request.Context(), a, uint(taskID), boardsvc.UpdateTaskInput{
		Title:        req.Title,
		ProductModel: req.ProductModel,
		Description:  req.Description,
		Priority:     req.Priority,
		AssigneeID:   req.AssigneeID,
	})
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toTaskDTO(task)})
}

// moveTaskRequest PATCH /tasks/:id/move 入参
type moveTaskRequest struct {
	ColumnID  uint `json:"column_id" binding:"required"`
	SortOrder int  `json:"sort_order"`
}

// HandleMoveTask PATCH /api/v1/tasks/:task_id/move
//
//	@Summary    移动测试工单到指定列 + 排序
//	@Description 拖拽松手触发；service 校验非阻塞（D-16）+ ownership（D-18）+ 幂等（D-13）
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      task_id  path  int              true  "工单 ID"
//	@Param      body     body  moveTaskRequest  true  "目标列 + 排序"
//	@Success    200 {object} Envelope{data=taskDTO}
//	@Failure    200 {object} APIError  "BLOCKED / FORBIDDEN / VALIDATION_FAILED"
//	@Router     /tasks/{task_id}/move [patch]
func (h *API) HandleMoveTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	var req moveTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	task, err := h.Board.Task.MoveTask(c.Request.Context(), a, boardsvc.MoveTaskInput{
		TaskID:    uint(taskID),
		ColumnID:  req.ColumnID,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toTaskDTO(task)})
}

// blockTaskRequest POST /tasks/:id/block 入参
type blockTaskRequest struct {
	Reason string `json:"reason" binding:"required"`
	Note   string `json:"note"`
}

// HandleBlockTask POST /api/v1/tasks/:task_id/block
//
//	@Summary    标记工单阻塞（含 7 项 const reason + 「其他」需 note 非空）
//	@Tags       Board
//	@Security   BearerAuth
//	@Accept     json
//	@Produce    json
//	@Param      task_id  path  int               true  "工单 ID"
//	@Param      body     body  blockTaskRequest  true  "阻塞原因"
//	@Success    200 {object} Envelope{data=taskDTO}
//	@Router     /tasks/{task_id}/block [post]
func (h *API) HandleBlockTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	var req blockTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	task, err := h.Board.Task.BlockTask(c.Request.Context(), a, uint(taskID), req.Reason, req.Note)
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toTaskDTO(task)})
}

// HandleUnblockTask DELETE /api/v1/tasks/:task_id/block
//
//	@Summary    解除工单阻塞
//	@Tags       Board
//	@Security   BearerAuth
//	@Produce    json
//	@Param      task_id  path  int  true  "工单 ID"
//	@Success    200 {object} Envelope{data=taskDTO}
//	@Router     /tasks/{task_id}/block [delete]
func (h *API) HandleUnblockTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	task, err := h.Board.Task.UnblockTask(c.Request.Context(), a, uint(taskID))
	if err != nil {
		writeBoardError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toTaskDTO(task)})
}

// HandleDeleteTask DELETE /api/v1/tasks/:task_id
//
//	@Summary    删除测试工单
//	@Tags       Board
//	@Security   BearerAuth
//	@Produce    json
//	@Param      task_id  path  int  true  "工单 ID"
//	@Success    200 {object} Envelope{data=object{ok=bool}}
//	@Router     /tasks/{task_id} [delete]
func (h *API) HandleDeleteTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "task_id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Board.Task.Delete(c.Request.Context(), a, uint(taskID)); err != nil {
		writeBoardError(c, err)
		return
	}
	OK(c, gin.H{"ok": true})
}

// writeBoardError 把 board service 错误翻译成统一信封。
//
// 关键映射（D-16）：
//   - boardsvc.ErrBlocked → HTTP 200 + code=10014（业务错误信封）
//   - boardsvc.ErrInvalidBlockReason → HTTP 200 + code=10015
//
// 这两条故意走「200 + code≠0」而非真 HTTP 4xx —— 前端 axios 拦截器只读 code 字段，
// 业务错误与传输层错误解耦。
func writeBoardError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, boardsvc.ErrBlocked):
		// D-16：业务错误 → HTTP 200 + code=BLOCKED
		Fail(c, service.CodeBlocked, err.Error())
	case errors.Is(err, boardsvc.ErrInvalidBlockReason):
		// 非白名单 reason → HTTP 200 + code=INVALID_BLOCK_REASON
		Fail(c, service.CodeInvalidBlockReason, err.Error())
	case errors.Is(err, service.ErrValidation):
		// 字段级错误带 data（包含 field→reason map）
		FailWithData(c, service.CodeValidation, err.Error(), gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "资源不存在")
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}
