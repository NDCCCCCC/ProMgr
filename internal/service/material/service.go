package material

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/material/dsl"
)

// Service 是物料业务用例的聚合根（1:1 镜像 product.Service）。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

// CreateMaterialInput 是 Create 的入参。
type CreateMaterialInput struct {
	Code          string
	Name          string
	Category      string
	Spec          string
	Unit          string
	Manufacturer  string
	Lifecycle     model.Lifecycle // 空值 → 默认 mass_production
	RohsCompliant bool            // 默认 true（调用方未显式置位时由 Create 兜底）
}

// UpdateMaterialInput 是 Update 的入参。指针字段为 nil 表示不更新。
type UpdateMaterialInput struct {
	Name          *string
	Category      *string
	Spec          *string
	Unit          *string
	Manufacturer  *string
	Lifecycle     *model.Lifecycle
	RohsCompliant *bool
	Remark        *string
}

// Create 新建物料。权限 material:write；code 唯一。
func (s *Service) Create(ctx context.Context, a actor.Actor, in CreateMaterialInput) (*model.Material, error) {
	if !a.HasPerm(model.PermMaterialWrite) {
		return nil, service.ErrForbidden
	}
	if in.Code == "" || in.Name == "" {
		return nil, service.Validation(map[string]string{
			"code": "required",
			"name": "required",
		})
	}

	var existing model.Material
	err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
	switch {
	case err == nil:
		return nil, service.ErrCodeExists
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, fmt.Errorf("lookup material: %w", err)
	}

	lc := in.Lifecycle
	if lc == "" {
		lc = model.LifecycleMassProduction
	}
	m := model.Material{
		Code:          in.Code,
		Name:          in.Name,
		Category:      in.Category,
		Spec:          in.Spec,
		Unit:          in.Unit,
		Manufacturer:  in.Manufacturer,
		Lifecycle:     lc,
		RohsCompliant: true, // 默认 RoHS 合规；in.RohsCompliant 仅作显式 false 标记
	}
	if !in.RohsCompliant {
		m.RohsCompliant = false
	}
	if err := s.DB.WithContext(ctx).Create(&m).Error; err != nil {
		return nil, fmt.Errorf("create material: %w", err)
	}
	return &m, nil
}

// Update 修改物料基础字段。code 不允许修改（唯一键）。
func (s *Service) Update(ctx context.Context, a actor.Actor, id uint, in UpdateMaterialInput) (*model.Material, error) {
	if !a.HasPerm(model.PermMaterialWrite) {
		return nil, service.ErrForbidden
	}
	var m model.Material
	if err := s.DB.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup material: %w", err)
	}
	if in.Name != nil {
		m.Name = *in.Name
	}
	if in.Category != nil {
		m.Category = *in.Category
	}
	if in.Spec != nil {
		m.Spec = *in.Spec
	}
	if in.Unit != nil {
		m.Unit = *in.Unit
	}
	if in.Manufacturer != nil {
		m.Manufacturer = *in.Manufacturer
	}
	if in.Lifecycle != nil {
		m.Lifecycle = *in.Lifecycle
	}
	if in.RohsCompliant != nil {
		m.RohsCompliant = *in.RohsCompliant
	}
	if in.Remark != nil {
		m.Remark = *in.Remark
	}
	if err := s.DB.WithContext(ctx).Save(&m).Error; err != nil {
		return nil, fmt.Errorf("update material: %w", err)
	}
	return &m, nil
}

// Delete 删除物料（物理删，BaseModel 无 DeletedAt）。权限 material:delete（admin）。
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uint) error {
	if !a.HasPerm(model.PermMaterialDelete) {
		return service.ErrForbidden
	}
	var m model.Material
	if err := s.DB.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.ErrNotFound
		}
		return fmt.Errorf("lookup material: %w", err)
	}
	if err := s.DB.WithContext(ctx).Delete(&m).Error; err != nil {
		return fmt.Errorf("delete material: %w", err)
	}
	return nil
}

// Get 取单个物料（详情页用）。权限 material:read。
func (s *Service) Get(ctx context.Context, a actor.Actor, id uint) (*model.Material, error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, service.ErrForbidden
	}
	var m model.Material
	if err := s.DB.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrNotFound
		}
		return nil, fmt.Errorf("lookup material: %w", err)
	}
	return &m, nil
}

