---
phase: 03-test
reviewed: 2026-08-08T23:54:57Z
depth: standard
files_reviewed: 32
files_reviewed_list:
  - internal/model/dict.go
  - internal/model/test.go
  - internal/model/rbac.go
  - internal/service/testparam/crud.go
  - internal/service/testparam/list.go
  - internal/service/testparam/errors.go
  - internal/service/testparam/crud_test.go
  - internal/service/dict/test_category.go
  - internal/service/dict/errors.go
  - internal/service/dict/test_category_test.go
  - internal/service/testrecord/service.go
  - internal/service/testrecord/errors.go
  - internal/service/testrecord/judge.go
  - internal/service/testrecord/aggregate.go
  - internal/service/testrecord/submit.go
  - internal/service/testrecord/list.go
  - internal/service/testrecord/update.go
  - internal/service/testrecord/ncr_handoff.go
  - internal/service/testrecord/submit_test.go
  - internal/service/testrecord/judge_test.go
  - internal/service/testrecord/aggregate_test.go
  - internal/service/testrecord/list_test.go
  - internal/service/testrecord/update_test.go
  - internal/service/testrecord/ncr_handoff_test.go
  - internal/service/testrecord/helpers_test.go
  - internal/service/attachment/confirm.go
  - internal/service/attachment/confirm_test.go
  - internal/service/board/task.go
  - internal/service/errors.go
  - internal/handler/testrecord.go
  - internal/handler/testparam.go
  - internal/handler/dict.go
  - internal/handler/router.go
  - internal/handler/api.go
  - internal/handler/testrecord_handler_test.go
  - internal/handler/router_test.go
  - internal/db/migrate.go
  - internal/db/seed.go
  - cmd/server/main.go
  - web/src/api/testrecord.ts
  - web/src/api/testparam.ts
  - web/src/stores/testRecord.ts
  - web/src/views/TestRecordFormView.vue
  - web/src/views/TestRecordDetailView.vue
  - web/src/views/TestRecordListView.vue
  - web/src/components/test/DefectCodeDialog.vue
  - web/src/components/test/NgNcrHandoffButton.vue
  - web/src/views/dict/DictTestCategoryView.vue
  - web/src/views/BatchDetailView.vue
findings:
  critical: 0
  warning: 9
  info: 12
  total: 21
status: issues_found
---

# Phase 3: Code Review Report

**Reviewed:** 2026-08-08T23:54:57Z
**Depth:** standard
**Files Reviewed:** 32 source files (backend Go + frontend Vue/TS)
**Status:** issues_found

## Summary

Phase 3 implements the quality-closed-loop spine (inspection data entry → USL/LSL auto-judge → NG→NCR handoff). The **highest-stakes core logic is sound**: `JudgeItem`'s closed-interval numeric judgement (D-05/D-06/D-07), the single-GORM-transaction submit (D-09/D-10/D-11) with shared `ConfirmBatchTx` tx handle, the `LockedAt` hard lock (D-12), and the server-authoritative aggregation (D-08) are all correct and well-tested. RBAC gates on all 6 test-record endpoints correctly enforce viewer-can't-submit / tester-can't-admin-params. No SQL injection vectors (all queries parameterized).

However, the review surfaced **9 WARNING-level functional/robustness defects** concentrated in three areas: (1) frontend/backend contract mismatches that degrade the primary data-entry flow (wrong `product_id` passed to param loader; enum format mismatch; detail-view only loads global params), (2) an error-mapping gap that returns HTTP 500 for a client-error condition (task-not-found in submit path), and (3) data-integrity gaps in the Delete cascade, seed data, and dictionary orphan handling. None are security vulnerabilities or core-path data corruption; all should be fixed before shipping.

Additionally, **12 INFO-level quality issues** (dead code, unused permissions, comment miscounts, swallowed errors) should be cleaned up.

## Critical Issues

None. The core judgement/transaction/lock logic (the highest-stakes code per the review focus) is correct.

## Warnings

### WR-01: TestRecordFormView passes `batchId` as `product_id` to param loader

