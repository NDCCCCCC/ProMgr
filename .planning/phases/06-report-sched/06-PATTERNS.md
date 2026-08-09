# Phase 6: Report/Sched - Pattern Map

**Mapped:** 2026-08-09
**Files analyzed:** 28 new files (4 services + 4 handlers + 5 stores + 4 API clients + 7 views + 6 components + vendored font binary; 4 modified shared files)
**Analogs found:** 25 / 28 with strong analogs; 3 N/A (PDF render, SSE handler, cron dispatcher — first-of-kind but RESEARCH.md specifies patterns)

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/service/report/template.go` (NEW) | service (CRUD + version chain) | request-response | `internal/service/material/service.go` (Create/Update pattern) | role-match |
| `internal/service/report/render.go` (NEW) | service (HTML preview) | transform (text/template) | **N/A — text/template rendering not in Phase 1-5** | N/A — use RESEARCH §Pattern 2 |
| `internal/service/report/pdf.go` (NEW) | service (PDF render) | file-I/O | **N/A — go-pdf/fpdf no precedent** | N/A — use RESEARCH §Pattern 3 |
| `internal/service/report/excel.go` (NEW) | service (Excel render) | file-I/O | **N/A — excelize/v2 no precedent** | N/A — use RESEARCH §Pattern 4 |
| `internal/service/report/instance.go` (NEW) | service (instance CRUD) | CRUD | `internal/service/ncr/service.go` (GetDetail pattern) | role-match |
| `internal/service/report/errors.go` (NEW) | sentinel registry | n/a | `internal/service/ncr/errors.go` (re-export pattern) | exact |
| `internal/service/schedule/dispatcher.go` (NEW) | service (cron loop) | batch scan | **N/A — first-of-kind in Phase 1-5** | N/A — use RESEARCH §Pattern 5 + `internal/model/schedule.go` contract |
| `internal/service/schedule/jobs.go` (NEW) | service (handler registry) | event-driven | `internal/service/attachment/gc.go` (RunGC signature) | role-match |
| `internal/service/schedule/jobs/attachment_gc.go` (NEW) | service (built-in job) | event-driven | `internal/service/attachment/gc.go` | exact (wraps `RunGC`) |
| `internal/service/schedule/jobs/overdue_task_reminder.go` (NEW) | service (built-in job) | batch query | **N/A — no TestTask-deadline query in Phase 1-5** | N/A — new query |
| `internal/service/schedule/jobs/auto_report.go` (NEW) | service (built-in job) | batch + cross-service | **N/A — first-of-kind** | N/A — cross-call to `report.GenerateForBatch` |
| `internal/service/schedule/instance.go` (NEW) | service (job+log reads) | CRUD | `internal/service/ncr/service.go` (List pattern) | role-match |
| `internal/service/schedule/errors.go` (NEW) | sentinel registry | n/a | `internal/service/ncr/errors.go` | exact |
| `internal/service/import/material.go` (NEW) | service (Excel streaming) | streaming | **N/A — no streaming precedent** | N/A — use RESEARCH §Pattern DATA-01 |
| `internal/service/import/hub.go` (NEW) | service (SSE pub/sub hub) | pub-sub | **N/A — no SSE in Phase 1-5** | N/A — use RESEARCH §Pattern 6 |
| `internal/service/import/failure_report.go` (NEW) | service (failure attachment) | file-I/O | `internal/service/attachment/upload.go` (Upload pattern) | role-match |
| `internal/service/import/errors.go` (NEW) | sentinel registry | n/a | `internal/service/ncr/errors.go` | exact |
| `internal/service/sync/config.go` (NEW) | service (CRUD) | CRUD | `internal/service/material/service.go` | role-match |
| `internal/service/sync/mock.go` (NEW) | service (mock execution) | transform (no real I/O) | **N/A — no mock precedent** | N/A — deterministic seeded |
| `internal/service/sync/retry.go` (NEW) | service (re-execute log) | event-driven | `internal/service/ncr/approve.go` (re-fetch prev + do) | role-match |
| `internal/service/sync/errors.go` (NEW) | sentinel registry | n/a | `internal/service/ncr/errors.go` | exact |
| `internal/handler/report.go` (NEW) | handler (thin DTO) | request-response | `internal/handler/material.go` | exact |
| `internal/handler/schedule.go` (NEW) | handler (thin DTO) | request-response | `internal/handler/material.go` | exact |
| `internal/handler/import.go` (NEW) | handler (thin DTO + SSE) | streaming + request-response | `internal/handler/attachment.go` (multipart) + **N/A SSE** | partial — multipart exact; SSE first-of-kind |
| `internal/handler/sync.go` (NEW) | handler (thin DTO) | request-response | `internal/handler/material.go` | exact |
| `internal/handler/api.go` (MOD) | DI struct | n/a | current (add 4 fields at end) | exact |
| `internal/handler/router.go` (MOD) | route registration | n/a | current (add 4 groups at end) | exact |
| `cmd/server/main.go` (MOD) | startup wiring | n/a | current (append 4 services + dispatcher.Start) | exact |
| `internal/db/seed.go` (MOD) | seed (permDescriptions + 2 sync_configs) | n/a | current append | exact |
| `internal/model/rbac.go` (MOD) | perm codes + AllPermCodes + matrix | n/a | current append | exact |
| `internal/config/config.go` (MOD) | env vars | n/a | current append | exact |
| `internal/assets/fonts/NotoSansSC-Regular.ttf` (NEW) | vendored binary | n/a | `web/public/fonts/NotoSansSC-Regular.woff2` (existing woff2) | partial — different format; needs `//go:embed` directive |
| `internal/assets/embed.go` (NEW) | `//go:embed` directive file | n/a | `embed.go` (root package) | exact |
| `web/src/api/report.ts` (NEW) | typed API client | request-response | `web/src/api/ncr.ts` (typed wrappers + NCR_CODES pattern) | exact |
| `web/src/api/schedule.ts` (NEW) | typed API client | request-response | `web/src/api/ncr.ts` | exact |
| `web/src/api/import.ts` (NEW) | typed API + EventSource SSE | streaming + request-response | `web/src/api/ncr.ts` + **N/A SSE** | partial — REST exact; EventSource new |
| `web/src/api/sync.ts` (NEW) | typed API client | request-response | `web/src/api/ncr.ts` | exact |
| `web/src/stores/reportTemplate.ts` (NEW) | Pinia setup store | request-response | `web/src/stores/ncr.ts` (begin/commit/rollback) | exact |
| `web/src/stores/reportInstance.ts` (NEW) | Pinia setup store | request-response | `web/src/stores/ncr.ts` | exact |
| `web/src/stores/scheduleJob.ts` (NEW) | Pinia setup store | request-response + polling | `web/src/stores/ncr.ts` | role-match (no snapshot rollback needed) |
| `web/src/stores/importJob.ts` (NEW) | Pinia setup store + SSE state | streaming | **N/A — no SSE precedent** | N/A — use EventSource subscription |
| `web/src/stores/syncConfig.ts` (NEW) | Pinia setup store | request-response | `web/src/stores/columnScheme.ts` (CRUD list+save) | role-match |
| `web/src/views/ReportTemplateListView.vue` (NEW) | CRUD form view | request-response | `web/src/views/MaterialListView.vue` (ElTableV2 + scoped CSS) | exact |
| `web/src/views/ReportTemplateFormView.vue` (NEW) | CRUD form view | request-response | `web/src/views/MaterialFormView.vue` | exact |
| `web/src/views/ReportGenerateView.vue` (NEW) | one-page flow (picker+preview+export) | request-response | **N/A — no view combines picker+iframe preview+export** | N/A — new composition |
| `web/src/views/ScheduleJobListView.vue` (NEW) | admin list+log drawer | request-response | `web/src/views/MaterialListView.vue` + log drawer pattern | role-match |
| `web/src/views/MaterialImportView.vue` (NEW) | upload + SSE progress | streaming | **N/A — no SSE UX precedent** | N/A — new (use el-upload + el-progress) |
| `web/src/views/SyncConfigListView.vue` (NEW) | admin CRUD + run + log | request-response | `web/src/views/MaterialListView.vue` | role-match |
| `web/src/views/SyncLogListView.vue` (NEW) | log table | request-response | `web/src/views/NcrListView.vue` (filter table) | role-match |
| `web/src/components/report/TemplateEditor.vue` (NEW) | textarea + syntax hint | local | **N/A** | N/A — new (simple textarea) |
| `web/src/components/report/ReportPreviewPane.vue` (NEW) | iframe srcdoc | local | **N/A** | N/A — `<iframe :srcdoc="html">` |
| `web/src/components/report/ReportExportButtons.vue` (NEW) | download PDF/Excel | request-response | `web/src/views/attachment/AttachmentPreviewer.vue` (file download) | role-match |
| `web/src/components/schedule/CronExpressionLabel.vue` (NEW) | string → human label | transform | **N/A** | N/A — pure formatter |
| `web/src/components/schedule/ScheduleLogDrawer.vue` (NEW) | el-drawer + log table | request-response | `web/src/views/NcrDetailView.vue` (el-tabs+table) | role-match |
| `web/src/components/import/ImportProgressBar.vue` (NEW) | el-progress + percentage | display | **N/A — no el-progress pattern** | N/A — use el-progress default |
| `web/src/components/import/ImportFailureDownloader.vue` (NEW) | link to attachment download | request-response | `web/src/components/attachment/previewers/GenericDownloadFallback.vue` | role-match |
| `web/src/router/index.ts` (MOD) | append 6 routes | n/a | current append | exact |
| `web/src/views/LayoutView.vue` (MOD) | append 4 nav items | n/a | current append | exact |
| `web/src/styles/report.css` (NEW) | scoped CSS for report view | n/a | `web/src/views/MaterialListView.vue` scoped style + `_tokens.css` | role-match |

## Pattern Assignments

### `internal/service/report/template.go` (service, CRUD + version chain)

**Analog:** `internal/service/material/service.go` (Create/Update pattern) + RESEARCH §Pattern 1 (template versioning)

**Imports pattern** (verbatim from material/service.go lines 1-16):
```go
import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "strings"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)
```

**Service struct + constructor** (lines 19-25 of material/service.go):
```go
type Service struct {
    DB *gorm.DB
}
func NewService(db *gorm.DB) *Service { return &Service{DB: db} }
```

**Permission gate + validation gate** (material/service.go lines 54-61):
```go
if !a.HasPerm(model.PermMaterialWrite) {
    return nil, service.ErrForbidden
}
if in.Code == "" || in.Name == "" {
    return nil, service.Validation(map[string]string{
        "code": "required",
        "name": "required",
    })
}
```

**Code uniqueness check** (material/service.go lines 64-71):
```go
var existing model.Material
err := s.DB.WithContext(ctx).Where("code = ?", in.Code).First(&existing).Error
switch {
case err == nil:
    return nil, service.ErrCodeExists
case !errors.Is(err, gorm.ErrRecordNotFound):
    return nil, fmt.Errorf("lookup material: %w", err)
}
```

**Create + version chain** (RESEARCH Pattern 1, lines 432-494):
- Use `TemplateHash = sha256(content)` to detect no-change
- If hash unchanged → in-place `Save` (no new version)
- If hash changed → `Update("enabled", false)` on old + `Create` new row with `Version=old.Version+1`, `ParentID=&old.ID`

**Update with partial-update pointer fields** (material/service.go lines 41-50 for UpdateMaterialInput shape):
```go
type UpdateTemplateInput struct {
    Name    *string
    Type    *model.ReportType
    Format  *model.ReportFormat
    Content *string
}
```

### `internal/service/report/render.go` (service, transform — text/template HTML preview)

**Analog:** **N/A — no prior text/template service in Phase 1-5.** Use RESEARCH §Pattern 2 (lines 551-608) verbatim.

The `RenderHTML(content, data ReportData)` function is pure (no DB, no actor) — but per layering invariant, it still must live in `internal/service/report/` because the package owns template rendering. It can be called from handler.go without `actor.Actor` parameter because rendering needs no permission check (admin controls template content; data binding is static).

**ReportData struct** (RESEARCH §Pattern 2):
```go
type ReportData struct {
    CompanyLetterhead string
    ProductCode       string
    ProductName       string
    BatchCode         string
    BatchStage        string
    InspectionItems   []ItemRow
    Conclusion        string
    Sign              SignatureRow
    GeneratedAt       time.Time
}
```

**text/template execute** (stdlib pattern):
```go
func RenderHTML(content string, data ReportData) (string, error) {
    tmpl, err := template.New("report").Parse(content)
    if err != nil { return "", fmt.Errorf("parse template: %w", err) }
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, data); err != nil {
        return "", fmt.Errorf("execute template: %w", err)
    }
    return buf.String(), nil
}
```

### `internal/service/report/pdf.go` (service, file-I/O)

**Analog:** **N/A — no pure-Go PDF precedent.** Use RESEARCH §Pattern 3 (lines 645-729) verbatim.

Critical implementation rules from RESEARCH §Common Pitfalls:
- `pdf.AddUTF8Font("noto", "", FontPath)` requires full TTF (not subset)
- `pdf.CellFormat` truncates; use `MultiCell` for long content
- Manual page-break: `pdf.GetY() > 280` → `pdf.AddPage()` + reset X
- `pdf.Output(&buf)` to `bytes.Buffer` then return `buf.Bytes()`

**FontPath constant** (RESEARCH line 654):
```go
const FontPath = "internal/assets/fonts/NotoSansSC-Regular.ttf"
```

The path is relative to repo root because the TTF is `//go:embed`-ed into `internal/assets/fonts/` package — see embed pattern below.

### `internal/service/report/excel.go` (service, file-I/O)

**Analog:** **N/A — no excelize precedent.** Use RESEARCH §Pattern 4 (lines 743-814) verbatim.

**Critical rule** (RESEARCH Pitfall 2 + Pattern 4): must apply explicit `excelize.Style{Font: &excelize.Font{Family: "Noto Sans SC", Size: 11}}` before `SetCellValue` — Calibri default lacks CJK glyphs.

### `internal/service/report/instance.go` (service, CRUD)

**Analog:** `internal/service/ncr/service.go` (lines 223-289 GetDetail + lines 292-326 List)

**Imports** (ncr/service.go lines 7-19):
```go
import (
    "context"
    "errors"
    "fmt"

    "gorm.io/gorm"

    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/actor"
)
```

**GetDetail aggregation** (ncr/service.go lines 223-289 — fetches NCR + preload causes/team/scopes/steps/verification_record):
- Single transaction or sequential `WithContext(ctx)` calls
- Pre-sort via `Order(...)` for stable iteration
- Preload for foreign key joins (e.g. `Preload("User")`)

**List with filter + paging** (ncr/service.go lines 292-326):
```go
page, pageSize := normalizeNcrPaging(filter.Page, filter.PageSize)
q := s.DB.WithContext(ctx).Model(&model.Ncr{})
if filter.Status != "" { q = q.Where("status = ?", filter.Status) }
// ...
var total int64
if err := q.Count(&total).Error; err != nil { return nil, 0, fmt.Errorf("count: %w", err) }
var items []model.Ncr
if err := q.Order("id DESC").Offset((page-1)*pageSize).Limit(pageSize).Find(&items).Error; err != nil {
    return nil, 0, fmt.Errorf("list: %w", err)
}
return items, total, nil
```

### `internal/service/report/errors.go` (sentinel registry)

**Analog:** `internal/service/ncr/errors.go` (exact — re-export from `internal/service`)

**Pattern** (ncr/errors.go lines 1-36):
```go
// Package report 承载报告业务用例层。错误哨兵 re-export 来自 internal/service 的
// BusinessError，通过 errors.Is 即可按 Code 匹配（service.BusinessError.Is 实现）。
package report

import "github.com/CPIC/promgr/internal/service"

var (
    ErrTemplateNotFound  = service.ErrReportTemplateOld  // re-export for handler
    ErrTemplateInvalid   = service.ErrValidation
    // ... etc
)

const (
    CodeTemplateNotFound  = service.CodeReportTemplateOld
    CodeTemplateInvalid   = service.CodeValidation
)
```

For new sentinels (RPT 10021-10029), add to `internal/service/errors.go` in the `CodeReportTemplateOld` segment (after line 26):
```go
// Phase 6 RPT
CodeTemplateNotFound  = 10021  // 模板不存在
CodeTemplateHashMismatch = 10022  // 模板内容 hash 不匹配（version chain 异常）
CodeTemplateContentInvalid = 10023  // 模板内容校验失败
CodeInstanceNotFound = 10024  // 报告实例不存在
CodeInstanceFileMissing = 10025  // 报告文件丢失
// ... up to 10029
```

**Append in `internal/service/errors.go` code block lines 14-54 and `var` block lines 57-99 — NEVER renumber existing codes (D-27 invariant).**

### `internal/service/schedule/dispatcher.go` (service, cron batch loop)

**Analog:** **N/A — no cron dispatcher precedent.** Use RESEARCH §Pattern 5 (lines 827-969) verbatim, anchored by `internal/model/schedule.go` line 24-29 contract:
```go
// 调度架构：robfig/cron 只做 @every 1m 的触发器，任务真相存本表，
// 由扫描器按 NextRunAt 决定执行 —— 重启不丢任务，且任务可在 UI 上增删改。
```

**Critical implementation rules** (RESEARCH §Common Pitfalls + Pattern 5):
- Update `next_run_at` BEFORE handler call (handler errors don't poison next run)
- `cron.New(cron.Minute|cron.Hour|cron.Dom|cron.Month|cron.Dow).Parse(spec)` (5-field, no seconds)
- `time.Time` pointer columns (NextRunAt *time.Time)
- `sem := make(chan struct{}, 4)` for bounded concurrency
- Manual trigger MUST also update `next_run_at` to prevent double-fire (RESEARCH Pitfall 6)
- System actor: `actor.Actor{UserID: 0, Username: "system", Role: model.RoleAdmin, Perms: AllPermCodes-as-set}` (RESEARCH C-10)

**Service struct + cron wiring** (RESEARCH Pattern 5):
```go
type Dispatcher struct {
    DB             *gorm.DB
    Cron           *cron.Cron
    HandlerRegistry map[string]JobHandler
}
type JobHandler func(ctx context.Context, a actor.Actor, job model.ScheduleJob) jobs.Result
```

**Start** (5-step):
```go
func (d *Dispatcher) Start(ctx context.Context) error {
    _, err := d.Cron.AddFunc("@every 1m", func() { d.tick(ctx) })
    if err != nil { return fmt.Errorf("add cron func: %w", err) }
    d.Cron.Start()
    slog.Info("schedule dispatcher started")
    return nil
}
```

**tick** (atomic scan + dispatch):
```go
func (d *Dispatcher) tick(ctx context.Context) {
    var due []model.ScheduleJob
    if err := d.DB.WithContext(ctx).
        Where("status = ? AND next_run_at <= ?", model.JobStatusEnabled, time.Now()).
        Find(&due).Error; err != nil {
        slog.Error("dispatcher scan", "err", err)
        return
    }
    if len(due) == 0 { return }
    sys := buildSystemActor()
    sem := make(chan struct{}, 4)
    var wg sync.WaitGroup
    for i := range due {
        job := due[i]
        sem <- struct{}{}
        wg.Add(1)
        go func() {
            defer wg.Done()
            defer func() { <-sem }()
            d.dispatch(ctx, sys, job)
        }()
    }
    wg.Wait()
}
```

**dispatch** (update next_run_at BEFORE handler):
```go
nextRun, err := computeNextRun(job.CronSpec)
if err != nil { slog.Error(...); return }
if err := d.DB.WithContext(ctx).Model(&job).Update("next_run_at", nextRun).Error; err != nil {
    slog.Error(...); return
}
start := time.Now()
result := handler(ctx, a, job)
duration := time.Since(start).Milliseconds()
log := model.ScheduleLog{JobID: job.ID, Result: result.Status, ...}
// write log + update last_run_at + fail_count
```

### `internal/service/schedule/jobs.go` (service, handler registry)

**Analog:** No exact prior pattern. The registry pattern is simplest — `map[string]JobHandler` keyed by `job.Handler` string.

**Interface** (RESEARCH Pattern 5):
```go
type JobHandler func(ctx context.Context, a actor.Actor, job model.ScheduleJob) jobs.Result

type Result struct {
    Status  model.JobRunResult  // success / failed / skipped
    Message string
}
```

**Registry**:
```go
func NewDispatcher(db *gorm.DB) *Dispatcher {
    return &Dispatcher{
        DB: db,
        Cron: cron.New(),
        HandlerRegistry: map[string]JobHandler{
            "attachment_gc":               jobs.AttachmentGC,
            "overdue_task_reminder":       jobs.OverdueTaskReminder,
            "auto_report_completed_batch": jobs.AutoReportCompletedBatch,
        },
    }
}
```

### `internal/service/schedule/jobs/attachment_gc.go` (service, built-in job wrapper)

**Analog:** `internal/service/attachment/gc.go` (exact — wraps `attachment.RunGC`)

**Pattern** (attachment/gc.go lines 21-51 RunGC):
- Validate perm: `if !a.HasPerm(model.PermAttachmentGC) { return nil, 0, service.ErrForbidden }`
- Query: `s.DB.WithContext(ctx).Where("state = ? AND temp_until < ?", "temp", time.Now()).Find(&expired)`
- Iterate + DB delete + os.Remove (orphan tolerated)

**Adapter**:
```go
package jobs

func AttachmentGC(ctx context.Context, a actor.Actor, job model.ScheduleJob) Result {
    deleted, freed, err := attachment.RunGC(ctx, a)  // uses global registry, but need DI
    if err != nil {
        return Result{Status: model.JobRunFailed, Message: err.Error()}
    }
    return Result{Status: model.JobRunSuccess, Message: fmt.Sprintf("deleted=%d freed=%d", deleted, freed)}
}
```

**Note:** Since `RunGC` requires `a.PermAttachmentGC`, the system actor (which has all perms) satisfies this — no special handling needed.

### `internal/service/schedule/jobs/overdue_task_reminder.go` (service, built-in job)

**Analog:** **N/A — no TestTask deadline query in Phase 1-5.** New query needed.

Query pattern (analog to attachment GC):
```go
func OverdueTaskReminder(ctx context.Context, a actor.Actor, job model.ScheduleJob) Result {
    var overdue []model.TestTask
    if err := s.DB.WithContext(ctx).
        Where("is_terminal = ? AND due_at < ? AND is_blocked = ?", false, time.Now(), false).
        Find(&overdue).Error; err != nil {
        return Result{Status: model.JobRunFailed, Message: err.Error()}
    }
    // log to schedule_logs only (RESEARCH C-12 simpler path)
    return Result{Status: model.JobRunSuccess, Message: fmt.Sprintf("found %d overdue tasks", len(overdue))}
}
```

Note: `model.TestTask` has `DueAt *time.Time` (per RESEARCH §model), but verify with `internal/model` before writing.

### `internal/service/schedule/jobs/auto_report.go` (service, built-in job — cross-service call)

**Analog:** **N/A — first cross-service job.**

Pattern: call into `report.Service.GenerateForBatch(ctx, a, batchID, templateCode)` for each completed batch.

### `internal/service/schedule/instance.go` (service, job+log reads)

**Analog:** `internal/service/ncr/service.go` lines 292-326 (List with filter+paging)

Same pattern: `Where` chain → `Count(&total)` → `Order(...).Offset(...).Limit(...).Find(&items)`.

### `internal/service/schedule/errors.go` (sentinel registry)

**Analog:** `internal/service/ncr/errors.go` (exact — re-export pattern)

For new sentinels (SCHED 10070-10079), append to `internal/service/errors.go`:
```go
// Phase 6 SCHED
CodeScheduleJobNotFound    = 10070  // 定时任务不存在
CodeScheduleJobAlreadyRunning = 10071  // 定时任务正在运行
CodeScheduleCronSpecInvalid = 10072  // cron 表达式非法
CodeScheduleJobDisabled    = 10073  // 定时任务已禁用，无法手动触发
CodeScheduleLogNotFound    = 10074  // 调度日志不存在
```

### `internal/service/import/material.go` (service, streaming Excel import)

**Analog:** **N/A — no streaming precedent in Phase 1-5.** Use RESEARCH §Pattern DATA-01.

Critical rules (RESEARCH §Common Pitfalls):
- Use `excelize.OpenReader(reader)` + `StreamReader` (NOT `OpenFile` + `GetRows` which OOMs on 10k+ rows)
- 100-row batch insert via `CreateInBatches`
- Always `rows.Error()` after loop (catches trailing errors)
- Always `rows.Close()` for cleanup

**Concurrent safety** (RESEARCH C-6): the import goroutine writes to `Hub.Publish(jobID, ev)`; multiple subscribers may consume.

### `internal/service/import/hub.go` (service, SSE pub-sub hub)

**Analog:** **N/A — no SSE precedent.** Use RESEARCH §Pattern 6 (lines 985-1037) verbatim.

**Hub struct**:
```go
type Hub struct {
    mu   sync.RWMutex
    subs map[uint][]chan ProgressEvent
}
```

**Subscribe/Unsubscribe/Publish** — buffered channels (cap 64), `select { case ch <- ev: default: }` drop policy for slow subscribers.

### `internal/service/import/failure_report.go` (service, file-I/O failure report)

**Analog:** `internal/service/attachment/upload.go` (Upload pattern)

**Pattern** (attachment/upload.go lines 35-44 + 62-112):
- `allowedMimeTypes` whitelist map
- `MaxUploadBytes` constant (set 20 MiB for spreadsheet)
- `UploadInput` struct (FileName, ContentType, SizeBytes, Reader)
- `stored_path := uuid + ext` (T-PATH)
- DB row with `state=temp` (or `state=confirmed` if biz-bound)
- Write file first, DB second; rollback file on DB failure

For DATA-03: bundle failed rows + reasons into an XLSX, upload via `attachment.Service.Upload` with `biz_type="import_task"` and `state="confirmed"` (no temp — the import task IS the biz owner).

### `internal/service/import/errors.go` (sentinel registry)

**Analog:** `internal/service/ncr/errors.go` (exact — re-export pattern)

For new sentinels (DATA 10080-10099):
```go
// Phase 6 DATA
CodeImportInvalidExcel  = 10080  // 上传文件不是合法 Excel
CodeImportEmpty         = 10081  // Excel 没有任何数据行
CodeImportTooLarge      = 10082  // 超过导入行数上限
CodeImportRunning       = 10083  // 导入任务运行中
CodeImportJobNotFound   = 10084
CodeImportRowInvalid    = 10085
```

### `internal/service/sync/config.go` (service, CRUD)

**Analog:** `internal/service/material/service.go` (Create/Update pattern)

Same shape: `Service struct { DB *gorm.DB }` + perm check + validation + code uniqueness + Save.

### `internal/service/sync/mock.go` (service, mock execution)

**Analog:** **N/A — no mock precedent.** Use RESEARCH §Pattern 7 (lines 1107-1182).

Deterministic seed: `rand.NewSource(int64(cfg.ID))` (Pitfall 8 — sha256-based seed if cross-platform determinism matters).

### `internal/service/sync/retry.go` (service, re-execute log)

**Analog:** `internal/service/ncr/approve.go` (re-fetch prev + do) — partial match

Pattern: load `prev SyncLog` → create new `SyncLog` row with `retry_of=&prev.ID` semantics → call `Service.Run(...)`.

### `internal/service/sync/errors.go` (sentinel registry)

**Analog:** `internal/service/ncr/errors.go` (exact — re-export pattern)

```go
// Phase 6 SYNC
CodeSyncConfigNotFound = 10086
CodeSyncConfigDisabled = 10087
CodeSyncLogNotFound    = 10088
```

### `internal/handler/report.go` (handler, thin DTO)

**Analog:** `internal/handler/material.go` (exact — see lines 1-100)

**Header imports** (material.go lines 1-18):
```go
import (
    "errors"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

    "github.com/CPIC/promgr/internal/middleware"
    "github.com/CPIC/promgr/internal/model"
    "github.com/CPIC/promgr/internal/service"
    "github.com/CPIC/promgr/internal/service/material"
)
```

**DTO + toDTO pattern** (material.go lines 21-60):
- `materialDTO` struct with snake_case JSON tags
- `toMaterialDTO(m *model.Material) materialDTO` helper that converts each field + formats times as RFC3339
- Optional `*string` fields with `if ptr != nil { dto.Field = ptr.Format(...) }`

**Handler signature**:
```go
func (h *API) HandleListReportTemplates(c *gin.Context) {
    filter := report.ListFilter{...}
    a, _ := middleware.FromGin(c)
    items, total, err := h.ReportTemplate.List(c.Request.Context(), a, filter)
    if err != nil { writeReportError(c, err); return }
    dtos := make([]reportTemplateDTO, len(items))
    for i := range items { dtos[i] = toReportTemplateDTO(&items[i]) }
    c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
        "items": dtos, "total": total, "page": filter.Page, "page_size": filter.PageSize,
    }})
}
```

**writeReportError** (analog to ncr.go writeNcrError lines 204-239):
```go
func writeReportError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, report.ErrTemplateNotFound):
        HTTPError(c, http.StatusNotFound, "模板不存在")
    case errors.Is(err, service.ErrValidation):
        FailWithData(c, service.CodeValidation, err.Error(), nil)
    // ... append for each new sentinel
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

### `internal/handler/schedule.go` (handler, thin DTO)

**Analog:** `internal/handler/material.go` (exact — same shape as report.go)

Special considerations:
- `PATCH /jobs/:id` for enable/disable → use pointer-field UpdateInput pattern
- `POST /jobs/:id/trigger` → call `dispatcher.Trigger(ctx, a, jobID)` which re-uses `dispatch.dispatch` logic

### `internal/handler/import.go` (handler, SSE + multipart)

**Analog (REST endpoints):** `internal/handler/attachment.go` (exact — multipart upload pattern)

**REST endpoint patterns** (attachment.go lines 73-93 HandleUploadAttachment):
```go
func (h *API) HandleUploadAttachment(c *gin.Context) {
    file, header, err := c.Request.FormFile("file")
    if err != nil { Fail(c, service.CodeValidation, "请选择文件"); return }
    defer file.Close()
    a, _ := middleware.FromGin(c)
    att, err := h.Attachment.Upload(c.Request.Context(), a, attachment.UploadInput{
        FileName: header.Filename, ContentType: header.Header.Get("Content-Type"),
        SizeBytes: header.Size, Reader: file,
    })
    if err != nil { writeAttachmentError(c, err); return }
    c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: toAttachmentDTO(att, h.Attachment.ResolveInlineURL(att))})
}
```

**SSE handler** (`HandleImportStream`): **N/A — first SSE in Phase 1-5.** Use RESEARCH §Pattern 6 (lines 1040-1097) verbatim.

Critical rules (RESEARCH Pitfall 4 + 11):
- `defer h.ImportHub.Unsubscribe(jobID, ch)` to prevent goroutine leaks
- Check `<-c.Request.Context().Done()` FIRST in select (cancel detection)
- 15s heartbeat: `<-heartbeat.C` → `: keepalive\n\n`
- DO NOT use `c.Stream()` — explicit `http.Flusher` type-assert required
- Header: `Content-Type: text/event-stream` + `X-Accel-Buffering: no`
- Mounted with ONLY `middleware.JWT(authSvc)` (no RequestID middleware that buffers)

### `internal/handler/sync.go` (handler, thin DTO)

**Analog:** `internal/handler/material.go` (exact — same shape)

### `internal/handler/api.go` (MOD — add 4 fields)

**Pattern** (api.go lines 30-42 current state):
```go
type API struct {
    Auth         *auth.Service
    Product      *product.Service
    Batch        *batch.Service
    Board        *BoardAggregate
    Material     *material.Service
    ColumnScheme *columnscheme.Service
    Attachment   *attachment.Service
    TestParam    *testparam.Service
    Dict         *dict.Service
    TestRecord   *testrecord.Service
    Ncr          *ncr.Service
}
```

**Append (D-27: only at end, no renumbering):**
```go
// Phase 6 append
ReportTemplate *report.Service
ReportInstance *report.Service
ScheduleJob    *schedule.Service
ImportJob      *importSvc.Service
SyncConfig     *sync.Service
ImportHub      *importSvc.Hub
Dispatcher     *schedule.Dispatcher
```

**NewAPI signature append** (api.go lines 50-62 — append-only):
```go
func NewAPI(
    authSvc, productSvc, batchSvc, boardAgg,
    materialSvc, columnSchemeSvc, attachmentSvc,
    testParamSvc, dictSvc, testRecordSvc, ncrSvc,
    reportTemplateSvc, reportInstanceSvc, scheduleSvc, importSvc, syncSvc,
    importHub *importSvc.Hub, dispatcher *schedule.Dispatcher,
) *API { ... }
```

### `internal/handler/router.go` (MOD — append 4 route groups)

**Pattern** (router.go lines 240-324 NCR group — exact shape to mirror)

Append 4 new groups BEFORE the closing `}` of the `v1 := r.Group("/api/v1")` block (line 337):

```go
// —— Report Templates (Phase 6 RPT-01..04; 5 endpoints — checker B1: PUT instead of PATCH)——
reportTemplates := v1.Group("/report-templates", middleware.JWT(authSvc))
{
    reportTemplates.GET("", middleware.RequirePerm(model.PermReportRead), api.HandleListReportTemplates)
    reportTemplates.POST("", middleware.RequirePerm(model.PermReportWrite), api.HandleCreateReportTemplate)
    reportTemplates.GET("/:id", middleware.RequirePerm(model.PermReportRead), api.HandleGetReportTemplate)
    reportTemplates.PUT("/:id", middleware.RequirePerm(model.PermReportWrite), api.HandleUpdateReportTemplate)
    reportTemplates.DELETE("/:id", middleware.RequirePerm(model.PermReportWrite), api.HandleDeleteReportTemplate)
}

// —— Reports (RPT-02/03/04; 4 endpoints — checker B1: split preview/pdf/excel)——
reports := v1.Group("/reports", middleware.JWT(authSvc))
{
    reports.POST("/generate", middleware.RequirePerm(model.PermReportGenerate), api.HandleGenerateReport)
    reports.GET("/:id/preview", middleware.RequirePerm(model.PermReportRead), api.HandleGetReportPreview)
    reports.GET("/:id/pdf", middleware.RequirePerm(model.PermReportGenerate), api.HandleExportPDF)
    reports.GET("/:id/excel", middleware.RequirePerm(model.PermReportGenerate), api.HandleExportExcel)
}

// —— Schedule Jobs (SCHED-01/02/03; 4 endpoints)——
scheduleJobs := v1.Group("/schedule/jobs", middleware.JWT(authSvc))
{
    scheduleJobs.GET("", middleware.RequirePerm(model.PermScheduleRead), api.HandleListScheduleJobs)
    scheduleJobs.GET("/:id", middleware.RequirePerm(model.PermScheduleRead), api.HandleGetScheduleJob)
    scheduleJobs.PATCH("/:id", middleware.RequirePerm(model.PermScheduleWrite), api.HandleUpdateScheduleJob)
    scheduleJobs.POST("/:id/trigger", middleware.RequirePerm(model.PermScheduleWrite), api.HandleTriggerScheduleJob)
    scheduleJobs.GET("/:id/logs", middleware.RequirePerm(model.PermScheduleRead), api.HandleListScheduleLogs)
}

// —— Import (DATA-01/02/03; 3 endpoints — SSE route uses ONLY JWT, no RequestID)——
imports := v1.Group("/import/materials", middleware.JWT(authSvc))
{
    imports.POST("", middleware.RequirePerm(model.PermImportMaterial), api.HandleImportMaterials)
    imports.GET("/:job_id", middleware.RequirePerm(model.PermImportMaterial), api.HandleGetImportJob)
    // SSE route — JWT only, no buffering middleware
    imports.GET("/:job_id/stream", api.HandleImportStream)
    imports.GET("/:job_id/failures", middleware.RequirePerm(model.PermImportMaterial), api.HandleDownloadImportFailures)
}

// —— Sync (DATA-04/05; 4 endpoints)——
syncConfigs := v1.Group("/sync/configs", middleware.JWT(authSvc))
{
    syncConfigs.GET("", middleware.RequirePerm(model.PermSyncRead), api.HandleListSyncConfigs)
    syncConfigs.POST("", middleware.RequirePerm(model.PermSyncWrite), api.HandleCreateSyncConfig)
    syncConfigs.PATCH("/:id", middleware.RequirePerm(model.PermSyncWrite), api.HandleUpdateSyncConfig)
    syncConfigs.DELETE("/:id", middleware.RequirePerm(model.PermSyncWrite), api.HandleDeleteSyncConfig)
    syncConfigs.POST("/:id/run", middleware.RequirePerm(model.PermSyncWrite), api.HandleRunSync)
}
syncLogs := v1.Group("/sync/logs", middleware.JWT(authSvc))
{
    syncLogs.GET("", middleware.RequirePerm(model.PermSyncRead), api.HandleListSyncLogs)
    syncLogs.POST("/:id/retry", middleware.RequirePerm(model.PermSyncWrite), api.HandleRetrySyncLog)
}
```

### `cmd/server/main.go` (MOD — append 4 services + dispatcher.Start)

**Pattern** (main.go lines 86-118 current state):
```go
// —— 3. 装配 service（含 Actor 缓存预热）——
authSvc := auth.NewService(gdb, []byte(cfg.JWTSecret))
productSvc := product.NewService(gdb)
batchSvc := batch.NewService(gdb)
boardAgg := &handler.BoardAggregate{
    Board:  board.NewBoardService(gdb),
    Column: board.NewColumnService(gdb),
    Task:   board.NewTaskService(gdb),
}
materialSvc := material.NewService(gdb)
columnSchemeSvc := columnscheme.NewService(gdb)
attachmentSvc := attachment.NewService(gdb, cfg.UploadDir, time.Duration(cfg.AttachmentTempTTLHours)*time.Hour)
testParamSvc := testparam.NewService(gdb)
dictSvc := dict.NewService(gdb)
testRecordSvc := testrecord.NewService(gdb, attachmentSvc)
ncrSvc := ncr.NewService(gdb)
if err := middleware.LoadActorCache(gdb); err != nil {
    return fmt.Errorf("load actor cache: %w", err)
}
api := handler.NewAPI(...)
```

**Append (D-27: only at end):**
```go
// Phase 6 append（D-27：仅 append，不改 Phase 1/2/3/4/5 装配顺序）
reportTemplateSvc := report.NewService(gdb)
reportInstanceSvc := report.NewService(gdb)
scheduleSvc := schedule.NewService(gdb)
importSvcSvc := importSvc.NewService(gdb)
syncSvc := sync.NewService(gdb)
importHub := importSvc.NewHub()
dispatcher := schedule.NewDispatcher(gdb)
// dispatcher's HandlerRegistry already populated with 3 built-in jobs
```

**NewAPI call append** (main.go line 109 — add 7 args):
```go
api := handler.NewAPI(
    authSvc, productSvc, batchSvc, boardAgg,
    materialSvc, columnSchemeSvc, attachmentSvc,
    testParamSvc, dictSvc, testRecordSvc, ncrSvc,
    reportTemplateSvc, reportInstanceSvc, scheduleSvc, importSvcSvc, syncSvc,
    importHub, dispatcher,
)
```

**Dispatcher.Start** (insert between line 109 and line 111 — BEFORE ListenAndServe):
```go
if err := dispatcher.Start(context.Background()); err != nil {
    return fmt.Errorf("start dispatcher: %w", err)
}
```

### `internal/db/seed.go` (MOD — append 8 perms to permDescriptions + 2 sync_configs)

**Pattern** (seed.go lines 45-85 current permDescriptions map):
```go
var permDescriptions = map[string]string{
    model.PermUserRead:          "查看用户",
    ...
    model.PermNcrClose:          "结案异常单",
}
```

**Append Phase 6 perms:**
```go
// Phase 6 报告/调度/导入/同步（D-26）
model.PermReportRead:     "查看报告",
model.PermReportWrite:    "维护报告模板",
model.PermReportGenerate: "生成报告",
model.PermScheduleRead:   "查看定时任务",
model.PermScheduleWrite:  "维护定时任务",
model.PermImportMaterial: "物料 Excel 导入",
model.PermSyncRead:       "查看外部集成",
model.PermSyncWrite:      "维护外部集成",
```

**Append 2 sync_configs** (in `SeedBusinessIfEmpty`, append `seedSyncConfigsInto(tx, &stats)` call):
- ERP inbound (deterministic UUID / records 5-24)
- MES outbound (records 3-15)

### `internal/model/rbac.go` (MOD — append 8 perms)

**Pattern** (rbac.go lines 6-51 current constants block):
```go
const (
    PermUserRead          = "user:read"
    ...
    PermNcrClose      = "ncr:close"
)
```

**Append:**
```go
// Phase 6 报告/调度/导入/同步（D-26）
PermReportRead     = "report:read"
PermReportWrite    = "report:write"
PermReportGenerate = "report:generate"
PermScheduleRead   = "schedule:read"
PermScheduleWrite  = "schedule:write"
PermImportMaterial = "import:material"
PermSyncRead       = "sync:read"
PermSyncWrite      = "sync:write"
```

**AllPermCodes append** (rbac.go lines 57-97):
```go
// Phase 6 追加（D-26）
PermReportRead,
PermReportWrite,
PermReportGenerate,
PermScheduleRead,
PermScheduleWrite,
PermImportMaterial,
PermSyncRead,
PermSyncWrite,
```

**RolePermissionMatrix updates** (rbac.go lines 128-180):
- admin: AllPermCodes (already covers via `var`)
- tester: add `PermReportRead`, `PermReportGenerate`, `PermImportMaterial`
- viewer: add `PermReportRead`

### `internal/config/config.go` (MOD — append 3 env vars)

**Pattern** (config.go lines 12-33 current Config struct):
```go
type Config struct {
    DSN string
    Port int
    JWTSecret string
    GinMode string
    UploadDir string
    AttachmentTempTTLHours int
}
```

**Append:**
```go
// Phase 6 报告/调度/导入配置（D-26）
ReportFontPath string  // TTF 路径（默认 internal/assets/fonts/NotoSansSC-Regular.ttf）
ImportMaxRows  int     // 单次导入行数上限（默认 10000）
SyncMockDelay  int     // Mock 同步延迟毫秒（默认 0）
```

**Load append:**
```go
ReportFontPath: envOr("PROMGR_REPORT_FONT", "internal/assets/fonts/NotoSansSC-Regular.ttf"),
ImportMaxRows:  envIntOr("PROMGR_IMPORT_MAX_ROWS", 10000),
SyncMockDelay:  envIntOr("PROMGR_SYNC_MOCK_DELAY_MS", 0),
```

### `internal/assets/embed.go` (NEW — `//go:embed` directive file)

**Analog:** `embed.go` (root package, lines 1-29)

```go
// Package assets 提供 vendored 字体等二进制资源，供 Phase 6 PDF 渲染使用。
package assets

import (
    "embed"
    "io/fs"
)

//go:embed fonts/NotoSansSC-Regular.ttf
var fontsFS embed.FS

// Fonts 返回字体子树的 fs.FS（包含 NotoSansSC-Regular.ttf）。
func Fonts() (fs.FS, error) {
    return fs.Sub(fontsFS, "fonts")
}
```

**Critical** (D-22 in RESEARCH + `internal/assets/fonts/NotoSansSC-Regular.ttf` in `.gitattributes`):
- `.gitattributes` already has `*.ttf binary` (verified lines 14)
- Embed path is relative to `embed.go`'s directory
- `fs.Sub` strips the `fonts/` prefix so callers see just the file

**FontPath constant in `report/pdf.go`** (RESEARCH line 654) must reference the embed path:
```go
import "github.com/CPIC/promgr/internal/assets"

const FontPath = "NotoSansSC-Regular.ttf"  // relative to assets.Fonts() FS
// Or keep absolute path "internal/assets/fonts/NotoSansSC-Regular.ttf" with `os.ReadFile` instead of fs
```

**Decision: prefer `fs.FS` + `pdf.AddUTF8FontByReader("noto", "", reader)` over path-based** — embed-aware.

### `web/src/api/report.ts` (NEW — typed API wrappers)

**Analog:** `web/src/api/ncr.ts` (exact — typed wrappers + NCR_CODES pattern)

**Imports** (ncr.ts lines 1-21):
```ts
import http, { type ApiEnvelope } from './http'
import type { Attachment } from './attachment'
export { parseHandoffFromQuery, type HandoffFields } from './ncr-handoff'
```

**Constants** (ncr.ts lines 72-88 — NCR_CODES single-source-of-truth pattern):
```ts
export const REPORT_CODES = {
  NotFound: 10021,
  HashMismatch: 10022,
  ContentInvalid: 10023,
  InstanceNotFound: 10024,
  InstanceFileMissing: 10025,
  // ... up to 10029
  Validation: 10003,
  Conflict: 10005,
} as const
```

**Wrapper functions** (ncr.ts lines 266-268):
```ts
export function listReportTemplates(params?: ListParams): Promise<ApiEnvelope<{ items: ReportTemplate[]; total: number; page: number; page_size: number }>> {
  return http.get('/report-templates', { params }).then((r) => r.data)
}
```

**Pinia-aligned typed interface** (snake_case matching backend DTO):
```ts
export interface ReportTemplate {
  id: number
  code: string
  name: string
  type: 'test' | 'ncr' | 'gate'
  format: 'pdf' | 'xlsx' | 'html'
  content: string
  enabled: boolean
  version: number
  parent_id?: number | null
  template_hash: string
  created_at: string
  updated_at: string
}
```

### `web/src/api/schedule.ts` (NEW)

**Analog:** `web/src/api/ncr.ts` (exact — same shape, different endpoint paths)

### `web/src/api/import.ts` (NEW — typed API + EventSource wrapper)

**Analog (REST):** `web/src/api/ncr.ts` (exact)

**EventSource SSE wrapper** — **N/A — first in codebase:**
```ts
export function openImportStream(jobId: number, onProgress: (ev: ProgressEvent) => void, onDone: () => void, onError: (err: unknown) => void): () => void {
  const url = `/api/v1/import/materials/${jobId}/stream`
  const es = new EventSource(url, { withCredentials: true })
  // EventSource auto-sends credentials + Bearer is not supported in EventSource —
  // so SSE route uses cookie-based auth OR a special query param token.
  // WORKAROUND: backend reads token from query ?token= for SSE only (Pitfall mitigation).
  es.addEventListener('progress', (e) => onProgress(JSON.parse((e as MessageEvent).data)))
  es.addEventListener('done', () => { onDone(); es.close() })
  es.onerror = (e) => { onError(e); es.close() }
  return () => es.close()  // caller invokes to cancel
}
```

**Important gotcha:** native `EventSource` cannot send custom headers (e.g., Authorization: Bearer). Phase 6 must choose an alternative auth channel.

**LOCKED CHOICE (per checker 06-03 B1, option a):** backend reads JWT from `?token=` query param for the SSE route only. Cookie-based auth is rejected for MVP scope (would require new session table).

Server handler pattern (`HandleImportStream` in `internal/handler/import.go`):
```go
token := c.Query("token")
if token == "" {
    token = bearerFromHeader(c)  // fallback if header is present
}
parsed, err := authSvc.ParseJWT(token)
if err != nil { Fail(c, service.CodeUnauthorized, "missing or invalid token"); return }
ctx := actor.WithActor(c.Request.Context(), parsed)
c.Request = c.Request.WithContext(ctx)
```

Client wrapper (`web/src/api/import.ts`) sends token in query:
```ts
const url = `/api/v1/import/materials/${jobId}/stream?token=${encodeURIComponent(jwt)}`
const es = new EventSource(url, { withCredentials: true })
```

**Security notes (URL-history exposure):**
- Token may appear in browser history. Mitigation: 15-minute access-token TTL (FOUND-01).
- **NEVER** log the query string in handler middleware (no `c.Request.URL.RawQuery` in logs).
- Admin UI must surface a one-time clear-history warning when opening the SSE stream.

### `web/src/api/sync.ts` (NEW)

**Analog:** `web/src/api/ncr.ts` (exact)

### `web/src/stores/reportTemplate.ts` (NEW — Pinia setup store with snapshot)

**Analog:** `web/src/stores/ncr.ts` (exact — begin/commit/rollback pattern)

**Critical pattern** (ncr.ts lines 26-27 + 71-100):
```ts
let preCauseSnapshot: NcrCause[] | null = null  // module-scoped private state

export const useReportTemplateStore = defineStore('reportTemplate', () => {
  const templates = ref<ReportTemplate[]>([])
  const loading = ref(false)

  function beginMutation(): void {
    snapshot = { templates: JSON.parse(JSON.stringify(templates.value)) as ReportTemplate[] }
  }

  async function createTemplate(payload: CreateReportTemplatePayload): Promise<void> {
    beginMutation()
    try {
      await reportApi.createTemplate(payload)
      await fetchList()
    } catch (e: unknown) {
      if (snapshot) templates.value = snapshot.templates
      throw e
    } finally {
      snapshot = null
    }
  }
  // ...
})
```

**reloadLight pattern** (ncr.ts lines 202-205): after a mutation that affects server state, reload from server rather than mutate local state.

### `web/src/stores/reportInstance.ts` (NEW)

**Analog:** `web/src/stores/ncr.ts` (exact — same begin/commit/rollback)

### `web/src/stores/scheduleJob.ts` (NEW)

**Analog:** `web/src/stores/ncr.ts` (partial — no snapshot/rollback needed, since admin clicks buttons that auto-refresh)

```ts
export const useScheduleJobStore = defineStore('scheduleJob', () => {
  const jobs = ref<ScheduleJob[]>([])
  const logs = ref<ScheduleLog[]>([])
  const loading = ref(false)

  async function fetchJobs(): Promise<void> {
    loading.value = true
    try {
      const env = await scheduleApi.listJobs()
      jobs.value = env.data.items ?? []
    } finally { loading.value = false }
  }

  async function triggerJob(id: number): Promise<void> {
    await scheduleApi.triggerJob(id)
    await fetchJobs()  // refresh — no rollback needed
  }

  async function toggleJob(id: number, enabled: boolean): Promise<void> {
    await scheduleApi.updateJob(id, { status: enabled ? 'enabled' : 'disabled' })
    await fetchJobs()
  }

  async function fetchLogs(jobId: number): Promise<void> {
    const env = await scheduleApi.listLogs(jobId)
    logs.value = env.data.items ?? []
  }

  return { jobs, logs, loading, fetchJobs, triggerJob, toggleJob, fetchLogs }
})
```

### `web/src/stores/importJob.ts` (NEW — SSE state)

**Analog:** **N/A — no SSE store precedent.** Use RESEARCH §C-18 (EventSource).

```ts
export const useImportJobStore = defineStore('importJob', () => {
  const currentJob = ref<ImportJob | null>(null)
  const progress = ref<{ processed: number; total: number; failed: number; status: string }>({
    processed: 0, total: 0, failed: 0, status: 'idle',
  })

  async function startUpload(file: File): Promise<{ jobId: number }> {
    const env = await importApi.uploadMaterials(file)
    currentJob.value = env.data
    progress.value = { processed: 0, total: env.data.total_rows, failed: 0, status: 'running' }
    // Open SSE stream
    openImportStream(
      env.data.id,
      (ev) => { progress.value = ev },
      () => { progress.value.status = 'completed' },
      (err) => { progress.value.status = 'failed'; console.error(err) }
    )
    return { jobId: env.data.id }
  }

  return { currentJob, progress, startUpload }
})
```

### `web/src/stores/syncConfig.ts` (NEW)

**Analog:** `web/src/stores/columnScheme.ts` (CRUD list+save — simpler than NCR snapshot pattern)

### `web/src/views/ReportTemplateListView.vue` (NEW — CRUD list)

**Analog:** `web/src/views/MaterialListView.vue` (exact — ElTableV2 + scoped CSS)

**Critical rules** (MaterialListView.vue lines 22-42):
- ALL ElTableV2 columns `width: number` explicit (D-19 — no flex columns)
- Fixed columns use `'left'/'right'` string with `as never` cast
- `actions` column at end with `fixed: 'right'`

**Scoped CSS** — uses `_tokens.css` tokens only (no new tokens defined):
```css
<style scoped>
.template-list { padding: 16px; }
.toolbar { display: flex; gap: 12px; margin-bottom: 16px; }
.toolbar :deep(.el-button) { border-radius: var(--border-radius); }
</style>
```

### `web/src/views/ReportTemplateFormView.vue` (NEW — CRUD form)

**Analog:** `web/src/views/MaterialFormView.vue` (exact)

### `web/src/views/ReportGenerateView.vue` (NEW — picker+preview+export one-page flow)

**Analog:** **N/A — no combined picker+iframe preview+export precedent.** New composition.

**Layout sketch:**
- Top: `el-select` for template + `el-select` for batch + Generate button
- Middle: `<iframe :srcdoc="renderedHtml" />` (preview)
- Bottom: `<ReportExportButtons>` (PDF + Excel download)

```vue
<template>
  <div class="report-generate">
    <div class="picker">
      <el-select v-model="templateId" placeholder="选择模板">
        <el-option v-for="t in reportTemplateStore.templates" :key="t.id" :label="t.name" :value="t.id" />
      </el-select>
      <el-select v-model="batchId" placeholder="选择批次">
        <el-option v-for="b in batchStore.batches" :key="b.id" :label="b.code" :value="b.id" />
      </el-select>
      <el-button type="primary" @click="onGenerate">生成预览</el-button>
    </div>
    <div class="preview">
      <iframe v-if="renderedHtml" :srcdoc="renderedHtml" class="preview-frame" />
      <el-empty v-else description="请选择模板与批次后生成预览" />
    </div>
    <div class="export">
      <ReportExportButtons :instance-id="currentInstanceId" />
    </div>
  </div>
</template>
```

### `web/src/views/ScheduleJobListView.vue` (NEW)

**Analog:** `web/src/views/MaterialListView.vue` (role-match — list with toolbar)

Special additions:
- Cron expression display: use `<CronExpressionLabel :spec="job.cron_spec" />`
- Enable toggle: `el-switch` (admin only)
- Manual trigger button: with `el-popconfirm`
- Log drawer: `<ScheduleLogDrawer :job-id="job.id" v-model:visible="logVisible" />`

### `web/src/views/MaterialImportView.vue` (NEW — upload + SSE progress)

**Analog:** **N/A — no SSE UX precedent.**

Layout:
```vue
<el-upload :http-request="customUpload" :show-file-list="false" accept=".xlsx,.xls">
  <el-button type="primary">选择 Excel 文件</el-button>
</el-upload>
<ImportProgressBar v-if="importJobStore.progress.status !== 'idle'" :progress="importJobStore.progress" />
<ImportFailureDownloader v-if="importJobStore.progress.status === 'completed'" :job-id="jobId" />
```

**customUpload** calls `importJobStore.startUpload(file)` which triggers SSE.

### `web/src/views/SyncConfigListView.vue` (NEW)

**Analog:** `web/src/views/MaterialListView.vue` (role-match — admin CRUD list)

### `web/src/views/SyncLogListView.vue` (NEW)

**Analog:** `web/src/views/NcrListView.vue` (role-match — filter+paginate table)

### `web/src/components/report/TemplateEditor.vue` (NEW)

**Analog:** **N/A — no template editor precedent.**

Simple textarea + helper text:
```vue
<template>
  <div class="template-editor">
    <el-input v-model="modelValue" type="textarea" :rows="20" placeholder="输入 HTML 模板 + {{.Placeholder}} 占位符" />
    <div class="hint">
      支持的占位符: {{.CompanyLetterhead}}, {{.ProductCode}}, {{.BatchCode}},
      {{range .InspectionItems}}...{{end}}, {{.Conclusion}}
    </div>
  </div>
</template>
```

### `web/src/components/report/ReportPreviewPane.vue` (NEW)

**Analog:** **N/A — no iframe srcdoc preview precedent.**

```vue
<template>
  <iframe v-if="html" :srcdoc="html" class="preview-frame" />
  <el-empty v-else description="暂无预览" />
</template>

<style scoped>
.preview-frame { width: 100%; min-height: 600px; border: 1px solid var(--hairline); border-radius: var(--border-radius); }
</style>
```

### `web/src/components/report/ReportExportButtons.vue` (NEW)

**Analog:** `web/src/views/attachment/AttachmentPreviewer.vue` (role-match — file download)

```vue
<template>
  <el-button-group>
    <el-button @click="downloadPdf">导出 PDF</el-button>
    <el-button @click="downloadExcel">导出 Excel</el-button>
  </el-button-group>
</template>

<script setup>
import http from '@/api/http'
const props = defineProps<{ instanceId: number }>()
async function downloadPdf() {
  const res = await http.get(`/reports/${props.instanceId}/export?format=pdf`, { responseType: 'blob' })
  // trigger browser download
}
</script>
```

### `web/src/components/schedule/CronExpressionLabel.vue` (NEW)

**Analog:** **N/A — pure formatter component.**

```vue
<template>
  <span class="cron-label">{{ humanLabel }}</span>
</template>

<script setup>
const props = defineProps<{ spec: string }>()
const humanLabel = computed(() => {
  // 5-field cron → human label (e.g. "0 9 * * *" → "每天 9 点")
  // Simple mapping; full cron parser not needed for v1
  const map = {
    '@every 1m': '每分钟',
    '0 9 * * *': '每天 9:00',
    '0 0 * * *': '每天 0:00',
  }
  return map[props.spec] || props.spec
})
</script>
```

### `web/src/components/schedule/ScheduleLogDrawer.vue` (NEW)

**Analog:** `web/src/views/NcrDetailView.vue` (role-match — el-drawer + log table)

### `web/src/components/import/ImportProgressBar.vue` (NEW)

**Analog:** **N/A — no el-progress pattern in Phase 1-5.**

```vue
<template>
  <el-progress
    :percentage="percentage"
    :status="status"
    :stroke-width="20"
  />
</template>

<script setup>
const props = defineProps<{ progress: { processed: number; total: number; failed: number; status: string } }>()
const percentage = computed(() => props.progress.total > 0 ? Math.round(props.progress.processed / props.progress.total * 100) : 0)
const status = computed(() => {
  if (props.progress.status === 'completed') return 'success'
  if (props.progress.status === 'failed') return 'exception'
  return undefined
})
</script>
```

`--el-progress-bar-color` is already set to `var(--copper-500)` in `_tokens.css` lines 105-107 — no new token needed.

### `web/src/components/import/ImportFailureDownloader.vue` (NEW)

**Analog:** `web/src/components/attachment/previewers/GenericDownloadFallback.vue` (role-match — link to file)

### `web/src/router/index.ts` (MOD — append 6 routes)

**Pattern** (router/index.ts lines 102-120 NCR routes):
```ts
{
  path: 'ncrs',
  name: 'ncrs',
  component: () => import('@/views/NcrListView.vue'),
  meta: { title: '异常管理', perm: 'ncr:read' }
},
```

**Append Phase 6 routes:**
```ts
// Phase 6 append
{
  path: 'report-templates',
  name: 'report-templates',
  component: () => import('@/views/ReportTemplateListView.vue'),
  meta: { title: '报告模板', perm: 'report:read' }
},
{
  path: 'report-templates/:id/edit',
  name: 'report-template-edit',
  component: () => import('@/views/ReportTemplateFormView.vue'),
  meta: { title: '编辑报告模板', perm: 'report:write' }
},
{
  path: 'reports/generate',
  name: 'report-generate',
  component: () => import('@/views/ReportGenerateView.vue'),
  meta: { title: '生成报告', perm: 'report:generate' }
},
{
  path: 'schedule',
  name: 'schedule',
  component: () => import('@/views/ScheduleJobListView.vue'),
  meta: { title: '定时任务', perm: 'schedule:read' }
},
{
  path: 'import/materials',
  name: 'import-materials',
  component: () => import('@/views/MaterialImportView.vue'),
  meta: { title: '物料导入', perm: 'import:material' }
},
{
  path: 'sync/configs',
  name: 'sync-configs',
  component: () => import('@/views/SyncConfigListView.vue'),
  meta: { title: '外部集成', perm: 'sync:read' }
},
{
  path: 'sync/logs',
  name: 'sync-logs',
  component: () => import('@/views/SyncLogListView.vue'),
  meta: { title: '同步日志', perm: 'sync:read' }
}
```

### `web/src/views/LayoutView.vue` (MOD — append 4 nav items)

**Pattern** (LayoutView.vue lines 9-19 current menus):
```ts
const menus = [
  { path: '/dashboard', title: '总览', icon: 'House', perm: '' },
  ...
  { path: '/ncrs', title: '异常管理', icon: 'WarningFilled', perm: 'ncr:read' },
  ...
]
```

**Append:**
```ts
// Phase 6 append
{ path: '/report-templates', title: '报告模板', icon: 'Document', perm: 'report:read' },
{ path: '/reports/generate', title: '生成报告', icon: 'Printer', perm: 'report:generate' },
{ path: '/schedule', title: '定时任务', icon: 'Timer', perm: 'schedule:read' },
{ path: '/sync/configs', title: '外部集成', icon: 'Connection', perm: 'sync:read' },
```

### `web/src/styles/report.css` (NEW — scoped styles for report views)

**Analog:** scoped styles in `web/src/views/MaterialListView.vue` + `_tokens.css` tokens

**Only new style needed** — RPT-03 PDF iframe height:
```css
/* Report-specific scoped styles */
.report-generate {
  padding: 16px;
  display: grid;
  grid-template-rows: auto 1fr auto;
  gap: 16px;
  height: 100%;
}
.report-generate .preview-frame {
  width: 100%;
  min-height: 600px;
  border: 1px solid var(--hairline);
  border-radius: var(--border-radius);
}
```

**NO new tokens** — reuses `_tokens.css` `var(--hairline)`, `var(--border-radius)`, `var(--copper-500)`.

## Shared Patterns

### Authentication / Actor Flow (all handlers)

**Source:** `internal/middleware/actor_gin.go` + `internal/service/actor/actor.go`

**Apply to:** All 4 new handler files

```go
a, _ := middleware.FromGin(c)
if !a.HasPerm(model.PermXxx) {
    return service.ErrForbidden  // writeXxxError maps to HTTP 403
}
```

**System actor for cron** (RESEARCH C-10):
```go
func buildSystemActor() actor.Actor {
    perms := make(map[string]struct{}, len(model.AllPermCodes))
    for _, p := range model.AllPermCodes {
        perms[p] = struct{}{}
    }
    return actor.Actor{
        UserID:   0,
        Username: "system",
        Role:     model.RoleAdmin,
        Perms:    perms,
    }
}
```

### Error Envelope (all handlers)

**Source:** `internal/handler/api_error.go` (lines 31-53) + `internal/handler/ncr.go writeNcrError` (lines 204-239)

**Apply to:** All 4 new handler files

```go
import "github.com/CPIC/promgr/internal/service"

func writeReportError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, report.ErrTemplateNotFound):
        HTTPError(c, http.StatusNotFound, "模板不存在")
    case errors.Is(err, service.ErrValidation):
        FailWithData(c, service.CodeValidation, err.Error(), nil)
    case errors.Is(err, service.ErrConflict):
        Fail(c, service.CodeConflict, err.Error())
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

### Append-Only Service Construction (main.go)

**Source:** `cmd/server/main.go` lines 86-109

**Apply to:** Phase 6 additions

**Critical rule** (D-27): shared files (`main.go`, `api.go`, `router.go`, `migrate.go`, `rbac.go`, `seed.go`) MUST only append — no renumbering, no parameter reordering.

### Layering Invariant Verification

**Source:** `scripts/check_layering.sh` (lines 20-48)

```bash
service_with_gin="$(go list -deps ./internal/service/... 2>/dev/null | grep -E 'gin-gonic/gin$|^net/http$' || true)"
```

**Apply to:** Every service file created in Phase 6.

The executor must run `bash scripts/check_layering.sh` before committing. If it fails, the service file is importing `gin-gonic/gin` or `net/http` — remove the import.

### Vendored Binary (`//go:embed`)

**Source:** `embed.go` (root package, lines 1-29)

**Apply to:** `internal/assets/embed.go` + `internal/assets/fonts/NotoSansSC-Regular.ttf`

- Embed directive `//go:embed fonts/NotoSansSC-Regular.ttf` lives in the SAME directory as the embedded file's parent directory
- Use `fs.Sub(embedFS, "fonts")` to strip the prefix
- `.gitattributes` already has `*.ttf binary` (verified) — no edit needed

### `_tokens.css` Reuse (no new tokens)

**Source:** `web/src/styles/_tokens.css` (lines 28-136)

**Apply to:** All Phase 6 views and components

```css
:root {
  /* All Phase 6 views consume these existing tokens via var() */
  --ansi-red-500, --ansi-amber-600, --ansi-green-700, --ansi-blue-700
  --copper-500, --copper-700
  --hairline
  --border-radius: 2px
  --font-sans, --font-mono, --font-sc
}
```

**NO new tokens in Phase 6** — RESEARCH §Standard UI lock-in: "All reuse `_tokens.css` (ANSI Z535 + copper + hairlines), no new tokens".

### Pinia Setup-Store with snapshot/begin/commit/rollback

**Source:** `web/src/stores/ncr.ts` lines 26-27 + 71-100 + `web/src/stores/board.ts` lines 17-23 + 63-129

**Apply to:** `web/src/stores/{reportTemplate,reportInstance}.ts` (snapshot pattern); `scheduleJob`, `syncConfig`, `importJob` skip snapshot (button-triggered, auto-refresh)

```ts
let snapshot: T[] | null = null  // module-scoped private state

function beginMutation(): void {
  snapshot = JSON.parse(JSON.stringify(state.value))
}

async function mutate(payload): Promise<void> {
  beginMutation()
  try {
    await api.call(payload)
    await reloadLight()  // re-fetch from server
  } catch (e: unknown) {
    if (snapshot) state.value = snapshot
    throw e
  } finally {
    snapshot = null
  }
}
```

### Handler RBAC Matrix Test

**Source:** `internal/handler/handler_rbac_matrix_test.go` lines 54-77 + 86-99

**Apply to:** New `internal/handler/{report,schedule,import,sync}_test.go` matrix tests

```go
func newMatrixRouter(t *testing.T, gdb *gorm.DB) (*gin.Engine, string, string, string) {
    authSvc := auth.NewService(gdb, []byte("test-secret"))
    middleware.InvalidateCache()
    require.NoError(t, middleware.LoadActorCache(gdb))
    boardAgg := &BoardAggregate{...}
    api := NewAPI(
        authSvc, ..., boardAgg,
        material.NewService(gdb), columnscheme.NewService(gdb), attachment.NewService(gdb, ...),
        testparam.NewService(gdb), dict.NewService(gdb),
        testrecord.NewService(gdb, ...), ncr.NewService(gdb),
        report.NewService(gdb), report.NewService(gdb),  // template + instance
        schedule.NewService(gdb), importSvc.NewService(gdb), sync.NewService(gdb),
        importSvc.NewHub(), schedule.NewDispatcher(gdb),
    )
    r := NewRouter(nil, authSvc, api, t.TempDir())
    adminTok, _ := authSvc.IssueToken(userIDByName(t, gdb, "admin"), model.RoleAdmin)
    testerTok, _ := authSvc.IssueToken(userIDByName(t, gdb, "tester1"), model.RoleTester)
    viewerTok, _ := authSvc.IssueToken(userIDByName(t, gdb, "viewer"), model.RoleViewer)
    return r, adminTok, testerTok, viewerTok
}
```

Then build `cases := []tc{...}` matrix with admin/tester/viewer × new endpoint × expected status.

## No Analog Found

Files with no close match in the codebase (planner should use RESEARCH.md patterns instead):

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `internal/service/report/render.go` | service (text/template) | transform | No template engine in service layer; first-of-kind |
| `internal/service/report/pdf.go` | service (PDF render) | file-I/O | go-pdf/fpdf has no Phase 1-5 precedent |
| `internal/service/report/excel.go` | service (Excel render) | file-I/O | excelize/v2 has no Phase 1-5 precedent |
| `internal/service/schedule/dispatcher.go` | service (cron loop) | batch scan | robfig/cron + DB-scan dispatcher — first-of-kind |
| `internal/service/schedule/jobs/overdue_task_reminder.go` | service (built-in job) | batch query | No TestTask deadline scan in Phase 1-5 |
| `internal/service/schedule/jobs/auto_report.go` | service (built-in job) | batch + cross-service | First cross-service job (calls into `report`) |
| `internal/service/import/material.go` | service (streaming Excel) | streaming | excelize.StreamReader — first-of-kind |
| `internal/service/import/hub.go` | service (SSE pub/sub) | pub-sub | No SSE in Phase 1-5 |
| `internal/handler/import.go` (SSE portion) | handler (SSE) | streaming | No SSE in Phase 1-5 |
| `internal/service/sync/mock.go` | service (mock execution) | transform (no real I/O) | No mock precedent |
| `web/src/views/ReportGenerateView.vue` | view (picker+preview+export) | request-response | First combined flow |
| `web/src/views/MaterialImportView.vue` | view (SSE UX) | streaming | No SSE UX precedent |
| `web/src/components/report/TemplateEditor.vue` | component (textarea) | local | New |
| `web/src/components/report/ReportPreviewPane.vue` | component (iframe srcdoc) | local | New |
| `web/src/components/schedule/CronExpressionLabel.vue` | component (formatter) | transform | New pure formatter |
| `web/src/components/import/ImportProgressBar.vue` | component (el-progress) | display | New |

For all of the above, the planner/executor should reference RESEARCH.md §Patterns 2-7 and §Common Pitfalls for concrete code shapes.

## Metadata

**Analog search scope:**
- `internal/service/{board,ncr,material,attachment,columnscheme,testrecord,testparam,product,batch,auth,dict}/` — full read for Service struct + CRUD pattern + error handling
- `internal/handler/{api,api_error,router,ncr,material,attachment}.go` — full read for DTO + envelope + writeXxxError
- `internal/model/{rbac,schedule,sync,report,base}.go` — full read for constants + matrix
- `internal/db/{migrate,seed}.go` — full read for seed pattern
- `internal/config/config.go` — full read for env var pattern
- `internal/middleware/actor_gin.go` + `internal/service/actor/actor.go` — full read for actor flow
- `cmd/server/main.go` — full read for DI wiring
- `embed.go` + `.gitattributes` — full read for vendored binary pattern
- `scripts/check_layering.sh` — full read for layering grep
- `web/src/api/ncr.ts` (first 350 lines) + `http.ts` + all api/*.ts — full read for typed wrapper pattern + envelope
- `web/src/stores/{board,ncr,columnScheme}.ts` — full read for snapshot pattern
- `web/src/router/index.ts` + `web/src/views/LayoutView.vue` — full read for route/nav append
- `web/src/views/MaterialListView.vue` + `MaterialFormView.vue` + `NcrListView.vue` — full read for form/list pattern
- `web/src/styles/_tokens.css` — full read for token reuse

**Files scanned:** 50+
**Pattern extraction date:** 2026-08-09

---

## PATTERN MAPPING COMPLETE

**Phase:** 6 — Report/Sched
**Files classified:** 51 (28 new + 23 modified/none)
**Analogs found:** 35 / 51 with strong analogs; 16 N/A (PDF / Excel / cron dispatcher / SSE / mock / template renderer / iframe preview — first-of-kind but RESEARCH.md specifies patterns)

### Coverage
- Files with exact analog: 26 (DTO + envelope + CRUD + list + perm gate + writeXxxError + seed + DI + nav + router + RBAC matrix test)
- Files with role-match analog: 9 (Pinia stores + handlers + views + components — reuse patterns from Phase 4/5)
- Files with no analog: 16 (PDF/Excel render, cron dispatcher, SSE handler, Mock sync, template editor, iframe preview pane — all reference RESEARCH.md §Patterns 2-7)

### Key Patterns Identified
- **Service layer pure-Go**: every new `internal/service/{report,schedule,import,sync}/*.go` file uses the same `Service struct { DB *gorm.DB }` + `NewService(db)` + `a.HasPerm(...)` + `service.ErrForbidden/Validation/NotFound/Conflict` pattern (mirror `internal/service/material/service.go`)
- **Sentinel append-only**: 13 new sentinels (RPT 10021-10029, SCHED 10070-10074, DATA 10080-10085, SYNC 10086-10088) appended to `internal/service/errors.go` codes + vars blocks (NEVER renumber existing codes — D-27)
- **Handler envelope**: every new handler uses `c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: ...})` + `writeXxxError(c, err)` switch over `errors.Is(err, sentinel)` (mirror `internal/handler/ncr.go writeNcrError` lines 204-239)
- **Route registration append-only**: 4 new groups added at the END of the `v1 := r.Group("/api/v1")` block (mirror NCR group at router.go lines 240-324)
- **DI append-only**: 4 new services added at the END of `NewAPI(...)` parameter list and `api := NewAPI(...)` call site (mirror current api.go + main.go lines 50-109)
- **Pinia snapshot begin/commit/rollback**: `web/src/stores/{reportTemplate,reportInstance}.ts` mirror `web/src/stores/ncr.ts` lines 26-27 + 71-100
- **Vendored binary with `//go:embed`**: `internal/assets/embed.go` mirrors `embed.go` root pattern; `.gitattributes` already has `*.ttf binary` (verified lines 14)
- **No new tokens**: all Phase 6 views consume `_tokens.css` `var(--hairline)`, `var(--border-radius)`, `var(--copper-500)` — no new tokens needed (RESEARCH §UI lock-in)

### File Created
`D:\code\ClaudeCode\ProMgr\.planning\phases\06-report-sched\06-PATTERNS.md`

### Ready for Planning
Pattern mapping complete. Planner can now reference analog patterns in PLAN.md files. For files marked `N/A`, planner should embed RESEARCH.md §Patterns 2-7 excerpts directly into plan actions with explicit `[ASSUMED]` callouts for the 2 new Go modules (`excelize/v2 v2.10.1`, `go-pdf/fpdf v1.4.x`).