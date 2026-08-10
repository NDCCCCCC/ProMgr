// Package handler — user.go 提供 GET /api/v1/users 的 HTTP 边界（8D 小组/负责人 picker）。
//
// 业务逻辑委托 internal/service/auth.Service.ListUsers（auth.Service 已拥有 User-model 读取
// 通道：Login/Me 都通过它），本文件只做参数解析 + service 调用 + DTO 序列化。
// RBAC：复用 model.PermUserRead（与 /me 同款）—— 不新增 perm code，admin/tester/viewer 全员
// 已持有 user:read（8D 选小组成员是 tester 的常规 NCR 操作）。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/auth"
)

// userDTO 是 GET /users 的 JSON 序列化层。
//
// **CRITICAL：故意不映射 PasswordHash**。model.User.PasswordHash 已有 `json:"-"`，
// 这里再剥一遍是 defense-in-depth（任何未来误加 json tag 也不会泄露 hash），同时与
// product.go 的 DTO 模式一致（显式 DTO 而非直接序列化 model）。
type userDTO struct {
	ID          uint             `json:"id"`
	Username    string           `json:"username"`
	DisplayName string           `json:"display_name"`
	Email       string           `json:"email"`
	Role        model.Role       `json:"role"`
	Status      model.UserStatus `json:"status"`
}

func toUserDTO(u *model.User) userDTO {
	return userDTO{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Email:       u.Email,
		Role:        u.Role,
		Status:      u.Status,
	}
}

// HandleListUsers GET /api/v1/users
//
// @Summary    列出用户（8D 小组/负责人 picker）
// @Tags       Users
// @Security   BearerAuth
// @Produce    json
// @Param      role    query     string  false  "按角色过滤（admin|tester|viewer）"
// @Param      status  query     string  false  "传 'active' 仅返回启用账号"
// @Success    200     {object}  Envelope{data=object{items=[]userDTO}}
// @Failure    500     {object}  APIError  "内部错误"
// @Router     /users [get]
func (h *API) HandleListUsers(c *gin.Context) {
	filter := auth.ListUsersFilter{}
	if role := c.Query("role"); role != "" {
		filter.Role = model.Role(role)
	}
	if c.Query("status") == "active" {
		filter.ActiveOnly = true
	}

	users, err := h.Auth.ListUsers(c.Request.Context(), filter)
	if err != nil {
		HTTPError(c, http.StatusInternalServerError, "internal error")
		return
	}
	dtos := make([]userDTO, len(users))
	for i := range users {
		dtos[i] = toUserDTO(&users[i])
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{"items": dtos}})
}
