# Phase 3: Test - Pattern Map

**Mapped:** 2026-08-08
**Files analyzed:** 36 (Backend: 17 / Frontend: 19)
**Analogs found:** 30 / 36 (JudgeItem + dynamic `:prop` form + DefectCode dialog + NG→NCR handoff = 4 novel patterns, partial analogs only)

## Phase 3 Scope (file ownership)

### New files (Phase 3 owns exclusively)

| Path | Role | Notes |
|---|---|---|
| `internal/service/testparam/list.go` | service | 双层合并查询（global+product） |
| `internal/service/testparam/crud.go` | service | TestParam CRUD + code 唯一性校验 |
| `internal/service/testparam/errors.go` | service-errors | `ErrTestParamCodeConflict` / `ErrTestParamNotFound` |
| `internal/service/testrecord/judge.go` | service | `JudgeItem` 闭区间 + 人工判定 (D-05/06/07) |
| `internal/service/testrecord/aggregate.go` | service | `AggregateResult(items)` service 层重算 (D-08) |
| `internal/service/testrecord/submit.go` | service | `SubmitRecordTx` 单事务编排 (D-09/10/11) |
| `internal/service/testrecord/list.go` | service | `ListByTask` / `ListByBatch` 详情聚合 |
| `internal/service/testrecord/update.go` | service | `LockedAt` 拦截 (D-12) |
| `internal/service/testrecord/ncr_handoff.go` | service | `BuildNcrHandoffURL(item)` 11 字段 (D-14) |
| `internal/service/testrecord/errors.go` | service-errors | `ErrRecordLocked` / `ErrTestRecordNotFound` |
| `internal/service/dict/test_category.go` | service | DictTestCategory CRUD (D-02) |
| `internal/service/dict/errors.go` | service-errors | Dict 通用 sentinel |
| `internal/handler/testparam.go` | handler | TestParam 5 endpoints |
| `internal/handler/testrecord.go` | handler | TestRecord 4 endpoints |
| `internal/handler/dict.go` | handler | dict_test_categories 4 endpoints |
| `web/src/views/TestRecordFormView.vue` | view (新建/编辑) | 动态 `:prop` 表单 + 实时染色 + 单事务提交 |
| `web/src/views/TestRecordDetailView.vue` | view (详情) | items 表 + 附件区 + NG 行「生成 NCR」 |
| `web/src/views/TestRecordListView.vue` | view (列表) | BatchDetailView 检验 tab 内嵌 |
| `web/src/views/ProductDetailView.vue` | view (新建 4-tab) | D-03 「检验项」tab |
| `web/src/views/test/TestParamEditorDialog.vue` | view (dialog) | admin 添加/编辑检验项 |
| `web/src/views/test/DefectCodeDialog.vue` | view (dialog) | NG 行强制选不良分类 |
| `web/src/components/test/NgNcrHandoffButton.vue` | component | ElPopover + router.push |
| `web/src/views/dict/DictTestCategoryView.vue` | view (admin) | 6 大类 + 10 子类管理 |
| `web/src/views/dict/DictTestCategoryEditDialog.vue` | view (dialog) | 字典增删改 dialog |
| `web/src/stores/testRecord.ts` | store (Pinia) | current record/items/dirty/upload IDs/loading |
| `web/src/stores/testParam.ts` | store (Pinia) | 双层 TestParam 列表 |
| `web/src/api/testparam.ts` | api | 5 endpoint 封装 |
| `web/src/api/testrecord.ts` | api | 4 endpoint + BuildNcrHandoffURL type |
| `web/src/api/dict.ts` | api (extension) | 增加 test_categories endpoints |

### Shared files (append-only)

| Path | Phase 3 operation | Conflict risk |
|---|---|---|
| `internal/handler/router.go` | append `/test-params` / `/test-records` / `/dict/test-categories` 在 v1 组末尾 | **LOW** |
| `internal/handler/api.go` | append `TestParam` + `TestRecord` + `Dict` fields 到 `API` struct | **LOW** |
| `cmd/server/main.go` | append service 注入 + attachmentSvc 共享 | **LOW** |
| `internal/db/migrate.go` | append `&model.DictTestCategory{}`（AutoMigrate ADD COLUMN for `test_records.locked_at`） | **LOW** |
| `internal/model/test.go` | append `LockedAt *time.Time` 列（Phase 3 唯一 schema 增量） | **极低** |
| `internal/model/rbac.go` | append 6 perm constants + extend `RolePermissionMatrix` + extend `AllPermCodes` | **极低** |
| `internal/model/dict.go` | append `DictTestCategory` struct（沿用 DictDefectCategory 形态） | **极低** |
| `internal/db/seed.go` | append 6 perm descriptions + seed TestParam + seed dict_test_categories + seed TestRecord (含 NG item) | **LOW** |
| `internal/service/errors.go` | append 4 sentinel + CodeRecordLocked / CodeTestParamCodeConflict / CodeTestParamNotFound / CodeTestRecordNotFound | **LOW** |
| `web/src/router/index.ts` | append 5 routes: test-records (3 个) + products/:id + admin/dicts/test-categories | **LOW** |
| `web/src/views/BatchDetailView.vue` | replace 「检验」tab 占位 → `<TestRecordListView>` | **LOW** |
| `web/src/views/LayoutView.vue` | append `检验分类管理` nav item（perm `testparam:write`，admin only） | **LOW** |
| `web/src/styles/_tokens.css` | append Phase 3 EP variable overrides (§3.3 of 03-UI-SPEC.md) | **极低** |
| `web/src/stores/attachment.ts` | 复用 confirmBatch 已实现（无需修改） | **无** |
| `web/src/components/attachment/AttachmentUploader.vue` | 复用串行上传队列（无需修改） | **无** |

### Forbidden operations

- **MUST NOT** touch `internal/model/test.go` 除追加 `LockedAt *time.Time` 列外（Phase 1 D-01 锁，Phase 3 仅 ATT 类增量）
- **MUST NOT** rebuild `web/dist/`（让 Phase 5 milestone merge 时一次性 rebuild）
- **MUST NOT** 写 `record.Result` 字段由 client 上传（service 必须 `AggregateResult(items)` 重算 — Pitfall 4）
- **MUST NOT** 直传 `attachments/confirm` 端点（必须复用 `attachmentSvc.ConfirmBatchTx` 共享 tx handle — Pitfall 5）

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/service/testparam/list.go` | service | CRUD + 双层合并查询 | `internal/service/material/list` + `internal/service/product/product.go` List | **exact** |
| `internal/service/testparam/crud.go` | service | CRUD + 唯一性 | `internal/service/material/service.go` Create (code 唯一性) | **exact** |
| `internal/service/testparam/errors.go` | service-errors | sentinel | `internal/service/material/errors.go` | **exact** |
| `internal/service/testrecord/judge.go` | service | pure function (判定) | **NO ANALOG** — novel 闭区间 + 人工判定 | **none** (RESEARCH §Pattern 2 + §Code Examples JudgeItem) |
| `internal/service/testrecord/aggregate.go` | service | pure function (聚合) | `internal/service/material/graph.go` AggregateGraph (server-side 聚合) | **partial** |
| `internal/service/testrecord/submit.go` | service | 单事务编排 | `internal/service/board/column.go` DeleteWithMigrate (tx) + `internal/service/attachment/confirm.go` ConfirmBatchTx (共享 tx) | **exact** (Pitfall 5 关键) |
| `internal/service/testrecord/list.go` | service | 聚合 (detail + items + attachments) | `internal/service/batch/batch.go` Detail (3-COUNT pattern) | **exact** |
| `internal/service/testrecord/update.go` | service | CRUD + LockedAt 拦截 | `internal/service/board/task.go` MoveTask (is_blocked 拦截) | **role-match** |
| `internal/service/testrecord/ncr_handoff.go` | service | URL 生成 (map[string]string) | **NO ANALOG** — novel 11 字段 handoff | **none** (RESEARCH §Pattern 4 + §Code Examples BuildNcrHandoffURL) |
| `internal/service/testrecord/errors.go` | service-errors | sentinel | `internal/service/board/errors.go` | **exact** |
| `internal/service/dict/test_category.go` | service | CRUD | `internal/service/material/service.go` CRUD pattern | **exact** (同 DictDefectCategory 形态) |
| `internal/service/dict/errors.go` | service-errors | sentinel | `internal/service/material/errors.go` | **exact** |
| `internal/handler/testparam.go` | handler | request-response (5 endpoints) | `internal/handler/material.go` (CRUD handler pattern) | **exact** |
| `internal/handler/testrecord.go` | handler | request-response (4 endpoints) | `internal/handler/board.go` (multi-endpoint pattern) | **exact** |
| `internal/handler/dict.go` | handler | request-response (4 endpoints) | `internal/handler/column_scheme.go` | **exact** |
| `internal/handler/api.go` (MODIFY) | handler DI | DI struct append | `internal/handler/api.go` (current 7 fields) | **exact** |
| `internal/handler/router.go` (MODIFY) | handler routing | append routes | `internal/handler/router.go` (v1 group) | **exact** |
| `cmd/server/main.go` (MODIFY) | wiring | append service init | `cmd/server/main.go` (current 7 service inits) | **exact** |
| `internal/db/migrate.go` (MODIFY) | migration | append `DictTestCategory{}` + AutoMigrate ADD COLUMN | `internal/db/migrate.go` (current 24 models) | **exact** |
| `internal/model/test.go` (MODIFY) | schema | append `LockedAt *time.Time` | **NO ANALOG** — first TestRecord schema mutation | **none** (glebarez/sqlite ADD COLUMN verified in Phase 4 04-03) |
| `internal/model/dict.go` (MODIFY) | schema | append `DictTestCategory` | `internal/model/dict.go` DictDefectCategory (lines 7-17) | **exact** |
| `internal/model/rbac.go` (MODIFY) | RBAC | append 6 perm constants | `internal/model/rbac.go` (current 23 perms) | **exact** |
| `internal/db/seed.go` (MODIFY) | seed | append 6 perm descriptions + TestParam seed + dict_test_categories seed + TestRecord seed (含 NG item) | `internal/db/seed.go` (existing per-table idempotent pattern) | **exact** |
| `internal/service/errors.go` (MODIFY) | sentinel | append 4 sentinels + 4 Code constants | `internal/service/errors.go` (current 11 sentinels) | **exact** |
| `web/src/views/TestRecordFormView.vue` | view | 动态 prop 表单 + 实时染色 + 单事务提交 | **NO ANALOG** — novel `el-form :prop="items.${index}.x"` + UID | **none** (PITFALLS §8 + RESEARCH §Pattern 4) |
| `web/src/views/TestRecordDetailView.vue` | view | detail (items + attachment + NCR handoff) | `web/src/views/MaterialDetailView.vue` (tab structure) | **partial** |
| `web/src/views/TestRecordListView.vue` | view | list (嵌入 BatchDetailView tab) | `web/src/views/MaterialListView.vue` (table skeleton) | **role-match** |
| `web/src/views/ProductDetailView.vue` | view | 4-tab dossier (新建) | `web/src/views/MaterialDetailView.vue` (4-tab pattern) | **exact** |
| `web/src/views/test/TestParamEditorDialog.vue` | view (dialog) | form (admin CRUD) | `web/src/views/material/SupplierEditDialog.vue` | **exact** |
| `web/src/views/test/DefectCodeDialog.vue` | view (dialog) | 级联 dropdown + 阻塞 modal | **NO ANALOG** — novel 父类 → 子类级联 + close:false modal | **none** |
| `web/src/components/test/NgNcrHandoffButton.vue` | component | ElPopover + router.push | **NO ANALOG** — novel 11 字段 handoff button | **none** |
| `web/src/views/dict/DictTestCategoryView.vue` | view (admin) | tree-like 管理 | `web/src/views/MaterialListView.vue` (table skeleton) | **role-match** |
| `web/src/views/dict/DictTestCategoryEditDialog.vue` | view (dialog) | form | `web/src/views/material/SupplierEditDialog.vue` | **exact** |
| `web/src/stores/testRecord.ts` | store | Pinia setup syntax | `web/src/stores/attachment.ts` (upload IDs/loading 模式) | **exact** |
| `web/src/stores/testParam.ts` | store | Pinia setup syntax | `web/src/stores/board.ts` | **exact** |
| `web/src/api/testparam.ts` | api | typed wrappers | `web/src/api/material.ts` | **exact** |
| `web/src/api/testrecord.ts` | api | typed wrappers | `web/src/api/board.ts` | **exact** |
| `web/src/api/dict.ts` (MODIFY) | api (extension) | 增 test_categories 4 endpoints | `web/src/api/dict.ts` (现有 stub) | **exact** |
| `web/src/router/index.ts` (MODIFY) | router | append 5 routes | `web/src/router/index.ts` (current 12 routes) | **exact** |
| `web/src/views/BatchDetailView.vue` (MODIFY) | chrome | replace tab 占位 → TestRecordListView | `web/src/views/BatchDetailView.vue` (current `el-empty` placeholder) | **exact** |
| `web/src/views/LayoutView.vue` (MODIFY) | chrome | append 检验分类管理 nav item | `web/src/views/LayoutView.vue` (current 4 menu items) | **exact** |
| `web/src/styles/_tokens.css` (MODIFY) | tokens | append Phase 3 EP overrides | `web/src/styles/_tokens.css` (Phase 2 + 4 entries) | **exact** |

---

## Pattern Assignments

### `internal/service/testrecord/submit.go` (service, single-tx orchestration — INSP-06 核心)

**Analog:** `internal/service/attachment/confirm.go` `ConfirmBatchTx` (lines 25-49) + `internal/service/board/column.go` `DeleteWithMigrate` (lines 189-285, full tx)

**Imports pattern** (`attachment/confirm.go` lines 3-10):
```go
import (
    "context"
    "log/slog"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)
