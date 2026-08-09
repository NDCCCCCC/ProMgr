// Package analytics 帕累托不良分类聚合子域。
//
// 业务语义（D-04 / ANLY-01）：按 defect_code 降序输出 (code, count, cumulative%,
// cum_fill_eighty)；CumFillEighty 仅打在「CumPct 严格 > 80% 的第一根柱」上 ——
// 前端据此高亮「关键少数」类目，让用户一眼看出哪些 defect 占了主要不良。
//
// 关键不变量：
//   - 空 NCR 集 → 返 []ParetoPoint{}（非 nil），JSON 走线为 []；
//   - WHERE defect_code <> '' 排除空 defect 行；
//   - Order("count DESC, code ASC") 在 SQLite/MySQL 之间稳定；
//   - 累计 % + 80% 补足标记由 Go 端计算（不依赖 SQL 窗口函数，跨方言可移植）；
//   - perm check 内联首行（T-07-01 mitigate）。
package analytics

import (
	"context"
	"fmt"
	"math"

	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// paretoRawRow 是 GORM Scan 目标，列别名与 Select 字段对齐。
type paretoRawRow struct {
	Code  string
	Count int64
}

// ParetoByDefect 按 defect_code 聚合 NCR 数，返回降序 ParetoPoint 列表（含累计 % 与 80% 补足标记）。
//
// 权限：analytics:read（T-07-01 mitigate）。
// 范围：filter 通过 applyNcrScope 限定 product/batch/since。
// 空集：返 []ParetoPoint{}（非 nil）。
func (s *Service) ParetoByDefect(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]ParetoPoint, error) {
	if !a.HasPerm(PermAnalyticsRead) {
		return nil, service.ErrForbidden
	}

	q := s.DB.WithContext(ctx).Table("ncrs").
		Select("defect_code AS code, COUNT(*) AS count").
		Where("defect_code <> ''").
		Group("defect_code").
		Order("count DESC, code ASC")
	q = filter.applyNcrScope(q)

	var rows []paretoRawRow
	if err := q.Scan(&rows).Error; err != nil {
		// Phase 7 07-REVIEW WR-01 fix：DB 错误映射到 ErrLibrarySearchFailed 哨兵，
		// 让 handler 走 envelope code=10076 而非 default 500。errors.Is 经
		// BusinessError.Is 按 Code 匹配。 Msg 保留操作名 + 原始 err 上下文。
		// （CodeLibrarySearchFailed 名字带 Library 是历史命名；按 plan/REVIEW 决议
		// 它是 analytics 子域所有 DB 异常的统一信封码。）
		return nil, service.BusinessError{
			Code: service.CodeLibrarySearchFailed,
			Msg:  fmt.Sprintf("aggregate pareto: %v", err),
		}
	}

	// 空集 → []T{} 而非 nil（plan behavior #1）
	out := make([]ParetoPoint, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}

	// Go 端计算累计 %（plan action §3）—— 避免 SQLite/MySQL 窗口函数可移植性问题。
	total := int64(0)
	for _, r := range rows {
		total += r.Count
	}
	if total == 0 {
		return out, nil
	}

	running := int64(0)
	eightyMarked := false
	for _, r := range rows {
		running += r.Count
		// round 2 dp
		pct := math.Round(float64(running)/float64(total)*10000) / 100
		point := ParetoPoint{
			Code:   r.Code,
			Count:  r.Count,
			CumPct: pct,
		}
		// 严格 > 80（NOT >= 80）：5/3/2 场景下 cum=80 的第二根柱不触发，第 3 根 cum=100 触发。
		if !eightyMarked && pct > 80 {
			point.CumFillEighty = true
			eightyMarked = true
		}
		out = append(out, point)
	}
	return out, nil
}
