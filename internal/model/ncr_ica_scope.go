package model

import "time"

type NcrIcaSegment string

const (
	IcaSegmentStock   NcrIcaSegment = "stock"
	IcaSegmentWip     NcrIcaSegment = "wip"
	IcaSegmentShipped NcrIcaSegment = "shipped"
	IcaSegmentPostPca NcrIcaSegment = "post_pca"
)

type NcrIcaAction string

const (
	IcaActionRework       NcrIcaAction = "rework"
	IcaActionReworkSelect NcrIcaAction = "rework_select"
	IcaActionUseAsIs      NcrIcaAction = "use_as_is"
	IcaActionScrap        NcrIcaAction = "scrap"
	IcaActionReturn       NcrIcaAction = "return"
)

type NcrIcaScope struct {
	BaseModel
	NcrID       uint          `gorm:"not null;index:idx_ncr_ica_scope_ncr" json:"ncr_id"`
	Segment     NcrIcaSegment `gorm:"type:varchar(16);not null;index:idx_ncr_ica_scope_segment" json:"segment"`
	Qty         int           `gorm:"not null" json:"qty"`
	Action      NcrIcaAction  `gorm:"type:varchar(16);not null" json:"action"`
	EffectiveAt time.Time     `json:"effective_at"`
	Note        string        `gorm:"type:text" json:"note"`
	Ncr         *Ncr         `gorm:"foreignKey:NcrID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"ncr,omitempty"`
}

func (NcrIcaScope) TableName() string { return "ncr_ica_scopes" }
