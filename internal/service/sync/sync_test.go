// Package sync_test —— 06-03b Mock ERP/MES 同步 + 重试 + 配置 CRUD 单测。
//
// 3 个 plan-named test（RED → GREEN gate）：
//   - TestMockRun_Determinism：同一 sync_config id 多次调 MockRun，counts/message/payload 完全相同
//   - TestMockRun_OptionARealShapedPayload：payload JSON 含 erp_records + batch_records + summary + timestamp
//                                            counts 在 [3-7] / [1-3] 范围
//   - TestRetryLog_NewLogReferencingOriginal：retry 后新增 log 行，Message 字段含 "[retry of #X]" 前缀
//
// RED stub：所有被测方法返 errRedPhase；3 测试均失败。
// GREEN 实装后 3 测试通过（含 NCR + Batch 真实数据 shape 校验）。
package sync_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/CPIC/promgr/internal/model"
	syncsvc "github.com/CPIC/promgr/internal/service/sync"
)

// TestMockRun_Determinism —— 同一 sync_config id 多次调 MockRun，counts/message/payload 完全相同。
//
// 验证点（plan acceptance: determinism test passes）：
//   1. MockRun 不报错（RED 失败：errRedPhase）
//   2. 同一 cfg.ID 调 3 次，返回的 RecordsIn/RecordsOut/Message/PayloadJSON 完全相同
//   3. 不同 cfg.ID 之间 counts 在 [3-7] / [1-3] 范围（boundary sanity check）
func TestMockRun_Determinism(t *testing.T) {
	svc, gdb := newSyncSvcDB(t)
	defer closeDB(t, gdb)

	admin := adminActor(t, gdb)
	cfg := createTestConfig(t, gdb, "TEST-DET-01", true)

	// 第一次运行
	r1, err := svc.MockRun(ctx, admin, cfg)
	if err != nil {
		t.Fatalf("MockRun #1: %v (RED expects errRedPhase; GREEN expects nil)", err)
	}
	// 第二次、第三次（确定性校验）
	r2, err := svc.MockRun(ctx, admin, cfg)
	if err != nil {
		t.Fatalf("MockRun #2: %v", err)
	}
	r3, err := svc.MockRun(ctx, admin, cfg)
	if err != nil {
		t.Fatalf("MockRun #3: %v", err)
	}

	// —— Assertions ——
	if r1.RecordsIn != r2.RecordsIn || r2.RecordsIn != r3.RecordsIn {
		t.Errorf("RecordsIn not deterministic: %d / %d / %d", r1.RecordsIn, r2.RecordsIn, r3.RecordsIn)
	}
	if r1.RecordsOut != r2.RecordsOut || r2.RecordsOut != r3.RecordsOut {
		t.Errorf("RecordsOut not deterministic: %d / %d / %d", r1.RecordsOut, r2.RecordsOut, r3.RecordsOut)
	}
	if r1.Message != r2.Message || r2.Message != r3.Message {
		t.Errorf("Message not deterministic: %q / %q / %q", r1.Message, r2.Message, r3.Message)
	}
	if r1.PayloadJSON != r2.PayloadJSON || r2.PayloadJSON != r3.PayloadJSON {
		t.Errorf("PayloadJSON not deterministic across runs")
	}

	// Counts 在文档范围内（Q3 locked: 3-7 NCR / 1-3 batch）
	if r1.RecordsIn < 3 || r1.RecordsIn > 7 {
		t.Errorf("RecordsIn out of [3-7] range: got %d", r1.RecordsIn)
	}
	if r1.RecordsOut < 1 || r1.RecordsOut > 3 {
		t.Errorf("RecordsOut out of [1-3] range: got %d", r1.RecordsOut)
	}

	// Message 文案格式
	if !strings.Contains(r1.Message, "synced") || !strings.Contains(r1.Message, "erp") || !strings.Contains(r1.Message, "batch") {
		t.Errorf("Message format unexpected: %q (want 'synced N erp, M batch')", r1.Message)
	}
}

// TestMockRun_OptionARealShapedPayload —— payload JSON 含真实 ERP/MES 响应 shape。
//
// 验证点（Q3 user-approved Option A）：
//   1. PayloadJSON 能 JSON 解析
//   2. 包含 erp_records 数组（每元素有 id/code/status/severity，对齐 Phase 5 NCR）
//   3. 包含 batch_records 数组（每元素有 id/code/stage/product_id，对齐 Phase 1 Batch）
//   4. 包含 timestamp 字段
//   5. len(erp_records) === RecordsIn；len(batch_records) === RecordsOut
func TestMockRun_OptionARealShapedPayload(t *testing.T) {
	svc, gdb := newSyncSvcDB(t)
	defer closeDB(t, gdb)

	admin := adminActor(t, gdb)
	cfg := createTestConfig(t, gdb, "TEST-SHAPE-01", true)

	r, err := svc.MockRun(ctx, admin, cfg)
	if err != nil {
		t.Fatalf("MockRun: %v", err)
	}

	// JSON 解析
	var payload map[string]any
	if err := json.Unmarshal([]byte(r.PayloadJSON), &payload); err != nil {
		t.Fatalf("PayloadJSON not valid JSON: %v (raw: %s)", err, r.PayloadJSON)
	}

	// erp_records
	erpRecords, ok := payload["erp_records"].([]any)
	if !ok {
		t.Fatalf("payload.erp_records missing or not array: %v", payload["erp_records"])
	}
	if len(erpRecords) != r.RecordsIn {
		t.Errorf("len(erp_records)=%d != RecordsIn=%d", len(erpRecords), r.RecordsIn)
	}
	// 每元素必须有 id/code/status/severity（前 4 字段，用 map 字段存在性校验）
	if len(erpRecords) > 0 {
		first, ok := erpRecords[0].(map[string]any)
		if !ok {
			t.Fatalf("erp_records[0] not an object: %v", erpRecords[0])
		}
		for _, k := range []string{"id", "code", "status", "severity"} {
			if _, has := first[k]; !has {
				t.Errorf("erp_records[0] missing field %q (Phase 5 NCR shape)", k)
			}
		}
	}

	// batch_records
	batchRecords, ok := payload["batch_records"].([]any)
	if !ok {
		t.Fatalf("payload.batch_records missing or not array: %v", payload["batch_records"])
	}
	if len(batchRecords) != r.RecordsOut {
		t.Errorf("len(batch_records)=%d != RecordsOut=%d", len(batchRecords), r.RecordsOut)
	}
	if len(batchRecords) > 0 {
		first, ok := batchRecords[0].(map[string]any)
		if !ok {
			t.Fatalf("batch_records[0] not an object: %v", batchRecords[0])
		}
		for _, k := range []string{"id", "code", "stage", "product_id"} {
			if _, has := first[k]; !has {
				t.Errorf("batch_records[0] missing field %q (Phase 1 Batch shape)", k)
			}
		}
	}

	// timestamp 字段
	if _, has := payload["timestamp"]; !has {
		t.Errorf("payload missing timestamp field")
	}
}

