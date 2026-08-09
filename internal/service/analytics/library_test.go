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

// TestSearchLibrary_NoPerm 验证无 library:read 返 ErrForbidden（T-07-02 mitigate）。
func TestSearchLibrary_NoPerm(t *testing.T) {
	gdb := newAnalyticsSvcDB(t)
	svc := analyticssvc.NewService(gdb)
	// viewer 没有 library:read（未注入）
	v := viewerActorNoAnalytics(t, gdb)

	_, err := svc.SearchLibrary(context.Background(), v, analyticssvc.AnalyticsFilter{}, "虚焊")
	require.Error(t, err)
	assert.True(t, errors.Is(err, service.ErrForbidden))
}

// TestSearchLibrary_EmptyKw_ReturnsAll 验证空关键字返回最近 50 条（不加 LIKE）。
//
// 数据：3 条 problem_library 记录。
// 期望：kw="" 时返回全部 3 条（按 created_at DESC）。
func TestSearchLibrary_EmptyKw_ReturnsAll(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	ncr1 := seedNcr(t, gdb, "NCR-L1", "welding-a", batchID)
	ncr2 := seedNcr(t, gdb, "NCR-L2", "welding-b", batchID)
	ncr3 := seedNcr(t, gdb, "NCR-L3", "solder-c", batchID)
	for _, n := range []*model.Ncr{ncr1, ncr2, ncr3} {
		require.NoError(t, gdb.Create(&model.ProblemLibrary{
			NcrID:          n.ID,
			DefectCode:     n.DefectCode,
			Severity:       "major",
			RootCausesJSON: "[]",
			PCASummary:     "demo",
		}).Error)
	}

	entries, err := svc.SearchLibrary(ctx0, a, analyticssvc.AnalyticsFilter{}, "")
	require.NoError(t, err)
	assert.Len(t, entries, 3, "空 kw 应返回全部 3 条")
}

// TestSearchLibrary_LikeRootCausesJSON 验证 kw 命中 root_causes_json（D-12 case #5）。
//
// 数据：1 条 problem_library 的 root_causes_json 含「虚焊」。
// 期望：kw="虚焊" 时返回该条记录。
func TestSearchLibrary_LikeRootCausesJSON(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	ncr := seedNcr(t, gdb, "NCR-V1", "welding", batchID)
	require.NoError(t, gdb.Create(&model.ProblemLibrary{
		NcrID:          ncr.ID,
		DefectCode:     "welding",
		Severity:       "critical",
		RootCausesJSON: `[{"category":"method","content":"预热温度不足导致虚焊"}]`,
		PCASummary:     "调整 SOP",
	}).Error)

	entries, err := svc.SearchLibrary(ctx0, a, analyticssvc.AnalyticsFilter{}, "虚焊")
	require.NoError(t, err)
	require.Len(t, entries, 1, "应命中 root_causes_json 含「虚焊」的 1 条")
	assert.Equal(t, "NCR-V1", entries[0].NcrCode)
}

// TestSearchLibrary_LikeAllThreeCols 验证 defect_code / root_causes_json / pca_summary 三列任一含 kw 都命中。
//
// 数据：3 条记录分别在 defect_code / root_causes_json / pca_summary 中含「buzz」。
// 期望：kw="buzz" 命中全部 3 条。
func TestSearchLibrary_LikeAllThreeCols(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchID := seedProductBatch(t, gdb, "P-1", "B-1", model.StageEVT)

	// defect_code 含 kw
	ncr1 := seedNcr(t, gdb, "NCR-D1", "buzz-defect", batchID)
	require.NoError(t, gdb.Create(&model.ProblemLibrary{
		NcrID: ncr1.ID, DefectCode: "buzz-defect", Severity: "minor",
		RootCausesJSON: "[]", PCASummary: "no pca",
	}).Error)
	// root_causes_json 含 kw
	ncr2 := seedNcr(t, gdb, "NCR-D2", "other", batchID)
	require.NoError(t, gdb.Create(&model.ProblemLibrary{
		NcrID: ncr2.ID, DefectCode: "other", Severity: "minor",
		RootCausesJSON: `[{"content":"found buzz wire"}]`, PCASummary: "no pca",
	}).Error)
	// pca_summary 含 kw
	ncr3 := seedNcr(t, gdb, "NCR-D3", "other", batchID)
	require.NoError(t, gdb.Create(&model.ProblemLibrary{
		NcrID: ncr3.ID, DefectCode: "other", Severity: "minor",
		RootCausesJSON: "[]", PCASummary: "buzz in pca summary",
	}).Error)

	entries, err := svc.SearchLibrary(ctx0, a, analyticssvc.AnalyticsFilter{}, "buzz")
	require.NoError(t, err)
	assert.Len(t, entries, 3, "三列任一含 kw 都应命中")
}

// TestSearchLibrary_BatchIDFilter 验证 filter.BatchID 正确限定 JOIN 范围（D-12 case #6）。
//
// 数据：2 个 batch，各 1 条 problem_library。
// 期望：filter.BatchID=batchB 时仅返回 batch B 的那条。
func TestSearchLibrary_BatchIDFilter(t *testing.T) {
	gdb := newEmptyDB(t)
	svc := analyticssvc.NewService(gdb)
	a := adminActorWithAnalytics(t, gdb)
	_, batchA := seedProductBatch(t, gdb, "P-A", "B-A", model.StageEVT)
	_, batchB := seedProductBatch(t, gdb, "P-B", "B-B", model.StageEVT)

	ncrA := seedNcr(t, gdb, "NCR-A", "def-a", batchA)
	ncrB := seedNcr(t, gdb, "NCR-B", "def-b", batchB)
	require.NoError(t, gdb.Create(&model.ProblemLibrary{
		NcrID: ncrA.ID, DefectCode: "def-a", Severity: "major",
		RootCausesJSON: "[]", PCASummary: "A summary",
	}).Error)
	require.NoError(t, gdb.Create(&model.ProblemLibrary{
		NcrID: ncrB.ID, DefectCode: "def-b", Severity: "major",
		RootCausesJSON: "[]", PCASummary: "B summary",
	}).Error)

	entries, err := svc.SearchLibrary(ctx0, a,
		analyticssvc.BuildFilter(nil, uintPtr(batchB), nil), "")
	require.NoError(t, err)
	require.Len(t, entries, 1, "BatchID 过滤后应仅 1 条")
	assert.Equal(t, "NCR-B", entries[0].NcrCode)
}
