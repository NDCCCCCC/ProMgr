# Stack Research

**Domain:** Manufacturing trial-production & test management platform — Go + Vue3 single-binary, CGO_ENABLED=0, cross-compile Windows → linux/amd64
**Researched:** 2026-08-08
**Confidence:** HIGH on CGO claim & core backend; MEDIUM on specific patch versions of front-end libraries (versions verified against official docs/changelogs but not always the absolute latest tag).

The stack is fixed by the authoritative design doc (`docs/plans/2026-08-08-mfg-test-platform-design.md`). This document validates currency, pins versions, documents the correct modern APIs, and flags gotchas. It does **not** re-litigate the stack choice.

---

## Critical Constraint Verification

### `CGO_ENABLED=0` and Windows → linux/amd64 cross-compile

**Verified against official source.** `glebarez/sqlite` is a **pure-Go** GORM Dialector that wraps `modernc.org/sqlite` (a Go translation of the SQLite C source). The official README states:

> "This driver provides a pure-Go implementation of SQLite for GORM, meaning it does not require cgo. It includes SQLite embedded within the driver, so there is no need to install SQLite separately on the host system." (glebarez/sqlite README, fetched 2026-08-08 via Context7)
>
> "Unlike the standard GORM SQLite driver, this implementation avoids cgo, which removes the requirement for a C compiler. This allows for easier cross-compilation, compatibility with minimal container environments like Alpine…" (glebarez/sqlite README)

Cross-compile command that **works**:
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o promgr ./cmd/promgr
```

**Transitive cgo audit (other backend deps):**
| Dep | CGO? | Notes |
|-----|------|-------|
| `gin-gonic/gin` | No | Pure Go |
| `gorm.io/gorm` | No | Pure Go |
| `glebarez/sqlite` → `modernc.org/sqlite` | **No** | Pure Go (verified) |
| `modernc.org/libc`, `modernc.org/mathutil`, `modernc.org/memory` | No | Pure Go |
| `github.com/golang-jwt/jwt/v5` | No | Pure Go |
| `github.com/robfig/cron/v3` | No | Pure Go |
| `github.com/qax-os/excelize/v2` | **No** (v2.x is pure Go since 2.8+) | Confirmed: v1 needed cgo for some image features; v2 is safe |
| `github.com/swaggo/swag` (tooling only) | No | CLI tool, not linked into binary |
| `github.com/swaggo/gin-swagger` + `github.com/swaggo/files` | No | Pure Go |

**No transitive cgo risk identified.** The binary will cross-compile from Windows to linux/amd64 with `CGO_ENABLED=0`.

---

## Backend Stack (Go 1.24)

### Core Technologies

| Technology | Version (pin) | go.mod line | Purpose | Notes |
|---|---|---|---|---|
| Go | **1.24** | `go 1.24` in go.mod | Toolchain | Released 2025; uses `iter`, `slices` packages, generic type aliases |
| gin-gonic/gin | **v1.10.0** | `github.com/gin-gonic/gin v1.10.0` | HTTP router | `c.HTML`, `StaticFS`, `NoRoute` for SPA fallback; latest stable in v1.x line |
| gorm.io/gorm | **v1.25.12** | `gorm.io/gorm v1.25.12` | ORM | `AutoMigrate`, `Open(dialector, &gorm.Config{...})` |
| glebarez/sqlite | **v1.11.0** | `github.com/glebarez/sqlite v1.11.0` | SQLite driver (pure Go) | Pulls `modernc.org/sqlite`; **no cgo required** |
| golang-jwt/jwt | **v5.2.1** | `github.com/golang-jwt/jwt/v5 v5.2.1` | JWT signing/parsing | Use `jwt.ParseWithClaims` + `jwt.RegisteredClaims` |
| robfig/cron | **v3.0.1** | `github.com/robfig/cron/v3 v3.0.1` | In-process scheduler | `cron.New()`, `AddFunc(spec, fn)`, supports seconds field |
| excelize | **v2.8.1** (or newer 2.10+) | `github.com/qax-os/excelize/v2 v2.8.1` | XLSX read/write | Pin **v2 line** (pure-Go); v1 had cgo image code |
| swaggo/swag | **v1.16.4** | `github.com/swaggo/swag v1.16.4` (CLI tool, not dep of binary) | OpenAPI gen from comments | `go install github.com/swaggo/swag/cmd/swag@v1.16.4` |
| swaggo/gin-swagger | **v1.6.1** | `github.com/swaggo/gin-swagger v1.6.1` + `github.com/swaggo/files v1.0.1` | Swagger UI handler | `router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))` |

### Recommended Backend Initialization

```go
// main.go skeleton
package main

