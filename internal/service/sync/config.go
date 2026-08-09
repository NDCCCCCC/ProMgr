// Package sync 承载外部系统 Mock ERP/MES 同步的业务用例层（Phase 6 06-03b）。
//
// **不变量**（scripts/check_layering.sh 守卫）：
//   - 本包不得 import gin-gonic/gin
//   - 本包不得 import net/http
//
// 业务错误以 service.BusinessError 形式表达；handler 层把 sentinel 映射到 HTTP/code。
// 错误哨兵 re-export 在 errors.go；本文件提供 Service 聚合根 + 配置 CRUD。
package sync

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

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
func (s *Service) CreateConfig(ctx context.Context, a actor.Actor, in CreateConfigInput) (*model.SyncConfig, error) {
	if !a.HasPerm(model.PermSyncWrite) {
		return nil, service.ErrForbidden
	}
	if in.Code == "" || in.Name == "" || in.System == "" {
		return nil, service.Validation(map[string]string{
			"code":    "required",
			"name":    "required",
			"system":  "required",
		})
	}
	// WR-08: 枚举值校验。原实现只查非空，不查是否在合法集合内 —— admin 可存
	// Direction="sideways" / System="fake-system" 等垃圾值，污染列表视图与未来真实集成。
	// System 取值集对齐 model.SyncConfig 字段注释（erp / mes / plm，比 REVIEW.md 列举的
	// {erp,mes} 多一个文档化的 plm，避免误拒合法配置）；Direction 对齐 model.SyncDirection
	// 两个常量（空值允许，下方兜底为 inbound）。
	switch in.Direction {
	case "", model.SyncDirectionInbound, model.SyncDirectionOutbound:
		// ok（空值在下方兜底为 inbound）
	default:
		return nil, service.Validation(map[string]string{"direction": "must be inbound or outbound"})
	}
	switch in.System {
	case "erp", "mes", "plm":
		// ok
	default:
		return nil, service.Validation(map[string]string{"system": "must be one of: erp, mes, plm"})
	}
	// direction 兜底（空值默认 inbound）
	dir := in.Direction
	if dir == "" {
		dir = model.SyncDirectionInbound
	}

	// code 唯一
	var existing model.SyncConfig
	err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
	switch {
	case err == nil:
		return nil, service.ErrCodeExists
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, fmt.Errorf("lookup sync_config: %w", err)
	}

	cfg := model.SyncConfig{
		Code:      in.Code,
		Name:      in.Name,
		System:    in.System,
		Direction: dir,
		Endpoint:  in.Endpoint,
		AuthType:  in.AuthType,
		Enabled:   in.Enabled,
		Remark:    in.Remark,
	}
	if err := s.DB.WithContext(ctx).Create(&cfg).Error; err != nil {
		return nil, fmt.Errorf("create sync_config: %w", err)
	}
	return &cfg, nil
}

// ListConfigs 列出所有同步配置（含禁用），按 id ASC。权限 sync:read。
func (s *Service) ListConfigs(ctx context.Context, a actor.Actor) ([]model.SyncConfig, error) {
	if !a.HasPerm(model.PermSyncRead) {
		return nil, service.ErrForbidden
	}
	var items []model.SyncConfig
	if err := s.DB.WithContext(ctx).Order("id ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list sync_configs: %w", err)
	}
	return items, nil
}

// GetConfig 取单个同步配置。权限 sync:read。
func (s *Service) GetConfig(ctx context.Context, a actor.Actor, id uint) (*model.SyncConfig, error) {
	if !a.HasPerm(model.PermSyncRead) {
		return nil, service.ErrForbidden
	}
	var cfg model.SyncConfig
	if err := s.DB.WithContext(ctx).First(&cfg, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrSyncConfigNotFound
		}
		return nil, fmt.Errorf("lookup sync_config: %w", err)
	}
	return &cfg, nil
}

// UpdateConfig 更新同步配置。权限 sync:write；id 必须存在。
func (s *Service) UpdateConfig(ctx context.Context, a actor.Actor, id uint, in UpdateConfigInput) (*model.SyncConfig, error) {
	if !a.HasPerm(model.PermSyncWrite) {
		return nil, service.ErrForbidden
	}
	var cfg model.SyncConfig
	if err := s.DB.WithContext(ctx).First(&cfg, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrSyncConfigNotFound
		}
		return nil, fmt.Errorf("lookup sync_config: %w", err)
	}
	// WR-01: 用 targeted column Updates 取代全行 Save，避免覆盖 RunConfig 并发写的
	// last_sync_at（lost-update race）。Save 会把 First 读到的旧 last_sync_at 回写，
	// 让一次刚完成的同步时间被抹掉。
	updates := map[string]any{}
	if in.Name != nil {
		cfg.Name = *in.Name
		updates["name"] = *in.Name
	}
	if in.Endpoint != nil {
		cfg.Endpoint = *in.Endpoint
		updates["endpoint"] = *in.Endpoint
	}
	if in.AuthType != nil {
		cfg.AuthType = *in.AuthType
		updates["auth_type"] = *in.AuthType
	}
	if in.Enabled != nil {
		cfg.Enabled = *in.Enabled
		updates["enabled"] = *in.Enabled
	}
	if in.Remark != nil {
		cfg.Remark = *in.Remark
		updates["remark"] = *in.Remark
	}
	if len(updates) > 0 {
		if err := s.DB.WithContext(ctx).Model(&model.SyncConfig{}).
			Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update sync_config: %w", err)
		}
	}
	return &cfg, nil
}

// DeleteConfig 删除同步配置（物理删；BaseModel 无 DeletedAt）。权限 sync:write；id 必须存在。
//
// MVP 简化：同步配置数量极少（admin 自定义 + 2 内置），无外键级联复杂度；
// 删除后历史 sync_logs 的 ConfigID 字段会指向不存在的行（foreign key RESTRICT
// 会阻止删除 —— 见 model/sync.go SyncLog Config FK OnDelete:RESTRICT）。
// 调用方应先确认该配置无日志关联（前端 UI 隐藏删除按钮 / 后续可加 service-level check）。
func (s *Service) DeleteConfig(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermSyncWrite) {
		return service.ErrForbidden
	}
	var cfg model.SyncConfig
	if err := s.DB.WithContext(ctx).First(&cfg, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrSyncConfigNotFound
		}
		return fmt.Errorf("lookup sync_config: %w", err)
	}
	if err := s.DB.WithContext(ctx).Delete(&cfg).Error; err != nil {
		return fmt.Errorf("delete sync_config: %w", err)
	}
	return nil
}
