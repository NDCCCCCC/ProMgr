package model

import "time"

// Lifecycle 是物料生命周期枚举。
//
// **必须包含 LTB**（STATE.md 架构不变量 #6 / 术语修正）：
//
//	mass_production 量产中 —— 正常供货
//	nrnd            NRND (Not Recommended for New Designs) —— 不推荐用于新设计
//	ltb             LTB (Last Time Buy) —— **最后一次采购窗口**，过期即断供
//	eol             EOL (End of Life) —— 已停产
//
// LTB 是制造业物料管理里最有价值的预警状态：它是「还来得及备料」与
// 「已经来不及」之间唯一的窗口期，遗漏这一态等于丢掉了物料风险预警的核心场景。
type Lifecycle string

const (
	LifecycleMassProduction Lifecycle = "mass_production"
	LifecycleNRND           Lifecycle = "nrnd"
	LifecycleLTB            Lifecycle = "ltb"
	LifecycleEOL            Lifecycle = "eol"
)

// AllLifecycles 是全部生命周期状态，按风险递增顺序排列。
var AllLifecycles = []Lifecycle{
	LifecycleMassProduction,
	LifecycleNRND,
	LifecycleLTB,
	LifecycleEOL,
}

// Material 是物料主数据。
type Material struct {
	BaseModel
	Code         string     `gorm:"type:varchar(64);not null;uniqueIndex:idx_material_code" json:"code"`
	Name         string     `gorm:"type:varchar(128);not null" json:"name"`
	Category     string     `gorm:"type:varchar(64);index:idx_material_category" json:"category"`
	Spec         string     `gorm:"type:text" json:"spec"`
	Unit         string     `gorm:"type:varchar(16)" json:"unit"`
	Manufacturer string     `gorm:"type:varchar(128);index:idx_material_manufacturer" json:"manufacturer"`
	Lifecycle    Lifecycle  `gorm:"type:varchar(24);not null;default:mass_production;index:idx_material_lifecycle" json:"lifecycle"`
	LtbDeadline  *time.Time `json:"ltb_deadline"` // LTB 状态下的最后采购截止日，风险预警依据
	EolDate      *time.Time `json:"eol_date"`
	RohsCompliant bool      `gorm:"not null;default:true" json:"rohs_compliant"`
	Remark       string     `gorm:"type:text" json:"remark"`

	Products string `gorm:"type:text" json:"products"` // 关联产品型号快照，应用层 JSON 编解码
}

func (Material) TableName() string { return "materials" }

// Supplier 是供应商主数据。
type Supplier struct {
	BaseModel
	Code        string `gorm:"type:varchar(64);not null;uniqueIndex:idx_supplier_code" json:"code"`
	Name        string `gorm:"type:varchar(128);not null" json:"name"`
	Contact     string `gorm:"type:varchar(64)" json:"contact"`
	Phone       string `gorm:"type:varchar(32)" json:"phone"`
	Email       string `gorm:"type:varchar(128)" json:"email"`
	QualityRank string `gorm:"type:varchar(16)" json:"quality_rank"`
	IsAVL       bool   `gorm:"column:is_avl;not null;default:false" json:"is_avl"` // AVL = Approved Vendor List
	Remark      string `gorm:"type:text" json:"remark"`
}

func (Supplier) TableName() string { return "suppliers" }

// MaterialSupplier 是「物料 × 供应商」的多对多关系（含供货属性）。
type MaterialSupplier struct {
	BaseModel
	MaterialID uint     `gorm:"not null;uniqueIndex:idx_material_supplier,priority:1" json:"material_id"`
	SupplierID uint     `gorm:"not null;uniqueIndex:idx_material_supplier,priority:2" json:"supplier_id"`
	SupplierPN string   `gorm:"type:varchar(64)" json:"supplier_pn"`
	LeadTime   int      `gorm:"not null;default:0" json:"lead_time"` // 交期（天）
	MOQ        int      `gorm:"column:moq;not null;default:0" json:"moq"`
	Price      *float64 `json:"price"`
	IsPrimary  bool     `gorm:"not null;default:false" json:"is_primary"`

	Material *Material `gorm:"foreignKey:MaterialID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"material,omitempty"`
	Supplier *Supplier `gorm:"foreignKey:SupplierID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"supplier,omitempty"`
}

func (MaterialSupplier) TableName() string { return "material_suppliers" }

// AltType 是替代料类型枚举。
type AltType string

const (
	AltTypeFull      AltType = "full"      // 完全替代
	AltTypeCondition AltType = "condition" // 有条件替代
	AltTypeOneWay    AltType = "one_way"   // 单向替代
)

// MaterialAlt 是替代料关系（A 可被 B 替代）。
type MaterialAlt struct {
	BaseModel
	MaterialID    uint    `gorm:"not null;uniqueIndex:idx_material_alt,priority:1" json:"material_id"`
	AltMaterialID uint    `gorm:"not null;uniqueIndex:idx_material_alt,priority:2" json:"alt_material_id"`
	AltType       AltType `gorm:"type:varchar(16);not null;default:full" json:"alt_type"`
	Condition     string  `gorm:"type:text" json:"condition"`
	Verified      bool    `gorm:"not null;default:false" json:"verified"`

	Material    *Material `gorm:"foreignKey:MaterialID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"material,omitempty"`
	AltMaterial *Material `gorm:"foreignKey:AltMaterialID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"alt_material,omitempty"`
}

func (MaterialAlt) TableName() string { return "material_alts" }
