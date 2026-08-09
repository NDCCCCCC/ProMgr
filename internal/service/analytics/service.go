// Package analytics 承载 Phase 7 仪表盘 / 问题库检索的只读聚合业务用例。
//
// 设计要点（D-08 / 架构不变量 #4 / D-12）：
//   - 与 Phase 4 material 子包同构：Service struct + NewService(db) + 每方法内联 perm check；
//   - 子包零 gin / net/http import（scripts/check_layering.sh + scripts/check_no_net_http.sh
//     双门禁验证）；
//   - 每个聚合方法（Pareto / NGTrend / FiveMOneE / Stage / SearchLibrary）首行内联
//     `if !a.HasPerm(PermAnalyticsRead) { return nil, service.ErrForbidden }` —— T-07-01/02 缓解；
//   - 全部 SQL 用 GORM Table+Joins+Select+Group+Order+Scan 模式（参考 material/graph.go），
//     WHERE 子句一律走 `?` 占位符，无字符串拼接 SQL（T-07-03/05 缓解）；
//   - 空集始终返回 `[]T{}`（非 nil）—— 前端 JSON 走线看到 `[]` 而非 `null`，避免前端哨兵分支。
//
// 服务层 perm 字符串约定：本子包临时本地常量 PermAnalyticsRead / PermLibraryRead。
// Phase 7 Plan 02 在 internal/model/rbac.go 加同名 perm 码后，调用方 (handler / middleware)
// 与本子包的字符串值保持一致即可（"analytics:read" / "library:read"），无需回头改这里。
package analytics

import (
	"time"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/service"
)

// PermAnalyticsRead 是仪表盘读权限码（Phase 7 Plan 02 同步落地到 model/rbac.go）。
const PermAnalyticsRead = "analytics:read"

// PermLibraryRead 是问题库检索权限码（Phase 7 Plan 02 同步落地到 model/rbac.go）。
const PermLibraryRead = "library:read"

