---
phase: 07-dashboard
reviewed: 2026-08-09T00:00:00Z
depth: standard
files_reviewed: 38
files_reviewed_list:
  - cmd/server/main.go
  - internal/db/seed.go
  - internal/handler/analytics.go
  - internal/handler/api.go
  - internal/handler/handler_rbac_matrix_test.go
  - internal/handler/router.go
  - internal/handler/router_test.go
  - internal/handler/testrecord_handler_test.go
  - internal/model/rbac.go
  - internal/service/analytics/analytics_test.go
  - internal/service/analytics/errors.go
  - internal/service/analytics/five_m_one_e.go
  - internal/service/analytics/five_m_one_e_test.go
  - internal/service/analytics/library.go
  - internal/service/analytics/library_test.go
  - internal/service/analytics/pareto.go
  - internal/service/analytics/pareto_test.go
  - internal/service/analytics/service.go
  - internal/service/analytics/stage.go
  - internal/service/analytics/stage_test.go
  - internal/service/analytics/trend.go
  - internal/service/analytics/trend_test.go
  - internal/service/errors.go
  - scripts/check_no_net_http.sh
  - web/src/api/analytics.ts
  - web/src/components/analytics/AnalyticsFilterBar.vue
  - web/src/components/analytics/FiveMOneEChart.vue
  - web/src/components/analytics/LibrarySearch.vue
  - web/src/components/analytics/ParetoChart.vue
  - web/src/components/analytics/StageChart.vue
  - web/src/components/analytics/TrendChart.vue
  - web/src/router/index.ts
  - web/src/stores/analytics.ts
  - web/src/styles/_echarts-theme.ts
  - web/src/types/analytics.ts
  - web/src/views/AnalyticsView.vue
  - web/src/views/LayoutView.vue
  - web/src/views/NcrListView.vue
findings:
  critical: 4
  warning: 5
  info: 3
  total: 12
status: issues_found
---

# Phase 7: Code Review Report

**Reviewed:** 2026-08-09
**Depth:** standard
**Files Reviewed:** 38
**Status:** issues_found

## Summary

Phase 7 ships 5 read-only analytics services + 6 GET endpoints + 6 Vue components with clean
double-ended RBAC (path-level `RequirePerm` + inline `a.HasPerm`), parameterized GORM queries
(no raw SQL concatenation), zero `net/http` / `gin` imports in `internal/service/analytics/*`
(layering invariant honored), and reasonable empty-set behavior (always-return-N slices).

However the **frontend chart layer has four ship-blocking defects**: the production build
currently fails `vue-tsc --noEmit` on an invalid `v-model` expression, three of four ECharts
cartesian charts cannot render because required components (`GridComponent`, `MarkLineComponent`)
were never registered, and all four charts pass unresolved `var(--*)` CSS-variable strings to
the Canvas renderer (which cannot resolve them). The headline D-04 Pareto drilldown is also
broken: the destination `NcrListView` shows a "filtered" banner but never applies the `defect`
query param to its list query, so the user sees every NCR rather than the drilled subset.

The backend service/handler code is largely sound; the warnings there are a spec/code mismatch
(unreachable error sentinels), a filter-bar state race, un-escaped LIKE wildcards, a guard
script that fails open, and dead seed-spec fields.

## Critical Issues

### CR-01: ECharts color values pass unresolved CSS-variable strings to the Canvas renderer (all 4 charts)

**File:** `web/src/components/analytics/ParetoChart.vue:48-50`, `TrendChart.vue:38-40`, `FiveMOneEChart.vue:25-32,56-58`, `StageChart.vue:28`
**Issue:** Every analytics chart feeds raw CSS-variable strings into ECharts color options,
e.g. `itemStyle: { color: (p) => points[...].cum_fill_eighty ? 'var(--copper-500)' : 'var(--ansi-red-700)' }`,
`lineStyle: { color: 'var(--ansi-amber-600)' }`, and the `PALETTE = ['var(--ansi-red-700)', ...]`
array. The components use `renderer: 'canvas'` (see `ParetoChart.vue:83` etc.), and the Canvas 2D
API's `fillStyle`/`strokeStyle` **cannot resolve CSS variables** — `'var(--copper-500)'` is an
invalid color and the renderer silently falls back to whatever fill was previously set
(typically black or the theme default). The codebase itself proves this: `_echarts-theme.ts`
exists precisely to resolve `--copper-500` etc. to hex via `readToken('--copper-500', '#b87333')`
before handing them to `echarts.registerTheme`. The inline color strings bypass that resolution.

Result: Pareto bars (key-minority highlight), the NG-trend line + area, the entire 5M1E pie
palette, and the stage bars all render with wrong/missing colors — the centerpiece visual of
the phase is broken for the demo.

