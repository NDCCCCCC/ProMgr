// Package sync 承载外部系统 Mock ERP/MES 同步的业务用例层（Phase 6 06-03b）。
//
// **不变量**（scripts/check_layering.sh 守卫）：
//   - 本包不得 import gin-gonic/gin
//   - 本包不得 import net/http
//
// 业务错误以 service.BusinessError 形式表达；handler 层把 sentinel 映射到 HTTP/code。
// 错误哨兵 re-export 在 errors.go；本文件提供 Service 聚合根 + 配置 CRUD。
//
// **RED 阶段（本提交）**：所有被测方法返 errRedPhase；4 plan-named 测试均失败。
// GREEN 阶段替换为真实实装（CRUD + MockRun + RetryLog）。
package sync

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// errRedPhase 是 RED 阶段的占位错误；GREEN 阶段被真实业务逻辑替换。
//
// 用非哨兵 error（非 service.ErrValidation 等）避免 RED 测试因 sentinel 巧合
// 假 GREEN（同款 04-02 deviation #4 教训）。
var errRedPhase = errors.New("sync: RED phase stub — pending GREEN implementation")

// Service 是外部系统集成业务用例聚合根（Mock ERP/MES）。
//
// 仅持 DB 句柄：Mock 是纯计算 + DB 查询，无外部 HTTP / SSE hub / 附件依赖
// （与 import 服务的多参 constructor 不同）。NewService(db) 签名与 06-01b 一致，
// main.go 装配点无需改动。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// CreateConfigInput 是 CreateConfig 的入参。
type CreateConfigInput struct {
	Code      string
	Name      string
	System    string
	Direction model.SyncDirection
	Endpoint  string
	AuthType  string
	Enabled   bool
	Remark    string
}

// UpdateConfigInput 是 UpdateConfig 的入参。指针字段为 nil 表示不更新。
type UpdateConfigInput struct {
	Name     *string
	Endpoint *string
	AuthType *string
	Enabled  *bool
	Remark   *string
}

// CreateConfig 新建同步配置。权限 sync:write；code 唯一。
//
// RED stub：返 errRedPhase。GREEN 阶段实装 CRUD（mirror material.Service.Create）。
func (s *Service) CreateConfig(ctx context.Context, a actor.Actor, in CreateConfigInput) (*model.SyncConfig, error) {
	_ = ctx
	_ = a
	_ = in
	return nil, errRedPhase
}

// ListConfigs 列出所有同步配置（含禁用）。权限 sync:read。
func (s *Service) ListConfigs(ctx context.Context, a actor.Actor) ([]model.SyncConfig, error) {
	_ = ctx
	_ = a
	return nil, errRedPhase
}

// GetConfig 取单个同步配置。权限 sync:read。
func (s *Service) GetConfig(ctx context.Context, a actor.Actor, id uint) (*model.SyncConfig, error) {
	_ = ctx
	_ = a
	_ = id
	return nil, errRedPhase
}

// UpdateConfig 更新同步配置。权限 sync:write；id 必须存在。
func (s *Service) UpdateConfig(ctx context.Context, a actor.Actor, id uint, in UpdateConfigInput) (*model.SyncConfig, error) {
	_ = ctx
	_ = a
	_ = id
	_ = in
	return nil, errRedPhase
}

// DeleteConfig 删除同步配置。权限 sync:write；id 必须存在。
func (s *Service) DeleteConfig(ctx context.Context, a actor.Actor, id uint) error {
	_ = ctx
	_ = a
	_ = id
	return errRedPhase
}

// Compile-time guard: ensure Service stays in sync with the constructor signature
// expected by main.go (06-01b 已装配 sync.NewService(gdb))。
var _ = service.ErrForbidden
