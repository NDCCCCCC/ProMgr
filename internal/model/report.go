package model

import "time"

// ReportType 是报告类型枚举。
type ReportType string

const (
	ReportTypeTest ReportType = "test" // 测试报告
	ReportTypeNcr  ReportType = "ncr"  // 8D 报告
	ReportTypeGate ReportType = "gate" // 阶段门评审报告
)

// ReportFormat 是报告输出格式枚举。
type ReportFormat string

const (
	ReportFormatPDF   ReportFormat = "pdf"
	ReportFormatExcel ReportFormat = "xlsx"
	ReportFormatHTML  ReportFormat = "html"
)

// ReportTemplate 是报告模板。
//
// **Phase 6 字段预留（D-08）** —— Version / ParentID / TemplateHash 三列现在就建，
// 是为「报告模板版本 diff」打底：改模板时不覆盖旧版，而是插一条 ParentID 指向前一版的新行，
// TemplateHash 用于快速判断内容是否真的变了。Phase 1 只落列，UI 在 Phase 6 实现。
// 现在建列的原因：SQLite 上给有数据的表加列虽可行，但改类型/加约束要重建表，成本高。
type ReportTemplate struct {
	BaseModel
	Code    string       `gorm:"type:varchar(64);not null;index:idx_report_template_code" json:"code"`
	Name    string       `gorm:"type:varchar(128);not null" json:"name"`
	Type    ReportType   `gorm:"type:varchar(16);not null;default:test;index:idx_report_template_type" json:"type"`
	Format  ReportFormat `gorm:"type:varchar(16);not null;default:pdf" json:"format"`
	Content string       `gorm:"type:text" json:"content"` // 模板正文（占位符语法）
	Enabled bool         `gorm:"not null;default:true" json:"enabled"`

	// —— Phase 6 预留字段（D-08）——
	Version      int    `gorm:"not null;default:1;index:idx_report_template_version" json:"version"`
	ParentID     *uint  `gorm:"index:idx_report_template_parent" json:"parent_id"`
	TemplateHash string `gorm:"type:varchar(64);index:idx_report_template_hash" json:"template_hash"`
}

func (ReportTemplate) TableName() string { return "report_templates" }

// ReportInstance 是一次报告生成实例。
//
// **Phase 6 字段预留（D-09）** —— Charts 列记录生成报告时嵌入了哪些图表规范。
// 刻意用 `type:text` + 应用层 encoding/json，而不是 GORM 的 `serializer:json`：
// MVP 阶段图表规范的形状还会变，应用层显式编解码比 ORM 隐式序列化更好控制与调试，
// 也避免把 GORM serializer 的版本行为写进存量数据。
type ReportInstance struct {
	BaseModel
	TemplateID    uint         `gorm:"not null;index:idx_report_instance_template" json:"template_id"`
	BatchID       *uint        `gorm:"index:idx_report_instance_batch" json:"batch_id"`
	NcrID         *uint        `gorm:"index:idx_report_instance_ncr" json:"ncr_id"`
	Title         string       `gorm:"type:varchar(255);not null" json:"title"`
	Format        ReportFormat `gorm:"type:varchar(16);not null;default:pdf" json:"format"`
	FilePath      string       `gorm:"type:varchar(512)" json:"file_path"`
	GeneratedByID *uint        `gorm:"index:idx_report_instance_generator" json:"generated_by_id"`
	GeneratedAt   time.Time    `gorm:"index:idx_report_instance_generated_at" json:"generated_at"`

	// —— Phase 6 预留字段（D-09）——
	// 图表规范 JSON，形如 {"chart1":{"type":"pareto","source":"ncr_defect"}}
	Charts string `gorm:"type:text" json:"charts"`

	Template    *ReportTemplate `gorm:"foreignKey:TemplateID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"template,omitempty"`
	Batch       *Batch          `gorm:"foreignKey:BatchID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"batch,omitempty"`
	Ncr         *Ncr            `gorm:"foreignKey:NcrID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"ncr,omitempty"`
	GeneratedBy *User           `gorm:"foreignKey:GeneratedByID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"generated_by,omitempty"`
}

func (ReportInstance) TableName() string { return "report_instances" }