```

**SubmitRecordTx — single `db.Transaction` orchestration** (`board/column.go` DeleteWithMigrate lines 194-285 + `attachment/confirm.go` ConfirmBatchTx lines 32-39):
```go
// internal/service/testrecord/submit.go
type SubmitRecordInput struct {
    TaskID        uint
    SampleNo      string
    Remark        string
    Items         []SubmitRecordItemInput
    AttachmentIDs []uint
}

type SubmitRecordItemInput struct {
    ParamID         uint
    ValueNum        *float64
    ValueText       string
    ManualJudgement *model.Judgement
    DefectCode      string
    DefectNote      string
}

func (s *Service) SubmitRecordTx(ctx context.Context, a actor.Actor, in SubmitRecordInput) (*model.TestRecord, error) {
    if !a.HasPerm(model.PermTestRecordSubmit) {
        return nil, service.ErrForbidden
    }
    if len(in.Items) == 0 {
        return nil, service.Validation(map[string]string{"items": "required"})
    }

    // 校验 task 存在 + 预拉 params（含 SnapshotUSL/LSL 来源）
    var task model.TestTask
    if err := s.DB.WithContext(ctx).First(&task, in.TaskID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, service.ErrNotFound }
        return nil, fmt.Errorf("lookup task: %w", err)
    }
    paramIDs := make([]uint, 0, len(in.Items))
    for _, it := range in.Items { paramIDs = append(paramIDs, it.ParamID) }
    var params []model.TestParam
    if err := s.DB.WithContext(ctx).Where("id IN ?", paramIDs).Find(&params).Error; err != nil {
        return nil, err
    }
    paramByID := make(map[uint]*model.TestParam, len(params))
    for i := range params { paramByID[params[i].ID] = &params[i] }

    var record model.TestRecord
    err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        now := time.Now().UTC()
        record = model.TestRecord{
            TaskID:     in.TaskID,
            BatchID:    task.BatchID,
            SampleNo:   in.SampleNo,
            Remark:     in.Remark,
            TestedByID: &a.UserID,
            TestedAt:   now,
            Result:     model.JudgementTBD,
        }
        if err := tx.Create(&record).Error; err != nil {
            return fmt.Errorf("insert record: %w", err)
        }

        // items + SnapshotUSL/LSL + service 层重算 Judgement（D-08 防 client 篡改）
        items := make([]model.TestRecordItem, 0, len(in.Items))
        for _, inItem := range in.Items {
            p := paramByID[inItem.ParamID]
            if p == nil { return service.ErrNotFound }
            j, err := JudgeItem(inItem.ValueNum, inItem.ValueText, p, inItem.ManualJudgement)
            if err != nil { return err }
            items = append(items, model.TestRecordItem{
                RecordID:    record.ID,
                ParamID:     inItem.ParamID,
                ValueNum:    inItem.ValueNum,
                ValueText:   inItem.ValueText,
                Judgement:   j,
                DefectCode:  inItem.DefectCode,
                DefectNote:  inItem.DefectNote,
                SnapshotUSL: p.USL,
                SnapshotLSL: p.LSL,
            })
        }
        if err := tx.Create(&items).Error; err != nil {
            return fmt.Errorf("insert items: %w", err)
        }

        // D-08: service 重算整单 Result
        record.Result = AggregateResult(items)
        record.LockedAt = &now
        if err := tx.Model(&model.TestRecord{}).Where("id = ?", record.ID).
            Updates(map[string]any{"result": record.Result, "locked_at": record.LockedAt}).Error; err != nil {
            return fmt.Errorf("lock + aggregate: %w", err)
        }

        // INSP-06: ConfirmBatch 共享同一 tx handle（attachment/confirm.go ConfirmBatchTx lines 32-39）
        if err := s.AttachmentSvc.ConfirmBatchTx(ctx, a, model.BizTypeTestRecord, record.ID, in.AttachmentIDs); err != nil {
            return err // 整体回滚（D-10 物理文件不删 — 留给 RunGC）
        }
        return nil
    })
    if err != nil { return nil, err }
    return &record, nil
}
```

**Why this matters (Pitfall 5 / Phase 4 04-03 已验证):** Attachment service 的 ConfirmBatchTx 是「单 tx 内的 UPDATE」+ `WHERE uploaded_by_id = actor.UserID`（attachment/confirm.go lines 32-39）；嵌套调用时**共享同一个 `*gorm.DB` tx handle** 即可触发嵌套事务合并（实际由 GORM 维护 savepoint）。不需要手工 BEGIN/COMMIT。

---

### `internal/service/testrecord/judge.go` (service, pure-function 判定 — INSP-04)

**Analog:** **NO DIRECT ANALOG** (novel 制造业 OK/NG 判定) — 但概念上类似 `internal/service/material/graph.go` AggregateGraph (pure server-side 聚合)

**JudgeItem — number 闭区间 + text/enum/bool 人工判定** (per CONTEXT.md D-05/06/07):
```go
// internal/service/testrecord/judge.go
package testrecord

import (
    "math"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
)

// JudgeItem 决定单 item 的判定结果。D-05 闭区间 + D-06 人工优先 + D-07 required/NaN 兜底。
//
// D-05: number 走闭区间 [LSL, USL]；边界自身 OK
// D-06: text/enum/bool 走人工判定（manual_judgement != nil 优先）
// D-07: required=true + 空 → ErrValidation；number 空值（非 required）→ TBD
//
// 入参全用值类型 + 指针避免 nil deref；err 仅在 required+空值 时返 Validation。
func JudgeItem(
    valueNum *float64, valueText string,
    param *model.TestParam,
    manualJudgement *model.Judgement,
) (model.Judgement, error) {
    if param == nil { return "", service.ErrValidation }

    empty := isEmpty(valueNum, valueText)
    if param.Required && empty {
        return "", service.Validation(map[string]string{"value": "required"})
    }

    // D-06: 人工判定优先（text/enum/bool 唯一手段）
    if manualJudgement != nil {
        return *manualJudgement, nil
    }

    // D-05/D-07: number 自动判（闭区间）
    if param.ParamType == model.ParamTypeNumber {
        if empty || valueNum == nil {
            return model.JudgementTBD, nil // required=false 空值 → TBD
        }
        if math.IsNaN(*valueNum) || math.IsInf(*valueNum, 0) {
            return "", service.Validation(map[string]string{"value": "NaN/Infinity not allowed"})
        }
        if param.LSL != nil && *valueNum < *param.LSL { return model.JudgementNG, nil }
        if param.USL != nil && *valueNum > *param.USL { return model.JudgementNG, nil }
        return model.JudgementOK, nil
    }
    // text/enum/bool: required=false 空 → TBD；人工未填 → TBD
    return model.JudgementTBD, nil
}

func isEmpty(valueNum *float64, valueText string) bool {
    if valueNum != nil { return false }
    if valueText != "" { return false }
    return true
}
```

---

### `internal/service/testrecord/aggregate.go` (service, pure-function 聚合 — D-08 重算)

**Analog:** `internal/service/material/graph.go` AggregateGraph (server-side aggregation pattern, lines 50-138)

**AggregateResult — service 重算 Result (D-08)**:
```go
// internal/service/testrecord/aggregate.go
package testrecord

import "github.com/CPIC/promgr/internal/model"

// AggregateResult 按 D-08 聚合规则计算整单 Result：
//   - 任一 item.Judgement=NG → Record.Result=NG
//   - 全部 OK → OK
//   - 否则（含 NA/TBD）→ TBD
//
// service 层在 tx 内**用权威 items**重算覆盖 client 上传的 Result（Pitfall 4）。
func AggregateResult(items []model.TestRecordItem) model.Judgement {
    hasOK, hasNG, hasOther := false, false, false
    for i := range items {
        switch items[i].Judgement {
        case model.JudgementNG:
            hasNG = true
        case model.JudgementOK:
            hasOK = true
        default: // NA, TBD, "" 空值
            hasOther = true
        }
    }
    if hasNG { return model.JudgementNG }
    if hasOK && !hasOther { return model.JudgementOK }
    return model.JudgementTBD
}
```

---

### `internal/service/testrecord/list.go` (service, aggregation)

**Analog:** `internal/service/batch/batch.go` `Detail` (3-COUNT aggregation pattern) + `internal/service/board/board.go` GetBoard (group-by + map 避免 N+1)

**ListByBatch — 按 TestedAt DESC 拉 records（per D-17）+ items + attachments 详情聚合**:
```go
// internal/service/testrecord/list.go (excerpt)
func (s *Service) ListByBatch(ctx context.Context, a actor.Actor, batchID uint, page, pageSize int) ([]model.TestRecord, int64, error) {
    if !a.HasPerm(model.PermTestRecordRead) { return nil, 0, service.ErrForbidden }
    page, pageSize = normalizePaging(page, pageSize)
    q := s.DB.WithContext(ctx).Model(&model.TestRecord{}).Where("batch_id = ?", batchID)
    var total int64
    if err := q.Count(&total).Error; err != nil { return nil, 0, err }
    var records []model.TestRecord
    if err := q.Order("tested_at DESC").
        Offset((page - 1) * pageSize).Limit(pageSize).
        Find(&records).Error; err != nil { return nil, 0, err }
    return records, total, nil
}

