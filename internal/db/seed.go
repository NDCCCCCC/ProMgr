package db

import (
	"fmt"
	"log/slog"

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
// （3 Product + 4 Batch + 4 BoardColumn + 8 TestTask）由 01-03 扩展。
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

	slog.Info("seed: done", "inserted", stats.Inserted, "skipped", stats.Skipped)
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
