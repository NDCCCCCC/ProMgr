package analytics_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	analyticssvc "github.com/CPIC/promgr/internal/service/analytics"
	"github.com/CPIC/promgr/internal/service"
)

// TestPareto_NoPerm 验证 viewer（无 analytics:read）返 ErrForbidden（T-07-01 mitigate）。
func TestPareto_NoPerm(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	v := viewerActorNoAnalytics(t, gdb)

	_, err := svc.ParetoByDefect(context.Background(), v, analyticssvc.AnalyticsFilter{})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden), "应返 ErrForbidden，got %v", err)
}

// TestPareto_EmptySet 验证空 NCR 集合返 []ParetoPoint{}（len==0，非 nil，不报错）。
//
// 实现方式：filter.BatchID 指向不存在的 batch → WHERE ncrs.batch_id=99999 命中 0 行。
// 这是 plan behavior Task 2 case #1。
func TestPareto_EmptySet(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)

	points, err := svc.ParetoByDefect(ctx0, a, analyticssvc.BuildFilter(nil, uintPtr(99999), nil))
	require.NoError(t, err)
	assert.NotNil(t, points, "空集应返 []Pareto{} 而非 nil")
	assert.Len(t, points, 0)
}

// TestPareto_SingleClass 验证单类 NCR 累计 100% + CumFillEighty=true。
//
// 数据：5 条 NCR 同 defect_code=welding-a；1 条 defect_code="" 被排除（plan action §2）。
// 期望：1 个 point，CumPct==100，CumFillEighty==true（100>80 是首个超 80 的）。
func TestPareto_SingleClass(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	for i := 0; i < 5; i++ {
		seedNcr(t, gdb, "NCR-A-"+string(rune('1'+i)), "welding-a", batchID)
	}
	// defect_code="" 行应被 WHERE defect_code <> '' 排除
	seedNcr(t, gdb, "NCR-A-empty", "", batchID)

	points, err := svc.ParetoByDefect(ctx0, a, analyticssvc.AnalyticsFilter{})
	require.NoError(t, err)
	require.Len(t, points, 1, "单类应只返 1 个 point")
	assert.Equal(t, "welding-a", points[0].Code)
	assert.EqualValues(t, 5, points[0].Count)
	assert.InDelta(t, 100.0, points[0].CumPct, 0.01)
	assert.True(t, points[0].CumFillEighty, "单类 100% > 80 → CumFillEighty=true")
}

// TestPareto_MultiClass_EightyFill 验证 5/3/2 三类场景的 cum_pct 与 CumFillEighty 标位。
//
// 数据：3 个 defect_code 各 5/3/2 条 NCR，总数 10。
// 期望：
//   - points[0].CumPct == 50  (5/10)   CumFillEighty=false（50 不 > 80）
//   - points[1].CumPct == 80  (8/10)   CumFillEighty=false（严格 > 80，80 不算）
//   - points[2].CumPct == 100 (10/10)  CumFillEighty=true （100 > 80，首个）
//   - 整组仅 1 个 CumFillEighty=true
//
// 顺序断言：Order("count DESC, code ASC") 保证降序稳定。
func TestPareto_MultiClass_EightyFill(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	// 5/3/2 三类；code 取 a/b/c 让 tie-break 时也按 count DESC 优先
	for i := 0; i < 5; i++ {
		seedNcr(t, gdb, "NCR-A-"+string(rune('1'+i)), "def-a", batchID)
	}
	for i := 0; i < 3; i++ {
		seedNcr(t, gdb, "NCR-B-"+string(rune('1'+i)), "def-b", batchID)
	}
	for i := 0; i < 2; i++ {
		seedNcr(t, gdb, "NCR-C-"+string(rune('1'+i)), "def-c", batchID)
	}

	points, err := svc.ParetoByDefect(ctx0, a, analyticssvc.AnalyticsFilter{})
	require.NoError(t, err)
	require.Len(t, points, 3, "3 类 defect 应返 3 个 point")

	// cum_pct 序列：[50, 80, 100]
	assert.InDelta(t, 50.0, points[0].CumPct, 0.01, "points[0].CumPct 应为 50")
	assert.InDelta(t, 80.0, points[1].CumPct, 0.01, "points[1].CumPct 应为 80")
	assert.InDelta(t, 100.0, points[2].CumPct, 0.01, "points[2].CumPct 应为 100")

	// CumFillEighty 序列：[false, false, true]
	got := []bool{points[0].CumFillEighty, points[1].CumFillEighty, points[2].CumFillEighty}
	assert.Equal(t, []bool{false, false, true}, got,
		"CumFillEighty 应仅在 cum_pct 严格 > 80 的第一根柱（index 2）置位")

	// 严格 ≥ 80 的反例：points[1].CumPct==80 不应触发
	assert.False(t, points[1].CumFillEighty, "CumPct==80 不应触发（严格 >）")
}
