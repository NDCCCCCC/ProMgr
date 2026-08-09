// Package analytics 工单阶段分布聚合子域。
//
// 业务语义（ANLY-04 / Phase 1 invariant #3）：按 board_columns.is_terminal 聚合 TestTask 数，
// 返回 2 个 StageBucket（terminal=false「进行中」 + terminal=true「已完结」）。
//
// 关键不变量：
//   - 用 is_terminal 而非列名做统计 —— 列改名后报表不崩（语义/展示解耦）；
//   - always-return-2：即便数据稀疏也补 0 桶，前端图表始终渲染双柱；
//   - perm check 内联首行（T-07-01 mitigate）。
//
// 注：filter 在本方法内 inline（不走 applyNcrScope，因为主表是 test_tasks 而非 ncrs）。
// product/batch/since 三维度直接作用在 test_tasks / batches 表上。
package analytics

import (
	"context"
	"fmt"

	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
)

// stageRawRow 是 GORM Scan 目标，列别名与 Select 字段对齐。
type stageRawRow struct {
	IsTerminal bool
	Count      int64
}

// StageDistribution 按 board_columns.is_terminal 聚合 TestTask 数。
//
// 权限：analytics:read（T-07-01 mitigate）。
// 范围：filter 直接作用 test_tasks / batches 表（batch_id 直查；product_id 通过 batches.product_id；
// since 作用 test_tasks.created_at）。
// 返回：always 2 个 StageBucket（terminal=false「进行中」 + terminal=true「已完结」）。
func (s *Service) StageDistribution(ctx context.Context, a actor.Actor, filter AnalyticsFilter) ([]StageBucket, error) {
	if !a.HasPerm(PermAnalyticsRead) {
		return nil, service.ErrForbidden
	}

	q := s.DB.WithContext(ctx).Table("test_tasks").
		Joins("JOIN board_columns ON board_columns.id = test_tasks.column_id").
		Joins("JOIN batches ON batches.id = test_tasks.batch_id").
		Group("board_columns.is_terminal").
		Select("board_columns.is_terminal AS is_terminal, COUNT(*) AS count")

	// 内联 scope（test_tasks 主表，不走 applyNcrScope）
	if filter.ProductID != nil {
		q = q.Where("batches.product_id = ?", *filter.ProductID)
	}
	if filter.BatchID != nil {
		q = q.Where("test_tasks.batch_id = ?", *filter.BatchID)
	}
	if filter.Since != nil {
		q = q.Where("test_tasks.created_at >= ?", *filter.Since)
	}

	var rows []stageRawRow
	if err := q.Scan(&rows).Error; err != nil {
		// Phase 7 07-REVIEW WR-01 fix：DB 错误映射到 analytics 子域统一信封码 10076。
		return nil, service.BusinessError{
			Code: service.CodeLibrarySearchFailed,
			Msg:  fmt.Sprintf("aggregate stage distribution: %v", err),
		}
	}

	// always-return-2（D-12 #6）：始终双桶
	out := []StageBucket{
		{Terminal: false, Label: "进行中", Count: 0},
		{Terminal: true, Label: "已完结", Count: 0},
	}
	for _, r := range rows {
		if r.IsTerminal {
			out[1].Count = r.Count
		} else {
			out[0].Count = r.Count
		}
	}
	return out, nil
}
