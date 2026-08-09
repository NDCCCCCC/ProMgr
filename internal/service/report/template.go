// Package report — template.go 是报告模板 CRUD + SHA-256 版本链 service。
//
// 版本链设计（D-08 / RESEARCH §Pattern 1）：
//   - ReportTemplate 表已有 Version / ParentID / TemplateHash 三列（Phase 1 D-08 预留）
//   - CreateTemplate：建新行 Version=1, ParentID=nil, TemplateHash=sha256(content)
//   - UpdateTemplate（content 改变）：旧行 enabled=false（软停用），新建行 Version=old+1,
//     ParentID=&old.ID, TemplateHash=sha256(new_content)
//   - UpdateTemplate（content 不变）：原地更新 Name/Type/Format/Remark，不改 Version/Hash
//   - ListTemplates：默认只列 enabled=true（admin 看历史可加 include_disabled=true）
//
// 安全保证：
//   - T-06-02-4 DoS mitigation：Content ≤ 64KB（ErrTemplateTooLarge）
//   - T-06-02-2 directive 白名单：text/template parse 时拒绝任何语法错；admin 只能用
//     {{.Field}} {{range}} {{if}} {{end}} 等内置 directive（{{include "url"}} 在
//     text/template 中根本不存在）
//   - 软删除（DELETE 模板）：仅置 enabled=false，不物理删（保留 version chain 完整性）
//
// 不变量：本文件不引 gin/net/http（架构不变量 #4，scripts/check_layering.sh 守卫）。
package report

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// MaxTemplateContentSize 是模板正文（Content 字段）的字节上限（T-06-02-4 DoS mitigation）。
//
// 64KB 容纳 5000-10000 行 HTML 模板，远超实际需要；超出此限的「模板」八成是 admin
// 误把整篇 markdown 文档粘进来了。HTTP 400 + ErrTemplateTooLarge 让 admin 重新输入。
const MaxTemplateContentSize = 64 * 1024 // 64 KB

// CreateTemplateInput 是 CreateTemplate 的入参（指针 vs 值：值类型，因为 Create 是
// 全量写入，不允许部分字段为空）。
type CreateTemplateInput struct {
	Code    string             // 必填，全局唯一
	Name    string             // 必填
	Type    model.ReportType   // test / ncr / gate
	Format  model.ReportFormat // pdf / xlsx / html
	Content string             // 模板正文
	Remark  string             // 备注（可选）
}

// UpdateTemplateInput 是 UpdateTemplate 的入参（指针字段做 partial update）。
//
// Content 是 *string：nil=不改，非 nil=改成该值（含空串清空 —— 但实际校验会拒空）。
type UpdateTemplateInput struct {
	Name    *string
	Type    *model.ReportType
	Format  *model.ReportFormat
	Content *string
	Remark  *string
}

// ListTemplatesFilter 是 ListTemplates 的过滤参数。
type ListTemplatesFilter struct {
	Type            string // "" / "test" / "ncr" / "gate"
	IncludeDisabled bool   // 默认 false（只列 enabled=true），admin 看历史时 true
	Page            int
	PageSize        int
}

// CreateTemplate 创建一条 v1 模板。
//
// 校验顺序：
//  1. PermReportWrite（RBAC）
//  2. Code/Name 非空（validation）
//  3. Content 非空 + 大小 ≤ 64KB（ErrTemplateTooLarge / validation）
//  4. Content 模板语法合法（ErrTemplateContentInvalid）
//  5. Code 全局唯一（ErrConflict）
//  6. 写入：Version=1, TemplateHash=sha256(content), Enabled=true
func (s *Service) CreateTemplate(ctx context.Context, a actor.Actor, in CreateTemplateInput) (*model.ReportTemplate, error) {
	if !a.HasPerm(model.PermReportWrite) {
		return nil, service.ErrForbidden
	}
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
		return nil, service.Validation(map[string]string{
			"code": "required",
			"name": "required",
		})
	}
	if err := validateTemplateContent(in.Content); err != nil {
		return nil, err
	}
	if err := validateTemplateSyntax(in.Content); err != nil {
		return nil, err
	}

	// Code 唯一性：允许复用已 disabled 的旧 code（version chain 续），但 enabled 行 code 不可重
	var existing model.ReportTemplate
	err := s.DB.WithContext(ctx).Where("code = ? AND enabled = ?", in.Code, true).First(&existing).Error
	if err == nil {
		return nil, service.ErrCodeExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("lookup template by code: %w", err)
	}

	// 默认值兜底：Type 空 → test，Format 空 → pdf
	tp := in.Type
	if tp == "" {
		tp = model.ReportTypeTest
	}
	fmt_ := in.Format
	if fmt_ == "" {
		fmt_ = model.ReportFormatPDF
	}

	t := model.ReportTemplate{
		Code:         in.Code,
		Name:         in.Name,
		Type:         tp,
		Format:       fmt_,
		Content:      in.Content,
		Enabled:      true,
		Version:      1,
		TemplateHash: hashContent(in.Content),
	}
	if err := s.DB.WithContext(ctx).Create(&t).Error; err != nil {
		return nil, fmt.Errorf("create template: %w", err)
	}
	return &t, nil
}

