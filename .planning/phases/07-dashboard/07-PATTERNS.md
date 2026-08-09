# Phase 7: Dashboard - Pattern Map

**Mapped:** 2026-08-09
**Files analyzed:** 33 (new + modified)
**Analogs found:** 33 / 33 (all have at least one role-match analog; primary Phase 4 material subpackage + Phase 5 NCR + Phase 4 ECharts precedent)

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/service/analytics/service.go` | service (struct + AnalyticsFilter + time-range mapper) | CRUD (read-only aggregations) | `internal/service/material/service.go` | exact (subpackage mirror) |
| `internal/service/analytics/pareto.go` | service aggregation | SQL GROUP BY + Go-side cum % | `internal/service/material/graph.go` | role-match (service aggregation) |
| `internal/service/analytics/pareto_test.go` | test | unit | `internal/service/material/service_test.go` | exact (in-memory SQLite + adminActor pattern) |
| `internal/service/analytics/trend.go` | service aggregation | SQL GROUP BY DATE | `internal/service/material/graph.go` | role-match |
| `internal/service/analytics/trend_test.go` | test | unit | `internal/service/material/service_test.go` | exact |
| `internal/service/analytics/five_m_one_e.go` | service aggregation | SQL WHERE is_root=true GROUP BY | `internal/service/material/graph.go` | role-match |
| `internal/service/analytics/five_m_one_e_test.go` | test | unit | `internal/service/material/service_test.go` | exact |
| `internal/service/analytics/stage.go` | service aggregation | SQL GROUP BY is_terminal | `internal/service/material/graph.go` | role-match |
| `internal/service/analytics/stage_test.go` | test | unit | `internal/service/material/service_test.go` | exact |
| `internal/service/analytics/library.go` | service (LIKE search) | SQL WHERE LIKE %kw% over 3 cols | `internal/service/material/service.go:ListWithDSL` | role-match (filter + WHERE) |
| `internal/service/analytics/library_test.go` | test | unit | `internal/service/material/service_test.go` | exact |
| `internal/service/analytics/errors.go` | service errors sentinel | sentinel re-export | `internal/service/ncr/errors.go` | exact (Code re-export pattern) |
| `internal/handler/analytics.go` | handler | request-response (5 GETs) | `internal/handler/material.go` | exact (5 GETs same shape) |
| `internal/handler/router.go` (MODIFY) | router | append `/api/v1/analytics/*` + `/api/v1/library/*` | `internal/handler/router.go:131-176` (materials group) | exact (append-only in v1 group) |
| `internal/handler/api.go` (MODIFY) | API aggregate | append `Analytics *analytics.Service` | `internal/handler/api.go:42` (Material field) | exact (append-only) |
| `cmd/server/main.go` (MODIFY) | main wiring | append `analyticsSvc := analytics.NewService(gdb)` | `cmd/server/main.go:96` (materialSvc) | exact (append-only) |
| `internal/model/rbac.go` (MODIFY) | rbac constants | append PermAnalyticsRead + PermLibraryRead + AllPermCodes + RolePermissionMatrix | `internal/model/rbac.go:44-51` (Phase 5 NCR perms) | exact (append-only) |
| `internal/service/errors.go` (MODIFY) | service errors | append CodeAnalytics* sentinels (start at 10070) | `internal/service/errors.go:42-53` (Phase 5 NCR codes) | exact (append-only) |
| `internal/db/seed.go` (MODIFY) | seed data | append NCR#3 closed spec + seedProblemLibraryForNcr3 | `internal/db/seed.go:1246-1273` (seedNcrSpecs) | exact (append-only seed spec) |
| `scripts/check_no_net_http.sh` | CI gate | grep `internal/service/...` for net/http | `scripts/check_layering.sh` | exact (mirror) |
| `Makefile` (MODIFY) | build pipeline | D-09/D-10: build→release, build-dev, verify, check-no-net-http | `Makefile:92-95` (existing build) | exact (modify in-place) |
| `README.md` (MODIFY) | documentation | append 6 sections (架构图 / 已锁决策 / 一键启动 / 部署 / 演示三走 / Phase 6 状态) | `README.md:1-60` (existing Phase 1 README) | exact (append-only) |
| `web/src/types/analytics.ts` | types (DTO) | DTO definitions | `web/src/api/ncr.ts` (NCR_CODES pattern) | exact (snake_case DTOs) |
| `web/src/api/analytics.ts` | api wrappers | axios GET wrappers | `web/src/api/material.ts` | exact (typed wrapper pattern) |
| `web/src/stores/analytics.ts` | Pinia store | reactive filter + 4 charts + library | `web/src/stores/ncr.ts` + `web/src/stores/material.ts` | role-match (filter watch pattern) |
| `web/src/views/AnalyticsView.vue` | view (page) | filter bar + 2×2 grid + library search | `web/src/views/NcrListView.vue` + `web/src/views/MaterialListView.vue` | role-match (toolbar + table) |
| `web/src/components/analytics/AnalyticsFilterBar.vue` | component | filter UI (3 dropdowns) | `web/src/views/NcrListView.vue` filter row | role-match (el-select pattern) |
| `web/src/components/analytics/ParetoChart.vue` | component (ECharts) | bar+line dual-axis + click→router | `web/src/components/material/MaterialRelationshipGraph.vue` | exact (ECharts tree-shake + dispose) |
| `web/src/components/analytics/TrendChart.vue` | component (ECharts) | line chart by date | (same ECharts pattern) | exact |
| `web/src/components/analytics/FiveMOneEChart.vue` | component (ECharts) | pie chart | (same ECharts pattern) | exact |
| `web/src/components/analytics/StageChart.vue` | component (ECharts) | bar chart | (same ECharts pattern) | exact |
| `web/src/components/analytics/LibrarySearch.vue` | component | input + el-table result list | `web/src/views/NcrListView.vue` table | role-match (el-table + filters) |
| `web/src/styles/_echarts-theme.ts` (MODIFY) | ECharts theme | extend with BarChart/LineChart/PieChart | `web/src/styles/_echarts-theme.ts:6-11` (existing GraphChart use) | exact (append to use array) |
| `web/src/router/index.ts` (MODIFY) | router | append `/analytics` route | `web/src/router/index.ts:102-119` (Phase 5 NCR routes) | exact (append-only) |
| `web/src/views/LayoutView.vue` (MODIFY) | nav menu | append「质量分析」entry | `web/src/views/LayoutView.vue:9-19` (existing menus) | exact (append-only) |
| `web/src/views/NcrListView.vue` (MODIFY) | NCR list banner | append `el-alert` when `route.query.from==='analytics'` | (D-04 inject point; existing file is the analog itself) | exact (in-place patch) |

---

## Pattern Assignments

### `internal/service/analytics/service.go` (service, CRUD read-only)

**Analog:** `internal/service/material/service.go` (lines 18-27)

**Service struct + NewService pattern** (verbatim mirror):
```go
// internal/service/material/service.go:18-27
type Service struct {
    DB *gorm.DB
}

// NewService 构造 Service。
func NewService(db *gorm.DB) *Service {
    return &Service{DB: db}
}
```

**Key conventions to preserve:**
- Service struct: `DB *gorm.DB` field + `NewService(db)` constructor — 1:1 mirror.
- Service MUST NOT import `gin` or `net/http` (Phase 1 invariant #4; new `scripts/check_no_net_http.sh` will fail CI).
- Perm check is **inline per method**: `if !a.HasPerm(model.PermFooRead) { return nil, service.ErrForbidden }` — not extracted to helper (Phase 4 convention).
- Errors return `service.ErrForbidden` / `service.BusinessError{Code,Msg}` — never import gin/net/http to map HTTP status.
- Filter struct (`AnalyticsFilter`) lives in the analytics package as exported; `BuildFilter` exported factory called by handler.

**Deviations from analog:** none for the struct skeleton. AnalyticsFilter is a struct of *uint pointers + *time.Time (no DSL expr; time_range string maps to `since`).

---

### `internal/service/analytics/pareto.go` (service aggregation, SQL GROUP BY)

**Analog:** `internal/service/material/graph.go` (lines 50-138, AggregateGraph BFS + perm check)

**Perm-check + GROUP BY skeleton** (mirror lines 50-70):
```go
// internal/service/material/graph.go:50-69
func (s *Service) AggregateGraph(ctx context.Context, a actor.Actor, centerID uint, depth uint) ([]GraphNode, []GraphEdge, error) {
    if !a.HasPerm(model.PermMaterialRead) {
        return nil, nil, service.ErrForbidden
    }
    // depth 收敛（T-DOS 缓解）
    switch {
    case depth < 1:
        depth = 2 // 默认
    case depth > 3:
        depth = 3 // max
    }
    var center model.Material
    if err := s.DB.WithContext(ctx).First(&center, centerID).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, nil, service.ErrNotFound
        }
        return nil, nil, fmt.Errorf("lookup center material: %w", err)
    }
    ...
}
```

**GORM GROUP BY aggregation pattern** (applyNcrScope + Scan):
```go
// Mirror of material graph.go but using Table("ncrs") + Select + Group + Order + Scan
q := s.DB.WithContext(ctx).Table("ncrs").
    Select("defect_code AS code, COUNT(*) AS count").
    Where("defect_code <> ''").
    Group("defect_code").
    Order("count DESC, code ASC")
q = filter.applyNcrScope(q)

type rawRow struct { Code string; Count int64 }
var rows []rawRow
if err := q.Scan(&rows).Error; err != nil { return nil, fmt.Errorf(...) }
```

**Key conventions to preserve:**
- `s.DB.WithContext(ctx).Table("...").Select(...).Group(...).Order(...).Scan(&rows)` — raw SQL aggregation shape.
- Inline perm check + `fmt.Errorf("aggregate pareto: %w", err)` wrapping.
- Empty result returns `[]ParetoPoint{}` (not nil) to keep JSON `[]` on the wire.

**Deviations from analog:**
- No BFS recursion; pure SQL aggregation.
- Cumulative % + 80% mark computed in Go after Scan (avoid SQL window function portability issue across SQLite/MySQL/Postgres).
- `applyNcrScope` is a helper on `AnalyticsFilter` (not a service method).

---

### `internal/service/analytics/trend.go` (service aggregation, GROUP BY DATE)

**Analog:** `internal/service/material/graph.go` (lines 50-138, same perm-check + Table+Select+Group pattern)

**Skeleton** (mirror perm check + GORM aggregation):
```go
// Perm-check (mirror material graph.go:51-54):
if !a.HasPerm(model.PermAnalyticsRead) {
    return nil, service.ErrForbidden
}

// Two separate aggregations merged in Go (SQLite UNION+GROUP BY awkward):
ngQ := s.DB.WithContext(ctx).Table("test_record_items").
    Joins("JOIN test_records ON test_records.id = test_record_items.record_id").
    Joins("JOIN batches ON batches.id = test_records.batch_id").
    Where("test_record_items.judgement = ?", model.JudgementNG).
    Select("strftime('%Y-%m-%d', test_records.tested_at) AS date, COUNT(*) AS ng_count")
// ... totalQ similar ...
// Merge via map[string]*rawRow then sort
```

**Key conventions to preserve:**
- Same `s.DB.WithContext(ctx).Table(...).Joins(...).Select(...).Group(...).Scan(&rows)` pattern.
- Use `strftime('%Y-%m-%d', tested_at)` for date bucketing (SQLite-compatible; matches Phase 4 conventions).
- Empty batch returns `[]TrendPoint{}` (no panic).

**Deviations:** joins through `test_records`/`batches` instead of single-table scan; filter applied to BOTH sub-queries (NG + total).

---

### `internal/service/analytics/five_m_one_e.go` (service aggregation, WHERE is_root)

**Analog:** `internal/service/material/graph.go` (same structure; new addition)

**Skeleton** (mirror perm check + GORM aggregation):
```go
if !a.HasPerm(model.PermAnalyticsRead) {
    return nil, service.ErrForbidden
}

q := s.DB.WithContext(ctx).Table("ncr_causes").
    Joins("JOIN ncrs ON ncrs.id = ncr_causes.ncr_id").
    Where("ncr_causes.is_root = ?", true).
    Where("ncr_causes.category <> ''").
    Group("ncr_causes.category").
    Select("ncr_causes.category AS category, COUNT(*) AS count")
q = filter.applyNcrScope(q)
```

**Always-return-6-categories pattern** (new, not in analog):
```go
seen := map[string]int64{}
for _, r := range rows { seen[r.Category] = r.Count }
out := make([]CauseBucket, 0, len(model.AllCauseCategories))
for _, cat := range model.AllCauseCategories {
    out = append(out, CauseBucket{Category: string(cat), Count: seen[string(cat)]})
}
return out, nil
```

**Key conventions to preserve:**
- Same `Table + Joins + Where + Group + Select + Scan` shape.
- Returns **all 6 categories** even with count=0 (so pie chart renders full ring).

**Deviations:**
- Hard-codes `WHERE is_root = true` (D-05 semantic: "根因集中在哪里" not "调查投入").
- Need to define `model.AllCauseCategories` slice (does not exist yet; should be added in `internal/model/ncr.go` or in `internal/service/analytics/service.go`).

---

### `internal/service/analytics/stage.go` (service aggregation, GROUP BY is_terminal)

**Analog:** `internal/service/material/graph.go` (same perm + GROUP BY pattern)

**Skeleton** (mirror perm check):
```go
if !a.HasPerm(model.PermAnalyticsRead) {
    return nil, service.ErrForbidden
}

q := s.DB.WithContext(ctx).Table("test_tasks").
    Joins("JOIN board_columns ON board_columns.id = test_tasks.column_id").
    Joins("JOIN batches ON batches.id = test_tasks.batch_id").
    Group("board_columns.is_terminal").
    Select("board_columns.is_terminal AS is_terminal, COUNT(*) AS count")
```

**Always-return-2-buckets pattern**:
```go
out := []StageBucket{
    {Terminal: false, Label: "进行中", Count: 0},
    {Terminal: true, Label: "已完结", Count: 0},
}
for _, r := range rows {
    if r.IsTerminal { out[1].Count = r.Count } else { out[0].Count = r.Count }
}
return out, nil
```

**Key conventions to preserve:**
- GROUP BY `board_columns.is_terminal` (semantic flag, not column name — Phase 1 invariant #3: column rename won't break chart).
- Returns both buckets (false/true) even with count=0.

**Deviations:** none — pure mirror with always-return-2-buckets wrapper.

---

### `internal/service/analytics/library.go` (service LIKE search)

**Analog:** `internal/service/material/service.go:ListWithDSL` (lines 179-212 — filter + WHERE pattern)

**Skeleton** (mirror ListWithDSL structure with simpler LIKE WHERE):
```go
func (s *Service) SearchLibrary(ctx context.Context, a actor.Actor, filter AnalyticsFilter, kw string) ([]LibraryEntry, error) {
    if !a.HasPerm(model.PermLibraryRead) {
        return nil, service.ErrForbidden
    }

    var rows []model.ProblemLibrary
    q := s.DB.WithContext(ctx).Model(&model.ProblemLibrary{}).
        Joins("JOIN ncrs ON ncrs.id = problem_library.ncr_id")

    kw = strings.TrimSpace(kw)
    if kw != "" {
        pattern := "%" + kw + "%"
        q = q.Where(
            "problem_library.defect_code LIKE ? OR problem_library.root_causes_json LIKE ? OR problem_library.pca_summary LIKE ?",
            pattern, pattern, pattern,
        )
    }
    q = filter.applyNcrScope(q)
    if err := q.Order("problem_library.created_at DESC").Limit(50).Find(&rows).Error; err != nil {
        return nil, fmt.Errorf("search library: %w", err)
    }
    // ... map to LibraryEntry DTO, ensure non-nil slice ...
}
```

**Key conventions to preserve:**
- LIKE uses `?` placeholder (no string concat — no SQL injection).
- `strings.TrimSpace(kw)` before LIKE (defensive against accidental whitespace).
- Limit 50 to bound result size.
- Order by `created_at DESC` (most recent first).
- Returns `[]LibraryEntry{}` not nil.

**Deviations:**
- Simpler than DSL: no AST compilation, no FieldMeta whitelist. Single 3-column OR LIKE.
- Different perm: `PermLibraryRead` (new, separate from `PermAnalyticsRead`).

---

### `internal/service/analytics/errors.go` (service errors sentinel)

**Analog:** `internal/service/ncr/errors.go` (lines 7-36 — Code re-export pattern)

**Skeleton** (verbatim mirror):
```go
// internal/service/ncr/errors.go:7-22
var (
    ErrNcrNotFound             = service.ErrNcrNotFound
    ErrNcrInvalidStatus        = service.ErrNcrInvalidStatus
    ...
    ErrNcrTeamMemberExists  = service.ErrConflict
    ErrNcrIcaSegmentInvalid = service.ErrValidation
)

const (
    CodeNcrNotFound             = service.CodeNcrNotFound
    CodeNcrInvalidStatus        = service.CodeNcrInvalidStatus
    ...
)
```

**Append to `internal/service/errors.go`** (lines 42-53 — next free code after Phase 5):
```go
// Phase 7 analytics (D-27 append-only; next free after CodeNcrCauseHasChildren=10064)
CodeAnalyticsEmpty      = 10070
CodeLibrarySearchFailed = 10071
// Phase 5 D-31 reserved 10065-10069 for future NCR use; analytics starts at 10070
```

**Key conventions to preserve:**
- Errors declared as **package-level aliases** re-exporting from `internal/service` (so handler can `errors.Is(err, analytics.ErrFoo)`).
- Code constants are **exported** so handler can reference without string typos.
- Append-only error code allocation (D-27 invariant from Phase 4 + Phase 5).
- Define `ErrAnalyticsEmpty` / `ErrLibrarySearchFailed` sentinels mirroring `ErrNcrXxx` pattern.

**Deviations:** none.

---

### `internal/handler/analytics.go` (handler, 5 GETs)

**Analog:** `internal/handler/material.go` (lines 87-251, 5 Handle* pattern + writeXxxError)

**Perm + param parsing + service call** (mirror HandleListMaterials, lines 99-120):
```go
// internal/handler/material.go:99-120
func (h *API) HandleListMaterials(c *gin.Context) {
    expr := c.Query("expr")
    page, _ := strconv.Atoi(c.Query("page"))
    pageSize, _ := strconv.Atoi(c.Query("page_size"))

    a, _ := middleware.FromGin(c)
    items, total, err := h.Material.ListWithDSL(c.Request.Context(), a, expr, page, pageSize)
    if err != nil {
        writeMaterialError(c, err)
        return
    }
    dtos := make([]materialDTO, len(items))
    for i := range items {
        dtos[i] = toMaterialDTO(&items[i])
    }
    c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
        "items":     dtos,
        "total":     total,
        "page":      page,
        "page_size": pageSize,
    }})
}
```

**writeAnalyticsError** (mirror writeMaterialError, lines 254-270):
```go
// internal/handler/material.go:254-270
func writeMaterialError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, service.ErrCodeExists):
        Fail(c, service.CodeCodeExists, "物料编码已存在")
    case errors.Is(err, service.ErrNotFound):
        HTTPError(c, http.StatusNotFound, "物料不存在")
    case errors.Is(err, service.ErrDSLInvalid):
        Fail(c, service.CodeDSLInvalid, err.Error())
    case errors.Is(err, service.ErrValidation):
        Fail(c, service.CodeValidation, err.Error())
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

**5 analytics handlers** (HandlePareto / HandleTrend / HandleFiveMOneE / HandleStage / HandleLibrarySearch):
```go
func (h *API) HandlePareto(c *gin.Context) {
    productID := parseUintPtr(c.Query("product_id"))
    batchID := parseUintPtr(c.Query("batch_id"))
    since := analytics.ParseTimeRange(c.Query("time_range"))

    a, _ := middleware.FromGin(c)
    points, err := h.Analytics.ParetoByDefect(c.Request.Context(), a,
        analytics.BuildFilter(productID, batchID, since))
    if err != nil {
        writeAnalyticsError(c, err)
        return
    }
    c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
        "points": points,
    }})
}
```

**Key conventions to preserve:**
- Each handler: parse query → `middleware.FromGin(c)` → call service → DTO conversion → `Envelope{0, "ok", data}`.
- `writeAnalyticsError` mirrors `writeMaterialError`: `ErrForbidden` → HTTP 403; `ErrValidation`/`CodeAnalyticsEmpty` → envelope code; unknown → HTTP 500.
- `parseUintPtr` helper at bottom of file (same as material.go `parseUint64Param`).
- DTO structs (paretoPointDTO, trendPointDTO, causeBucketDTO, stageBucketDTO, libraryEntryDTO) mirror material DTOs.
- `@Summary / @Tags / @Security / @Produce / @Param / @Success / @Failure / @Router` swag annotations on each handler.

**Deviations:**
- No POST/PUT/DELETE handlers — all 5 are GET-only (analytics is read-only).
- Returns `gin.H{"points": ...}` not `{items, total}` envelope (no pagination for chart data).

---

### `internal/handler/router.go` (MODIFY — append analytics routes)

**Analog:** `internal/handler/router.go:131-170` (Materials group; append in same v1 group)

**Append-only pattern** (mirror lines 131-170 + 173-176):
```go
// Append at end of v1 group, BEFORE the closing brace of the /api/v1 block:
analytics := v1.Group("/analytics", middleware.JWT(authSvc))
{
    analytics.GET("/pareto",
        middleware.RequirePerm(model.PermAnalyticsRead),
        api.HandlePareto)
    analytics.GET("/trend",
        middleware.RequirePerm(model.PermAnalyticsRead),
        api.HandleTrend)
    analytics.GET("/five-m-one-e",
        middleware.RequirePerm(model.PermAnalyticsRead),
        api.HandleFiveMOneE)
    analytics.GET("/stage",
        middleware.RequirePerm(model.PermAnalyticsRead),
        api.HandleStage)
}

// Library as separate resource (D-08: library.go lives in analytics service but URL is /library)
library := v1.Group("/library", middleware.JWT(authSvc))
{
    library.GET("/search",
        middleware.RequirePerm(model.PermLibraryRead),
        api.HandleSearchLibrary)
}
```

**Key conventions to preserve:**
- 5-step registration order: API → Swagger → `/uploads` → `/assets` → NoRoute (architecture invariant #5).
- New routes append at the **end of v1 group**, before the closing brace at line 337.
- `middleware.JWT(authSvc)` at group level (applies to all children).
- `middleware.RequirePerm(...)` per route.
- Library uses separate URL group (`/api/v1/library/search`) since library is a first-class resource (not a chart).

**Deviations:**
- 5 new analytics routes + 1 library route (vs material's 11 routes).
- Library URL is `/library/search` not `/analytics/library/search` (RESEARCH §Open Question #2).

---

### `internal/handler/api.go` (MODIFY — append Analytics field)

**Analog:** `internal/handler/api.go:42` (Material field)

**Append-only pattern** (mirror lines 41-76):
```go
// Line 42 (current):
Ncr          *ncr.Service            // Phase 5 NCR append（仅 append）

// Append:
Analytics    *analytics.Service      // Phase 7 dashboard append（仅 append）
```

**NewAPI constructor** (lines 50-76 — add Analytics param at end):
```go
func NewAPI(
    // ... existing 11 params ...
    ncrSvc *ncr.Service,
    analyticsSvc *analytics.Service,  // Phase 7 append
) *API {
    return &API{
        // ... existing 11 fields ...
        Ncr:          ncrSvc,
        Analytics:    analyticsSvc,
    }
}
```

**Key conventions to preserve:**
- Append-only — DO NOT reorder Phase 1/2/3/4/5 fields (D-27).
- Field comment `// Phase 7 dashboard append（仅 append）`.
- Constructor signature extends at the end.

**Deviations:** none.

---

### `cmd/server/main.go` (MODIFY — wire analytics service)

**Analog:** `cmd/server/main.go:96-98` (Phase 4 materialSvc + attachmentSvc)

**Append-only wiring** (after line 105 — `ncrSvc := ncr.NewService(gdb)`):
```go
// Phase 7 dashboard append: analytics/aggregations service
analyticsSvc := analytics.NewService(gdb)
```

**API constructor call** (line 109 — extend at end):
```go
api := handler.NewAPI(authSvc, productSvc, batchSvc, boardAgg, materialSvc, columnSchemeSvc, attachmentSvc, testParamSvc, dictSvc, testRecordSvc, ncrSvc, analyticsSvc)
```

**Key conventions to preserve:**
- Linear "phase append" wiring comments (`// Phase 4 append（D-27：仅 append，不改 Phase 1/2 装配顺序）`).
- `NewService(gdb)` same signature as materialSvc.
- Import `github.com/CPIC/promgr/internal/service/analytics` at top.

**Deviations:** none.

---

### `internal/model/rbac.go` (MODIFY — append PermAnalyticsRead + PermLibraryRead)

**Analog:** `internal/model/rbac.go:44-51` (Phase 5 NCR perms) + lines 89-96 (AllPermCodes) + lines 156-161 / 177-179 (RolePermissionMatrix)

**Append Perm constants** (after line 50 `PermNcrClose`):
```go
// Phase 7 dashboard (D-25-style append；顺序约定：追加在末尾，不插中间)
PermAnalyticsRead = "analytics:read" // 全员：查看仪表盘
PermLibraryRead   = "library:read"   // 全员：检索问题库
```

**Append to AllPermCodes** (after line 96):
```go
// Phase 7 dashboard
PermAnalyticsRead,
PermLibraryRead,
```

**Append to RolePermissionMatrix** (admin gets all; tester + viewer both get read):
```go
// Tester section: add both
PermAnalyticsRead,
PermLibraryRead,
// Viewer section: add both
PermAnalyticsRead,
PermLibraryRead,
```

**Key conventions to preserve:**
- Perm codes are `domain:action` lowercase strings.
- `admin` gets ALL perms (already covered by `RoleAdmin: AllPermCodes`).
- `tester` and `viewer` both get read-only analytics/library (matches NCR pattern where both get `PermNcrRead`).

**Deviations:** both perms are read-only — no analytics:write or library:write needed for v1.

---

### `internal/service/errors.go` (MODIFY — append analytics codes)

**Analog:** `internal/service/errors.go:42-53` (Phase 5 NCR codes)

**Append at line 53**:
```go
// Phase 7 dashboard (D-27 append-only; 10065-10069 reserved for Phase 6)
CodeAnalyticsEmpty      = 10070 // 仪表盘聚合无数据（业务错误信封，HTTP 200 + code=10070）
CodeLibrarySearchFailed = 10071 // 问题库检索失败（LIKE 语法错或 DB 异常）
```

**Append sentinels** (after line 94):
```go
// Phase 7 dashboard sentinels
ErrAnalyticsEmpty      = BusinessError{Code: CodeAnalyticsEmpty, Msg: "仪表盘无数据"}
ErrLibrarySearchFailed = BusinessError{Code: CodeLibrarySearchFailed, Msg: "问题库检索失败"}
```

**Key conventions to preserve:**
- Append after `CodeNcrCauseHasChildren=10064` (next free code per CONTEXT.md D-13 numbering).
- Each `CodeXxx` paired with `ErrXxx` sentinel via `BusinessError{Code, Msg}`.
- `BusinessError.Is` implementation matches by Code (line 114-120).

**Deviations:** next free code is **10070** (not 10070+5 or 10070+10) — RESEARCH confirmed after reserved 10065-10069 for future Phase 6 NCR use.

---

### `internal/db/seed.go` (MODIFY — append NCR#3 closed spec)

**Analog:** `internal/db/seed.go:1246-1273` (existing seedNcrSpecs NCR#1 + NCR#2)

**Append NCR#3 closed spec** (after line 1272):
```go
{
    // Phase 7 D-13: NCR#3 closed — drives problem_library to non-empty for ANLY-05 demo
    Code:           "NCR-20260808-003",
    Title:          "焊点虚焊批量不良（已结案）",
    Description:    "EVT-DEMO 焊点虚焊批量不良，已 8D 全流程结案并沉淀进问题库",
    DefectCode:     "welding-defect",
    Severity:       "critical",
    Status:         model.NcrStatusClosed,
    OwnerUsername:  "admin",
    ReporterUsername: "tester1",
    HasTeam:        true,
    HasCauses:      true,
    HasICA:         true,
    SignByUsername: "admin",
    Disposition:    model.NcrDispositionRework,
    DueOffsetDays:  -30, // 已过期；演示 closed_at 字段
},
```

**New seed fields** (extend `seedNcrSpec` struct at lines 1234-1244):
- May need `HasStepsAll8 bool` + `HasProblemLibrary bool` if not handled by existing logic.
- Existing `seedNcrsInto` only handles HasTeam/HasCauses/HasICA (lines 1327-1422).

**New helper function** (append after `seedNcrIcaScopesInto`):
```go
// Phase 7 D-13: ensure problem_library has NCR#3 entry for ANLY-05 demo
func seedProblemLibraryForNcr3(tx *gorm.DB, stats *SeedStats) error {
    var ncr model.Ncr
    if err := tx.Where("code = ?", "NCR-20260808-003").First(&ncr).Error; err != nil {
        if err == gorm.ErrRecordNotFound { return nil }
        return err
    }
    var existing model.ProblemLibrary
    if err := tx.Where("ncr_id = ?", ncr.ID).First(&existing).Error; err == nil {
        stats.Skipped++
        return nil
    }
    rootJSON := `[{"id":1,"category":"man","content":"操作员未确认治具"},{"id":2,"category":"machine","content":"主轴端跳动"},{"id":3,"category":"material","content":"来料轴杆硬度偏低"}]`
    entry := model.ProblemLibrary{
        NcrID:          ncr.ID,
        DefectCode:     ncr.DefectCode,
        Severity:       string(ncr.Severity),
        RootCausesJSON: rootJSON,
        PCASummary:     "seed: 已更新焊接 SOP v3.2（预热温度 180℃ → 200℃），FMEA RPN 从 32 降至 8，控制计划新增 AOI 自动复检项",
    }
    if err := tx.Create(&entry).Error; err != nil {
        return fmt.Errorf("create problem_library for NCR#3: %w", err)
    }
    stats.Inserted++
    return nil
}
```

**Wire into SeedBusinessIfEmpty** (after line 225 `if err := seedNcrsInto(tx, &stats); err != nil`):
```go
if err := seedProblemLibraryForNcr3(tx, &stats); err != nil {
    return err
}
```

**Key conventions to preserve:**
- Idempotent (lookup existing → skip if found).
- `stats.Inserted++` / `stats.Skipped++` tracking.
- Wrap errors with `fmt.Errorf("create problem_library for NCR#3: %w", err)`.

**Deviations:**
- Direct `tx.Create(&entry)` on problem_library table (mirrors ncr.sinkToLibrary pattern, lines 112-119 of `problem_sink.go`).
- No service layer call — seed bypasses service (seed is system-level; matches existing pattern).

---

### `scripts/check_no_net_http.sh` (NEW — CI gate)

**Analog:** `scripts/check_layering.sh` (entire file — 1:1 mirror)

**Skeleton** (mirror check_layering.sh structure):
```bash
#!/usr/bin/env bash
# scripts/check_no_net_http.sh —— Phase 7 D-10 ENG-01 net/http import 守卫。
#
# 架构不变量 #4：internal/service/... 不得 import net/http（与 gin 并列）。
# 用法：bash scripts/check_no_net_http.sh
# 退出码：0=OK，1=违规。
#
# 原理：go list -deps 递归展开。出现 net/http 即视为 service 越界。
# 与 check_layering.sh 互补：前者拦截 gin + net/http；后者单独 net/http。

set -euo pipefail
cd "$(dirname "$0")/.."

echo "=== check_no_net_http: internal/service/... 不得 import net/http ==="
service_with_nethttp="$(go list -deps ./internal/service/... 2>/dev/null | grep -E '^net/http$' || true)"
if [[ -n "$service_with_nethttp" ]]; then
    echo "VIOLATION: internal/service/... 引用了被禁止的包："
    echo "$service_with_nethttp"
    exit 1
fi
echo "OK: internal/service/... 干净（无 net/http import）"
```

**Key conventions to preserve:**
- `set -euo pipefail` at top.
- `cd "$(dirname "$0")/.."` to anchor at repo root.
- `go list -deps ./internal/service/... | grep` pattern (same as check_layering.sh:21).
- Exit 1 on violation, 0 on OK.

**Deviations:**
- Single check (only `internal/service/`) vs check_layering.sh's 3-layer check.
- Grep pattern `^net/http$` (anchored to avoid partial matches).

---

### `Makefile` (MODIFY — D-09/D-10 refactor)

**Analog:** `Makefile:92-95` (existing `build`) + `Makefile:109-111` (`run`) + `Makefile:113-120` (`web-build`) + `Makefile:132-135` (`verify-foundation`)

**Replace existing `build` target** (lines 92-96):
```makefile
.PHONY: build
build: web-build ensure-web-dist tidy ## 一键 release: web-build → embed → cross-build linux/amd64
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -o $(BIN_DIR)/server-linux-amd64 ./$(CMD_DIR)
	@echo "built release: $(BIN_DIR)/server-linux-amd64"
```

**New `build-dev` target** (after build):
```makefile
.PHONY: build-dev
build-dev: ensure-web-dist tidy ## 本地开发构建（占位 web-dist + 本地平台 go build）
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(SERVER_BIN) ./$(CMD_DIR)
	@echo "built dev: $(SERVER_BIN)"
```

**Modify `run`** (replace line 110 `run: build` with `run: build-dev`):
```makefile
.PHONY: run
run: build-dev ## 构建并本地运行（Ctrl-C 优雅停机）
	./$(SERVER_BIN)
```

**Modify `cross-build-linux`** (line 99 — add `web-build` dependency):
```makefile
.PHONY: cross-build-linux
cross-build-linux: web-build ensure-web-dist tidy ## CGO_ENABLED=0 交叉编译到 linux/amd64（前置 web-build）
```

**New `verify` target** (after verify-foundation):
```makefile
.PHONY: verify
verify: test layering check-no-net-http cross-build-linux ## Phase 7 全套验证
	@echo ""
	@echo "==== verify: ALL GREEN ===="

.PHONY: check-no-net-http
check-no-net-http: ## scripts/check_no_net_http.sh
	bash scripts/check_no_net_http.sh
```

**Key conventions to preserve:**
- `.PHONY:` markers on all targets.
- `## comment` for help target documentation.
- Variable expansion `$(BIN_DIR)`, `$(SERVER_BIN)`, `$(CMD_DIR)`, `$(GO)` (no hard-coded paths).
- Tab indentation for recipes (Make requirement).
- `@command` to suppress echoing.

**Deviations:**
- `build` now cross-compiles (was local build).
- `run` depends on `build-dev` (not `build`) — local dev doesn't need release cross-compile.
- `verify` supersedes `verify-foundation` (but keep `verify-foundation` for backward compat).

---

### `README.md` (MODIFY — append 6 sections per D-11)

**Analog:** `README.md:1-60` (existing Phase 1 README — preserved as anchor)

**Append at end of file**:
1. **§架构图** — mermaid `flowchart TD` (Browser → Gin → Handler → Service → GORM/SQLite + DSN pragma notes).
2. **§已锁决策叙事** — 9 anchor points each 1 paragraph (glebarez/sqlite / is_blocked / is_terminal / 整列重排 / 乐观更新 / 鱼骨图手写 SVG / 双端 RBAC / _tokens.css / service 禁 import gin/net/http).
3. **§一键启动** — `make build → ./bin/server-linux-amd64 → http://localhost:8080`.
4. **§部署** — single binary + SQLite WAL + `uploads/` directory; 内网产线单机部署.
5. **§演示三走** — admin login → NCR → /analytics drill.
6. **§Phase 6 状态** — explicit "NOT delivered in this build" with list of unbuilt modules.

**Key conventions to preserve:**
- Keep Phase 1 README at top (do not rewrite — append-only).
- Mermaid uses simple `flowchart TD` syntax (no advanced features).
- All commands cross-platform (`make build` works on both Windows mingw32-make and Linux GNU make).
- 演示三走 narrative = 1 admin + 1 NCR + 1 analytics drill (3 steps).

**Deviations:** none — pure documentation append.

---

### `web/src/types/analytics.ts` (frontend DTO types)

**Analog:** `web/src/api/ncr.ts:72-88` (NCR_CODES pattern) + `web/src/api/ncr.ts:94-176` (NCR DTO shape)

**Skeleton** (mirror ncr.ts DTO style with snake_case):
```typescript
// web/src/api/ncr.ts:94-115 (NCR interface)
export interface ParetoPoint {
  code: string
  count: number
  cum_pct: number
  cum_fill_eighty: boolean
}

export interface TrendPoint {
  date: string                  // yyyy-MM-dd
  ng_count: number
  total_count: number
  ng_rate: number               // 0..100
}

export type CauseCategory = 'man' | 'machine' | 'material' | 'method' | 'measurement' | 'environment'

export interface CauseBucket {
  category: CauseCategory
  count: number
}

export interface StageBucket {
  terminal: boolean
  count: number
  label: string                  // "进行中" / "已完结"
}

export interface LibraryEntry {
  id: number
  ncr_id: number
  ncr_code?: string
  ncr_title?: string
  defect_code: string
  severity: string
  root_causes_json: string
  pca_summary: string
  created_at: string
}

export type TimeRangePreset = '7d' | '30d' | '90d' | '1y' | 'all'

export interface AnalyticsFilter {
  product_id: number | null
  batch_id: number | null
  time_range: TimeRangePreset
}

export const ANALYTICS_CODES = {
  Forbidden: 10002,
  Validation: 10003,
  Empty: 10070,
  SearchFailed: 10071,
} as const
```

**Key conventions to preserve:**
- snake_case JSON fields (matches backend DTO).
- `as const` for code constants (prevent drift; mirrors NCR_CODES pattern at lines 72-88).
- All time-related fields are strings (not Date) for cross-platform consistency.
- Export `AnalyticsFilter` interface consumed by both `web/src/api/analytics.ts` and `web/src/stores/analytics.ts`.

**Deviations:**
- CauseCategory type defined here (NOT in api/ncr.ts to avoid cross-import).
- `ANALYTICS_CODES` constant block (mirrors `NCR_CODES`).

---

### `web/src/api/analytics.ts` (frontend API wrappers)

**Analog:** `web/src/api/material.ts:1-60` (typed wrapper pattern)

**Skeleton** (mirror material.ts wrapper style):
```typescript
// web/src/api/material.ts:5
import http, { type ApiEnvelope } from './http'
import type { AnalyticsFilter, ParetoPoint, TrendPoint, CauseBucket, StageBucket, LibraryEntry } from '@/types/analytics'

// 5 GET wrappers
export function getPareto(params: AnalyticsFilter): Promise<ApiEnvelope<{ points: ParetoPoint[] }>> {
  return http.get('/analytics/pareto', { params: filterToParams(params) }).then((r) => r.data)
}

export function getTrend(params: AnalyticsFilter): Promise<ApiEnvelope<{ points: TrendPoint[] }>> {
  return http.get('/analytics/trend', { params: filterToParams(params) }).then((r) => r.data)
}

export function getFiveMOneE(params: AnalyticsFilter): Promise<ApiEnvelope<{ items: CauseBucket[] }>> {
  return http.get('/analytics/five-m-one-e', { params: filterToParams(params) }).then((r) => r.data)
}

export function getStage(params: AnalyticsFilter): Promise<ApiEnvelope<{ items: StageBucket[] }>> {
  return http.get('/analytics/stage', { params: filterToParams(params) }).then((r) => r.data)
}

export function searchLibrary(kw: string, params: AnalyticsFilter): Promise<ApiEnvelope<{ items: LibraryEntry[]; total: number }>> {
  return http.get('/library/search', { params: { ...filterToParams(params), kw } }).then((r) => r.data)
}

// helper: drop null/undefined fields so backend receives clean query params
function filterToParams(filter: AnalyticsFilter): Record<string, string | number> {
  const p: Record<string, string | number> = { time_range: filter.time_range }
  if (filter.product_id !== null) p.product_id = filter.product_id
  if (filter.batch_id !== null) p.batch_id = filter.batch_id
  return p
}
```

**Key conventions to preserve:**
- `http.get/post/put/delete('/path', { params })` from `./http`.
- Returns `Promise<ApiEnvelope<T>>` (typed).
- snake_case URL params (matches backend query param names).
- No Vue / Pinia / Element Plus imports (pure module, testable).

**Deviations:**
- All 5 endpoints are GET (no mutation).
- Helper `filterToParams` strips null fields (axios would send `product_id=null` otherwise).

---

### `web/src/stores/analytics.ts` (Pinia store, reactive filter)

**Analog:** `web/src/stores/ncr.ts:10-255` (Pinia setup syntax) + `web/src/stores/material.ts:12-82` (filter + fetchList pattern)

**Skeleton** (mirror ncr.ts setup syntax + watch filter pattern):
```typescript
// web/src/stores/ncr.ts:45-66 (Pinia setup syntax + loadDetail)
import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import * as api from '@/api/analytics'
import type {
  AnalyticsFilter, ParetoPoint, TrendPoint, CauseBucket, StageBucket, LibraryEntry,
} from '@/types/analytics'

export const useAnalyticsStore = defineStore('analytics', () => {
  // —— 筛选条件 ——
  const filter = ref<AnalyticsFilter>({ product_id: null, batch_id: null, time_range: '30d' })

  // —— 四图 + 一表数据 ——
  const paretoData = ref<ParetoPoint[]>([])
  const trendData = ref<TrendPoint[]>([])
  const fiveMOneEData = ref<CauseBucket[]>([])
  const stageData = ref<StageBucket[]>([])
  const libraryResults = ref<LibraryEntry[]>([])

  // —— loading flags (independent so one slow chart doesn't block others) ——
  const loadingPareto = ref(false)
  const loadingTrend = ref(false)
  const loadingFiveMOneE = ref(false)
  const loadingStage = ref(false)
  const loadingLibrary = ref(false)

  // —— fetch actions ——
  async function fetchPareto(): Promise<void> {
    loadingPareto.value = true
    try { paretoData.value = (await api.getPareto(filter.value)).data.points || [] }
    catch (e) { paretoData.value = []; throw e }
    finally { loadingPareto.value = false }
  }
  async function fetchTrend(): Promise<void> { /* same shape */ }
  async function fetchFiveMOneE(): Promise<void> { /* same shape */ }
  async function fetchStage(): Promise<void> { /* same shape */ }
  async function searchLibrary(kw: string): Promise<void> { /* same shape */ }

  // —— one-shot parallel fetch all 4 charts (D-01) ——
  async function fetchAll(): Promise<void> {
    await Promise.allSettled([
      fetchPareto(), fetchTrend(), fetchFiveMOneE(), fetchStage(),
    ])
  }

  // —— watch filter changes → fetchAll (D-01: filter drives all chart re-fetch) ——
  watch(filter, () => { fetchAll() }, { deep: true })

  return {
    filter, paretoData, trendData, fiveMOneEData, stageData, libraryResults,
    loadingPareto, loadingTrend, loadingFiveMOneE, loadingStage, loadingLibrary,
    fetchPareto, fetchTrend, fetchFiveMOneE, fetchStage,
    searchLibrary, fetchAll,
  }
})
```

**Key conventions to preserve:**
- Pinia setup syntax: `defineStore('id', () => { ... })` returning object.
- `ref` for state, `computed` for derived values.
- `watch(filter, ...)` for reactive side effects (no manual subscribe).
- axios interceptor handles toast — store `catch` only resets local state.
- Returned object exposes all state + actions (Pinia setup convention).

**Deviations from analog:**
- NO snapshot begin/commit/rollback (analytics is read-only; no optimistic update needed).
- NO `reloadLight()` helper (no mutation flow).
- `Promise.allSettled` (not `Promise.all`) — one chart failure shouldn't block others.

---

### `web/src/views/AnalyticsView.vue` (page entry)

**Analog:** `web/src/views/NcrListView.vue:1-190` (toolbar + filter + table layout)

**Skeleton** (mirror NcrListView layout pattern):
```vue
<script setup lang="ts">
// AnalyticsView —— Phase 7 质量分析仪表盘（D-01 + D-04）
//
// 单页 /analytics + 顶部全局筛选 + 2×2 图网格 + 底部问题库检索栏。
// 复用 useAnalyticsStore 的 watch(filter) 触发所有图表重发。
import { onMounted } from 'vue'
import { useAnalyticsStore } from '@/stores/analytics'
import AnalyticsFilterBar from '@/components/analytics/AnalyticsFilterBar.vue'
import ParetoChart from '@/components/analytics/ParetoChart.vue'
import TrendChart from '@/components/analytics/TrendChart.vue'
import FiveMOneEChart from '@/components/analytics/FiveMOneEChart.vue'
import StageChart from '@/components/analytics/StageChart.vue'
import LibrarySearch from '@/components/analytics/LibrarySearch.vue'