// GetDetail 聚合 record + items + attachments（一次 service 调，前端免 3 次请求）
func (s *Service) GetDetail(ctx context.Context, a actor.Actor, recordID uint) (*model.TestRecord, []model.TestRecordItem, []model.Attachment, error) {
    if !a.HasPerm(model.PermTestRecordRead) { return nil, nil, nil, service.ErrForbidden }
    var record model.TestRecord
    if err := s.DB.WithContext(ctx).First(&record, recordID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, nil, nil, service.ErrNotFound }
        return nil, nil, nil, err
    }
    var items []model.TestRecordItem
    if err := s.DB.WithContext(ctx).Where("record_id = ?", recordID).Order("id ASC").Find(&items).Error; err != nil {
        return nil, nil, nil, err
    }
    var attachments []model.Attachment
    if err := s.DB.WithContext(ctx).Where("biz_type = ? AND biz_id = ? AND state = ?",
        model.BizTypeTestRecord, recordID, "confirmed").
        Order("id DESC").Find(&attachments).Error; err != nil {
        return nil, nil, nil, err
    }
    return &record, items, attachments, nil
}

func normalizePaging(page, pageSize int) (int, int) {
    if page < 1 { page = 1 }
    if pageSize < 1 { pageSize = 20 }
    if pageSize > 100 { pageSize = 100 }
    return page, pageSize
}
```

---

### `internal/service/testrecord/ncr_handoff.go` (service, URL handoff — INSP-07)

**Analog:** **NO DIRECT ANALOG** (novel 11 字段 handoff generator)

**BuildNcrHandoffURL — 11 字段 map[string]string 集中生成** (per CONTEXT.md D-14):
```go
// internal/service/testrecord/ncr_handoff.go
package testrecord

import (
    "context"
    "errors"
    "fmt"
    "strconv"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)

// BuildNcrHandoffURL 为 NG 行生成 NCR 创建页跳转 URL 的 query 11 字段。
//
// D-14 锁定的 11 字段：product_id / batch_id / task_id / record_id / item_id /
// param_id / defect_code / measured_value / lsl / usl / sample_no。
//
// 前端 `router.push({ name: 'ncr-new', query: <map> })` 一行触发，Phase 5 NCR
// 创建页 `useRoute().query` 接续。
func (s *Service) BuildNcrHandoffURL(ctx context.Context, a actor.Actor, itemID uint) (map[string]string, error) {
    if !a.HasPerm(model.PermTestRecordRead) { return nil, service.ErrForbidden }
    var item model.TestRecordItem
    if err := s.DB.WithContext(ctx).First(&item, itemID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, service.ErrNotFound }
        return nil, fmt.Errorf("lookup item: %w", err)
    }
    var record model.TestRecord
    if err := s.DB.WithContext(ctx).First(&record, item.RecordID).Error; err != nil { return nil, err }
    var param model.TestParam
    if err := s.DB.WithContext(ctx).First(&param, item.ParamID).Error; err != nil { return nil, err }
    var batch model.Batch
    if err := s.DB.WithContext(ctx).First(&batch, record.BatchID).Error; err != nil { return nil, err }

    return map[string]string{
        "from":           "test_record",
        "record_id":      strconv.FormatUint(uint64(record.ID), 10),
        "item_id":        strconv.FormatUint(uint64(item.ID), 10),
        "param_id":       strconv.FormatUint(uint64(item.ParamID), 10),
        "defect_code":    item.DefectCode,
        "measured_value": formatFloatPtr(item.ValueNum),
        "lsl":            formatFloatPtr(param.LSL),
        "usl":            formatFloatPtr(param.USL),
        "sample_no":      record.SampleNo,
        "task_id":        strconv.FormatUint(uint64(record.TaskID), 10),
        "batch_id":       strconv.FormatUint(uint64(record.BatchID), 10),
        "product_id":     strconv.FormatUint(uint64(batch.ProductID), 10),
    }, nil
}

func formatFloatPtr(p *float64) string {
    if p == nil { return "" }
    return strconv.FormatFloat(*p, 'f', -1, 64)
}
```

---

### `internal/service/testrecord/update.go` (service, LockedAt 拦截)

**Analog:** `internal/service/board/task.go` MoveTask (is_blocked 拦截模式, lines 207-209)

**checkLocked — service 层 LockedAt 拦截** (per CONTEXT.md D-12):
```go
// internal/service/testrecord/update.go (excerpt)
func checkLocked(record *model.TestRecord) error {
    if record.LockedAt != nil {
        return ErrRecordLocked // sentinel, code 10050
    }
    return nil
}

func (s *Service) Update(ctx context.Context, a actor.Actor, recordID uint, in UpdateRecordInput) (*model.TestRecord, error) {
    if !a.HasPerm(model.PermTestRecordUpdate) { return nil, service.ErrForbidden }
    var r model.TestRecord
    if err := s.DB.WithContext(ctx).First(&r, recordID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, service.ErrNotFound }
        return nil, err
    }
    if err := checkLocked(&r); err != nil { return nil, err }
    // ... partial update fields
    return &r, nil
}
```

---

### `internal/service/testrecord/errors.go` (service-errors)

**Analog:** `internal/service/board/errors.go` (lines 14-17, re-export pattern)

```go
// internal/service/testrecord/errors.go
package testrecord

import "github.com/CPIC/promgr/internal/service"

// Phase 3 sentinels（append-only in service/errors.go）：
//   CodeRecordLocked            = 10050  // 检验记录已锁定，无法修改
//   CodeTestParamCodeConflict   = 10051  // TestParam code 唯一冲突
//   CodeTestParamNotFound       = 10052  // TestParam 不存在
//   CodeTestRecordNotFound      = 10053  // TestRecord 不存在

var (
    ErrRecordLocked         = service.ErrRecordLocked
    ErrTestParamCodeConflict = service.ErrTestParamCodeConflict
    ErrTestParamNotFound    = service.ErrTestParamNotFound
    ErrTestRecordNotFound   = service.ErrTestRecordNotFound
)
```

---

### `internal/service/testparam/list.go` (service, 双层合并查询 — INSP-01 D-01)

**Analog:** `internal/service/product/product.go` List (basic CRUD) + `internal/service/material/service.go` ListWithDSL (filter pattern)

**ListMerged — 全局 + 产品级合并按 code 去重** (per CONTEXT.md D-01):
```go
// internal/service/testparam/list.go
func (s *Service) ListMerged(ctx context.Context, a actor.Actor, productID uint, scope string) ([]model.TestParam, error) {
    if !a.HasPerm(model.PermTestParamRead) { return nil, service.ErrForbidden }
    var items []model.TestParam
    q := s.DB.WithContext(ctx).Model(&model.TestParam{})
    switch scope {
    case "global":
        q = q.Where("product_id IS NULL")
    case "product":
        q = q.Where("product_id = ?", productID)
    default:
        // merged: 全局 OR 当前产品级
        q = q.Where("product_id IS NULL OR product_id = ?", productID)
    }
    if err := q.Order("product_id DESC, sort_order ASC, id ASC").
        Find(&items).Error; err != nil { return nil, err }

    // 按 code 去重（产品级优先）
    seen := make(map[string]struct{}, len(items))
    out := make([]model.TestParam, 0, len(items))
    for _, it := range items {
        if _, ok := seen[it.Code]; ok { continue }
        seen[it.Code] = struct{}{}
        out = append(out, it)
    }
    return out, nil
}
```

---

### `internal/service/testparam/crud.go` (service, CRUD)

**Analog:** `internal/service/material/service.go` Create (lines 53-94, code 唯一性)

**CreateTestParam — code 全库唯一 + 校验必填**:
```go
// internal/service/testparam/crud.go (excerpt)
type CreateTestParamInput struct {
    ProductID  *uint
    Code       string
    Name       string
    ParamType  model.ParamType
    Unit       string
    USL        *float64
    LSL        *float64
    Options    string // enum JSON
    Required   bool
    SortOrder  int
}

func (s *Service) Create(ctx context.Context, a actor.Actor, in CreateTestParamInput) (*model.TestParam, error) {
    if !a.HasPerm(model.PermTestParamWrite) { return nil, service.ErrForbidden }
    if in.Code == "" || in.Name == "" || in.ParamType == "" {
        return nil, service.Validation(map[string]string{"code": "required", "name": "required", "param_type": "required"})
    }
    if in.ParamType == model.ParamTypeNumber && in.USL == nil && in.LSL == nil {
        return nil, service.Validation(map[string]string{"usl/lsl": "at least one required for number type"})
    }
    if in.ParamType == model.ParamTypeEnum && in.Options == "" {
        return nil, service.Validation(map[string]string{"options": "required for enum type"})
    }

    var existing model.TestParam
    err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
    if err == nil { return nil, ErrTestParamCodeConflict }
    if !errors.Is(err, gorm.ErrRecordNotFound) { return nil, fmt.Errorf("lookup test param: %w", err) }

    p := model.TestParam{
        ProductID: in.ProductID,
        Code:      in.Code, Name: in.Name, ParamType: in.ParamType,
        Unit: in.Unit, USL: in.USL, LSL: in.LSL, Options: in.Options,
        Required: in.Required, SortOrder: in.SortOrder,
    }
    if err := s.DB.WithContext(ctx).Create(&p).Error; err != nil { return nil, fmt.Errorf("create test param: %w", err) }
    return &p, nil
}
```

---

### `internal/service/dict/test_category.go` (service, dict CRUD)

**Analog:** `internal/service/material/service.go` Create (code 唯一性) — 沿用 DictDefectCategory 形态

**CRUD 5 endpoint pattern** — 与 TestParam CRUD 1:1 同形态（仅 model 不同）。

---

### `internal/handler/testparam.go` (handler, 5 endpoints)

**Analog:** `internal/handler/material.go` (5 endpoints, CRUD pattern)

**Imports + DTO pattern** (`handler/material.go` lines 14-60):
```go
package handler

import (
    "errors"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

    "github.com/CPIC/promgr/internal/middleware"
    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    testsvc "github.com/CPIC/promgr/internal/service/testparam"
)

// testParamDTO 是 TestParam 的 JSON 序列化层。
type testParamDTO struct {
    ID         uint    `json:"id"`
    ProductID  *uint   `json:"product_id"`
    Code       string  `json:"code"`
    Name       string  `json:"name"`
    ParamType  string  `json:"param_type"`
    Unit       string  `json:"unit"`
    USL        *float64 `json:"usl"`
    LSL        *float64 `json:"lsl"`
    Options    string  `json:"options"`
    Required   bool    `json:"required"`
    SortOrder  int     `json:"sort_order"`
    ScopeBadge string  `json:"scope_badge"` // computed: "全局" / "产品级"
    CreatedAt  string  `json:"created_at"`
    UpdatedAt  string  `json:"updated_at"`
}

func toTestParamDTO(p *model.TestParam) testParamDTO {
    badge := "产品级"
    if p.ProductID == nil { badge = "全局" }
    return testParamDTO{
        ID: p.ID, ProductID: p.ProductID, Code: p.Code, Name: p.Name,
        ParamType: string(p.ParamType), Unit: p.Unit,
        USL: p.USL, LSL: p.LSL, Options: p.Options,
        Required: p.Required, SortOrder: p.SortOrder, ScopeBadge: badge,
        CreatedAt: p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
        UpdatedAt: p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
    }
}
```

**HandleListTestParams — 接受 ?product_id=&scope= query**:
```go
// HandleListTestParams GET /api/v1/test-params
func (h *API) HandleListTestParams(c *gin.Context) {
    productID, _ := strconv.ParseUint(c.Query("product_id"), 10, 64)
    scope := c.Query("scope") // "global" | "product" | "" (merged)
    a, _ := middleware.FromGin(c)
    items, err := h.TestParam.ListMerged(c.Request.Context(), a, uint(productID), scope)
    if err != nil { writeTestParamError(c, err); return }
    dtos := make([]testParamDTO, len(items))
    for i := range items { dtos[i] = toTestParamDTO(&items[i]) }
    OK(c, gin.H{"items": dtos, "total": len(dtos)})
}
```

**writeTestParamError — error mapping** (`handler/board.go` lines 510-528 pattern):
```go
func writeTestParamError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, service.ErrValidation):
        Fail(c, service.CodeValidation, err.Error())
    case errors.Is(err, testsvc.ErrTestParamCodeConflict):
        Fail(c, service.CodeTestParamCodeConflict, err.Error())
    case errors.Is(err, testsvc.ErrTestParamNotFound):
        HTTPError(c, http.StatusNotFound, "检验项不存在")
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

---

### `internal/handler/testrecord.go` (handler, 4 endpoints)

**Analog:** `internal/handler/board.go` (multi-endpoint pattern, lines 107-200)

**HandleSubmitTestRecord — POST /api/v1/tasks/:task_id/test-records**:
```go
// HandleSubmitTestRecord POST /api/v1/tasks/:task_id/test-records
func (h *API) HandleSubmitTestRecord(c *gin.Context) {
    taskID, err := strconv.ParseUint(c.Param("task_id"), 10, 64)
    if err != nil { Fail(c, service.CodeValidation, "task_id 非法"); return }
    var req submitTestRecordRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
        return
    }
    a, _ := middleware.FromGin(c)
    record, err := h.TestRecord.SubmitRecordTx(c.Request.Context(), a, toServiceInput(req, uint(taskID)))
    if err != nil { writeTestRecordError(c, err); return }
    OK(c, gin.H{"id": record.ID, "result": record.Result, "locked_at": record.LockedAt})
}
```

**writeTestRecordError — 含 LockedAt + Conflict 等业务码** (`handler/board.go` writeBoardError 模式):
```go
func writeTestRecordError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, testsvc.ErrRecordLocked):
        Fail(c, service.CodeRecordLocked, "检验记录已锁定，无法修改")
    case errors.Is(err, testsvc.ErrTestRecordNotFound):
        HTTPError(c, http.StatusNotFound, "检验记录不存在")
    case errors.Is(err, service.ErrValidation):
        Fail(c, service.CodeValidation, err.Error())
    case errors.Is(err, service.ErrNotFound):
        HTTPError(c, http.StatusNotFound, "资源不存在")
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

---

### `internal/handler/dict.go` (handler, dict_test_categories 4 endpoints)

**Analog:** `internal/handler/column_scheme.go` (4-endpoint CRUD pattern)

5-endpoint + 4-endpoint CRUD handler 沿用同一形态：`HandleList` / `HandleCreate` / `HandleUpdate` / `HandleDelete` + `write*Error` 统一翻译 sentinel。

---

### `internal/handler/api.go` (MODIFY — DI struct append)

**Append fields** (lines 26-34):
```go
// internal/handler/api.go (MODIFY)
type API struct {
    Auth         *auth.Service
    Product      *product.Service
    Batch        *batch.Service
    Board        *BoardAggregate
    Material     *material.Service
    ColumnScheme *columnscheme.Service
    Attachment   *attachment.Service
    // Phase 3 append:
    TestParam    *testparam.Service
    TestRecord   *testrecord.Service
    Dict         *dict.Service
}
```

---

### `internal/handler/router.go` (MODIFY — append routes)

**Append after existing attachments group** (per Phase 3 D-20, 4-route-group append-only):
```go
// internal/handler/router.go (MODIFY): inside v1 group after attachments
// —— TestParams（Phase 3 INSP-01；5 endpoints；D-22 perm）——
testParams := v1.Group("/test-params", middleware.JWT(authSvc))
{
    testParams.GET("", middleware.RequirePerm(model.PermTestParamRead), api.HandleListTestParams)
    testParams.GET("/:id", middleware.RequirePerm(model.PermTestParamRead), api.HandleGetTestParam)
    testParams.POST("", middleware.RequirePerm(model.PermTestParamWrite), api.HandleCreateTestParam)
    testParams.PUT("/:id", middleware.RequirePerm(model.PermTestParamWrite), api.HandleUpdateTestParam)
    testParams.DELETE("/:id", middleware.RequirePerm(model.PermTestParamWrite), api.HandleDeleteTestParam)
}

// —— TestRecords（Phase 3 INSP-06/07；4 endpoints；D-22 perm）——
// 静态段 /tasks/:id/test-records + /batches/:id/test-records + /test-records/:id 必须在 :id 段之前注册
testRecords := v1.Group("", middleware.JWT(authSvc))
{
    testRecords.POST("/tasks/:task_id/test-records",
        middleware.RequirePerm(model.PermTestRecordSubmit),
        api.HandleSubmitTestRecord)
    testRecords.GET("/tasks/:task_id/test-records",
        middleware.RequirePerm(model.PermTestRecordRead),
        api.HandleListTestRecordsByTask)
    testRecords.GET("/batches/:batch_id/test-records",
        middleware.RequirePerm(model.PermTestRecordRead),
        api.HandleListTestRecordsByBatch)
    testRecords.GET("/test-records/:id",
        middleware.RequirePerm(model.PermTestRecordRead),
        api.HandleGetTestRecordDetail)
    testRecords.GET("/test-record-items/:id/handoff",
        middleware.RequirePerm(model.PermTestRecordRead),
        api.HandleBuildNcrHandoffURL)
}

// —— Dict Test Categories（Phase 3 INSP-01 D-02；4 endpoints；D-22 perm）——
dictCategories := v1.Group("/dict/test-categories", middleware.JWT(authSvc))
{
    dictCategories.GET("",
        middleware.RequirePerm(model.PermTestParamRead),
        api.HandleListDictTestCategories)
    dictCategories.POST("",
        middleware.RequirePerm(model.PermTestParamWrite),
        api.HandleCreateDictTestCategory)
    dictCategories.PUT("/:id",
        middleware.RequirePerm(model.PermTestParamWrite),
        api.HandleUpdateDictTestCategory)
    dictCategories.DELETE("/:id",
        middleware.RequirePerm(model.PermTestParamWrite),
        api.HandleDeleteDictTestCategory)
}
```

---

### `internal/model/test.go` (MODIFY — append LockedAt column)

**Schema delta — Phase 3 唯一 TestRecord 增量** (per CONTEXT.md D-12):
```go
// internal/model/test.go (MODIFY): append 1 field
type TestRecord struct {
    BaseModel
    TaskID     uint      `gorm:"not null;index:idx_test_record_task" json:"task_id"`
    BatchID    uint      `gorm:"not null;index:idx_test_record_batch" json:"batch_id"`
    SampleNo   string    `gorm:"type:varchar(64)" json:"sample_no"`
    Result     Judgement `gorm:"type:varchar(8);not null;default:TBD;index:idx_test_record_result" json:"result"`
    Remark     string    `gorm:"type:text" json:"remark"`
    TestedByID *uint     `gorm:"index:idx_test_record_tester" json:"tested_by_id"`
    TestedAt   time.Time `gorm:"index:idx_test_record_tested_at" json:"tested_at"`
    // Phase 3 D-12 append：
    LockedAt *time.Time `gorm:"index:idx_test_record_locked" json:"locked_at"`
    // ... 关联不变
}
```

---

### `internal/model/dict.go` (MODIFY — append DictTestCategory)

**沿用 DictDefectCategory 形态** (`dict.go` lines 7-17):
```go
// internal/model/dict.go (MODIFY): append
// DictTestCategory 是检验分类字典（D-02 独立字典表，复检分类与 NCR 不良分类分离）。
//
// 形态与 DictDefectCategory 一致：{code, name, parent_code, sort_order, enabled}。
// 支持两级层级（parent_code="" 是 6 大类，parent_code="SIZE" 是子类）。
type DictTestCategory struct {
    BaseModel
    Code       string `gorm:"type:varchar(64);not null;uniqueIndex:idx_dict_test_category_code" json:"code"`
    Name       string `gorm:"type:varchar(128);not null" json:"name"`
    ParentCode string `gorm:"type:varchar(64);index:idx_dict_test_category_parent" json:"parent_code"`
    SortOrder  int    `gorm:"not null;default:0" json:"sort_order"`
    Enabled    bool   `gorm:"not null;default:true" json:"enabled"`
}

func (DictTestCategory) TableName() string { return "dict_test_categories" }
```

---

### `internal/model/rbac.go` (MODIFY — append 6 perm constants)

**Append after existing 23 perms** (lines 6-35):
```go
// internal/model/rbac.go (MODIFY): append Phase 3 perms
const (
    PermUserRead = "user:read" // existing
    // ... existing 22 perms ...

    // Phase 3 D-21 (6 new):
    PermTestParamRead      = "testparam:read"      // 全员
    PermTestParamWrite     = "testparam:write"     // admin only
    PermTestRecordRead     = "testrecord:read"     // 全员（含 viewer）
    PermTestRecordCreate   = "testrecord:create"   // admin + tester
    PermTestRecordUpdate   = "testrecord:update"   // admin + tester
    PermTestRecordSubmit   = "testrecord:submit"   // admin + tester
)

var AllPermCodes = []string{
    // ... existing 23
    PermTestParamRead, PermTestParamWrite,
    PermTestRecordRead, PermTestRecordCreate, PermTestRecordUpdate, PermTestRecordSubmit,
}

var RolePermissionMatrix = map[Role][]string{
    RoleAdmin: AllPermCodes, // admin 全部
    RoleTester: {
        // ... existing tester perms
        // Phase 3 append:
        PermTestParamRead, // tester 可看字典（不能写）
        PermTestRecordRead, PermTestRecordCreate, PermTestRecordUpdate, PermTestRecordSubmit,
    },
    RoleViewer: {
        // ... existing viewer perms
        // Phase 3 append:
        PermTestParamRead, PermTestRecordRead, // viewer 只读
    },
}
```

---

### `internal/service/errors.go` (MODIFY — append 4 sentinels + 4 codes)

**Append after existing 11 sentinels** (lines 14-57):
```go
// internal/service/errors.go (MODIFY): append
const (
    CodeRecordLocked          = 10050 // Phase 3 D-12：检验记录已锁定
    CodeTestParamCodeConflict = 10051 // Phase 3 D-01：TestParam code 唯一冲突
    CodeTestParamNotFound     = 10052 // Phase 3 INSP-01
    CodeTestRecordNotFound    = 10053 // Phase 3 INSP-06
)

var (
    ErrRecordLocked         = BusinessError{Code: CodeRecordLocked, Msg: "检验记录已锁定，无法修改"}
    ErrTestParamCodeConflict = BusinessError{Code: CodeTestParamCodeConflict, Msg: "检验项编码已存在"}
    ErrTestParamNotFound    = BusinessError{Code: CodeTestParamNotFound, Msg: "检验项不存在"}
    ErrTestRecordNotFound   = BusinessError{Code: CodeTestRecordNotFound, Msg: "检验记录不存在"}
)
```

---

### `cmd/server/main.go` (MODIFY — append service injection)

**Append after existing service inits**:
```go
// cmd/server/main.go (MODIFY): append Phase 3 services
// ... existing 7 service inits (auth, product, batch, boardAgg, material, columnScheme, attachment) ...
// Phase 3 append:
testParamSvc := testparam.NewService(gdb)
testRecordSvc := testrecord.NewService(gdb, attachmentSvc) // 注入 attachmentSvc for ConfirmBatchTx
dictSvc := dict.NewService(gdb)

api := handler.NewAPI(authSvc, productSvc, batchSvc, boardAgg,
    materialSvc, columnSchemeSvc, attachmentSvc,
    testParamSvc, testRecordSvc, dictSvc) // 末尾 append
```

---

### `internal/db/seed.go` (MODIFY — append 3 seed sections)

**Append in `SeedBusinessIfEmpty` tx block** (lines 169-206):
```go
// internal/db/seed.go (MODIFY): append inside SeedBusinessIfEmpty tx
// ... existing seed calls ...
// Phase 3 append:
if err := seedTestParamsInto(tx, &stats); err != nil { return err }
if err := seedDictTestCategoriesInto(tx, &stats); err != nil { return err }
if err := seedTestRecordsInto(tx, &stats); err != nil { return err } // 含 NG item
return nil
```

**Append `permDescriptions` entries** (lines 45-71):
```go
// append to permDescriptions map
model.PermTestParamRead:      "查看检验项",
model.PermTestParamWrite:     "维护检验项",
model.PermTestRecordRead:     "查看检验记录",
model.PermTestRecordCreate:   "新建检验记录",
model.PermTestRecordUpdate:   "修改检验记录",
model.PermTestRecordSubmit:   "提交检验记录",
```

**seedTestParamsInto — 6 全局 + 3×3-5 产品级** (D-23):
```go
// internal/db/seed.go (MODIFY): append seedTestParamsInto
func seedTestParamsInto(tx *gorm.DB, stats *SeedStats) error {
    seedParams := []struct {
        code, name, paramType, unit, category string
        productCode                           string // "" = 全局
        usl, lsl                              *float64
    }{
        // 6 大类各 1-2 项全局项
        {"VOLT-001", "电压", "number", "V", "电气", "", ptr(5.3), ptr(3.0)},
        {"AMP-002", "电流", "number", "A", "电气", "", ptr(1.0), ptr(0.0)},
        {"TEMP-003", "工作温度", "number", "℃", "环境", "", ptr(70.0), ptr(-10.0)},
        {"SIZE-LEN-001", "长度", "number", "mm", "尺寸", "", ptr(100.0), ptr(90.0)},
        {"PERF-MTBF-001", "MTBF", "number", "h", "可靠性", "", ptr(50000.0), nil},
        {"DESC-004", "外观描述", "text", "", "外观", "", nil, nil},
        {"COL-005", "LED 颜色", "enum", "", "外观", "", nil, nil}, // options: "红|绿|蓝"
        {"HUM-006", "湿度", "number", "%RH", "环境", "", ptr(95.0), ptr(10.0)},
        {"VIB-007", "振动频率", "number", "Hz", "环境", "", ptr(100.0), ptr(0.0)},
        {"POW-008", "功率", "number", "W", "性能", "", ptr(10.0), ptr(0.5)},
        // 产品级（每个产品 3-5 项，示例 PRJ001）
        {"PCB-001", "PCB 厚度", "number", "mm", "尺寸", "PRJ001", ptr(1.2), ptr(0.8)},
        {"WELD-002", "元件焊接温度", "number", "℃", "性能", "PRJ001", ptr(280.0), ptr(220.0)},
        // ... 共 3 产品 × 3-5 项 = 9-15 项产品级
    }
    for _, sp := range seedParams {
        var existing model.TestParam
        err := tx.Where("code = ?", sp.code).First(&existing).Error
        switch {
        case err == nil: stats.Skipped++; continue
        case err != gorm.ErrRecordNotFound: return fmt.Errorf("lookup test param %s: %w", sp.code, err)
        }
        var productID *uint
        if sp.productCode != "" {
            var p model.Product
            if err := tx.Where("code = ?", sp.productCode).First(&p).Error; err != nil {
                return fmt.Errorf("lookup product %s: %w", sp.productCode, err)
            }
            productID = &p.ID
        }
        options := ""
        if sp.paramType == "enum" { options = `["红","绿","蓝"]` }
        tp := model.TestParam{
            ProductID: productID, Code: sp.code, Name: sp.name,
            ParamType: model.ParamType(sp.paramType), Unit: sp.unit,
            USL: sp.usl, LSL: sp.lsl, Options: options,
            Required: true, SortOrder: 10,
        }
        if err := tx.Create(&tp).Error; err != nil { return fmt.Errorf("create test param %s: %w", sp.code, err) }
        stats.Inserted++
    }
    return nil
}

func ptr(v float64) *float64 { return &v }
```

**seedDictTestCategoriesInto — 6 大类 + 10 子类** (D-24):
```go
func seedDictTestCategoriesInto(tx *gorm.DB, stats *SeedStats) error {
    cats := []struct {
        code, name, parent string
        sortOrder          int
    }{
        // 6 大类（parent="")
        {"SIZE", "尺寸", "", 10},
        {"PERF", "性能", "", 20},
        {"APPEARANCE", "外观", "", 30},
        {"ELECTRICAL", "电气", "", 40},
        {"ENV", "环境", "", 50},
        {"RELIABILITY", "可靠性", "", 60},
        // 10 子类
        {"SIZE-LEN", "长度", "SIZE", 11},
        {"SIZE-DIA", "直径", "SIZE", 12},
        {"SIZE-THK", "厚度", "SIZE", 13},
        {"APPEARANCE-SCRATCH", "划伤", "APPEARANCE", 31},
        {"APPEARANCE-COLOR", "色差", "APPEARANCE", 32},
        {"APPEARANCE-FOREIGN", "异物", "APPEARANCE", 33},
        {"ELECTRICAL-VOLT", "电压", "ELECTRICAL", 41},
        {"ELECTRICAL-CURR", "电流", "ELECTRICAL", 42},
        {"ENV-TEMP", "温度", "ENV", 51},
        {"RELIABILITY-MTBF", "MTBF", "RELIABILITY", 61},
    }
    for _, c := range cats {
        var existing model.DictTestCategory
        err := tx.Where("code = ?", c.code).First(&existing).Error
        switch {
        case err == nil: stats.Skipped++; continue
        case err != gorm.ErrRecordNotFound: return fmt.Errorf("lookup dict test cat %s: %w", c.code, err)
        }
        dc := model.DictTestCategory{
            Code: c.code, Name: c.name, ParentCode: c.parent,
            SortOrder: c.sortOrder, Enabled: true,
        }
        if err := tx.Create(&dc).Error; err != nil { return fmt.Errorf("create dict test cat %s: %w", c.code, err) }
        stats.Inserted++
    }
    return nil
}
```

**seedTestRecordsInto — 含 1 项 NG item** (D-23):
```go
func seedTestRecordsInto(tx *gorm.DB, stats *SeedStats) error {
    // 找主演示 task (PRJ001-EVT-01 批次下 tester1 名下的工单)
    var task model.TestTask
    if err := tx.Where("title = ?", "测温-3").First(&task).Error; err != nil {
        if err == gorm.ErrRecordNotFound { return nil } // 无演示 task 跳过
        return fmt.Errorf("lookup demo task: %w", err)
    }
    // 找电压 param（VOLT-001，全局项）
    var voltParam model.TestParam
    if err := tx.Where("code = ?", "VOLT-001").First(&voltParam).Error; err != nil {
        return fmt.Errorf("lookup VOLT-001: %w", err)
    }
    // 找 tester1
    var tester model.User
    if err := tx.Where("username = ?", "tester1").First(&tester).Error; err != nil {
        return fmt.Errorf("lookup tester1: %w", err)
    }

    now := time.Now()
    record := model.TestRecord{
        TaskID: task.ID, BatchID: task.BatchID, SampleNo: "03",
        Result: model.JudgementNG, // 已预填 NG 触发「生成 NCR」按钮
        Remark: "演示用 NG 记录（电压超规格上限）",
        TestedByID: &tester.ID, TestedAt: now,
    }
    if err := tx.Create(&record).Error; err != nil { return err }

    // NG item: 电压实测 5.5 / USL 5.3 → NG
    value := 5.5
    ngItem := model.TestRecordItem{
        RecordID: record.ID, ParamID: voltParam.ID,
        ValueNum: &value, Judgement: model.JudgementNG,
        DefectCode: "ELECTRICAL-VOLT", DefectNote: "实测 5.5V 超 USL 5.3V",
        SnapshotUSL: voltParam.USL, SnapshotLSL: voltParam.LSL,
    }
    if err := tx.Create(&ngItem).Error; err != nil { return err }
    return nil
}
```

---

### `web/src/views/TestRecordFormView.vue` (view, 动态 `:prop` 表单 — INSP-05 核心)

**Analog:** **NO DIRECT ANALOG** — novel `el-form :prop="items.${index}.x"` + UID + 实时染色 + 单事务提交

**Skeleton — 动态 prop + stable UID** (per PITFALLS §8 + RESEARCH §Pattern 4):
```vue
<!-- web/src/views/TestRecordFormView.vue -->
<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { submitTestRecord, type SubmitTestRecordPayload, type ItemInput } from '@/api/testrecord'
import { listTestParams, type TestParam } from '@/api/testparam'
import { useAttachmentStore } from '@/stores/attachment'
import AttachmentUploader from '@/components/attachment/AttachmentUploader.vue'
import DefectCodeDialog from '@/views/test/DefectCodeDialog.vue'

const route = useRoute()
const router = useRouter()
const attachmentStore = useAttachmentStore()
const formRef = ref()
const submitting = ref(false)

const taskId = computed(() => Number(route.params.task_id))
const batchId = computed(() => Number(route.params.batch_id))
const productId = ref<number>(0)

const form = ref({
  sample_no: '',
  remark: '',
  items: [] as ItemInput[],
})

const testParams = ref<TestParam[]>([])

async function loadTestParams() {
  const env = await listTestParams({ product_id: productId.value, scope: 'merged' })
  testParams.value = env.data.items
}

function genUid(): string {
  return `row-${Math.random().toString(36).slice(2, 10)}-${Date.now()}`
}

function addItem() {
  form.value.items.push({
    uid: genUid(), // 稳定 key（不是 index）
    param_id: 0, value_num: undefined, value_text: '',
    manual_judgement: undefined, judgement: 'TBD',
    defect_code: '', defect_note: '',
  })
}

function removeItem(index: number) {
  form.value.items.splice(index, 1)
}

function getParamType(paramID: number): string {
  const p = testParams.value.find((tp) => tp.id === paramID)
  return p?.param_type || 'number'
}

function getParam(paramID: number): TestParam | undefined {
  return testParams.value.find((tp) => tp.id === paramID)
}

// 实时判定（D-05 闭区间 / D-06 人工 / D-07 required+NaN）
function rejudgeRow(row: ItemInput) {
  const p = getParam(row.param_id)
  if (!p) return
  // 复用 service 层 JudgeItem 的 JS 版（前后端共享语义）
  const empty = (row.value_num === undefined || row.value_num === null) && !row.value_text
  if (p.required && empty) { row.judgement = 'TBD'; return }
  if (row.manual_judgement) { row.judgement = row.manual_judgement; return }
  if (p.param_type === 'number') {
    if (empty || row.value_num === undefined) { row.judgement = 'TBD'; return }
    if (!Number.isFinite(row.value_num)) { row.judgement = 'TBD'; return }
    if (p.usl !== undefined && row.value_num > p.usl) { row.judgement = 'NG'; return }
    if (p.lsl !== undefined && row.value_num < p.lsl) { row.judgement = 'NG'; return }
    row.judgement = 'OK'; return
  }
  row.judgement = 'TBD'
}

// 切换 param_type 时清空对方字段（Claude's Discretion）
function onParamChange(row: ItemInput) {
  const p = getParam(row.param_id)
  if (!p) return
  if (p.param_type === 'number') { row.value_text = '' }
  else { row.value_num = undefined }
  rejudgeRow(row)
}

// watch NG 转换 → 弹 DefectCode dialog
watch(() => form.value.items.map((it) => it.judgement), (newJ, oldJ) => {
  if (newJ.length !== oldJ?.length) return
  for (let i = 0; i < newJ.length; i++) {
    if (newJ[i] === 'NG' && oldJ[i] !== 'NG' && !form.value.items[i].defect_code) {
      openDefectDialog(i)
    }
  }
})

const defectDialogVisible = ref(false)
const defectRowIndex = ref(-1)
function openDefectDialog(index: number) {
  defectRowIndex.value = index
  defectDialogVisible.value = true
}
function onDefectCodeSelected(code: string, note: string) {
  if (defectRowIndex.value >= 0) {
    form.value.items[defectRowIndex.value].defect_code = code
    form.value.items[defectRowIndex.value].defect_note = note
  }
  defectDialogVisible.value = false
}

async function onSubmit() {
  if (!formRef.value) return
  await new Promise<boolean>((resolve) => {
    formRef.value.validate((valid: boolean) => resolve(valid))
  }).then(async (valid) => {
    if (!valid) { ElMessage.warning('请检查表单中标红的行'); return }
    submitting.value = true
    try {
      const payload: SubmitTestRecordPayload = {
        sample_no: form.value.sample_no,
        remark: form.value.remark,
        items: form.value.items.map((it) => ({
          param_id: it.param_id, value_num: it.value_num, value_text: it.value_text,
          manual_judgement: it.manual_judgement, defect_code: it.defect_code, defect_note: it.defect_note,
        })),
        attachment_ids: attachmentStore.done.map((q) => q.attachmentId!).filter(Boolean),
      }
      const env = await submitTestRecord(taskId.value, payload)
      ElMessage.success(`检验记录 ${env.data.id} 已保存并锁定`)
      router.push(`/test-records/${env.data.id}`)
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : '保存失败'
      ElMessage.error(`保存失败：${msg}；附件已保留为临时态，请重试或联系管理员`)
    } finally {
      submitting.value = false
    }
  })
}

const rules = {
  sample_no: [{ required: true, message: '必填：样品编号 不能为空', trigger: 'blur' }],
  'items': [{ type: 'array', required: true, min: 1, message: '请至少添加一条检验项', trigger: 'change' }],
}

function judgeTagType(j: string): string {
  if (j === 'OK') return 'success'
  if (j === 'NG') return 'danger'
  if (j === 'NA') return 'info'
  return 'info' // TBD
}
</script>

<template>
  <div class="test-record-form-view" v-loading="submitting">
    <h2>新建检验记录</h2>

    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px">
      <el-card title="基本信息">
        <el-form-item label="样品编号" prop="sample_no" required>
          <el-input v-model="form.sample_no" placeholder="如 03" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-card>

      <el-card title="检验项" style="margin-top: 16px">
        <div v-for="(row, index) in form.items" :key="row.uid" class="item-row"
             :class="{ 'item-row--ng': row.judgement === 'NG', 'item-row--ok': row.judgement === 'OK' }">
          <el-form-item :prop="`items.${index}.param_id`" :rules="[{ required: true, message: '必填：检验项 不能为空', trigger: 'change' }]">
            <el-select v-model="row.param_id" filterable @change="onParamChange(row)">
              <el-option v-for="p in testParams" :key="p.id" :label="`${p.code} ${p.name}`" :value="p.id" />
            </el-select>
          </el-form-item>

          <el-form-item :prop="`items.${index}.value_num`">
            <el-input-number v-if="getParamType(row.param_id) === 'number'"
              v-model="row.value_num" :step="0.01" :precision="2" @change="rejudgeRow(row)" />
            <el-select v-else-if="getParamType(row.param_id) === 'enum'" v-model="row.value_text" @change="rejudgeRow(row)">
              <el-option v-for="o in JSON.parse(getParam(row.param_id)?.options || '[]')" :key="o" :label="o" :value="o" />
            </el-select>
            <el-input v-else v-model="row.value_text" @change="rejudgeRow(row)" />
          </el-form-item>

          <span class="spec-hint">
            规格范围：[{{ getParam(row.param_id)?.lsl ?? '—' }}, {{ getParam(row.param_id)?.usl ?? '—' }}]
          </span>

          <el-tag :type="judgeTagType(row.judgement)" class="judge-tag">{{ row.judgement || 'TBD' }}</el-tag>

          <el-button v-if="getParamType(row.param_id) !== 'number' && row.value_text"
                     type="primary" size="small" plain @click="row.manual_judgement = 'OK'">人工：OK</el-button>
          <el-button v-if="getParamType(row.param_id) !== 'number' && row.value_text"
                     type="danger" size="small" plain @click="row.manual_judgement = 'NG'">人工：NG</el-button>
          <el-button v-if="getParamType(row.param_id) !== 'number' && row.value_text"
                     type="info" size="small" plain @click="row.manual_judgement = 'NA'">人工：NA</el-button>

          <el-button v-if="row.judgement === 'NG'" type="danger" size="small" plain @click="openDefectDialog(index)">
            不良分类{{ row.defect_code ? '：' + row.defect_code : '' }}
          </el-button>

          <el-button text @click="removeItem(index)">×</el-button>
        </div>

        <el-button @click="addItem">+ 添加检验项</el-button>
      </el-card>

      <el-card title="关联附件" style="margin-top: 16px">
        <AttachmentUploader biz-type="test_record" />
      </el-card>
    </el-form>

    <div class="form-footer">
      <el-button @click="router.back()">放弃编辑</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">保存检验记录</el-button>
    </div>

    <DefectCodeDialog
      :visible="defectDialogVisible"
      :row="form.items[defectRowIndex] || null"
      @update:visible="defectDialogVisible = $event"
      @selected="onDefectCodeSelected"
    />
  </div>
</template>

<style scoped>
.test-record-form-view { max-width: 1100px; }
.item-row {
  display: grid;
  grid-template-columns: 220px 200px 200px 100px 1fr auto auto;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--hairline);
  min-height: 48px;
}
.item-row--ng {
  border-left: 3px solid var(--ansi-red-300);
  background: var(--ansi-red-300);
}
.item-row--ok {
  background: rgba(197, 216, 198, 0.2);
}
.judge-tag { font-weight: 600; }
.spec-hint { font-size: 12px; color: var(--ansi-grey-700); }
.form-footer {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
```

**Why this matters (PITFALLS §8 + §10):**
- `:prop="`items.${index}.param_id`"` + stable `:key="row.uid"` —— 增删行后 `formRef.validate()` 仍能找到正确行
- `el-form-item` 嵌套在 `<el-form>` 内（非 `<el-table>` 行内）—— `validate()` 走通
- 复用 Phase 4 已建 `AttachmentUploader` + `attachmentStore.confirmBatch` —— 上传 lifecycle 与主表单提交解耦（先上传 → 后端返 temp ID → 主表单提交时带 `attachment_ids[]`）

---

### `web/src/views/TestRecordDetailView.vue` (view, detail + NCR handoff)

**Analog:** `web/src/views/MaterialDetailView.vue` (tab structure + supplier_count badge pattern)

**Skeleton — read-only items table + NG 行「生成 NCR」按钮**:
```vue
<!-- web/src/views/TestRecordDetailView.vue -->
<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getTestRecord, type TestRecordDetail, buildNcrHandoffURL } from '@/api/testrecord'
import { listBizAttachments, type Attachment } from '@/api/attachment'
import NgNcrHandoffButton from '@/components/test/NgNcrHandoffButton.vue'
import AttachmentPreviewer from '@/views/attachment/AttachmentPreviewer.vue'

const route = useRoute()
const recordId = computed(() => Number(route.params.id))

const data = ref<TestRecordDetail | null>(null)
const attachments = ref<Attachment[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const env = await getTestRecord(recordId.value)
    data.value = env.data
    const attEnv = await listBizAttachments('test_record', recordId.value)
    attachments.value = attEnv.data.items
  } finally { loading.value = false }
}

onMounted(load)

const isLocked = computed(() => data.value?.locked_at != null)
</script>

<template>
  <div v-loading="loading">
    <div class="detail-header">
      <div>
        <h2>REC-{{ data?.id }} · 样品 {{ data?.sample_no }}</h2>
        <el-tag v-if="data?.result === 'OK'" type="success">OK</el-tag>
        <el-tag v-else-if="data?.result === 'NG'" type="danger" effect="dark">NG</el-tag>
        <el-tag v-else type="info">TBD</el-tag>
        <span class="meta">工单 #{{ data?.task_id }} · 批次 #{{ data?.batch_id }} · 检验员 #{{ data?.tested_by_id }}</span>
      </div>
      <el-button @click="$router.back()">← 返回检验列表</el-button>
    </div>

    <el-table :data="data?.items || []" class="items-table">
      <el-table-column prop="param_code" label="检验项" width="120" />
      <el-table-column prop="param_name" label="名称" width="120" />
      <el-table-column prop="value_num" label="实测值" width="100" />
      <el-table-column prop="unit" label="单位" width="60" />
      <el-table-column label="规格范围" width="140">
        <template #default="{ row }">[{{ row.snapshot_lsl ?? '—' }}, {{ row.snapshot_usl ?? '—' }}]</template>
      </el-table-column>
      <el-table-column prop="judgement" label="判定" width="80">
        <template #default="{ row }">
          <el-tag :type="row.judgement === 'OK' ? 'success' : row.judgement === 'NG' ? 'danger' : 'info'">
            {{ row.judgement }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="defect_code" label="不良分类" width="120" />
      <el-table-column label="操作" width="120">
        <template #default="{ row }">
          <NgNcrHandoffButton v-if="row.judgement === 'NG'" :item-id="row.id" />
        </template>
      </el-table-column>
    </el-table>

    <el-collapse v-if="attachments.length" style="margin-top: 16px">
      <el-collapse-item title="关联附件" name="attachments">
        <div v-for="att in attachments" :key="att.id" class="att-chip">
          <el-tag>{{ att.file_name }}</el-tag>
        </div>
        <AttachmentPreviewer :attachments="attachments" />
      </el-collapse-item>
    </el-collapse>

    <div v-if="isLocked" class="locked-indicator">
      <el-icon><Lock /></el-icon>
      <span>检验记录已锁定（提交于 {{ data?.locked_at }}）</span>
    </div>
  </div>
</template>

<style scoped>
.detail-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.meta { font-size: 12px; color: var(--ansi-grey-500); margin-left: 12px; }
.locked-indicator {
  margin-top: 16px; padding: 8px 12px;
  background: var(--ansi-grey-100); border-radius: 2px;
  font-size: 12px; color: var(--ansi-grey-700);
  display: flex; align-items: center; gap: 8px;
}
.att-chip { display: inline-block; margin-right: 8px; }
</style>
```

---

### `web/src/components/test/NgNcrHandoffButton.vue` (component, Popover + router.push)

**Analog:** **NO DIRECT ANALOG** — novel 11 字段 handoff button

**Skeleton** (per UI-SPEC §5.8):
```vue
<!-- web/src/components/test/NgNcrHandoffButton.vue -->
<script setup lang="ts">
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { WarningFilled } from '@element-plus/icons-vue'
import { buildNcrHandoffURL } from '@/api/testrecord'

const props = defineProps<{ itemId: number }>()
const router = useRouter()

async function onClick() {
  try {
    const env = await buildNcrHandoffURL(props.itemId)
    router.push({ name: 'ncr-new', query: env.data })
    ElMessage.success('已跳转到 NCR 创建页')
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : '未知错误'
    ElMessage.error(`跳转 URL 生成失败：${msg}`)
  }
}
</script>

<template>
  <el-popover placement="left" :width="280" trigger="hover">
    <template #reference>
      <el-button type="warning" plain size="small" :icon="WarningFilled" @click="onClick">
        生成 NCR
      </el-button>
    </template>
    <div class="handoff-hint">
      <p style="font-weight: 600; color: var(--ansi-grey-900); margin-bottom: 4px">跳转至 NCR 创建页</p>
      <p style="font-size: 12px; color: var(--ansi-grey-700); margin-bottom: 4px">
        将携带 <b>11 字段</b>上下文跳转至 NCR 创建页
      </p>
      <p style="font-family: 'IBM Plex Mono', monospace; font-size: 11px; color: var(--ansi-grey-500); margin: 0">
        product_id / batch_id / task_id<br />
        record_id / item_id / param_id<br />
        defect_code / measured_value / lsl / usl / sample_no
      </p>
    </div>
  </el-popover>
</template>

<style scoped>
.handoff-hint { max-width: 280px; }
</style>
```

---

### `web/src/stores/testRecord.ts` (store, Pinia)

**Analog:** `web/src/stores/attachment.ts` (upload IDs + loading 模式)

**Skeleton**:
```ts
// web/src/stores/testRecord.ts
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as api from '@/api/testrecord'

export interface ItemInput {
  uid: string
  param_id: number
  value_num?: number
  value_text: string
  manual_judgement?: 'OK' | 'NG' | 'NA'
  judgement: 'OK' | 'NG' | 'NA' | 'TBD'
  defect_code: string
  defect_note: string
}

export const useTestRecordStore = defineStore('testRecord', () => {
  const current = ref<api.TestRecord | null>(null)
  const items = ref<ItemInput[]>([])
  const dirty = ref(false)
  const uploadIds = ref<number[]>([])
  const submitting = ref(false)

  function addItem() {
    items.value.push({
      uid: `row-${Math.random().toString(36).slice(2)}`,
      param_id: 0, value_text: '', judgement: 'TBD', defect_code: '', defect_note: '',
    })
    dirty.value = true
  }
  function removeItem(index: number) {
    items.value.splice(index, 1)
    dirty.value = true
  }
  function setDirty(b: boolean) { dirty.value = b }

  return { current, items, dirty, uploadIds, submitting, addItem, removeItem, setDirty }
})
```

---

### `web/src/api/testparam.ts` (api, typed wrappers)

**Analog:** `web/src/api/material.ts` (5 endpoints, lines 1-75)

**Skeleton**:
```ts
// web/src/api/testparam.ts
import http, { type ApiEnvelope } from './http'

export type ParamType = 'number' | 'text' | 'enum' | 'bool'

export interface TestParam {
  id: number
  product_id: number | null
  code: string
  name: string
  param_type: ParamType
  unit: string
  usl?: number
  lsl?: number
  options?: string
  required: boolean
  sort_order: number
  scope_badge: '全局' | '产品级'
  created_at: string
  updated_at: string
}

export interface ListTestParamsParams { product_id?: number; scope?: 'global' | 'product' | '' }

export function listTestParams(params?: ListTestParamsParams): Promise<ApiEnvelope<{ items: TestParam[]; total: number }>> {
  return http.get('/test-params', { params }).then((r) => r.data)
}
export function getTestParam(id: number): Promise<ApiEnvelope<TestParam>> {
  return http.get(`/test-params/${id}`).then((r) => r.data)
}
export interface CreateTestParamPayload {
  product_id?: number | null
  code: string
  name: string
  param_type: ParamType
  unit: string
  usl?: number; lsl?: number
  options?: string
  required: boolean
  sort_order: number
}
export function createTestParam(payload: CreateTestParamPayload): Promise<ApiEnvelope<TestParam>> {
  return http.post('/test-params', payload).then((r) => r.data)
}
export function updateTestParam(id: number, payload: Partial<CreateTestParamPayload>): Promise<ApiEnvelope<TestParam>> {
  return http.put(`/test-params/${id}`, payload).then((r) => r.data)
}
export function deleteTestParam(id: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/test-params/${id}`).then((r) => r.data)
}
```

---

### `web/src/api/testrecord.ts` (api, typed wrappers + 11 字段类型)

**Analog:** `web/src/api/board.ts` (4 endpoints + types)

**Skeleton**:
```ts
// web/src/api/testrecord.ts
import http, { type ApiEnvelope } from './http'

export type Judgement = 'OK' | 'NG' | 'NA' | 'TBD'

export interface TestRecordItem {
  id: number
  record_id: number
  param_id: number
  param_code?: string
  param_name?: string
  value_num?: number
  value_text?: string
  judgement: Judgement
  defect_code?: string
  defect_note?: string
  snapshot_usl?: number
  snapshot_lsl?: number
}

export interface TestRecord {
  id: number
  task_id: number
  batch_id: number
  sample_no: string
  result: Judgement
  remark?: string
  tested_by_id?: number
  tested_at: string
  locked_at?: string
  items?: TestRecordItem[]
}

export interface SubmitItemInput {
  param_id: number
  value_num?: number
  value_text?: string
  manual_judgement?: Judgement
  defect_code?: string
  defect_note?: string
}

export interface SubmitTestRecordPayload {
  sample_no: string
  remark?: string
  items: SubmitItemInput[]
  attachment_ids: number[]
}

export function submitTestRecord(taskId: number, payload: SubmitTestRecordPayload): Promise<ApiEnvelope<TestRecord>> {
  return http.post(`/tasks/${taskId}/test-records`, payload).then((r) => r.data)
}

export function listTestRecordsByTask(taskId: number, params?: { page?: number; page_size?: number }): Promise<ApiEnvelope<{ items: TestRecord[]; total: number }>> {
  return http.get(`/tasks/${taskId}/test-records`, { params }).then((r) => r.data)
}

export function listTestRecordsByBatch(batchId: number, params?: { page?: number; page_size?: number }): Promise<ApiEnvelope<{ items: TestRecord[]; total: number }>> {
  return http.get(`/batches/${batchId}/test-records`, { params }).then((r) => r.data)
}

export function getTestRecord(id: number): Promise<ApiEnvelope<TestRecord>> {
  return http.get(`/test-records/${id}`).then((r) => r.data)
}

// BuildNcrHandoffURL — 11 字段 query map（INSP-07 / D-14）
export function buildNcrHandoffURL(itemId: number): Promise<ApiEnvelope<Record<string, string>>> {
  return http.get(`/test-record-items/${itemId}/handoff`).then((r) => r.data)
}
```

---

### `web/src/api/dict.ts` (MODIFY — append test_categories endpoints)

**Append after existing defect_categories endpoints**:
```ts
// web/src/api/dict.ts (MODIFY): append
export interface DictTestCategory {
  id: number
  code: string
  name: string
  parent_code: string
  sort_order: number
  enabled: boolean
}

export function listDictTestCategories(params?: { parent_code?: string }): Promise<ApiEnvelope<{ items: DictTestCategory[]; total: number }>> {
  return http.get('/dict/test-categories', { params }).then((r) => r.data)
}
export function createDictTestCategory(payload: Partial<DictTestCategory>): Promise<ApiEnvelope<DictTestCategory>> {
  return http.post('/dict/test-categories', payload).then((r) => r.data)
}
export function updateDictTestCategory(id: number, payload: Partial<DictTestCategory>): Promise<ApiEnvelope<DictTestCategory>> {
  return http.put(`/dict/test-categories/${id}`, payload).then((r) => r.data)
}
export function deleteDictTestCategory(id: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/dict/test-categories/${id}`).then((r) => r.data)
}
```

---

### `web/src/views/BatchDetailView.vue` (MODIFY — replace 检验 tab)

**Replace el-empty placeholder** (line 115):
```vue
<!-- web/src/views/BatchDetailView.vue (MODIFY): line 109-116 -->
<el-tab-pane name="inspection">
  <template #label>
    <el-badge :value="data.counts.records" :max="99" class="tab-badge" type="danger">
      检验
    </el-badge>
  </template>
  <TestRecordListView v-if="activeTab === 'inspection'" :batch-id="batchId" />
