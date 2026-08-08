// Package handler — auth.go 提供 /auth/login + /me 两个端点的 HTTP 边界。
//
// 业务逻辑（bcrypt 校验、JWT 签发、用户/权限查询）全部委托给
// internal/service/auth.Service 与 internal/service/auth.MeInfo；
// 本文件只做：参数解析 + service 调用 + 信封序列化。
package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/auth"
)

// loginRequest 是 POST /api/v1/auth/login 的 JSON 入参。
type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// loginResponse 是登录成功时的 data 字段。
type loginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
	UserID    uint   `json:"user_id"`
	Role      string `json:"role"`
}

// HandleLogin POST /api/v1/auth/login
//
// @Summary    用户名密码登录
// @Description 校验用户名密码后返回 24h JWT
// @Tags       Auth
// @Accept     json
// @Produce    json
// @Param      body  body      loginRequest  true  "登录入参"
// @Success    200   {object}  Envelope{data=loginResponse}
// @Failure    200   {object}  APIError  "业务错误（code 非 0，例如 10001 未登录态）"
// @Failure    401   {object}  APIError  "用户名或密码错误"
// @Router     /auth/login [post]
func (h *API) HandleLogin(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
		return
	}

	res, err := h.Auth.Login(c.Request.Context(), auth.LoginInput{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, auth.ErrBadCredentials) {
			c.JSON(http.StatusUnauthorized, APIError{
				Code:    service.CodeUnauthorized,
				Message: "用户名或密码错误",
			})
			return
		}
		if errors.Is(err, service.ErrValidation) {
			FailWithData(c, service.CodeValidation, err.Error(), nil)
			return
		}
		HTTPError(c, http.StatusInternalServerError, "login failed")
		return
	}

	OK(c, loginResponse{
		Token:     res.Token,
		ExpiresIn: res.ExpiresIn,
		UserID:    res.UserID,
		Role:      string(res.Role),
	})
}

// HandleMe GET /api/v1/me
//
// @Summary    获取当前用户信息与权限码
// @Description 需 Bearer token；返回 user_id / role / perms[]
// @Tags       Auth
// @Produce    json
// @Security   BearerAuth
// @Success    200  {object}  Envelope{data=auth.MeInfo}
// @Failure    401  {object}  APIError  "未登录 / token 无效"
// @Router     /me [get]
func (h *API) HandleMe(c *gin.Context) {
	uid, ok := c.Get("user_id")
	if !ok {
		HTTPError(c, http.StatusUnauthorized, "未登录")
		return
	}
	userID, _ := uid.(uint)
	if userID == 0 {
		HTTPError(c, http.StatusUnauthorized, "未登录")
		return
	}

	me, err := h.Auth.Me(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrUnauthorized) {
			c.JSON(http.StatusUnauthorized, APIError{
				Code:    service.CodeUnauthorized,
				Message: "未登录或登录已过期",
			})
			return
		}
		HTTPError(c, http.StatusInternalServerError, "me failed")
		return
	}
	OK(c, me)
}