package db

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
)

// DefaultSeedPassword 是全部演示账号的初始密码。
//
// 演示叙事需要：评审者不用记密码就能一键切角色看效果（D-19），README 同样打印。
// 真实部署必须改 —— README 的「安全须知」段落有明确提示。
const DefaultSeedPassword = "123456"

// SeedStats 记录一次种子执行的写入与跳过数量（D-21：日志要能看出「种了 X 条 / 跳过 Y 条」）。
type SeedStats struct {
	Inserted int
	Skipped  int
}

// seedUser 描述一个演示账号。
type seedUser struct {
	Username    string
	DisplayName string
	Role        model.Role
}

// seedUsers 是 Phase 1 的四个演示账号（D-20）。
//
// 刻意种两个 tester：Phase 2 要演示「数据级 ownership」——
// tester1 名下挂工单、tester2 不挂，才能当场看出「越权改他人工单被拒」。
var seedUsers = []seedUser{
	{Username: "admin", DisplayName: "系统管理员", Role: model.RoleAdmin},
	{Username: "tester1", DisplayName: "测试工程师一", Role: model.RoleTester},
	{Username: "tester2", DisplayName: "测试工程师二", Role: model.RoleTester},
	{Username: "viewer", DisplayName: "只读观察者", Role: model.RoleViewer},
}

// permDescriptions 给权限码配中文说明，便于演示时直接开库看「权限是怎么管的」。
var permDescriptions = map[string]string{
	model.PermUserRead:          "查看用户",
	model.PermUserWrite:         "维护用户",
	model.PermProductRead:       "查看产品型号",
	model.PermProductWrite:      "维护产品型号",
	model.PermProductDeactivate: "停用产品型号",
	model.PermBatchRead:         "查看试制批次",
	model.PermBatchWrite:        "维护试制批次",
	model.PermBatchDetail:       "查看批次详情聚合",
	// Phase 2 看板（D-17 路径级权限码）
	model.PermBoardRead:         "查看看板",
	model.PermBoardColumnWrite:  "维护看板列",
	model.PermBoardColumnDelete: "删除看板列",
	model.PermBoardTaskWrite:    "维护工单",
	model.PermBoardTaskMove:     "移动工单",
	model.PermBoardTaskDelete:   "删除工单",
	// Phase 4 物料 / 附件 / 列方案（D-22）
	model.PermMaterialRead:          "查看物料",
	model.PermMaterialWrite:         "维护物料",
	model.PermMaterialDelete:        "删除物料",
	model.PermMaterialSupplierWrite: "维护物料供应商",
	model.PermMaterialAltWrite:      "维护替代料",
	model.PermAttachmentUpload:      "上传附件",
	model.PermAttachmentDownload:    "下载附件",
	model.PermAttachmentGC:          "清理过期附件",
	model.PermColumnSchemeWrite:     "维护个人列方案",
	// Phase 3 检验字典与记录（D-21）
	model.PermTestParamRead:    "查看检验项",
	model.PermTestParamWrite:   "维护检验项",
	model.PermTestRecordRead:   "查看检验记录",
	model.PermTestRecordCreate: "新建检验记录",
	model.PermTestRecordUpdate: "修改检验记录",
	model.PermTestRecordSubmit: "提交检验记录",
	// Phase 5 NCR / 8D (D-25)
	model.PermNcrRead:       "查看异常单",
	model.PermNcrWrite:      "维护异常单",
	model.PermNcrApprove:    "处置会签异常单",
	model.PermNcrTeamWrite:  "维护异常单小组",
	model.PermNcrCauseWrite: "维护鱼骨图原因",
	model.PermNcrClose:      "结案异常单",
	// Phase 6 调度（D-26：06-01a 落地）
	model.PermScheduleRead:  "查看定时任务",
	model.PermScheduleWrite: "维护定时任务",
	// Phase 6 报告/导入/同步（D-26：06-01b append，router stub 立即引用）
	model.PermReportRead:     "查看报告",
	model.PermReportWrite:    "维护报告模板",
	model.PermReportGenerate: "生成报告",
	model.PermImportMaterial: "物料 Excel 导入",
	model.PermSyncRead:       "查看外部集成",
	model.PermSyncWrite:      "维护外部集成",
	// Phase 7 仪表盘 / 问题库（07-02 append）
	model.PermAnalyticsRead: "查看质量仪表盘",
	model.PermLibraryRead:   "检索问题库",
}

// seedProduct 描述一个演示产品型号。
type seedProduct struct {
	Code     string
	Name     string
	Category string
}

// seedProducts 是 D-20 要求的 3 个演示产品（覆盖不同 category）。
var seedProducts = []seedProduct{
	{Code: "PRJ001", Name: "智能控制器", Category: "A"},
	{Code: "PRJ002", Name: "传感器模块", Category: "B"},
	{Code: "PRJ003", Name: "电源管理板", Category: "C"},
}

// seedBatch 描述一个演示批次。
type seedBatch struct {
	Code      string
	Name      string
	ProductCode string
	Stage     model.Stage
}

// seedBatches 是 D-20 要求的 4 个演示批次：
//
//	PRJ001-EVT-01   ← 主演示载体（在其下种 4 BoardColumn + 8 TestTask）
//	PRJ002-EVT-01
//	PRJ003-EVT-01
//	PRJ001-DVT-01   ← PRJ001 额外 DVT 备用
var seedBatches = []seedBatch{
	{Code: "PRJ001-EVT-01", Name: "EVT-01 主验证", ProductCode: "PRJ001", Stage: model.StageEVT},
	{Code: "PRJ002-EVT-01", Name: "传感器 EVT-01", ProductCode: "PRJ002", Stage: model.StageEVT},
	{Code: "PRJ003-EVT-01", Name: "电源板 EVT-01", ProductCode: "PRJ003", Stage: model.StageEVT},
	{Code: "PRJ001-DVT-01", Name: "控制器 DVT-01", ProductCode: "PRJ001", Stage: model.StageDVT},
}

// seedColumn 描述一个看板列。
type seedColumn struct {
	Name       string
	SortOrder  int
	Color      string
	IsTerminal bool
	WipLimit   int
}

// seedColumns 是 D-20 主演示批次的 4 个看板列。
var seedColumns = []seedColumn{
	{Name: "待测", SortOrder: 0, Color: "#909399", IsTerminal: false, WipLimit: 5},
	{Name: "测试中", SortOrder: 1, Color: "#67c23a", IsTerminal: false, WipLimit: 3},
	{Name: "已完结", SortOrder: 2, Color: "#909399", IsTerminal: true, WipLimit: 0},
	{Name: "阻塞", SortOrder: 3, Color: "#f56c6c", IsTerminal: false, WipLimit: 0},
}

// IsSeeded 判断数据库是否已经种过（有任意用户即视为已种）。
func IsSeeded(db *gorm.DB) bool {
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

// SeedIfEmpty 写入演示所需的基础数据，逐条按业务键幂等（D-21）。
//
// 幂等策略是「按 username / code 查 → 有则跳过、无则插入」，而不是「表空才种」：
// 后者在「新增一个权限码」的场景下会整批跳过，导致老库永远拿不到新权限。
//
// 本函数只种「账号 + 权限骨架」。可演示的业务数据
// （3 Product + 4 Batch + 4 BoardColumn + 8 TestTask）由 SeedBusinessIfEmpty 单独落。
func SeedIfEmpty(db *gorm.DB) (SeedStats, error) {
	var stats SeedStats

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := seedUsersInto(tx, &stats); err != nil {
			return err
		}
		if err := seedPermissions(tx, &stats); err != nil {
			return err
		}
		return seedRolePermissions(tx, &stats)
	})
	if err != nil {
		return stats, err
	}

	slog.Info("seed: auth done", "inserted", stats.Inserted, "skipped", stats.Skipped)
	return stats, nil
}

// SeedBusinessIfEmpty 落 D-20 业务可演集：
//
//	3 Product + 4 Batch + 4 BoardColumn（仅主演示批次）+ 8 TestTask
//
// 必须先 SeedIfEmpty（需要 user.id）。幂等：每层都查 code/username 唯一键后跳过。
// TestTask 的 assignee_id 通过 username 反查。
//
// 失败时整体事务回滚。
func SeedBusinessIfEmpty(db *gorm.DB, base SeedStats) (SeedStats, error) {
	stats := base

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := seedProductsInto(tx, &stats); err != nil {
			return err
		}
		if err := seedBatchesInto(tx, &stats); err != nil {
			return err
		}
		if err := seedBoardColumnsInto(tx, &stats); err != nil {
			return err
		}
		if err := seedTestTasksInto(tx, &stats); err != nil {
			return err
		}
		// Phase 4 物料主线种子（D-20：30 物料 + 供应商 + 主供关系 + 5 替代）
		if err := seedMaterialsInto(tx, &stats); err != nil {
			return err
		}
		if err := seedSuppliersInto(tx, &stats); err != nil {
			return err
		}
		if err := seedMaterialSuppliersInto(tx, &stats); err != nil {
			return err
		}
		if err := seedMaterialAltsInto(tx, &stats); err != nil {
			return err
		}
		// Phase 3 检验字典与记录种子（D-23/D-24）
		if err := seedTestParamsInto(tx, &stats); err != nil {
			return err
		}
		if err := seedDictTestCategoriesInto(tx, &stats); err != nil {
			return err
		}
		if err := seedDictDefectCategoriesInto(tx, &stats); err != nil {
			return err
		}
		if err := seedTestRecordsInto(tx, &stats); err != nil {
			return err
		}
		if err := seedNcrsInto(tx, &stats); err != nil {
			return err
		}
		if err := seedNcrIcaScopesInto(tx, &stats); err != nil {
			return err
		}
		// Phase 7 D-13: NCR#3 closed → 沉淀 problem_library（ANLY-05 demo 启动即非空，幂等）
		if err := seedProblemLibraryForNcr3(tx, &stats); err != nil {
			return err
		}
		// Phase 6 调度内置任务（06-01a / D-26：3 built-in jobs，幂等）
		if err := seedScheduleJobsInto(tx, &stats); err != nil {
			return err
		}
		// Phase 6 06-03b Mock ERP/MES 同步配置（D-27 append-only：2 built-in configs，幂等）
		if err := seedSyncConfigsInto(tx, &stats); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return stats, err
	}

	slog.Info("seed: business done", "inserted", stats.Inserted, "skipped", stats.Skipped)
	return stats, nil
}

