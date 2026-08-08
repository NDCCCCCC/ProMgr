package model

import "time"

// Stage 是试制阶段门枚举（EVT → DVT → PVT → MP）。
//
// 制造业试制流程的阶段门，对应禅道的「迭代」概念：
//
//	EVT Engineering Validation Test  工程验证
//	DVT Design Validation Test       设计验证
//	PVT Production Validation Test   生产验证
//	MP  Mass Production              量产
type Stage string

const (
	StageEVT Stage = "EVT"
	StageDVT Stage = "DVT"
	StagePVT Stage = "PVT"
	StageMP  Stage = "MP"
)

// AllStages 是全部阶段门，按流程先后顺序排列。
var AllStages = []Stage{StageEVT, StageDVT, StagePVT, StageMP}

// BatchStatus 是试制批次状态枚举。
type BatchStatus string

const (
	BatchStatusPlanned   BatchStatus = "planned"
	BatchStatusRunning   BatchStatus = "running"
	BatchStatusCompleted BatchStatus = "completed"
	BatchStatusCancelled BatchStatus = "cancelled"
)

// Batch 是试制批次（对标禅道的「迭代」）。
//
// Code 生成规则「产品编号-阶段-序号」，如 PRJ001-EVT-01（D-23）：
// 允许手填（验全局唯一），未填则服务端按序号自增生成。
type Batch struct {
	BaseModel
	Code        string      `gorm:"type:varchar(64);not null;uniqueIndex:idx_batch_code" json:"code"`
	Name        string      `gorm:"type:varchar(128);not null" json:"name"`
	ProductID   uint        `gorm:"not null;index:idx_batch_product_stage_status,priority:1" json:"product_id"`
	Stage       Stage       `gorm:"type:varchar(8);not null;index:idx_batch_product_stage_status,priority:2" json:"stage"`
	Status      BatchStatus `gorm:"type:varchar(16);not null;default:planned;index:idx_batch_product_stage_status,priority:3" json:"status"`
	PlanStartAt *time.Time  `json:"plan_start_at"`
	PlanEndAt   *time.Time  `json:"plan_end_at"`
	OwnerID     *uint       `gorm:"index:idx_batch_owner" json:"owner_id"`
	PlanQty     int         `gorm:"not null;default:0" json:"plan_qty"`
	Remark      string      `gorm:"type:text" json:"remark"`

	Product *Product `gorm:"foreignKey:ProductID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"product,omitempty"`
	Owner   *User    `gorm:"foreignKey:OwnerID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"owner,omitempty"`
}

func (Batch) TableName() string { return "batches" }
