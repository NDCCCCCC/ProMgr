// Package analytics NG 率趋势聚合子域。
//
// 业务语义（ANLY-02）：按日期（YYYY-MM-DD）聚合 TestRecordItem 的 NG 与总数，
// 计算 NgRate = Ng/Total*100。前端折线图渲染趋势。
//
// 关键不变量：
//   - 按日期 GROUP BY（strftime '%Y-%m-%d' test_records.tested_at），SQLite 兼容；
//   - 空批次 → []TrendPoint{}（非 nil，D-12 case #4：不漏天不报错）；
//   - NgRate 防除零（Total==0 → NgRate=0）；
//   - Go 端 merge NG/Total 两个子查询（SQLite UNION+GROUP 跨方言不便）；
//   - perm check 内联首行（T-07-01 mitigate）。
//
// 注：filter 在本方法内 inline（主表 test_record_items / test_records，不走 applyNcrScope）。
package analytics

import (
	"context"
	"fmt"
	"math"
	"sort"

	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// trendNgRow 是 NG 子查询的 Scan 目标。
type trendNgRow struct {
	Date string
	Ng   int64
}

// trendTotalRow 是 Total 子查询的 Scan 目标。
type trendTotalRow struct {
	Date  string
	Total int64
}

// NGTrend 按日期聚合 TestRecordItem 的 NG 率。
//
// 权限：analytics:read（T-07-01 mitigate）。
// 范围：filter 作用在 test_records / batches / test_record_items 表上（inline）。
// 返回：按 Date 升序的 TrendPoint 列表；空批次返 []TrendPoint{}（非 nil）。
func (s *Service) NGTrend(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]TrendPoint, error) {
	if !a.HasPerm(PermAnalyticsRead) {
		return nil, service.ErrForbidden
	}

	// NG 子查询： judgement=NG 的 item 按天计数
	ngQ := s.DB.WithContext(ctx).Table("test_record_items").
		Joins("JOIN test_records ON test_records.id = test_record_items.record_id").
		Joins("JOIN batches ON batches.id = test_records.batch_id").
		Where("test_record_items.judgement = ?", model.JudgementNG).
		Group("strftime('%Y-%m-%d', test_records.tested_at)").
		Select("strftime('%Y-%m-%d', test_records.tested_at) AS date, COUNT(*) AS ng")
	ngQ = applyTrendScope(ngQ, filter)

	var ngRows []trendNgRow
	if err := ngQ.Scan(&ngRows).Error; err != nil {
		// Phase 7 07-REVIEW WR-01 fix：DB 错误映射到 analytics 子域统一信封码
		// CodeLibrarySearchFailed=10076（BusinessError.Is 按 Code 匹配；命名带 Library
		// 是历史遗留，按 REVIEW 决议覆盖整个 analytics 子域 DB 异常）。
		return nil, service.BusinessError{
			Code: service.CodeLibrarySearchFailed,
			Msg:  fmt.Sprintf("aggregate ng trend (ng): %v", err),
		}
	}

	// Total 子查询：所有 item 按天计数（不限 judgement）
	totalQ := s.DB.WithContext(ctx).Table("test_record_items").
		Joins("JOIN test_records ON test_records.id = test_record_items.record_id").
		Joins("JOIN batches ON batches.id = test_records.batch_id").
		Group("strftime('%Y-%m-%d', test_records.tested_at)").
		Select("strftime('%Y-%m-%d', test_records.tested_at) AS date, COUNT(*) AS total")
	totalQ = applyTrendScope(totalQ, filter)

	var totalRows []trendTotalRow
	if err := totalQ.Scan(&totalRows).Error; err != nil {
		// Phase 7 07-REVIEW WR-01 fix：同 ng 子路径，DB 错误统一映射到 10076 信封码。
		return nil, service.BusinessError{
			Code: service.CodeLibrarySearchFailed,
			Msg:  fmt.Sprintf("aggregate ng trend (total): %v", err),
		}
	}

	// Go 端 merge by date（plan action §3）
	type cell struct {
		ng    int64
		total int64
	}
	cells := map[string]*cell{}
	for _, r := range ngRows {
		c, ok := cells[r.Date]
		if !ok {
			c = &cell{}
			cells[r.Date] = c
		}
		c.ng = r.Ng
	}
	for _, r := range totalRows {
		c, ok := cells[r.Date]
		if !ok {
			c = &cell{}
			cells[r.Date] = c
		}
		c.total = r.Total
	}

	out := make([]TrendPoint, 0, len(cells))
	for date, c := range cells {
		var rate float64
		if c.total > 0 {
			rate = math.Round(float64(c.ng)/float64(c.total)*10000) / 100
		}
		out = append(out, TrendPoint{
			Date:       date,
			NgCount:    c.ng,
			TotalCount: c.total,
			NgRate:     rate,
		})
	}
	// 按 Date 升序
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

// applyTrendScope 把 AnalyticsFilter 作用在 test_records / batches 主表上。
//
// 辅助函数（不走 applyNcrScope，因为本子域主表不是 ncrs）：
//   - ProductID → batches.product_id
//   - BatchID   → test_records.batch_id
//   - Since     → test_records.tested_at（趋势关心 tested_at 而非 created_at）
func applyTrendScope(q *gorm.DB, filter AnalyticsFilter) *gorm.DB {
	if filter.ProductID != nil {
		q = q.Where("batches.product_id = ?", *filter.ProductID)
	}
	if filter.BatchID != nil {
		q = q.Where("test_records.batch_id = ?", *filter.BatchID)
	}
	if filter.Since != nil {
		q = q.Where("test_records.tested_at >= ?", *filter.Since)
	}
	return q
}
