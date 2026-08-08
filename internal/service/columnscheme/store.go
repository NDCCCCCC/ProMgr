// Package columnscheme 提供用户自定义列方案的持久化（D-09/D-10/D-22）。
//
// 严格遵循架构不变量 #4：service 不得 import gin/net/http。
// ownership 严格 user-scoped：path-level 仅校 JWT 登录，service 层校
// scheme.UserID == actor.UserID（D-22，admin 不豁免，T-ELEV 缓解）。
package columnscheme

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// Service 是列方案业务用例的聚合根。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

// SaveInput 是 Save 的入参。
type SaveInput struct {
	Scope       string // 列方案作用域（本期 "material"）
	Name        string
	ColumnsJSON string
	IsDefault   bool
}

// List 返回当前 actor 在指定 scope 下的全部列方案。权限 column_scheme:write（本人）。
func (s *Service) List(ctx context.Context, a actor.Actor, scope string) ([]model.ColumnScheme, error) {
	if !a.HasPerm(model.PermColumnSchemeWrite) {
		return nil, service.ErrForbidden
	}
	if scope == "" {
		scope = "material"
	}
	var items []model.ColumnScheme
	if err := s.DB.WithContext(ctx).
		Where("user_id = ? AND scope = ?", a.UserID, scope).
		Order("is_default DESC, id ASC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list column schemes: %w", err)
	}
	return items, nil
}

// Save 新建或更新（按 user_id+scope+name upsert）当前 actor 的列方案。
//
// is_default 切换在 tx 内先清同 user+scope 全部 is_default=false 再写新行（Pitfall #12，
// 防止多行 is_default=true 共存）。返回最终落库的方案。
func (s *Service) Save(ctx context.Context, a actor.Actor, in SaveInput) (*model.ColumnScheme, error) {
	if !a.HasPerm(model.PermColumnSchemeWrite) {
		return nil, service.ErrForbidden
	}
	if in.Name == "" || in.ColumnsJSON == "" {
		return nil, service.Validation(map[string]string{
			"name":         "required",
			"columns_json": "required",
		})
	}
	if in.Scope == "" {
		in.Scope = "material"
	}

	var result *model.ColumnScheme
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IsDefault {
			if err := tx.Model(&model.ColumnScheme{}).
				Where("user_id = ? AND scope = ?", a.UserID, in.Scope).
				Update("is_default", false).Error; err != nil {
				return fmt.Errorf("reset default: %w", err)
			}
		}
		var existing model.ColumnScheme
		err := tx.Where("user_id = ? AND scope = ? AND name = ?", a.UserID, in.Scope, in.Name).
			First(&existing).Error
		if err == nil {
			existing.ColumnsJSON = in.ColumnsJSON
			existing.IsDefault = in.IsDefault
			if err := tx.Save(&existing).Error; err != nil {
				return fmt.Errorf("update column scheme: %w", err)
			}
			result = &existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("lookup column scheme: %w", err)
		}
		scheme := model.ColumnScheme{
			UserID:      a.UserID,
			Scope:       in.Scope,
			Name:        in.Name,
			ColumnsJSON: in.ColumnsJSON,
			IsDefault:   in.IsDefault,
		}
		if err := tx.Create(&scheme).Error; err != nil {
			return fmt.Errorf("create column scheme: %w", err)
		}
		result = &scheme
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Delete 删除当前 actor 名下的列方案。
//
// 数据级 ownership：scheme.UserID != actor.UserID → ErrForbidden（admin 不豁免，T-ELEV 缓解）。
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermColumnSchemeWrite) {
		return service.ErrForbidden
	}
	var scheme model.ColumnScheme
	if err := s.DB.WithContext(ctx).First(&scheme, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return fmt.Errorf("lookup column scheme: %w", err)
	}
	if scheme.UserID != a.UserID {
		return service.ErrForbidden
	}
	if err := s.DB.WithContext(ctx).Delete(&scheme).Error; err != nil {
		return fmt.Errorf("delete column scheme: %w", err)
	}
	return nil
}
