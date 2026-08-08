# Architecture Research: ProMgr (Manufacturing Test Management Platform)

**Domain:** Go single-binary web app with embedded Vue SPA — manufacturing test management
**Researched:** 2026-08-08
**Confidence:** HIGH (verified against Context7 docs for Gin, GORM, glebarez/sqlite, robfig/cron v3)

## 1. System Overview

```
┌────────────────────────────────────────────────────────────────────┐
│                  promgr (single Go binary)                         │
│                                                                    │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │                    Gin Router (main.go)                      │  │
│  │  /api/v1/*    /swagger/*    /assets/*    /uploads/*    /*    │  │
│  └────┬──────────┬──────────────┬─────────────┬──────────┬───────┘  │
│       │          │              │             │          │         │
│  ┌────▼────┐ ┌───▼─────┐  ┌─────▼──────┐ ┌────▼────┐ ┌──▼──────┐  │
│  │  JWT +  │ │  Swag   │  │  embed.FS  │ │ embed   │ │ SPA     │  │
│  │  RBAC   │ │  docs   │  │  web/dist  │ │ uploads │ │ fallback│  │
│  │  mw     │ │         │  │  (assets/) │ │  alias  │ │ index   │  │
│  └─────────┘ └─────────┘  └────────────┘ └─────────┘ └─────────┘  │
│       │                                                             │
│  ┌────▼─────────────────────────────────────────────────────────┐  │
│  │  Handler Layer (internal/handler)  — only param/resp shaping │  │
│  └────┬─────────────────────────────────────────────────────────┘  │
│  ┌────▼─────────────────────────────────────────────────────────┐  │
│  │  Service Layer (internal/service)  — pure Go, no Gin imports │  │
│  │      ↑ unit-testable with sqlmock / in-memory SQLite         │  │
│  └────┬─────────────────────────────────────────────────────────┘  │
│  ┌────▼─────────────────────────────────────────────────────────┐  │
│  │  Model Layer (internal/model)  — GORM entities, ~20 tables    │  │
│  └────┬─────────────────────────────────────────────────────────┘  │
│  ┌────▼─────────────────────────────────────────────────────────┐  │
│  │  GORM → glebarez/sqlite (modernc) → data.db (WAL mode)       │  │
│  └──────────────────────────────────────────────────────────────┘  │
│                                                                    │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │  robfig/cron (internal/scheduler)  — own goroutine per job  │  │
│  │  • attachment GC  • overdue reminder  • batch auto-report   │  │
│  └──────────────────────────────────────────────────────────────┘  │
│                                                                    │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │  SSE Hub (internal/sse)  — pub/sub for bulk-import progress │  │
│  └──────────────────────────────────────────────────────────────┘  │
└────────────────────────────────────────────────────────────────────┘
```

## 2. Recommended Project Structure

```
ProMgr/
├── cmd/
│   └── server/
│       └── main.go              # entry: wire config → db → router → cron → http.Server
├── internal/
│   ├── config/                  # env-driven config (dsn, jwt secret, port)
│   ├── db/                      # OpenDB, AutoMigrate, Seed
│   ├── model/                   # GORM entities (one file per aggregate)
│   │   ├── user.go product.go batch.go board.go
│   │   ├── test.go attachment.go ncr.go material.go
│   │   └── report.go schedule.go sync.go
│   ├── service/                 # business logic — NO gin/net/http imports
│   │   ├── auth/ board/ test/ attachment/ ncr/
│   │   ├── material/ report/ schedule/ import/
│   │   └── iface.go             # Service interfaces (for DI in main)
│   ├── handler/                 # Gin handlers — thin: bind + call service + respond
│   │   ├── router.go            # registers /api/v1/* + NoRoute SPA fallback
│   │   ├── auth.go board.go test.go …
│   │   └── api_error.go         # central error → JSON mapping
│   ├── middleware/              # JWT, RBAC, request-id, cors, recovery
│   ├── scheduler/               # cron wrapper + job registry
│   ├── report/                  # html/template + excelize export
│   ├── sse/                     # hub: Hub {Register → chan → Unregister }
│   └── web/                     # //go:embed all:web/dist (compiled into binary)
├── web/                         # Vue 3 + TS + Vite SPA (separate dev server)
│   ├── src/
│   │   ├── views/  components/  stores/  api/  directives/
│   │   └── utils/dsl.ts         # expression filter tokenizer
│   └── dist/                    # build output — embedded by internal/web
├── docs/
│   └── plans/                   # swag generates Swagger here
├── go.mod go.sum
├── Makefile                     # web build → go build → cross-compile
└── README.md
```

### Structure Rationale

- **`internal/service` has no `gin` import** — enforced by code review (or a `go vet`-style check). This is the single most important invariant for the "service-layer unit-testable" narrative.
- **One service interface per business domain** (`service.BoardService`, `service.SchedulerService`) lets `service_test.go` inject fakes via constructor.
- **`internal/web` is the Go wrapper around `web/dist`** — separates embed rules from handler logic.
- **`cmd/server/main.go` is the composition root** — owns all wiring, no business logic.

## 3. Architectural Patterns

### Pattern 1: Single-Binary Embed + SPA Fallback

**The dangerous assumption:** route `/api/v1/*` and `/*` in any order leads to either deep links breaking or API 404s returning HTML.

**Correct ordering** (verified against Gin docs / Context7):

```go
// internal/web/embed.go
package web

import (
    "embed"
    "io/fs"
)

//go:embed all:web/dist
var distFS embed.FS

// Dist returns the embedded filesystem rooted at web/dist.
func Dist() (fs.FS, error) {
    return fs.Sub(distFS, "web/dist")
}
```

```go
// internal/handler/router.go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/yourname/promgr/internal/web"
)

func NewRouter(api *API, swaggerHandler http.Handler, staticFS fs.FS) *gin.Engine {
    r := gin.New()
    r.Use(gin.Recovery(), middleware.RequestID(), middleware.CORS())

    // 1. API FIRST — JSON 404s always win
    v1 := r.Group("/api/v1")
    api.Register(v1)

    // 2. Swagger
    r.GET("/swagger/*any", gin.WrapH(swaggerHandler))

    // 3. Uploaded files (behind auth, served from a dedicated prefix)
    r.Static("/uploads", "./uploads")

    // 4. Static assets under a versioned prefix (cacheable, fingerprinted)
    if staticFS != nil {
        // Strip the dist root so /assets/foo.js resolves to assets/foo.js
        assets, _ := fs.Sub(staticFS, "assets")
        r.StaticFS("/assets", http.FS(assets))
    }

    // 5. SPA fallback LAST — only catches non-API deep links
    r.NoRoute(func(c *gin.Context) {
        path := c.Request.URL.Path
        // Belt + suspenders: never serve HTML for /api/* even if routed here
        if strings.HasPrefix(path, "/api/") {
            c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
            return
        }
        // Serve index.html for any other path (Vue Router handles the rest)
        data, err := fs.ReadFile(staticFS, "index.html")
        if err != nil {
            c.String(http.StatusInternalServerError, "spa missing")
            return
        }
        c.Header("Cache-Control", "no-cache")
        c.Data(http.StatusOK, "text/html; charset=utf-8", data)
    })
    return r
}
```

**Common mistakes to avoid:**

1. **Ordering inverted** — registering catch-all before `/api/v1/*` swallows API routes. Gin uses tree-based routing; first match wins. Always: API → Swagger → Static → NoRoute.
2. **Returning `200 index.html` for API 404s** — happens when `r.NoRoute` blindly serves `index.html`. Guard with `strings.HasPrefix(path, "/api/")`.
3. **Embedding working tree top-level and missing `all:` prefix** — `//go:embed web/dist` silently fails if the dir doesn't exist at build time. Use `all:web/dist` to embed files with dot-prefix and append `all:` to ensure embedded FS is non-empty even when no files match (the PatternNotFound panic trap).
4. **Forgetting `fs.Sub`** — `embed.FS` rooted at the project dir; without `fs.Sub(web/dist)`, every path must be prefixed with `web/dist/`.
5. **Vite `base` mismatch** — production build needs `vite.config.ts` `base: '/assets/'` or relative paths so fingerprinted assets resolve inside the embed FS.

### Pattern 2: Layered Structuring with Hand-Rolled DI (No Framework)

**The goal:** `service` is unit-testable without HTTP, but `main.go` is the only place that builds the whole graph.

```go
// internal/service/iface.go
package service

type Deps struct {
    DB             *gorm.DB
    UserSvc        UserService
    BoardSvc       BoardService
    TestSvc        TestService
    NcrSvc         NcrService
    MaterialSvc    MaterialService
    ReportSvc      ReportService
    ImportSvc      ImportService
    AttachmentSvc  AttachmentService
    SchedulerSvc   SchedulerService
    SSEHub         *sse.Hub
}

type UserService interface {
    Login(ctx context.Context, username, password string) (string, error)
    GetByID(ctx context.Context, id uint) (*model.User, error)
}

type BoardService interface {
    MoveCard(ctx context.Context, cardID uint, dstColumnID uint, newOrder int) error
    ListColumnsWithCards(ctx context.Context, batchID uint) ([]ColumnWithCards, error)
}
// ... etc — one interface per domain
```

```go
// internal/handler/deps.go
package handler

import "yourname/promgr/internal/service"

type API struct {
    Deps service.Deps
}

func NewAPI(d service.Deps) *API { return &API{Deps: d} }

// internal/handler/board.go
func (a *API) MoveCard(c *gin.Context) {
    var req struct {
        CardID       uint `json:"card_id" binding:"required"`
        DstColumnID  uint `json:"dst_column_id" binding:"required"`
        NewOrder     int  `json:"new_order"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := a.Deps.BoardSvc.MoveCard(c.Request.Context(), req.CardID, req.DstColumnID, req.NewOrder); err != nil {
        writeError(c, err) // central error mapper
        return
    }
    c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

```go
// internal/service/board/board.go — pure Go, no gin
package board

type Service struct { db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) MoveCard(ctx context.Context, cardID, dstColumnID uint, newOrder int) error {
    return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // business rule: blocked cards cannot move
        var card model.TestTask
        if err := tx.First(&card, cardID).Error; err != nil { return err }
        if card.IsBlocked { return ErrCardBlocked }
        // ... reorder logic
        return nil
    })
}
```

```go
// cmd/server/main.go — composition root
func main() {
    cfg := config.Load()
    db := db.MustOpen(cfg.DSN)

    hub := sse.NewHub()
    go hub.Run()

    deps := service.Deps{
        DB:            db,
        UserSvc:       auth.NewService(db, cfg.JWTSecret),
        BoardSvc:      board.NewService(db),
        TestSvc:       test.NewService(db, hub),
        // ...
    }
    api := handler.NewAPI(deps)

    sched := scheduler.New(db, deps)
    sched.Start()

    staticFS, _ := web.Dist()
    r := handler.NewRouter(api, swag.Handler, staticFS)

    srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}
    srv.ListenAndServe()
}
```

**Why no DI framework:** Wire/Dig add reflection and a learning curve; the project is small enough that explicit `main.go` wiring is grep-able and the dependency graph is one screen. **Anti-pattern:** global `var DB = ...` singletons — kills testability, hides circular deps.

**Layer-enforcement rule:** the `service` package must not import `gin`, `net/http`, `c.Request.Context()` is allowed via `context.Context` (already in std lib). Add a CI check:

```bash
# script: ./scripts/check_layering.sh
go list -deps ./internal/service/... | grep -E 'gin-gonic|net/http' && echo "VIOLATION" && exit 1
```

### Pattern 3: GORM Domain Patterns

#### 3.1 AutoMigrate + Seed on First Boot

```go
// internal/db/migrate.go
func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &model.User{}, &model.Product{}, &model.Batch{},
        &model.BoardColumn{}, &model.TestTask{},
        &model.TestParam{}, &model.TestRecord{}, &model.TestRecordItem{},
        &model.Attachment{},
        &model.Ncr{}, &model.NcrStep{}, &model.NcrCause{}, &model.NcrTeamMember{},
        &model.Material{}, &model.Supplier{}, &model.MaterialSupplier{}, &model.MaterialAlt{},
        &model.ReportTemplate{}, &model.Report{},
        &model.ScheduleJob{}, &model.ScheduleLog{},
        &model.SyncConfig{}, &model.SyncLog{},
    )
}
```

```go
// internal/db/seed.go — only runs when table is empty
func SeedIfEmpty(db *gorm.DB) error {
    var count int64
    db.Model(&model.User{}).Count(&count)
    if count > 0 { return nil }
    return db.Transaction(func(tx *gorm.DB) error {
        // admin user (bcrypt hash) + 2 test users
        // default board columns
        // default test params (resistance, voltage, capacitance)
        // one product + one batch + 6 tasks (so demo board isn't empty)
        return nil
    })
}
```

#### 3.2 Transactional Multi-Table Writes (Master + Detail + Attachment)

```go
// internal/service/test/service.go
func (s *Service) SubmitRecord(ctx context.Context, in SubmitRecordInput) (*TestRecord, error) {
    var out *TestRecord
    err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 1. master
        rec := model.TestRecord{
            TaskID: in.TaskID, BatchID: in.BatchID, TesterID: in.TesterID,
            TestDate: time.Now(), Remark: in.Remark,
        }
        if err := tx.Create(&rec).Error; err != nil { return err }

        // 2. details — auto OK/NG verdict from LSL/USL
        for i, item := range in.Items {
            verdict := "OK"
            v := item.MeasuredValue
            if item.LSL != 0 && v < item.LSL { verdict = "NG" }
            if item.USL != 0 && v > item.USL { verdict = "NG" }
            rec.Items = append(rec.Items, model.TestRecordItem{
                RecordID: rec.ID, ParamID: item.ParamID, SortOrder: i,
                MeasuredValue: v, Verdict: verdict,
            })
        }
        if err := tx.Create(&rec.Items).Error; err != nil { return err }

        // 3. promote orphan attachments
        if len(in.AttachmentIDs) > 0 {
            if err := tx.Model(&model.Attachment{}).
                Where("biz_type = ? AND biz_id = ? AND uploader_id = ? AND status = ?",
                    "test_record_rec", 0, in.TesterID, "temp").
                UpdateColumns(map[string]any{
                    "biz_id": rec.ID, "status": "confirmed",
                }).Error; err != nil { return err }
        }
        out = &rec
        return nil
    })
    return out, err
}
```

**Key invariants** (verified against GORM docs):
- Return non-nil error from the callback → automatic rollback.
- All writes inside the callback **must use `tx`, not `s.db`** — otherwise the operation is not in the transaction. This is the #1 GORM mistake.
- `gorm.Config.SkipDefaultTransaction: true` (default in GORM v2+) means single-row writes don't auto-wrap, so explicit `Transaction()` is mandatory for multi-table writes.

#### 3.3 Polymorphic Association — `biz_type + biz_id`

**Pitfall:** GORM's `polymorphic:` tag generates `OwnerType + OwnerID` columns and uses a single `Polymorphic` value. It does **not** support multiple call sites referring to different biz types unless you fork the type name.

**Decision for this project:** do NOT use `polymorphic:`. Model `Attachment` as a flat table with a composite index that is intentionally informational only (no FK), because SQLite cross-table FK with different tables is fragile:

```go
// internal/model/attachment.go
type Attachment struct {
    ID         uint      `gorm:"primaryKey"`
    BizType    string    `gorm:"size:32;not null;index:idx_biz,priority:1"`
    BizID      uint      `gorm:"not null;index:idx_biz,priority:2"`
    Filename   string    `gorm:"size:255;not null"`
    StoredPath string    `gorm:"size:512;not null"`
    Size       int64
    Mime       string    `gorm:"size:128"`
    UploaderID uint
    Status     string    `gorm:"size:16;not null;default:'temp'"` // temp | confirmed
    CreatedAt  time.Time `gorm:"index"`
}
```

**Why no FK on `biz_id`:** generic FKs don't exist in SQL. The application enforces referential integrity via the `biz_type` + ctx. Composite index `(biz_type, biz_id)` is enough for lookups (`SELECT * FROM attachments WHERE biz_type='ncr' AND biz_id=42`).

**Service-layer helper** to keep it DRY:

```go
// internal/service/attachment/service.go
func (s *Service) ListFor(ctx context.Context, bizType string, bizID uint) ([]model.Attachment, error) {
    var list []model.Attachment
    err := s.db.WithContext(ctx).Where("biz_type = ? AND biz_id = ? AND status = ?",
        bizType, bizID, "confirmed").Find(&list).Error
    return list, err
}
```

### Pattern 4: SQLite Concurrency for Mixed Workloads

**The actual problem:** cron goroutine writes (auto-report, attachment GC) run concurrently with HTTP handler writes. SQLite has a single-writer lock; the default `?_journal=DELETE` causes `SQLITE_BUSY` errors within milliseconds.

**Verified DSN (glebarez/sqlite via modernc.org/sqlite):**

```go
// internal/db/open.go
func Open(dsn string) (*gorm.DB, error) {
    // DSN params verified against modernc.org/sqlite docs (Context7)
    sqliteDSN := dsn +
        "?_journal_mode=WAL" +
        "&_busy_timeout=5000" +
        "&_foreign_keys=on" +
        "&_synchronous=NORMAL" +
        "&_txlock=immediate"

    db, err := gorm.Open(gormsqlite.Open(sqliteDSN), &gorm.Config{
        TranslateError: true,
        // SkipDefaultTransaction is true by default in GORM v2 — keep it
    })
    if err != nil { return nil, err }

    sqlDB, _ := db.DB()
    // Connection pool sizing — keep writes serialized while allowing reads
    sqlDB.SetMaxOpenConns(8)   // readers fan out
    sqlDB.SetMaxIdleConns(4)
    sqlDB.SetConnMaxLifetime(time.Hour)
    return db, nil
}
```

**Why each pragma matters:**

| Pragma | Purpose | Verified |
|--------|---------|----------|
| `_journal_mode=WAL` | Writers don't block readers; readers don't block writers | Context7 / modernc docs |
| `_busy_timeout=5000` | If writer lock unavailable, wait up to 5s instead of erroring | Context7 / modernc docs |
| `_foreign_keys=on` | FK constraints enforced (off by default in SQLite) | glebarez/sqlite README |
| `_synchronous=NORMAL` | SQLite WAL default; safe (no full sync) — risk of last-commit loss on power-cut, not a concern for manufacturing-floor MVP | Context7 / modernc docs |
| `_txlock=immediate` | Acquire write lock at BEGIN instead of first write — prevents deadlocks + mid-transaction `SQLITE_BUSY` | Context7 / modernc docs |

**Connection pool rule:** SetMaxOpenConns(1) is the "safe over-all" setting but kills read parallelism. With WAL + connections cap of 8, reads are concurrent and writes serialize via `_txlock=immediate`. The cron goroutine writes are rare (every hour for GC, daily for reports) so contention is negligible.

**Cron-handler race avoidance:** for high-frequency writes (e.g., bulk import), use `db.Transaction(...)` (which uses `_txlock=immediate` pragma, not `deferred`), so the write lock is held for the whole transaction. The cron's writes happen between HTTP requests due to the busy timeout.

**Critical anti-pattern:** don't share a `*gorm.DB` across goroutines for writes without internal mutexing — GORM's `*gorm.DB` is NOT safe for concurrent writes through the same connection, but WAL + the connection pool handle this correctly as long as each goroutine calls `db.WithContext(ctx).Transaction(...)` (which borrows a fresh connection).

### Pattern 5: SSE for Bulk-Import Progress

**The bulk-import flow:**
1. Client `POST /api/v1/import/material` (multipart) → returns `import_id` immediately.
2. Server spawns a goroutine that processes rows in batches.
3. Client subscribes to `GET /api/v1/import/{id}/events` (SSE) and watches progress.
4. On reconnect, client sends `Last-Event-ID` header; server resumes from that point.

**Hub pattern** (registered/unregistered channels):

```go
// internal/sse/hub.go
package sse

import "sync"

type Event struct {
    ID    string `json:"id"`
    Event string `json:"event"`
    Data  any    `json:"data"`
}

type subscription struct {
    id    string
    ch    chan Event
    lastID int64
}

type Hub struct {
    mu   sync.RWMutex
    subs map[string][]*subscription   // import_id -> subscribers
    register, unregister chan *subscription
    broadcast chan broadcastReq
}

type broadcastReq struct {
    importID string
    event Event
}

func NewHub() *Hub {
    return &Hub{
        subs: map[string][]*subscription{},
        register:  make(chan *subscription, 16),
        unregister: make(chan *subscription, 16),
        broadcast: make(chan broadcastReq, 64),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case s := <-h.register:
            h.mu.Lock(); h.subs[s.id] = append(h.subs[s.id], s); h.mu.Unlock()
        case s := <-h.unregister:
            h.mu.Lock(); /* remove s */; h.mu.Unlock()
        case b := <-h.broadcast:
            h.mu.RLock()
            for _, s := range h.subs[b.importID] {
                select { case s.ch <- b.event: default: }
            }
            h.mu.RUnlock()
        }
    }
}

func (h *Hub) Subscribe(importID string, lastID int64) (<-chan Event, func()) {
    s := &subscription{id: importID, ch: make(chan Event, 8), lastID: lastID}
    h.register <- s
    return s.ch, func() { h.unregister <- s }
}
```

**Gin handler** (verified against Gin docs / Context7):

```go
// internal/handler/import.go
func (a *API) ImportEvents(c *gin.Context) {
    importID := c.Param("id")
    lastID, _ := strconv.ParseInt(c.GetHeader("Last-Event-ID"), 10, 64)

    c.Writer.Header().Set("Content-Type", "text/event-stream")
    c.Writer.Header().Set("Cache-Control", "no-cache")
    c.Writer.Header().Set("Connection", "keep-alive")
    c.Writer.Header().Set("X-Accel-Buffering", "no") // critical for nginx fronts

    flusher, ok := c.Writer.(http.Flusher)
    if !ok { c.String(500, "streaming unsupported"); return }

    ch, cancel := a.Deps.SSEHub.Subscribe(importID, lastID)
    defer cancel()

    // Heartbeat keeps connection alive across proxies
    ping := time.NewTicker(15 * time.Second)
    defer ping.Stop()

    var id int64 = lastID
    for {
        select {
        case <-c.Request.Context().Done():
            return
        case <-ping.C:
            fmt.Fprintf(c.Writer, ": ping\n\n")
            flusher.Flush()
        case ev, ok := <-ch:
            if !ok { return }
            id++
            data, _ := json.Marshal(ev.Data)
            fmt.Fprintf(c.Writer, "id: %d\nevent: %s\ndata: %s\n\n", id, ev.Event, data)
            flusher.Flush()
        }
    }
}
```

**Worker side** (publishes):

```go
// internal/service/import/service.go
func (s *Service) RunMaterialImport(ctx context.Context, importID string, file io.Reader) {
    rows := excelize.NewStreamReader(file)
    total := s.estimatedRowCount(importID) // optional pre-count
    processed := 0
    batch := make([]model.Material, 0, 500)

    for rows.Next() {
        // ... parse row, build Material
        batch = append(batch, m)
        if len(batch) == 500 {
            s.db.WithContext(ctx).Create(&batch)
            processed += len(batch)
            batch = batch[:0]
            s.Hub.Publish(importID, sse.Event{
                Event: "progress",
                Data:  map[string]any{"processed": processed, "total": total, "pct": pct},
            })
        }
    }
    // ... flush remainder, publish "done" event
}
```

**Anti-patterns:**
- Using `c.SSEvent("name", data)` per row is fine for low freq, but it does not auto-flush — still need `flusher.Flush()`. Gin docs example shows both.
- Skipping `X-Accel-Buffering: no` — nginx buffers SSE and the progress bar freezes.
- Holding a connection open without heartbeats — corporate proxies (5-min idle timeout) silently drop the connection.
- Calling `flusher.Flush()` without writing a newline-bounded event — buffered chunks won't reach the client.

### Pattern 6: Scheduler Integration

```go
// internal/scheduler/scheduler.go
package scheduler

import (
    "context"
    "github.com/robfig/cron/v3"
    "gorm.io/gorm"
)

type Scheduler struct {
    c   *cron.Cron
    db  *gorm.DB
    log func(string, ...any)
}

func New(db *gorm.DB) *Scheduler {
    return &Scheduler{
        c: cron.New(cron.WithSeconds(), cron.WithChain(cron.SkipIfStillRunning)),
        db: db,
    }
}

func (s *Scheduler) Start() {
    // Built-in jobs — register every minute check
    s.c.AddFunc("@every 1m", s.runDueJobs)
    s.c.Start()
}

func (s *Scheduler) Stop() { s.c.Stop() }

func (s *Scheduler) runDueJobs() {
    var due []model.ScheduleJob
    s.db.Where("enabled = ? AND (next_run_at IS NULL OR next_run_at <= ?)",
        true, time.Now()).Find(&due)
    for _, j := range due {
        // Re-parse j.CronExpr, add to cron if not present, OR run directly
        s.execute(j)
    }
}

func (s *Scheduler) execute(j model.ScheduleJob) {
    log := model.ScheduleLog{JobID: j.ID, StartedAt: time.Now(), Status: "running"}
    s.db.Create(&log)
    defer func() {
        log.FinishedAt = time.Now()
        if r := recover(); r != nil { log.Status = "failed"; log.Message = fmt.Sprintf("panic: %v", r) }
        s.db.Save(&log)
        s.db.Model(&model.ScheduleJob{}).Where("id = ?", j.ID).
            Updates(map[string]any{"last_run_at": time.Now(), "next_run_at": cron.NextFromString(j.CronExpr)})
    }()

    switch j.JobType {
    case "cleanup_attachments":   /* delete temp > 24h */
    case "report_batch":          /* auto-generate for completed batches */
    case "sync_erp":              /* mock sync */
    }
}
```

**Why `@every 1m` + DB scan, not per-job cron entries:** SQLite-friendly restart semantics — schedule changes persisted in DB take effect after one cycle, no need to dynamically re-register cron entries. For 16 人日 MVP, this is the simplest correct pattern.

## 4. Data Flow

### Request Flow (HTTP)

```
Browser
  │ GET /api/v1/board/123
  ▼
Gin Router
  │ request-id mw → CORS → Recovery
  ▼
JWT Middleware                     (parses Bearer; injects userID into ctx)
  ▼
RBAC Middleware                    (reject if missing permission code)
  ▼
Handler API.MoveCard               (binds JSON, calls Service)
  ▼
Service BoardSvc.MoveCard          (Transaction(); business rules)
  ▼
GORM → glebarez/sqlite (WAL)
  ▼
data.db (+ data.db-wal, data.db-shm)
  │
  ▼ (back up)
Service → Handler → JSON Response
```

### SPA Fallback Flow

```
Browser GET /batches/5/tasks/42
  │ not matched in /api/v1/*, /swagger, /assets, /uploads
  ▼
Gin NoRoute
  │ checks: NOT /api/* → reads index.html from embed.FS
  ▼
Returns 200 text/html index.html
  │
  ▼
Vue Router takes over → /batches/5/tasks/42 → TaskView.vue
  │ which calls /api/v1/tasks/42 → JSON
```

### Bulk-Import Flow

```
POST /api/v1/import/material (multipart)
  │ → 202 Accepted { import_id: "imp-…", sse_url: "/api/v1/import/imp-…/events" }
  ▼
go svc.ImportSvc.RunMaterialImport(ctx, importID, body)
  │ parse → batch every 500 rows → tx.Commit → Hub.Publish("progress")
  │
  ▼
GET /api/v1/import/imp-…/events (SSE)
  │ subscribe → flusher.Flush on each event → progress bar updates
```

### Scheduler Flow

```
robfig/cron @every 1m
  ▼
Scheduler.runDueJobs() → SELECT * FROM schedule_jobs WHERE next_run_at <= now
  ▼
For each due job: insert ScheduleLog (status=running) → execute → update Log + Job.next_run_at
```

## 5. Component Boundaries

| Component | Responsibility | Talks To | Does NOT Talk To |
|-----------|---------------|----------|------------------|
| `cmd/server` | composition root, wires deps | `internal/db`, `service`, `handler`, `scheduler`, `sse` | business logic |
| `internal/config` | env loading (DSN, JWT, port) | os/env | DB, HTTP |
| `internal/db` | connection, AutoMigrate, seed | GORM, model | gin, services |
| `internal/model` | GORM entities (structs only) | GORM tags | any other code |
| `internal/service` | business logic, transactional | GORM, other services, `sse.Hub` | gin, http, embed |
| `internal/handler` | HTTP request/response shaping | services, gin, middleware | GORM (direct, no service bypass) |
| `internal/middleware` | JWT parse, RBAC check, recovery | gin, model (for user lookup) | business logic |
| `internal/scheduler` | cron driver, job registry | GORM, services (for jobs) | gin, SSE |
| `internal/sse` | pub/sub hub for progress events | channel-only API | GORM, gin |
| `internal/report` | template render + PDF/Excel export | services, html/template, excelize | gin |
| `internal/web` | embed.FS wrapper, dist root | `embed` | anything else |
| `web/*` (Vue SPA) | UI, state, routing | `internal/handler` via fetch + Vite proxy in dev | — |

## 6. Build Order — Vertical MVP Slicing

**Constraint:** every phase must produce a demoable end-to-end slice (DB + API + UI). No horizontal layers.

### Phase dependency graph

```
    ┌──────────────┐
    │ Phase 1 FOUND │  ← blocks everything
    │ D1-D2         │
    └──────┬────────┘
           │
    ┌──────▼─────────┐        ┌────────────────────┐
    │ Phase 2 BOARD  │        │ Phase 4 MATERIALS  │  ← parallel-safe
    │ D3-D4          │        │ D6-D9 (attachments │
    │                │        │  + material + alt)  │
    └──────┬─────────┘        └─────────┬──────────┘
           │                            │
    ┌──────▼─────────┐                  │
    │ Phase 3 TEST    │  ← needs BOARD  │ (block on attachment GC)
    │ D5              │   (Task entity) │
    └──────┬─────────┘                  │
           │                            │
    ┌──────▼─────────┐                  │
    │ Phase 5 NCR/8D  │ ← needs TEST    │  ← can start after Phase 4
    │ D10-D11         │  (source_record)│
    └──────┬─────────┘                  │
           │                            │
    ┌──────▼─────────┐  ┌───────────────▼───────┐
    │ Phase 6 RPT/SCH │  │ Phase 6 RPT/SCHED     │ ← needs NCR (report data)
    │ D12-D14         │  │ can begin scheduler   │
    │  + bulk import  │  │ + import scaffold     │
    │                 │  │ as soon as Phase 1    │
    │                 │  │ hands it the schema   │
    └──────┬─────────┘  └───────────────────────┘
           │
    ┌──────▼─────────┐
    │ Phase 7 REPORT  │ ← needs NCR + Materials
    │ D15-D16         │
    │  + problem lib  │
    │  + service tests│
    └─────────────────┘
```

### Phase breakdown (5-line summary each)

| Phase | Slice to ship | End-to-end demo |
|-------|--------------|-----------------|
| **1. 地基 (D1-D2)** | embed + Gin + SPA fallback + GORM + SQLite (WAL) + JWT + RBAC + Product/Batch CRUD + Swagger | Login → create product → create batch → list on dashboard |
| **2. 看板 (D3-D4)** | BoardColumn + TestTask + drag-drop + optimistic update + block + WIP + delete-migrate | Open batch → board → drag card across columns → block/unblock |
| **3. 检验表单 (D5)** | TestParam + TestRecord+Items + auto OK/NG + multi-row validation + master/detail/attachment tx | Open task → fill test form → submit → see OK/NG tags |
| **4. 物料库 (D6-D9)** | Attachment (polymorphic, temp→confirmed, GC) + Material catalog + virtual scroll + column presets + filter DSL + supplier graph | Open material page → toggle columns → filter by EOL → see supplier graph |
| **5. NCR/8D (D10-D11)** | NCR + 8D steps + state machine + fishbone SVG + 5M1E + 5Why | NG row → click "生成异常单" → 8D wizard → fishbone → close |
| **6. 报告/调度 (D12-D14)** | Report template + render + PDF/Excel + cron scheduler + SSE bulk import + mock ERP | Open batch → generate report → export PDF; trigger import → progress bar |
| **7. 报表收尾 (D15-D16)** | Pareto chart + NG trend + 5M1E distribution + problem library + service-layer tests + cross-compile + README | Dashboard → Pareto → drill into NCR → problem library shows similar cases |

### Parallel-safe boundaries

- **Phase 1 → Phase 4 (Materials)** can start as soon as Phase 1's `db.AutoMigrate` includes material schema. Materials don't depend on board/test/NCR.
- **Phase 1 → Phase 6 (Scheduler skeleton)** — the scheduler infrastructure (cron driver + ScheduleJob/Log tables + management UI) can land as soon as ScheduleJob/Log are in the schema. The actual jobs (cleanup_attachments, report_batch, sync_erp) plug in later.
- **Phase 4 (attachment GC) ↔ Phase 6 (cron cleanup_attachments)** — two engineers can split: one builds attachment upload/orphan lifecycle, the other wires the cron job that calls it. The contract is `service.AttachmentService.GCOlderThan(24*time.Hour) error`.

### Risky dependencies (require sequential)

- **Phase 3 → Phase 5**: NCR's `source_record_id` references TestRecord. Without test records, NCR creation UI has no entry point.
- **Phase 5 → Phase 7 reports**: NCR data is the source for Pareto / 5M1E distribution. Fishbone needs a real `NcrCause` table.
- **Phase 6's `report_batch` job → Phase 5**: auto-report pulls NCR + test records. Without NCR, the report template renders empty.

## 7. Anti-Patterns to Avoid

### Anti-Pattern 1: Route ordering inverted
**What people do:** register `r.NoRoute(spaServe)` before `/api/v1/*` — Gin silently matches the catch-all first.
**Why bad:** API calls return HTML, Vue tries to parse as JSON → silent failures.
**Do this instead:** Always order: API → Swagger → /uploads → /assets → NoRoute. Add `if strings.HasPrefix(path, "/api/") { writeJSON 404 }` guard inside NoRoute as belt-and-suspenders.

### Anti-Pattern 2: Service layer imports Gin's `*gin.Context`
**What people do:** `func (s *Service) MoveCard(c *gin.Context, ...) error` — passes gin.Context down.
**Why bad:** cannot unit-test without spinning up an HTTP recorder; service layer is no longer pure Go.
**Do this instead:** service accepts `context.Context` (stdlib) and plain Go types. Handler does `s.Svc.MoveCard(c.Request.Context(), req...)`. Add CI grep check.

### Anti-Pattern 3: GORM `tx` vs `db` mix-up
**What people do:** in `db.Transaction(func(tx *gorm.DB) error { s.db.Create(&x); tx.Create(&y) })`.
**Why bad:** `s.db.Create(&x)` writes outside the transaction → broken atomicity → "master-detail succeeds but attachment fails" silent corruption.
**Do this instead:** in transaction callbacks, **every** write goes through `tx`. Service struct holds `db *gorm.DB` for outside-transaction reads; passes `tx` down to all sub-helpers inside a transaction.

### Anti-Pattern 4: `c.JSON` inside a transaction-callback error path
**What people do:** `return ErrLocked` then handler checks `errors.Is(err, ErrLocked)` and writes 409.
**Why bad:** fine — but the trap is `c.JSON(500, err)` directly from service. Services must not know HTTP.
**Do this instead:** define sentinel errors in service package (`var ErrCardBlocked = errors.New("card blocked")`), handler maps them to HTTP codes via a central `writeError(c, err)`.

### Anti-Pattern 5: SQLite without WAL + busy_timeout
**What people do:** `sqlite.Open("data.db")` — uses default DELETE journal mode + 0 busy_timeout.
**Why bad:** cron goroutine writes + HTTP handlers → `SQLITE_BUSY` errors within 10ms of any concurrent write.
**Do this instead:** use the DSN shown in §Pattern 4. WAL + busy_timeout + immediate txlock is the verified-working combination for mixed workloads.

### Anti-Pattern 6: GORM `polymorphic:` tag for `biz_type+biz_id`
**What people do:** `gorm:"polymorphic:Owner"` thinking it gives polymorphic FK.
**Why bad:** GORM's polymorphic generates `_type + _id` column pair and one polymorphic value per association. Multi-table polymorphic doesn't work — you'll either rename columns or fight the tag.
**Do this instead:** flat table with `biz_type string + biz_id uint + composite index`. App-level FK enforcement.

### Anti-Pattern 7: Embedding working tree without `all:`
**What people do:** `//go:embed web/dist` on a fresh checkout where `web/dist` doesn't exist yet.
**Why bad:** build fails with `pattern web/dist: no matching files found`.
**Do this instead:** `//go:embed all:web/dist` — `all:` prefix ensures an empty FS is embedded instead of erroring. Add a `make web-build` target that runs before `go build`.

### Anti-Pattern 8: SSE without `X-Accel-Buffering: no`
**What people do:** ship SSE handler; behind nginx-ingress the progress bar freezes for 30+ seconds.
**Why bad:** nginx buffers responses by default; SSE waits for buffer flush.
**Do this instead:** always set `X-Accel-Buffering: no` on `text/event-stream` responses; document in deployment README.

### Anti-Pattern 9: Direct service-instantiation in tests
**What people do:** `service := NewService(db); err := service.X()` writing to the real DB.
**Why bad:** tests are not unit tests; they require running DB.
**Do this instead:** define service as interface (`BoardService interface { ... }`); in tests use a stub or `sqlmock` against `db *gorm.DB` with `glebarez/sqlite` `file::memory:?cache=shared`. For pure-Go SQLite, in-memory tests run in milliseconds.

### Anti-Pattern 10: GORM `AutoMigrate` in production without strategy
**What people do:** `db.AutoMigrate(&Model{})` on every boot, even in production.
**Why bad:** AutoMigrate adds columns but never drops them; over time schema drifts, `DROP COLUMN` not supported in older SQLite.
**Do this instead:** acceptable for MVP, but document that migrations become a real tool (golang-migrate, atlas) when complexity warrants. For 16 人日 / solo project, AutoMigrate is the right call.

## 8. Scalability Considerations

This is a 演示项目 MVP, not a SaaS — the design optimizes for the 16 人日 timeline and the "讲深度" narrative. If you somehow needed to scale:

| Scale | Architecture Adjustments |
|-------|--------------------------|
| Single user, demo day | The design as-is. SQLite, single binary, WAL — works. |
| 10 users (one factory line) | Still works. SQLite WAL handles hundreds of concurrent reads. |
| 100 users (one factory) | Stop using SQLite for writes; switch Dialector to MySQL. Code change = 1 line + change `Open()` to use `mysql.Open(dsn)`. |
| 1000+ users (multi-site) | Not in scope. Would need Postgres, separate scheduler pod, and a real file storage (S3) for attachments. |

### Scaling priorities
1. **First bottleneck:** SQLite write lock during bulk import + concurrent HTTP writes. Mitigation: WAL + busy_timeout already gives 5s grace. Beyond that, batch import in off-peak.
2. **Second bottleneck:** attachment file storage on local disk. Mitigation: today, just disk. Tomorrow, swap `internal/upload` to a storage interface backed by S3.
3. **Third bottleneck:** embed.FS grows the binary. Mitigation: split `web/dist` into a separate download, or use `//go:embed` with compression. Out of scope for MVP.

## 9. Integration Points

| Boundary | Communication | Notes |
|----------|---------------|-------|
| Vite dev server → Go API | HTTP proxy in `vite.config.ts` → `http://localhost:8080` | Same-origin cookies, no CORS. |
| Vue SPA → Gin API | `fetch` with `credentials: 'include'` + JWT in `Authorization` header | Prefer header over cookie to avoid CSRF complexity. |
| Scheduler → Services | Function calls within the same process | All shared `*gorm.DB` via `deps`. |
| Bulk-import worker → SSE Hub | Channel call to `sse.Hub.Publish(importID, event)` | Non-blocking; worker continues regardless of subscriber count. |
| SSE Handler → Gin | `c.Writer.(http.Flusher)` + `fmt.Fprintf` | Direct response stream. |
| Attachment storage → HTTP | `r.Static("/uploads", "./uploads")` | Path-not-traversal guards in service layer. |
| Mock ERP/MES | `client.CallFake(endpoint)` in `internal/mock` | No real network; sync logs record what *would* have been sent. |

### External Services (within scope of "fake ERP/MES")

| Service | Integration Pattern | Notes |
|---------|---------------------|-------|
| Mock ERP | `internal/mock/erp.go` returns canned JSON with random latency | Pluggable via `SyncConfig` table. |
| Mock MES | Same pattern, different endpoint prefix | |

## 10. Concrete Scaffolding Decisions (informs roadmap)

These are the architectural commitments that the **first phase must establish** so subsequent phases can build on solid ground:

1. **One `internal/service` interface per business domain** — locked at Phase 1.
2. **Central `writeError(c, err)` mapping** — handler-level; sentinel errors in service.
3. **SQLite DSN with all 5 pragmas** — locked at Phase 1.
4. **Route order: API → Swagger → Uploads → Assets → NoRoute SPA** — locked at Phase 1.
5. **`sse.Hub` started in `main.go`** — empty subscribers, all phases may use it.
6. **`scheduler.New(db).Start()` in `main.go`** — empty job list, populated by Phase 6.
7. **`slog` (Go 1.24 stdlib) for structured logging** — replaces `logrus` or `zap`; zero dependency.
8. **`golang-jwt/jwt/v5` with HS256 + 24h expiry** — locked at Phase 1.

## Sources

- [Gin Static Files Documentation](https://gin-gonic.com/en/docs/faq) — `Static` / `StaticFS` / `StaticFile` patterns
- [Gin HTML Rendering with embed](https://gin-gonic.com/en/docs/rendering/html-rendering) — `LoadHTMLFS` + `fs.Sub` patterns
- [Gin SSE Examples](https://gin-gonic.com/en/docs/examples/server-sent-events/) — `c.SSEvent` + `c.Stream` reference
- [GORM Transactions API](https://github.com/go-gorm/gorm/blob/master/_autodocs/api-reference/transactions.md) — `db.Transaction` callback semantics
- [GORM AutoMigrate API](https://github.com/go-gorm/gorm/blob/master/_autodocs/api-reference/migrations.md) — schema migration behavior
- [glebarez/sqlite README](https://github.com/glebarez/sqlite/blob/master/README.md) — pure-Go driver, no cgo
- [modernc.org/sqlite DSN configuration](https://gitlab.com/cznic/sqlite/-/blob/master/_autodocs/configuration.md) — verified `_journal_mode=WAL`, `_busy_timeout`, `_foreign_keys`, `_synchronous=NORMAL`, `_txlock=immediate` pragmas
- [robfig/cron v3](https://pkg.go.dev/github.com/robfig/cron/v3) — scheduler goroutine semantics, `Cron.Stop()` returns context
- Project design doc: `docs/plans/2026-08-08-mfg-test-platform-design.md` — authoritative architecture and data model
