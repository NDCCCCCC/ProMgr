package testrecord_test

// 03-02 submit.go 单测 — D-09/D-10/D-11：单事务主表 + 子表 + 附件 confirm + lock。
//
// 关键不变量：
//   - tx 整体回滚 → record/items/attachment 全部无副作用，物理文件保留
//   - SnapshotUSL/LSL 来自 TestParam 当时的值（不是客户端传入）
//   - LocketAt 提交后非空（service 锁）
//   - Result 来自 service 复算（不信任客户端）

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/actor"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
	testrecordsvc "github.com/CPIC/promgr/internal/service/testrecord"
)

// newSubmitSvcDB 构造测试环境：内存 DB + Migrate（不跑业务 seed，避免 seeded data 干扰断言）。
func newSubmitSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	return newGDB(t)
}

// seedTester 插入 admin + tester1 两个用户（用于 ownership 校验）。
func seedTester(t *testing.T, gdb *gorm.DB) (actor.Actor, actor.Actor) {
	t.Helper()
	admin := model.User{Username: "admin", PasswordHash: "x", DisplayName: "admin", Role: model.RoleAdmin, Status: model.UserStatusActive}
	require.NoError(t, gdb.Create(&admin).Error)
	tester := model.User{Username: "tester1", PasswordHash: "x", DisplayName: "tester1", Role: model.RoleTester, Status: model.UserStatusActive}
	require.NoError(t, gdb.Create(&tester).Error)
	adminActor := actor.FromPerms(admin.ID, admin.Username, admin.Role, model.RolePermissionMatrix[model.RoleAdmin])
	testerActor := actor.FromPerms(tester.ID, tester.Username, tester.Role, model.RolePermissionMatrix[model.RoleTester])
	return adminActor, testerActor
}

// seedBatchTask 创建 product + batch + column + task 链；返 batch.ID, task.ID。
func seedBatchTask(t *testing.T, gdb *gorm.DB) (uint, uint, uint) {
	t.Helper()
	product := model.Product{Code: "P1", Name: "产品 1", Status: model.ProductStatusActive}
	require.NoError(t, gdb.Create(&product).Error)
	batch := model.Batch{Code: "P1-EVT-01", Name: "P1 EVT 01", ProductID: product.ID, Stage: model.StageEVT, Status: model.BatchStatusRunning, PlanQty: 10}
	require.NoError(t, gdb.Create(&batch).Error)
	col := model.BoardColumn{BatchID: batch.ID, Name: "测试中", SortOrder: 10}
	require.NoError(t, gdb.Create(&col).Error)
	task := model.TestTask{BatchID: batch.ID, ColumnID: col.ID, SortOrder: 10, Title: "task-1"}
	require.NoError(t, gdb.Create(&task).Error)
	return batch.ID, task.ID, testerIDAssignee(t, gdb)
}

// testerIDAssignee 返 admin 的 UserID（默认归属给 admin，避免在 ownership 测试里手填）。
// 若 admin 尚未 seed（如 TestSubmitRecordTx_RBACEnforced 不依赖 admin actor），自动建一个 admin，
// 保证 seedBatchTask 对 admin 的隐式依赖不爆炸。
func testerIDAssignee(t *testing.T, gdb *gorm.DB) uint {
	var u model.User
	if err := gdb.Where("username = ?", "admin").First(&u).Error; err != nil {
		admin := model.User{Username: "admin", PasswordHash: "x", DisplayName: "admin", Role: model.RoleAdmin, Status: model.UserStatusActive}
		require.NoError(t, gdb.Create(&admin).Error)
		return admin.ID
	}
	return u.ID
}

// seedParams 插入一组检验项（数值 + 文本各一）。
func seedParams(t *testing.T, gdb *gorm.DB) (model.TestParam, model.TestParam) {
	t.Helper()
	usl, lsl := 5.0, 3.0
	p1 := model.TestParam{Code: "VOLT", Name: "电压", ParamType: model.ParamTypeNumber, USL: &usl, LSL: &lsl, Unit: "V", Required: true, SortOrder: 10}
	p2 := model.TestParam{Code: "APPEARANCE", Name: "外观", ParamType: model.ParamTypeText, Required: true, SortOrder: 20}
	require.NoError(t, gdb.Create(&p1).Error)
	require.NoError(t, gdb.Create(&p2).Error)
	return p1, p2
}

// seedTempAttachment 直接插一行 state=temp 附件（不调 Upload，绕开 service 依赖）。
func seedTempAttachment(t *testing.T, gdb *gorm.DB, uploaderID uint, storedPath string) model.Attachment {
	t.Helper()
	att := model.Attachment{
		BizType:      "", // Upload 显式置空，confirm 时才绑定
		FileName:     "x.pdf",
		StoredPath:   storedPath,
		ContentType:  "application/pdf",
		SizeBytes:    16,
		UploadedByID: &uploaderID,
		State:        "temp",
		TempUntil:    nil,
	}
	require.NoError(t, gdb.Create(&att).Error)
	return att
}

// TestSubmitRecordTx_OK：完整 happy path —— record + items + confirmed attachment + lock + aggregate。
func TestSubmitRecordTx_OK(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, pTxt := seedParams(t, gdb)

	uploadDir := t.TempDir()
	storedPath := filepath.Join(uploadDir, "test.pdf")
	require.NoError(t, os.WriteFile(storedPath, []byte("dummy"), 0o644))
	att := seedTempAttachment(t, gdb, admin.UserID, storedPath)

	attachSvc := attachmentsvc.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	now := time.Now()
	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-001",
		Remark:   "smoke",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
			{ParamID: pTxt.ID, ValueNum: nil, ValueText: "良品", ManualJudgement: ptrJudgement(model.JudgementOK)},
		},
		AttachmentIDs: []uint{att.ID},
		TestedAt:      now,
	})
	require.NoError(t, err, "happy path")
	assert.NotZero(t, out.RecordID)
	assert.NotZero(t, out.ItemsCreated)
	assert.Equal(t, model.JudgementOK, out.Result, "全 OK → OK")
	assert.NotNil(t, out.LockedAt, "提交后必锁")

	// 验证 record 已写 + lock 生效
	var rec model.TestRecord
	require.NoError(t, gdb.First(&rec, out.RecordID).Error)
	assert.Equal(t, uint(taskID), rec.TaskID)
	assert.Equal(t, uint(batchID), rec.BatchID)
	assert.Equal(t, "S-001", rec.SampleNo)
	assert.NotNil(t, rec.LockedAt)
	assert.Equal(t, model.JudgementOK, rec.Result)

	// 验证 items 已写 + snapshot USL/LSL 来自 TestParam 当时值（D-09）
	var items []model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", out.RecordID).Find(&items).Error)
	require.Len(t, items, 2)
	for _, it := range items {
		if it.ParamID == pNum.ID {
			require.NotNil(t, it.SnapshotUSL)
			require.NotNil(t, it.SnapshotLSL)
			assert.Equal(t, 5.0, *it.SnapshotUSL)
			assert.Equal(t, 3.0, *it.SnapshotLSL)
			assert.Equal(t, model.JudgementOK, it.Judgement)
		}
	}

	// 验证 attachment 已 confirmed + 绑定 biz
	var attAfter model.Attachment
	require.NoError(t, gdb.First(&attAfter, att.ID).Error)
	assert.Equal(t, "confirmed", attAfter.State)
	assert.Equal(t, model.BizTypeTestRecord, attAfter.BizType)
	assert.Equal(t, uint(out.RecordID), attAfter.BizID)

	// 物理文件仍保留
	_, statErr := os.Stat(storedPath)
	assert.NoError(t, statErr, "submit 成功不删物理文件")
}

// TestSubmitRecordTx_RollbackOnFailingAttachmentConfirm：附件 ownership mismatch → 整体回滚。
//
// 用 **非哨兵** failing error 模拟 confirm 失败（用 temp_until 过期 + state wrong 作"假失败注入"）
// —— 此处最直接的写法：用一个不属于 actor 的 attachment（其他用户上传）。ConfirmBatchTx 对非 owner
// 行 RowsAffected=0 不报错；但若要求 strict 失败，可注入 errForcedFailure 旁路 ConfirmBatchTx。
//
// 这里选择最稳的注入：传一个不存在的 attachment ID → RowsAffected=0 → submit 仍成功（不报错）。
// 因此另起一个测试用「不调 ConfirmBatchTx」的方式模拟：
//
// 改方案：构造 submit item 故意 service 内部 service.TestRunFailure 触发 tx 失败。
// 为 RED 阶段避免过度实现，我们用「参数错误」触发 ——
func TestSubmitRecordTx_RollbackOnItemValidationFailure(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)

	uploadDir := t.TempDir()
	attachSvc := attachmentsvc.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// 故意传空 items → service 校验失败（required 行）
	_, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-002",
		Items:    []testrecordsvc.SubmitItemInput{}, // 空 items
		TestedAt: time.Now(),
	})
	require.Error(t, err, "空 items 必须校验失败")
	assert.True(t, errors.Is(err, service.ErrValidation), "空 items → ErrValidation")

	// 验证：DB 中没有遗留 record
	var n int64
	require.NoError(t, gdb.Model(&model.TestRecord{}).Where("task_id = ?", taskID).Count(&n).Error)
	assert.Equal(t, int64(0), n, "空 items 提交失败后 record 应回滚无遗留")

	var m int64
	require.NoError(t, gdb.Model(&model.TestRecordItem{}).Count(&m).Error)
	assert.Equal(t, int64(0), m, "item 也应回滚无遗留")
}

