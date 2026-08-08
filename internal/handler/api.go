// Package handler — api.go 定义 API 聚合根与构造器。
package handler

import (
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/batch"
	"github.com/CPIC/promgr/internal/service/board"
	"github.com/CPIC/promgr/internal/service/product"
)

// BoardAggregate 把 board 包的三个 service 聚合成一个字段，
// 方便 API struct 单点挂载、main.go 单点装配。
//
// 字段都为指针是为了让 handler 内 `h.Board.Board.GetBoard(...)` 调用链天然 nil-safe
// （main.go 必须显式装配三个 service）。
type BoardAggregate struct {
	Board  *board.BoardService
	Column *board.ColumnService
	Task   *board.TaskService
}

// API 是所有 HTTP handler 的聚合根。
type API struct {
	Auth    *auth.Service
	Product *product.Service
	Batch   *batch.Service
	Board   *BoardAggregate
}

// NewAPI 构造 API 聚合根。
//
// Phase 2 起 board 参数必填；Phase 1 兼容路径（router_test.go 传 nil）保留 nil-check。
func NewAPI(authSvc *auth.Service, productSvc *product.Service, batchSvc *batch.Service, boardAgg *BoardAggregate) *API {
	return &API{
		Auth:    authSvc,
		Product: productSvc,
		Batch:   batchSvc,
		Board:   boardAgg,
	}
}
