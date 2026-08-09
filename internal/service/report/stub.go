// Package report 承载报告模板 / 报告实例的业务用例层（Phase 6 06-02a 完整实装）。
//
// **06-01b stub 状态**：本文件仅放 type/constructor 占位，让 handler/api.go 的
// `*report.Service` 字段引用可以编译通过。06-02a 落地时把真实的 Service 业务方法
// （CreateTemplate / RenderHTML / ExportPDF / ExportExcel / ListInstances 等）写到
// 本目录下独立的 template.go / render.go / pdf.go / excel.go / instance.go 文件中，
// 并覆盖本 stub.go 的占位实现 —— 当前 Service 是空 struct，没有任何业务方法。
//
// 不变量：本包不得 import gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import "gorm.io/gorm"

// Service 是报告业务用例聚合根占位（06-02a 实装）。
//
// 06-01b 阶段：字段仅 db；06-02a 会加入 fontPath、template render deps 等。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。06-01b 阶段：只接 db 参数；06-02a 会扩展签名（如 fontPath）。
//
// 注意：本构造器在 06-01b 被 main.go 调用两次（reportTemplateSvc / reportInstanceSvc）——
// 06-02a 决定是否拆为两个独立 service 类型时再调整。当前都返回同一种 *Service。
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }
