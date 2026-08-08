<!-- GSD:project-start source:PROJECT.md -->
## Project

**制造业试制测试管理平台 (ProMgr)**

面向硬件**试制 / 测试**环节的全流程管理平台：用禅道式的项目管理**骨架**，承载制造业试制的**业务实质**。产品型号对应禅道的产品，试制批次（EVT/DVT/PVT/MP 阶段门）对应迭代，测试工单对应任务，而禅道的 Bug 在这里是**异常单 NCR**，走 8D 不良处理流程。

定位是**演示级 MVP**，对标"以禅道的形式管理制造业生产流程"类管理形态。既要有可演示的完整业务闭环，也要在实现中留下可讲的工程决策。

**Core Value:** **一条完整的质量闭环必须跑通并可演示：**

```
建产品型号 → 开试制批次 → 派测试工单（看板）
  → 上报检验数据（动态表单，按 USL/LSL 自动判 OK/NG）
  → 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）
  → 套用模板生成测试报告 → 沉淀进问题库
  → 报表看帕累托不良分布
```

其余一切（物料库、调度、集成、导入）都是这条主线的增强。**若资源紧张，优先保证主线端到端可跑通**——这是演示叙事的脊柱，断一环则整个平台失去说服力。

### Constraints

- **Timeline**: 16 人日 / 3 周 — 演示项目需在有限窗口交付，超期即失去意义
- **Tech stack (后端)**: Go 1.24 + Gin + GORM + glebarez/sqlite + golang-jwt + robfig/cron + excelize + swaggo — 对齐目标技术栈 技术要求
- **Tech stack (前端)**: Vue 3 + TypeScript + Vite + Element Plus + Pinia + ECharts + vuedraggable@next + vue-pdf-embed + SheetJS
- **Dependencies**: **禁用 cgo 依赖** — Windows 开发机无 gcc，且 cgo 破坏交叉编译
- **Delivery**: 单进程单二进制（`//go:embed all:web/dist`）— 制造业内网无 Docker/K8s
- **Compatibility**: DB 层必须走 GORM 抽象，保留切 MySQL 的能力（仅改 Dialector）
- **Scope**: 主线闭环优先级高于任何单个增强模块
<!-- GSD:project-end -->

<!-- GSD:stack-start source:research/STACK.md -->
## Technology Stack

## Critical Constraint Verification
### `CGO_ENABLED=0` and Windows → linux/amd64 cross-compile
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
### Backend Gotchas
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
### Frontend Gotchas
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
## Stack Patterns by Variant
- Use `glebarez/sqlite` (pure Go). Confirmed works with `CGO_ENABLED=0`.
- Change one line: `sqlite.Open(...)` → `mysql.Open("user:pass@tcp(host:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local")`
- Add `gorm.io/driver/mysql v1.5.6`
- All models, migrations, and queries are unchanged (GORM abstraction).
- `cron.New(cron.WithSeconds())` — v3 default is 5-field minute-precision.
- Issue two tokens (access: 15min, refresh: 7d), refresh token via separate endpoint. v5 supports `jwt.NewParser` with custom options for clock skew.
- `r.StaticFS("/assets", http.FS(dist))` BEFORE `r.NoRoute(...)`; hashed assets live under `/assets/`.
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
## Installation
### Backend (go.mod excerpt)
### Frontend (package.json excerpt)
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
## Roadmap Implications
<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->
## Conventions

Conventions not yet established. Will populate as patterns emerge during development.
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->
## Architecture

Architecture not yet mapped. Follow existing patterns found in the codebase.
<!-- GSD:architecture-end -->

<!-- GSD:skills-start source:skills/ -->
## Project Skills

No project skills found. Add skills to any of: `.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `.github/skills/`, or `.codex/skills/` with a `SKILL.md` index file.
<!-- GSD:skills-end -->

<!-- GSD:workflow-start source:GSD defaults -->
## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:
- `/gsd-quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd-debug` for investigation and bug fixing
- `/gsd-execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->



<!-- GSD:profile-start -->
## Developer Profile

> Profile not yet configured. Run `/gsd-profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
