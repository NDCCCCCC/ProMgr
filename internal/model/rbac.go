package model

// 权限码常量（D-10）。权限码入库，运行时中间件 RequirePerm 查表判权。
//
// Phase 1 只落 8 个基础码；后续阶段（看板 / 检验 / NCR / 物料 / 报表）按需扩展。
const (
	PermUserRead          = "user:read"
	PermUserWrite         = "user:write"
	PermProductRead       = "product:read"
	PermProductWrite      = "product:write"
	PermProductDeactivate = "product:deactivate"
	PermBatchRead         = "batch:read"
	PermBatchWrite        = "batch:write"
	PermBatchDetail       = "batch:detail"
)

// AllPermCodes 是 Phase 1 的全量权限码清单，seed 与测试共用同一份真相源。
var AllPermCodes = []string{
	PermUserRead,
	PermUserWrite,
	PermProductRead,
	PermProductWrite,
	PermProductDeactivate,
	PermBatchRead,
	PermBatchWrite,
	PermBatchDetail,
}

// Permission 是权限码字典表。
type Permission struct {
	BaseModel
	Code        string `gorm:"type:varchar(64);not null;uniqueIndex:idx_permission_code" json:"code"`
	Description string `gorm:"type:varchar(128)" json:"description"`
}

func (Permission) TableName() string { return "permissions" }

// RolePermission 是「角色 → 权限码」映射表。
//
// v1 不做运行时改权：启动时载入 sync.Map 缓存，role/perm 变更需重启（D-10）。
type RolePermission struct {
	BaseModel
	Role     Role   `gorm:"type:varchar(16);not null;uniqueIndex:idx_role_perm,priority:1" json:"role"`
	PermCode string `gorm:"type:varchar(64);not null;uniqueIndex:idx_role_perm,priority:2" json:"perm_code"`
}

func (RolePermission) TableName() string { return "role_permissions" }

// RolePermissionMatrix 是 Phase 1 锁定的角色权限矩阵，seed 与 RBAC 测试共用。
//
//	admin  — 全部 8 个权限码
//	tester — 业务 CRUD（产品/批次读写 + 批次详情 + 用户读）
//	viewer — 只读（产品读 / 批次读 / 批次详情 / 用户读）
var RolePermissionMatrix = map[Role][]string{
	RoleAdmin: AllPermCodes,
	RoleTester: {
		PermUserRead,
		PermProductRead,
		PermProductWrite,
		PermBatchRead,
		PermBatchWrite,
		PermBatchDetail,
	},
	RoleViewer: {
		PermUserRead,
		PermProductRead,
		PermBatchRead,
		PermBatchDetail,
	},
}
