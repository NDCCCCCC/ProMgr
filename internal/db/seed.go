package db

import (
	"fmt"
	"log/slog"
	"time"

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