**Fix:** Resolve the tokens once at module load (same pattern as `_echarts-theme.ts`) and use
the hex values:
```ts
import { readToken } from '@/styles/_echarts-theme' // export this helper, or replicate locally
const COPPER = readToken('--copper-500', '#b87333')
const RED   = readToken('--ansi-red-700', '#A02B22')
// ...
itemStyle: { color: (p) => points[p.dataIndex]?.cum_fill_eighty ? COPPER : RED }
```
Apply the same fix to `lineStyle`/`areaStyle` in `TrendChart`, the `PALETTE` array in
`FiveMOneEChart`, and `itemStyle` in `StageChart`.

### CR-02: ECharts tree-shake bundle omits `GridComponent` and `MarkLineComponent` — cartesian charts cannot render

**File:** `web/src/styles/_echarts-theme.ts:7-13`
**Issue:** The theme module registers only `[BarChart, GraphChart, LineChart, PieChart,
TitleComponent, TooltipComponent, LegendComponent, ToolboxComponent, CanvasRenderer]`. It never
imports or `use()`s `GridComponent` (required for any `grid` / `xAxis` / `yAxis` cartesian
chart) or `MarkLineComponent` (required for the Pareto 80%-reference `markLine`). ECharts 5
tree-shaking requires explicit registration of every component referenced in the option — this
is the documented contract and the whole point of the `echarts.use([...])` entry. A `grep` of
the entire `web/src` tree confirms `GridComponent` and `MarkLineComponent` appear nowhere.

Result: 3 of the 4 dashboard charts (`ParetoChart` bar+line, `TrendChart` line, `StageChart`
bar) depend on a cartesian grid; without `GridComponent` ECharts logs a component-not-registered
warning and the series do not render against axes. `ParetoChart` additionally references
`markLine` (line 62-66) for the D-04 "80% 关键少数" reference line — without `MarkLineComponent`
that headline visual silently disappears. Only `FiveMOneEChart` (pie) escapes because pies do
not need a grid.

**Fix:**
```ts
import { BarChart, GraphChart, LineChart, PieChart } from 'echarts/charts'
import {
  TitleComponent, TooltipComponent, LegendComponent, ToolboxComponent,
  GridComponent, MarkLineComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

echarts.use([
  BarChart, GraphChart, LineChart, PieChart,
  TitleComponent, TooltipComponent, LegendComponent, ToolboxComponent,
  GridComponent, MarkLineComponent,
  CanvasRenderer,
])
```

### CR-03: `v-model="localFilter.time_range as TimeRangePreset"` is an invalid `v-model` expression — fails `vue-tsc`, breaking the production build

**File:** `web/src/components/analytics/AnalyticsFilterBar.vue:107`
**Issue:** `v-model` takes a reactive property path; the template instead supplies a TypeScript
`as` assertion (`v-model="localFilter.time_range as TimeRangePreset"`). The Vue 3 SFC compiler
expands `v-model="expr"` into a read binding plus an `onUpdate:modelValue` handler that assigns
to `expr` (`$event => (localFilter.time_range as TimeRangePreset) = $event`). A type assertion
is not a valid assignment target, so `vue-tsc --noEmit` flags this as an error. Crucially,
`web/package.json` defines `"build": "vue-tsc --noEmit && vite build"` — the type-check gates
the production bundle, so this single expression **breaks `npm run build` for the whole
frontend** (and therefore the `//go:embed all:web/dist` single-binary delivery path).

**Fix:** Remove the cast — `v-model` already knows the ref's declared type:
```vue
<el-radio-group v-model="localFilter.time_range" @change="commit">
```

### CR-04: Pareto drilldown navigates to `/ncrs?defect=X&from=analytics` but `NcrListView` never applies the defect filter — the D-04 loop is broken

**File:** `web/src/views/NcrListView.vue:127-139` (banner), `:156` (filter input), `onMounted(fetchList)` at `:117`
**Issue:** `ParetoChart.onClick` pushes `{ path: '/ncrs', query: { defect: code, from: 'analytics' } }`
to implement the D-04 drilldown. `NcrListView` reads `$route.query.defect` only to render a
banner label ("筛选：不良分类 = {{ $route.query.defect }}"), but never assigns that value to
`filters.defect_code`, and `onMounted(fetchList)` runs `fetchList` with empty filters. The list
therefore shows **every NCR** while the banner explicitly claims a filter is active — the user
clicks a "welding-defect" Pareto bar and sees electrical, dimension, assembly, etc. NCRs too.

`fetchList` only sends `defect_code` to the API when `filters.defect_code` is truthy (line 42);
since nothing seeds it from the route, the API gets no defect filter.

**Fix:** Seed the filter (and trigger the first fetch) from the query param on mount:
```ts
import { useRoute } from 'vue-router'
const route = useRoute()

onMounted(() => {
  if (typeof route.query.defect === 'string' && route.query.defect) {
    filters.defect_code = route.query.defect
  }
  fetchList()
})
```
Optionally also `watch(() => route.query.defect, ...)` so re-clicking another Pareto bar while
already on the list updates the filter.

## Warnings

### WR-01: `ErrAnalyticsEmpty` / `ErrLibrarySearchFailed` are never returned by any analytics service method — handler mapping is dead code, DB errors fall through to HTTP 500

**File:** `internal/service/analytics/errors.go:11-16`, `internal/handler/analytics.go:181-194`, all five service methods
**Issue:** The scope contract states "service returns sentinel errors; handler maps to envelope.code
(analytics codes 10075=ErrAnalyticsEmpty, 10076=ErrLibrarySearchFailed)". But tracing every
service method:
- `ParetoByDefect` / `NGTrend` / `FiveMOneEDistribution` / `StageDistribution` return `[]T{}`
  on empty input (never `ErrAnalyticsEmpty`).
- `SearchLibrary` returns `[]LibraryEntry{}` on empty, and on DB error returns
  `fmt.Errorf("search library: %w", err)` — **not** `ErrLibrarySearchFailed`.

Consequently the two `case errors.Is(...)` branches in `writeAnalyticsError` (analytics.go:187-190)
are unreachable, and any DB failure from these endpoints hits the `default:` branch returning
`HTTP 500 "internal error"` instead of the documented `HTTP 200 + envelope code=10076`. The
codes 10075/10076, the re-export file `errors.go`, and the `ANALYTICS_CODES` map on the frontend
are all wired for a signal the backend never emits.

**Fix:** Either (a) make the services return the sentinels where intended (e.g. have
`SearchLibrary` translate `errors.Is(err, gorm.ErrRecordNotFound)`-style DB failures to
`ErrLibrarySearchFailed`, and decide on an explicit "empty = error vs empty = []" policy), or
(b) delete the dead sentinels/re-export/handler branches and the corresponding frontend
constants and update the plan to document the chosen "empty → `[]`" semantics. Do not leave the
mapping wired for a signal that never arrives.

### WR-02: `AnalyticsFilterBar` cascade race emits a filter carrying a stale, orphaned `batch_id`

**File:** `web/src/components/analytics/AnalyticsFilterBar.vue:64-80,90`
**Issue:** When the user changes product, Vue fires `@change="commit"` on the product select
**before** the `watch(() => localFilter.value.product_id, ...)` watcher runs. `commit()` does
`emit('update:filter', { ...localFilter.value })` — at that moment `localFilter.value.batch_id`
is still the old value (belonging to the *previous* product). The watcher then nulls
`batch_id`, but no second `commit()` fires for that nulling. The store receives a filter with
`product_id = newProduct` AND `batch_id = oldBatchFromOtherProduct`, and because the analytics
queries AND those filters together, the result set is empty until the user manually re-picks a
batch.

**Fix:** Either invoke `commit()` from inside the watcher (after nulling `batch_id`), or wrap
the null+commit in `nextTick` so they land in the same emission, e.g.:
```ts
watch(() => localFilter.value.product_id, (prodId) => {
  loadBatches(prodId)
  if (localFilter.value.batch_id !== null) {
    localFilter.value.batch_id = null
    commit() // emit the null'd batch together with the new product
  }
})
```

### WR-03: `SearchLibrary` LIKE pattern does not escape `%` / `_` wildcard metacharacters in user input

**File:** `internal/service/analytics/library.go:60-67`
**Issue:** The query is fully parameterized (no SQL injection — good), but `pattern := "%" + kw + "%"`
embeds the raw keyword. Any literal `%` or `_` in the user's search acts as a LIKE wildcard:
searching for `100%` matches every row, `v1.2_b` matches `v1X2Xb`, etc. For a problem-library
search where part numbers / defect codes routinely contain underscores (`ELECTRICAL-VOLT`,
`R-MP-100R-0603`) this silently broadens results in confusing ways.

