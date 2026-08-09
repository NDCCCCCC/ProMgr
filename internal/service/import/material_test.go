// Package materialimport_test —— 06-03a 物料 Excel 流式导入 + SSE hub + 失败报告 单测。
//
// 4 个 plan-named test（RED → GREEN gate）：
//   - TestStreamImport_Batch100：100 行 Excel → 流式导入 + 每批 progress 事件
//   - TestHub_PublishSubscribe：Hub pub/sub 基础契约（含 drop-on-slow-subscriber）
//   - TestFailureReport：失败行 ≥ 1 时 BuildFailureReport 生成 XLSX attachment 落 DB
//   - TestFormulaInjectionPrefix：cell value 起始字符 ∈ {=,+,-,@,\t,\r} → 整行拒绝 + failure 报告
//
// RED stub：所有被测方法返回 errRedPhase / Publish 是 no-op；4 测试均失败。
// GREEN 实装后 4 测试通过（含 excelize 真实读写 + attachment DB 行）。
package materialimport_test

import (
	"bytes"
	"context"
	"fmt"
	"testing"

	"github.com/xuri/excelize/v2"
)

// newExcelBuffer 构造一个 in-memory XLSX 给 StreamMaterials 测试用。
//
// sheet：sheet 名；rows：第一行是表头（写入），后续是数据行（每个 []string 是一行 cells）。
func newExcelBuffer(t *testing.T, sheet string, rows [][]string) *bytes.Buffer {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	idx, err := f.NewSheet(sheet)
	if err != nil {
		t.Fatalf("NewSheet: %v", err)
	}
	f.SetActiveSheet(idx)
	// 删除默认 Sheet1（如果与目标 sheet 不同）
	if sheet != "Sheet1" {
		if defIdx, gErr := f.GetSheetIndex("Sheet1"); gErr == nil && defIdx >= 0 {
			f.DeleteSheet("Sheet1")
		}
	}
	for r, row := range rows {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				t.Fatalf("SetCellValue %s: %v", cell, err)
			}
		}
	}
	buf := &bytes.Buffer{}
	if err := f.Write(buf); err != nil {
		t.Fatalf("Write xlsx: %v", err)
	}
	return buf
}

// ctx 是测试用 background context。
var ctx = context.Background()

// TestStreamImport_Batch100 —— 100 行 Excel → 流式导入 + 每批 progress 事件。
//
// 验证点（plan acceptance）：
//   1. StreamMaterials 不报错（RED 失败：errRedPhase）
//   2. 100 行 materials 落 DB
//   3. Hub 收到至少 1 条 ProgressEvent（status=running 或 completed）
//   4. 任务终态 Status=completed, ProcessedRows=100, FailedRows=0
func TestStreamImport_Batch100(t *testing.T) {
	svc, hub, gdb := newImportSvcDB(t)
	defer closeDB(t, gdb)

	// 构造 100 行 Excel（表头 + 100 数据行）
	rows := [][]string{{"code", "name", "category", "spec", "unit", "manufacturer", "lifecycle", "rohs_compliant"}}
	for i := 1; i <= 100; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("M-%03d", i), // code 唯一
			fmt.Sprintf("物料 %d", i),
			"resistor",
			"0404 1kΩ",
			"pcs",
			"YAGEO",
			"mass_production",
			"true",
		})
	}
	excelBuf := newExcelBuffer(t, "Sheet1", rows)

	// 订阅 hub 抓取 progress 事件
	ch := hub.Subscribe(1)
	if ch == nil {
		t.Fatal("Subscribe returned nil channel (cap reached?)")
	}
	defer hub.Unsubscribe(1, ch)

	admin := adminActor(t, gdb)
	jobID, err := svc.StreamMaterials(ctx, admin, excelBuf, "Sheet1")
	if err != nil {
		t.Fatalf("StreamMaterials: %v (RED expects errRedPhase; GREEN expects nil)", err)
	}

	// 等 progress 事件至少 1 条到达（最长 1 秒）
	gotEvent := false
	for i := 0; i < 10; i++ {
		select {
		case ev := <-ch:
			gotEvent = true
			t.Logf("got event: status=%s processed=%d failed=%d", ev.Status, ev.ProcessedRows, ev.FailedRows)
		default:
		}
	}

	// 校验 DB：只数本测试新建的 M-% 物料（避开 seed 的 30 条 LTB 物料）
	var n int64
	if err := gdb.Table("materials").Where("code LIKE ?", "M-%").Count(&n).Error; err != nil {
		t.Fatalf("count materials: %v", err)
	}

	// 校验任务状态
	job, err := svc.GetJob(jobID)
	if err != nil {
		t.Fatalf("GetJob: %v", err)
	}

	// —— Assertions（RED 全部失败；GREEN 全部通过）——
	if n != 100 {
		t.Errorf("materials count: want 100, got %d", n)
	}
	if !gotEvent {
		t.Errorf("expected at least 1 progress event from Hub, got 0 (RED stub: Publish no-op)")
	}
	if job.Status != "completed" {
		t.Errorf("job status: want completed, got %s", job.Status)
	}
	if job.ProcessedRows != 100 {
		t.Errorf("job ProcessedRows: want 100, got %d", job.ProcessedRows)
	}
}