// TestRetryLog_NewLogReferencingOriginal —— 重试后新增 log 行，Message 含 "[retry of #X]" 前缀。
//
// 验证点（plan acceptance: retry creates new log row referencing original）：
//   1. 先 MockRun 一次产生原始 log（通过 RunConfig 路径），拿到原始 logID
//   2. 调 RetryLog(logID)，返 newLogID > 0
//   3. 新 log 的 Message 含 "[retry of #X]"（X = 原始 logID）
//   4. 新 log 的 ConfigID 与原始相同
//
// 注：原始 log 通过 service.RunConfig 写入（GREEN 阶段才有；RED 阶段直接 DB 插一行）。
func TestRetryLog_NewLogReferencingOriginal(t *testing.T) {
	svc, gdb := newSyncSvcDB(t)
	defer closeDB(t, gdb)

	admin := adminActor(t, gdb)
	cfg := createTestConfig(t, gdb, "TEST-RETRY-01", true)

	// 先跑一次 MockRun，拿到原始 payload + counts
	r, err := svc.MockRun(ctx, admin, cfg)
	if err != nil {
		t.Fatalf("MockRun initial: %v", err)
	}

	// 直接 DB 插一行 SyncLog（绕过 RunConfig；RunConfig 在 GREEN 阶段才落）
	// —— 模拟 admin 已经跑过一次同步，产生 logID=42
	origLog := model.SyncLog{
		ConfigID:   cfg.ID,
		Result:     model.SyncResultSuccess,
		RecordsIn:  r.RecordsIn,
		RecordsOut: r.RecordsOut,
		Message:    r.PayloadJSON,
	}
	// StartedAt/FinishedAt 由 DB 默认 / 服务端补
	if err := gdb.Create(&origLog).Error; err != nil {
		t.Fatalf("create origLog: %v", err)
	}

	// 调 RetryLog
	newLogID, err := svc.RetryLog(ctx, admin, origLog.ID)
	if err != nil {
		t.Fatalf("RetryLog: %v (RED expects errRedPhase)", err)
	}
	if newLogID == 0 {
		t.Fatal("newLogID should be > 0")
	}

	// 拉新 log 行校验
	var newLog model.SyncLog
	if err := gdb.First(&newLog, newLogID).Error; err != nil {
		t.Fatalf("load newLog: %v", err)
	}

	// —— Assertions ——
	if newLog.ConfigID != cfg.ID {
		t.Errorf("newLog.ConfigID=%d, want %d (same as original)", newLog.ConfigID, cfg.ID)
	}
	prefix := fmt.Sprintf("[retry of #%d]", origLog.ID)
	if !strings.HasPrefix(newLog.Message, prefix) {
		t.Errorf("newLog.Message should start with %q, got: %q", prefix, newLog.Message[:min(80, len(newLog.Message))])
	}
	// 重试的 counts 应与原始一致（同一 cfg.ID → 同一 seed → 同一结果）
	if newLog.RecordsIn != origLog.RecordsIn {
		t.Errorf("newLog.RecordsIn=%d, want %d (deterministic re-run)", newLog.RecordsIn, origLog.RecordsIn)
	}
	if newLog.RecordsOut != origLog.RecordsOut {
		t.Errorf("newLog.RecordsOut=%d, want %d", newLog.RecordsOut, origLog.RecordsOut)
	}
}

// TestConfigCRUD_FullCycle —— admin 走完整 CRUD：create → list → get → update → delete。
//
// 验证点（plan acceptance: 配置 CRUD）：
//   1. Create 写入新配置，Code 唯一校验生效
//   2. List 至少返回新建项
//   3. Get by id 返回详情
//   4. Update 改 enabled / name 后从 Get 看到新值
//   5. Delete 后 Get 返 ErrSyncConfigNotFound
func TestConfigCRUD_FullCycle(t *testing.T) {
	svc, gdb := newSyncSvcDB(t)
	defer closeDB(t, gdb)

	admin := adminActor(t, gdb)

	// 1. Create
	cfg, err := svc.CreateConfig(ctx, admin, syncsvc.CreateConfigInput{
		Code:     "TEST-CRUD-01",
		Name:     "CRUD 测试",
		System:   "erp",
		Direction: model.SyncDirectionInbound,
		Endpoint: "mock://crud.local",
		AuthType: "api_key",
		Enabled:  false,
	})
	if err != nil {
		t.Fatalf("Create: %v (RED expects errRedPhase)", err)
	}
	if cfg.ID == 0 {
		t.Fatal("cfg.ID should be > 0 after Create")
	}

	// 2. List
	cfgs, err := svc.ListConfigs(ctx, admin)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	found := false
	for _, c := range cfgs {
		if c.Code == "TEST-CRUD-01" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("List did not include created config")
	}

	// 3. Get
	got, err := svc.GetConfig(ctx, admin, cfg.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Code != "TEST-CRUD-01" || !got.Enabled == false {
		t.Errorf("Get returned wrong values: code=%q enabled=%v", got.Code, got.Enabled)
	}

	// 4. Update（启用 + 改名）
	newName := "CRUD 改名后"
	enabled := true
	updated, err := svc.UpdateConfig(ctx, admin, cfg.ID, syncsvc.UpdateConfigInput{
		Name:    &newName,
		Enabled: &enabled,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != newName || !updated.Enabled {
		t.Errorf("Update did not apply: name=%q enabled=%v", updated.Name, updated.Enabled)
	}

	// 5. Delete
	if err := svc.DeleteConfig(ctx, admin, cfg.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	// 二次 Get 应返 ErrSyncConfigNotFound
	if _, err := svc.GetConfig(ctx, admin, cfg.ID); err == nil {
		t.Errorf("Get after Delete should fail, got nil err")
	} else if !errors.Is(err, syncsvc.ErrSyncConfigNotFound) {
		t.Errorf("Get after Delete should return ErrSyncConfigNotFound, got: %v", err)
	}
}
