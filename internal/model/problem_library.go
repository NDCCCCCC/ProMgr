package model

type ProblemLibrary struct {
	BaseModel
	NcrID          uint   `gorm:"not null;uniqueIndex:idx_problem_library_ncr" json:"ncr_id"`
	DefectCode     string `gorm:"type:varchar(64);index:idx_problem_library_defect" json:"defect_code"`
	Severity       string `gorm:"type:varchar(16)" json:"severity"`
	RootCausesJSON string `gorm:"type:text;not null" json:"root_causes_json"`
	PCASummary     string `gorm:"type:text" json:"pca_summary"`
	Ncr            *Ncr   `gorm:"foreignKey:NcrID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"ncr,omitempty"`
}

func (ProblemLibrary) TableName() string { return "problem_library" }