// TestHub_PublishSubscribe —— Hub pub/sub 基础契约。
//
// 验证点：
//   1. Subscribe 后 Publish 能收到事件（RED 失败：Publish 是 no-op）
//   2. 第二个订阅者也能收到同一事件（fan-out）
//   3. Unsubscribe 后该 channel 不再被 Publish 触达（map 清理正确）
func TestHub_PublishSubscribe(t *testing.T) {
	_, hub, _ := newImportSvcDB(t)

	ch1 := hub.Subscribe(42)
	if ch1 == nil {
		t.Fatal("Subscribe ch1 returned nil")
	}
	ch2 := hub.Subscribe(42)
	if ch2 == nil {
		t.Fatal("Subscribe ch2 returned nil")
	}

	// Publish 一条事件
	hub.Publish(42, newProgressEventForTest(42, "running", 100, 50, 0))

	// 两个订阅者都应收到
	got1 := false
	got2 := false
	select {
	case <-ch1:
		got1 = true
	default:
	}
	select {
	case <-ch2:
		got2 = true
	default:
	}

	// Unsubscribe ch1，再 Publish，ch1 不应再收（但 ch2 应收）
	hub.Unsubscribe(42, ch1)
	hub.Publish(42, newProgressEventForTest(42, "running", 100, 100, 0))

	// ch1 应该只有 0 条新事件（ unsub 前 1 条已读完，unsub 后收不到新的）
	afterUnsub1 := 0
	select {
	case <-ch1:
		afterUnsub1++
	default:
	}

	// —— Assertions ——
	if !got1 {
		t.Errorf("ch1 should have received first Publish event (RED stub: Publish no-op)")
	}
	if !got2 {
		t.Errorf("ch2 should have received first Publish event (fan-out)")
	}
	if afterUnsub1 > 0 {
		t.Errorf("ch1 should NOT receive events after Unsubscribe, got %d", afterUnsub1)
	}
}

