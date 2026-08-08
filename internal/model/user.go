package model

// Role 是系统角色枚举（D-02 字符串枚举 + Go 常量）。
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleTester Role = "tester"
	RoleViewer Role = "viewer"
)

// UserStatus 是账号状态枚举。停用走显式 status，不用软删除（D-03）。
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
)

// User 是系统用户。密码只存 bcrypt 哈希，绝不存明文。
//
// seed 阶段用 bcrypt.MinCost 加速演示启动；生产路径用 bcrypt.DefaultCost。
type User struct {
	BaseModel
	Username     string     `gorm:"type:varchar(64);not null;uniqueIndex:idx_user_username" json:"username"`
	PasswordHash string     `gorm:"type:varchar(128);not null" json:"-"`
	DisplayName  string     `gorm:"type:varchar(64);not null" json:"display_name"`
	Email        string     `gorm:"type:varchar(128)" json:"email"`
	Role         Role       `gorm:"type:varchar(16);not null;index:idx_user_role" json:"role"`
	Status       UserStatus `gorm:"type:varchar(16);not null;default:active;index:idx_user_status" json:"status"`
}

// TableName 固定表名，避免 GORM 复数化规则在未来变更时影响存量库。
func (User) TableName() string { return "users" }