func seedUsersInto(tx *gorm.DB, stats *SeedStats) error {
	// seed 账号用 bcrypt.MinCost：演示启动要快，而这些是公开的演示口令，
	// 提高 cost 并不增加任何真实安全性。非 seed 路径一律用 bcrypt.DefaultCost。
	hash, err := bcrypt.GenerateFromPassword([]byte(DefaultSeedPassword), bcrypt.MinCost)
	if err != nil {
		return fmt.Errorf("hash seed password: %w", err)
	}

	for _, su := range seedUsers {
		var existing model.User
		err := tx.Where("username = ?", su.Username).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup user %s: %w", su.Username, err)
		}

		u := model.User{
			Username:     su.Username,
			PasswordHash: string(hash),
			DisplayName:  su.DisplayName,
			Role:         su.Role,
			Status:       model.UserStatusActive,
		}
		if err := tx.Create(&u).Error; err != nil {
			return fmt.Errorf("create user %s: %w", su.Username, err)
		}
		stats.Inserted++
	}
	return nil
}

func seedPermissions(tx *gorm.DB, stats *SeedStats) error {
	for _, code := range model.AllPermCodes {
		var existing model.Permission
		err := tx.Where("code = ?", code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup permission %s: %w", code, err)
		}

		p := model.Permission{Code: code, Description: permDescriptions[code]}
		if err := tx.Create(&p).Error; err != nil {
			return fmt.Errorf("create permission %s: %w", code, err)
		}
		stats.Inserted++
	}
	return nil
}

func seedRolePermissions(tx *gorm.DB, stats *SeedStats) error {
	// 固定遍历顺序，让 seed 日志与测试结果可复现（map 迭代顺序随机）。
	for _, role := range []model.Role{model.RoleAdmin, model.RoleTester, model.RoleViewer} {
		for _, code := range model.RolePermissionMatrix[role] {
			var existing model.RolePermission
			err := tx.Where("role = ? AND perm_code = ?", role, code).First(&existing).Error
			switch {
			case err == nil:
				stats.Skipped++
				continue
			case err != gorm.ErrRecordNotFound:
				return fmt.Errorf("lookup role_permission %s/%s: %w", role, code, err)
			}

			rp := model.RolePermission{Role: role, PermCode: code}
			if err := tx.Create(&rp).Error; err != nil {
				return fmt.Errorf("create role_permission %s/%s: %w", role, code, err)
			}
			stats.Inserted++
		}
	}
	return nil
}

