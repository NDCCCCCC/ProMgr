package model

// BizType 是附件挂载的业务实体类型（扁平多态的判别列）。
type BizType string

const (
	BizTypeTestTask   BizType = "test_task"
	BizTypeTestRecord BizType = "test_record"
	BizTypeNcr        BizType = "ncr"
	BizTypeNcrStep    BizType = "ncr_step"
	BizTypeMaterial   BizType = "material"
	BizTypeReport     BizType = "report"
	BizTypeBatch      BizType = "batch"
)

// Attachment 是通用附件表，采用**扁平多态**：biz_type + biz_id + 复合索引（D-05）。
//
// 刻意 **不使用** GORM 的 `polymorphic:` 标签：
//   - polymorphic 标签只在「一对多预加载」场景可用，跨多张主表的通用附件查询支持很差；
//   - 扁平列 + 复合索引让「查某工单的全部附件」退化成一次索引扫描，SQL 直观可讲；
//   - 代价是建不了 DB 级外键，由 service 层在事务内校验 biz_id 存在性。
type Attachment struct {
	BaseModel
	BizType      BizType `gorm:"type:varchar(32);not null;index:idx_attachment_biz,priority:1" json:"biz_type"`
	BizID        uint    `gorm:"not null;index:idx_attachment_biz,priority:2" json:"biz_id"`
	FileName     string  `gorm:"type:varchar(255);not null" json:"file_name"`
	StoredPath   string  `gorm:"type:varchar(512);not null" json:"stored_path"`
	ContentType  string  `gorm:"type:varchar(128)" json:"content_type"`
	SizeBytes    int64   `gorm:"not null;default:0" json:"size_bytes"`
	Checksum     string  `gorm:"type:varchar(64)" json:"checksum"`
	UploadedByID *uint   `gorm:"index:idx_attachment_uploader" json:"uploaded_by_id"`

	UploadedBy *User `gorm:"foreignKey:UploadedByID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"uploaded_by,omitempty"`
}

func (Attachment) TableName() string { return "attachments" }
