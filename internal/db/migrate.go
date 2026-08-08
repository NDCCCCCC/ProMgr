// Package db 负责数据库连接、schema 迁移与种子数据。
//
// 所有 DB 访问都走 GORM 抽象，不写方言特化 SQL —— 保留切 MySQL 的能力
// （只需替换 Dialector，models / migrations / queries 全部不变）。
package db

import (
	"log/slog"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
)

// AllModels 是全部需要 AutoMigrate 的实体，顺序按依赖拓扑排列
// （被引用的表在前），保证 DB 级外键在建表时即可解析。
//
// D-01：Phase 1 一次性建完全部表 schema，后续阶段只写业务代码不改表。
func AllModels() []any {
	return []any{
		// —— 认证与 RBAC ——
		&model.User{},
		&model.Permission{},
		&model.RolePermission{},

		// —— 产品与批次 ——
		&model.Product{},
		&model.Batch{},

		// —— 看板（D-20 可演集的 schema 基座）——
		&model.BoardColumn{},
		&model.TestTask{},

		// —— 检验（动态表单 + USL/LSL 判定）——
		&model.TestParam{},
		&model.TestRecord{},
		&model.TestRecordItem{},

		// —— 附件（扁平 biz_type + biz_id，非 polymorphic tag）——
		&model.Attachment{},

		// —— 异常单 NCR / 8D ——
		&model.Ncr{},
		&model.NcrStep{},
		&model.NcrCause{},
		&model.NcrTeamMember{},

		// —— 物料（lifecycle 含 LTB）——
		&model.Material{},
		&model.Supplier{},
		&model.MaterialSupplier{},
		&model.MaterialAlt{},

		// —— 报表（含 Phase 6 预留字段 D-08 / D-09）——
		&model.ReportTemplate{},
		&model.ReportInstance{},

		// —— 调度与集成 ——
		&model.ScheduleJob{},
		&model.ScheduleLog{},
		&model.SyncConfig{},
		&model.SyncLog{},

		// —— 字典 ——
		&model.DictDefectCategory{},
		&model.DictStageGate{},
		// —— Phase 3 检验字典（D-02，独立表不复用 defect_categories）——
		&model.DictTestCategory{},

		// —— 列方案（Phase 4 D-09 NEW；独立表，无外键依赖）——
		&model.ColumnScheme{},
		// —— NCR/8D Phase 5 schema increments ——
		&model.NcrIcaScope{},
		&model.ProblemLibrary{},
	}
}

// Migrate 建出全部表结构。
//
// 幂等：重复调用不报错、不丢数据、不重复写入（TestAutoMigrateIdempotent 守卫）。
// GORM AutoMigrate 只做加法（建表 / 加列 / 加索引），不删列不改类型 ——
// 这正是 MVP 想要的语义：schema 演进永不破坏存量演示数据。
func Migrate(db *gorm.DB) error {
	models := AllModels()
	if err := db.AutoMigrate(models...); err != nil {
		return err
	}
	slog.Info("migrate: schema ready", "tables", len(models))
	return nil
}