const store = useAnalyticsStore()

onMounted(() => {
  store.fetchAll()
})
</script>

<template>
  <div class="analytics-view">
    <h2 class="title">质量分析</h2>
    <AnalyticsFilterBar v-model:filter="store.filter" />

    <div class="grid">
      <ParetoChart :points="store.paretoData" />
      <TrendChart :points="store.trendData" />
      <FiveMOneEChart :items="store.fiveMOneEData" />
      <StageChart :items="store.stageData" />
    </div>

    <LibrarySearch
      :results="store.libraryResults"
      @search="(kw) => store.searchLibrary(kw)"
    />
  </div>
</template>

<style scoped>
.analytics-view { display: flex; flex-direction: column; gap: 12px; }
.grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}
@media (max-width: 1280px) {
  .grid { grid-template-columns: 1fr; }
}
.title { margin: 0; font-size: 18px; font-weight: 600; color: var(--ink-900, #111827); }
</style>
```

**Key conventions to preserve:**
- `<script setup lang="ts">` + import-then-use pattern.
- `onMounted(() => store.fetchAll())` triggers initial load (matches NcrListView:117).
- 2-column CSS grid with `<1280px` breakpoint to single column (Claude's discretion).
- Toolbar + filter row + main area pattern (mirrors NcrListView.vue:120-188).
- `v-loading` / `el-empty` for empty/loading states.

**Deviations:**
- 2×2 grid of **charts** not a table.
- Filter bar is a separate child component (not inline el-select like NcrListView).
- LibrarySearch is at the bottom (not in the grid).

---

### `web/src/components/analytics/AnalyticsFilterBar.vue` (component, filter UI)

**Analog:** `web/src/views/NcrListView.vue:127-147` (filter row pattern: el-select + el-input + buttons)

**Skeleton** (mirror filter row):
```vue
<script setup lang="ts">
import { ref, watch } from 'vue'
import type { AnalyticsFilter, TimeRangePreset } from '@/types/analytics'

const props = defineProps<{ filter: AnalyticsFilter }>()
const emit = defineEmits<{ 'update:filter': [f: AnalyticsFilter] }>()

const localFilter = ref({ ...props.filter })
watch(() => props.filter, (f) => { localFilter.value = { ...f } }, { deep: true })

function commit(): void {
  emit('update:filter', { ...localFilter.value })
}
</script>

<template>
  <div class="filter-bar">
    <el-select v-model="localFilter.product_id" placeholder="产品" clearable @change="commit">
      <!-- TODO: populate from /products -->
      <el-option label="全部产品" :value="null" />
    </el-select>
    <el-select v-model="localFilter.batch_id" placeholder="批次" clearable @change="commit">
      <!-- TODO: populate from /batches -->
      <el-option label="全部批次" :value="null" />
    </el-select>
    <el-radio-group v-model="localFilter.time_range" @change="commit">
      <el-radio-button label="7d">近 7 天</el-radio-button>
      <el-radio-button label="30d">近 30 天</el-radio-button>
      <el-radio-button label="90d">近 90 天</el-radio-button>
      <el-radio-button label="1y">近 1 年</el-radio-button>
      <el-radio-button label="all">全部</el-radio-button>
    </el-radio-group>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 8px 12px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fafafa;
}
</style>
```

**Key conventions to preserve:**
- `v-model` + `emit('update:filter', ...)` for v-model:filter binding.
- `el-select clearable` allows empty (matches NcrListView filter pattern).
- `el-radio-group` for time range (5 hardcoded presets per D-02).

**Deviations:**
- 5 hardcoded time range buttons (no custom date picker — D-02 v1 simplification).
- Product/Batch dropdowns are placeholders for v1 (would need to fetch from /products + /batches).

---

### `web/src/components/analytics/ParetoChart.vue` (component, ECharts bar+line)

**Analog:** `web/src/components/material/MaterialRelationshipGraph.vue` (entire file — ECharts tree-shake + dispose)

**Skeleton** (mirror MaterialRelationshipGraph init+dispose pattern):
```vue
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import echarts, { registerParchmentTheme } from '@/styles/_echarts-theme'
import type { ParetoPoint } from '@/types/analytics'

const props = defineProps<{ points: ParetoPoint[] }>()
const router = useRouter()
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

function buildOption(points: ParetoPoint[]) {
  const codes = points.map(p => p.code)
  const counts = points.map(p => p.count)
  const cumPcts = points.map(p => Number(p.cum_pct.toFixed(2)))
  const fillIndex = points.findIndex(p => p.cum_fill_eighty)

  return {
    tooltip: { trigger: 'axis', axisPointer: { type: 'cross' } },
    legend: { data: ['NCR 数', '累计 %'] },
    grid: { left: 60, right: 60, bottom: 80 },
    xAxis: { type: 'category', data: codes, axisLabel: { rotate: 30, interval: 0, fontSize: 11 } },
    yAxis: [
      { type: 'value', name: 'NCR 数', position: 'left' },
      { type: 'value', name: '累计 %', position: 'right', max: 100, min: 0 },
    ],
    series: [
      { name: 'NCR 数', type: 'bar', data: counts, itemStyle: {
        color: (p: { dataIndex: number }) => p.dataIndex === fillIndex
          ? 'var(--copper-500)' : 'var(--ansi-red-700)'),
      } },
      { name: '累计 %', type: 'line', yAxisIndex: 1, data: cumPcts,
        smooth: false, symbol: 'circle', symbolSize: 6,
        lineStyle: { color: 'var(--ansi-grey-700)', width: 2 },
        markLine: {
          symbol: 'none',
          lineStyle: { color: 'var(--copper-500)', type: 'dashed' },
          data: [{ yAxis: 80, label: { formatter: '80% 参考线' } }],
        },
      },
    ],
  }
}

