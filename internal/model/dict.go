package model

// DictDefectCategory 是不良类别字典（帕累托分析的分类维度）。
//
// ParentCode 支持两级分类：大类（如「外观不良」）→ 小类（如「划伤」「色差」）。
// Phase 7 的帕累托图默认按小类聚合，可下钻/上卷。
type DictDefectCategory struct {
	BaseModel
	Code       string `gorm:"type:varchar(64);not null;uniqueIndex:idx_dict_defect_code" json:"code"`
	Name       string `gorm:"type:varchar(128);not null" json:"name"`
	ParentCode string `gorm:"type:varchar(64);index:idx_dict_defect_parent" json:"parent_code"`
	Severity   string `gorm:"type:varchar(16)" json:"severity"`
	SortOrder  int    `gorm:"not null;default:0" json:"sort_order"`
	Enabled    bool   `gorm:"not null;default:true" json:"enabled"`
}

func (DictDefectCategory) TableName() string { return "dict_defect_categories" }

// DictTestCategory is the independent inspection-category dictionary. It is
// deliberately separate from DictDefectCategory: inspection taxonomy and NCR
// defect taxonomy have different owners and reporting semantics.
type DictTestCategory struct {
	BaseModel
	Code       string `gorm:"type:varchar(64);not null;uniqueIndex:idx_dict_test_category_code" json:"code"`
	Name       string `gorm:"type:varchar(128);not null" json:"name"`
	ParentCode string `gorm:"type:varchar(64);index:idx_dict_test_category_parent" json:"parent_code"`
	SortOrder  int    `gorm:"not null;default:0" json:"sort_order"`
	Enabled    bool   `gorm:"not null;default:true" json:"enabled"`
}

func (DictTestCategory) TableName() string { return "dict_test_categories" }

// DictStageGate 是阶段门字典（EVT/DVT/PVT/MP 的准入准出条件定义）。
type DictStageGate struct {
	BaseModel
	Stage        Stage  `gorm:"type:varchar(8);not null;uniqueIndex:idx_dict_stage_gate_stage" json:"stage"`
	Name         string `gorm:"type:varchar(128);not null" json:"name"`
	EntryCriteria string `gorm:"type:text" json:"entry_criteria"`
	ExitCriteria string `gorm:"type:text" json:"exit_criteria"`
	SortOrder    int    `gorm:"not null;default:0" json:"sort_order"`
	Enabled      bool   `gorm:"not null;default:true" json:"enabled"`
}

func (DictStageGate) TableName() string { return "dict_stage_gates" }
