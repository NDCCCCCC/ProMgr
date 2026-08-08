package model

// 权限码常量（D-10）。权限码入库，运行时中间件 RequirePerm 查表判权。
//
// Phase 1 只落 8 个基础码；Phase 2 追加 6 个看板权限码。
const (
	PermUserRead          = "user:read"
	PermUserWrite         = "user:write"
	PermProductRead       = "product:read"
	PermProductWrite      = "product:write"
	PermProductDeactivate = "product:deactivate"
	PermBatchRead         = "batch:read"
	PermBatchWrite        = "batch:write"
	PermBatchDetail       = "batch:detail"

	// Phase 2 看板（BOARD-01 ~ BOARD-12，D-17/D-18 双端 RBAC）。
	// 顺序约定：追加在末尾，不插中间——Phase 1 测试假设顺序不变。
	PermBoardRead         = "board:read"          // 全员（含 viewer）：看板读
	PermBoardColumnWrite  = "board:column:write"  // admin：列 CRUD（create+update 合并）
	PermBoardColumnDelete = "board:column:delete" // admin：删列（事务迁移）
	PermBoardTaskWrite    = "board:task:write"    // admin+tester：工单 CRUD（create+update 合并）
	PermBoardTaskMove     = "board:task:move"     // admin+tester：拖拽（+ service ownership）
	PermBoardTaskDelete   = "board:task:delete"   // admin+tester：删工单

	// Phase 4 物料 / 附件 / 列方案（D-22）。顺序约定：追加在末尾，不插中间。
	PermMaterialRead          = "material:read"           // 全员：物料读
	PermMaterialWrite         = "material:write"          // admin+tester：维护物料
	PermMaterialDelete        = "material:delete"         // admin：删物料
	PermMaterialSupplierWrite = "material:supplier:write" // admin+tester：维护物料供应商
	PermMaterialAltWrite      = "material:alt:write"      // admin+tester：维护替代料
	PermAttachmentUpload      = "attachment:upload"       // 全员：上传附件
	PermAttachmentDownload    = "attachment:download"     // 全员：下载附件
	PermAttachmentGC          = "attachment:gc"           // admin：清理过期附件
	PermColumnSchemeWrite     = "column_scheme:write"     // 本人：维护个人列方案（service 校 ownership）
)

// AllPermCodes 是全量权限码清单，seed 与测试共用同一份真相源。
//
// 注意（D-21 seed 幂等）：新权限码必须 append 到末尾，**不能**插中间——
// 否则可能让旧库按位置缓存的测试断言失效。Phase 2 的 6 个看板码严格追加在 Phase 1 8 个之后。
var AllPermCodes = []string{
	PermUserRead,
	PermUserWrite,
	PermProductRead,
	PermProductWrite,
	PermProductDeactivate,
	PermBatchRead,
	PermBatchWrite,
	PermBatchDetail,
	// Phase 2 追加
	PermBoardRead,
	PermBoardColumnWrite,
	PermBoardColumnDelete,
	PermBoardTaskWrite,
	PermBoardTaskMove,
	PermBoardTaskDelete,
	// Phase 4 追加（D-22）
	PermMaterialRead,
	PermMaterialWrite,
	PermMaterialDelete,
	PermMaterialSupplierWrite,
	PermMaterialAltWrite,
	PermAttachmentUpload,
	PermAttachmentDownload,
	PermAttachmentGC,
	PermColumnSchemeWrite,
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

// RolePermissionMatrix 是锁定的角色权限矩阵，seed 与 RBAC 测试共用。
//
//	admin  — 全部 14 个权限码（Phase 1 8 个 + Phase 2 6 个看板）
//	tester — 业务 CRUD + 看板读 + 工单写/移/删（不给列 CRUD；D-17 路径级 admin only）
//	viewer — 只读 + 看板读（D-17 路径层就拦下，service 不再依赖 viewer 判别）
//
// Phase 2 D-18 数据级 ownership 由 service 层 actor.CanMutate(task.AssigneeID) 实现，
// 不在权限码层体现——`board:task:move` 同时给 admin + tester，tester 的 ownership
// 在 service.MoveTask 内单独校验。
var RolePermissionMatrix = map[Role][]string{
	RoleAdmin: AllPermCodes,
	RoleTester: {
		PermUserRead,
		PermProductRead,
		PermProductWrite,
		PermBatchRead,
		PermBatchWrite,
		PermBatchDetail,
		// Phase 2 看板：列 CRUD 不给；工单 CRUD/移/删 + 看板读给
		PermBoardRead,
		PermBoardTaskWrite,
		PermBoardTaskMove,
		PermBoardTaskDelete,
		// Phase 4 物料/附件/列方案（D-22）：不给 material:delete / attachment:gc
		PermMaterialRead,
		PermMaterialWrite,
		PermMaterialSupplierWrite,
		PermMaterialAltWrite,
		PermAttachmentUpload,
		PermAttachmentDownload,
		PermColumnSchemeWrite,
	},
	RoleViewer: {
		PermUserRead,
		PermProductRead,
		PermBatchRead,
		PermBatchDetail,
		// Phase 2 看板：仅读
		PermBoardRead,
		// Phase 4：物料读 + 附件上传/下载 + 列方案本人维护（D-22）
		PermMaterialRead,
		PermAttachmentUpload,
		PermAttachmentDownload,
		PermColumnSchemeWrite,
	},
}
