// Package sync 承载外部系统同步（Mock ERP/MES）的业务用例层（Phase 6 06-03b 完整实装）。
//
// **06-01b stub 状态**：本文件仅放 type/constructor 占位，让 handler/api.go 的
// `*sync.Service` 字段引用可以编译通过。06-03b 落地时把真实业务方法
// （ListConfigs / CreateConfig / UpdateConfig / Run / RetryLog）写到本目录下独立的
// config.go / mock.go / retry.go 文件中，并覆盖本 stub.go 的占位实现。
//
// 不变量：本包不得 import gin/net/http（架构不变量 #4）。
package sync

import "gorm.io/gorm"

// Service 是外部系统集成业务用例聚合根占位（06-03b 实装）。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。06-01b 阶段：只接 db 参数；06-03b 会扩展（如 mockDelay 注入）。
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }
