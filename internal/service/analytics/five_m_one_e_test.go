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

// TestFiveMOneE_NoPerm 验证无 analytics:read 返 ErrForbidden。
func TestFiveMOneE_NoPerm(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	v := viewerActorNoAnalytics(t, gdb)

	_, err := svc.FiveMOneEDistribution(context.Background(), v, analyticssvc.AnalyticsFilter{})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestFiveMOneE_OnlyIsRoot 验证仅 is_root=true 的原因被统计（D-05）。
//
// 数据：
//   - 1 条 man / is_root=true
//   - 2 条 machine + material / is_root=false（应被排除）
//
// 期望：man=1, machine=0, material=0；其余 3 类（method/measurement/environment）=0。
func TestFiveMOneE_OnlyIsRoot(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	ncr := seedNcr(t, gdb, "NCR-1", "defect-x", batchID)
	seedCause(t, gdb, ncr.ID, "man", true)         // is_root=true 计入
	seedCause(t, gdb, ncr.ID, "machine", false)    // 排除
	seedCause(t, gdb, ncr.ID, "material", false)   // 排除

	buckets, err := svc.FiveMOneEDistribution(ctx0, a, analyticssvc.AnalyticsFilter{})
	require.NoError(t, err)

	seen := map[string]int64{}
	for _, b := range buckets {
		seen[b.Category] = b.Count
	}
	assert.EqualValues(t, 1, seen["man"], "is_root=true man 计 1")
	assert.EqualValues(t, 0, seen["machine"], "is_root=false 应排除")
	assert.EqualValues(t, 0, seen["material"], "is_root=false 应排除")
}

// TestFiveMOneE_AllSixBuckets 验证 always-return-6（即便只有部分类别有数据）。
//
// 数据：仅种 man + machine 两条 is_root=true cause。
// 期望：返回恰好 6 个 CauseBucket（含 method/measurement/environment = 0）。
func TestFiveMOneE_AllSixBuckets(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	ncr := seedNcr(t, gdb, "NCR-1", "defect-x", batchID)
	seedCause(t, gdb, ncr.ID, "man", true)
	seedCause(t, gdb, ncr.ID, "machine", true)

	buckets, err := svc.FiveMOneEDistribution(ctx0, a, analyticssvc.AnalyticsFilter{})
	require.NoError(t, err)
	assert.Len(t, buckets, 6, "always-return-6（D-05）")

	// 验证 6 类都在，且 man/machine 计 1
	seen := map[string]int64{}
	for _, b := range buckets {
		seen[b.Category] = b.Count
	}
	for _, cat := range []string{"man", "machine", "material", "method", "measurement", "environment"} {
		_, ok := seen[cat]
		assert.True(t, ok, "缺类别 %s", cat)
	}
	assert.EqualValues(t, 1, seen["man"])
	assert.EqualValues(t, 1, seen["machine"])
}