// ListTemplates 列模板（带过滤 + 分页）。
//
// 默认行为：只列 enabled=true（admin 看历史可加 IncludeDisabled=true）。
// 排序：updated_at DESC（最近编辑在前）。
// 分页：page/page_size；page<1 → 1，page_size<1 → 50。
func (s *Service) ListTemplates(ctx context.Context, a actor.Actor, filter ListTemplatesFilter) ([]model.ReportTemplate, int64, error) {
	if !a.HasPerm(model.PermReportRead) {
		return nil, 0, service.ErrForbidden
	}
	page, pageSize := normalizePaging(filter.Page, filter.PageSize)
	q := s.DB.WithContext(ctx).Model(&model.ReportTemplate{})
	if filter.Type != "" {
		q = q.Where("type = ?", filter.Type)
	}
	if !filter.IncludeDisabled {
		q = q.Where("enabled = ?", true)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count templates: %w", err)
	}
	var items []model.ReportTemplate
	if err := q.Order("updated_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list templates: %w", err)
	}
	return items, total, nil
}

// GetTemplate 取单条模板（按 ID）。
func (s *Service) GetTemplate(ctx context.Context, a actor.Actor, id uint) (*model.ReportTemplate, error) {
	if !a.HasPerm(model.PermReportRead) {
		return nil, service.ErrForbidden
	}
	var t model.ReportTemplate
	if err := s.DB.WithContext(ctx).First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTemplateNotFound
		}
		return nil, fmt.Errorf("get template: %w", err)
	}
	return &t, nil
}

// UpdateTemplate 更新模板（含版本链）。
//
// 三条路径：
//  1. RBAC / NotFound 校验失败 → 直接返
//  2. Content 真改了（hash 不同）→ 旧行 enabled=false + 新建行 Version=old+1 ParentID=&old.ID
//  3. Content 没改 → 原地 update Name/Type/Format/Remark（Version 不动）
//
// 校验同 CreateTemplate：Code 不改（Code 是版本链主键），Name 必填，Content 必填 + 大小 + 语法。
func (s *Service) UpdateTemplate(ctx context.Context, a actor.Actor, id uint, in UpdateTemplateInput) (*model.ReportTemplate, error) {
	if !a.HasPerm(model.PermReportWrite) {
		return nil, service.ErrForbidden
	}

	var old model.ReportTemplate
	if err := s.DB.WithContext(ctx).First(&old, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTemplateNotFound
		}
		return nil, fmt.Errorf("lookup template: %w", err)
	}

	// 新 content 校验（仅当 Content 非 nil 时）
	if in.Content != nil {
		if err := validateTemplateContent(*in.Content); err != nil {
			return nil, err
		}
		if err := validateTemplateSyntax(*in.Content); err != nil {
			return nil, err
		}
	}

	// Name 校验
	newName := coalesceStr(in.Name, old.Name)
	if strings.TrimSpace(newName) == "" {
		return nil, service.Validation(map[string]string{"name": "required"})
	}

	// 路径 2：content 改了 → 版本链
	if in.Content != nil && hashContent(*in.Content) != old.TemplateHash {
		// WR-02: 把「软停用旧行 + 创建新行」包进一个事务。原实现是两条独立语句，
		// 若第二条 Create 失败（DB 错 / unique index 冲突 / 并发改版竞态），第一条
		// Update 已经把旧行 enabled 翻成 false 并提交 —— 该 code 下零 enabled 行，
		// resolveTemplate 会永远返 ErrTemplateNotFound，version chain 被静默 orphan。
		newVersion := old.Version + 1
		newParent := old.ID
		newTpl := model.ReportTemplate{
			Code:         old.Code,
			Name:         newName,
			Type:         coalesceType(in.Type, old.Type),
			Format:       coalesceFormat(in.Format, old.Format),
			Content:      *in.Content,
			Enabled:      true,
			Version:      newVersion,
			ParentID:     &newParent,
			TemplateHash: hashContent(*in.Content),
		}
		if err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&old).Update("enabled", false).Error; err != nil {
				return fmt.Errorf("retire old version: %w", err)
			}
			if err := tx.Create(&newTpl).Error; err != nil {
				return fmt.Errorf("create new version: %w", err)
			}
			return nil
		}); err != nil {
			return nil, err
		}
		return &newTpl, nil
	}

	// 路径 3：content 没改 → 原地 update（WR-01: targeted Updates，不覆盖 enabled/
	//   version/parent_id/template_hash/content —— 其中 enabled 会被并发的「内容改版」
	//   路径翻成 false，全行 Save 会把它再翻回 true，构成 lost-update）。
	updates := map[string]any{"name": newName}
	old.Name = newName
	if in.Type != nil {
		old.Type = *in.Type
		updates["type"] = *in.Type
	}
	if in.Format != nil {
		old.Format = *in.Format
		updates["format"] = *in.Format
	}
	if err := s.DB.WithContext(ctx).Model(&model.ReportTemplate{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("update template: %w", err)
	}
	return &old, nil
}

