// Package handler — api.go 定义 API 聚合根与构造器。
package handler

import (
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/batch"
	"github.com/CPIC/promgr/internal/service/product"
)

// API 是所有 HTTP handler 的聚合根。
type API struct {
	Auth    *auth.Service
	Product *product.Service
	Batch   *batch.Service
}

// NewAPI 构造 API 聚合根。
func NewAPI(authSvc *auth.Service, productSvc *product.Service, batchSvc *batch.Service) *API {
	return &API{Auth: authSvc, Product: productSvc, Batch: batchSvc}
}