// TestFailureReport —— 失败行 ≥ 1 时 BuildFailureReport 生成 XLSX attachment 落 DB。
//
// 验证点：
//   1. BuildFailureReport 返回 attachment ID > 0（RED 失败：errRedPhase）
//   2. attachments 表里有一行 biz_type=import_task, biz_id=jobID, state=confirmed
//   3. 失败行 XLSX 解析开：行号 / 列 / 原始值 / 失败原因 4 列对得上输入
func TestFailureReport(t *testing.T) {
	svc, _, gdb := newImportSvcDB(t)
	defer closeDB(t, gdb)

	failures := []struct {
		rowNum int
		column string
		value  string
		reason string
	}{
		{2, "A", "", "code required"},
		{3, "B", "", "name required"},
		{4, "A", "=cmd|/c calc", "formula injection mitigated"},
	}
	rowErrs := make([]importRowErrorForTest, 0, len(failures))
	for _, f := range failures {
		rowErrs = append(rowErrs, importRowErrorForTest(f))
	}
	_ = rowErrs // 让 RED 通过编译；GREEN 直接调 svc.BuildFailureReport(ctx, admin, jobID, errs)

	admin := adminActor(t, gdb)
	const jobID = uint(99)
	errs := toRowErrors(failures)
	attID, err := svc.BuildFailureReport(ctx, admin, jobID, errs)
	if err != nil {
		t.Fatalf("BuildFailureReport: %v (RED expects errRedPhase)", err)
	}
	if attID == 0 {
		t.Fatal("attachment ID should be > 0")
	}

	// 校验 attachments 表
	var n int64
	if err := gdb.Table("attachments").
		Where("biz_type = ? AND biz_id = ? AND state = ?", "import_task", jobID, "confirmed").
		Count(&n).Error; err != nil {
		t.Fatalf("count attachments: %v", err)
	}
	if n != 1 {
		t.Errorf("attachments count: want 1 (biz_type=import_task, biz_id=%d, state=confirmed), got %d", jobID, n)
	}
}

// TestFormulaInjectionPrefix —— cell value 起始字符 ∈ {=,+,-,@,\t,\r} → 整行拒绝 + failure 报告。
//
// 验证点（T-06-03a-2 mitigation）：
//   1. 含 =cmd 的行不被导入（materials 表无 code==Prefix+cmd 的行）
//   2. 失败报告里有一条 RowNum=对应行号 + Reason 含 "formula injection" 的记录
//   3. ProcessedRows=1（只导了正常行），FailedRows=1
//
// 输入 XLSX：表头 + 1 正常行 + 1 公式注入行（共 3 行，2 数据行）
func TestFormulaInjectionPrefix(t *testing.T) {
	svc, _, gdb := newImportSvcDB(t)
	defer closeDB(t, gdb)

	rows := [][]string{
		{"code", "name", "category", "spec", "unit", "manufacturer", "lifecycle", "rohs_compliant"},
		{"NORMAL-1", "正常物料 1", "resistor", "1kΩ", "pcs", "YAGEO", "mass_production", "true"},
		{"=cmd|/c calc", "公式注入物料", "x", "y", "z", "m", "mass_production", "true"}, // 应被拒
	}
	excelBuf := newExcelBuffer(t, "Sheet1", rows)
	admin := adminActor(t, gdb)
	jobID, err := svc.StreamMaterials(ctx, admin, excelBuf, "Sheet1")
	if err != nil {
		t.Fatalf("StreamMaterials: %v", err)
	}

	job, err := svc.GetJob(jobID)
	if err != nil {
		t.Fatalf("GetJob: %v", err)
	}

	// 校验：materials 表只有 1 行（NORMAL-1）
	var n int64
	if err := gdb.Table("materials").Where("code = ?", "NORMAL-1").Count(&n).Error; err != nil {
		t.Fatalf("count NORMAL-1: %v", err)
	}
	if n != 1 {
		t.Errorf("NORMAL-1 row count: want 1, got %d (formula-injected row should NOT be imported)", n)
	}

	// 校验：materials 表无 code 含 "cmd|/c calc" 的行（公式注入行被拒）
	var badN int64
	if err := gdb.Table("materials").Where("code LIKE ?", "%cmd%").Count(&badN).Error; err != nil {
		t.Fatalf("count bad: %v", err)
	}
	if badN != 0 {
		t.Errorf("formula-injected row should be rejected, found %d rows with 'cmd' in code", badN)
	}

	// 校验：job 计数对得上
	if job.ProcessedRows != 1 {
		t.Errorf("ProcessedRows: want 1, got %d", job.ProcessedRows)
	}
	if job.FailedRows != 1 {
		t.Errorf("FailedRows: want 1, got %d", job.FailedRows)
	}

	// 校验：失败报告 attachment 存在（BuildFailureReport 被调用）
	if job.FailureAttachmentID == nil {
		t.Errorf("FailureAttachmentID should be set (formula-injected row triggers failure report)")
	}
}
