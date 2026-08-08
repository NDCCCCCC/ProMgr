// Package model 定义 ProMgr 的全部 GORM 实体。
//
// 架构约定（Phase 1 锁定，后续阶段不得违反）：
//   - D-02 枚举字段一律「字符串枚举 + Go 常量」：`type Stage string` + `const StageEVT Stage = "EVT"`。
//     DB 内可读（演示可直接开库给评审者看），新增枚举值不需要迁移存量行。
//   - D-03 公共字段用 BaseModel 嵌入，**不含 DeletedAt**（禁用 GORM 软删除）。
//     业务上的「停用」用显式 status 字段表达，避免软删除隐式过滤污染 Phase 7 报表聚合。
//   - D-05 引用完整性走 DB 级外键真约束（constraint:OnDelete:RESTRICT,OnUpdate:CASCADE）。
//     例外：Attachment 走扁平 biz_type + biz_id，建不了外键，由 service 层事务保证。
//   - D-06 时间字段一律 UTC 存储（time.Time），DSN 不加 loc 魔法。
package model

import "time"

// BaseModel 是所有实体的公共字段。
//
// 刻意不包含 gorm.DeletedAt：本系统禁用软删除（D-03）。
// 需要「停用/失效」语义的实体一律用显式 status 字段（例如 Product.Status）。
type BaseModel struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