function onClick(params: { dataIndex?: number; seriesType?: string }) {
  if (params.seriesType !== 'bar' || params.dataIndex == null) return
  const code = props.points[params.dataIndex]?.code
  if (!code) return
  router.push({ path: '/ncrs', query: { defect: code, from: 'analytics' } })
}

onMounted(() => {
  registerParchmentTheme()
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: 360 })
  chart.on('click', onClick)
  chart.setOption(buildOption(props.points), true)
})

watch(() => props.points, (next) => {
  chart?.setOption(buildOption(next), true)
}, { deep: true })

onBeforeUnmount(() => {
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="chart-wrap" ref="chartEl"></div>
</template>

<style scoped>
.chart-wrap { width: 100%; height: 360px; background: var(--ansi-grey-100, #f3f4f6);
  border: 1px solid var(--hairline); border-radius: var(--border-radius); }
</style>
```

**Key conventions to preserve (verbatim from MaterialRelationshipGraph):**
- `onBeforeUnmount(() => chart?.dispose(); chart = null)` — PITFALLS §6 memory leak prevention.
- `registerParchmentTheme()` called in onMounted before init.
- `echarts.init(el, 'parchment', { renderer: 'canvas', height: ... })`.
- `chart.on('click', onClick)` for interaction.
- `watch(() => props.points, ...)` for reactive re-render.
- CSS tokens from `_tokens.css` (`--copper-500`, `--ansi-red-700`, `--ansi-grey-700`).

**Deviations:**
- `type: 'bar' + type: 'line'` dual-series (vs single `type: 'graph'`).
- Two `yAxis` (left/right) for dual-axis.
- `markLine.data: [{ yAxis: 80 }]` for 80% reference line.
- Click handler navigates to `/ncrs?defect=...&from=analytics` (D-04).

---

### `web/src/components/analytics/TrendChart.vue`, `FiveMOneEChart.vue`, `StageChart.vue`

**Analog:** Same as ParetoChart.vue (ECharts init+dispose pattern).

**Common pattern** (verbatim from ParetoChart except for series shape):
- `<script setup lang="ts">` + `echarts, { registerParchmentTheme }` from `_echarts-theme`.
- `chartEl = ref<HTMLElement | null>(null)`.
- `chart: echarts.ECharts | null = null`.
- `onMounted` → `registerParchmentTheme()` + `echarts.init(el, 'parchment', { renderer: 'canvas', height: ... })` + `setOption`.
- `watch(() => props.<data>, ...)` for re-render.
- `onBeforeUnmount(() => chart?.dispose(); chart = null)`.

**Series shape per chart:**
- **TrendChart:** `type: 'line'`, xAxis `type: 'category'` dates, yAxis `ng_rate` 0..100.
- **FiveMOneEChart:** `type: 'pie'`, radius `['40%', '70%']`, color from `--ansi-red-700/amber-600/blue-700/green-700/copper-500/grey-700`.
- **StageChart:** `type: 'bar'`, xAxis labels "进行中/已完结", yAxis count.

**Deviations:** only the series shape differs; lifecycle/dispose pattern is identical to ParetoChart.

---

### `web/src/components/analytics/LibrarySearch.vue` (component, input + table)

**Analog:** `web/src/views/NcrListView.vue:127-189` (filter row + el-table + el-empty)

**Skeleton** (mirror NcrListView filter + table):
```vue
<script setup lang="ts">
import { ref } from 'vue'
import type { LibraryEntry } from '@/types/analytics'

const props = defineProps<{ results: LibraryEntry[] }>()
const emit = defineEmits<{ search: [kw: string] }>()

const kw = ref('')
function onSearch(): void {
  emit('search', kw.value.trim())
}
</script>

<template>
  <div class="library-search">
    <h3>问题库检索</h3>
    <div class="search-row">
      <el-input v-model="kw" placeholder="输入关键字（如 焊点 / 虚焊）" clearable
        @keyup.enter="onSearch" style="width: 360px" />
      <el-button type="primary" @click="onSearch">检索</el-button>
    </div>
    <div class="table-wrap" v-loading="false">
      <el-table :data="props.results" border stripe style="width: 100%">
        <el-table-column prop="ncr_code" label="NCR 编码" width="200" />
        <el-table-column prop="defect_code" label="不良分类" width="160" />
        <el-table-column label="严重度" width="100">
          <template #default="{ row }">
            <el-tag :type="row.severity === 'critical' ? 'danger' : row.severity === 'major' ? 'warning' : 'info'" size="small">
              {{ row.severity }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="pca_summary" label="PCA 摘要" min-width="360" show-overflow-tooltip />
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">{{ row.created_at ? row.created_at.slice(0, 16) : '-' }}</template>
        </el-table-column>
      </el-table>
      <el-empty v-if="props.results.length === 0" description="无匹配记录" />
    </div>
  </div>
</template>

<style scoped>
.library-search { display: flex; flex-direction: column; gap: 12px; }
.search-row { display: flex; align-items: center; gap: 8px; }
.table-wrap { border: 1px solid var(--hairline, #e5e7eb); border-radius: var(--border-radius, 2px);
  background: #fff; padding: 12px; }
</style>
```

**Key conventions to preserve:**
- `el-input` + `el-button` + `@keyup.enter` for keyboard shortcut search (mirrors NcrListView pattern).
- `el-table` columns with `prop`, `label`, `width` (matches NcrListView:151-178).
- `el-empty` for empty state (matches NcrListView:187).
- `el-tag` for severity (matches NcrListView:161-167).

**Deviations:** simpler (no pagination — limit 50 from backend).

---

### `web/src/styles/_echarts-theme.ts` (MODIFY — extend use array)

**Analog:** `web/src/styles/_echarts-theme.ts:6-11` (existing `use([GraphChart, ...])`)

**Modify import + use lines** (lines 7-11):
```typescript
// Line 7 (existing):
import { GraphChart } from 'echarts/charts'

// Modify to:
import { BarChart, GraphChart, LineChart, PieChart } from 'echarts/charts'

// Line 11 (existing):
echarts.use([GraphChart, TitleComponent, TooltipComponent, LegendComponent, ToolboxComponent, CanvasRenderer])

// Modify to:
echarts.use([BarChart, GraphChart, LineChart, PieChart, TitleComponent, TooltipComponent, LegendComponent, ToolboxComponent, CanvasRenderer])
```

**Key conventions to preserve:**
- Tree-shake from `echarts/charts` (NOT `import * from 'echarts'` — PITFALLS §tree-shake).
- Register theme once (`if (registered) return`).
- CSS token read via `readToken` (no hardcoded color strings).

**Deviations:** none — append-only `echarts.use([...])` array.

---

### `web/src/router/index.ts` (MODIFY — append /analytics route)

**Analog:** `web/src/router/index.ts:102-119` (Phase 5 NCR routes)

**Append after line 119** (after `ncr-detail` route):
```typescript
// Phase 7 dashboard append：质量分析仪表盘（D-27：仅 append，不改既有 routes）
{
  path: 'analytics',
  name: 'analytics',
  component: () => import('@/views/AnalyticsView.vue'),
  meta: { title: '质量分析', perm: 'analytics:read' }
},
```

**Key conventions to preserve:**
- `path: 'analytics'` (relative to LayoutView).
- `component: () => import('@/views/...')` lazy import.
- `meta: { title, perm }` with `perm: 'analytics:read'`.
- Append after existing routes (do not reorder).

**Deviations:** none.

---

### `web/src/views/LayoutView.vue` (MODIFY — append nav entry)

**Analog:** `web/src/views/LayoutView.vue:9-19` (existing menus array)

**Append at end of `menus` array** (after line 18):
```typescript
// Phase 7 dashboard append：质量分析 nav 项（D-11 nav，D-25 analytics:read 全员）
{ path: '/analytics', title: '质量分析', icon: 'DataAnalysis', perm: 'analytics:read' },
```

**Key conventions to preserve:**
- Append at end of `menus` array.
- `perm: 'analytics:read'` — menu uses `auth.hasPerm(m.perm)` filter (line 34).
- `icon: 'DataAnalysis'` (Element Plus icon name).

**Deviations:** none.

---

### `web/src/views/NcrListView.vue` (MODIFY — append from=analytics banner)

**Analog:** `web/src/views/NcrListView.vue:120-125` (existing toolbar)

**Inject banner after line 125** (inside the toolbar div, after the title):
```vue
<!-- D-04: 帕累托下钻来源横幅 -->
<el-alert
  v-if="$route.query.from === 'analytics'"
  type="info"
  :closable="false"
  show-icon
  class="from-banner"
  style="margin-bottom: 12px"
>
  <template #title>
    来源：质量仪表盘 / 筛选：不良分类 = <b>{{ $route.query.defect }}</b>
    <el-button text type="primary" @click="router.push('/analytics')">[← 返回仪表盘]</el-button>
  </template>
</el-alert>
```

**Add `from-banner` style** (at end of `<style scoped>`):
```css
.from-banner { margin: 0 0 12px 0; }
```

**Key conventions to preserve:**
- `v-if="$route.query.from === 'analytics'"` — only show when navigated from analytics.
- Uses `$route.query.defect` to display the filter code.
- `[← 返回仪表盘]` button calls `router.push('/analytics')` (already imported at line 14).

**Deviations:** none.

---

## Shared Patterns

### Authentication (per-route perm guard)

**Source:** `internal/handler/router.go:131-176` + `internal/middleware/{jwt,rbac}.go` (existing)

**Apply to:** All 5 analytics handler routes + library search route.

**Pattern** (mirror material group):
```go
analytics := v1.Group("/analytics", middleware.JWT(authSvc))
{
    analytics.GET("/pareto",
        middleware.RequirePerm(model.PermAnalyticsRead),
        api.HandlePareto)
    // ...
}
```

**Frontend dual-RBAC** (web/src/directives/v-perm.ts + meta.perm):
- Route `meta: { perm: 'analytics:read' }` — router beforeEach redirects to /dashboard if missing.
- Menu item `perm: 'analytics:read'` — LayoutView.vue:34 `v-if="!m.perm || auth.hasPerm(m.perm)"`.
- Service layer inline check: `if !a.HasPerm(model.PermAnalyticsRead) { return nil, service.ErrForbidden }` (every aggregation method).

---

### Error Handling (service → handler mapping)

**Source:** `internal/handler/material.go:254-270` (writeMaterialError) + `internal/service/errors.go:114-120` (BusinessError.Is)

**Apply to:** All 5 analytics handlers.

**Pattern** (writeAnalyticsError at bottom of analytics.go):
```go
func writeAnalyticsError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrForbidden):
        HTTPError(c, http.StatusForbidden, "无权限")
    case errors.Is(err, service.ErrValidation):
        Fail(c, service.CodeValidation, err.Error())
    case errors.Is(err, analytics.ErrAnalyticsEmpty):
        Fail(c, analytics.CodeAnalyticsEmpty, err.Error())
    case errors.Is(err, analytics.ErrLibrarySearchFailed):
        Fail(c, analytics.CodeLibrarySearchFailed, err.Error())
    default:
        HTTPError(c, http.StatusInternalServerError, "internal error")
    }
}
```

---

### Validation (query param parsing)

**Source:** `internal/handler/ncr.go:241-248` (`parseUint64Param`) + `internal/handler/material.go:131-144` (id parsing)

**Apply to:** All 5 analytics handlers (product_id, batch_id, time_range query params).

**Pattern** (`parseUintPtr` helper at bottom of analytics.go):
```go
// parseUintPtr returns nil if empty; parses "123" → *uint(123); invalid → nil (no fail).
// Used for optional query params (product_id, batch_id).
func parseUintPtr(s string) *uint {
    if s == "" { return nil }
    if n, err := strconv.ParseUint(s, 10, 64); err == nil {
        u := uint(n)
        return &u
    }
    return nil
}
```

**Time-range parsing** (lives in service package):
```go
// internal/service/analytics/service.go
func ParseTimeRange(s string) *time.Time {
    if s == "" || s == "all" { return nil }
    now := time.Now()
    var d time.Duration
    switch TimeRangePreset(s) {
    case "7d":  d = 7 * 24 * time.Hour
    case "30d": d = 30 * 24 * time.Hour
    case "90d": d = 90 * 24 * time.Hour
    case "1y":  d = 365 * 24 * time.Hour
    default: return nil
    }
    t := now.Add(-d)
    return &t
}
```

---

### ECharts Init + Dispose Lifecycle

**Source:** `web/src/components/material/MaterialRelationshipGraph.vue:108-133`

**Apply to:** All 4 chart components (Pareto / Trend / FiveM1E / Stage).

**Pattern** (verbatim):
```typescript
onMounted(() => {
  registerParchmentTheme()
  if (chartEl.value) {
    chart = echarts.init(chartEl.value, 'parchment', { renderer: 'canvas', height: ... })
    chart.on('click', onClick) // optional
    chart.setOption(buildOption(props.data), true)
  }
})

watch(() => props.data, (next) => {
  chart?.setOption(buildOption(next), true)
}, { deep: true })

onBeforeUnmount(() => {
  chart?.dispose()
  chart = null
})
```

---

### Pinia Setup Syntax (defineStore)

**Source:** `web/src/stores/ncr.ts:45-66` (useNcrStore) + `web/src/stores/material.ts:12-82` (useMaterialStore)

**Apply to:** `web/src/stores/analytics.ts`

**Pattern** (verbatim):
```typescript
export const useAnalyticsStore = defineStore('analytics', () => {
  const filter = ref<AnalyticsFilter>({ ... })
  const data = ref<Point[]>([])
  // ... actions ...
  watch(filter, () => { ... }, { deep: true })
  return { filter, data, ...actions }
})
```

---

### Three-Layer Routing Order (append-only)

**Source:** `internal/handler/router.go:31-337` (5-step registration invariant)

**Apply to:** All router modifications.

**Pattern**:
1. `/api/v1/*` — business API (analytics + library group appended at end).
2. `/swagger/*` — OpenAPI UI.
3. `/uploads/*` — local disk attachments (JWT guard).
4. `/assets/*` — embedded SPA static assets.
5. `NoRoute` — SPA fallback.

**Do not reorder.** Analytics routes append inside the v1 group BEFORE the closing brace at line 337.

---

### Append-Only Error Code Allocation (D-27 invariant)

**Source:** `internal/service/errors.go:42-53` (Phase 5 NCR codes)

**Apply to:** `internal/service/errors.go` (append Phase 7 codes).

**Pattern**:
```go
// Phase 7 analytics (next free after CodeNcrCauseHasChildren=10064; 10065-10069 reserved for Phase 6)
CodeAnalyticsEmpty      = 10070
CodeLibrarySearchFailed = 10071
```

**Do not reorder existing codes.** Only append at end.

---

### Append-Only Permission Codes (D-22/D-25 invariant)

**Source:** `internal/model/rbac.go:44-51` (Phase 5 NCR perms)

**Apply to:** `internal/model/rbac.go` (append PermAnalyticsRead + PermLibraryRead).

**Pattern**:
```go
// Phase 7 dashboard (顺序约定：追加在末尾，不插中间)
PermAnalyticsRead = "analytics:read"
PermLibraryRead   = "library:read"
```

**Do not reorder existing codes.** Update AllPermCodes + RolePermissionMatrix accordingly.

---

### Append-Only Service Wiring (D-27 invariant)

**Source:** `cmd/server/main.go:96-105` (Phase 4/5 service wiring)

**Apply to:** `cmd/server/main.go` (append analytics service init).

**Pattern**:
```go
// Phase 7 dashboard append: analytics/aggregations service (D-27 不动既有装配顺序)
analyticsSvc := analytics.NewService(gdb)
```

**And in NewAPI constructor:**
```go
api := handler.NewAPI(authSvc, productSvc, batchSvc, boardAgg, materialSvc, columnSchemeSvc, attachmentSvc, testParamSvc, dictSvc, testRecordSvc, ncrSvc, analyticsSvc)
```

---

## No Analog Found

Files with no close match in the codebase (planner should use RESEARCH.md patterns instead):

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `internal/service/analytics/service.go` (AnalyticsFilter struct + parseTimeRange) | service | filter struct | Phase 4 ListFilter uses single-string DSL expr; analytics uses 3-dim pointer struct — no exact analog |
| `internal/service/analytics/five_m_one_e.go` (always-return-6-categories) | service aggregation | bucket-fill | New semantic: ensure all 6 categories present even with count=0 — no analog pattern |
| `internal/service/analytics/library.go` (LIKE over 3 cols) | service | LIKE search | No LIKE pattern in codebase; closest is DSL `contains` operator in material/service.go:297 |
| `web/src/components/analytics/AnalyticsFilterBar.vue` (5 hardcoded time-range buttons) | component | filter | Phase 2 board uses el-radio-group inline; no separate filter bar component |

These files use **partial analogs + RESEARCH.md code examples** as primary reference. The RESEARCH.md Code Examples §Pareto / §Trend / §FiveM1E / §Library / §Pinia are 1:1 applicable.

---

## Metadata

**Analog search scope:** `internal/service/{material,ncr,testrecord}/`, `internal/handler/{material,ncr,attachment}.go`, `internal/handler/router.go`, `internal/handler/api.go`, `internal/handler/api_error.go`, `internal/model/{rbac,ncr,problem_library}.go`, `internal/service/errors.go`, `cmd/server/main.go`, `internal/db/seed.go` (lines 1220-1470), `scripts/check_layering.sh`, `Makefile`, `web/src/views/{NcrListView,MaterialListView,LayoutView}.vue`, `web/src/components/material/MaterialRelationshipGraph.vue`, `web/src/styles/_echarts-theme.ts`, `web/src/router/index.ts`, `web/src/stores/{ncr,material}.ts`, `web/src/api/{http,material,ncr}.ts`, `README.md`.

**Files scanned:** ~25 source files (12 backend + 13 frontend).

**Pattern extraction date:** 2026-08-09.

**Confidence:** HIGH — every file has at least one role-match analog from established Phase 1-5 patterns; zero new external packages required; all append-only modifications follow documented D-27/D-22/D-25 invariants.
