// Package analytics 5M1E 根因分布聚合子域。
//
// 业务语义（D-05 / ANLY-03）：按 ncr_causes.category 聚合 is_root=true 的根因条数，
// 返回 6 类（man/machine/material/method/measurement/environment）的 CauseBucket。
//
// 关键不变量：
//   - 仅统计 is_root=true 的 NcrCause（D-05：反映「根因集中在哪里」而非「调查投入」）；
//   - always-return-6：即便部分类别无数据也补 0 桶，前端饼图始终渲染整环；
//   - perm check 内联首行（T-07-01 mitigate）；
//   - applyNcrScope 通过 JOIN ncrs ON ncrs.id = ncr_causes.ncr_id 让 product/batch/since 过滤生效。
package analytics

import (
	"context"
	"fmt"

	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// causeRawRow 是 GORM Scan 目标，列别名与 Select 字段对齐。
type causeRawRow struct {
	Category string
	Count    int64
}

// FiveMOneEDistribution 按根因类别（5M1E）聚合 NcrCause（仅 is_root=true）。
//
// 权限：analytics:read（T-07-01 mitigate）。
// 范围：filter 通过 applyNcrScope 限定 product/batch/since（作用在 JOIN ncrs 之后）。
// 返回：always 6 个 CauseBucket（按 AllCauseCategories 顺序，含 0 计数）。
func (s *Service) FiveMOneEDistribution(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]CauseBucket, error) {
	if !a.HasPerm(PermAnalyticsRead) {
		return nil, service.ErrForbidden
	}

	q := s.DB.WithContext(ctx).Table("ncr_causes").
		Joins("JOIN ncrs ON ncrs.id = ncr_causes.ncr_id").
		Where("ncr_causes.is_root = ?", true).
		Where("ncr_causes.category <> ''").
		Group("ncr_causes.category").
		Select("ncr_causes.category AS category, COUNT(*) AS count")
	q = filter.applyNcrScope(q)

	var rows []causeRawRow
	if err := q.Scan(&rows).Error; err != nil {
		// Phase 7 07-REVIEW WR-01 fix：DB 错误映射到 analytics 子域统一信封码 10076。
		return nil, service.BusinessError{
			Code: service.CodeLibrarySearchFailed,
			Msg:  fmt.Sprintf("aggregate 5M1E distribution: %v", err),
		}
	}

	// always-return-6（D-05）：即便数据稀疏也按 AllCauseCategories 顺序补 0 桶
	seen := make(map[string]int64, len(rows))
	for _, r := range rows {
		seen[r.Category] = r.Count
	}
	out := make([]CauseBucket, 0, len(AllCauseCategories))
	for _, cat := range AllCauseCategories {
		out = append(out, CauseBucket{Category: cat, Count: seen[cat]})
	}
	return out, nil
}
