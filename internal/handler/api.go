// Package handler — api.go 定义 API 聚合根与构造器。
//
// 01-02 引入：把 Auth Service 注入 API；handler 各端点只通过 h.Auth / h.Xxx 调 service。
// 后续阶段（01-03/03/05）补 ProductSvc / BatchSvc / NcrSvc 等字段。
package handler

import (
	"github.com/CPIC/promgr/internal/service/auth"
)

// API 是所有 HTTP handler 的聚合根。
type API struct {
	Auth *auth.Service
	// 01-03 补：Product *product.Service
	// Phase 3：Board / Test
	// Phase 5：NCR
	// Phase 6：Report
}

// NewAPI 构造 API 聚合根。
func NewAPI(authSvc *auth.Service) *API {
	return &API{Auth: authSvc}
}