// TestSubmitRecordTx_NGPathWithDefectCode：NG item + defect_code 提交成功 + record.Result=NG。
func TestSubmitRecordTx_NGPathWithDefectCode(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	uploadDir := t.TempDir()
	attachSvc := attachmentsvc.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// USL=5 → 5.5 NG
	out, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-NG",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(5.5), ValueText: "", DefectCode: "ELEC-OVR"},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err)
	assert.Equal(t, model.JudgementNG, out.Result, "任一 NG → 整单 NG")

	var items []model.TestRecordItem
	require.NoError(t, gdb.Where("record_id = ?", out.RecordID).Find(&items).Error)
	require.Len(t, items, 1)
	assert.Equal(t, model.JudgementNG, items[0].Judgement)
	assert.Equal(t, "ELEC-OVR", items[0].DefectCode)
}

// TestSubmitRecordTx_TesterOwnership：tester 只能提交 assignee_id == self 的工单。
func TestSubmitRecordTx_TesterOwnership(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	_, tester := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	uploadDir := t.TempDir()
	attachSvc := attachmentsvc.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	// 工单当前未指派（assignee=nil）；tester 提交 → ErrForbidden（D-18 ownership）
	_, err := svc.SubmitRecordTx(ctx, tester, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-OWN",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	assert.True(t, errors.Is(err, service.ErrForbidden), "tester 不能对未指派工单 SubmitRecordTx")

	// 把工单 assignee 设为 tester → OK
	require.NoError(t, gdb.Model(&model.TestTask{}).Where("id = ?", taskID).Update("assignee_id", tester.UserID).Error)
	_, err = svc.SubmitRecordTx(ctx, tester, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-OWN",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err, "owner tester 提交 OK")
}

// TestSubmitRecordTx_AdminBypassOwnership：admin 不受 ownership 限制。
func TestSubmitRecordTx_AdminBypassOwnership(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	admin, _ := seedTester(t, gdb)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)

	uploadDir := t.TempDir()
	attachSvc := attachmentsvc.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	_, err := svc.SubmitRecordTx(ctx, admin, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-ADMIN",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	require.NoError(t, err, "admin submit 不受 ownership 限制")
}

// TestSubmitRecordTx_RBACEnforced：viewer 无 testrecord:submit → ErrForbidden。
func TestSubmitRecordTx_RBACEnforced(t *testing.T) {
	gdb := newSubmitSvcDB(t)
	batchID, taskID, _ := seedBatchTask(t, gdb)
	pNum, _ := seedParams(t, gdb)
	viewer := model.User{Username: "viewer", PasswordHash: "x", DisplayName: "viewer", Role: model.RoleViewer, Status: model.UserStatusActive}
	require.NoError(t, gdb.Create(&viewer).Error)
	viewerActor := actor.FromPerms(viewer.ID, viewer.Username, viewer.Role, model.RolePermissionMatrix[model.RoleViewer])

	uploadDir := t.TempDir()
	attachSvc := attachmentsvc.NewService(gdb, uploadDir, time.Hour)
	svc := testrecordsvc.NewService(gdb, attachSvc)
	ctx := context.Background()

	_, err := svc.SubmitRecordTx(ctx, viewerActor, testrecordsvc.SubmitRecordInput{
		TaskID:   taskID,
		BatchID:  batchID,
		SampleNo: "S-V",
		Items: []testrecordsvc.SubmitItemInput{
			{ParamID: pNum.ID, ValueNum: floatPtr(4.0), ValueText: ""},
		},
		TestedAt: time.Now(),
	})
	assert.True(t, errors.Is(err, service.ErrForbidden), "viewer 无 testrecord:submit perm")
}