package testrecord_test

// 03-02 update.go 单测 — D-12 锁定拦截：record.LockedAt != nil → 任何角色（含 admin）一律 ErrRecordLocked。

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	"github.com/CPIC/promgr/internal/service/attachment"
	testrecordsvc "github.com/CPIC/promgr/internal/service/testrecord"
)

// TestUpdateTestRecord_LockedAtRejects：已锁定 record → ErrRecordLocked，所有角色均拒绝。
func TestUpdateTestRecord_LockedAtRejects(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// 先 SubmitRecordTx 创建并锁定 record
	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-LOCK",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)

	// 模拟 admin 试图 update → ErrRecordLocked
	_ = batchID // keep
	_, err = svc.UpdateTestRecord(ctx, admin, out.RecordID, testrecordsvc.UpdateTestRecordInput{
		Remark: stringPtr("试图改备注"),
	})
	assert.ErrorIs(t, err, service.ErrRecordLocked, "已锁 record → ErrRecordLocked（admin 也不豁免）")
}

// TestUpdateTestRecord_NotLockedAllows：未锁定 record → 可改（happy path）。
func TestUpdateTestRecord_NotLockedAllows(t *testing.T) {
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
		SampleNo: "S-OPEN",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)

	// 测试方案：直接手改 LockedAt → nil，再调 Update
	require.NoError(t, gdb.Model(&model.TestRecord{}).Where("id = ?", out.RecordID).Update("locked_at", nil).Error)

	updated, err := svc.UpdateTestRecord(ctx, admin, out.RecordID, testrecordsvc.UpdateTestRecordInput{
		Remark: stringPtr("改备注"),
	})
	require.NoError(t, err, "未锁 record → 可改")
	assert.Equal(t, "改备注", updated.Remark)
}

// TestUpdateTestRecord_NotFound：record ID 不存在 → ErrTestRecordNotFound。
func TestUpdateTestRecord_NotFound(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	_, err := svc.UpdateTestRecord(ctx, admin, 99999, testrecordsvc.UpdateTestRecordInput{
		Remark: stringPtr("noop"),
	})
	assert.Error(t, err)
}

// TestUpdateTestRecord_HelperAvailable：避免 unused import 警告。
func TestUpdateTestRecord_HelperAvailable(t *testing.T) {
	_ = context.Background
	_ = time.Hour
	_ = actor.FromPerms
	_ = model.JudgementOK
	_ = require.NoError
	_ = (*gorm.DB)(nil)
}

// TestUpdateTestRecord_RBACEnforced：viewer 无 testrecord:update → ErrForbidden。
func TestUpdateTestRecord_RBACEnforced(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)
	viewer := model.User{Username: "viewer", PasswordHash: "x", DisplayName: "viewer", Role: model.RoleViewer, Status: model.UserStatusActive}
	require.NoError(t, gdb.Create(&viewer).Error)
	viewerActor := actor.FromPerms(viewer.ID, viewer.Username, viewer.Role, model.RolePermissionMatrix[model.RoleViewer])

	attachSvc := attachment.NewService(gdb, t.TempDir(), time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-VU",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)

	// 解锁后 viewer 仍无权
	require.NoError(t, gdb.Model(&model.TestRecord{}).Where("id = ?", out.RecordID).Update("locked_at", nil).Error)

	_, err = svc.UpdateTestRecord(ctx, viewerActor, out.RecordID, testrecordsvc.UpdateTestRecordInput{
		Remark: stringPtr("view 改"),
	})
	assert.ErrorIs(t, err, service.ErrForbidden)
}