**File:** `web/src/views/TestRecordFormView.vue:81`
**Issue:** `loadParams()` calls `listTestParams({ product_id: batchId.value })`, but `batchId.value` is the **batch ID** from the route query, not a product ID. The backend `ListMerged` then filters `product_id IS NULL OR product_id = <batchId>`. This returns the wrong product's scoped params (if a product with that numeric ID happens to exist) or only globals (if not). Product-scoped inspection params (e.g. PRJ001's "PCB 厚度") will not appear in the form's param dropdown for the batch they belong to. This breaks the INSP-01 product-override feature in the primary data-entry view.
**Fix:** Either look up `batch.product_id` first (via `getBatchDetail`) and pass that, or extend the task-picker handoff to carry `product_id` in the route query alongside `task_id`/`batch_id`:
```typescript
async function loadParams() {
  // option A: derive product_id from batch detail
  const batchEnv = await getBatchDetail(batchId.value)
  const productId = batchEnv.data.batch.product_id
  const env = await listTestParams({ product_id: productId })
  paramOptions.value = env.data.items ?? []
}
```

### WR-02: `writeTestRecordError` missing `service.ErrNotFound` case — task-not-found returns HTTP 500

**File:** `internal/handler/testrecord.go:372-385`
**Issue:** `SubmitRecordTx` returns the generic `service.ErrNotFound` when the task ID doesn't exist (`submit.go:57`), but `writeTestRecordError` only handles `service.ErrTestRecordNotFound` (code 10053) for the 404 path — it has no case for the generic `service.ErrNotFound` (code 10004). A nonexistent `task_id` in `POST /tasks/:task_id/test-records` therefore falls through to the `default` branch and returns **HTTP 500 "internal error"** instead of 404. This is incorrect HTTP semantics for a client-error condition and can mask real server faults.
**Fix:** Add the missing case before `default`:
```go
case errors.Is(err, service.ErrNotFound):
    HTTPError(c, http.StatusNotFound, "资源不存在")
```

### WR-03: TestParam code uniqueness is racy (plain index + SELECT-then-INSERT)

**File:** `internal/service/testparam/crud.go:39-46` + `internal/model/test.go:32`
**Issue:** Per the 03-01 decision, `TestParam.Code` uses a **plain index** (`index:idx_test_param_code`), not a `uniqueIndex`, with uniqueness "enforced at service layer." But the service-layer check is a TOCTOU `SELECT ... First()` then `Create()` with no transaction or DB-level guard. Two concurrent `Create` calls with the same code both pass the check and both insert, producing **duplicate code rows in the DB**. `ListMerged` then silently de-duplicates by code (first wins), so the duplicate is invisible in lists but creates ambiguity in FK references and breaks the "globally unique code" invariant. (Contrast: `DictTestCategory.Code` correctly uses `uniqueIndex`, so the same race there is caught by the DB.)
**Fix:** Restore `uniqueIndex:idx_test_param_code` on `TestParam.Code` and translate the resulting duplicate-key error to `ErrTestParamCodeConflict` in `Create`, OR wrap the check-then-insert in a transaction with `SERIALIZABLE` isolation. The plain-index tradeoff was chosen for "test determinism" but determinism is not compromised by a DB unique constraint.

### WR-04: `board.Delete` nulls `verification_record_id` task-scoped — both over-nulls and under-nulls

**File:** `internal/service/board/task.go:432-442`
**Issue:** The Delete cascade nulls `Ncr.record_id` and `Ncr.verification_record_id` for `WHERE task_id = ?` **before** computing which records are actually being deleted. This creates two opposite defects:
- **Over-nulling (data loss):** An NCR on this task whose `verification_record_id` points to a record on a *different* task (allowed by the same-batch D6 FK rule) gets nulled even though that referenced record is not being deleted — a valid cross-task verification reference is silently erased.
- **Under-nulling (Delete failure):** An NCR on a *different* task whose `verification_record_id` (or `record_id`) points to a record on this task is NOT nulled (the `WHERE task_id = ?` doesn't match it). When step 2 then deletes those records, the `OnDelete:RESTRICT` FK fires and the whole Delete transaction rolls back — the task cannot be deleted.

`record_id` nulling is lower-risk (NCR.record_id almost always points to the same task's record via the handoff flow), but `verification_record_id` is genuinely cross-task-capable.
**Fix:** Pluck the to-be-deleted `recordIDs` first, then null by reference set, not by NCR task ownership:
```go
var recordIDs []uint
// pluck recordIDs for this task FIRST
if err := tx.Model(&model.TestRecord{}).Where("task_id = ?", taskID).Pluck("id", &recordIDs).Error; err != nil { ... }
// null ALL NCR references (any task) pointing at these records
if len(recordIDs) > 0 {
    tx.Model(&model.Ncr{}).Where("record_id IN ?", recordIDs).Update("record_id", nil)
    tx.Model(&model.Ncr{}).Where("verification_record_id IN ?", recordIDs).Update("verification_record_id", nil)
}
```

### WR-05: Seed creates a TestRecord with task_id/batch_id cross-batch mismatch

**File:** `internal/db/seed.go:1145-1152`
**Issue:** `seedTestRecordsInto` creates `otherRec` with `TaskID: demoTaskID` (a task in batch `PRJ001-INSP-01`) but `BatchID: otherBatch.ID` (batch `PRJ002-EVT-01`). This violates the very invariant `SubmitRecordTx` enforces at `submit.go:60-64` (`task.BatchID != in.BatchID` → validation error). The comment on line 1136 even says "无 task 关联 → NULL task_id" but the code sets a non-NULL cross-batch `task_id`. Effect: `ListByBatch(PRJ002-EVT-01)` returns a record whose task belongs to a different batch; the batch's inspection tab shows an inconsistent row.
**Fix:** Either set `TaskID: 0`/omit (matching the comment's stated intent), or create a dedicated task in `otherBatch` for this record, or remove the second seed record entirely if it adds no demo value:
```go
otherRec := model.TestRecord{
    TaskID:     0, // NULL — comment says "无 task 关联"
    BatchID:    otherBatch.ID,
    // ...
}
```

### WR-06: TestRecordDetailView only loads global params — product-scoped names render as `#id`

**File:** `web/src/views/TestRecordDetailView.vue:49`
**Issue:** `loadAll()` calls `listTestParams({})` (no `product_id`, no `scope`). Backend `ListMerged(productID=0, scope="")` hits the `productID == 0` branch → `WHERE product_id IS NULL` → **only global params returned**. If the record's items reference product-scoped params, `paramMap` won't contain them, and the detail table shows fallback `#<id>` instead of the param name/unit/spec. The detail view is the post-submit landing page, so this degrades the primary demo narrative for product-scoped inspection.
**Fix:** Pass the record's product context. The record's `batch_id` is known, but `product_id` is not on the DTO — either add `product_id` to the detail response, or load with a broad scope that includes product rows:
```typescript
// load ALL params (global + every product) for the detail lookup table
const env = await listTestParams({})         // current: globals only
// fix: add a scope="" + product_id=<record.product_id> once the DTO exposes it,
// or backend should embed param metadata in the items payload
```

### WR-07: Enum options format mismatch — seed stores JSON, frontend splits on `|`

**File:** `internal/db/seed.go:853` vs `web/src/views/TestRecordFormView.vue:160-166`
**Issue:** The seed writes enum options as a JSON array string: `` `["红","绿","蓝"]` ``. The frontend `enumOptions()` parses by splitting on `|`:
```typescript
return p.options.split('|').map((s) => s.trim()).filter(...)
```
For the seeded `COL-005` "LED 颜色" param, this yields one broken dropdown entry (`'["红","绿","蓝"]'`). The `CreateTestParamPayload` docstring (`testparam.ts:66`) says pipe-delimited is the intended format, so the *admin dialog* path is consistent with the frontend, but the **seed** uses the wrong format, breaking the seeded enum param in the form.
**Fix:** Make seed and admin-UI agree. Either change the seed to pipe-delimited (`"红|绿|蓝"`) to match the frontend parser, or change the frontend parser to handle JSON arrays (and update the admin dialog to write JSON). Aligning on pipe-delimited is the smaller change:
```go
// seed.go:853
{"COL-005", "LED 颜色", "enum", "", "外观", "", nil, nil, true, 70, "红|绿|蓝"},
```

### WR-08: `dict.Delete` orphans children silently — ListTree drops them

**File:** `internal/service/dict/test_category.go:111-128` + `ListTree:140-160`
**Issue:** `Delete` removes a category row with no check for children and no cascade (comment explicitly says "orphaning children keeps the dictionary intentional"). But `ListTree` builds the tree by iterating roots (`ParentCode == ""`) and looking up `buckets[r.Code]` for children. If a parent is deleted, its children's `ParentCode` now points to a non-existent code — they sit in `buckets` under a dead key, are never attached to any root, and are **silently invisible** in the UI despite remaining in the DB. This is inconsistent with the NCR module's `DeleteCause` orphan-protection pattern (Phase 5).
**Fix:** Either reject deletion when children exist (match the NCR cause pattern), or re-parent children to top-level on parent deletion:
```go
// option A: reject (safer, matches NCR pattern)
var childCount int64
tx.Model(&model.DictTestCategory{}).Where("parent_code = ?", dc.Code).Count(&childCount)
if childCount > 0 {
    return service.Validation(map[string]string{"code": "该分类下仍有子分类，请先删除子分类"})
}
```

### WR-09: No USL ≥ LSL validation — inverted bounds silently judge everything NG

**File:** `internal/service/testparam/crud.go:28-37` (Create), `:83-122` (Update)
**Issue:** `Create` validates that number-type params have *at least one* of USL/LSL, but never checks `USL >= LSL`. An admin data-entry mistake (USL=5, LSL=10) is accepted. `JudgeItem` then computes `lowerOK = v >= 10` and `upperOK = v <= 5` — impossible to satisfy both → **every value judges NG** with no error. This is the highest-stakes logic in the phase (wrong OK/NG → wrong NCR generation), and there is no guardrail against the most common spec-entry typo.
**Fix:** Add the bound-relationship check in both Create and Update:
```go
if in.ParamType == model.ParamTypeNumber && in.USL != nil && in.LSL != nil && *in.USL < *in.LSL {
    return nil, service.Validation(map[string]string{"usl": "USL 不能小于 LSL"})
}
```

## Info

### IN-01: NCR handoff "11 fields" miscount in comments and test names (code produces 12)

**File:** `internal/service/testrecord/ncr_handoff.go:5,27,64`, `internal/service/testrecord/ncr_handoff_test.go:5,25,41,76`, `internal/handler/testrecord.go:349,354`, `internal/handler/testrecord_handler_test.go:8,129,167`
**Issue:** Comments, swagger annotations, and test names repeatedly say "11 字段" / "HasAllElevenFields", but the actual map and the `expectedHandoffKeys`/`HANDOFF_FIELDS` slices all contain **12 keys** (`from` + 11 context fields). The frontend correctly documents "12 snake_case keys". The contract is intact; only the labels are wrong and misleading. Future readers will waste time reconciling the miscount.
**Fix:** Global s/11/12/ in the doc comments and test function names; the code is correct.

### IN-02: `var _ = actor.Actor{}` dead code

**File:** `internal/service/testrecord/update.go:50`, `internal/service/testrecord/ncr_handoff.go:94`
**Issue:** Both files end with `var _ = actor.Actor{}` and a comment "actor 引用避免 unused import 警告（actor 仅作参数类型签名使用）". But the `actor` package IS already used by the function signatures (`a actor.Actor` / `ctx, a actor.Actor`). The `var _` line is redundant dead code — Go considers the import used via the parameter type. Confusing for readers.
**Fix:** Delete both `var _ = actor.Actor{}` lines and their comments.

### IN-03: `dict.Create` redundant `if !in.Enabled { dc.Enabled = false }`

**File:** `internal/service/dict/test_category.go:71-74`
**Issue:** The struct literal already sets `Enabled: in.Enabled` on line 70. The subsequent `if !in.Enabled { dc.Enabled = false }` is a no-op (sets false to false). The shape suggests an unfinished "default to true when unspecified" intent that was never implemented — Go's zero-value default for `bool` is `false`, so an unspecified `Enabled` yields `false`, which is likely not the desired default for a new category.
**Fix:** Remove the redundant branch. If the intent is "default enabled", check `in.Enabled` explicitly or change `CreateInput.Enabled` semantics.

### IN-04: `HandleUpdateTestRecord` silently discards JSON bind error

**File:** `internal/handler/testrecord.go:334`
**Issue:** `_ = c.ShouldBindJSON(&req)` discards the bind error. A malformed body leaves `req` zero-valued (`Remark`/`SampleNo` both `nil`), so the service treats it as "no changes" and returns the unchanged record with HTTP 200. The client gets a success response for a malformed request instead of a validation error. Other handlers in the same file correctly return `FailWithData` on bind error.
**Fix:**
```go
if err := c.ShouldBindJSON(&req); err != nil {
    FailWithData(c, service.CodeValidation, "请求参数校验失败", gin.H{"error": err.Error()})
    return
}
```

### IN-05: `HandleSubmitTestRecord` swallows malformed `tested_at` parse error

**File:** `internal/handler/testrecord.go:197-201`
**Issue:** When `req.TestedAt` is provided but not valid RFC3339, `time.Parse` returns an error that is silently dropped (`if t, err := time.Parse(...); err == nil { in.TestedAt = t }`). The service then sees a zero `TestedAt` and substitutes `time.Now()`. A typo'd timestamp becomes "now" with no feedback to the client.
**Fix:** On parse error, return a validation failure; only fall back to `time.Now()` when `req.TestedAt == ""`.

### IN-06: `rejudgeRow` redundant ternary (both branches identical)

**File:** `web/src/views/TestRecordFormView.vue:120`
**Issue:** `row.judgement = p.required ? 'TBD' : 'TBD'` — both branches return `'TBD'`. Looks like an unfinished thought (perhaps the intent was `p.required ? 'TBD' : 'NA'` to distinguish "missing required value" from "optional skipped"). The behaviour is just `= 'TBD'`.
**Fix:** Collapse to `row.judgement = 'TBD'`, or implement the likely-intended split if required-vs-optional should differ.

### IN-07: `PermTestRecordCreate` is a dead permission — seeded but never enforced

**File:** `internal/model/rbac.go:40,88,154`, `internal/db/seed.go:75`
**Issue:** `PermTestRecordCreate = "testrecord:create"` is defined, listed in `AllPermCodes`, granted to `tester` in `RolePermissionMatrix`, and given a description in seed — but **no `middleware.RequirePerm(model.PermTestRecordCreate)` and no `a.HasPerm(model.PermTestRecordCreate)` check exists anywhere** in production code. The submit path uses `PermTestRecordSubmit` exclusively. A permission that exists in the RBAC matrix but is never checked is misleading (auditors would assume it gates something) and inflates the perm-count assertions.
**Fix:** Either remove `PermTestRecordCreate` from the codebase, or wire it into the submit path alongside `PermTestRecordSubmit` if "create" and "submit" are meant to be distinct operations.

### IN-08: `TestRecordDetailView.downloadAttachment` is dead code with incorrect comment

**File:** `web/src/views/TestRecordDetailView.vue:94-103`
**Issue:** `downloadAttachment` is never called from the template (the attachment section is a static stub). The comment says "axios 会带 Bearer" but the implementation creates a plain `<a>` element and clicks it — this is a browser navigation that does **not** include the axios `Authorization` header, so it would hit the JWT-guarded `/api/v1/attachments/:id` route and 401. Dead code + wrong comment.
**Fix:** Remove the function (the attachment section is a documented stub), or if revived, use an authenticated fetch (axios `get` with `responseType: 'blob'`) rather than anchor navigation.

### IN-09: `TestRecordDetailView` attachment counter always evaluates to 0

**File:** `web/src/views/TestRecordDetailView.vue:192`
**Issue:** `(record && (record as any).attachments?.length) || 0` — the `TestRecord` DTO has no `attachments` field (attachments live in `TestRecordDetailData.attachments`, which the store doesn't even expose as a ref). The counter always renders `0` regardless of how many attachments the record has.
**Fix:** Expose attachments from the store (`currentAttachments` ref, populated in `loadDetail`) and bind to its length.

### IN-10: `TestRecordDetailView.loadAll` contains an empty `for` loop (dead code)

**File:** `web/src/views/TestRecordDetailView.vue:44-48`
**Issue:** `const ps: TestParam[] = []; for (const id of ids) { /* comments only, no body */ } ... void ps` — the loop body is empty, `ps` is never populated, and `void ps` discards it. The real fetch is the subsequent `listTestParams({})`. This is leftover scaffolding.
**Fix:** Delete the empty loop, the `ps` declaration, and `void ps`.

### IN-11: `judge.go` declares `ErrParamInvalid` but never returns it

**File:** `internal/service/testrecord/judge.go:114-116`
**Issue:** The doc comment says "ErrParamInvalid is returned by JudgeItem when input validation fails," but `JudgeItem` actually returns `service.Validation(...)` errors (type `BusinessError`), never `ErrParamInvalid`. The variable is dead. Any caller doing `errors.Is(err, testrecord.ErrParamInvalid)` would never match.
**Fix:** Remove `ErrParamInvalid` and the `errors` import it required (if unused otherwise).

### IN-12: `BuildNcrHandoffURL` name is misleading (returns a map, not a URL)

**File:** `internal/service/testrecord/ncr_handoff.go:33`
**Issue:** The method is named `BuildNcrHandoffURL` and returns `(map[string]string, error)`. It does not build a URL — it builds the query-parameter map that the frontend consumes via `router.push({ query })`. The swagger annotation reinforces the misnaming ("生成 NCR 跳转 URL"). Cosmetic, but a reviewer/consumer expecting a string URL will be surprised.
**Fix:** Rename to `BuildNcrHandoffFields` or `BuildNcrHandoffQuery` for accuracy.

---

_Reviewed: 2026-08-08T23:54:57Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