**Fix:** Escape the metacharacters and (for SQL Server parity if the project ever switches per
CLAUDE.md's MySQL path) declare the ESCAPE clause:
```go
const escapeLike = func(s string) string {
    s = strings.ReplaceAll(s, `\`, `\\`)
    s = strings.ReplaceAll(s, `%`, `\%`)
    s = strings.ReplaceAll(s, `_`, `\_`)
    return s
}
pattern := "%" + escapeLike(kw) + "%"
q = q.Where(
    "problem_library.defect_code LIKE ? ESCAPE '\\' OR ...",
    pattern, pattern, pattern,
)
```
(SQLite honors `\` as an escape when `ESCAPE '\'` is supplied.)

### WR-04: `scripts/check_no_net_http.sh` fails open when `go list` errors

**File:** `scripts/check_no_net_http.sh:19-26`
**Issue:** The guard runs `service_with_nethttp="$(go list -deps ./internal/service/... 2>/dev/null | grep -E '^net/http$' || true)"`.
If `go list` fails (compile errors anywhere in the dependency graph, missing go.mod, wrong
working tree, stale cache), stderr is discarded and the `|| true` masks the non-zero exit, so
`service_with_nethttp` becomes the empty string and the script prints `OK: ... 干净` and exits 0.
The very condition the ENG-01 proof-point guard is supposed to catch is also the condition that
disables the guard.

**Fix:** Separate the `go list` failure path from the grep result and fail closed:
```bash
list_out="$(go list -deps ./internal/service/... 2>&1)" || {
    echo "VIOLATION: go list failed — cannot verify layering:"
    echo "$list_out"
    exit 1
}
if echo "$list_out" | grep -Eq '^net/http$'; then
    echo "VIOLATION: ..."; exit 1
fi
```

### WR-05: `seedNcrSpec` for NCR#3 sets `SignByUsername` and `HasICA` but `seedNcrsInto` never reads them — misleading dead config

**File:** `internal/db/seed.go:1302-1317` (spec), `:1336-1476` (seedNcrsInto)
**Issue:** NCR#3's spec is declared with `SignByUsername: "admin"` and `HasICA: true`, and the
docstring describes it as "已结案" (closed) with the full 8D flow. But `seedNcrsInto` only honors
`HasTeam` and `HasCauses` — there is no branch that reads `SignByUsername` (so `signed_by` /
`signed_at` stay NULL) nor `HasICA` (and `seedNcrIcaScopesInto` only ever targets
`NCR-20260808-002`, never NCR#3). The NCR is inserted as `status=closed` with no signature and
no ICA scopes, contradicting the spec. The library entry created by
`seedProblemLibraryForNcr3` papers over this for ANLY-05, but anyone reading the spec vs. the DB
will be misled, and a future state-machine validation that requires `signed_at` before `closed`
would reject this row.

**Fix:** Either implement the `SignByUsername` / `HasICA` branches in `seedNcrsInto`, or remove
those two fields from NCR#3's spec and adjust the docstring to say "closed via direct DB insert
for demo; signature/ICA intentionally omitted".

## Info

### IN-01: `parseUintPtr` parses `uint64` then narrows to `uint` — silent truncation on 32-bit builds

**File:** `internal/handler/analytics.go:200-210`
**Issue:** `strconv.ParseUint(s, 10, 64)` accepts up to 2^64−1, then `u := uint(n)` narrows. On
a 32-bit target (`GOARCH=386`, `arm`) a `product_id` / `batch_id` above 2^32−1 silently wraps,
producing a different ID than the caller sent. The server is realistically 64-bit and IDs are
small, so impact is negligible, but the bit size should match the destination type or be
validated.

**Fix:** `strconv.ParseUint(s, 10, 32)` (or `bits.UintSize`-aware) to fail closed on out-of-range
input rather than wrap.

### IN-02: `web/src/types/analytics.ts` declares optional `LibraryEntry.ncr_title` but the backend never sends it

**File:** `web/src/types/analytics.ts:54`, `internal/service/analytics/service.go:196-205`
**Issue:** The TS `LibraryEntry` includes `ncr_title?: string`, but the Go `LibraryEntry` struct
has no `Title` field and the SELECT in `library.go` does not pull `ncrs.title`. The field is
always `undefined`. Either dead (remove) or an unfinished feature (the table does not render a
title column either).

### IN-03: `NGTrend` groups on `strftime('%Y-%m-%d', test_records.tested_at)` — NULL `tested_at` would collapse into a single bogus date bucket

**File:** `internal/service/analytics/trend.go:56,69`
**Issue:** `strftime` returns NULL for NULL input; SQLite GROUP BY folds all such rows under a
NULL key, which scans into Go `string` as `""`. All NULL-tested_at records would aggregate into
a single `TrendPoint{Date: ""}`. The `TestRecord` model currently requires `tested_at` on the
submit path so this is not reachable today, but there is no DB-level NOT NULL constraint backing
it, so a future code path or migration drift could surface a spurious empty-date point.

**Fix (defense-in-depth):** add `Where("test_records.tested_at IS NOT NULL")` to both subqueries
in `NGTrend`.

---

_Reviewed: 2026-08-09_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
