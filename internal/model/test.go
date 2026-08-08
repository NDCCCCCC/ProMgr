package model

import "time"

// ParamType 是检验参数的数据类型枚举，决定动态表单渲染何种控件。
type ParamType string

const (
	ParamTypeNumber ParamType = "number" // 数值型，按 USL/LSL 自动判 OK/NG
	ParamTypeText   ParamType = "text"   // 文本型，人工判定
	ParamTypeEnum   ParamType = "enum"   // 枚举型，Options 给候选
	ParamTypeBool   ParamType = "bool"   // 布尔型，OK/NG 直判
)

// Judgement 是检验判定结果枚举。
type Judgement string

const (
	JudgementOK  Judgement = "OK"
	JudgementNG  Judgement = "NG"
	JudgementNA  Judgement = "NA"  // 不适用
	JudgementTBD Judgement = "TBD" // 待判定
)

// TestParam 是检验参数定义（动态表单的字段元数据）。
//
// USL/LSL（Upper/Lower Specification Limit）是数值型参数的判定上下限：
// 实测值落在 [LSL, USL] 内判 OK，否则判 NG。
type TestParam struct {
	BaseModel
	ProductID *uint     `gorm:"index:idx_test_param_product" json:"product_id"`
	Code      string    `gorm:"type:varchar(64);not null;index:idx_test_param_code" json:"code"`
	Name      string    `gorm:"type:varchar(128);not null" json:"name"`
	ParamType ParamType `gorm:"type:varchar(16);not null;default:number" json:"param_type"`
	Unit      string    `gorm:"type:varchar(32)" json:"unit"`
	USL       *float64  `gorm:"column:usl" json:"usl"`
	LSL       *float64  `gorm:"column:lsl" json:"lsl"`
	Target    *float64  `json:"target"`
	Options   string    `gorm:"type:text" json:"options"` // enum 型的候选值，应用层 JSON 编解码
	Required  bool      `gorm:"not null;default:true" json:"required"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`

	Product *Product `gorm:"foreignKey:ProductID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"product,omitempty"`
}

func (TestParam) TableName() string { return "test_params" }

// TestRecord 是一次检验上报（一张工单可多次上报）。
//
// Result 是整单判定：任一 item 判 NG 则整单 NG（一键生成异常单的触发点）。
type TestRecord struct {
	BaseModel
	TaskID     uint      `gorm:"not null;index:idx_test_record_task" json:"task_id"`
	BatchID    uint      `gorm:"not null;index:idx_test_record_batch" json:"batch_id"`
	SampleNo   string    `gorm:"type:varchar(64)" json:"sample_no"`
	Result     Judgement `gorm:"type:varchar(8);not null;default:TBD;index:idx_test_record_result" json:"result"`
	Remark     string    `gorm:"type:text" json:"remark"`
	TestedByID *uint      `gorm:"index:idx_test_record_tester" json:"tested_by_id"`
	TestedAt   time.Time  `gorm:"index:idx_test_record_tested_at" json:"tested_at"`
	LockedAt   *time.Time `gorm:"index:idx_test_record_locked" json:"locked_at"`

	Task     *TestTask `gorm:"foreignKey:TaskID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"task,omitempty"`
	Batch    *Batch    `gorm:"foreignKey:BatchID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"batch,omitempty"`
	TestedBy *User     `gorm:"foreignKey:TestedByID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"tested_by,omitempty"`
}

func (TestRecord) TableName() string { return "test_records" }

// TestRecordItem 是单个参数的实测值与判定结果。
type TestRecordItem struct {
	BaseModel
	RecordID    uint      `gorm:"not null;index:idx_test_record_item_record" json:"record_id"`
	ParamID     uint      `gorm:"not null;index:idx_test_record_item_param" json:"param_id"`
	ValueNum    *float64  `json:"value_num"`
	ValueText   string    `gorm:"type:text" json:"value_text"`
	Judgement   Judgement `gorm:"type:varchar(8);not null;default:TBD;index:idx_test_record_item_judgement" json:"judgement"`
	DefectCode  string    `gorm:"type:varchar(64);index:idx_test_record_item_defect" json:"defect_code"`
	DefectNote  string    `gorm:"type:text" json:"defect_note"`
	SnapshotUSL *float64  `gorm:"column:snapshot_usl" json:"snapshot_usl"` // 判定时的规格快照，规格变更不影响历史判定
	SnapshotLSL *float64  `gorm:"column:snapshot_lsl" json:"snapshot_lsl"`

	Record *TestRecord `gorm:"foreignKey:RecordID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"record,omitempty"`
	Param  *TestParam  `gorm:"foreignKey:ParamID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"param,omitempty"`
}

func (TestRecordItem) TableName() string { return "test_record_items" }