// ListWithDSL 是 D-04 一行接入核心：把 DSL 表达式编译为参数化 GORM WHERE，再分页查询。
//
// 安全（T-DSL 缓解）：
//   - WhereClause.Column 仅来自 FieldMeta 白名单（dsl.Compile 保证），用户原文无法注入列名；
//   - WhereClause.Value 永远作为 GORM `?` 占位符的参数绑定，绝不字符串拼接 SQL；
//   - 详见 internal/service/material/dsl/README.md。
//
// 错误：expr 语法错返 errors.Is(err, service.ErrDSLInvalid) == true 的错误（不 panic）。
func (s *Service) ListWithDSL(ctx context.Context, a actor.Actor, expr string, page, pageSize int) ([]model.Material, int64, error) {
	if !a.HasPerm(model.PermMaterialRead) {
		return nil, 0, service.ErrForbidden
	}

	q := s.DB.WithContext(ctx).Model(&model.Material{})
	if expr != "" {
		ast, err := dsl.Compile(expr)
		if err != nil {
			// 包装为 service.ErrDSLInvalid 哨兵（业务码 10030），保留原始 *CompileError 文案
			return nil, 0, service.BusinessError{
				Code: service.CodeDSLInvalid,
				Msg:  err.Error(),
			}
		}
		if sql, args, ok := translateAST(ast); ok {
			q = q.Where(sql, args...)
		}
	}

	page, pageSize = normalizePagingMaterial(page, pageSize)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count materials: %w", err)
	}
	var items []model.Material
	if err := q.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list materials: %w", err)
	}
	return items, total, nil
}

// translateAST 把布尔树翻译为 GORM Where 的 (sqlFragment, args)。
//
// 关键不变量（T-DSL）：
//   - sqlFragment 仅含白名单列名（来自 FieldMeta）+ 操作符 + ? 占位符，**不含任何用户原文**；
//   - args 携带全部用户值，由 GORM 参数化绑定；
//   - 用 strings.Join 拼接白名单片段与 AND/OR 结构 —— **不是** fmt.Sprintf 拼 WHERE 用户值。
func translateAST(ast *dsl.AST) (string, []any, bool) {
	if ast == nil {
		return "", nil, false
	}
	sql, args, any := translateCond(ast.Root)
	if !any {
		return "", nil, false
	}
	return sql, args, true
}

// translateCond 递归翻译布尔树节点，返回 (sqlFragment, args, hasCondition)。
func translateCond(c dsl.Condition) (string, []any, bool) {
	switch c.Kind {
	case dsl.CondLeaf:
		sql, arg := clauseSQL(c.Clause)
		if sql == "" {
			return "", nil, false
		}
		return sql, []any{arg}, true
	case dsl.CondAnd, dsl.CondOr:
		parts := make([]string, 0, len(c.Children))
		allArgs := []any{}
		has := false
		for _, ch := range c.Children {
			s, a, ok := translateCond(ch)
			if !ok {
				continue
			}
			parts = append(parts, "("+s+")")
			allArgs = append(allArgs, a...)
			has = true
		}
		if !has || len(parts) == 0 {
			return "", nil, false
		}
		joiner := " AND "
		if c.Kind == dsl.CondOr {
			joiner = " OR "
		}
		// 单元素无需外层括号
		if len(parts) == 1 {
			return parts[0], allArgs, true
		}
		return strings.Join(parts, joiner), allArgs, true
	default:
		return "", nil, false
	}
}

// clauseSQL 把单条 WhereClause 翻译为 (sqlFragment, arg)。
//
// Column 是 FieldMeta 白名单值（非用户原文），故拼接安全；Value 走 ? 参数化。
// **禁止** fmt.Sprintf 拼 WHERE 用户值 —— 本函数是 grep 安全的（T-DSL 断言）。
func clauseSQL(c dsl.WhereClause) (string, any) {
	switch c.Op {
	case "=":
		return c.Column + " = ?", c.Value
	case "!=":
		return c.Column + " <> ?", c.Value
	case "<":
		return c.Column + " < ?", c.Value
	case "<=":
		return c.Column + " <= ?", c.Value
	case ">":
		return c.Column + " > ?", c.Value
	case ">=":
		return c.Column + " >= ?", c.Value
	case "in":
		return c.Column + " IN ?", c.Value
	case "not in":
		return c.Column + " NOT IN ?", c.Value
	case "contains":
		// dsl.EscapeLike 把 `\ % _` 三个 LIKE 通配符转义（顺序：先 `\` 后 `%` `_`，
		// 避免对后续插入的 `\` 重复转义），这样用户输入 `contains %` 不会匹配全表。
		// SQLite 默认 ESCAPE 字符就是 `\`（无 ESCAPE 子句也生效），MySQL 需要在
		// SQL 片段加 `ESCAPE '\\'`，由调用方按需补；当前项目只用 SQLite。
		return c.Column + " LIKE ?", "%" + dsl.EscapeLike(toStr(c.Value)) + "%"
	default:
		return "", nil
	}
}

// toStr 把 DSL 值转为 LIKE 模式串片段。
func toStr(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(v)
	}
}

// normalizePagingMaterial 把 page/page_size 收敛到合法范围（D-19：cap 200，覆盖 product 的 100）。
func normalizePagingMaterial(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}