// Service 是仪表盘 / 问题库检索的业务用例聚合根（1:1 镜像 material.Service）。
type Service struct {
	DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

// AnalyticsFilter 是顶部全局筛选条的 service 层表示（D-03）。
//
// 三个维度均为指针：nil 表示「不筛选此维度」；非 nil 才参与 WHERE 构造。
// This / Since 由 ParseTimeRange 把 "7d"/"30d"/... 字符串映射得来；handler 层不直接构造 time.Time。
type AnalyticsFilter struct {
	ProductID *uint
	BatchID   *uint
	Since     *time.Time
}

// BuildFilter 是 handler 层把 query string 解析结果包成 AnalyticsFilter 的工厂函数。
//
// 三个参数为 nil 时返回零值 AnalyticsFilter（applyNcrScope 不加 WHERE）。
func BuildFilter(productID, batchID *uint, since *time.Time) AnalyticsFilter {
	return AnalyticsFilter{
		ProductID: productID,
		BatchID:   batchID,
		Since:     since,
	}
}

// TimeRangePreset 是时间范围下拉的 5 档预设值（D-02）。
type TimeRangePreset string

const (
	TimeRange7d  TimeRangePreset = "7d"
	TimeRange30d TimeRangePreset = "30d"
	TimeRange90d TimeRangePreset = "90d"
	TimeRange1y  TimeRangePreset = "1y"
	TimeRangeAll TimeRangePreset = "all"
)

// ParseTimeRange 把前端 time_range query string 映射为 since *time.Time（D-02）。
//
// 行为契约（plan Task 1 behavior）：
//   - "7d"  → now-7d
//   - "30d" → now-30d
//   - "90d" → now-90d
//   - "1y"  → now-365d
//   - "all" / "" / 任何未知值 → nil（不加 since WHERE）
//
// 安全（T-07-04 accept）：输入是固定 5 档枚举字符串；default 分支返回 nil 而非构造非法 duration，
// 无 SQL 注入面。
func ParseTimeRange(s string) *time.Time {
	if s == "" || s == string(TimeRangeAll) {
		return nil
	}
	now := time.Now()
	var d time.Duration
	switch TimeRangePreset(s) {
	case TimeRange7d:
		d = 7 * 24 * time.Hour
	case TimeRange30d:
		d = 30 * 24 * time.Hour
	case TimeRange90d:
		d = 90 * 24 * time.Hour
	case TimeRange1y:
		d = 365 * 24 * time.Hour
	default:
		return nil
	}
	t := now.Add(-d)
	return &t
}

// applyNcrScope 把 AnalyticsFilter 的 product / batch / since 三维度翻译为
// 基于行：「ncrs 表已可用」的 WHERE 子句（plan Task 1 action §6）。
//
// 适用范围：
//   - pareto.go     —— Table("ncrs") 直接查 ncrs；
//   - five_m_one_e.go —— Joins("JOIN ncrs ON ncrs.id = ncr_causes.ncr_id") 后查；
//   - library.go    —— Joins("JOIN ncrs ON ncrs.id = problem_library.ncr_id") 后查。
//
// 不适用（stage.go / trend.go 的主表不是 ncrs）：这两个聚合方法各自内联 WHERE。
//
// 行为契约（plan Task 1 behavior）：
//   - 零值 filter（全部 nil）→ 原 query 不加 WHERE；
//   - ProductID != nil → JOIN batches + WHERE batches.product_id = ?；
//   - BatchID != nil   → WHERE ncrs.batch_id = ?；
//   - Since != nil     → WHERE ncrs.created_at >= ?。
//
// 安全（T-07-03 mitigate）：所有 WHERE 走 `?` 参数化占位符；product/batch 是 *uint 强类型。
func (f AnalyticsFilter) applyNcrScope(q *gorm.DB) *gorm.DB {
	if f.ProductID != nil {
		q = q.
			Joins("JOIN batches ON batches.id = ncrs.batch_id").
			Where("batches.product_id = ?", *f.ProductID)
	}
	if f.BatchID != nil {
		q = q.Where("ncrs.batch_id = ?", *f.BatchID)
	}
	if f.Since != nil {
		q = q.Where("ncrs.created_at >= ?", *f.Since)
	}
	return q
}

// AllCauseCategories 是 5M1E 鱼骨图 6 大主骨分类全集（model.CauseCategory 6 枚举的字符串形式）。
//
// FiveMOneEDistribution 据此「常返 6 桶」：即便 DB 返 0 行或部分类别缺失，也按本顺序输出 6 个 CauseBucket。
// 这样前端饼图永远渲染整环而非残环（D-05）。
var AllCauseCategories = []string{
	"man",
	"machine",
	"material",
	"method",
	"measurement",
	"environment",
}

// ParetoPoint 是帕累托图的一根柱（按 defect_code 降序）。
//
// CumPct 是该类目及之前所有类目的累计百分比（保留 2 位小数）。
// CumFillEighty=true 仅打在「CumPct 严格 > 80 的第一根柱」上 ——
// 前端据此高亮「80% 补足」类目（关键少数），让用户一眼看出哪些 defect 占了主要不良。
//
// json tags（Phase 7 07-03 Rule 1 修正）：与 materialDTO/ncrDTO 走线约定一致，
// 强制 snake_case；缺省 Go 反射会输出 PascalCase（Code/Count/CumPct/CumFillEighty），
// 与前端 types/analytics.ts 的 snake_case 契约不匹配。
type ParetoPoint struct {
	Code          string  `json:"code"`
	Count         int64   `json:"count"`
	CumPct        float64 `json:"cum_pct"`
	CumFillEighty bool    `json:"cum_fill_eighty"`
}

// TrendPoint 是 NG 率趋势图的一个日期点。
//
// NgRate = NgCount / TotalCount * 100，保留 2 位小数；TotalCount==0 时 NgRate=0（避免除零）。
type TrendPoint struct {
	Date       string  `json:"date"`        // YYYY-MM-DD（来自 strftime('%Y-%m-%d', test_records.tested_at)）
	NgCount    int64   `json:"ng_count"`
	TotalCount int64   `json:"total_count"`
	NgRate     float64 `json:"ng_rate"`
}

// CauseBucket 是 5M1E 分布的一类根因（man/machine/material/method/measurement/environment）。
type CauseBucket struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

// StageBucket 是工单阶段分布的一桶（进行中 / 已完结，按 board_columns.is_terminal 分组）。
//
// 用 is_terminal 而非列名（Phase 1 invariant #3）—— 列改名后报表不崩。
type StageBucket struct {
	Terminal bool   `json:"terminal"`
	Label    string `json:"label"` // "进行中" / "已完结"
	Count    int64  `json:"count"`
}

// LibraryEntry 是问题库检索的一条结果。
//
// CreatedAt 是 ISO 8601 字符串（time.Time → RFC3339），避免前端再处理时区。
type LibraryEntry struct {
	ID             uint   `json:"id"`
	NcrID          uint   `json:"ncr_id"`
	NcrCode        string `json:"ncr_code"`
	DefectCode     string `json:"defect_code"`
	Severity       string `json:"severity"`
	RootCausesJSON string `json:"root_causes_json"`
	PCASummary     string `json:"pca_summary"`
	CreatedAt      string `json:"created_at"`
}

// 编译期断言：确保本子包通过 service 包的 ErrForbidden 完成鉴权错误表达（不直接走 net/http）。
var _ = service.ErrForbidden
