package model

// ColumnScheme 是「用户自定义列方案」（D-09/D-10）。
//
// 与 users 表 1:N，独立表而非 users JSON inline —— 理由（D-09）：
//   - JSON inline 在 users 表会让 users 文档越用越胖，并发写有锁竞争；
//   - 独立表加 (user_id, scope, name) 复合唯一索引，查询更直接。
//
// scope 字段预留（本期只用 "material"，未来可扩 test_record / batch 等列方案页）。
// ownership 严格 user-scoped：service 层校 scheme.UserID == actor.UserID（D-22，
// admin 不豁免，T-ELEV 缓解）。
type ColumnScheme struct {
	BaseModel
	UserID      uint   `gorm:"not null;uniqueIndex:idx_cs_user_scope_name,priority:1" json:"user_id"`
	Scope       string `gorm:"type:varchar(32);not null;uniqueIndex:idx_cs_user_scope_name,priority:2" json:"scope"`
	Name        string `gorm:"type:varchar(64);not null;uniqueIndex:idx_cs_user_scope_name,priority:3" json:"name"`
	ColumnsJSON string `gorm:"type:text;not null" json:"columns_json"`
	IsDefault   bool   `gorm:"not null;default:false" json:"is_default"`
}

// TableName 显式指定表名（D-09）。
func (ColumnScheme) TableName() string { return "user_column_schemes" }
