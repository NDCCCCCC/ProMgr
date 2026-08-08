// Package handler — dict.go provides /dict/test-categories endpoints (Phase 3 INSP-01 D-02).
//
// The dictionary is independent of dict_defect_categories so NCR defect
// taxonomy and inspection taxonomy can evolve separately.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/dict"
)

// dictTestCategoryNodeDTO is the tree representation exposed to the UI.
// 03-04 Rule-3: ID + ParentCode are required by the admin dict UI so that
// edit/delete (PUT/DELETE /dict/test-categories/:id) can target a row. Both
// fields are append-only additions to the DTO and do not alter existing keys.
type dictTestCategoryNodeDTO struct {
	ID         uint                         `json:"id"`
	Code       string                       `json:"code"`
	Name       string                       `json:"name"`
	ParentCode string                       `json:"parent_code"`
	SortOrder  int                          `json:"sort_order"`
	Enabled    bool                         `json:"enabled"`
	Children   []dictTestCategoryNodeDTO    `json:"children"`
}

type createDictTestCategoryRequest struct {
	Code       string `json:"code" binding:"required"`
	Name       string `json:"name" binding:"required"`
	ParentCode string `json:"parent_code"`
	SortOrder  int    `json:"sort_order"`
	Enabled    bool   `json:"enabled"`
}

type updateDictTestCategoryRequest struct {
	Name       *string `json:"name"`
	ParentCode *string `json:"parent_code"`
	SortOrder  *int    `json:"sort_order"`
	Enabled    *bool   `json:"enabled"`
}

func toDictTestCategoryDTO(c model.DictTestCategory) dictTestCategoryNodeDTO {
	return dictTestCategoryNodeDTO{
		ID:         c.ID,
		Code:       c.Code,
		Name:       c.Name,
		ParentCode: c.ParentCode,
		SortOrder:  c.SortOrder,
		Enabled:    c.Enabled,
		Children:   []dictTestCategoryNodeDTO{},
	}
}

func toDictTestCategoryTreeDTO(nodes []dict.Node) []dictTestCategoryNodeDTO {
	out := make([]dictTestCategoryNodeDTO, 0, len(nodes))
	for _, n := range nodes {
		root := toDictTestCategoryDTO(n.Category)
		root.Children = toDictTestCategoryTreeDTO(n.Children)
		out = append(out, root)
	}
	return out
}

// HandleListDictTestCategories GET /api/v1/dict/test-categories
//
// @Summary    列出检验分类（树形）
// @Tags       DictTestCategories
// @Security   BearerAuth
// @Produce    json
// @Success    200 {object} Envelope{data=[]dictTestCategoryNodeDTO}
// @Router     /dict/test-categories [get]
func (h *API) HandleListDictTestCategories(c *gin.Context) {
	a, _ := middleware.FromGin(c)
	tree, err := h.Dict.ListTree(c.Request.Context(), a)
	if err != nil {
		writeDictTestCategoryError(c, err)
		return
	}
	OK(c, toDictTestCategoryTreeDTO(tree))
}

// HandleCreateDictTestCategory POST /api/v1/dict/test-categories
//
// @Summary    新建检验分类（admin）
// @Tags       DictTestCategories
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      body  body  createDictTestCategoryRequest true "分类入参"
// @Success    200   {object} Envelope{data=dictTestCategoryNodeDTO}
// @Router     /dict/test-categories [post]
func (h *API) HandleCreateDictTestCategory(c *gin.Context) {
	var req createDictTestCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	created, err := h.Dict.Create(c.Request.Context(), a, dict.CreateInput{
		Code:       req.Code,
		Name:       req.Name,
		ParentCode: req.ParentCode,
		SortOrder:  req.SortOrder,
		Enabled:    req.Enabled,
	})
	if err != nil {
		writeDictTestCategoryError(c, err)
		return
	}
	OK(c, toDictTestCategoryDTO(*created))
}

// HandleUpdateDictTestCategory PUT /api/v1/dict/test-categories/:id
//
// @Summary    更新检验分类（admin）
// @Tags       DictTestCategories
// @Security   BearerAuth
// @Accept     json
// @Produce    json
// @Param      id    path  int                          true "分类 ID"
// @Param      body  body  updateDictTestCategoryRequest true "修改入参"
// @Success    200   {object} Envelope{data=dictTestCategoryNodeDTO}
// @Router     /dict/test-categories/{id} [put]
func (h *API) HandleUpdateDictTestCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	var req updateDictTestCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}
	a, _ := middleware.FromGin(c)
	updated, err := h.Dict.Update(c.Request.Context(), a, uint(id), dict.UpdateInput{
		Name: req.Name, ParentCode: req.ParentCode, SortOrder: req.SortOrder, Enabled: req.Enabled,
	})
	if err != nil {
		writeDictTestCategoryError(c, err)
		return
	}
	OK(c, toDictTestCategoryDTO(*updated))
}

// HandleDeleteDictTestCategory DELETE /api/v1/dict/test-categories/:id
//
// @Summary    删除检验分类（admin）
// @Tags       DictTestCategories
// @Security   BearerAuth
// @Produce    json
// @Param      id  path  int  true "分类 ID"
// @Success    200 {object} Envelope
// @Router     /dict/test-categories/{id} [delete]
func (h *API) HandleDeleteDictTestCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, service.CodeValidation, "id 非法")
		return
	}
	a, _ := middleware.FromGin(c)
	if err := h.Dict.Delete(c.Request.Context(), a, uint(id)); err != nil {
		writeDictTestCategoryError(c, err)
		return
	}
	OK(c, nil)
}

func writeDictTestCategoryError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrNotFound):
		HTTPError(c, http.StatusNotFound, "分类不存在")
	case errors.Is(err, service.ErrConflict):
		Fail(c, service.CodeConflict, "分类编码已存在")
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}