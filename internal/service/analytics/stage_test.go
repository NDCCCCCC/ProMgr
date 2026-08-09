package analytics_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	analyticssvc "github.com/CPIC/promgr/internal/service/analytics"
	"github.com/CPIC/promgr/internal/service"
)

// TestStageDistribution_NoPerm 验证无 analytics:read 返 ErrForbidden。
func TestStageDistribution_NoPerm(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	v := viewerActorNoAnalytics(t, gdb)

	_, err := svc.StageDistribution(context.Background(), v, analyticssvc.AnalyticsFilter{})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestStageDistribution_TerminalBuckets 验证 always-return-2（按 is_terminal 分桶）。
//
// 期望：返回恰好 2 个 StageBucket（is_terminal=false + is_terminal=true），
// 即便数据稀疏也保留双桶（前端图表始终渲染「进行中/已完结」两根柱）。
//
// 不依赖具体 count：seeded DB 的 8 TestTask 已分布在 4 列上（待测/测试中/已完结/阻塞），
// 其中「已完结」列 is_terminal=true，其余 3 列 false，统计必出 2 桶。
func TestStageDistribution_TerminalBuckets(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)

	buckets, err := svc.StageDistribution(ctx0, a, analyticssvc.AnalyticsFilter{})
	require.NoError(t, err)
	assert.Len(t, buckets, 2, "always-return-2（按 is_terminal 分桶）")

	// 验证两桶 label 一一对应
	labels := map[string]bool{}
	terminals := map[bool]bool{}
	for _, b := range buckets {
		labels[b.Label] = true
		terminals[b.Terminal] = true
	}
	assert.True(t, labels["进行中"], "应有「进行中」桶")
	assert.True(t, labels["已完结"], "应有「已完结」桶")
	assert.True(t, terminals[false], "应有 terminal=false 桶")
	assert.True(t, terminals[true], "应有 terminal=true 桶")
}
