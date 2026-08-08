package model

// ProductStatus 是产品型号状态（D-22）。
//
// 停用后 service 拒绝在该 Product 下创建新批次（返 ErrProductInactive），
// 但存量批次/工单/检验仍可读、报表不过滤 —— 「为什么停」本身是质量证据。
type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
)

// Product 是产品型号（对标禅道的「产品」）。
type Product struct {
	BaseModel
	Code        string        `gorm:"type:varchar(32);not null;uniqueIndex:idx_product_code" json:"code"`
	Name        string        `gorm:"type:varchar(128);not null" json:"name"`
	Category    string        `gorm:"type:varchar(64);index:idx_product_category" json:"category"`
	Description string        `gorm:"type:text" json:"description"`
	Status      ProductStatus `gorm:"type:varchar(16);not null;default:active;index:idx_product_status" json:"status"`
	OwnerID     *uint         `gorm:"index:idx_product_owner" json:"owner_id"`

	Owner *User `gorm:"foreignKey:OwnerID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"owner,omitempty"`
}

func (Product) TableName() string { return "products" }
