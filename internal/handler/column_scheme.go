// Package handler — column_scheme.go 提供 /users/me/column-schemes 的 HTTP 边界（Phase 4 MAT-02/03）。
//
// path-level 仅校 JWT 登录（无 RequirePerm）；数据级 ownership 由 service 层校
// scheme.UserID == actor.UserID（D-22，admin 不豁免，T-ELEV 缓解）。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/columnscheme"
)

// columnSchemeDTO 是 JSON 序列化层。
type columnSchemeDTO struct {
	ID          uint   `json:"id"`
	UserID      uint   `json:"user_id"`
	Scope       string `json:"scope"`
	Name        string `json:"name"`
	ColumnsJSON string `json:"columns_json"`
	IsDefault   bool   `json:"is_default"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func toColumnSchemeDTO(s *model.ColumnScheme) columnSchemeDTO {
	return columnSchemeDTO{
		ID:          s.ID,
		UserID:      s.UserID,
		Scope:       s.Scope,
		Name:        s.Name,
		ColumnsJSON: s.ColumnsJSON,
		IsDefault:   s.IsDefault,
		CreatedAt:   s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   s.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// saveColumnSchemeRequest 是 POST /users/me/column-schemes 的入参。
type saveColumnSchemeRequest struct {
	Scope       string `json:"scope"`
	Name        string `json:"name" binding:"required"`
	ColumnsJSON string `json:"columns_json" binding:"required"`
	IsDefault   bool   `json:"is_default"`
}

// HandleListColumnSchemes GET /api/v1/users/me/column-schemes
//
// @Summary    列出当前用户的列方案
// @Tags       ColumnSchemes
// @Security   BearerAuth
// @Produce    json
// @Param      scope  query     string  false  "作用域（默认 material）"
// @Success    200    {object}  Envelope{data=[]columnSchemeDTO}
// @Router     /users/me/column-schemes [get]
func (h *API) HandleListColumnSchemes(c *gin.Context) {
	scope := c.Query("scope")
	if scope == "" {
		scope = "material"
	}
	a, _ := middleware.FromGin(c)
	items, err := h.ColumnScheme.List(c.Request.Context(), a, scope)
	if err != nil {
		writeColumnSchemeError(c, err)
		return
	}
	dtos := make([]columnSchemeDTO, len(items))
	for i := range items {
		dtos[i] = toColumnSchemeDTO(&items[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: dtos})
}

// HandleSaveColumnScheme POST /api/v1/users/me/column-schemes
//
// @Summary    保存（新建或更新）当前用户的列方案
// @Tags       ColumnSchemes
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body      saveColumnSchemeRequest  true  "方案入参"
// @Success    200   {object}  Envelope{data=columnSchemeDTO}
// @Router     /users/me/column-schemes [post]
func (h *API) HandleSaveColumnScheme(c *gin.Context) {
	var req saveColumnSchemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	saved, err := h.ColumnScheme.Save(c.Request.Context(), a, columnscheme.SaveInput{
		Scope:       req.Scope,
		Name:        req.Name,
		ColumnsJSON: req.ColumnsJSON,
		IsDefault:   req.IsDefault,
	})
	if err != nil {
		writeColumnSchemeError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toColumnSchemeDTO(saved)})
}

// HandleDeleteColumnScheme DELETE /api/v1/users/me/column-schemes/:id
//
// @Summary    删除当前用户名下的列方案（ownership 校验：admin 不豁免）
// @Tags       ColumnSchemes
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true  "方案 ID"
// @Success    200 {object} Envelope
// @Router     /users/me/column-schemes/{id} [delete]
func (h *API) HandleDeleteColumnScheme(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.ColumnScheme.Delete(c.Request.Context(), a, uint(id)); err != nil {
		writeColumnSchemeError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok"})
}

// writeColumnSchemeError 把 service 错误翻译成统一信封。
func writeColumnSchemeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "只能维护本人的列方案")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "列方案不存在")
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}
