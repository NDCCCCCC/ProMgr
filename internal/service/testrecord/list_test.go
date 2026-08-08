package testrecord_test

// 03-02 list.go 单测 — D-17 列表/详情聚合：按 TestedAt DESC 排序，含 items 与 confirmed attachments。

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

// TestListByTask_OrderedByTestedAtDESC：D-17 list 排序：最近 TestedAt 在前。
func TestListByTask_OrderedByTestedAtDESC(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// 提交 3 次，用递增 sample_no 标识顺序；TestedAt 显式递增
	timestamps := []time.Time{
		time.Now().Add(-2 * time.Hour),
		time.Now().Add(-1 * time.Hour),
		time.Now(),
	}
	for i, ts := range timestamps {
		_, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
			TaskID:   taskID,
			BatchID:  batchID,
			SampleNo: "S-LIST-" + string(rune('A'+i)),
			Items: []testrecordsvc.SubmitItemInput{
				{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
			},
			TestedAt: ts,
		})
		require.NoError(t, err)
	}

	// ListByTask：返 task 下所有 record（按 TestedAt DESC）
	items, err := svc.ListByTask(ctx, admin, taskID)
	require.NoError(t, err)
	require.Len(t, items, 3)
	assert.Equal(t, "S-LIST-C", items[0].SampleNo, "最近 TestedAt 在前")
	assert.Equal(t, "S-LIST-A", items[2].SampleNo)
}

// TestListByBatch_OrderedByTestedAtDESC：D-17 同排序规则，跨 task 聚合。
func TestListByBatch_OrderedByTestedAtDESC(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, _, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// 同一 batch 不同 task 各提交一条
	col := model.BoardColumn{}
	require.NoError(t, gdb.Where("batch_id = ?", batchID).First(&col).Error)

	taskA := model.TestTask{BatchID: batchID, ColumnID: col.ID, SortOrder: 100, Title: "task-A"}
	taskB := model.TestTask{BatchID: batchID, ColumnID: col.ID, SortOrder: 200, Title: "task-B"}
	require.NoError(t, gdb.Create(&taskA).Error)
	require.NoError(t, gdb.Create(&taskB).Error)

	t0 := time.Now().Add(-3 * time.Hour)
	t1 := time.Now()
	for _, in := range []struct {
		taskID uint
		ts     time.Time
		sample string
	}{
		{taskA.ID, t0, "S-A"},
		{taskB.ID, t1, "S-B"},
	} {
		_, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
			TaskID:   in.taskID,
			BatchID:  batchID,
			SampleNo: in.sample,
			Items: []testrecordsvc.SubmitItemInput{
				{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
			},
			TestedAt: in.ts,
		})
		require.NoError(t, err)
	}

	items, err := svc.ListByBatch(ctx, admin, batchID)
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "S-B", items[0].SampleNo, "最近 TestedAt 在前")
	assert.Equal(t, "S-A", items[1].SampleNo)
}

// TestGetTestRecord_DetailWithItemsAndAttachments：D-17 detail 聚合：record + items + 附件列表。
func TestGetTestRecord_DetailWithItemsAndAttachments(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	uploadDir := t.TempDir()
	attachSvc := attachment.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// 上传 + confirm 一份附件
	storedPath := uploadDir + "/seed.pdf"
	att := seedTempAttachment(t, gdb, admin.UserID, storedPath)

	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-DET",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		AttachmentIDs: []uint{att.ID},
		TestedAt:      time.Now(),
	})
	require.NoError(t, err)

	detail, err := svc.GetDetail(ctx, admin, out.RecordID)
	require.NoError(t, err)
	assert.Equal(t, uint(taskID), detail.Record.TaskID)
	require.Len(t, detail.Items, 1)
	require.Len(t, detail.Attachments, 1)
	assert.Equal(t, "confirmed", detail.Attachments[0].State)
}

// TestGetTestRecord_NotFound：详情 ID 不存在 → ErrTestRecordNotFound。
func TestGetTestRecord_NotFound(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	_, err := svc.GetDetail(ctx, admin, 99999)
	assert.Error(t, err)
}