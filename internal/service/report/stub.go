// Package report 承载报告模板 / 报告实例的业务用例层（Phase 6 06-02a 完整实装）。
//
// Service 是报告域的聚合根，业务方法分散在本包的多个 sibling 文件中：
//   - template.go    模板 CRUD + SHA-256 版本链（D-08 soft-disable + 子版本 ParentID）
//   - instance.go    报告实例生命周期 + GenerateForBatch（按批次套模板生成）
//   - render.go      server-side text/template HTML 预览（Q4 approved，auto-escape 绑定数据）
//   - pdf.go         go-pdf/fpdf PDF 渲染（Noto Sans SC 字体 //go:embed + sync.Once 缓存）
//   - excel.go       xuri/excelize/v2 Excel 渲染（显式字体所有 cell + 重命名 sheet "Report"）
//   - autoreport.go  ReportServiceAdapter，把 *Service 适配为 jobs.ReportGenerator 接口
//
// 历史注记：本文件最初（06-01b）只是 type/constructor 占位，让 handler/api.go 的
// `*report.Service` 字段引用可以编译通过。06-02a 落地真实的 Service 业务方法时，
// 这些方法被写到上列 sibling 文件中（D-27 append-only：本文件保留 Service struct 与
// NewService 构造器，避免 main.go 的两处 NewService(db) 调用点失效）。
//
// 不变量：本包不得 import gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import "gorm.io/gorm"

// Service 是报告业务用例聚合根。
//
// 字段 db 由所有 sibling 文件中的业务方法共享（template.go / instance.go / render.go /
// pdf.go / excel.go 都通过 s.DB 读写 GORM）。pdf.go 中的字体 TTF 走包级 //go:embed +
// sync.Once 进程级缓存，不是 Service 实例字段。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
//
// 注意：本构造器在 main.go 被调用两次（reportTemplateSvc / reportInstanceSvc）—— 都返回
// 同一种 *Service；06-02a 选择不拆为两个独立 service 类型，因为模板与实例的生命周期
// 通过 GenerateForBatch 紧耦合（生成实例必须读模板），单 service 让事务边界更清晰。
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }
