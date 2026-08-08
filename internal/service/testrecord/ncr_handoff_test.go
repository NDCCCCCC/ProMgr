package testrecord_test

// 03-02 ncr_handoff.go 单测 — D-13/D-14：NG item 暴露稳定 NCR 跳转查询合同，
// 包含 11 字段（from / product_id / batch_id / task_id / record_id / item_id / param_id /
// defect_code / measured_value / lsl / usl / sample_no —— 注意 lsl+usl+sample_no 共 11）。
//
// 关键不变量：
//   - from == "test_record"
//   - 字段名 snake_case（前端 router.push 直接消费）
//   - 不创建任何 NCR 行（Phase 5 边界：D-16 不预创建）

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/attachment"
	testrecordsvc "github.com/CPIC/promgr/internal/service/testrecord"
)

// expectedHandoffKeys 是 D-14 锁定的 11 字段名清单（snake_case）。
var expectedHandoffKeys = []string{
	"from",
	"product_id",
	"batch_id",
	"task_id",
	"record_id",
	"item_id",
	"param_id",
	"defect_code",
	"measured_value",
	"lsl",
	"usl",
	"sample_no",
}

// TestBuildNcrHandoffURL_HasAllElevenFields：D-14 字段集合必须严格命中 11 key。
func TestBuildNcrHandoffURL_HasAllElevenFields(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-NCR",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(5.5), ValueText: "", DefectCode: "ELEC-OVR"},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)

	// 拿到 NG item
	var item model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", out.RecordID).First(&item).Error)
	require.Equal(t, model.JudgementNG, item.Judgement, "测试前提：item 必须 NG")

	q, err := svc.BuildNcrHandoffURL(ctx, admin, item.ID)
	require.NoError(t, err)

	// 字段集合严格相等
	gotKeys := make([]string, 0, len(q))
	for k := range q {
		gotKeys = append(gotKeys, k)
	}
	assert.ElementsMatch(t, expectedHandoffKeys, gotKeys, "handoff URL 必须命中 D-14 锁定的 11 key")

	// from 必为 test_record
	assert.Equal(t, "test_record", q["from"], "D-13/D-16 from 必须 = test_record")

	// 关键字段值非空 + 类型正确
	assert.Equal(t, "1", q["product_id"], "product_id 应来自 batch.product_id")
	assert.Equal(t, "1", q["batch_id"])
	assert.Equal(t, "1", q["task_id"])
	assert.NotEmpty(t, q["record_id"])
	assert.NotEmpty(t, q["item_id"])
	assert.Equal(t, "ELEC-OVR", q["defect_code"])
	assert.Equal(t, "5.5", q["measured_value"])
	assert.Equal(t, "5", q["usl"])
	assert.Equal(t, "3", q["lsl"])
	assert.Equal(t, "S-NCR", q["sample_no"])
}

// TestBuildNcrHandoffURL_DoesNotCreateNCR：D-16 关键不变量 — service **不**创建 NCR 行。
func TestBuildNcrHandoffURL_DoesNotCreateNCR(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-NCR2",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(6.0), ValueText: "", DefectCode: "OUT-OF-SPEC"},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)

	var item model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", out.RecordID).First(&item).Error)

	_, err = svc.BuildNcrHandoffURL(ctx, admin, item.ID)
	require.NoError(t, err)

	// 验证：DB 中 NCR 行数 = 0
	var n int64
	require.NoError(t, gdb.Model(&model.Ncr{}).Count(&n).Error)
	assert.Equal(t, int64(0), n, "handoff 只生成 URL query，不预创建 NCR")
}

// TestBuildNcrHandoffURL_NGItemOnly：非 NG item → ErrValidation（仅 NG 可触发跳转）。
func TestBuildNcrHandoffURL_NGItemOnly(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-OK",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)

	var item model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", out.RecordID).First(&item).Error)
	require.Equal(t, model.JudgementOK, item.Judgement)

	_, err = svc.BuildNcrHandoffURL(ctx, admin, item.ID)
	assert.Error(t, err, "OK item 不应触发 NCR 跳转")
}