# Pitfalls Research

**Domain:** Go + Vue 3 manufacturing test-management MVP
**Researched:** 2026-08-08
**Confidence:** MEDIUM (stack/design-specific failure modes are high confidence; library-version edge behavior should be rechecked during implementation)

## Critical Pitfalls

### Pitfall 1: Cross-compile breaks because cgo re-enters the dependency graph

**What goes wrong:** `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` fails, or produces a binary that cannot initialize SQLite, because a transitive package imports `mattn/go-sqlite3` or another cgo-backed dependency. A local Windows build can pass while the Linux release fails.

**Why it happens:** The driver choice is made in `go.mod`, but developers inspect only direct imports. Build tags and indirect dependencies can hide cgo until the target build.

**How to avoid:** Lock the DB driver to `github.com/glebarez/sqlite`; reject `mattn/go-sqlite3` in dependency review. Add a CI/Make target that runs `go list -deps` plus a Linux cross-build with `CGO_ENABLED=0`. Keep the embed build in the same release target and smoke-test the resulting binary on Linux (or a Linux runner).

**Warning signs:** `go env CGO_ENABLED` is 1; `go list -deps` contains `go-sqlite3`; build output mentions gcc; only `go test` on Windows has been run; no reproducible release command exists.

**Phase to address:** Phase 1, project foundation and delivery skeleton; verify again in the final delivery phase.

---

### Pitfall 2: `go:embed` makes build order and asset layout part of correctness

**What goes wrong:** `go build` fails because `web/dist` does not exist, the binary serves a blank page because `index.html` was not embedded, or SPA fallback fails for nested routes. `all:web/dist` may include files that a plain pattern would omit, while underscore-prefixed files unexpectedly change the embedded set. An empty directory cannot satisfy an embed pattern.

**Why it happens:** Developers build the Go binary before Vite, leave a clean checkout with no `dist`, or confuse filesystem presence with embeddable files. The `all:` prefix and `embed.FS` URL path are easy to get subtly wrong.

**How to avoid:** Make `make build` an explicit `npm ci && npm run build && go build` pipeline; fail early with a clear check for `web/dist/index.html`. Add a test that opens the embedded index and a nested SPA URL. Keep generated `dist` out of source control, and do not use placeholder empty directories as a build workaround. Test both API paths and client-side history fallback from the packaged binary.

**Warning signs:** A fresh clone cannot run the release command; developers manually copy `dist`; `/login` works only after client navigation; `go:embed` errors mention no matching files; build behavior differs between IDE and Makefile.

**Phase to address:** Phase 1, before feature work; release packaging is a final regression gate.

---

### Pitfall 3: GORM migrations and seeds silently diverge from the intended SQLite schema

**What goes wrong:** AutoMigrate adds columns but does not provide a reliable versioned migration history; renamed/removed fields remain, constraints/indexes differ, or a future MySQL switch behaves differently. SQLite's limited `ALTER TABLE` support makes destructive changes awkward. Re-running startup seeds creates duplicate users, columns, or dictionaries.

**Why it happens:** AutoMigrate is treated as a complete migration system, and seed code uses unconditional `Create` rather than stable natural keys/upserts. SQLite's permissive typing and constraint behavior hide errors during development.

**How to avoid:** Use AutoMigrate only for the greenfield MVP bootstrap, document that limitation, and centralize schema changes in a migration function with an explicit schema/version marker before any non-additive change. Use unique indexes for codes/usernames and idempotent `Where(...).FirstOrCreate` or guarded upserts for seeds. Test startup twice against the same DB and inspect schema/indexes in a clean DB and an upgraded DB.

**Warning signs:** Startup modifies schema without logging what changed; seed counts increase after every restart; no unique constraints on business codes; tests use only a fresh in-memory DB; a field rename is planned as a casual struct edit.

**Phase to address:** Phase 1 database foundation; schema-change policy must be decided before all 20+ entities are added.

---

### Pitfall 4: SQLite write contention appears as intermittent `database is locked`

**What goes wrong:** Cron cleanup/report jobs and HTTP handlers issue overlapping writes. Requests intermittently fail, especially during attachment cleanup, bulk reorder, or imports; retrying blindly can duplicate side effects.

**Why it happens:** SQLite permits concurrent reads but serializes writes. Default connection pooling, long transactions, and a background goroutine sharing the DB can hold locks longer than expected.

**How to avoid:** Configure SQLite pragmas appropriate to the driver (WAL where supported, busy timeout), cap write concurrency with a single writer connection or application mutex for MVP, and keep transactions short. Ensure cron jobs do not run concurrently with themselves, and make cleanup/report operations idempotent. Add an integration test that runs HTTP writes while cleanup executes and asserts bounded retries/no data loss.

**Warning signs:** Failures disappear when cron is disabled; `database is locked` is seen only under parallel tests; transactions include file I/O or report rendering; connection pool has multiple writers without a contention test.

**Phase to address:** Phase 1 DB runtime setup, then Phase 3 attachments/scheduler where contention is introduced.

---

### Pitfall 5: Master/detail/attachment writes are only partially transactional

**What goes wrong:** A `TestRecord` exists without items, item rows exist without confirmed attachments, or physical files remain after a DB rollback. NG-to-NCR creation can also lose source context if it is split across requests.

**Why it happens:** Service methods call repositories independently, and file upload side effects are mistaken for database transactions. HTTP handlers may return success before all related writes finish.

**How to avoid:** Put the business operation in one service method and one `db.Transaction` covering record, items, attachment status transitions, and source IDs. Validate all rows before opening/committing the transaction. Use a temp-file upload phase, then atomically confirm DB references; on rollback remove newly staged files, and run orphan cleanup as a safety net. Test failures injected at each write boundary.

**Warning signs:** Handler directly calls multiple repositories; attachments are marked confirmed before the parent ID is committed; rollback tests assert only HTTP status; file cleanup is never exercised.

**Phase to address:** Phase 2 test-record/dynamic form and Phase 3 attachment lifecycle.

---

### Pitfall 6: Gin middleware registration leaves an RBAC hole

**What goes wrong:** JWT runs after a protected handler, or a route is registered outside the authenticated/RBAC group. `v-perm` hides a button but a direct API call can still reorder cards, delete columns, or advance 8D steps.

**Why it happens:** Gin groups are assembled in multiple files and middleware is attached inconsistently. Frontend permissions are confused with authorization, and route tests cover only the happy path.

**How to avoid:** Define one router composition point: public routes, `AuthRequired`, then permission-specific groups. Put authorization in service methods too for ownership rules such as tester-only task moves. Maintain a permission-to-route table and table-driven tests for anonymous, wrong-role, and allowed requests; verify frontend `v-perm` is UX only.

**Warning signs:** A route handler can be reached without a middleware test; permissions exist only in Vue; route registration is spread across modules; changing a group does not trigger an authorization test.

**Phase to address:** Phase 1 auth/RBAC, before CRUD and board endpoints.

---

### Pitfall 7: vuedraggable state and optimistic rollback become inconsistent

**What goes wrong:** `v-model` mutates Pinia's list before the request, cross-column moves update one list but not the other, stale indices update the wrong task after a drop, or a failed request restores an old snapshot and erases a later successful drag. `:move` returning `false` may block only the visual move while a persistence handler still writes.

**Why it happens:** The component emits mutable array changes, while the API uses IDs and server ordering. Indexes are captured across reactive updates, and optimistic requests are allowed to race without sequencing.

**How to avoid:** Treat task IDs and server-returned ordering as canonical; in `@end`, derive source/target column and IDs from the event, not saved indexes. Make `:move` a pure synchronous guard for `is_blocked`/RBAC. Snapshot the affected columns by value, assign a client operation ID, serialize or cancel board mutations, and rollback only if the failed operation is still current. Have the API accept a complete ordered ID list and return canonical state; test blocked, cross-list, rapid double-drop, and forced-failure cases.

**Warning signs:** Drag code uses array index as identity; rollback is one global `JSON.stringify(tasks)` snapshot; two drops can be in flight; UI and API disagree after refresh; blocked cards move briefly and then snap back.

**Phase to address:** Phase 1 board implementation, with dedicated failure-path acceptance tests before moving on.

---

### Pitfall 8: Dynamic Element Plus form paths stop `validate()` from finding rows

**What goes wrong:** Add/remove rows appear to work, but form validation returns success, highlights the wrong row, or leaves removed-row errors. Hard-coded `items.0.measured_value` paths break after reorder; using a field name instead of a template-literal path causes the classic abandonment of whole-form validation.

**Why it happens:** `el-form-item` registration is path-based and index-sensitive. Rules are attached to the wrong component or rows are keyed by index, so Vue reuses validation state incorrectly.

**How to avoid:** Use `:prop="`items.${index}.measured_value`"`, stable row keys, and rules compatible with the actual model type. After insert/delete/reorder, call field cleanup/reset as needed and validate the final model, not stale refs. Add tests for empty rows, non-numeric values, boundary LSL/USL, delete-middle-row, and full `formRef.validate()`.

**Warning signs:** Validation passes with an empty dynamic row; error text follows the wrong row; code contains manual loops replacing `validate()`; rows use `:key="index"`.

**Phase to address:** Phase 1 dynamic test form; do not defer validation polish.

---

### Pitfall 9: Virtualized table and charts are treated as ordinary DOM/widgets

**What goes wrong:** `el-table-v2` renders incorrect cells after dynamic column hide/show, columns have unstable widths/config keys, or 20+ columns cause expensive rerenders. ECharts Pareto bars and cumulative line use incompatible axis scales, so the 80% line is visually misleading. Force-directed graphs thrash on layout; fishbone SVG hit targets drift from the visible 60-degree ribs and three-level nodes become unusable.

**Why it happens:** Virtual tables require stable row/column identity and explicit sizing; charts require transformed, aligned data and lifecycle disposal. SVG coordinate math is often hard-coded for one viewport, while event targets are too small.

**How to avoid:** Build a column schema with stable keys, measured/fixed widths, visibility as derived state, and preserve scroll/selection by IDs. For Pareto, sort server data, compute cumulative percentages once, configure separate 0–count and 0–100 axes, and test the 80% markLine against known data. Limit graph nodes/edges, dispose ECharts on unmount, and disable unnecessary animation. Compute fishbone coordinates from viewBox dimensions, render enlarged invisible hit areas, and test resize, zoom, add/delete, and drill-down persistence.

**Warning signs:** Column order changes data cells; chart's cumulative line exceeds 100%; graph freezes with seed data; fishbone clicks require pixel precision; resize changes labels but not hit areas.

**Phase to address:** Phase 2 material/charts and Phase 3 fishbone/reporting; spike each visual component with representative seed data first.

---

### Pitfall 10: Attachment upload lifecycle is mistaken for a single upload request

**What goes wrong:** Multi-file `el-upload` override reports one aggregate success, loses per-file progress/errors, confirms files before the parent entity exists, or leaves temp DB rows and files after cancellation. Preview code also assumes MIME/extension equivalence.

**Why it happens:** `:http-request` bypasses Element Plus's default request contract, so the custom function must call each file's `onProgress`, `onSuccess`, and `onError`. Temp-to-confirmed is a state machine, not a boolean flag.

**How to avoid:** Define an explicit upload API returning attachment IDs, implement per-file callbacks and cancellation, and distinguish `temp`, `confirmed`, and failed/deleted states. Confirm only inside the parent transaction; use server-side MIME/size/path validation and safe generated filenames. Test partial failure, retry, form abandonment, and cleanup while a file is still uploading.

**Warning signs:** UI shows success when one of several files failed; attachment rows have no parent/context; cleanup deletes files still referenced; stored paths use user filenames directly.

