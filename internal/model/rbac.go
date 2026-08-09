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

	// Phase 3 检验字典与记录（D-21）。顺序约定：追加在末尾，不插中间。
	PermTestParamRead    = "testparam:read"    // 全员：查看检验项字典
	PermTestParamWrite   = "testparam:write"   // admin：维护检验项字典
	PermTestRecordRead   = "testrecord:read"   // 全员：查看检验记录
	PermTestRecordCreate = "testrecord:create" // admin+tester：新建检验记录
	PermTestRecordUpdate = "testrecord:update" // admin+tester：修改未锁定记录
	PermTestRecordSubmit = "testrecord:submit" // admin+tester：提交检验记录

	// Phase 5 NCR / 8D（D-25），追加在既有权限之后。
	PermNcrRead       = "ncr:read"
	PermNcrWrite      = "ncr:write"
	PermNcrApprove    = "ncr:approve"
	PermNcrTeamWrite  = "ncr:team:write"
	PermNcrCauseWrite = "ncr:cause:write"
	PermNcrClose      = "ncr:close"

	// Phase 6 报告/调度（D-26）。06-01a 落地 2 个调度权限码；
	// 06-01b append 报告/导入/同步权限码（router.go stub 立即引用，避免 owning plan 再回头改 rbac.go）。
	PermScheduleRead  = "schedule:read"  // 全员：查看定时任务与执行日志
	PermScheduleWrite = "schedule:write" // admin：启停 / 改 cron / 手动触发（含 audit log）

	// Phase 6 报告（06-01b append；06-02a 实装业务方法时不再回头加 perm 码）
	PermReportRead     = "report:read"     // 全员：查看报告模板 / 实例 / 预览
	PermReportWrite    = "report:write"    // admin：维护报告模板
	PermReportGenerate = "report:generate" // admin+tester：生成报告 + 导出 PDF/Excel
	// Phase 6 物料 Excel 导入（06-01b append；06-03a 实装）
	PermImportMaterial = "import:material" // admin+tester：物料 Excel 导入
	// Phase 6 外部系统集成（06-01b append；06-03b 实装）
	PermSyncRead  = "sync:read"  // 全员：查看同步配置 + 日志
	PermSyncWrite = "sync:write" // admin：维护同步配置 + 触发 / 重试

	// Phase 7 仪表盘 / 问题库（D-25-style append；顺序约定：追加在末尾，不插中间）。
	// analytics:read 全员 —— 仪表盘是 read-only 聚合；library:read 全员 —— 问题库本就是面向全员检索。
	PermAnalyticsRead = "analytics:read" // 全员：查看仪表盘
	PermLibraryRead   = "library:read"   // 全员：检索问题库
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
	// Phase 3 追加（D-21）
	PermTestParamRead,
	PermTestParamWrite,
	PermTestRecordRead,
	PermTestRecordCreate,
	PermTestRecordUpdate,
	PermTestRecordSubmit,
	// Phase 5 NCR / 8D
	PermNcrRead,
	PermNcrWrite,
	PermNcrApprove,
	PermNcrTeamWrite,
	PermNcrCauseWrite,
	PermNcrClose,
	// Phase 6 调度（D-26：06-01a 拥有的 2 码）
	PermScheduleRead,
	PermScheduleWrite,
	// Phase 6 报告/导入/同步（D-26：06-01b append，router stub 立即引用 + seed 时落库）
	PermReportRead,
	PermReportWrite,
	PermReportGenerate,
	PermImportMaterial,
	PermSyncRead,
	PermSyncWrite,
	// Phase 7 仪表盘 / 问题库（07-02 append）
	PermAnalyticsRead,
	PermLibraryRead,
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
		// Phase 3：tester 可读字典并可创建/修改/提交记录
		PermTestParamRead,
		PermTestRecordRead,
		PermTestRecordCreate,
		PermTestRecordUpdate,
		PermTestRecordSubmit,
		// Phase 5 NCR: tester can maintain assigned/reporting NCRs.
		PermNcrRead,
		PermNcrWrite,
		PermNcrTeamWrite,
		PermNcrCauseWrite,
		// Phase 6 调度：tester 只读（看任务状态 / 执行日志），调度本身是 admin 操作（类比 attachment:gc）
		PermScheduleRead,
		// Phase 6 报告/导入：tester 可读报告 + 生成报告 + 物料导入（写模板/删模板仍 admin）
		PermReportRead,
		PermReportGenerate,
		PermImportMaterial,
		// Phase 7 仪表盘 / 问题库：tester 只读（analytics 是 read-only 聚合）
		PermAnalyticsRead,
		PermLibraryRead,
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
		// Phase 3：viewer 只读字典与记录
		PermTestParamRead,
		PermTestRecordRead,
		// Phase 5 NCR read-only access.
		PermNcrRead,
		// Phase 6 调度：viewer 只读（看任务列表与执行日志）
		PermScheduleRead,
		// Phase 6 报告：viewer 只读（看模板与生成实例，不能生成/导出）
		PermReportRead,
		// Phase 6 同步：viewer 只读（看配置 + 日志）
		PermSyncRead,
		// Phase 7 仪表盘 / 问题库：viewer 只读（全员可看仪表盘 + 检索问题库）
		PermAnalyticsRead,
		PermLibraryRead,
	},
}
