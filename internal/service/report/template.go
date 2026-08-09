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
//   - T-06-02-4 DoS mitigation：Content ≤ 64KB（errTemplateTooLarge）
//   - T-06-02-2 directive 白名单：模板内容只允许 text/template 标准directive（{{.Field}}
//     {{range}} {{if}} {{end}}），不允许 {{include "url"}}（text/template 本身就不带，
//     这里无需额外校验 —— 但在 ContentTooLarge / 内容解析失败时返 ErrTemplateContentInvalid）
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
	Type             string // "" / "test" / "ncr" / "gate"
	IncludeDisabled  bool   // 默认 false（只列 enabled=true），admin 看历史时 true
	Page             int
	PageSize         int
}

// CreateTemplate 创建一条 v1 模板。
//
// 06-02a RED 阶段：返 (nil, ErrTemplateContentInvalid) —— 让 version-chain 测试 RED。
// 06-02a GREEN 阶段：实装真实的 sha256 + DB Create。
func (s *Service) CreateTemplate(ctx context.Context, a actor.Actor, in CreateTemplateInput) (*model.ReportTemplate, error) {
	_ = ctx
	_ = a
	_ = in
	return nil, fmt.Errorf("create template: %w", ErrTemplateContentInvalid)
}

// ListTemplates 列模板（带过滤 + 分页）。
//
// 06-02a RED 阶段：返 (nil, 0, ErrTemplateNotFound)。
// 06-02a GREEN 阶段：实装 GORM Where + Count + Offset/Limit/Find。
func (s *Service) ListTemplates(ctx context.Context, a actor.Actor, filter ListTemplatesFilter) ([]model.ReportTemplate, int64, error) {
	_ = ctx
	_ = a
	_ = filter
	return nil, 0, fmt.Errorf("list templates: %w", ErrTemplateNotFound)
}

// GetTemplate 取单条模板（按 ID）。
//
// 06-02a RED 阶段：返 (nil, ErrTemplateNotFound)。
// 06-02a GREEN 阶段：实装 First(&t, id) + ErrRecordNotFound → ErrTemplateNotFound。
func (s *Service) GetTemplate(ctx context.Context, a actor.Actor, id uint) (*model.ReportTemplate, error) {
	_ = ctx
	_ = a
	_ = id
	return nil, fmt.Errorf("get template: %w", ErrTemplateNotFound)
}

// UpdateTemplate 更新模板（含版本链）。
//
// 06-02a RED 阶段：返 (nil, ErrTemplateNotFound)。
// 06-02a GREEN 阶段：实装 sha256 比较 + 旧版 enabled=false + 新版 Create。
func (s *Service) UpdateTemplate(ctx context.Context, a actor.Actor, id uint, in UpdateTemplateInput) (*model.ReportTemplate, error) {
	_ = ctx
	_ = a
	_ = id
	_ = in
	return nil, fmt.Errorf("update template: %w", ErrTemplateNotFound)
}

// DeleteTemplate 软删除模板（仅置 enabled=false）。version chain 不动。
//
// 06-02a RED 阶段：返 ErrTemplateNotFound。
// 06-02a GREEN 阶段：实装 Update("enabled", false)。
func (s *Service) DeleteTemplate(ctx context.Context, a actor.Actor, id uint) error {
	_ = ctx
	_ = a
	_ = id
	return fmt.Errorf("delete template: %w", ErrTemplateNotFound)
}

// hashContent 计算 SHA-256(content) 的十六进制字符串。
//
// 用 SHA-256 而非更快的 hash：模板内容是文本（≤64KB），SHA-256 性能完全够；
// SHA-256 抗碰撞，让 hash 直接作为版本指纹（不会有两个不同内容 hash 相同）。
func hashContent(c string) string {
	h := sha256.Sum256([]byte(c))
	return hex.EncodeToString(h[:])
}

// validateTemplateContent 校验模板正文：非空 + 大小上限 + 可解析。
//
// 06-02a GREEN 阶段会调 text/template.New.Parse 验证语法（解析失败 → ErrTemplateContentInvalid）。
// 06-02a RED 阶段直接返 nil（不阻塞，让 CreateTemplate 自己 RED）。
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

// Compile-time assertion：保证 gorm / model / service / actor 都被引入（防止未来
// 重构删 import 把方法体变成纯 stub 时静默通过编译）。
var (
	_ = errors.Is
	_ = gorm.ErrRecordNotFound
)