**Phase to address:** Phase 2 test submission and Phase 3 attachment hardening.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Use AutoMigrate forever | Fast greenfield setup | No reliable upgrade/rename path | MVP only, with schema version and no destructive changes |
| One global board snapshot for rollback | Simple optimistic UI | A failed old request erases newer work | Never once concurrent drags are possible; serialize operations |
| Frontend-only permission checks | Fast demo | Direct API calls bypass RBAC | Never |
| Store uploaded files under original names | Easy debugging | Path traversal, collisions, unsafe serving | Never |
| Render all material rows without virtualization | Less setup | UI collapses with realistic data | Only for a tiny seed/demo fallback |
| Make PDF export browser-print only | Avoids server PDF dependency | Output varies by browser and lacks deterministic artifact | Acceptable for showcase MVP if documented and tested in target browser |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Vite + Go embed | Build Go before `web/dist` or assume dev proxy proves production works | Separate dev proxy from a release build smoke test of the embedded binary |
| GORM + SQLite | Assume MySQL semantics for DDL, locking, and constraints | Test SQLite behavior explicitly; keep DB operations short and migration policy explicit |
| Element Plus upload | Override request without honoring per-file callbacks | Implement the full `UploadRequestOptions` lifecycle and attachment state transitions |
| ECharts | Feed unsorted categories and percentages directly to dual axes | Normalize/sort data server-side or in one chart adapter and assert axis ranges |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| SQLite concurrent writers | 500/locked errors, slow requests | WAL/busy timeout, short transactions, bounded writer concurrency | Often visible with one cron plus a few simultaneous writes |
| Force graph unconstrained | High CPU, dragging never settles | Cap displayed neighborhood, disable animation, dispose/reuse chart | Hundreds of nodes/edges in one material neighborhood |
| Non-virtual 20+ column table | Scroll jank and excessive DOM nodes | `el-table-v2`, stable column schema, server pagination | A few thousand rows or frequent column changes |
| Re-rendering every board card on drag | Flicker and stale rollback state | Normalize by ID, update affected columns only | Around 50+ cards or rapid drops |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Trust `v-perm`/disabled drag as authorization | Unauthorized users mutate board/NCR data through API | Gin middleware plus service-layer permission and ownership checks |
| Accept client-supplied stored path or MIME | Path traversal, overwrite, malicious download | Generate storage names, canonicalize under upload root, validate size/type server-side |
| Confirm attachment by arbitrary `biz_id` | Attach files to another user's/task's record | Confirm only after authorized parent transaction and validate `biz_type` |
| Put JWT middleware on a broad group but register exceptions later | Unprotected endpoint or inconsistent role behavior | Central route composition and anonymous/wrong-role integration tests |

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| Blocked task still appears draggable | Users lose trust when drop silently reverts | Disable with `:move`, show reason, and enforce same rule server-side |
| Optimistic failure has no visible recovery | User cannot tell whether order persisted | Restore affected columns, show error, and offer refresh/retry |
| Dynamic form validates only on submit with vague errors | Testers miss which measurement is invalid | Inline row-level errors, unit/spec display, boundary-value verdict preview |
| Fishbone has tiny or drifting click targets | 8D root-cause entry feels broken | Enlarged hit regions, stable viewBox coordinates, explicit selected/root state |

## "Looks Done But Isn't" Checklist

- [ ] **Release build:** `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` succeeds from a clean checkout and embedded SPA fallback works.
- [ ] **Database bootstrap:** second startup does not duplicate seeds; migration and unique constraints are tested on an existing DB.
- [ ] **RBAC:** direct API calls as viewer/wrong owner are rejected, not merely hidden in Vue.
- [ ] **Board:** blocked, cross-column, rapid consecutive, and failed persistence drags preserve correct order.
- [ ] **Test record:** `formRef.validate()` catches an invalid dynamic row after middle-row deletion/reorder.
- [ ] **Atomicity:** injected failure leaves no partial master/detail/confirmed attachment records.
- [ ] **Attachments:** multi-file partial failure, cancellation, abandoned temp upload, and scheduled cleanup all work.
- [ ] **Charts/visuals:** Pareto 80% line uses the percentage axis; graph and fishbone remain usable with representative data and resize.
- [ ] **Main loop:** product → batch → task → measurement → NG → NCR/8D → report → Pareto is demonstrable with seed data.

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| cgo dependency discovered late | HIGH | Replace driver, tidy modules, add cross-build gate, then retest DB bootstrap; do not patch around gcc on the target |
| Embed/release failure | MEDIUM | Make frontend build a prerequisite, add packaged-binary smoke test, and document one release command |
| Migration/seed drift | HIGH | Freeze schema, dump/inspect DB, add versioned corrective migration and unique keys; recreate demo DB if no upgrade promise exists |
| SQLite locks | MEDIUM | Stop overlapping jobs, shorten transactions, configure timeout/WAL, serialize writes, and reproduce with a concurrency test |
| Partial transaction/attachments | HIGH | Move orchestration into service transaction, introduce temp staging and compensating file deletion, then inject failures |
| Board/form reactivity bug | MEDIUM-HIGH | Reduce to ID-based state, stable keys, serialized operations, and component-level failure tests before adding polish |
| Visualization scope overrun | MEDIUM | Use fixed demo data and simplify interactions; preserve the main-loop chart, defer graph polish and deep fishbone features |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| cgo and embed build failures | Phase 1 Foundation | Clean Linux amd64 cross-build and packaged SPA smoke test |
| GORM drift and seed duplication | Phase 1 Foundation | Restart twice; inspect schema/indexes on fresh and upgraded DB |
| SQLite writer contention | Phase 1 + Phase 3 Scheduler/attachments | Parallel write plus cron integration test |
| JWT/RBAC route bypass | Phase 1 Auth | Unauthorized and wrong-role API test matrix |
| Board drag/rollback races | Phase 1 Board | Forced 500, blocked, cross-list, rapid-drop tests |
| Dynamic form prop validation | Phase 1 Test form | Full `validate()` tests after add/delete/reorder and boundary values |
| Atomic record/detail/attachment writes | Phase 2 Test records | Failure injection proves all-or-nothing DB state |
| Upload lifecycle/orphan files | Phase 2/3 Attachments | Partial upload, abandonment, cleanup, and retry tests |
| Virtual table and force graph overload | Phase 2 Materials | Representative row/node benchmark and resize/column-toggle checks |
| Pareto dual-axis errors | Phase 3 Reports | Known dataset verifies sorted bars, cumulative 0–100%, and 80% marker |
| Fishbone coordinate/hit-target failures | Phase 3 NCR/8D | Resize, drill-down, root selection, and persistence acceptance test |

