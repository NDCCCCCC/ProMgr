// Package materialimport 承载物料 Excel 导入的业务用例层（Phase 6 06-03a 完整实装）。
//
// **06-01b stub 状态**：本文件仅放 type/constructor 占位，让 handler/api.go 的
// `*importSvc.Service` / `*importSvc.Hub` 字段引用可以编译通过。06-03a 落地时把
// 真实业务方法（ImportMaterials / GetJob / StreamProgress / BuildFailureReport）写到
// 本目录下独立的 material.go / hub.go / failure_report.go 文件中，并覆盖本 stub.go
// 的占位实现。
//
// 包名说明：directory 是 `internal/service/import/` 但 Go 关键字 `import` 不能做包名，
// 所以本包命名 `materialimport`，外部引用统一用 alias `importSvc`（与 main.go / api.go 一致）。
//
// 不变量：本包不得 import gin/net/http（架构不变量 #4）。
package materialimport

import "gorm.io/gorm"

// Service 是物料导入业务用例聚合根占位（06-03a 实装）。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。06-01b 阶段：只接 db 参数；06-03a 会扩展（如 maxRows / hub 注入）。
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// Hub 是 SSE pub/sub 中心占位（06-03a 实装）。
//
// 真实实现（RESEARCH §Pattern 6）：
//   - mu sync.RWMutex
//   - subs map[uint][]chan ProgressEvent
//   - Subscribe(jobID) / Unsubscribe(jobID, ch) / Publish(jobID, ev)
//   - buffered chan cap=64 + select-drop 慢订阅者
//
// 06-01b 阶段：Hub 是空 struct，没有方法 —— handler/import.go 的 SSE 端点会写
// Content-Type 头然后 return（HTTP 200 + 空 body），不实际订阅任何 channel。
type Hub struct{}

// NewHub 构造 Hub。06-01b 阶段：返回空 struct；06-03a 落地时初始化内部 map + mutex。
func NewHub() *Hub { return &Hub{} }