// DeleteTemplate 软删除模板（仅置 enabled=false）。
//
// 软删 vs 物理删：物理删会破坏 version chain（ParentID 悬空），且审计上「曾经存在的模板」
// 是质量管理的关键证据（D-08）。软删 = enabled=false，让 ListTemplates 默认隐藏，但
// GetTemplate 仍可查。
func (s *Service) DeleteTemplate(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermReportWrite) {
		return service.ErrForbidden
	}
	// 检查存在
	var t model.ReportTemplate
	if err := s.DB.WithContext(ctx).First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTemplateNotFound
		}
		return fmt.Errorf("lookup template: %w", err)
	}
	if err := s.DB.WithContext(ctx).Model(&t).Update("enabled", false).Error; err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	return nil
}

// hashContent 计算 SHA-256(content) 的十六进制字符串。
//
// 用 SHA-256 而非更快的 hash：模板内容是文本（≤64KB），SHA-256 性能完全够；
// SHA-256 抗碰撞，让 hash 直接作为版本指纹（不会有两个不同内容 hash 相同）。
func hashContent(c string) string {
	h := sha256.Sum256([]byte(c))
	return hex.EncodeToString(h[:])
}

// validateTemplateContent 校验模板正文：非空 + 大小上限。
//
// 语法校验由 validateTemplateSyntax 完成（render.go）；这里只看「能不能存」。
func validateTemplateContent(content string) error {
	if strings.TrimSpace(content) == "" {
		return service.Validation(map[string]string{"content": "required"})
	}
	if len(content) > MaxTemplateContentSize {
		return ErrTemplateTooLarge
	}
	return nil
}

// coalesceStr 返回 p 指向的值；p=nil 时返 fallback。
//
// UpdateTemplate 的 partial-update 路径用：字段 nil 表示不改，用旧值 fallback。
func coalesceStr(p *string, fallback string) string {
	if p == nil {
		return fallback
	}
	return *p
}

// coalesceType 同 coalesceStr，但用于 ReportType。
func coalesceType(p *model.ReportType, fallback model.ReportType) model.ReportType {
	if p == nil {
		return fallback
	}
	return *p
}

// coalesceFormat 同 coalesceStr，但用于 ReportFormat。
func coalesceFormat(p *model.ReportFormat, fallback model.ReportFormat) model.ReportFormat {
	if p == nil {
		return fallback
	}
	return *p
}

// normalizePaging 把 page/page_size 兜底为合法值。
//
// 与 ncr/service.go normalizeNcrPaging 同款逻辑；本包不依赖 ncr 包，故独立写一份。
func normalizePaging(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	return page, pageSize
}