func seedProductsInto(tx *gorm.DB, stats *SeedStats) error {
	for _, sp := range seedProducts {
		var existing model.Product
		err := tx.Where("code = ?", sp.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup product %s: %w", sp.Code, err)
		}

		p := model.Product{
			Code:     sp.Code,
			Name:     sp.Name,
			Category: sp.Category,
			Status:   model.ProductStatusActive,
		}
		if err := tx.Create(&p).Error; err != nil {
			return fmt.Errorf("create product %s: %w", sp.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

func seedBatchesInto(tx *gorm.DB, stats *SeedStats) error {
	for _, sb := range seedBatches {
		var existing model.Batch
		err := tx.Where("code = ?", sb.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup batch %s: %w", sb.Code, err)
		}

		// 反查 product_id
		var p model.Product
		if err := tx.Where("code = ?", sb.ProductCode).First(&p).Error; err != nil {
			return fmt.Errorf("lookup product %s for batch: %w", sb.ProductCode, err)
		}

		now := time.Now()
		b := model.Batch{
			Code:       sb.Code,
			Name:       sb.Name,
			ProductID:  p.ID,
			Stage:      sb.Stage,
			Status:     model.BatchStatusPlanned,
			PlanStartAt: &now,
			PlanQty:    10,
		}
		if err := tx.Create(&b).Error; err != nil {
			return fmt.Errorf("create batch %s: %w", sb.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

func seedBoardColumnsInto(tx *gorm.DB, stats *SeedStats) error {
	// 仅主演示批次 PRJ001-EVT-01 种 4 列
	var demo model.Batch
	if err := tx.Where("code = ?", "PRJ001-EVT-01").First(&demo).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 没批次就没列可种，幂等跳过
			return nil
		}
		return fmt.Errorf("lookup demo batch: %w", err)
	}
	// 已种过则跳过
	var existing int64
	if err := tx.Model(&model.BoardColumn{}).
		Where("batch_id = ?", demo.ID).Count(&existing).Error; err != nil {
		return fmt.Errorf("count board columns: %w", err)
	}
	if existing > 0 {
		stats.Skipped += len(seedColumns)
		return nil
	}

	for _, sc := range seedColumns {
		c := model.BoardColumn{
			BatchID:    demo.ID,
			Name:       sc.Name,
			SortOrder:  sc.SortOrder,
			Color:      sc.Color,
			IsTerminal: sc.IsTerminal,
			WipLimit:   sc.WipLimit,
		}
		if err := tx.Create(&c).Error; err != nil {
			return fmt.Errorf("create board column %s: %w", sc.Name, err)
		}
		stats.Inserted++
	}
	return nil
}

// seedTestTasksInto 注入 8 张工单到主演示批次（PROD-04 真实聚合 = 8）。
//
// 分布：
//   - 5 张 → tester1（含 1 张 is_blocked=true）
//   - 2 张 → tester2
//   - 1 张 → viewer
//   - sort_order 分散到 4 列（让每列都有可见卡）
func seedTestTasksInto(tx *gorm.DB, stats *SeedStats) error {
	var demo model.Batch
	if err := tx.Where("code = ?", "PRJ001-EVT-01").First(&demo).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return fmt.Errorf("lookup demo batch: %w", err)
	}
	var existing int64
	if err := tx.Model(&model.TestTask{}).
		Where("batch_id = ?", demo.ID).Count(&existing).Error; err != nil {
		return fmt.Errorf("count tasks: %w", err)
	}
	if existing > 0 {
		stats.Skipped += 8
		return nil
	}

	// 查 4 列
	var cols []model.BoardColumn
	if err := tx.Where("batch_id = ?", demo.ID).Order("sort_order").Find(&cols).Error; err != nil {
		return fmt.Errorf("lookup board columns: %w", err)
	}
	if len(cols) < 4 {
		return fmt.Errorf("expected 4 board columns, got %d", len(cols))
	}

	// 查用户 id
	userID := func(username string) uint {
		var u model.User
		if err := tx.Where("username = ?", username).First(&u).Error; err != nil {
			return 0
		}
		return u.ID
	}
	tester1 := userID("tester1")
	tester2 := userID("tester2")
	viewer := userID("viewer")

	type spec struct {
		title      string
		columnIdx  int
		assigneeID uint
		isBlocked  bool
		blockReason string
	}
	tasks := []spec{
		// 待测列（idx=0）3 张
		{"电源纹波测试", 0, tester1, false, ""},
		{"温升测试", 0, tester1, false, ""},
		{"绝缘电阻", 0, tester2, false, ""},
		// 测试中列（idx=1）2 张
		{"EMC 辐射", 1, tester1, false, ""},
		{"振动测试", 1, tester2, false, ""},
		// 已完结列（idx=2）1 张
		{"外观检验", 2, viewer, false, ""},
		// 阻塞列（idx=3）2 张（含 1 张 tester1 阻塞演示 + 1 张 tester1 已分配）
		{"高低温循环", 3, tester1, true, "设备借出中"},
		{"跌落测试", 3, tester1, false, ""},
	}
	// 校验：5 张 tester1 + 1 张 blocked
	t1Count, blockedCount := 0, 0
	for _, ts := range tasks {
		if ts.assigneeID == tester1 {
			t1Count++
		}
		if ts.isBlocked {
			blockedCount++
		}
	}
	if t1Count != 5 {
		return fmt.Errorf("expected 5 tester1 tasks, got %d", t1Count)
	}
	if blockedCount != 1 {
		return fmt.Errorf("expected 1 blocked task, got %d", blockedCount)
	}

	for i, ts := range tasks {
		t := model.TestTask{
			BatchID:     demo.ID,
			ColumnID:    cols[ts.columnIdx].ID,
			SortOrder:   i,
			Title:       ts.title,
			Priority:    model.TaskPriorityNormal,
			AssigneeID:  &ts.assigneeID,
			IsBlocked:   ts.isBlocked,
			BlockReason: ts.blockReason,
		}
		if err := tx.Create(&t).Error; err != nil {
			return fmt.Errorf("create test task %s: %w", ts.title, err)
		}
		stats.Inserted++
	}
	return nil
}

// —— Phase 4 物料主线种子（D-20）——

// seedMaterialSpec 描述一个演示物料。
type seedMaterialSpec struct {
	Code         string
	Name         string
	Category     string
	Manufacturer string
	Lifecycle    model.Lifecycle
	Package      string // 写入 Spec 字段（演示用，model.Material 无独立 package 列）
	LtbDeadline  *time.Time
}

// seedMaterialSpecs 是 D-20 的 30 个演示物料：
//
//	10 mass_production（5 电阻 / 3 电容 / 2 IC）
//	8  nrnd
//	6  ltb（部分带 30 天内 ltb_deadline，演示「最后采购窗口」预警）
//	6  eol
//
// 编码前缀 R/C/U 直观体现类别（R=电阻 C=电容 U=IC），便于演示现场演示 DSL 筛选。
var seedMaterialSpecs = []seedMaterialSpec{
	// —— 10 mass_production ——
	{Code: "R-MP-100R-0603", Name: "贴片电阻 100Ω 1% 0603", Category: "电阻", Manufacturer: "YAGEO", Lifecycle: model.LifecycleMassProduction, Package: "0603"},
	{Code: "R-MP-10K-0603", Name: "贴片电阻 10kΩ 1% 0603", Category: "电阻", Manufacturer: "YAGEO", Lifecycle: model.LifecycleMassProduction, Package: "0603"},
	{Code: "R-MP-4K7-0402", Name: "贴片电阻 4.7kΩ 1% 0402", Category: "电阻", Manufacturer: "Panasonic", Lifecycle: model.LifecycleMassProduction, Package: "0402"},
	{Code: "R-MP-220R-0805", Name: "贴片电阻 220Ω 5% 0805", Category: "电阻", Manufacturer: "Vishay", Lifecycle: model.LifecycleMassProduction, Package: "0805"},
	{Code: "R-MP-1K-0603", Name: "贴片电阻 1kΩ 1% 0603", Category: "电阻", Manufacturer: "YAGEO", Lifecycle: model.LifecycleMassProduction, Package: "0603"},
	{Code: "C-MP-100N-0603", Name: "贴片电容 100nF X7R 0603", Category: "电容", Manufacturer: "Murata", Lifecycle: model.LifecycleMassProduction, Package: "0603"},
	{Code: "C-MP-10U-0805", Name: "贴片电容 10µF X5R 0805", Category: "电容", Manufacturer: "Murata", Lifecycle: model.LifecycleMassProduction, Package: "0805"},
	{Code: "C-MP-22P-0402", Name: "贴片电容 22pF C0G 0402", Category: "电容", Manufacturer: "TDK", Lifecycle: model.LifecycleMassProduction, Package: "0402"},
	{Code: "U-MP-STM32F4", Name: "MCU STM32F407", Category: "IC", Manufacturer: "STMicro", Lifecycle: model.LifecycleMassProduction, Package: "QFN-32"},
	{Code: "U-MP-LM2596", Name: "DCDC 降压 LM2596", Category: "IC", Manufacturer: "TI", Lifecycle: model.LifecycleMassProduction, Package: "SOT-23"},
	// —— 8 nrnd ——
	{Code: "R-NR-330R-0603", Name: "贴片电阻 330Ω 1% 0603", Category: "电阻", Manufacturer: "Vishay", Lifecycle: model.LifecycleNRND, Package: "0603"},
	{Code: "R-NR-22R-0805", Name: "贴片电阻 22Ω 5% 0805", Category: "电阻", Manufacturer: "Panasonic", Lifecycle: model.LifecycleNRND, Package: "0805"},
	{Code: "C-NR-1U-0603", Name: "贴片电容 1µF X7R 0603", Category: "电容", Manufacturer: "Murata", Lifecycle: model.LifecycleNRND, Package: "0603"},
	{Code: "C-NR-4U7-0805", Name: "贴片电容 4.7µF X5R 0805", Category: "电容", Manufacturer: "TDK", Lifecycle: model.LifecycleNRND, Package: "0805"},
	{Code: "U-NR-TPS630", Name: "DCDC 升降压 TPS63020", Category: "IC", Manufacturer: "TI", Lifecycle: model.LifecycleNRND, Package: "QFN-32"},
	{Code: "U-NR-ADM3485", Name: "RS485 收发器 ADM3485", Category: "IC", Manufacturer: "ADI", Lifecycle: model.LifecycleNRND, Package: "SOT-23"},
	{Code: "R-NR-56K-0402", Name: "贴片电阻 56kΩ 1% 0402", Category: "电阻", Manufacturer: "YAGEO", Lifecycle: model.LifecycleNRND, Package: "0402"},
	{Code: "C-NR-100P-0402", Name: "贴片电容 100pF C0G 0402", Category: "电容", Manufacturer: "Murata", Lifecycle: model.LifecycleNRND, Package: "0402"},
	// —— 6 ltb（关键演示：筛选 lifecycle=ltb 出备料清单）——
	// 其中 3 个 ltb_deadline 在 30 天内（紧迫），演示风险预警价值
	{Code: "R-LT-2K2-0603", Name: "贴片电阻 2.2kΩ 1% 0603 [LTB]", Category: "电阻", Manufacturer: "Vishay", Lifecycle: model.LifecycleLTB, Package: "0603"},
	{Code: "C-LT-2U2-0805", Name: "贴片电容 2.2µF X5R 0805 [LTB]", Category: "电容", Manufacturer: "TDK", Lifecycle: model.LifecycleLTB, Package: "0805"},
	{Code: "U-LT-MCP3208", Name: "ADC MCP3208 [LTB]", Category: "IC", Manufacturer: "Microchip", Lifecycle: model.LifecycleLTB, Package: "SOT-23"},
	{Code: "R-LT-47K-0402", Name: "贴片电阻 47kΩ 1% 0402 [LTB]", Category: "电阻", Manufacturer: "Panasonic", Lifecycle: model.LifecycleLTB, Package: "0402"},
	{Code: "C-LT-10N-0603", Name: "贴片电容 10nF X7R 0603 [LTB]", Category: "电容", Manufacturer: "Murata", Lifecycle: model.LifecycleLTB, Package: "0603"},
	{Code: "U-LT-FT232", Name: "USB 转串口 FT232RL [LTB]", Category: "IC", Manufacturer: "FTDI", Lifecycle: model.LifecycleLTB, Package: "SOT-23"},
	// —— 6 eol ——
	{Code: "R-EO-6K8-0603", Name: "贴片电阻 6.8kΩ 1% 0603 [EOL]", Category: "电阻", Manufacturer: "YAGEO", Lifecycle: model.LifecycleEOL, Package: "0603"},
	{Code: "C-EO-1N-0402", Name: "贴片电容 1nF X7R 0402 [EOL]", Category: "电容", Manufacturer: "TDK", Lifecycle: model.LifecycleEOL, Package: "0402"},
	{Code: "U-EO-ATmega8", Name: "MCU ATmega8A [EOL]", Category: "IC", Manufacturer: "Microchip", Lifecycle: model.LifecycleEOL, Package: "QFN-32"},
	{Code: "R-EO-100K-0805", Name: "贴片电阻 100kΩ 1% 0805 [EOL]", Category: "电阻", Manufacturer: "Vishay", Lifecycle: model.LifecycleEOL, Package: "0805"},
	{Code: "C-EO-47U-1206", Name: "贴片电容 47µF X5R 1206 [EOL]", Category: "电容", Manufacturer: "Murata", Lifecycle: model.LifecycleEOL, Package: "1206"},
	{Code: "U-EO-MAX232", Name: "RS232 收发器 MAX232 [EOL]", Category: "IC", Manufacturer: "Maxim", Lifecycle: model.LifecycleEOL, Package: "SOT-23"},
}

// seedSupplierSpec 描述一个演示供应商。
type seedSupplierSpec struct {
	Code    string
	Name    string
	IsAVL   bool
}

// seedSupplierSpecs 是 10 个演示供应商（部分 is_avl=true，演示 AVL 筛选）。
var seedSupplierSpecs = []seedSupplierSpec{
	{Code: "SUP-YAGEO", Name: "YAGEO 国巨", IsAVL: true},
	{Code: "SUP-PANASONIC", Name: "Panasonic 松下", IsAVL: true},
	{Code: "SUP-VISHAY", Name: "Vishay 威世", IsAVL: true},
	{Code: "SUP-MURATA", Name: "Murata 村田", IsAVL: true},
	{Code: "SUP-TDK", Name: "TDK", IsAVL: true},
	{Code: "SUP-TI", Name: "Texas Instruments", IsAVL: true},
	{Code: "SUP-STMICRO", Name: "STMicroelectronics", IsAVL: false},
	{Code: "SUP-MICROCHIP", Name: "Microchip", IsAVL: false},
	{Code: "SUP-ADI", Name: "Analog Devices", IsAVL: true},
	{Code: "SUP-LOCAL-A", Name: "本地代理 A", IsAVL: false},
}

// ltbDeadlineOffsets 给部分 LTB 物料配 30 天内截止日（D-20）。key = material code。
// 负数表示已过期（演示「来不及」），正数表示剩余天数。
var ltbDeadlineOffsets = map[string]int{
	"R-LT-2K2-0603":  15, // 15 天内到期，紧迫
	"C-LT-2U2-0805":  25, // 25 天内
	"U-LT-MCP3208":  -5, // 已过期 5 天（演示风险已兑现）
}

// seedMaterialsInto 注入 30 物料（按 code 幂等，D-21）。
func seedMaterialsInto(tx *gorm.DB, stats *SeedStats) error {
	now := time.Now()
	for _, s := range seedMaterialSpecs {
		var existing model.Material
		err := tx.Where("code = ?", s.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup material %s: %w", s.Code, err)
		}
		spec := "封装：" + s.Package
		m := model.Material{
			Code:         s.Code,
			Name:         s.Name,
			Category:     s.Category,
			Spec:         spec,
			Manufacturer: s.Manufacturer,
			Lifecycle:    s.Lifecycle,
			RohsCompliant: true,
		}
		if s.Lifecycle == model.LifecycleLTB {
			if days, ok := ltbDeadlineOffsets[s.Code]; ok {
				dl := now.AddDate(0, 0, days)
				m.LtbDeadline = &dl
			} else {
				// 其余 LTB 物料给 60 天窗口
				dl := now.AddDate(0, 0, 60)
				m.LtbDeadline = &dl
			}
		}
		if s.Lifecycle == model.LifecycleEOL {
			ed := now.AddDate(0, 0, -30)
			m.EolDate = &ed
		}
		if err := tx.Create(&m).Error; err != nil {
			return fmt.Errorf("create material %s: %w", s.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

// seedSuppliersInto 注入 10 供应商（按 code 幂等）。
func seedSuppliersInto(tx *gorm.DB, stats *SeedStats) error {
	for _, s := range seedSupplierSpecs {
		var existing model.Supplier
		err := tx.Where("code = ?", s.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup supplier %s: %w", s.Code, err)
		}
		sup := model.Supplier{
			Code:    s.Code,
			Name:    s.Name,
			IsAVL:   s.IsAVL,
			QualityRank: "A",
		}
		if err := tx.Create(&sup).Error; err != nil {
			return fmt.Errorf("create supplier %s: %w", s.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

// seedMaterialSuppliersInto 为每物料注入 ≥1 主供关系（按 material_id+supplier_id 幂等）。
//
// 策略：按物料类别（电阻→前两家电阻 AVL 供应商，电容→村田/TDK，IC→对应制造商供应商），
// 每物料选 1 主供 + 部分物料加 1 备供。本地代理兜底。
func seedMaterialSuppliersInto(tx *gorm.DB, stats *SeedStats) error {
	// 已存在则整体跳过（幂等）
	var existing int64
	if err := tx.Model(&model.MaterialSupplier{}).Count(&existing).Error; err != nil {
		return fmt.Errorf("count material_suppliers: %w", err)
	}
	if existing > 0 {
		// 仍按业务键幂等补充缺失项
	}

	// 类别 → 候选供应商 code 列表（首个作主供）
	categorySuppliers := map[string][]string{
		"电阻": {"SUP-YAGEO", "SUP-PANASONIC", "SUP-VISHAY"},
		"电容": {"SUP-MURATA", "SUP-TDK"},
		"IC":  {"SUP-TI", "SUP-STMICRO", "SUP-MICROCHIP", "SUP-ADI"},
	}
	manufacturerSupplier := map[string]string{
		"YAGEO":      "SUP-YAGEO",
		"Panasonic":  "SUP-PANASONIC",
		"Vishay":     "SUP-VISHAY",
		"Murata":     "SUP-MURATA",
		"TDK":        "SUP-TDK",
		"TI":         "SUP-TI",
		"STMicro":    "SUP-STMICRO",
		"Microchip":  "SUP-MICROCHIP",
		"ADI":        "SUP-ADI",
		"FTDI":       "SUP-LOCAL-A",
		"Maxim":      "SUP-ADI",
	}

	var materials []model.Material
	if err := tx.Find(&materials).Error; err != nil {
		return fmt.Errorf("list materials for supplier linking: %w", err)
	}

	supID := func(code string) uint {
		var s model.Supplier
		if err := tx.Where("code = ?", code).First(&s).Error; err != nil {
			return 0
		}
		return s.ID
	}

	for _, m := range materials {
		// 优先按制造商匹配供应商，否则按类别
		primaryCode := manufacturerSupplier[m.Manufacturer]
		if primaryCode == "" {
			cands := categorySuppliers[m.Category]
			if len(cands) > 0 {
				primaryCode = cands[0]
			} else {
				primaryCode = "SUP-LOCAL-A"
			}
		}
		pid := supID(primaryCode)
		if pid == 0 {
			continue
		}
		if err := linkMaterialSupplier(tx, stats, m.ID, pid, true); err != nil {
			return err
		}
	}
	return nil
}

// linkMaterialSupplier 插入一条 material_supplier 关系（幂等）。
func linkMaterialSupplier(tx *gorm.DB, stats *SeedStats, materialID, supplierID uint, isPrimary bool) error {
	var existing model.MaterialSupplier
	err := tx.Where("material_id = ? AND supplier_id = ?", materialID, supplierID).First(&existing).Error
	switch {
	case err == nil:
		stats.Skipped++
		return nil
	case err != gorm.ErrRecordNotFound:
		return fmt.Errorf("lookup material_supplier %d/%d: %w", materialID, supplierID, err)
	}
	ms := model.MaterialSupplier{
		MaterialID: materialID,
		SupplierID: supplierID,
		IsPrimary:  isPrimary,
		LeadTime:   14,
		MOQ:        1000,
	}
	if err := tx.Create(&ms).Error; err != nil {
		return fmt.Errorf("create material_supplier %d/%d: %w", materialID, supplierID, err)
	}
	stats.Inserted++
	return nil
}

// seedMaterialAltSpec 描述一对替代关系。
type seedMaterialAltSpec struct {
	FromCode string
	ToCode   string
	AltType  model.AltType
	Cond     string
}

// seedMaterialAltSpecs 是 5 对替代关系（含 1 对 condition 带备注，D-20）。
var seedMaterialAltSpecs = []seedMaterialAltSpec{
	{"R-MP-100R-0603", "R-MP-10K-0603", model.AltTypeFull, ""},
	{"R-MP-1K-0603", "R-NR-330R-0603", model.AltTypeFull, ""},
	{"C-MP-100N-0603", "C-NR-1U-0603", model.AltTypeFull, ""},
	{"U-MP-LM2596", "U-NR-TPS630", model.AltTypeCondition, "输入电压 >12V 时可替换，需重测纹波"},
	{"R-MP-220R-0805", "R-EO-6K8-0603", model.AltTypeOneWay, ""},
}

// seedMaterialAltsInto 注入 5 对替代关系（按 material_id+alt_material_id 幂等）。
func seedMaterialAltsInto(tx *gorm.DB, stats *SeedStats) error {
	matID := func(code string) uint {
		var m model.Material
		if err := tx.Where("code = ?", code).First(&m).Error; err != nil {
			return 0
		}
		return m.ID
	}
	for _, s := range seedMaterialAltSpecs {
		fromID := matID(s.FromCode)
		toID := matID(s.ToCode)
		if fromID == 0 || toID == 0 {
			continue // 种子不完整时静默跳过，幂等补种
		}
		var existing model.MaterialAlt
		err := tx.Where("material_id = ? AND alt_material_id = ?", fromID, toID).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup material_alt %s/%s: %w", s.FromCode, s.ToCode, err)
		}
		alt := model.MaterialAlt{
			MaterialID:    fromID,
			AltMaterialID: toID,
			AltType:       s.AltType,
			Condition:     s.Cond,
			Verified:      true,
		}
		if err := tx.Create(&alt).Error; err != nil {
			return fmt.Errorf("create material_alt %s/%s: %w", s.FromCode, s.ToCode, err)
		}
		stats.Inserted++
	}
	return nil
}

// —— Phase 3 检验字典与记录种子（D-23/D-24）——

// seedTestParamSpec describes one inspection parameter seed row.
type seedTestParamSpec struct {
	Code, Name, ParamType, Unit, Category string
	ProductCode                           string // empty = global
	USL, LSL                              *float64
	Required                              bool
	SortOrder                             int
	Options                               string // enum JSON
}

// seedTestParamSpecs covers six taxonomy areas with one or two entries each.
// Three products each get 3–5 product-level parameters and one demo NG record.
var seedTestParamSpecs = []seedTestParamSpec{
	{"VOLT-001", "电压", "number", "V", "电气", "", fptr(5.3), fptr(3.0), true, 10, ""},
	{"AMP-002", "电流", "number", "A", "电气", "", fptr(1.0), fptr(0.0), true, 20, ""},
	{"TEMP-003", "工作温度", "number", "℃", "环境", "", fptr(70.0), fptr(-10.0), true, 30, ""},
	{"SIZE-LEN-001", "长度", "number", "mm", "尺寸", "", fptr(100.0), fptr(90.0), true, 40, ""},
	{"PERF-MTBF-001", "MTBF", "number", "h", "可靠性", "", fptr(50000.0), nil, true, 50, ""},
	{"DESC-004", "外观描述", "text", "", "外观", "", nil, nil, false, 60, ""},
	{"COL-005", "LED 颜色", "enum", "", "外观", "", nil, nil, true, 70, `["红","绿","蓝"]`},
	{"HUM-006", "湿度", "number", "%RH", "环境", "", fptr(95.0), fptr(10.0), true, 80, ""},
	{"VIB-007", "振动频率", "number", "Hz", "环境", "", fptr(100.0), fptr(0.0), true, 90, ""},
	{"POW-008", "功率", "number", "W", "性能", "", fptr(10.0), fptr(0.5), true, 100, ""},
	// Product-level parameters for PRJ001
	{"PCB-001", "PCB 厚度", "number", "mm", "尺寸", "PRJ001", fptr(1.2), fptr(0.8), true, 10, ""},
	{"WELD-002", "元件焊接温度", "number", "℃", "性能", "PRJ001", fptr(280.0), fptr(220.0), true, 20, ""},
	{"PWR-003", "整机功耗", "number", "W", "性能", "PRJ001", fptr(8.0), fptr(2.0), true, 30, ""},
	// Product-level parameters for PRJ002
	{"SENS-001", "灵敏度", "number", "mV/g", "电气", "PRJ002", fptr(1200.0), fptr(800.0), true, 10, ""},
	{"NOISE-002", "噪声", "number", "μg/√Hz", "性能", "PRJ002", fptr(50.0), fptr(5.0), true, 20, ""},
	// Product-level parameters for PRJ003
	{"EFF-001", "转换效率", "number", "%", "性能", "PRJ003", fptr(95.0), fptr(85.0), true, 10, ""},
	{"RIP-002", "纹波", "number", "mV", "电气", "PRJ003", fptr(40.0), fptr(5.0), true, 20, ""},
}

func seedTestParamsInto(tx *gorm.DB, stats *SeedStats) error {
	for _, sp := range seedTestParamSpecs {
		var existing model.TestParam
		err := tx.Where("code = ?", sp.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup test param %s: %w", sp.Code, err)
		}
		var productID *uint
		if sp.ProductCode != "" {
			var p model.Product
			if err := tx.Where("code = ?", sp.ProductCode).First(&p).Error; err != nil {
				return fmt.Errorf("lookup product %s: %w", sp.ProductCode, err)
			}
			productID = &p.ID
		}
		tp := model.TestParam{
			ProductID: productID,
			Code:      sp.Code,
			Name:      sp.Name,
			ParamType: model.ParamType(sp.ParamType),
			Unit:      sp.Unit,
			USL:       sp.USL,
			LSL:       sp.LSL,
			Options:   sp.Options,
			Required:  sp.Required,
			SortOrder: sp.SortOrder,
		}
		if err := tx.Create(&tp).Error; err != nil {
			return fmt.Errorf("create test param %s: %w", sp.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

type seedDictTestCategorySpec struct {
	Code, Name, ParentCode string
	SortOrder              int
}

var seedDictTestCategories = []seedDictTestCategorySpec{
	// six top-level categories
	{"SIZE", "尺寸", "", 10},
	{"PERF", "性能", "", 20},
	{"APPEARANCE", "外观", "", 30},
	{"ELECTRICAL", "电气", "", 40},
	{"ENV", "环境", "", 50},
	{"RELIABILITY", "可靠性", "", 60},
	// ten locked child sets (D-24)
	{"SIZE-LEN", "长度", "SIZE", 11},
	{"SIZE-DIA", "直径", "SIZE", 12},
	{"SIZE-THK", "厚度", "SIZE", 13},
	{"PERF-ELEC", "电气", "PERF", 21},
	{"PERF-MECH", "机械", "PERF", 22},
	{"PERF-THERMAL", "热学", "PERF", 23},
	{"APPEARANCE-SCRATCH", "划伤", "APPEARANCE", 31},
	{"APPEARANCE-COLOR", "色差", "APPEARANCE", 32},
	{"APPEARANCE-FOREIGN", "异物", "APPEARANCE", 33},
	{"APPEARANCE-CHAR", "字符", "APPEARANCE", 34},
	{"ELECTRICAL-VOLT", "电压", "ELECTRICAL", 41},
	{"ELECTRICAL-CURR", "电流", "ELECTRICAL", 42},
	{"ELECTRICAL-POW", "功率", "ELECTRICAL", 43},
	{"ELECTRICAL-IMP", "阻抗", "ELECTRICAL", 44},
	{"ENV-TEMP", "温度", "ENV", 51},
	{"ENV-HUM", "湿度", "ENV", 52},
	{"ENV-VIB", "振动", "ENV", 53},
	{"RELIABILITY-AGE", "老化", "RELIABILITY", 61},
	{"RELIABILITY-LIFE", "寿命", "RELIABILITY", 62},
	{"RELIABILITY-MTBF", "MTBF", "RELIABILITY", 63},
}

func seedDictTestCategoriesInto(tx *gorm.DB, stats *SeedStats) error {
	for _, c := range seedDictTestCategories {
		var existing model.DictTestCategory
		err := tx.Where("code = ?", c.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup dict test category %s: %w", c.Code, err)
		}
		dc := model.DictTestCategory{
			Code:       c.Code,
			Name:       c.Name,
			ParentCode: c.ParentCode,
			SortOrder:  c.SortOrder,
			Enabled:    true,
		}
		if err := tx.Create(&dc).Error; err != nil {
			return fmt.Errorf("create dict test category %s: %w", c.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

// seedTestRecordsInto inserts a demo TestRecord + items so the NCR service can
// walk the create-from-NG path during smoke tests. Idempotent: skip when records
// already exist for the demo batch.
// phase3DemoBatchCode 是 Phase 3 种子专属的演示批次。
//
// 历史：早期版本直接把演示 TestRecord / NCR 挂到主演示批次 PRJ001-EVT-01，
// 导致 batch.TestBatchDetailAggregatesFromSeed（Phase 2）的
// counts.Records / counts.Ncrs 不再为 0；并且 board.TestDeleteTaskOwnership 在
// RESTRICT FK 下无法删该工单。改为独立批次后既保持 Phase 2 测试不变量，
// 又让 Phase 3 的演示数据可发现、可单独删除而不污染主营。
const phase3DemoBatchCode = "PRJ001-INSP-01"

// phase3DemoTaskTitle 是 Phase 3 演示任务标题。
const phase3DemoTaskTitle = "首件全检"

// ensurePhase3DemoBatchAndTask 幂等地返回 (batchID, taskID)，失败时返回错误。
// 不存在就创建：BATCH → 4 列 → 1 任务（已存在的部分跳过，FK 不会断）。
func ensurePhase3DemoBatchAndTask(tx *gorm.DB) (batchID, taskID uint, err error) {
	var p model.Product
	if err := tx.Where("code = ?", "PRJ001").First(&p).Error; err != nil {
		return 0, 0, fmt.Errorf("lookup product PRJ001: %w", err)
	}
	var b model.Batch
	err = tx.Where("code = ?", phase3DemoBatchCode).First(&b).Error
	switch {
	case err == nil:
		// 已存在
	case err == gorm.ErrRecordNotFound:
		now := time.Now()
		b = model.Batch{
			Code:        phase3DemoBatchCode,
			Name:        "Phase 3 检验演示",
			ProductID:   p.ID,
			Stage:       model.StageEVT,
			Status:      model.BatchStatusPlanned,
			PlanStartAt: &now,
			PlanQty:     10,
		}
		if err := tx.Create(&b).Error; err != nil {
			return 0, 0, fmt.Errorf("create phase3 demo batch: %w", err)
		}
	default:
		return 0, 0, fmt.Errorf("lookup phase3 demo batch: %w", err)
	}
	// 4 个简单看板列（不重用 Phase 2 列，状态独立）
	var cols []model.BoardColumn
	if err := tx.Where("batch_id = ?", b.ID).Find(&cols).Error; err != nil {
		return 0, 0, fmt.Errorf("lookup phase3 demo columns: %w", err)
	}
	colByName := make(map[string]uint, len(cols))
	for _, c := range cols {
		colByName[c.Name] = c.ID
	}
	for _, name := range []string{"待测", "测试中", "已完结", "阻塞"} {
		if _, ok := colByName[name]; ok {
			continue
		}
		var col model.BoardColumn
		col.BatchID = b.ID
		col.Name = name
		col.SortOrder = int(0 + len(colByName))
		col.IsTerminal = name == "已完结"
		switch name {
		case "待测":
			col.Color = "#909399"
		case "测试中":
			col.Color = "#67c23a"
		case "已完结":
			col.Color = "#909399"
		case "阻塞":
			col.Color = "#f56c6c"
		}
		if err := tx.Create(&col).Error; err != nil {
			return 0, 0, fmt.Errorf("create phase3 demo column %s: %w", name, err)
		}
		colByName[name] = col.ID
	}
	var t model.TestTask
	err = tx.Where("batch_id = ? AND title = ?", b.ID, phase3DemoTaskTitle).
		First(&t).Error
	switch {
	case err == nil:
		// 已存在：若旧库的演示任务未指派（live-smoke ISSUE-E），补指派给 tester1，
		// 保证 SubmitRecordTx 的 ownership 校验对 tester1 通过。幂等：已指派则不动。
		if t.AssigneeID == nil {
			var u model.User
			if e := tx.Where("username = ?", "tester1").First(&u).Error; e == nil {
				if e := tx.Model(&model.TestTask{}).Where("id = ?", t.ID).
					Update("assignee_id", u.ID).Error; e != nil {
					return 0, 0, fmt.Errorf("backfill phase3 demo task assignee: %w", e)
				}
			}
		}
	case err == gorm.ErrRecordNotFound:
		descCol := colByName["测试中"]
		// 演示任务指派给 tester1：SubmitRecordTx 强制 ownership（D-18，admin 旁路、
		// tester 必须是 assignee）。早期版本未指派 → tester1 提交 403，演示主线断在
		// 提交环节（live-smoke ISSUE-E）。指派后 tester1 即可走通完整检验上报闭环。
		tester1ID := func() *uint {
			var u model.User
			if e := tx.Where("username = ?", "tester1").First(&u).Error; e != nil {
				return nil
			}
			return &u.ID
		}()
		t = model.TestTask{
			BatchID:    b.ID,
			ColumnID:   descCol,
			SortOrder:  0,
			Title:      phase3DemoTaskTitle,
			Priority:   model.TaskPriorityNormal,
			AssigneeID: tester1ID,
		}
		if err := tx.Create(&t).Error; err != nil {
			return 0, 0, fmt.Errorf("create phase3 demo task: %w", err)
		}
	default:
		return 0, 0, fmt.Errorf("lookup phase3 demo task: %w", err)
	}
	return b.ID, t.ID, nil
}

func seedTestRecordsInto(tx *gorm.DB, stats *SeedStats) error {
	demoBatchID, demoTaskID, err := ensurePhase3DemoBatchAndTask(tx)
	if err != nil {
		return err
	}

	// 幂等：本演示任务已有任意 TestRecord 时直接跳过。
	var existing int64
	if err := tx.Model(&model.TestRecord{}).
		Where("task_id = ? AND batch_id = ?", demoTaskID, demoBatchID).
		Count(&existing).Error; err != nil {
		return fmt.Errorf("count test records: %w", err)
	}
	if existing > 0 {
		stats.Skipped += 2
		return nil
	}

	tester1ID := func() uint {
		var u model.User
		if err := tx.Where("username = ?", "tester1").First(&u).Error; err != nil {
			return 0
		}
		return u.ID
	}()

	now := time.Now()
	rec := model.TestRecord{
		TaskID:     demoTaskID,
		BatchID:    demoBatchID,
		SampleNo:   "EVT01-001",
		Result:     model.JudgementNG,
		Remark:     "首批回流 NG",
		TestedByID: &tester1ID,
		TestedAt:   now,
	}
	if err := tx.Create(&rec).Error; err != nil {
		return fmt.Errorf("create test record: %w", err)
	}
	stats.Inserted++

	var voltParam model.TestParam
	if err := tx.Where("code = ?", "VOLT-001").First(&voltParam).Error; err != nil && err != gorm.ErrRecordNotFound {
		return fmt.Errorf("lookup voltage param: %w", err)
	}
	if voltParam.ID == 0 {
		return nil
	}

	measured := 2.8
	item := model.TestRecordItem{
		RecordID:    rec.ID,
		ParamID:     voltParam.ID,
		ValueNum:    &measured,
		Judgement:   model.JudgementNG,
		DefectCode:  "ELECTRICAL-VOLT",
		DefectNote:  "实测 2.8V < LSL 3.0V",
		SnapshotLSL: voltParam.LSL,
		SnapshotUSL: voltParam.USL,
	}
	if err := tx.Create(&item).Error; err != nil {
		return fmt.Errorf("create test record item: %w", err)
	}
	stats.Inserted++

	// 第二条：放在 PRJ002 既有演示批次上（无 task 关联 → NULL task_id）。
	// 此处保留为演示「跨批次查记录」语义；如果演示需要 task 关联可改为 PRJ002-INSP-01。
	var otherBatch model.Batch
	if err := tx.Where("code = ?", "PRJ002-EVT-01").First(&otherBatch).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil
	}
	if otherBatch.ID == 0 {
		return nil
	}
	otherRec := model.TestRecord{
		TaskID:     demoTaskID,
		BatchID:    otherBatch.ID,
		SampleNo:   "EVT01-002",
		Result:     model.JudgementOK,
		TestedByID: &tester1ID,
		TestedAt:   now,
	}
	if err := tx.Create(&otherRec).Error; err != nil {
		return fmt.Errorf("create other test record: %w", err)
	}
	stats.Inserted++
	return nil
}

func fptr(v float64) *float64 { return &v }

// —— Phase 5 NCR / 8D 字典与种子（D-40 / Fix 3.3）——

type seedDictDefectCategorySpec struct {
	Code, Name, ParentCode, Severity string
	SortOrder                        int
}

// seedDictDefectCategories covers at least the codes used by the demo NCRs and
// mirrors the typical 5M1E defect taxonomy.
var seedDictDefectCategories = []seedDictDefectCategorySpec{
	{"APPEARANCE", "外观不良", "", "minor", 10},
	{"APPEARANCE-SCRATCH", "外观划伤", "APPEARANCE", "minor", 11},
	{"APPEARANCE-FOREIGN", "外观异物", "APPEARANCE", "minor", 12},
	{"DIMENSION", "尺寸超差", "", "major", 20},
	{"DIMENSION-OOT", "尺寸超差", "DIMENSION", "major", 21},
	{"ASSEMBLY", "装配不良", "", "major", 30},
	{"ASSEMBLY-GAP", "装配间隙", "ASSEMBLY", "major", 31},
	{"FUNCTION", "功能失效", "", "critical", 40},
	{"FUNCTION-FAIL", "功能失效", "FUNCTION", "critical", 41},
	{"ELECTRICAL-VOLT", "电压异常", "", "critical", 50},
	{"ELECTRICAL-CURR", "电流异常", "", "critical", 51},
}

func seedDictDefectCategoriesInto(tx *gorm.DB, stats *SeedStats) error {
	for _, c := range seedDictDefectCategories {
		var existing model.DictDefectCategory
		err := tx.Where("code = ?", c.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup dict defect category %s: %w", c.Code, err)
		}
		dc := model.DictDefectCategory{
			Code:       c.Code,
			Name:       c.Name,
			ParentCode: c.ParentCode,
			Severity:   c.Severity,
			SortOrder:  c.SortOrder,
			Enabled:    true,
		}
		if err := tx.Create(&dc).Error; err != nil {
			return fmt.Errorf("create dict defect category %s: %w", c.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

// seedNcrSpec describes one demo NCR.
type seedNcrSpec struct {
	Code, Title, Description, DefectCode, Severity string
	Status                                         model.NcrStatus
	OwnerUsername, ReporterUsername                string
	HasTeam                                        bool
	HasCauses                                      bool
	HasICA                                         bool
	SignByUsername                                 string // empty = no sign
	Disposition                                    model.NcrDisposition
	DueOffsetDays                                  int
}

var seedNcrSpecs = []seedNcrSpec{
	{
		Code:           "NCR-20260808-001",
		Title:          "电压异常首批回流",
		Description:    "回流焊后实测电压 2.8V，超 LSL=3.0V；首批 10 台全数 NG。",
		DefectCode:     "ELECTRICAL-VOLT",
		Severity:       "major",
		Status:         model.NcrStatusOpen,
		OwnerUsername:  "tester2",
		ReporterUsername: "tester2",
		HasTeam:        true,
		DueOffsetDays:  -7,
	},
	{
		Code:           "NCR-20260808-002",
		Title:          "机加主轴磨损根因调查",
		Description:    "DVT-01 振动测试中主轴端跳动超 USL=0.05mm，连续 3 台复现。",
		DefectCode:     "DIMENSION-OOT",
		Severity:       "critical",
		Status:         model.NcrStatusCorrective,
		OwnerUsername:  "admin",
		ReporterUsername: "tester2",
		HasTeam:        true,
		HasCauses:      true,
		HasICA:         true,
		DueOffsetDays:  -3,
	},
	// Phase 7 D-13: NCR#3 closed — drives problem_library non-empty for ANLY-05 demo。
	// 已结案的 8D 全流程演示 NCR：welding-defect + critical + closed + rework 处置；
	// seedProblemLibraryForNcr3 据此 NCR 沉淀一条 problem_library 记录（重启幂等）。
	{
		Code:           "NCR-20260808-003",
		Title:          "焊点虚焊批量不良（已结案）",
		Description:    "EVT-DEMO 焊点虚焊批量不良，已 8D 全流程结案并沉淀进问题库。",
		DefectCode:     "welding-defect",
		Severity:       "critical",
		Status:         model.NcrStatusClosed,
		OwnerUsername:  "admin",
		ReporterUsername: "tester1",
		HasTeam:        true,
		HasCauses:      true,
		HasICA:         true,
		SignByUsername: "admin",
		Disposition:    model.NcrDispositionRework,
		DueOffsetDays:  -30,
	},
}

// seedNcrsInto inserts the two demo NCRs along with team, causes, and 8D steps
// needed to exercise the lifecycle end-to-end.
func seedNcrsInto(tx *gorm.DB, stats *SeedStats) error {
	demoBatchID, demoTaskID, err := ensurePhase3DemoBatchAndTask(tx)
	if err != nil {
		return err
	}

	userID := func(username string) uint {
		var u model.User
		if err := tx.Where("username = ?", username).First(&u).Error; err != nil {
			return 0
		}
		return u.ID
	}

	for _, spec := range seedNcrSpecs {
		var existing model.Ncr
		err := tx.Where("code = ?", spec.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup ncr %s: %w", spec.Code, err)
		}

		owner := userID(spec.OwnerUsername)
		reporter := userID(spec.ReporterUsername)
		due := time.Now().Add(time.Duration(spec.DueOffsetDays) * 24 * time.Hour)

		// Phase 7 07-02：honor spec.Disposition when set（非空用 spec 值；空则回退 Undecided）。
		// 既有 NCR#1/#2 未设 Disposition（零值 ""），行为不变；NCR#3 显式设 Rework。
		disposition := model.NcrDispositionUndecided
		if spec.Disposition != "" {
			disposition = spec.Disposition
		}

		batchID := demoBatchID
		taskID := demoTaskID
		ncr := model.Ncr{
			Code:         spec.Code,
			Title:        spec.Title,
			Description:  spec.Description,
			Status:       spec.Status,
			Severity:     model.NcrSeverity(spec.Severity),
			Disposition:  disposition,
			BatchID:      &batchID,
			TaskID:       &taskID,
			DefectCode:   spec.DefectCode,
			OwnerID:      &owner,
			ReportedByID: &reporter,
			DueAt:        &due,
		}
		if err := tx.Create(&ncr).Error; err != nil {
			return fmt.Errorf("create ncr %s: %w", spec.Code, err)
		}
		stats.Inserted++

		if !spec.HasTeam && !spec.HasCauses && !spec.HasICA {
			continue
		}

		// Team: admin leader + tester1 + tester2 (for NCR2 only).
		if spec.HasTeam {
			adminID := userID("admin")
			tester1ID := userID("tester1")
			tester2ID := userID("tester2")
			members := []struct {
				uid  uint
				role string
			}{
				{adminID, "leader"},
				{tester1ID, "工艺"},
				{tester2ID, "研发"},
			}
			for _, m := range members {
				tm := model.NcrTeamMember{
					NcrID:    ncr.ID,
					UserID:   m.uid,
					RoleInD8: m.role,
				}
				if err := tx.Create(&tm).Error; err != nil {
					return fmt.Errorf("create team member for %s: %w", spec.Code, err)
				}
				stats.Inserted++
			}
		}

		// Causes: 6 categories + 1 root + 1 level=2 sub-cause.
		if spec.HasCauses {
			categoryCauses := []struct {
				Category string
				Content  string
				IsRoot   bool
				Parent   *uint
			}{
				{"man", "操作员未确认治具就绪", false, nil},
				{"machine", "主轴端跳动 0.06mm", true, nil},
				{"material", "来料轴杆硬度偏低", false, nil},
				{"method", "现行 SOP 未规定预热", false, nil},
				{"measurement", "测量治具校准过期", false, nil},
				{"environment", "车间湿度超 80%RH", false, nil},
			}
			var machineRoot *uint
			for _, c := range categoryCauses {
				level := 1
				cause := model.NcrCause{
					NcrID:    ncr.ID,
					Category: model.CauseCategory(c.Category),
					Content:  c.Content,
					Level:    level,
					IsRoot:   c.IsRoot,
				}
				if err := tx.Create(&cause).Error; err != nil {
					return fmt.Errorf("create cause %s/%s: %w", spec.Code, c.Category, err)
				}
				stats.Inserted++
				if c.Category == "machine" {
					id := cause.ID
					machineRoot = &id
				}
			}
			if machineRoot != nil {
				sub := model.NcrCause{
					NcrID:    ncr.ID,
					Category: model.CauseCategoryMachine,
					Content:  "5Why: 主轴端跳动 → 维护周期未按时",
					ParentID: machineRoot,
					Level:    2,
				}
				if err := tx.Create(&sub).Error; err != nil {
					return fmt.Errorf("create 5Why sub-cause: %w", err)
				}
				stats.Inserted++
			}

			// D-step audit & completion for NCR2.
			now := time.Now()
			for _, step := range []model.DStep{model.DStepD1, model.DStepD2, model.DStepD3, model.DStepD4} {
				ownerID := userID(spec.OwnerUsername)
				s := model.NcrStep{
					NcrID:       ncr.ID,
					Step:        step,
					Content:     "demo seed: " + string(step),
					Conclusion:  "demo seed: conclusion for " + string(step),
					OwnerID:     &ownerID,
					CompletedAt: &now,
				}
				if err := tx.Create(&s).Error; err != nil {
					return fmt.Errorf("create step %s: %w", step, err)
				}
				stats.Inserted++
			}
		}

		// Phase 7 07-REVIEW WR-05 fix：honor spec.SignByUsername（仅 NCR#3 设置 "admin"）。
		// 既有的 NCR#1/#2 未设该字段，行为不变；NCR#3 docstring 描述「已结案 8D 全流程」，
		// 缺签名会让未来任何「signed_at 必须先于 closed」的状态机校验拒绝该行。
		// 用 Updates 走 map 避免 GORM 对零值字段的 skip（*uint 指针 + *time.Time）。
		if spec.SignByUsername != "" {
			signerID := userID(spec.SignByUsername)
			if signerID != 0 {
				signedAt := time.Now()
				if err := tx.Model(&ncr).Updates(map[string]any{
					"signed_by_id": signerID,
					"signed_at":    signedAt,
				}).Error; err != nil {
					return fmt.Errorf("sign ncr %s: %w", spec.Code, err)
				}
			}
		}

		// Phase 7 07-REVIEW WR-05 fix：honor spec.HasICA for NCR#3。
		// seedNcrIcaScopesInto 已硬编码处理 NCR-20260808-002（corrective）；NCR#3（closed）
		// 在 spec 里也写了 HasICA: true 但既有路径不命中它，导致 spec 是死配置。
		// 此处对「除 NCR#2 外任何 HasICA=true 的 spec」补 3 段 ICA，让 spec 与 DB 一致。
		// 段数小于 NCR#2（5/3/2 vs 10/5/3）以反映「已结案」的清理后状态。
		if spec.HasICA && spec.Code != "NCR-20260808-002" {
			icaSegments := []struct {
				Segment model.NcrIcaSegment
				Qty     int
				Action  model.NcrIcaAction
				Note    string
			}{
				{model.IcaSegmentStock, 5, model.IcaActionRework, "库存 5 件隔离返工"},
				{model.IcaSegmentWip, 3, model.IcaActionReworkSelect, "在制 3 件挑选返工"},
				{model.IcaSegmentShipped, 2, model.IcaActionUseAsIs, "已出货 2 件让步接收"},
			}
			icaNow := time.Now()
			for _, s := range icaSegments {
				var existingScope model.NcrIcaScope
				scopeErr := tx.Where("ncr_id = ? AND segment = ?", ncr.ID, s.Segment).First(&existingScope).Error
				switch {
				case scopeErr == nil:
					continue
				case scopeErr != gorm.ErrRecordNotFound:
					return fmt.Errorf("lookup ica scope %s/%s: %w", spec.Code, s.Segment, scopeErr)
				}
				scope := model.NcrIcaScope{
					NcrID:       ncr.ID,
					Segment:     s.Segment,
					Qty:         s.Qty,
					Action:      s.Action,
					EffectiveAt: icaNow,
					Note:        s.Note,
				}
				if err := tx.Create(&scope).Error; err != nil {
					return fmt.Errorf("create ica scope %s/%s: %w", spec.Code, s.Segment, err)
				}
				stats.Inserted++
			}
		}
	}
	return nil
}

// seedNcrIcaScopesInto attaches ICA segments to NCR2 (corrective) by code.
func seedNcrIcaScopesInto(tx *gorm.DB, stats *SeedStats) error {
	var ncr model.Ncr
	if err := tx.Where("code = ?", "NCR-20260808-002").First(&ncr).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	now := time.Now()
	segments := []struct {
		Segment model.NcrIcaSegment
		Qty     int
		Action  model.NcrIcaAction
		Note    string
	}{
		{model.IcaSegmentStock, 10, model.IcaActionRework, "库存 10 件隔离返工"},
		{model.IcaSegmentWip, 5, model.IcaActionReworkSelect, "在制 5 件挑选返工"},
		{model.IcaSegmentShipped, 3, model.IcaActionUseAsIs, "已出货 3 件让步接收"},
	}
	for _, s := range segments {
		var existing model.NcrIcaScope
		err := tx.Where("ncr_id = ? AND segment = ?", ncr.ID, s.Segment).First(&existing).Error
		switch {
		case err == nil:
			continue
		case err != gorm.ErrRecordNotFound:
			return err
		}
		scope := model.NcrIcaScope{
			NcrID:       ncr.ID,
			Segment:     s.Segment,
			Qty:         s.Qty,
			Action:      s.Action,
			EffectiveAt: now,
			Note:        s.Note,
		}
		if err := tx.Create(&scope).Error; err != nil {
			return fmt.Errorf("create ica scope %s: %w", s.Segment, err)
		}
		stats.Inserted++
	}
	return nil
}

// —— Phase 7 仪表盘 / 问题库种子（07-02 / D-13）——

// seedProblemLibraryForNcr3 把 NCR#3（closed）沉淀一条 problem_library 记录，让 ANLY-05
// 仪表盘 demo 启动即非空（D-13）。
//
// 幂等：先查 NCR#3 是否存在（不存在返 nil —— seed 顺序容忍），再查 problem_library 是否已有
// 该 ncr_id（已有则 Skipped++ 返 nil）；否则 Create 一条 + Inserted++。
//
// 不走 service 层（seed 是系统级写入，绕过 service 与 state machine；与既有 seedNcrsInto 同模式）。
// root_causes_json / pca_summary 是硬编码演示内容（演示叙事：虚焊 → SOP 升级 + FMEA RPN 下降）。
func seedProblemLibraryForNcr3(tx *gorm.DB, stats *SeedStats) error {
	var ncr model.Ncr
	if err := tx.Where("code = ?", "NCR-20260808-003").First(&ncr).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// NCR#3 不存在 —— seed 顺序未到或部分种；幂等跳过（不阻断其它 seed）
			return nil
		}
		return fmt.Errorf("lookup NCR#3 for problem_library: %w", err)
	}

	var existing model.ProblemLibrary
	err := tx.Where("ncr_id = ?", ncr.ID).First(&existing).Error
	switch {
	case err == nil:
		stats.Skipped++
		return nil
	case err != gorm.ErrRecordNotFound:
		return fmt.Errorf("lookup problem_library for NCR#3: %w", err)
	}

	rootJSON := `[{"id":1,"category":"man","content":"操作员未确认治具就绪"},{"id":2,"category":"machine","content":"主轴端跳动超差"},{"id":3,"category":"material","content":"来料轴杆硬度偏低"}]`
	entry := model.ProblemLibrary{
		NcrID:          ncr.ID,
		DefectCode:     ncr.DefectCode,
		Severity:       string(ncr.Severity),
		RootCausesJSON: rootJSON,
		PCASummary:     "seed: 已更新焊接 SOP v3.2（预热温度 180℃ → 200℃），FMEA RPN 从 32 降至 8，控制计划新增 AOI 自动复检项",
	}
	if err := tx.Create(&entry).Error; err != nil {
		return fmt.Errorf("create problem_library for NCR#3: %w", err)
	}
	stats.Inserted++
	return nil
}

// —— Phase 6 调度引擎种子（06-01a / D-26）——

// seedScheduleJobSpec 描述一个内置调度任务。
type seedScheduleJobSpec struct {
	Code     string
	Name     string
	CronSpec string
	Handler  string
	Remark   string
}

// seedScheduleJobSpecs 是 06-01a must_haves 锁定的 3 个内置任务：
//
//	attachment_gc              "0 3 * * *"  每日 03:00 清理 temp+过期附件（Phase 4 已有 RunGC，此处只挂调度）
//	overdue_task_reminder      "0 9 * * *"  每日 09:00 扫描非终态、超过 staleThreshold 未更新的工单
//	auto_report_completed_batch "0 9 * * *" 每日 09:00 给完工批次自动生成测试报告（Q5 default cadence）
//
// auto_report 与 overdue_task_reminder 共用 09:00 是 Q5 的默认决议（06-VALIDATION.md）。
// 修改任一 cron_spec 走 UI/PATCH 端点（06-01b），不是改 seed。
var seedScheduleJobSpecs = []seedScheduleJobSpec{
	{
		Code:     "attachment_gc",
		Name:     "附件清理（temp + 过期）",
		CronSpec: "0 3 * * *",
		Handler:  "attachment_gc",
		Remark:   "每日 03:00 扫描 state=temp 且 temp_until 已过期的附件，DB+物理文件双删",
	},
	{
		Code:     "overdue_task_reminder",
		Name:     "工单停滞扫描",
		CronSpec: "0 9 * * *",
		Handler:  "overdue_task_reminder",
		Remark:   "每日 09:00 扫描停留在非终态列且 7 天未更新的工单（TestTask 无 due_at，以 updated_at 计 staleness）",
	},
	{
		Code:     "auto_report_completed_batch",
		Name:     "完工批次自动出报告",
		CronSpec: "0 9 * * *",
		Handler:  "auto_report_completed_batch",
		Remark:   "每日 09:00 给 status=completed 批次套默认模板生成测试报告（Q5 default cadence；06-02a 提供 ReportGenerator 实现）",
	},
}

// seedScheduleJobsInto 注入 3 个内置调度任务（按 code 幂等）。
//
// next_run_at 在种入时按 cron_spec 解析出下一次执行时间（cron.ParseStandard + Next），
// 避免「种入立即触发」让每日任务在重启时多跑一次。
//
// 失败容忍：若 cron_spec 解析失败（不应发生 —— 三条 spec 都是硬编码合法 cron），
// 返 nil 而非 err，让上层 seed 完成 —— 不让调度种子阻塞业务 seed。
func seedScheduleJobsInto(tx *gorm.DB, stats *SeedStats) error {
	for _, spec := range seedScheduleJobSpecs {
		var existing model.ScheduleJob
		err := tx.Where("code = ?", spec.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup schedule job %s: %w", spec.Code, err)
		}

		nextRun, pErr := computeNextRunAt(spec.CronSpec, time.Now())
		if pErr != nil {
			slog.Warn("seed schedule job: skip bad cron_spec (hardcoded spec — should not happen)",
				"code", spec.Code, "cron", spec.CronSpec, "err", pErr)
			continue
		}
		job := model.ScheduleJob{
			Code:      spec.Code,
			Name:      spec.Name,
			CronSpec:  spec.CronSpec,
			Handler:   spec.Handler,
			Status:    model.JobStatusEnabled,
			NextRunAt: &nextRun,
			Remark:    spec.Remark,
		}
		if err := tx.Create(&job).Error; err != nil {
			return fmt.Errorf("create schedule job %s: %w", spec.Code, err)
		}
		stats.Inserted++
	}
	return nil
}

// computeNextRunAt 用 robfig/cron v3 的标准 5-field parser 解析 spec，返回 from 之后下一次执行时间。
//
// 调度器与 seed 共用此 helper（避免 seed 静默内联一份 cron 解析逻辑）。
// 与 dispatcher.go 中的 computeNextRun 函数实现一致 —— 此处独立一份避免 seed→schedule 的依赖环
// （db 包不依赖 service 包）。D-27 不变量：seed 不能 import internal/service/...。
func computeNextRunAt(spec string, from time.Time) (time.Time, error) {
	sched, err := cron.ParseStandard(spec)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse cron %q: %w", spec, err)
	}
	return sched.Next(from), nil
}

// —— Phase 6 06-03b Mock ERP/MES 同步配置种子（D-27 append-only，与 06-01a schedule 同款模式）——

// seedSyncConfigSpec 描述一个内置 Mock ERP/MES 同步配置。
type seedSyncConfigSpec struct {
	Code      string
	Name      string
	System    string
	Direction model.SyncDirection
	Endpoint  string
	AuthType  string
	Enabled   bool
	Remark    string
}

// seedSyncConfigSpecs 是 06-03b must_haves 锁定的 2 个内置 Mock ERP/MES 配置：
//
//	erp_mock_inbound   ERP inbound，启用 —— 主演示载体（admin 触发后立即生成 demo payload）
//	mes_mock_inbound   MES inbound，禁用 —— 备用通道（admin 启用后可演示）
//
// Endpoint 走 mock:// scheme，明示这是 Mock 而非真实 URL（避免被误读为真实集成）。
// AuthType 用 api_key（占位；Mock 永远不会发出真实 HTTP 请求）。
var seedSyncConfigSpecs = []seedSyncConfigSpec{
	{
		Code:      "erp_mock_inbound",
		Name:      "Mock ERP 同步（演示）",
		System:    "erp",
		Direction: model.SyncDirectionInbound,
		Endpoint:  "mock://erp.local/api/v1",
		AuthType:  "api_key",
		Enabled:   true,
		Remark:    "Mock ERP/MES 同步切片：演示 admin 触发后从 ncrs + batches 表派生 ERP 响应负载（06-03b Q3 locked Option A）",
	},
	{
		Code:      "mes_mock_inbound",
		Name:      "Mock MES 同步（演示）",
		System:    "mes",
		Direction: model.SyncDirectionInbound,
		Endpoint:  "mock://mes.local/api/v1",
		AuthType:  "api_key",
		Enabled:   false,
		Remark:    "Mock ERP/MES 同步切片：MES 通道默认禁用；admin 启用后可手动触发演示",
	},
}

// seedSyncConfigsInto 注入 2 个内置 Mock ERP/MES 同步配置（按 code 幂等）。
//
// 与 seedScheduleJobsInto 同款模式：查 code 唯一 → 有跳过 / 无插入。
// 失败容忍：insert 失败直接返 err 让上层事务回滚（与 schedule 一致；与 schedule 不同，
// sync_config 没有 cron spec 需要解析，不会失败容忍 skip）。
func seedSyncConfigsInto(tx *gorm.DB, stats *SeedStats) error {
	for _, spec := range seedSyncConfigSpecs {
		var existing model.SyncConfig
		err := tx.Where("code = ?", spec.Code).First(&existing).Error
		switch {
		case err == nil:
			stats.Skipped++
			continue
		case err != gorm.ErrRecordNotFound:
			return fmt.Errorf("lookup sync config %s: %w", spec.Code, err)
		}
		cfg := model.SyncConfig{
			Code:      spec.Code,
			Name:      spec.Name,
			System:    spec.System,
			Direction: spec.Direction,
			Endpoint:  spec.Endpoint,
			AuthType:  spec.AuthType,
			Enabled:   spec.Enabled,
			Remark:    spec.Remark,
		}
		if err := tx.Create(&cfg).Error; err != nil {
			return fmt.Errorf("create sync config %s: %w", spec.Code, err)
		}
		stats.Inserted++
	}
	return nil
}