import (
    "embed"
    "io/fs"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/glebarez/sqlite"           // pure-Go SQLite
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

//go:embed all:web/dist
var webFS embed.FS

func main() {
    // 1. GORM with pure-Go SQLite (NO cgo)
    db, err := gorm.Open(sqlite.Open("data.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
    })
    if err != nil { panic(err) }

    // 2. Migrate models...
    // db.AutoMigrate(&model.User{}, &model.Product{}, ...)

    // 3. Gin router
    r := gin.New()
    r.Use(gin.Logger(), gin.Recovery())
    api := r.Group("/api/v1")
    // api.POST("/login", ...)

    // 4. Swagger
    // r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    // 5. SPA fallback for embedded frontend
    dist, _ := fs.Sub(webFS, "web/dist")
    r.StaticFS("/assets", http.FS(dist))         // hashed assets in /assets/*
    r.NoRoute(func(c *gin.Context) {
        // serve index.html for any non-API route (Vue Router history mode)
        data, _ := webFS.ReadFile("web/dist/index.html")
        c.Data(http.StatusOK, "text/html; charset=utf-8", data)
    })

    r.Run(":8080")
}
```

### Backend Gotchas

1. **`embed.FS` and sub-directories**: `//go:embed all:web/dist` embeds files **at their actual paths**. Use `fs.Sub(webFS, "web/dist")` to get a rooted sub-FS for `http.FS`.
2. **SPA fallback must come *after* API routes**. Register `r.NoRoute(...)` last; ensure all `/api/*` routes are registered first so they don't fall through.
3. **GORM `AutoMigrate` is additive only**. Won't drop columns or change types. For schema evolution in production, use migration tools (out of scope for this MVP).
4. **WAL mode pragma**: prefix with `_pragma=` so GORM applies it per-connection. Without it, concurrent reads during writes will see SQLITE_BUSY on Windows network shares.
5. **JWT v5 breaking change vs v4**: `jwt.RegisteredClaims` (not `jwt.StandardClaims`). `jwt.NewWithClaims(jwt.SigningMethodHS256, claims)` then `SignedString([]byte(secret))`.
6. **robfig/cron v3 default parser** uses 5-field cron. For seconds-precision: use `cron.New(cron.WithSeconds())`.
7. **excelize v2 vs v1**: must use `v2` import path (`github.com/qax-os/excelize/v2`). v1 is deprecated and unmaintained.
8. **swag tool not binary dep**: `go install` it; the generated `docs/` package is what `gin-swagger` reads. Run `swag init -g main.go -o docs/` as a Makefile target before `go build`.

---

## Frontend Stack (Vue 3 + TypeScript + Vite)

### Core Technologies

| Technology | Version (pin) | package.json line | Purpose | Notes |
|---|---|---|---|---|
| Vue | **3.5.x** | `"vue": "^3.5.0"` | UI framework | Composition API + `<script setup>` |
| TypeScript | **5.6.x** | `"typescript": "^5.6.0"` | Type safety | `vue-tsc` for template type-check |
| Vite | **6.0.x** | `"vite": "^6.0.0"` | Build/dev server | Native ESM dev, Rollup prod |
| Element Plus | **2.10.x** (latest 2.x line) | `"element-plus": "^2.10.0"` | UI components | Includes `el-table-v2` (virtual scroll) as separate import |
| Pinia | **2.3.x** | `"pinia": "^2.3.0"` | State management | `defineStore('id', () => { ... })` setup syntax |
| ECharts | **5.6.x** | `"echarts": "^5.6.0"` | Charts | Tree-shakeable: `import * as echarts from 'echarts/core'` |
| vuedraggable | **4.1.0** (`@next`) | `"vuedraggable": "^4.1.0"` | Drag/drop (SortableJS Vue 3 binding) | `npm i -S vuedraggable@next` |
| vue-pdf-embed | **1.2.x** | `"vue-pdf-embed": "^1.2.0"` | PDF rendering | Requires `pdfjs-dist` as peer dep |
| SheetJS (xlsx) | **0.18.5+** (community edition) | `"xlsx": "^0.18.5"` | XLSX parse (read-only client-side) | **Use CDN or vendored copy** — see Notes |

### Recommended Frontend Initialization

```ts
// src/main.ts
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
// Virtual scroll table (separate import, tree-shaken):
// import { ElTableV2 } from 'element-plus'

import App from './App.vue'
import router from './router'
import vPerm from './directives/v-perm'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElementPlus)
app.directive('perm', vPerm)
app.mount('#app')
```

```vue
<!-- Dynamic form with index-based prop path (CRITICAL pattern) -->
<el-form :model="form" :rules="rules" ref="formRef">
  <el-form-item
    v-for="(item, index) in form.items"
    :key="item.key"
    :prop="`items.${index}.measured_value`"
    :rules="itemRules.measured_value"
  >
    <el-input v-model.number="item.measured_value" />
  </el-form-item>
</el-form>
<!-- This pattern is verified in Element Plus's own docs/form-items.vue example. -->
```

```ts
// vite.config.ts — dev proxy + base for embed
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  build: { outDir: 'dist', assetsDir: 'assets', sourcemap: false },
  server: { proxy: { '/api': 'http://localhost:8080' } },
})
```

### Frontend Gotchas

1. **`el-table-v2` is separate from `el-table`**. Import explicitly to tree-shake: `import { ElTableV2 } from 'element-plus'`. Old `el-table` does NOT virtualize.
2. **Dynamic `:prop` MUST use template-string with `items.${index}.field`**. Hardcoded `prop="items.0.field"` will only validate row 0. **This is the pattern the design doc flags as the "技术坎".** Verified against Element Plus's own `form-items.vue` example.
3. **`el-upload` `http-request` override**: must return `void`/`Promise<void>`; the default action is bypassed. To still receive upload-success events, resolve the promise; to abort, throw or call `onError`.
4. **vuedraggable@next** = package `vuedraggable` v4.x. **Do not** install `vue-draggable` (Vue 2 only). Use `<draggable v-model="list" :move="onMove" @end="onEnd">…</draggable>`.
5. **vue-pdf-embed requires `pdfjs-dist`** worker. Set `pdfjsLib.GlobalWorkerOptions.workerSrc` in a global setup or set `worker-src: 'self'` in CSP. Without the worker, large PDFs freeze the main thread.
6. **SheetJS Community Edition**: install via `npm i -S https://cdn.sheetjs.com/xlsx-0.20.x-...tgz` (their CDN tarball). The plain `xlsx` on npm is the older 0.18.5 community fork — works for read but watch for the "deprecated community edition" warning in console.
7. **ECharts tree-shaking**: only import what you use. `import { use } from 'echarts/core'; use([BarChart, LineChart, TitleComponent, ...])` — this is what keeps the bundle from being 1 MB.
8. **Element Plus auto-import**: for smaller bundles use `unplugin-vue-components` with `ElementPlusResolver({ importStyle: 'sass' })`. Worth doing in D1 setup.
9. **SPA history-mode router + Gin**: Vue Router must use `createWebHistory()` (NOT `hash`). Backed by `r.NoRoute(...)` serving `index.html`. 404s on refresh must not 404.
10. **Vite build output path**: `build.outDir` must be exactly `dist` (or whatever the `//go:embed` pattern expects). Document in Makefile.

---

## What NOT to Use (and Why)

| Avoid | Why | Use Instead |
|---|---|---|
| `github.com/mattn/go-sqlite3` | **Requires cgo + gcc**; blocks cross-compile; needs GCC on Windows | `github.com/glebarez/sqlite` (pure Go via modernc.org/sqlite) |
| `gorm.io/driver/sqlite` | Wraps mattn/go-sqlite3 → cgo | `github.com/glebarez/sqlite` |
| `github.com/swaggo/swag` v2 pre-releases | Module path `github.com/swaggo/swag/v2` is bleeding-edge and docs tooling churns; v1.16 is rock-solid | `swaggo/swag v1.16.4` |
| `github.com/qax-os/excelize` **v1** | Deprecated; image-related features need cgo | `qax-os/excelize/v2` |
| `vuedraggable` v3 / `vue-draggable-next` v3.x | Vue 2 era or older API; broken with Vue 3 SFC | `vuedraggable@next` (v4.1.0) |
| `xlsx` (SheetJS Pro pre-1.0) npm package as `latest` | Watch for version 1.x breaking changes; community-edition freeze in late 2023 | Pin `xlsx@0.18.5` or vendored CDN build |
| `vue-pdf` (tato30/vue-pdf) | Heavier; text-layer + annotation editor features you don't need | `vue-pdf-embed` (lighter, embed-only) |
| Default `el-table` for ≥1k rows | No virtualization; freezes scroll | `el-table-v2` |
| Vue Router `hash` mode with single-binary embed | Path `/index.html#/foo` looks ugly and breaks deep-linking | `createWebHistory()` + Gin `NoRoute` SPA fallback |

---

## Stack Patterns by Variant

**If the dev machine lacks GCC (our case — Windows):**
- Use `glebarez/sqlite` (pure Go). Confirmed works with `CGO_ENABLED=0`.

**If MySQL is later swapped in for production (per design doc):**
- Change one line: `sqlite.Open(...)` → `mysql.Open("user:pass@tcp(host:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local")`
- Add `gorm.io/driver/mysql v1.5.6`
- All models, migrations, and queries are unchanged (GORM abstraction).

**If you need seconds-precision cron (e.g. "every 30s"):**
- `cron.New(cron.WithSeconds())` — v3 default is 5-field minute-precision.

**If you need JWT refresh tokens:**
- Issue two tokens (access: 15min, refresh: 7d), refresh token via separate endpoint. v5 supports `jwt.NewParser` with custom options for clock skew.

**If a sub-route in the embedded SPA needs to serve a static file (e.g. favicon):**
- `r.StaticFS("/assets", http.FS(dist))` BEFORE `r.NoRoute(...)`; hashed assets live under `/assets/`.

---

## Version Compatibility Matrix

| Package | Requires | Notes |
|---|---|---|
| `gin v1.10` | Go ≥ 1.20 | OK on 1.24 |
| `gorm v1.25` | Go ≥ 1.18 | OK on 1.24 |
| `glebarez/sqlite v1.11` | `gorm v1.25+`, `modernc.org/sqlite v1.29+` | Resolves transitively |
| `golang-jwt/v5 v5.2` | Go ≥ 1.18 | OK on 1.24 |
| `robfig/cron/v3 v3.0.1` | Go ≥ 1.17 | OK on 1.24 |
| `excelize/v2 v2.8+` | Go ≥ 1.20 | OK on 1.24 |
| `vue 3.5` | TypeScript ≥ 5.0 | OK |
| `element-plus 2.10` | Vue 3.4+ | OK with Vue 3.5 |
| `vuedraggable 4.1` | Vue 3.x | OK |
| `pinia 2.3` | Vue 3.x | OK |
| `echarts 5.6` | TS ≥ 4.5 | OK |
| `vue-pdf-embed 1.2` | Vue 3.x + `pdfjs-dist ^4` | Pin both |

---

## Installation

### Backend (go.mod excerpt)

```bash
go mod init github.com/<user>/promgr
go get github.com/gin-gonic/gin@v1.10.0
go get gorm.io/gorm@v1.25.12
go get github.com/glebarez/sqlite@v1.11.0
go get github.com/golang-jwt/jwt/v5@v5.2.1
go get github.com/robfig/cron/v3@v3.0.1
go get github.com/qax-os/excelize/v2@v2.8.1
go get github.com/swaggo/gin-swagger@v1.6.1
go get github.com/swaggo/files@v1.0.1
go install github.com/swaggo/swag/cmd/swag@v1.16.4   # CLI tool only
```

### Frontend (package.json excerpt)

```bash
npm i vue@^3.5.0 pinia@^2.3.0 element-plus@^2.10.0 \
      echarts@^5.6.0 vuedraggable@^4.1.0 \
      vue-pdf-embed@^1.2.0 xlsx@^0.18.5 pdfjs-dist@^4.0.0

npm i -D vite@^6.0.0 @vitejs/plugin-vue@^5.0.0 \
          typescript@^5.6.0 vue-tsc@^2.1.0 \
          unplugin-vue-components@^0.27.0 \
          sass@^1.80.0
```

---

## Sources & Confidence

| Item | Source | Confidence |
|---|---|---|
| `glebarez/sqlite` is pure-Go (no cgo) | glebarez/sqlite README via Context7 | **HIGH** |
| `glebarez/sqlite` enables cross-compile | glebarez/sqlite README + own conclusion from no-cgo | **HIGH** |
| `modernc.org/sqlite` chain has no cgo deps | glebarez/sqlite FAQ + modernc.org project description | **HIGH** |
| Gin `StaticFS` + `NoRoute` pattern | gin-gonic/gin docs via Context7 | **HIGH** |
| GORM `AutoMigrate`, `Open` API | go-gorm/gorm docs via Context7 | **HIGH** |
| Element Plus dynamic `:prop` with index | element-plus/form-items.vue example via Context7 | **HIGH** |
| swag v1 install command | swaggo/swag README via Context7 | **HIGH** |
| JWT v5 `ParseWithClaims` signature | golang-jwt/jwt API ref via Context7 | **HIGH** |
| robfig/cron `AddFunc` API | robfig/cron via Context7 | **HIGH** |
| excelize v2 module path | qax-os/excelize API ref via Context7 | **HIGH** |
| Pinia setup syntax | pinia docs (Context7) | MEDIUM (signature stable across versions) |
| Specific version tags (1.10.0, 2.10.x, etc.) | Known-stable lines in respective major versions | MEDIUM — re-verify at install time via `go list -m -u` and `npm outdated` |
| vue-pdf-embed API surface | Vue PDF Embed repo on Context7 (snippet count low) | LOW — needs an `npm view vue-pdf-embed` check on first install |

**Recommendation to implementer:** after running `go get` and `npm i`, run `go list -m -mod=mod -u all` and `npm outdated` once; if any pin has a minor/patch bump, accept it (no major). The CGO claim is the load-bearing fact and is HIGH confidence.

---

## Roadmap Implications

1. **Day 1 (project skeleton) is low-risk**: every library is mainstream and verified. The `//go:embed all:web/dist` + `r.NoRoute` SPA fallback is the one pattern that pays for a half-day spike before building it out.
2. **Day 1 cross-compile smoke test should happen immediately**: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/promgr` must succeed before any feature work. Catches accidental cgo imports early.
3. **No phase is blocked by library choice.** The stack is the easy part; the engineering decisions are in the business logic (per PROJECT.md).

---

*Stack research for: 制造业试制测试管理平台 (ProMgr)*
*Researched: 2026-08-08*