</el-tab-pane>
```

**Add script import** (lines 12-15):
```vue
import TestRecordListView from './TestRecordListView.vue'
```

---

### `web/src/views/LayoutView.vue` (MODIFY — append 检验分类管理 nav item)

**Append to menus array** (lines 9-15):
```ts
// web/src/views/LayoutView.vue (MODIFY)
const menus = [
  // ... existing 4 items
  { path: '/admin/dicts/test-categories', title: '检验分类管理', icon: 'Notebook', perm: 'testparam:write' },
]
```

---

### `web/src/router/index.ts` (MODIFY — append 5 routes)

**Append after existing routes** (lines 4-89):
```ts
// web/src/router/index.ts (MODIFY): append
const routes: RouteRecordRaw[] = [
  // ... existing 12 routes
  {
    path: 'batches/:batch_id/test-records',
    name: 'test-record-list',
    component: () => import('@/views/TestRecordListView.vue'),
    meta: { title: '检验记录', perm: 'testrecord:read' }
  },
  {
    path: 'batches/:batch_id/test-records/new',
    name: 'test-record-new-from-batch',
    component: () => import('@/views/TestRecordFormView.vue'),
    meta: { title: '新建检验记录', perm: 'testrecord:submit' }
  },
  {
    path: 'tasks/:task_id/test-records/new',
    name: 'test-record-new-from-task',
    component: () => import('@/views/TestRecordFormView.vue'),
    meta: { title: '新建检验记录', perm: 'testrecord:submit' }
  },
  {
    path: 'test-records/:id',
    name: 'test-record-detail',
    component: () => import('@/views/TestRecordDetailView.vue'),
    meta: { title: '检验记录详情', perm: 'testrecord:read' }
  },
  {
    path: 'products/:id',
    name: 'product-detail',
    component: () => import('@/views/ProductDetailView.vue'),
    meta: { title: '产品详情', perm: 'product:read' }
  },
  {
    path: 'admin/dicts/test-categories',
    name: 'dict-test-categories',
    component: () => import('@/views/dict/DictTestCategoryView.vue'),
    meta: { title: '检验分类管理', perm: 'testparam:write' }
  },
]
```

---

## Shared Patterns

### Authentication: JWT + Actor Ctx
**Source:** `internal/middleware/rbac.go` (lines 21-43) + `internal/service/actor/actor.go` (lines 21-94)
**Apply to:** All new handlers (`testparam.go` / `testrecord.go` / `dict.go`)

```go
// Each handler:
// 1. middleware.JWT(authSvc) at group level (router.go)
// 2. middleware.RequirePerm(model.PermXxxXxx) at endpoint level
// 3. a, _ := middleware.FromGin(c) in handler
// 4. service.Xxx(ctx, a, ...) — service validates perm + ownership
```

### Single-Tx Orchestration (INSP-06 — Pitfall 5)
**Source:** `internal/service/attachment/confirm.go` (lines 25-49, `ConfirmBatchTx`) + `internal/service/board/column.go` DeleteWithMigrate (lines 189-285)
**Apply to:** `internal/service/testrecord/submit.go` `SubmitRecordTx`

```go
// CRITICAL: 共享同一个 *gorm.DB tx handle
return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    // 1) INSERT test_records
    // 2) INSERT test_record_items (含 SnapshotUSL/LSL)
    // 3) record.Result = AggregateResult(items) ← 重算防 client 篡改
    // 4) record.LockedAt = &now()
    // 5) s.AttachmentSvc.ConfirmBatchTx(ctx, a, model.BizTypeTestRecord, record.ID, ids) ← 共享 tx
    return nil
})
```

### Aggregate Server-Side (INSP-04 / D-08 重算)
**Source:** `internal/service/material/graph.go` AggregateGraph (lines 50-138)
**Apply to:** `internal/service/testrecord/aggregate.go` + `submit.go` 内嵌重算

```go
// AggregateResult(items) — pure function, single source of truth
// Frontend 仅做实时染色 UX（不信任）；service 层在 tx 内重算覆盖 client 值
record.Result = AggregateResult(items)
```

### Error Handling: BusinessError + Sentinel (append-only)
**Source:** `internal/service/errors.go` (lines 41-65)
**Apply to:** All new services

```go
// Phase 3 append：
//   CodeRecordLocked            = 10050  // 检验记录已锁定
//   CodeTestParamCodeConflict   = 10051  // TestParam code 唯一冲突
//   CodeTestParamNotFound       = 10052
//   CodeTestRecordNotFound      = 10053

// usage:
if locked { return ErrRecordLocked }  // service.ErrRecordLocked (sentinel)
```

### Attachment Reuse (INSP-06 桥梁)
**Source:** `internal/service/attachment/confirm.go` (lines 25-49) + `web/src/stores/attachment.ts` + `web/src/components/attachment/AttachmentUploader.vue`
**Apply to:** `TestRecordFormView` 上传环节

```vue
<!-- Reuse without modification -->
<AttachmentUploader biz-type="test_record" />

<!-- Submit 时收集 attachmentId[] -->
const attachmentIds = computed(() =>
  attachmentStore.done.map((q) => q.attachmentId!).filter(Boolean)
)
```

### Frontend Envelope + Interceptors
**Source:** `web/src/api/http.ts` (lines 9-67)
**Apply to:** All new API modules

`ApiEnvelope<T>` + `PageData<T>` from `http.ts` — reuse directly. The 401 interceptor + non-0 code toast are already in place. **Phase 3 specific: 新增 10050-10053 业务码自动走 ElMessage.error 弹窗，无需特殊处理。**

### Frontend Pinia Setup Syntax
**Source:** `web/src/stores/auth.ts` (lines 7-56)
**Apply to:** `web/src/stores/testRecord.ts` + `web/src/stores/testParam.ts`

```ts
export const useXxxStore = defineStore('xxx', () => {
  const items = ref<Xxx[]>([])
  // ... functions
  return { items, /* ... */ }
})
```

### Frontend v-perm Directive
**Source:** `web/src/directives/v-perm.ts` (lines 10-17)
**Apply to:** All new buttons

```vue
<el-button v-perm="'testrecord:submit'">保存检验记录</el-button>
<el-button v-perm="'testparam:write'">+ 添加检验项</el-button>
```

### Frontend Router Meta Perm
**Source:** `web/src/router/index.ts` (lines 107-118, `beforeEach` guard)
**Apply to:** All new routes

```ts
{
  path: 'test-records/:id',
  name: 'test-record-detail',
  component: () => import('@/views/TestRecordDetailView.vue'),
  meta: { title: '检验记录详情', perm: 'testrecord:read' }
}
```

### Dynamic `:prop` Form Validation (INSP-05)
**Source:** Phase 4 04-03 MaterialFormView.vue + RESEARCH §Pattern 4
**Apply to:** `web/src/views/TestRecordFormView.vue` 动态 items 表单

```vue
<!-- CRITICAL PITFALLS §8: 必须用模板字面量 + 稳定 UID -->
<el-form-item :prop="`items.${index}.param_id`" :rules="[...]">
  <el-select v-model="row.param_id">...</el-select>
</el-form-item>
<!-- div :key="row.uid" (NOT :key="index") -->
```

---

## No Analog Found

These files have **no close analog in the codebase**; planner should use RESEARCH.md patterns + CONTEXT.md decisions + this PATTERNS.md's reference skeletons.

| File | Reason |
|---|---|
| `internal/service/testrecord/judge.go` | Novel `JudgeItem` 闭区间 + 人工判定 + required/NaN 兜底（制造业 OK/NG 逻辑） |
| `internal/service/testrecord/aggregate.go` | Novel `AggregateResult(items)` 重算 Result（防 client 篡改） |
| `internal/service/testrecord/ncr_handoff.go` | Novel 11 字段 URL handoff generator（D-14） |
| `web/src/views/TestRecordFormView.vue` | Novel 动态 `:prop="items.${index}.x"` + UID 模式（PITFALLS §8 硬约束） |
| `web/src/views/test/DefectCodeDialog.vue` | Novel 父类 → 子类级联 dropdown + close:false 阻塞 modal |
| `web/src/components/test/NgNcrHandoffButton.vue` | Novel ElPopover + 11 字段 handoff button |
| `internal/model/test.go` (MODIFY) | Phase 3 唯一 TestRecord 增量（LockedAt *time.Time）；verify glebarez/sqlite ADD COLUMN |

---

## Metadata

**Analog search scope:** `internal/model/*.go`, `internal/service/**/*.go`, `internal/handler/*.go`, `internal/db/*.go`, `cmd/server/*.go`, `internal/config/*.go`, `internal/middleware/*.go`, `web/src/{views,stores,api,router,directives,api,components}/**`, `web/src/styles/**`
**Files scanned:** ~50 files (Phase 1/2/4 全部已交付 + Phase 3 设计 spec)
**Pattern extraction date:** 2026-08-08
**Match quality:** 28/36 = exact or role-match; 7/36 = no analog (JudgeItem + Aggregate + NcrHandoff + DynamicForm + DefectCodeDialog + NgNcrHandoffButton + LockedAt schema delta); 1/36 partial (MaterialDetailView 4-tab → ProductDetailView)

**Parallel-safety verification:**
- Router.go: 3 new route groups append-only at end of v1 (after attachments); no overlap with Phase 2/4 routes
- api.go: 3 new fields append to API struct; main.go: 3 new service inits + 1 attachmentSvc injection
- migrate.go: `&model.DictTestCategory{}` append; test.go LockedAt column ADD COLUMN (glebarez/sqlite verified in Phase 4)
- rbac.go: 6 new perms append to AllPermCodes + RolePermissionMatrix
- seed.go: 3 new seed calls + 6 new perm descriptions + idempotent patterns
- errors.go: 4 new sentinels + 4 new codes append (no renumber)
- router/index.ts: 6 new routes append
- BatchDetailView.vue: replace 检验 tab placeholder → TestRecordListView mount
- LayoutView.vue: 1 new menu item append
- _tokens.css: Phase 3 EP overrides append-only

**Key planner hints:**
1. **INSP-06 单事务 (Pitfall 5 关键)**：`SubmitRecordTx` 必须用同一个 `db.Transaction` 编排 `record → items → aggregate → ConfirmBatchTx`；attachment service 通过 DI 注入 `testrecord.Service`，handler/main.go 装配。Phase 4 04-03 已验证此模式可复用
2. **D-08 重算防 client 篡改**：`AggregateResult(items)` 是 pure function，service 层在 tx 内**用权威 items 重算**写回 record.Result，**不信任 client 上传值**；前端仅做实时染色 UX
3. **D-12 LockedAt 列**：Phase 3 唯一 schema 增量（`test_records.locked_at *time.Time`）；glebarez/sqlite ADD COLUMN 已 Phase 4 验证；record.LockedAt 硬条件拦截所有 Update
4. **D-14 11 字段 handoff**：`BuildNcrHandoffURL(item)` 在 service 层集中生成 `map[string]string`，前端 `router.push({ name: 'ncr-new', query: env.data })` 一行触发；不要在前端模板拼字符串（避免大小写漂移）
5. **PITFALLS §8 动态 prop**：`TestRecordFormView` 必须用模板字面量 `:prop="`items.${index}.x`"` + stable `:key="row.uid"`（不是 index）
6. **PITFALLS §10 上传生命周期**：**复用 Phase 4 `AttachmentUploader` + `attachmentStore.confirmBatch()`**（D-11 锁定「先上传 → 后端返 temp → 主表单提交时带 attachment_ids[]」）；不要前端直调 `/attachments/confirm`
7. **NG→NCR 不预创建 draft**：D-16 锁定前端只走 Popover + router.push，Phase 5 NCR 创建页挂载时读 URL query（缺失即提示手动填写）
8. **不动 schema 的例外**：`test_records.locked_at` 是 Phase 3 唯一允许的 schema 增量（CONTEXT.md D-12 推荐 + glebarez/sqlite ADD COLUMN verified）；Phase 4 attachment 的 state/temp_until 是同模式的前例