## Schedule Risk and Scope-Cut Order

The 12-module plan is not realistically equal to 16 person-days: board drag/rollback, dynamic validation, attachments, fishbone SVG, report export, scheduler, SSE import, DSL parsing, and force graphs each contain integration work hidden behind a small feature list. The most existential risk is polishing side modules while the quality loop remains disconnected.

Cut scope in this order if behind schedule:

1. **Mock ERP/MES sync** (D14): keep a static sync-log screen or remove it; it adds no main-line value.
2. **Excel streaming import + SSE + failed-row export**: keep manual seed/CRUD data for the demo.
3. **Scheduler management UI and automatic report job**: retain a callable cleanup/report service or a manual trigger.
4. **Material DSL, saved column schemes, and force-directed graph**: retain basic material CRUD/list, or defer the entire material module if necessary.
5. **Attachment previews beyond images/download**: retain multi-upload and temp→confirmed cleanup; PDF/Excel preview can be deferred.
6. **Advanced NCR interactions**: retain D1–D8 state flow and structured causes; reduce fishbone to a fixed editable 5M1E view and defer three-level polish/5Why.
7. **Extra reports/problem recommendations**: retain the Pareto chart and one NG summary; defer trend, recommendation search, and secondary charts.

Do **not** cut product → batch → task board → dynamic measurement with OK/NG → NG-to-NCR → minimal 8D → report/Pareto, nor backend RBAC, transaction boundaries, cross-build, or orphan cleanup. Those are the showcase's stated core value and engineering proof.

## Sources

- `D:\code\ClaudeCode\ProMgr\.planning\PROJECT.md` — constraints, core-value priority, stack and delivery decisions (HIGH for project-specific scope).
- `D:\code\ClaudeCode\ProMgr\docs\plans\2026-08-08-mfg-test-platform-design.md` — authoritative architecture, module details, known technical hurdles, and 16-day schedule (HIGH for project-specific design).
- Go `embed` package documentation: https://pkg.go.dev/embed (MEDIUM; verify exact toolchain behavior during implementation).
- Go cgo documentation: https://go.dev/wiki/cgo (MEDIUM).
- GORM migration documentation: https://gorm.io/docs/migration.html (MEDIUM).
- Gin middleware documentation: https://gin-gonic.com/en/docs/examples/using-middleware/ (MEDIUM).
- Element Plus Form and Upload documentation: https://element-plus.org/en-US/component/form.html and https://element-plus.org/en-US/component/upload.html (MEDIUM; version-specific APIs should be checked).
- Element Plus Table V2 documentation: https://element-plus.org/en-US/component/table-v2.html (MEDIUM).
- Apache ECharts documentation: https://echarts.apache.org/en/option.html (MEDIUM).

---
*Pitfalls research for: Go + Vue 3 manufacturing test management MVP*
*Researched: 2026-08-08*
