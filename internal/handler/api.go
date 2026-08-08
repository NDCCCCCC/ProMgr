// Package handler — api.go 定义 API 聚合根与构造器。
package handler

import (
	"github.com/CPIC/promgr/internal/service/attachment"
	"github.com/CPIC/promgr/internal/service/auth"
	"github.com/CPIC/promgr/internal/service/batch"
	"github.com/CPIC/promgr/internal/service/board"
	"github.com/CPIC/promgr/internal/service/columnscheme"
	"github.com/CPIC/promgr/internal/service/dict"
	"github.com/CPIC/promgr/internal/service/material"
	"github.com/CPIC/promgr/internal/service/ncr"
	"github.com/CPIC/promgr/internal/service/product"
	"github.com/CPIC/promgr/internal/service/testparam"
	"github.com/CPIC/promgr/internal/service/testrecord"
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
	Auth         *auth.Service
	Product      *product.Service
	Batch        *batch.Service
	Board        *BoardAggregate
	Material     *material.Service       // Phase 4 append（D-27：仅 append）
	ColumnScheme *columnscheme.Service   // Phase 4 append（D-27：仅 append）
	Attachment   *attachment.Service     // Phase 4 04-03 append（D-27：仅 append）
	TestParam    *testparam.Service      // Phase 3 append（仅 append）
	Dict         *dict.Service           // Phase 3 append（仅 append）
	TestRecord   *testrecord.Service     // Phase 3 03-02 append（仅 append）
	Ncr          *ncr.Service            // Phase 5 NCR append（仅 append）
}

// NewAPI 构造 API 聚合根。
//
// Phase 4 append：materialSvc / columnSchemeSvc / attachmentSvc 追加在末尾（D-27：不改 Phase 1/2 参数顺序）。
// Phase 3 append：testParamSvc / dictSvc 再追加在末尾。
// Phase 3 03-02 append：testRecordSvc 再追加在末尾。
// router_test.go 用 nil 兼容路径仍保留（构造时 nil-safe，handler 不被路由挂载即可）。
func NewAPI(
	authSvc *auth.Service,
	productSvc *product.Service,
	batchSvc *batch.Service,
	boardAgg *BoardAggregate,
	materialSvc *material.Service,
	columnSchemeSvc *columnscheme.Service,
	attachmentSvc *attachment.Service,
	testParamSvc *testparam.Service,
	dictSvc *dict.Service,
	testRecordSvc *testrecord.Service,
	ncrSvc *ncr.Service,
) *API {
	return &API{
		Auth:         authSvc,
		Product:      productSvc,
		Batch:        batchSvc,
		Board:        boardAgg,
		Material:     materialSvc,
		ColumnScheme: columnSchemeSvc,
		Attachment:   attachmentSvc,
		TestParam:    testParamSvc,
		Dict:         dictSvc,
		TestRecord:   testRecordSvc,
		Ncr:          ncrSvc,
	}
}
