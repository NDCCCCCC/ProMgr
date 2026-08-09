package analytics_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	analyticssvc "github.com/CPIC/promgr/internal/service/analytics"
	"github.com/CPIC/promgr/internal/service"
)

// TestNGTrend_NoPerm 验证无 analytics:read 返 ErrForbidden。
func TestNGTrend_NoPerm(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	v := viewerActorNoAnalytics(t, gdb)

	_, err := svc.NGTrend(context.Background(), v, analyticssvc.AnalyticsFilter{})
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestNGTrend_EmptyBatch_ZeroPerDay 验证空批次返 []TrendPoint{}（len 0，非 nil，不报错）。
//
// 数据：仅种子（无任何 TestRecord/TestRecordItem）；filter.BatchID 指向不存在的 batch。
// 期望：返回非 nil 空切片 —— 即便数据稀疏也不漏天不报错（plan behavior Task 3 #1）。
func TestNGTrend_EmptyBatch_ZeroPerDay(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)

	points, err := svc.NGTrend(ctx0, a, analyticssvc.BuildFilter(nil, uintPtr(99999), nil))
	require.NoError(t, err)
	assert.NotNil(t, points, "空集应返 []TrendPoint{} 而非 nil")
	assert.Len(t, points, 0)
}

// TestNGTrend_ComputeNgRate 验证同一天的 NG 率计算：2 NG / 5 total → NgRate==40.0。
//
// 数据：5 条 TestRecordItem 在同一天，其中 2 条 judgement=NG、3 条 OK。
// 期望：1 个 TrendPoint，NgCount==2，TotalCount==5，NgRate==40.0。
func TestNGTrend_ComputeNgRate(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	// 准备 BoardColumn + TestTask + TestParam（TestRecord / TestRecordItem 的 FK 依赖）
	col := model.BoardColumn{BatchID: batchID, Name: "测试中", SortOrder: 0}
	require.NoError(t, gdb.Create(&col).Error)
	task := model.TestTask{BatchID: batchID, ColumnID: col.ID, Title: "T-1"}
	require.NoError(t, gdb.Create(&task).Error)
	param := model.TestParam{Code: "P1", Name: "P1", ParamType: model.ParamTypeNumber}
	require.NoError(t, gdb.Create(&param).Error)

	// 1 TestRecord + 5 TestRecordItem（2 NG + 3 OK）
	now := time.Now()
	rec := model.TestRecord{
		TaskID:   task.ID,
		BatchID:  batchID,
		Result:   model.JudgementNG,
		TestedAt: now,
	}
	require.NoError(t, gdb.Create(&rec).Error)
	for _, j := range []model.Judgement{model.JudgementNG, model.JudgementNG, model.JudgementOK, model.JudgementOK, model.JudgementOK} {
		item := model.TestRecordItem{
			RecordID:  rec.ID,
			ParamID:   param.ID,
			Judgement: j,
		}
		require.NoError(t, gdb.Create(&item).Error)
	}

	points, err := svc.NGTrend(ctx0, a, analyticssvc.AnalyticsFilter{})
	require.NoError(t, err)
	require.Len(t, points, 1, "同一天应聚成 1 个 point")
	assert.EqualValues(t, 2, points[0].NgCount, "2 NG")
	assert.EqualValues(t, 5, points[0].TotalCount, "5 total")
	assert.InDelta(t, 40.0, points[0].NgRate, 0.01, "NgRate 应为 40.0")
}
