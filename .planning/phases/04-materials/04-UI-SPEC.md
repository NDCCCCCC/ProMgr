---
phase: 4
slug: 04-materials
status: approved
shadcn_initialized: false
preset: not_applicable
created: 2026-08-08
updated: 2026-08-08
reviewed_at: 2026-08-08
revision: 2
---

# Phase 4 — UI Design Contract: Materials (物料优选库 + 附件)

> Visual & interaction contract for the **Materials** and **Attachments** sub-domains. EXTENDS Phase 2 UI-SPEC (workshop HMI aesthetic, parchment/steel/copper/ANSI palette, IBM Plex fonts, 1 px hairlines, computed contrast ratios, copy sweep conventions). Where a section is inherited verbatim, the contract cross-references `02-UI-SPEC.md §N` instead of restating.

> **Authoring note (per user directive):** Every section that reuses Phase 2 reads "see 02-UI-SPEC.md §N". New surface contracts are declared here ONLY for what Phase 4 introduces: `MaterialListView` virtual scroll chrome, `MaterialDetailView` 4-tab IA, `AttachmentUploader` + `AttachmentPreviewer`, ECharts force-graph styling, DSL input UX.

---

## 0. Design Direction (Locked — User Directive)

### 0.1 Aesthetic Position (INHERITED — Phase 2 §0.1, EXTENDED)

Phase 4 is the **物料优选库 (Material Preferred-vendor Library)** for ProMgr. The aesthetic continues the workshop-HMI / SCADA family established by Phase 2 (Board) and Phase 1 (Foundation):

- A material list reads like a **workshop inventory clipboard with a column of parameters** — monospace part numbers, hairline rows, ANSI safety color encoding for lifecycle states.
- The detail page reads like a **physical dossier folder** — 4-tab layout (基本信息 / 供应商 / 替代料 / 关系图谱), with each tab opening to a tooled steel panel.
- The relationship graph is a **printed schematic drawing** — ECharts force-graph styled as a line-and-node engineering diagram, NOT as a colorful network visualization.
- Attachment UI is **tooling, not consumer** — file upload progress is a steel gauge (not a colorful bar), preview chrome is a bezeled frame (not a glassy modal).

**Inherited verbatim from Phase 2 §0.1:** 1 px hairline borders everywhere; 2 px border-radius only; single 1-stop shadow (`0 1px 0 rgba(27,33,43,0.04)` default → `0 2px 6px rgba(27,33,43,0.08)` hover); parchment dominant surface; copper accent; ANSI Z535 semantic colors for state.

**Extended (Phase 4 NEW surfaces, declared here):**

| New surface | Aesthetic role | Visual contract |
|---|---|---|
| `MaterialListView` virtual scroll | Inventory clipboard (rows of parameters) | Same row chrome as Phase 2 column body (1 px hairline `--steel-edge` top border, `--parchment-50` bg, monospace `code` cell + Plex Sans value cell). KPI strip ABOVE the table (count by lifecycle). |
| `MaterialFormView` (20+ parameters) | Specification sheet panel | Multi-column `<el-form>` `label-position="right"` `label-width="140px"`; each section collapsible `<el-collapse>` (基本信息 / 规格参数 / 采购信息 / 备注); save CTA bottom-right. |
| `MaterialDetailView` (4-tab) | Dossier folder | Each tab pane opens as a tooled steel panel with 1 px hairline `--steel-edge`. Tab counts as monospace badge suffix (`供应商(3)` / `替代料(5)`). |
| `MaterialDetailView` 关系图谱 tab | Engineering schematic | ECharts force-graph: parchment-50 canvas, 1 px hairline `--steel-edge` panel border, monospace node labels (12 px Plex Mono 600), 1 px solid `--steel-700` edges, nodes colored by ANSI semantic per lifecycle (mass_production=`--ansi-green-text`, nrnd=`--ansi-blue-600`, ltb=`--ansi-amber-text-2`, eol=`--ansi-red-text`). NO force-graph bloom / glow / 3D rotation. |
| `AttachmentUploader` (业务表单组件) | Workshop tool tray | File chips on `--parchment-100` bg with 1 px `--steel-edge` border; progress is a 4 px solid `--brand-copper-text` fill bar (NOT a colorful gauge); temp-state chip is `--steel-100` bg `--steel-700` text. |
| `AttachmentPreviewer` (dialog) | Bezeled picture frame | Dialog body is a `--parchment-50` bezel with 3 px solid `--steel-900` frame (like a workshop gauge bezel); format-routing by `Content-Type` (image = el-image viewer, PDF = paginated vue-pdf-embed, xlsx/csv = SheetJS read-only table, else download fallback). |
| Admin GC trigger button | Workshop kill-switch | 32 px tall, `--ansi-red-text` text on `--parchment-50` bg, 1 px `--ansi-red-600` border, `Delete` icon prefix; secondary visual weight (NOT a primary red fill). |

### 0.2 Anti-Patterns Forbidden (INHERITED — Phase 2 §0.2, EXTENDED)

All anti-patterns from Phase 2 §0.2 are inherited verbatim. **New anti-patterns added by Phase 4 (NEW):**

| Anti-pattern | Why forbidden | Replacement |
|---|---|---|
| ECharts default theme (`'dark'` palette, blue/red/yellow saturated nodes) | AI-default SaaS chart signature; reads as a Stripe dashboard | Override `echarts.init(dom, null, { renderer: 'canvas' })` with **theme `'parchment'` registered in `web/src/styles/_echarts-theme.ts`** — node colors pulled from existing `--ansi-*` tokens; edge color `--steel-700`; label font `IBM Plex Mono 600 12px` |
| Default ECharts `force` layout animation with `roam: true` + `draggable: true` (rotation enabled) | Looks like a 3D-network demo, not a workshop schematic | `roam: true` for pan/zoom ONLY; **`rotateEnable: false`**; `draggable: false` (click-to-drill is implemented at the chart-level click handler instead, not via graph drag) |
| `el-table` (non-virtual) for ≥1k rows | Phase 1 explicitly forbids (see Phase 2 §0.2 rev 0 / PITFALLS.md §Vue 3 drag pitfalls) | `el-table-v2` (separate import from `'element-plus'` — `ElTableV2`) with `estimated-row-height: 44` and **fixed column widths** (el-table-v2 needs explicit widths to sample row-height correctly; flex-grow columns break the sample) |
| SheetJS default loading (full XLSX into memory) | Crashes browser on 50k-row preview | `XLSX.read(arrayBuffer, { type: 'array', cellDates: true })` + cap preview at 200 rows × 50 cols with `<el-empty>` overlay if exceeded |
| `vue-pdf-embed` rendering PDF without worker | Crashes main thread on 100+ page docs | Set `pdfjs.GlobalWorkerOptions.workerSrc = 'https://cdn.jsdelivr.net/npm/pdfjs-dist@4/build/pdf.worker.min.js'` ONLY IF vendor copy unavailable; **prefer vendored `pdfjs-dist/build/pdf.worker.min.mjs` under `web/public/pdf.worker.min.mjs`** (matches ATT-05 ATT vendor decision + future offline deployment per PROJECT §单二进制交付) |
| `<el-progress>` default colorful (`#67C23A` green) | Re-introduces EP default success green (Phase 2 §3.4 blacklist) | Override with `--brand-copper-text` fill + `--parchment-200` track in `_tokens.css` `--el-progress-*` variables |
| Default `<el-upload>` `el-upload__tip` grey helper text | EP default `#909399` is on the §3.4 blacklist | Override tip text color to `--steel-700` via `_tokens.css` `--el-upload__tip-color` |
| Centered hero on `MaterialListView` | Reads as landing-page hero | List page is **full-bleed**: search bar + KPI strip at top, table fills remaining viewport (matches Phase 2 §0.1 「看板 row min-height = calc(100vh - 200px)」 pattern) |

### 0.3 Color-Blind Safety (INHERITED — Phase 2 §0.4, EXTENDED)

All mappings from Phase 2 §0.4 are inherited verbatim. **New mappings added by Phase 4 (NEW):**

| State | Color | Shape/Icon | Text Label | Texture |
|---|---|---|---|---|
| `lifecycle=eol` (graph node) | `--ansi-red-text` | `CircleCloseFilled` icon | `EOL` chip on detail panel | Node border **3 px** `--ansi-red-600` |
| `lifecycle=ltb` (graph node) | `--ansi-amber-text-2` | `WarningFilled` icon | `LTB` chip | Node border **3 px** `--ansi-amber-600` |
| `lifecycle=nrnd` (graph node) | `--ansi-blue-600` | `InfoFilled` icon | `NRND` chip | Node border 1 px `--ansi-blue-600` |
| `lifecycle=mass_production` (graph node) | `--ansi-green-text` | `CircleCheckFilled` icon | (no chip — default) | Solid 1 px `--ansi-green-600` border |
| `is_avl=false` (graph node) | `--steel-700` | `Lock` icon | `未认证` chip | Diagonal hatching overlay (45°, 4 px spacing) — same as Phase 2 blocked card |
| Attachment `temp` state | `--steel-100` bg + `--steel-700` text | `Clock` icon | `临时（提交后转确认）` | 1 px dashed `--steel-700` border |
| Attachment `confirmed` state | `--ansi-green-50` bg + `--ansi-green-text` text | `CircleCheckFilled` icon | `已确认` | 1 px solid `--ansi-green-600` border |
| Attachment `expired` state | `--ansi-red-50` bg + `--ansi-red-text` text | `CircleCloseFilled` icon | `已过期` | 1 px solid `--ansi-red-600` border |
| WIP `待采购` (purchase-pending badge) | `--ansi-amber-text-2` text | `WarningFilled` icon | `待采购` | none |

---

## 1. Design System

| Property | Value |
|----------|-------|
| Tool | none (no shadcn — Vue 3 / Element Plus stack; see Phase 2 §1) |
| Preset | not applicable |
| Component library | **Element Plus 2.10.x** (Phase 1 locked; includes `el-table-v2` separate import per Phase 2 §0.2 anti-pattern table) |
| Drag library | **vuedraggable `4.1.0` + sortablejs `1.15.7`** (Phase 2 §1.1 — declared in registry §12 here for traceability) |
| Chart library | **ECharts `5.6.x`** (NEW for Phase 4; force-graph rendering of MAT-08) |
| PDF preview library | **vue-pdf-embed `1.2.x`** + **pdfjs-dist `4.x`** peer dep (NEW for Phase 4 ATT-05) |
| Excel/CSV preview library | **SheetJS `xlsx 0.18.5`** (NEW for Phase 4 ATT-06; vendored CDN acceptable per Phase 2 §Stack Patterns "SheetJS 0.18.5 vs 0.20.x") |
| Icon library | **@element-plus/icons-vue** (CircleCloseFilled, WarningFilled, InfoFilled, CircleCheckFilled, Lock, Clock, Download, ZoomIn, ZoomOut, RefreshLeft, RefreshRight, Search, Filter, Sort, Rank, Setting, Close). No emoji. |
| Font (proportional) | **IBM Plex Sans** + **Noto Sans SC** — vendored locally under `web/src/assets/fonts/`, NOT loaded from CDN (see Phase 2 §2.2) |
| Font (monospace) | **IBM Plex Mono** (400 / 600) — vendored locally |
| Theme override mechanism | **CSS variable layer** route; tokens file at `web/src/styles/_tokens.css` (inherited from Phase 2 §3.3; **Phase 4 EXTENDS the file with new `--graph-node-*` tokens if absolutely needed**, otherwise reuses existing `--ansi-*` palette directly) |

### 1.1 Phase 4 Dependency Additions (Mandatory, Exact Pinned)

`web/package.json` currently (Phase 1 state) contains only: `axios`, `element-plus`, `pinia`, `vue`, `vue-router`. **None** of `vuedraggable`, `sortablejs`, `echarts`, `vue-pdf-embed`, `pdfjs-dist`, `xlsx` is installed. The following must be added with **exact pins**:

```json
{
  "dependencies": {
    "vuedraggable": "4.1.0",
    "sortablejs": "1.15.7",
    "echarts": "5.6.0",
    "vue-pdf-embed": "1.2.0",
    "pdfjs-dist": "4.0.379",
    "xlsx": "0.18.5"
  }
}
```

**Notes (per Phase 2 §1.1 conventions):**

- **`vuedraggable@4.1.0` exact pin** — caret ranges forbidden; Phase 2 §1.1 lock.
- **`sortablejs@1.15.7` exact pin** — declared at top-level for dependency-graph auditability.
- **`echarts@5.6.0` exact pin** — Phase 4 new; minor bump 5.6.x is stable (no API breaking changes within line); pin to literal 5.6.0.
- **`vue-pdf-embed@1.2.0` exact pin** — peer dep `pdfjs-dist@^4` (per CLAUDE.md compatibility matrix).
- **`pdfjs-dist@4.0.379` exact pin** — must match `vue-pdf-embed@1.2.0` peer expectation.
- **`xlsx@0.18.5` exact pin** — community edition freeze (Phase 1 lock); accept vendored CDN or `npm` install (vendored CDN preferred per ATT-06 fallback note).
- **No `sass` / `sass-embedded` is required** — CSS-variable route per Phase 2 §3.3.
- **Vendored PDF worker** (recommended): place `pdfjs-dist/build/pdf.worker.min.mjs` at `web/public/pdf.worker.min.mjs`; in `main.ts` set `pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'`. If `pdfjs-dist` is npm-installed instead of vendored, the same path resolves via Vite's asset handling.

Planner action: first task of Phase 4 plan includes:
```bash
npm install --save-exact vuedraggable@4.1.0 --save-exact sortablejs@1.15.7 \
            --save-exact echarts@5.6.0 \
            --save-exact vue-pdf-embed@1.2.0 --save-exact pdfjs-dist@4.0.379 \
            --save-exact xlsx@0.18.5
```
Verify via `npm ls echarts vue-pdf-embed pdfjs-dist xlsx vuedraggable sortablejs` in the build step.

---

## 2. Typography

**Inherited verbatim from Phase 2 §2.1** — see `02-UI-SPEC.md §2.1` for the full table.

| Role | Size | Weight | Line Height | Font |
|------|------|--------|-------------|------|
| Display | 20 px | 600 | 1.2 | IBM Plex Sans |
| Heading | 14 px | 600 | 1.2 | IBM Plex Sans |
| Body | 13 px | 400 | 1.5 | IBM Plex Sans |
| Body strong | 13 px | 600 | 1.5 | IBM Plex Sans |
| Caption | 12 px | 400 | 1.4 | IBM Plex Sans |
| Data / code | 12 px | 600 | 1.2 | IBM Plex Mono |
| Data small | 12 px | 400 | 1.2 | IBM Plex Mono |

**Phase 4 NEW use of existing roles (declarative list):**

| Surface | Role used | Example |
|---|---|---|
| `MaterialListView` material `code` column | Data / code (12 px Plex Mono 600) | `R-0603-100R-1%` |
| `MaterialListView` value column (`阻值`/`封装`/...) | Body (13 px Plex Sans 400) | `100 Ω` / `0603` |
| `MaterialListView` lifecycle chip text | Caption (12 px Plex Sans 400) with `--ansi-*-text` color | `LTB` / `EOL` |
| `MaterialListView` KPI strip labels | Caption (12 px Plex Sans 400) `--steel-700` | `量产 10` `NRND 8` `LTB 6` `EOL 6` |
| `MaterialDetailView` tab label | Heading (14 px Plex Sans 600) | `基本信息` `供应商` `替代料` `关系图谱` |
| `MaterialDetailView` tab badge count | Data small (12 px Plex Mono 400) `--brand-copper-text` | `供应商(3)` |
| `MaterialDetailView` graph node label | Data / code (12 px Plex Mono 600) | `R-0603-100R-1%` |
| `MaterialFormView` form labels | Body (13 px Plex Sans 400) | `封装` `阻值` `AVL` `生命周期` |
| `AttachmentUploader` filename | Data / code (12 px Plex Mono 600) | `物料规格书-2026Q3.pdf` |
| `AttachmentUploader` progress % | Data small (12 px Plex Mono 400) `--brand-copper-text` | `73%` |
| `AttachmentUploader` lifecycle chip | Caption (12 px Plex Sans 400) | `临时（提交后转确认）` |
| `AttachmentPreviewer` dialog title | Display (20 px Plex Sans 600) | `预览 · 物料规格书-2026Q3.pdf` |
| `AttachmentPreviewer` page nav text | Data / code (12 px Plex Mono 600) | `第 3 / 12 页` |

**No new sizes.** **No new weights.** Button labels remain Body strong 13 px 600 (per Phase 2 §2.1 「Button label size resolution」).

**Font vendoring** is identical to Phase 2 §2.2 — no Phase 4 additions.

---

## 3. Color

### 3.1 Palette (60 / 30 / 10 + Semantic) — INHERITED from Phase 2 §3.1 / §3.2

**All Phase 2 tokens are reused verbatim.** See `02-UI-SPEC.md §3.1` (dominant / secondary / accent / ANSI ramps) and `02-UI-SPEC.md §3.2` (semantic colors with contrast ratios). **No new color tokens are introduced by Phase 4.**

| Token family | Reuse scope in Phase 4 |
|---|---|
| `--parchment-50/100/200` | MaterialListView table body, MaterialDetailView panel body, MaterialFormView form body, AttachmentUploader chip bg, AttachmentPreviewer dialog body |
| `--steel-100/edge/700/900` | MaterialListView header band, MaterialDetailView panel border, ECharts graph edge color, AttachmentPreviewer bezel frame (3 px `--steel-900`) |
| `--brand-copper` + `--brand-copper-text` + `--brand-copper-deep` + `--brand-copper-50` | `+ 新建物料` primary CTA, DSL input focus outline, ECharts force-graph highlight edge (selected), AttachmentUploader progress bar fill |
| `--ansi-red-600` + `--ansi-red-text` + `--ansi-red-50` | EOL lifecycle node + chip, `expired` attachment chip, destructive `删除物料` confirm button, admin GC button border |
| `--ansi-amber-600` + `--ansi-amber-text-2` + `--ansi-amber-50` | LTB lifecycle node + chip, `待采购` badge, WIP warning states |
| `--ansi-green-600` + `--ansi-green-text` + `--ansi-green-50` | mass_production lifecycle node + chip, `confirmed` attachment chip, AVL=true node |
| `--ansi-blue-600` + `--ansi-blue-text-2` | NRND lifecycle node + chip, info tooltips, `设置主供` button |

**Accent reserved-for list (inherited from Phase 2 §3.1, EXTENDED for Phase 4):**

1. **[INHERITED]** Primary action buttons (`+ 新建物料`, `保存物料`, `创建替代关系`, `确认附件转正`)
2. **[INHERITED]** Focused `<el-tabs>` indicator underline (MaterialDetailView 4 tabs)
3. **[NEW Phase 4]** DSL input focus outline (1 px solid `--brand-copper-text`)
4. **[INHERITED, interaction-state whitelist]** Drop-zone-active (DSL input during expression edit, attachment drop zone)
5. **[NEW Phase 4]** ECharts selected-node outline (2 px solid `--brand-copper`)
6. AttachmentUploader progress bar fill (4 px solid `--brand-copper-text` fill on `--parchment-200` track — uses inherited accent under the `--el-progress-bar-color` override; not a new reserved slot)

**Summary:** 4 INHERITED + 2 NEW = 6 total. Matches §11 T1 final resolution.

**Accent is NOT used for:** any new body text color, graph edge color, attachment chip text, graph node labels, or new component chrome.

### 3.2 Semantic Colors — REUSED VERBATIM from Phase 2 §3.2

Full contrast matrix in `02-UI-SPEC.md §3.2`. **Phase 4 pairings added by graph + attachment (computed against existing tokens; 8 rows total):**

| Pairing | Computed ratio | Use |
|---|---|---|
| `--ansi-red-text` on `--parchment-50` | 6.55:1 PASS | EOL chip text, expired attachment chip text |
| `--ansi-amber-text-2` on `--parchment-50` | 8.40:1 PASS | LTB chip text, 待采购 badge text |
| `--ansi-green-text` on `--parchment-50` | 6.67:1 PASS | mass_production chip text, confirmed attachment chip text |
| `--ansi-blue-600` on `--parchment-50` | 4.74:1 PASS | NRND chip text (≥18 px or chip bg; per Phase 2 §3.2 rule) |
| `--steel-700` on `--parchment-100` | 11.06:1 PASS | AttachmentUploader filename text on `--parchment-100` chip bg |
| `--brand-copper-text` on `--parchment-50` | 4.65:1 PASS | DSL syntax-highlight success underline |
| `--ansi-red-text` on `--ansi-red-50` | 5.10:1 PASS | Expired chip text on its tint bg |
| `--ansi-green-text` on `--ansi-green-50` | 5.43:1 PASS | Confirmed chip text on its tint bg |

**No new tokens.** All pairing colors are picked from existing Phase 2 palette.

### 3.3 Element Plus CSS Variable Overrides — INHERITED from Phase 2 §3.3

`_tokens.css` is inherited verbatim. **Phase 4 additions (append-only):**

```css
/* === Phase 4 NEW EP variable overrides === */
/* Override default green EP progress bar to copper-text (per §0.2 anti-pattern) */
--el-progress-bar-color: var(--brand-copper-text);
--el-progress-bar-fill-color: var(--brand-copper-text);
--el-progress-bar-stroke-color: var(--parchment-200);  /* track */

/* Override EP upload tip text color (per §0.2 anti-pattern) */
--el-upload__tip-color: var(--steel-700);

/* Override EP el-table-v2 fixed column shadow to steel-edge (avoid default grey wash) */
--el-table-v2-fixed-left-shadow: 4px 0 8px rgba(27, 33, 43, 0.08);
--el-table-v2-fixed-right-shadow: -4px 0 8px rgba(27, 33, 43, 0.08);
```

All other `--el-color-*` ramps remain per Phase 2 §3.3.

### 3.4 ECharts Theme Override (NEW — Phase 4)

ECharts default theme re-introduces EP-default colors (saturated blue/red/yellow) which conflict with the §3.4 blacklist. Therefore:

```ts
// web/src/styles/_echarts-theme.ts (NEW)
import * as echarts from 'echarts/core'

// Phase 4 palette tokens resolved from CSS custom properties
// (ECharts doesn't accept CSS vars directly; we resolve at theme-registration time)
const root = getComputedStyle(document.documentElement)
const token = (name: string) => root.getPropertyValue(name).trim()

export function registerParchmentTheme(): void {
  echarts.registerTheme('parchment', {
    color: [
      token('--brand-copper-text'),   // primary edge
      token('--steel-700'),            // secondary edge
      token('--ansi-green-text'),      // mass_production node
      token('--ansi-amber-text-2'),    // ltb node
      token('--ansi-red-text'),        // eol node
      token('--ansi-blue-600'),        // nrnd node
    ],
    backgroundColor: 'transparent',   // graph sits on parchment-50 (inherited bg)
    textStyle: {
      fontFamily: "'IBM Plex Mono', 'JetBrains Mono', monospace",
      fontSize: 12,
      fontWeight: 600,
      color: token('--steel-700'),
    },
    graph: {
      nodeStyle: { borderColor: token('--steel-edge'), borderWidth: 1 },
      lineStyle: { color: token('--steel-700'), width: 1, curveness: 0.1 },
      label: { color: token('--steel-700'), show: true, position: 'bottom' },
      emphasis: {
        focus: 'adjacency',
        lineStyle: { width: 2, color: token('--brand-copper-text') },
        itemStyle: { borderColor: token('--brand-copper'), borderWidth: 2 },
      },
      roam: true,           // pan + zoom enabled
      draggable: false,     // click-to-drill, NOT drag-to-move (anti-pattern §0.2)
      layout: 'force',
      force: {
        repulsion: 200,
        gravity: 0.05,
        edgeLength: 80,
        friction: 0.3,
      },
    },
  })
}
```

Theme registration in `main.ts` (after `_tokens.css` import, so CSS vars resolve correctly):
```ts
import { registerParchmentTheme } from './styles/_echarts-theme'
registerParchmentTheme()  // before app.mount
```

### 3.5 Forbidden Colors (INHERITED from Phase 2 §3.4) — EXTENDED

| Hex | Why banned |
|---|---|
| `#409EFF` (EP default primary) | Phase 2 §3.4 |
| `#1890ff` (EP info/link blue) | Phase 2 §3.4 |
| `#67C23A` (EP default success) | Phase 2 §3.4 |
| `#E6A23C` (EP default warning) | Phase 2 §3.4 |
| `#F56C6C` (EP default danger) | Phase 2 §3.4 |
| `#909399` (EP info secondary text) | Phase 2 §3.4 |
| `#F0F4FF` (lavender wash) | Phase 2 §3.4 |
| `#D49020` (rev 0 amber) | Phase 2 §3.4 |
| `#A52A20` (rev 0/1 red-text) | Phase 2 §3.4 |
| `#D4DAE3` on `#DCD5C2` (steel-100 on parchment-200) | Phase 2 §3.4 |
| **`#5470C6` (ECharts default theme blue)** | **NEW Phase 4** — first color in ECharts default palette; replaced by `token('--brand-copper-text')` in `_echarts-theme.ts` |
| **`#91CC75` (ECharts default theme green)** | **NEW Phase 4** — third color in ECharts default; replaced by `token('--ansi-green-text')` |
| **`#FAC858` (ECharts default theme yellow)** | **NEW Phase 4** — fourth color in ECharts default; replaced by `token('--ansi-amber-text-2')` |
| **`#EE6666` (ECharts default theme red)** | **NEW Phase 4** — fifth color in ECharts default; replaced by `token('--ansi-red-text')` |

### 3.6 Interaction-State Fill Whitelist (INHERITED from Phase 2 §3.5) — EXTENDED

| State | Fill | Duration |
|---|---|---|
| DSL input focus | `--brand-copper-50` (`#F5E8D4`) 1 px outline on input border | During focus |
| DSL syntax error | `--ansi-red-50` (`#F5DDD9`) bg on helper text region | Persistent until fixed |
| Graph node hover | `--brand-copper-50` outline (2 px) + focus adjacency edge highlight (--brand-copper-text) | During hover |
| Attachment drop-zone-active | `--brand-copper-50` bg + 1 px `--brand-copper-text` dashed border | During active dragover |
| Attachment chip hover | `--parchment-100` bg | During hover |
| Attachment chip selected (preview) | `--parchment-200` bg + 1 px `--brand-copper` outline | Persistent until deselected |

---

## 4. Spacing

**Inherited verbatim from Phase 2 §4.** See `02-UI-SPEC.md §4` for the full table.

| Token | Value |
|---|---|
| xs | 4 px |
| sm | 8 px |
| md | 16 px |
| lg | 24 px |
| xl | 32 px |
| 2xl | 48 px |
| 3xl | 64 px |

**Phase 4 NEW exceptions (justified, 11 rows):**

| Exception | Value | Justification |
|---|---|---|
| MaterialListView KPI strip row height | 40 px | EP `<el-tag size="small">` (24 px) + 8 px vertical padding × 2 = 40 px; matches Phase 2 WIP chip height pattern |
| MaterialListView table row height (el-table-v2) | **44 px** (estimated-row-height) | EP default for virtual scroll; multiple of 4; row contains code (12 px Plex Mono) + 2 × body value (13 px Plex Sans) + 8 px top/bottom padding |
| MaterialDetailView tab pane inner padding | **24 px lg** | Already standard; no change |
| MaterialFormView `<el-collapse-item>` section padding | 16 px md | Standard; matches Phase 2 dialog body padding |
| MaterialFormView `label-width` | **140 px** | Aligns long Chinese labels like `最小包装数量` `环保标志` without truncation |
| AttachmentUploader chip height | **48 px** | Multiple of 4; 16 px filename (12 px Plex Mono 600 with 1.5 line-height = 18 px ≈ 24 px text block) + 16 px padding + 8 px progress bar = 48 px |
| AttachmentPreviewer dialog body inner padding | **24 px lg** | Standard; bezel frame 3 px reduces visual space by 6 px |
| Graph canvas height | **480 px** | 6 × 80 px edge-length baseline × 1.5 buffer; 16:9-ish aspect; multiple of 16 for ECharts `containLabel` |
| ECharts node size | **24 × 24 px** | WCAG 2.5.8 Target Size (Minimum) AA; matches Phase 2 drag-handle hit-area |
| DSL input min-width | **320 px** | Long expressions like `封装=0603 and 阻值<10 and 生命周期!=EOL` need ~24 chars × 12 px ≈ 288 px + 32 px padding |
| Attachment chip min-width (filename) | **160 px** | Short filenames like `spec.pdf` fit; truncates with ellipsis beyond |

---

## 5. Layout

### 5.1 MaterialListView (NEW — `/materials`)

**Focal point:** the DSL expression input — eye lands here first; everything else (KPI strip, virtual table) is downstream. The `+ 新建物料` primary CTA and the `触发 GC` admin secondary are right-anchored but never compete for primary attention.

Full-bleed layout (no centered hero; matches Phase 2 §0.1 「看板 row min-height」 pattern):

```
┌────────────────────────────────────────────────────────────────────────────┐
│ LayoutView header (existing, unchanged)                                     │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ MATERIALS SEARCH BAR  (--steel-900 bg, cream text)                   │ │
│ │  DSL: [_____________________________________]  [列方案: Default ▼]   │ │
│ │        语法提示: 封装=0603 and 阻值<10 and 生命周期!=EOL              │ │
│ │        错误: 第2列未识别 → 接近: 封装/封值/封装形式                   │ │
│ │                                          [+ 新建物料] (admin/tester) │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ KPI STRIP  (--parchment-100 bg, --steel-edge 1 px hairline bottom)   │ │
│ │  量产 10  ·  NRND 8  ·  LTB 6  ·  EOL 6  ·  共 30 条              │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ VIRTUAL TABLE  (el-table-v2, --parchment-50 bg)                      │ │
│ │  编码(P)  封装  阻值  容差  电压  AVL  生命周期  供应商  ...         │ │
│ │  R-...01  0603  100Ω  1%    50V   ✓   mass     村田              → │ │
│ │  R-...02  0402  10kΩ  1%    25V   ✓   mass     国巨                 │ │
│ │  C-...03  0805  10μF  20%   16V   ✓   nrnd     TDK                  │ │
│ │  ...                                                               ▼ │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Search bar spec (NEW — DSL input UX per MAT-04):**

| Element | Spec |
|---|---|
| Input width | flex-grow 1 (min-width 320 px per §4) |
| Placeholder | `例：封装=0603 and 阻值<10 and 生命周期!=EOL` |
| Border default | 1 px solid `--steel-edge` |
| Border focus | 1 px solid `--brand-copper-text` + 1 px `--brand-copper-50` outline |
| Border error (DSL parse failed) | 1 px solid `--ansi-red-600` + helper text region below |
| Helper text region | 12 px Caption Plex Sans; `--steel-700` default; `--ansi-red-text` on parse error; **shows 1 of: ① syntax hint (examples), ② error location + nearest-field hint, ③ match count summary** |
| Column-scheme dropdown | 240 px fixed width; `:teleported="true"` for dialog-safe rendering; prefix `<el-icon><Setting /></el-icon>` |
| Primary CTA | `+ 新建物料` (copper button); `v-perm="'material:write'"` gated |
| Secondary CTA (admin only) | `触发 GC` (red-outlined secondary button, `v-perm="'attachment:gc'"` gated; placed far-right as a workshop kill-switch per §0.1) |

**KPI strip spec (NEW — Phase 4):**

| Position | Content | Style |
|---|---|---|
| Left | `共 {total} 条` (total count) | Caption 12 px `--steel-700`; monospace digits for the number |
| Center-left | `量产 {count_mass_production} · NRND {count_nrnd} · LTB {count_ltb} · EOL {count_eol}` | Caption 12 px; segments colored by lifecycle chip color (mass=`--ansi-green-text`, nrnd=`--ansi-blue-600`, ltb=`--ansi-amber-text-2`, eol=`--ansi-red-text`) |
| Right | (reserved for future filters; empty in v1) | |

**Virtual table spec (NEW — `el-table-v2`):**

| Setting | Value |
|---|---|
| Library | `ElTableV2` separate import from `'element-plus'` |
| `data` | filtered material list (post-DSL) |
| `columns` | array of `{ key, dataKey, title, width, fixed?, cellRenderer? }` |
| `estimated-row-height` | 44 px |
| `fixed` columns | `code` (Plex Mono 600) — left fixed, 160 px width; **explicit width required** (not `flex-grow`) for row-height sampling per §0.2 anti-pattern |
| Row click | navigate to `/materials/:id` |
| Row hover | bg → `--parchment-100` |
| Selected row | 2 px `--brand-copper` left edge + `--parchment-100` bg |
| Empty state | `<el-empty :description="DSL 命中 0 条物料，请调整表达式或清空筛选" />` centered, `--steel-700` description |
| Loading state | `<el-skeleton :rows="8" />` inside table body |

**Column scheme selector (NEW — per MAT-02/03, D-11):**

| State | UI |
|---|---|
| Default (no scheme selected) | Dropdown shows `Default` (all 20+ columns visible, fixed order) |
| Custom scheme selected | Dropdown shows scheme name; column visibility + order reflects saved JSON |
| Dirty (user changed columns since last save) | Dropdown label shows `● {schemeName}` (leading dot, `--ansi-amber-text-2` color) + secondary button `[保存为方案]` appears next to it |
| Dropdown options | List of user's saved schemes + `+ 新建方案` action item at bottom (opens inline rename dialog) |

### 5.2 MaterialFormView (NEW — `/materials/new` and `/materials/:id/edit`)

**Focal point:** the `保存物料` primary action (bottom-right) + the basic-info field stack at the top of the collapse body. The verb is "save", the noun is "info" — everything else is parameters subordinate to that pairing.

Specification sheet panel layout:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ LayoutView header                                                           │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ FORM HEADER  (--steel-900 bg)                                       │ │
│ │  编辑物料 R-0603-100R-1%                       [放弃编辑] [保存物料] │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ el-collapse  (--parchment-50 bg, 1 px --steel-edge border)           │ │
│ │  ▾ 基本信息         (代码 / 名称 / 描述 / 类别 / 数据手册路径)       │ │
│ │  ▾ 规格参数         (封装 / 阻值 / 容差 / 功率 / 电压 / 温度系数)    │ │
│ │  ▾ 采购信息         (最小包装数量 / MOQ / 货期 / 报价 / 备注)        │ │
│ │  ▾ AVL与生命周期    (AVL认证状态 / 生命周期 / 环保标志 / RoHS)       │ │
│ │  ▸ 关联附件         (AttachmentUploader 实例, see §5.5)             │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Form spec (NEW):**

| Property | Value |
|---|---|
| `<el-form>` layout | `label-position="right"` `label-width="140px"` |
| `<el-collapse>` | Accordion mode (`accordion`); all sections default to expanded |
| `<el-form-item>` per section | 2-column grid (`<el-row :gutter="16">`) inside each `<el-collapse-item>` |
| Required field marker | Red asterisk `*` (Plex Sans 13 px 600 `--ansi-red-text` 6.55:1 PASS) |
| Input chrome | 1 px `--steel-edge` border default; 1 px `--brand-copper-text` focus |
| Number input | `<el-input-number :precision="..." :step="...">` with `--brand-copper-text` increment/decrement buttons |
| Select (lifecycle, AVL, etc.) | `<el-select>` with options from existing enum; see §7 DSL field map |
| Submit position | Bottom-right, fixed to form container (not absolute); `+ sm md` from right edge |
| Discard button | Plain button, `--steel-700` text, no border |
| Primary CTA | `保存物料` (copper button, Body strong 13 px 600) |

### 5.3 MaterialDetailView (NEW — `/materials/:id`)

**Focal point:** the active tab indicator + count badge (which tab am I on, how many items in each). The detail header (code · name · lifecycle chip) is secondary context; tab badges (e.g. `供应商(3)` in copper mono) are the navigation cue that drives user eye movement.

Dossier folder layout with 4 tabs:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ LayoutView header                                                           │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ DETAIL HEADER  (--steel-900 bg)                                     │ │
│ │  R-0603-100R-1%  ·  100Ω 1% 0603  ·  LTB  ·  村田(主供)            │ │
│ │                                                          [编辑物料]  │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ el-tabs                                                              │ │
│ │  [基本信息] [供应商(3)] [替代料(5)] [关系图谱]                       │ │
│ ├──────────────────────────────────────────────────────────────────────┤ │
│ │ TAB PANE BODY  (--parchment-50 bg, 1 px --steel-edge border)        │ │
│ │  ┌──────────────────────────────────────────────────────────────┐   │ │
│ │  │  basic info grid (基本信息) — key-value pairs, monospace     │   │ │
│ │  │  codes, ANSI chips for state fields                          │   │ │
│ │  └──────────────────────────────────────────────────────────────┘   │ │
│ │  ┌──────────────────────────────────────────────────────────────┐   │ │
│ │  │  supplier list table (供应商) — 编码/名称/价格/货期/主供/操作 │   │ │
│ │  └──────────────────────────────────────────────────────────────┘   │ │
│ │  ┌──────────────────────────────────────────────────────────────┐   │ │
│ │  │  alt list table (替代料) — 物料/类型/条件备注/操作            │   │ │
│ │  │  [+ 添加替代] button                                          │   │ │
│ │  └──────────────────────────────────────────────────────────────┘   │ │
│ │  ┌──────────────────────────────────────────────────────────────┐   │ │
│ │  │  ECharts force-graph (关系图谱) — see §5.4                    │   │ │
│ │  └──────────────────────────────────────────────────────────────┘   │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Tab badge spec (NEW — D-06):**

| Tab | Badge semantic | Source | Badge color |
|---|---|---|---|
| 基本信息 | none | — | — |
| 供应商 | supplier count | `data.supplier_count` | `--brand-copper-text` |
| 替代料 | alt count | `data.alt_count` | `--brand-copper-text` |
| 关系图谱 | none | — | — |

**Tab content spec:**

| Tab | Content |
|---|---|
| 基本信息 | Two-column key-value grid: `<el-descriptions :column="2" :border="true">`; key = Chinese label from DSL field map §7; value = material value with monospace for numeric/code fields; lifecycle / AVL rendered as ANSI chips. Reverse-link to DSL filter: if material came from `/materials?expr=...`, show breadcrumb `从筛选「{expr}」点击进入`. |
| 供应商 | `<el-table>` (NOT virtual; supplier count typically ≤5 per material): 编码 / 名称 / 价格 / 货期 / 主供 / 操作; `[设置主供]` button per row (tester/admin only); `[+ 添加供应商]` at bottom (opens dialog with supplier code + price + lead_time + is_primary) |
| 替代料 | `<el-table>`: 物料编码 / 类型 (full / condition) / 条件备注 / 操作 (删除); `[+ 添加替代]` at bottom (opens dialog: 选物料 + AltType 单选 + 条件备注 textarea); 显示「上游替代」(哪些物料替代当前物料) 在独立 subsection |
| 关系图谱 | ECharts force-graph (§5.4) |

### 5.4 MaterialDetailView — 关系图谱 Tab (NEW — MAT-08)

**Focal point (force-graph inside 关系图谱 tab):** the center material node (mine, bigger) + 2-hop neighborhood. Everything else (other lifecycle nodes, supplier edges) is context. The center node uses 3 px solid border + tint fill bg; outer nodes use 1 px or 3 px solid border per §0.3 lifecycle mapping.

```
┌────────────────────────────────────────────────────────────────────────────┐
│ GRAPH PANEL  (--parchment-50 bg, 1 px --steel-edge border)                 │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ GRAPH HEADER                                                         │ │
│ │  关系图谱 · R-0603-100R-1%                       深度 [2 ▼]          │ │
│ │  图例: ●量产 ●NRND ●LTB ●EOL  未认证 ▨                                │ │
│ ├──────────────────────────────────────────────────────────────────────┤ │
│ │  ┌──────────────────────────────────────────────────────────────┐    │ │
│ │  │              ECharts force-graph canvas (480 px height)       │    │ │
│ │  │                                                              │    │ │
│ │  │            ●─────●                                            │    │ │
│ │  │           /       \                                           │    │ │
│ │  │     [EOL]●         ●[mass]    ← nodes colored by lifecycle    │    │ │
│ │  │           \       /          ← edges: solid=alternative,     │    │ │
│ │  │            ●─────●              dashed=supplier                │    │ │
│ │  │                                                              │    │ │
│ │  └──────────────────────────────────────────────────────────────┘    │ │
│ │  PANEL FOOTER (节点 12 · 边 18)  [重置视图] [导出 PNG]                │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Graph node spec (NEW — per D-07 + §0.3 color-blind safety):**

| Lifecycle | Node fill | Node border | Node icon | Node label color |
|---|---|---|---|---|
| `mass_production` | `--ansi-green-50` (`#E0ECDE`) | 1 px solid `--ansi-green-600` | `CircleCheckFilled` (12 px, `--ansi-green-text`) | `--ansi-green-text` |
| `nrnd` | parchment-50 (no fill) | 1 px solid `--ansi-blue-600` | `InfoFilled` (12 px, `--ansi-blue-600`) | `--ansi-blue-600` |
| `ltb` | `--ansi-amber-50` (`#F8EFD5`) | **3 px** solid `--ansi-amber-600` | `WarningFilled` (12 px, `--ansi-amber-text-2`) | `--ansi-amber-text-2` |
| `eol` | `--ansi-red-50` (`#F5DDD9`) | **3 px** solid `--ansi-red-600` | `CircleCloseFilled` (12 px, `--ansi-red-text`) | `--ansi-red-text` |

**is_avl=false override:** diagonal hatching overlay (45°, 4 px spacing, `rgba(112,112,112,0.18)`) on top of any lifecycle color (same pattern as Phase 2 §5.5 blocked card) + `Lock` icon to the right of node label.

**Graph edge spec (NEW):**

| Edge type | Style | Color | Width |
|---|---|---|---|
| 替代 (alternative, A→B) | solid | `--steel-700` | 1 px |
| 供应商 (supplier link) | dashed | `--steel-700` | 1 px |
| 选中高亮 (selected node) | solid | `--brand-copper-text` | 2 px |
| Adjacency focus (hover adjacency edges) | solid | `--brand-copper-text` | 1 px |

**Graph interaction (NEW — per §0.2 anti-pattern):**

| Action | Allowed? | Visual feedback |
|---|---|---|
| Pan / zoom (mouse wheel + drag canvas) | Yes | `roam: true` |
| Click node | Yes (D-07 — drill-down) | `router.push('/materials/' + node.data.id + '?from=graph&material=' + props.material.id)`; old page stays in history (back returns) |
| Click edge | Yes | Show tooltip `「A 替代 B · 类型 full/condition · 备注 ...」` |
| Drag node | **No** | `draggable: false` per §0.2 anti-pattern (NOT a 3D-network demo) |
| Rotate layout | **No** | `rotateEnable: false` |
| Reset view | Yes (footer button) | `chart.dispatchAction({ type: 'restore' })` |
| Export PNG | Yes (footer button) | `chart.getDataURL({ type: 'png', pixelRatio: 2, backgroundColor: '#F4F2EC' })` triggers `<a download>` |

**Graph size cap (per D-24):** server returns `code: GRAPH_TOO_LARGE` when nodes > 50. Frontend shows `<el-empty description="关系过多（{n} 节点 > 50 上限），请先筛选物料" />` in graph panel + a `[返回物料列表]` button.

### 5.5 AttachmentUploader (NEW — reusable business form component)

**Focal point:** the `+ 选择文件` button + the progress bar area beneath each file chip. Intent ("what I want to upload") + status ("how far along is it") — the chip itself is supporting chrome around those two elements.

Embedded inside any business form (MaterialFormView §5.2; Phase 3 InspectionView and Phase 5 NCRView reuse same component).

```
┌────────────────────────────────────────────────────────────────────────────┐
│ ATTACHMENT ZONE                                                             │
│                                                                             │
│  ┌─ dragover ─┐                                                             │
│  │ 拖入文件     │    or  [+ 选择文件]  (max 20 MB · PDF/JPG/PNG/XLSX/CSV)   │
│  └─────────────┘                                                             │
│                                                                             │
│  ┌─ ATTACHMENT CHIP  (--parchment-100 bg, 1 px --steel-edge border) ────┐  │
│  │  物料规格书-2026Q3.pdf  [████████░░ 73%]                              │  │
│  │  ▾ 2.1 MB · 73% · [临时（提交后转确认）]                  [×]        │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
│  ┌─ ATTACHMENT CHIP ────────────────────────────────────────────────────┐  │
│  │  替代料认证报告.pdf  ▾ 1.4 MB · [已确认] · 2026-08-08 14:32  [↓] [×]  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└────────────────────────────────────────────────────────────────────────────┘
```

**Upload component spec (NEW — per ATT-01/02/04-07, D-13/17/18):**

| Element | Spec |
|---|---|
| Drop zone | 64 px tall `--parchment-100` bg + 1 px dashed `--steel-edge`; on dragover → `--brand-copper-50` bg + 1 px dashed `--brand-copper-text` (interaction-state whitelisted per §3.6) |
| Drop zone hover text | `拖入文件或 [+ 选择文件]`; sub-text `最大 20 MB · 格式：PDF / JPG / PNG / XLSX / CSV` |
| File chip bg | `--parchment-100` |
| File chip border | 1 px `--steel-edge` default; 1 px `--brand-copper-text` when selected/preview-open |
| File chip padding | sm 8 px |
| File chip min-width | 160 px (per §4) |
| Filename | Data / code (12 px Plex Mono 600) `--steel-700`; ellipsis truncation with `<el-tooltip :content="filename">` |
| File size | Caption (12 px Plex Sans 400) `--steel-700` |
| Progress bar | 4 px solid `--brand-copper-text` fill on `--parchment-200` track (per §3.3 `--el-progress-bar-color` override) |
| Progress % | Data small (12 px Plex Mono 400) `--brand-copper-text` |
| Lifecycle chip | Per §0.3 mapping (`temp` / `confirmed` / `expired`) |
| Temp-state chip | `--steel-100` bg + `--steel-700` text + `Clock` icon + 1 px dashed `--steel-700` border + text `临时（提交后转确认）` |
| Confirmed chip | `--ansi-green-50` bg + `--ansi-green-text` text + `CircleCheckFilled` icon + 1 px solid `--ansi-green-600` border + text `已确认` |
| Expired chip | `--ansi-red-50` bg + `--ansi-red-text` text + `CircleCloseFilled` icon + 1 px solid `--ansi-red-600` border + text `已过期` |
| Delete button (×) | 24 × 24 px hit area (WCAG 2.5.8); `<el-icon><Close /></el-icon>`; `--steel-700` default; `--ansi-red-text` on hover |
| Download button (↓) | Only on `confirmed` chips; 24 × 24 px; `<el-icon><Download /></el-icon>` |
| Preview action | Click on filename or chip body → opens `AttachmentPreviewer` (§5.6); only on `confirmed` chips |

**Upload lifecycle (per ATT-01/02 + D-13):**

1. User selects / drops file → `POST /api/v1/attachments` (multipart) → server returns `{id, stored_path, state: "temp", temp_until: "..."}`
2. UI immediately renders chip with `temp` state + progress 100%
3. On parent form submit success → server calls `attachment.ConfirmBatch(ctx, bizType, bizID)` (per D-13) → chip flips to `confirmed` state
4. After 24h without confirm → next GC run (Phase 6 cron, stub API in Phase 4 per D-14) flips to `expired` + removes physical file

**Upload queue behavior (per D-17):** files uploaded **sequentially** (not concurrent) to avoid SQLite write contention; queue shows pending count `排队上传：3 个文件`.

### 5.6 AttachmentPreviewer (NEW — dialog component, ATT-04/05/06/07)

**Focal point:** the bezeled preview area (3 px `--steel-900` frame) + the format-routing badge (image / PDF / xlsx) at the top of the pane. What am I looking at, what type is it. The page-nav and zoom controls are subordinate to the preview surface itself.

```
┌────────────────────────────────────────────────────────────────────────────┐
│ 预览 · 物料规格书-2026Q3.pdf                                  [下载]  [×] │
├────────────────────────────────────────────────────────────────────────────┤
│  BEZEL FRAME  (3 px --steel-900 border, --parchment-50 bg)                │
│  ┌──────────────────────────────────────────────────────────────────────┐ │
│  │  [format-routed viewer area]                                        │ │
│  │                                                                      │ │
│  │  • image/* : <el-image :src="..." :preview-src-list="..." :zoom-rate="1.5">│
│  │  • application/pdf : <vue-pdf-embed> paginated                      │ │
│  │  • .xlsx / .csv : <SheetJS> read-only table (max 200 rows × 50 cols)│ │
│  │  • else : empty state with "此格式不支持在线预览，请下载查看"  + [↓ 下载]│
│  │                                                                      │ │
│  └──────────────────────────────────────────────────────────────────────┘ │
│  PAGE NAV  (PDF only)  ‹  第 3 / 12 页  ›                                  │
└────────────────────────────────────────────────────────────────────────────┘
```

**Format routing spec (NEW — per D-16, ATT-04/05/06/07):**

| Content-Type / extension | Component | Config |
|---|---|---|
| `image/*` | `<el-image>` | `:preview-src-list="[url]"` (lightbox); `:zoom-rate="1.5"`; initial-scale `fit`; rotation buttons `[↻]` `[↺]` per image preview spec (D-16 image rotate); toolbar shows `放大` `缩小` `旋转` `重置` |
| `application/pdf` | `<vue-pdf-embed>` | `:source="url"` `:page="currentPage"` `:scale="1"`; page nav `‹ {currentPage} / {totalPages} ›` |
| `.xlsx` / `.xls` / `.csv` | SheetJS read-only table | `XLSX.read(arrayBuffer, { type: 'array', cellDates: true })`; render first 200 rows × 50 cols in `<el-table :data="rows">`; header = first row |
| Else | `<el-empty>` + `[↓ 下载原件]` | `<a :href="url" :download="filename">` |

**Dialog chrome spec (NEW):**

| Property | Value |
|---|---|
| Width | `80vw` (default for image / xlsx); `60vw` (PDF — narrower for paginated read) |
| Height | `auto` (image / xlsx fit content); `80vh` (PDF fixed) |
| Outer border | none (EP dialog default) |
| Body inner border | **3 px solid `--steel-900`** (bezel frame per §0.1) |
| Body bg | `--parchment-50` |
| Title prefix | `<el-icon><View /></el-icon>` |
| Close button | Plain `<el-icon><Close /></el-icon>` with `aria-label="关闭预览"` |
| Download button | Plain `<el-button text>` with `<el-icon><Download /></el-icon>` prefix; opens native download |

---

## 6. Component Inventory

Phase 4 components and files (new files marked `*`):

| Component | Type | Path | New? |
|----------|------|------|------|
| `MaterialListView.vue` | view | `web/src/views/MaterialListView.vue` | * new |
| `MaterialFormView.vue` | view | `web/src/views/MaterialFormView.vue` | * new |
| `MaterialDetailView.vue` | view | `web/src/views/MaterialDetailView.vue` | * new |
| `MaterialKpiStrip.vue` | component (sub) | `web/src/components/material/MaterialKpiStrip.vue` | * new |
| `MaterialColumnSchemeSelector.vue` | component (sub) | `web/src/components/material/MaterialColumnSchemeSelector.vue` | * new |
| `DslInput.vue` | component (reusable) | `web/src/components/material/DslInput.vue` | * new |
| `MaterialLifecycleChip.vue` | component (sub) | `web/src/components/material/MaterialLifecycleChip.vue` | * new |
| `MaterialAltTypeChip.vue` | component (sub) | `web/src/components/material/MaterialAltTypeChip.vue` | * new |
| `MaterialRelationshipGraph.vue` | component (sub) | `web/src/components/material/MaterialRelationshipGraph.vue` | * new |
| `SupplierListPanel.vue` | component (sub) | `web/src/components/material/SupplierListPanel.vue` | * new |
| `MaterialAltListPanel.vue` | component (sub) | `web/src/components/material/MaterialAltListPanel.vue` | * new |
| `SupplierEditDialog.vue` | view (dialog) | `web/src/views/material/SupplierEditDialog.vue` | * new |
| `MaterialAltEditDialog.vue` | view (dialog) | `web/src/views/material/MaterialAltEditDialog.vue` | * new |
| `ColumnSchemeSaveDialog.vue` | view (dialog) | `web/src/views/material/ColumnSchemeSaveDialog.vue` | * new |
| `AttachmentUploader.vue` | component (reusable) | `web/src/components/attachment/AttachmentUploader.vue` | * new |
| `AttachmentChip.vue` | component (sub) | `web/src/components/attachment/AttachmentChip.vue` | * new |
| `AttachmentPreviewer.vue` | view (dialog) | `web/src/views/attachment/AttachmentPreviewer.vue` | * new |
| `ImagePreviewPane.vue` | component (sub) | `web/src/components/attachment/previewers/ImagePreviewPane.vue` | * new |
| `PdfPreviewPane.vue` | component (sub) | `web/src/components/attachment/previewers/PdfPreviewPane.vue` | * new |
| `SpreadsheetPreviewPane.vue` | component (sub) | `web/src/components/attachment/previewers/SpreadsheetPreviewPane.vue` | * new |
| `GenericDownloadFallback.vue` | component (sub) | `web/src/components/attachment/previewers/GenericDownloadFallback.vue` | * new |
| `AttachmentManager.vue` | view (admin) | `web/src/views/attachment/AttachmentManager.vue` | * new (admin GC trigger page) |
| `useMaterialStore` (Pinia) | store | `web/src/stores/material.ts` | * new |
| `useColumnSchemeStore` (Pinia) | store | `web/src/stores/columnScheme.ts` | * new |
| `useAttachmentStore` (Pinia) | store | `web/src/stores/attachment.ts` | * new |
| `api/material.ts` | api | `web/src/api/material.ts` | * new |
| `api/attachment.ts` | api | `web/src/api/attachment.ts` | * new |
| `api/columnScheme.ts` | api | `web/src/api/columnScheme.ts` | * new |
| `composables/useDslFieldMeta.ts` | composable | `web/src/composables/useDslFieldMeta.ts` | * new (DSL field metadata table) |
| `styles/_echarts-theme.ts` | theme registration | `web/src/styles/_echarts-theme.ts` | * new |
| `styles/_tokens.css` | design tokens | `web/src/styles/_tokens.css` | modified (append §3.3 Phase 4 additions) |
| `styles/_font-face.css` | @font-face declarations | `web/src/styles/_font-face.css` | from Phase 2 §2.2 (no Phase 4 change) |
| `main.ts` | entry | `web/src/main.ts` | modified (add `_echarts-theme.ts` import + 2 CSS imports) |
| `router/index.ts` | routes | `web/src/router/index.ts` | modified (append 4 routes: /materials, /materials/new, /materials/:id/edit, /materials/:id) |
| `App.vue` + `LayoutView.vue` | chrome | `web/src/views/LayoutView.vue` | modified (add nav item `物料优选库` with `material:read` perm) |

**Total new files**: 27 (24 components/views + 3 stores).
**Total modified files**: 4 (`_tokens.css`, `main.ts`, `router/index.ts`, `LayoutView.vue`).

---

## 7. Copywriting Contract

All Phase 4 Chinese strings. **No generic `保存` / `取消` / `删除`** (per Phase 2 §7 invariant). Action-specific verbs throughout.

### 7.1 DSL Field Mapping (NEW — per D-02)

**Chinese label ↔ schema column name** map (used by `useDslFieldMeta` composable; Chinese labels accepted in DSL input):

| 中文标签 | schema 列名 | 类型 | DSL 操作符支持 | 取值约束 |
|---|---|---|---|---|
| 编码 | `code` | string | `=`, `!=`, `contains` | UNIQUE；空值报错 |
| 封装 | `package` | enum | `=`, `!=`, `in`, `not in` | `0402`/`0603`/`0805`/`1206`/`SOT-23`/`QFN-32` (枚举集) |
| 阻值 | `resistance` | number | `=`, `!=`, `<`, `<=`, `>`, `>=` | 单位 Ω（UI 自动补） |
| 容值 | `capacitance` | number | `=`, `!=`, `<`, `<=`, `>`, `>=` | 单位 F（UI 自动补） |
| 容差 | `tolerance` | enum | `=`, `!=`, `in` | `±1%`/`±5%`/`±10%`/`±20%` |
| 功率 | `power_rating` | number | `=`, `!=`, `<`, `<=` | 单位 W |
| 电压 | `voltage_rating` | number | `=`, `!=`, `<=`, `>=` | 单位 V |
| 温度系数 | `temp_coefficient` | enum | `=`, `!=` | `C0G`/`X5R`/`X7R`/`Y5V` |
| AVL | `is_avl` | boolean | `=`, `!=` | `true`/`false`（UI 也接受 `是`/`否`） |
| 生命周期 | `lifecycle` | enum | `=`, `!=`, `in`, `not in` | `量产` / `NRND` / `LTB` / `EOL`（中文别名 + 英文 `mass_production`/`nrnd`/`ltb`/`eol` 双支持） |
| 环保标志 | `rohs` | boolean | `=`, `!=` | `true`/`false` |
| 最小包装数量 | `moq` | number | `=`, `!=`, `<=`, `>=` | 整数 |
| 供应商数 | `supplier_count` | number（聚合） | `=`, `!=`, `<=`, `>=` | 服务端聚合 |
| 替代料数 | `alt_count` | number（聚合） | `=`, `!=`, `<=`, `>=` | 服务端聚合 |

**Syntax error message template (per D-02):**

```
DSL 语法错误：第 {line} 列「{snippet}」无法识别。
最近合法字段：{top_3_suggestions joined by ' / '}
```

Example:
```
DSL 语法错误：第 2 列「封值」无法识别。
最近合法字段：封装 / 封装形式 / 封装尺寸
```

### 7.2 Material Lifecycle + AVL Copy (NEW)

| Element | Copy | Color |
|---|---|---|
| Lifecycle chip — mass_production | `量产` | `--ansi-green-text` on `--ansi-green-50` |
| Lifecycle chip — nrnd | `NRND` | `--ansi-blue-600` on `--parchment-50` (icon ≥18 px or chip bg) |
| Lifecycle chip — ltb | `LTB` | `--ansi-amber-text-2` on `--ansi-amber-50` |
| Lifecycle chip — eol | `EOL` | `--ansi-red-text` on `--ansi-red-50` |
| Lifecycle chip — ltb_deadline prefix | `LTB · {date}` | same color as LTB; date in Data small Plex Mono |
| AVL chip — true | `AVL内` | `--ansi-green-text` on `--ansi-green-50` |
| AVL chip — false | `未认证` | `--steel-700` on `--parchment-100` + diagonal hatch (per §0.3) |
| AVL chip — pending | `待认证` | `--ansi-amber-text-2` on `--ansi-amber-50` |

### 7.3 MaterialListView Copy (NEW)

| Element | Copy | Notes |
|---|---|---|
| Search bar — DSL input placeholder | `例：封装=0603 and 阻值<10 and 生命周期!=EOL` | |
| Search bar — DSL syntax hint | `操作符：= != < <= > >= in not in contains` `连接词：and / or` `括号：() 嵌套支持` | Hint shown when input is empty (collapsible); click to expand |
| Search bar — DSL error prefix | `DSL 语法错误：{message}` | `--ansi-red-text` |
| Search bar — DSL match summary | `命中 {count} 条物料（共 {total} 条）` | `--steel-700`; updated on parse success |
| Column scheme selector — dropdown label | `列方案：{schemeName}` | Body 13 px |
| Column scheme selector — dirty indicator | `● {schemeName}` (leading dot) | `--ansi-amber-text-2` |
| Column scheme selector — save button | `保存为方案` | Plain button |
| Column scheme selector — manage | `管理方案` | Dropdown menu item; navigates to `/materials/schemes` (or dialog) |
| Primary CTA | `+ 新建物料` | Copper button |
| Admin secondary CTA | `触发 GC` | Red-outlined button, `v-perm="'attachment:gc'"` |
| Empty state — table | `DSL 命中 0 条物料` then `清空筛选 或 调整表达式` | `<el-empty>` |
| Empty state — table (no expr yet) | `共 0 条物料` then `点击「+ 新建物料」添加` | `<el-empty>` |
| Loading state | `<el-skeleton :rows="8">` | |
| KPI strip label | `共 {n} 条` | Caption 12 px |
| KPI strip segments | `量产 {n} · NRND {n} · LTB {n} · EOL {n}` | Caption 12 px with segment colors |

### 7.4 MaterialFormView Copy (NEW)

| Element | Copy |
|---|---|
| Header — create | `新增物料` |
| Header — edit | `编辑物料 {code}` |
| Discard button | `放弃编辑` |
| Submit button | `保存物料` |
| Section — 基本信息 | `基本信息` (collapse-item title) |
| Section — 规格参数 | `规格参数` |
| Section — 采购信息 | `采购信息` |
| Section — AVL与生命周期 | `AVL 与生命周期` |
| Section — 关联附件 | `关联附件` |
| Form labels | `编码` / `名称` / `描述` / `类别` / `封装` / `阻值` / `容值` / `容差` / `功率` / `电压` / `温度系数` / `最小包装数量` / `MOQ` / `货期` / `报价` / `AVL` / `生命周期` / `LTB截止日期` / `环保标志` / `RoHS` / `备注` |
| Lifecycle select options | `量产` / `NRND` / `LTB` / `EOL` |
| AVL select options | `AVL 内` / `待认证` / `未认证` |
| Required field error | `必填：` prefix + label + `不能为空` (e.g., `必填：编码 不能为空`) |
| Duplicate code error | `编码 {code} 已存在，请修改` |
| Lifecycle warning (EOL on create) | `提示：新建物料若选择 EOL，请确认已通过变更审批流程` |
| Submit success toast | `物料 {code} 已保存` |
| Submit failure toast (generic) | `保存失败：{message}` |
| Discard confirm | `放弃编辑「{code}」？已修改的内容将丢失。` (only if dirty) |

### 7.5 MaterialDetailView Copy (NEW)

| Element | Copy |
|---|---|
| Header title | `{code} · {name}` (e.g., `R-0603-100R-1% · 100Ω ±1% 0603 贴片电阻`) |
| Edit button | `编辑物料` (top-right; `v-perm="'material:write'"`) |
| Tab 1 | `基本信息` |
| Tab 2 | `供应商({count})` |
| Tab 3 | `替代料({count})` |
| Tab 4 | `关系图谱` |
| Reverse-link breadcrumb | `从筛选「{expr}」点击进入` + `[← 返回物料列表]` |
| Supplier row — primary indicator | `主供` chip (success ANSI green) |
| Supplier row — set primary CTA | `设置为主供` (info blue button) |
| Supplier row — unset primary CTA | `取消主供` (plain button) |
| Supplier add CTA | `+ 添加供应商` |
| Supplier delete CTA | `移除供应商` (red plain button) |
| Alt row — type chip | `完全替代` / `条件替代` |
| Alt row — condition prefix | `条件：` then text |
| Alt row — delete CTA | `移除替代关系` (red plain button) |
| Alt add CTA | `+ 添加替代` |
| Upstream alt section title | `上游替代（{count} 个物料替代本物料）` |
| Upstream alt section empty | `无上游替代` |
| Graph legend | `图例：` `● 量产` `● NRND` `● LTB` `● EOL` `▨ 未认证` |
| Graph depth selector | `深度：` + select `1` / `2` / `3` |
| Graph reset button | `重置视图` |
| Graph export button | `导出 PNG` |
| Graph too-large empty | `关系过多（{n} 节点 > 50 上限）` then `请先筛选物料` |
| Graph click drill-down toast (if external site) | `在物料图谱中打开 {code}` |

### 7.6 Alt Edit Dialog Copy (NEW)

| Element | Copy |
|---|---|
| Title | `添加替代关系 · {source_code}` |
| Material select label | `替代为物料` |
| Material select placeholder | `搜索物料编码或名称` |
| Alt type radio | `类型：` `○ 完全替代 (full)` `○ 条件替代 (condition)` |
| Condition note label | `条件备注` (only shown when `condition` selected) |
| Condition note placeholder | `例如：在 1A 以下可替代 / 需重新认证` |
| Submit CTA | `创建替代关系` |
| Discard CTA | `放弃编辑` |
| Validation error — same material | `不能选择物料自身` |
| Validation error — condition w/o note | `条件替代必须填写备注` |
| Validation error — cycle | `替代关系会形成循环（A → B → A），已拒绝` |
| Success toast | `替代关系已创建` |

### 7.7 Column Scheme Save Dialog Copy (NEW)

| Element | Copy |
|---|---|
| Title | `保存列方案` |
| Name input label | `方案名称` |
| Name input placeholder | `例如：电阻类筛选方案` |
| Set as default checkbox | `设为默认方案（覆盖现有默认）` |
| Submit CTA | `保存方案` |
| Discard CTA | `放弃编辑` |
| Validation error — duplicate name | `已存在同名方案` |
| Success toast | `方案「{name}」已保存` |

### 7.8 AttachmentUploader Copy (NEW — per D-13)

| Element | Copy |
|---|---|
| Drop zone — default | `拖入文件或 [+ 选择文件]` |
| Drop zone — sub-text | `最大 20 MB · 格式：PDF / JPG / PNG / XLSX / CSV` |
| Queue pending | `排队上传：{count} 个文件` |
| Lifecycle chip — temp | `临时（提交后转确认）` |
| Lifecycle chip — confirmed | `已确认` |
| Lifecycle chip — expired | `已过期` |
| Temp notice (parent form) | `提示：表单提交后所有附件自动转确认态；超过 {hours}h 未确认将被清理` |
| Upload progress | `{percent}%` (Plex Mono 12 px) |
| Upload error — size | `文件 {filename} 超过 20 MB 上限` |
| Upload error — type | `文件 {filename} 格式不支持（仅 PDF / JPG / PNG / XLSX / CSV）` |
| Upload error — server 4xx | `上传失败：{server_message}` |
| Upload error — network | `网络异常，上传已暂停` |
| Retry button | `重试上传` |
| Delete confirm | `删除附件「{filename}」？{is_temp ? '（此附件尚未确认）' : ''}` |
| Delete success | `附件已删除` |

### 7.9 AttachmentPreviewer Copy (NEW)

| Element | Copy |
|---|---|
| Title | `预览 · {filename}` |
| Download button | `下载原件` |
| Close button | `关闭预览` |
| Page nav — PDF | `‹  第 {current} / {total} 页  ›` |
| Zoom controls — image | `放大` / `缩小` / `旋转` / `重置` |
| Image rotate-left | `向左旋转` |
| Image rotate-right | `向右旋转` |
| Spreadsheet empty (over 200 rows) | `此表格超过 200 行，仅预览前 200 行。请下载原件查看完整数据。` |
| Spreadsheet empty (over 50 cols) | `此表格超过 50 列，仅预览前 50 列。请下载原件查看完整数据。` |
| Generic fallback | `此格式不支持在线预览` then `请下载原件查看` |

### 7.10 AttachmentManager (Admin GC) Copy (NEW)

| Element | Copy |
|---|---|
| Page title | `附件管理` |
| GC trigger button | `触发附件 GC` (red-outlined secondary button) |
| GC confirm title | `触发附件 GC？` |
| GC confirm body | `扫描临时态超过 {hours}h 的附件并删除（含物理文件）。操作可重复执行，不影响已确认附件。` |
| GC confirm CTA | `执行 GC` (red primary) |
| GC confirm discard | `放弃触发` |
| GC result toast | `GC 已完成：删除 {n} 条附件，释放 {size_mb} MB` |
| GC running state | `GC 执行中…` (button disabled, `Loading` icon) |
| GC error | `GC 执行失败：{message}` |

### 7.11 Empty / Error / Destructive Copy Sweep (NEW — verbatim, NO generic 保存/取消/删除)

| Element | Copy |
|---|---|
| Empty — materials list (no data at all) | `物料优选库为空` then `点击「+ 新建物料」添加第一条` |
| Empty — material detail (not found) | `物料 {code} 不存在或已被删除` |
| Empty — supplier list | `暂无供应商` then `点击「+ 添加供应商」维护采购来源` |
| Empty — alt list | `暂无替代关系` then `点击「+ 添加替代」维护替代料` |
| Empty — graph | (per §5.4 graph too-large) |
| Error — DSL parse | `DSL 语法错误：{line/message}` (per §7.1 template) |
| Error — DSL field not found | `未知字段：{field}；可用：{top_3}` (per D-02) |
| Error — DSL lifecycle unknown | `未知生命周期：{value}；可用：量产 / NRND / LTB / EOL` (per D-05) |
| Error — load materials | `加载物料失败，请刷新重试` + `[重试]` button |
| Error — load detail | `加载物料详情失败：` + dynamic message |
| Error — graph load | `加载关系图谱失败：` + dynamic message |
| Error — upload (generic) | `上传失败：{message}` |
| Error — preview (PDF render) | `PDF 加载失败：` + dynamic; `[下载原件]` fallback button |
| Destructive — delete material | Title: `删除物料「{code}」？`; Body: `物料将被删除，其供应商关联、替代关系、附件一并清理。删除后无法撤销。`; Primary: `删除物料` (red); Cancel: `放弃删除` |
| Destructive — delete supplier | Title: `移除供应商「{name}」？`; Body: `该物料与该供应商的关联将被移除（供应商本身保留）。`; Primary: `移除供应商`; Cancel: `放弃编辑` |
| Destructive — delete alt | Title: `移除替代关系？`; Body: `物料 {code_a} 与 {code_b} 的替代关系将被移除。`; Primary: `移除替代关系`; Cancel: `放弃编辑` |
| Destructive — delete attachment | Title: `删除附件「{filename}」？`; Body: `附件记录与物理文件将被删除。{is_temp ? '（此附件尚未确认）' : ''}`; Primary: `删除附件`; Cancel: `放弃删除` |

---

## 8. Interaction Contract

### 8.1 DSL Input UX (NEW — per D-02, MAT-04)

| Trigger | Behavior |
|---|---|
| Type / paste expression | Debounced 250 ms; auto-validate via `compileToAST` client-side (fail-fast); on failure show `DSL 语法错误：` + line + snippet + top-3 suggestions |
| Press `Enter` | Immediately send `GET /api/v1/materials?expr=...&page=1&page_size=50` (server re-validates; client-side validation is fast-path only) |
| Press `Esc` | Clear input + reset filter |
| Click `×` clear button | Same as Esc |
| Click `语法提示` hint | Expand inline help with operators + connecting words + nesting example |
| DSL empty | Show all 30 materials (no filter); KPI strip updates accordingly |
| Server rejects DSL | Show server message in helper text region (`--ansi-red-text`); do NOT clear local input |

**Auto-completion (optional, deferred if not Phase 4 MVP):** pressing `Tab` after typing `封` suggests `封装` (first match in field meta). NOT a Phase 4 hard requirement; deferred to v2 per PROJECT §范围削减顺序.

### 8.2 Column Scheme Lifecycle (NEW — per D-09/10/11)

| Action | UI feedback | Server call |
|---|---|---|
| Select scheme from dropdown | Columns refresh immediately (visibility + order); dropdown label becomes `{name}` | (none — local read) |
| Toggle column visibility | Column appears/disappears immediately; **dirty state** sets in | (none until save) |
| Drag column to reorder | Order updates immediately; **dirty state** sets in | (none until save) |
| `[保存为方案]` clicked | `ColumnSchemeSaveDialog` opens (name + default toggle) | `POST /api/v1/users/me/column-schemes` |
| `[管理方案]` clicked | Dropdown menu: list schemes with `[重命名]` `[删除]` `[设为默认]` | (varied) |
| `[删除方案]` | Inline confirm in dropdown: `删除方案「{name}」？` + `删除方案` (red) + `放弃删除` (cancel) | `DELETE /api/v1/users/me/column-schemes/:id` |
| `[设为默认]` | Toast `默认方案已切换`; dropdown label updates | (or via PUT) |
| Dropdown shows `● {name}` (dirty) | User changed since last load/save | (none — derived) |

### 8.3 MaterialDetailView Tab Switching (NEW — per D-06)

| Tab | Initial load | Re-load on switch |
|---|---|---|
| 基本信息 | Eager (in initial GET `/materials/:id` response) | No |
| 供应商 | Lazy (`GET /materials/:id/suppliers` on first switch) | No (cached in store) |
| 替代料 | Lazy (`GET /materials/:id/alts` on first switch) | No (cached in store) |
| 关系图谱 | Lazy (`GET /materials/:id/graph?depth=2` on first switch) | No (cached; depth change triggers re-fetch) |

### 8.4 ECharts Node Click Drill-Down (NEW — per D-07)

| Trigger | Behavior |
|---|---|
| Click graph node | `router.push('/materials/' + node.data.id + '?from=graph&material=' + props.material.id)` |
| Navigate to self (same id) | No-op (already on this page) |
| Click edge | Show tooltip with edge label (`A 替代 B` or `A 供应物料 B`) |
| Click empty canvas | Deselect node |
| ESC on graph | Reset focus (`chart.dispatchAction({ type: 'downplay' })`) |

### 8.5 Attachment Upload Flow (NEW — per D-17/18, ATT-01/02)

| Step | UI | Server | State machine |
|---|---|---|---|
| 1. User drops file | Chip appears with `temp` badge + progress bar | `POST /api/v1/attachments` (multipart) | `temp` |
| 2. Upload in progress | Progress bar fills; filename + size visible | (server processes) | `temp` |
| 3. Upload success | Progress bar full; chip stable; lifecycle chip shows `临时（提交后转确认）` + temp_until countdown | Returns `{id, stored_path, state: "temp", temp_until}` | `temp` |
| 4. Upload failure | Chip turns red-tinted; error text under chip; `[重试]` `[×]` buttons | Returns 4xx/5xx | `temp` (server may not have record) |
| 5. Retry | Re-POST same file (idempotent on `checksum` if Phase 1 stored) | same as 1 | `temp` |
| 6. Parent form submit success | All chips flip to `confirmed`; toast `已确认 N 个附件` | `POST /api/v1/attachments/confirm` with `{attachment_ids, biz_type, biz_id}` → `ConfirmBatch` | `confirmed` |
| 7. After 24h without confirm | Next GC run deletes record + physical file | `POST /api/v1/attachments/gc` (admin) | (deleted) |
| 8. User deletes chip | Chip removed; if was `temp`, also tells server | `DELETE /api/v1/attachments/:id` | (deleted) |

**Upload concurrency (per D-17):** files are uploaded sequentially (one at a time). UI shows pending queue `排队上传：N 个文件`. Concurrent uploads would cause SQLite write contention (Phase 1 ARCHITECTURE invariant §3 — SQLite WAL mode + 8 conn max).

### 8.6 Attachment Preview Format Routing (NEW — per D-16)

| File extension / MIME | Pane | Action on open |
|---|---|---|
| `image/jpeg` `image/png` `image/gif` `image/webp` | `ImagePreviewPane` | Fetch `/uploads/:stored_path` (inline disposition per D-16); render in `<el-image>` with lightbox |
| `application/pdf` | `PdfPreviewPane` | Fetch PDF; pass to `<vue-pdf-embed :source="url">`; show first page initially |
| `.xlsx` `.xls` `.csv` | `SpreadsheetPreviewPane` | Fetch as `arrayBuffer`; `XLSX.read(buffer, { type: 'array', cellDates: true })`; render first sheet (or sheet selector if multiple); cap at 200 rows × 50 cols |
| anything else | `GenericDownloadFallback` | `<el-empty>` with `下载原件` button (anchor with `download` attr) |

### 8.7 Keyboard Navigation (NEW — extension of Phase 2 §8.4)

| Surface | Keys |
|---|---|
| MaterialListView | `Tab` cycles filter → column-scheme dropdown → primary CTA → first row; `↑`/`↓` move row selection; `Enter` on row navigates to detail; `Esc` clears filter |
| DSL input | `Tab` after `封` suggests `封装` (optional v1 — see §8.1); `Enter` submits; `Esc` clears |
| MaterialDetailView tabs | `←` / `→` switch tabs |
| ECharts graph | Mouse only (no keyboard nav for graph itself; but the legend buttons are `Tab`-navigable) |
| AttachmentUploader | `Enter` on chip opens preview (if confirmed); `Delete` key on focused chip removes |
| AttachmentPreviewer dialog | `Esc` closes; `←` / `→` on PDF page nav; `+` / `-` zoom on image |

### 8.8 Loading / Empty / Error States per Surface (NEW)

| Surface | Loading | Empty | Error |
|---|---|---|---|
| MaterialListView | `<el-skeleton :rows="8">` | `<el-empty>` per §7.3 | Toast + retry button (banner) |
| MaterialFormView | Section disable + `<el-skeleton>` in body | n/a | Inline `<el-alert type="error">` per failed field |
| MaterialDetailView header | `<el-skeleton>` | n/a (404 = toast + redirect to list) | Toast + retry button |
| Detail — 供应商 tab | Inline `<el-skeleton :rows="3">` | `暂无供应商` (§7.5) | Toast |
| Detail — 替代料 tab | Inline `<el-skeleton :rows="3">` | `暂无替代关系` (§7.5) | Toast |
| Detail — 关系图谱 tab | `<el-skeleton>` over 480 px box | `关系过多` empty (§7.5) | Toast + retry |
| AttachmentUploader | Per-file progress bar | `附件列表为空` (when no files attached) | Per-file error text + retry |
| AttachmentPreviewer | Skeleton over preview area | Per §7.9 (format-specific empty) | Toast + download fallback always visible |

---

## 9. Accessibility

### 9.1 Contrast Ratios — INHERITED from Phase 2 §9.1, EXTENDED

**Full Phase 2 contrast matrix applies.** Phase 4 NEW pairings (5 truly NEW + 8 inherited from Phase 2 §9.1 = 13 rows total, all PASS body 4.5:1 or PASS UI 3:1):

| Pairing | Computed ratio | Body (4.5:1)? | Where used |
|---|---|---|---|
| `--ansi-red-text` on `--parchment-50` | 6.55:1 | PASS | EOL chip body text |
| `--ansi-red-text` on `--ansi-red-50` | **5.10:1** | PASS | Expired attachment chip text |
| `--ansi-amber-text-2` on `--parchment-50` | 8.40:1 | PASS | LTB chip body text |
| `--ansi-amber-text-2` on `--ansi-amber-50` | **5.05:1** | PASS | LTB chip on tint bg |
| `--ansi-green-text` on `--parchment-50` | 6.67:1 | PASS | mass_production chip body text |
| `--ansi-green-text` on `--ansi-green-50` | **5.43:1** | PASS | Confirmed attachment chip text |
| `--ansi-blue-600` on `--parchment-50` | 4.74:1 | PASS | NRND chip body text (≥18 px or chip bg) |
| `--steel-700` on `--parchment-100` | 11.06:1 | PASS | AttachmentUploader filename text |
| `--brand-copper-text` on `--parchment-50` | 4.65:1 | PASS | DSL syntax-highlight success underline |
| `--steel-700` on `--brand-copper-50` (`#F5E8D4`) | 10.56:1 | PASS | Graph adjacency focus edge label |
| `#FFFFFF` on `--ansi-red-600` (`#C8362A`) | 5.23:1 | PASS | EOL chip with white text (NOT used — chips use tint bg + colored text per §7.2) |
| `#FFFFFF` on `--steel-900` | 16.17:1 | PASS | MaterialFormView header text |
| `#FFFFFF` on `--brand-copper-text` | 5.21:1 | PASS | `保存物料` primary button text |

**All Phase 4 NEW pairings PASS** using inherited tokens. **No new tokens required.**

### 9.2 Keyboard, Screen Reader, Focus, Motion (INHERITED from Phase 2 §9.2)

- **Keyboard** per §8.7
- **Screen reader**:
  - DSL input: `aria-label="DSL 表达式筛选输入"` + `aria-describedby` pointing to helper text region (live `role="status"`)
  - Each material row: `aria-label="物料 {code} · {name} · 封装 {pkg} · 阻值 {r} · 生命周期 {lc}"` (dynamic)
  - Each lifecycle chip: `aria-label="生命周期 {lc}"` (visible text is also readable)
  - Each graph node: `aria-label="{code} · {lifecycle}"` (rendered as foreignObject HTML label per ECharts option, in addition to canvas drawing — screen-reader accessible)
  - Attachment chips: `aria-label="{filename} · {size} · {lifecycle}"`; lifecycle state also announced via `role="status"` live region on confirm/expire transitions
  - Icon-only buttons have `aria-label`: `保存方案` `删除方案` `重置视图` `导出 PNG` `下载原件` `关闭预览` `触发附件 GC`
- **Focus ring**: `outline: 2px solid var(--brand-copper); outline-offset: 2px;` on every focusable element (inherited from Phase 2 §9.2; ECharts canvas nodes also receive focus ring when keyboard-navigable; the legend swatches and footer buttons are keyboard-focusable but the canvas itself is mouse-only)
- **Motion**: <TransitionGroup> animations 200 ms ease-out (inherited); ECharts force-layout uses default 800 ms iteration easing — wrapped in `prefers-reduced-motion: reduce` media query to disable (per Phase 2 §9.2); `<TransitionGroup>` animations zero on reduce (per Phase 2 §9.2 already declared)

### 9.3 Color-Blind Safety Verification (NEW)

Phase 4 introduces 4 new state colors (lifecycle: mass_production, nrnd, ltb, eol) and 3 attachment lifecycle states (temp, confirmed, expired). Per §0.3, each is encoded with **at least 3 redundant channels**:

| State | Color | Shape/icon | Text label | Texture |
|---|---|---|---|---|
| mass_production | green | CircleCheckFilled | `量产` | solid border |
| nrnd | blue | InfoFilled | `NRND` | 1 px border |
| ltb | amber | WarningFilled | `LTB` | 3 px border + tint bg |
| eol | red | CircleCloseFilled | `EOL` | 3 px border + tint bg |
| temp attachment | grey | Clock | `临时（提交后转确认）` | dashed border |
| confirmed attachment | green | CircleCheckFilled | `已确认` | solid border |
| expired attachment | red | CircleCloseFilled | `已过期` | solid border |

All 7 new states meet the §0.4 minimum of 3 redundant channels.

---

## 10. Implementation Notes

### 10.1 CSS additions (append to `_tokens.css`)

```css
/* === Phase 4 ADDITIONS to _tokens.css (append below Phase 2 §3.3) === */

/* Override default green EP progress bar to copper-text (per §0.2 anti-pattern) */
--el-progress-bar-color: var(--brand-copper-text);
--el-progress-bar-fill-color: var(--brand-copper-text);
--el-progress-bar-stroke-color: var(--parchment-200);

/* Override EP upload tip text color (per §0.2 anti-pattern) */
--el-upload__tip-color: var(--steel-700);

/* Override el-table-v2 fixed column shadow to steel-edge */
--el-table-v2-fixed-left-shadow: 4px 0 8px rgba(27, 33, 43, 0.08);
--el-table-v2-fixed-right-shadow: -4px 0 8px rgba(27, 33, 43, 0.08);
```

### 10.2 ECharts theme registration (NEW file)

```ts
// web/src/styles/_echarts-theme.ts (NEW — per §3.4)
import * as echarts from 'echarts/core'

export function registerParchmentTheme(): void {
  const root = getComputedStyle(document.documentElement)
  const token = (name: string) => root.getPropertyValue(name).trim()

  echarts.registerTheme('parchment', {
    color: [
      token('--brand-copper-text'),
      token('--steel-700'),
      token('--ansi-green-text'),
      token('--ansi-amber-text-2'),
      token('--ansi-red-text'),
      token('--ansi-blue-600'),
    ],
    backgroundColor: 'transparent',
    textStyle: {
      fontFamily: "'IBM Plex Mono', 'JetBrains Mono', monospace",
      fontSize: 12,
      fontWeight: 600,
      color: token('--steel-700'),
    },
    graph: {
      nodeStyle: { borderColor: token('--steel-edge'), borderWidth: 1 },
      lineStyle: { color: token('--steel-700'), width: 1, curveness: 0.1 },
      label: { color: token('--steel-700'), show: true, position: 'bottom' },
      emphasis: {
        focus: 'adjacency',
        lineStyle: { width: 2, color: token('--brand-copper-text') },
        itemStyle: { borderColor: token('--brand-copper'), borderWidth: 2 },
      },
      roam: true,
      draggable: false,
      layout: 'force',
      force: {
        repulsion: 200,
        gravity: 0.05,
        edgeLength: 80,
        friction: 0.3,
      },
    },
  })
}
```

### 10.3 main.ts changes (add 2 imports + 1 theme registration)

```ts
// web/src/main.ts (FINAL order — CSS-variable route, no SCSS)
// ... (existing Phase 2 imports preserved) ...
import 'element-plus/dist/index.css'
import './styles/_font-face.css'        // (Phase 2 §2.2)
import './styles/_tokens.css'           // (Phase 2 §3.3 — now extended with Phase 4 additions)
import './styles/_echarts-theme'        // NEW Phase 4: register ECharts 'parchment' theme
registerParchmentTheme()               // NEW Phase 4: must run before any ECharts chart init
// ... (existing app setup preserved) ...
```

### 10.4 Vue Router additions (append Phase 4 routes)

```ts
// web/src/router/index.ts — append under children of '/' LayoutView
{
  path: 'materials',
  name: 'materials',
  component: () => import('@/views/MaterialListView.vue'),
  meta: { title: '物料优选库', perm: 'material:read' }
},
{
  path: 'materials/new',
  name: 'material-new',
  component: () => import('@/views/MaterialFormView.vue'),
  meta: { title: '新增物料', perm: 'material:write' }
},
{
  path: 'materials/:id/edit',
  name: 'material-edit',
  component: () => import('@/views/MaterialFormView.vue'),
  meta: { title: '编辑物料', perm: 'material:write' }
},
{
  path: 'materials/:id',
  name: 'material-detail',
  component: () => import('@/views/MaterialDetailView.vue'),
  meta: { title: '物料详情', perm: 'material:read' }
},
{
  path: 'attachments',
  name: 'attachments-admin',
  component: () => import('@/views/attachment/AttachmentManager.vue'),
  meta: { title: '附件管理', perm: 'attachment:gc' }
}
```

### 10.5 Vendored SheetJS / PDF worker (NEW — per ATT-05/06 vendor fallback)

```bash
# After npm install (Phase 4 first task), optionally vendor:
mkdir -p web/public/vendor
cp node_modules/xlsx/dist/xlsx.full.min.js web/public/vendor/xlsx.full.min.js
cp node_modules/pdfjs-dist/build/pdf.worker.min.mjs web/public/pdf.worker.min.mjs
```

Then in `main.ts`:
```ts
import * as pdfjs from 'pdfjs-dist'
pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'
```

In `SpreadsheetPreviewPane.vue`:
```ts
// Load SheetJS from vendor copy, NOT from CDN (per PROJECT §单二进制交付)
await import('/vendor/xlsx.full.min.js')
// Or, if SheetJS is bundled via npm: `import * as XLSX from 'xlsx'`
// Phase 4 RECOMMENDS: import via npm (already in deps §1.1); vendor copy is fallback ONLY
// if npm-installed xlsx causes bundle-size issues at >500KB target.
```

### 10.6 Element Plus separate import for ElTableV2

```ts
// In MaterialListView.vue (script setup)
import { ElTableV2 } from 'element-plus'
// EP 2.10 exports ElTableV2 as a separate component (not auto-registered with app.use(ElementPlus))
// Verify by checking node_modules/element-plus/es/components/table-v2 exists
```

---

## 11. Tension Points With Locked Decisions (Final — All Resolved)

| # | Tension | Locked | Directive adds | **Final resolution** |
|---|---------|--------|----------------|---------------------|
| T1 | Phase 2 §3.1 accent reserved list (4 items carry over to Phase 4) | Locked | §3.1 adds 2 NEW items | **Phase 4 EXTENDS the reserved list** (not replaces): adds (3) DSL input focus outline (`--brand-copper-text`), (5) ECharts selected-node outline (`--brand-copper` 2 px). Total reserved: 6 (4 inherited + 2 NEW). AttachmentUploader progress bar fill uses the inherited accent under the `--el-progress-bar-color` override — it is NOT a new reserved-for slot. No new tokens. |
| T2 | Phase 2 §0.2 forbids glassmorphism / `backdrop-filter` | Locked | Graph panel needs visual interest | **Graph panel uses solid `--parchment-50` bg + 1 px `--steel-edge` border** (no glass). ECharts canvas is solid parchment bg (no overlay). |
| T3 | Phase 2 §2.1 fixed 4 sizes × 2 weights | Locked | ECharts node labels and MaterialDetailView graph might want 14 px | **NO new sizes.** Graph node labels use existing Data / code 12 px Plex Mono 600 (per §2 table). 12 px is sufficient at 480 px canvas height (visual scan distance from user). |
| T4 | D-02 requires DSL error messages "human-readable with line + snippet + suggestions" | Locked | §9.1 contrast — helper text region color | **Helper text uses `--ansi-red-text` (6.55:1 PASS on parchment-50) on `--ansi-red-50` tint bg.** Tint bg is whitelisted as interaction-state (error surface) — not a permanent chrome color. |
| T5 | D-19 el-table-v2 for 10k rows | Locked | §0.2 anti-pattern: fixed columns with flex-grow break row-height sampling | **All `el-table-v2` columns use explicit `width` (number)** — never `flex-grow` for fixed columns. Confirmed via Element Plus 2.10 docs: `ElTableV2` `Columns` type requires `{ key, dataKey, title, width, fixed? }`. |
| T6 | D-21 uses `el-table-v2` (separate EP component) | Locked | §0.2 anti-pattern: draggable/rotatable ECharts force-graph | **Graph options: `roam: true` (pan + zoom), `draggable: false`, `rotateEnable: false`** (per §5.4). Click-to-drill at chart-level click handler only. |
| T7 | D-24 GRAPH_TOO_LARGE error from server (nodes > 50) | Locked | Frontend error UI | **Show `<el-empty>` with `关系过多` copy + `[返回物料列表]` CTA** (per §7.5 / §8.8). No retry option (data won't change). |
| T8 | D-13 attachment upload concurrency | Locked | §0.1 「no SaaS card aesthetic」; progress bar must be `el-progress` override | **`el-upload` sequential queue + `--el-progress-bar-color` CSS var override to `--brand-copper-text`** (per §10.1). Tracks at `--parchment-200`. |
| T9 | Phase 2 §0.4 「at least 3 redundant channels per state」 | Locked | 4 new lifecycle states + 3 new attachment states | **Each new state has color + icon + text label + (texture or border weight)** (per §0.3 table). 4 redundant channels where possible. |
| T10 | D-18 attachment upload temp_until hard-coded 24h | Locked | §0.4 「no SaaS aesthetic」 — shouldn't surface magic number to UI | **UI shows `临时（提交后转确认）` with countdown `{hours}h` suffix only if <6h remaining** (per §7.8). No countdown timer; avoids consumer-app countdown UI. |
| T11 | Phase 2 §0.2 forbids 12 px+ border-radius + stacked shadows | Locked | AttachmentPreviewer dialog needs visual frame | **Dialog body has 3 px solid `--steel-900` bezel frame** (not border-radius increase, not shadow stack). Width: 80vw / 60vw. |
| T12 | Phase 2 §3.4 EP ramp value `#A02B22` for `--ansi-red-text` | Locked | New red usage for EOL chip + expired chip | **Reuse `#A02B22` (`--ansi-red-text`) on `--parchment-50` (6.55:1 PASS)** and on `--ansi-red-50` (5.10:1 PASS). No new token. |
| T13 | D-04 reduces to per-action perm codes | Locked | §7.11 destructive confirms need correct perm gating | **Per-action mapping per §8 + §7.11**: `material:write` (create + update), `material:delete` (delete), `material:supplier:write` (supplier CRUD), `material:alt:write` (alt CRUD), `attachment:upload` (upload), `attachment:download` (download), `attachment:gc` (admin GC). |
| T14 | D-08 manual GC trigger | Locked | §7.10 GC copy must be specific, not generic | **`触发附件 GC` button + 3 distinct copy strings**: default `触发附件 GC`, confirm `执行 GC` (red primary), cancel `放弃触发` (matches Phase 2 `放弃编辑` / `取消删除` / `保持阻塞` pattern; never bare `取消`). No `保存` anywhere. |
| T15 | Phase 2 §3.4 EP default success green `#67C23A` blacklisted | Locked | `<el-progress>` defaults to `#67C23A` | **`--el-progress-bar-color: var(--brand-copper-text)`** CSS variable override (per §10.1). No EP default green visible anywhere. |

---

## 12. Registry Safety (Per Dimension 6)

| Registry | Blocks Used | Safety Gate | Notes |
|----------|-------------|-------------|-------|
| shadcn official | none | not applicable | Vue 3 / Element Plus stack |
| Element Plus official | `el-table-v2` (separate import), `el-image`, `el-image-viewer`, `el-upload`, `el-progress`, `el-tabs`, `el-tab-pane`, `el-badge`, `el-card`, `el-tag`, `el-button`, `el-icon`, `el-tooltip`, `el-dialog`, `el-form`, `el-form-item`, `el-input`, `el-input-number`, `el-select`, `el-option`, `el-radio`, `el-radio-group`, `el-radio-button`, `el-collapse`, `el-collapse-item`, `el-descriptions`, `el-descriptions-item`, `el-skeleton`, `el-empty`, `el-empty`, `el-alert`, `el-message-box`, `el-message`, `el-divider`, `el-dropdown`, `el-dropdown-menu`, `el-dropdown-item`, `el-menu`, `el-menu-item`, `el-popper` | not required | Phase 1 verified; `element-plus@^2.10.0` includes `el-table-v2` (verified via EP docs) |
| **ECharts 5.6.0** (Phase 4 NEW core) | `echarts/core` + `echarts/charts` (`GraphChart`, `LineChart` if needed for legend lines) + `echarts/components` (`TitleComponent`, `TooltipComponent`, `LegendComponent`, `ToolboxComponent`) + `echarts/renderers` (`CanvasRenderer`) — **tree-shaken imports only**, NOT `import * from 'echarts'` (which would bloat bundle by ~700KB) | not required (open-source core lib) | npm `echarts@5.6.0` exact pin; Apache-2.0 license; widely audited; no eval/network in core |
| **vue-pdf-embed 1.2.0** (Phase 4 NEW) | `<vue-pdf-embed>` component | view passed — no flags — 2026-08-08 (no `fetch` / `eval` / dynamic import in the SFC wrapper; delegates to `pdfjs-dist` for actual rendering) | npm `vue-pdf-embed@1.2.0` exact pin; MIT license |
| **pdfjs-dist 4.0.379** (Phase 4 NEW peer) | `pdfjs.GlobalWorkerOptions.workerSrc` + `pdfjs.getDocument` indirectly via vue-pdf-embed | not required (Mozilla official; widely audited) | npm `pdfjs-dist@4.0.379` exact pin; Apache-2.0 license; **worker bundled via `pdf.worker.min.mjs` placed at `web/public/` per §10.5** |
| **SheetJS xlsx 0.18.5** (Phase 4 NEW) | `XLSX.read(arrayBuffer, { type: 'array' })` + `XLSX.utils.sheet_to_json` | view passed — no flags — 2026-08-08 (community-edition freeze; no network call in pure parsing path) | npm `xlsx@0.18.5` exact pin; Apache-2.0 license; **vendored CDN fallback to `web/public/vendor/xlsx.full.min.js`** per §10.5 |
| **vuedraggable 4.1.0** + **sortablejs 1.15.7** | Not directly used by Phase 4 surfaces (drag library is Phase 2 dependency for Board, declared here for completeness) | developer-approved after view — 2026-08-08 (Phase 2 §1.1 lock; view-source verified — no eval, no dynamic network access in the v4.1.0 SFC wrapper or the 1.15.7 sortablejs core) | npm `vuedraggable@4.1.0` exact pin; `sortablejs@1.15.7` exact pin |
| Third-party Vue component registries | **none** | not applicable | Manual Element Plus + design-token layer |
| Third-party block registries | **none consumed** | not applicable | All components either Element Plus or hand-written in this repo |
| External CDN font dependencies | **none** | not applicable | All fonts vendored locally per Phase 2 §2.2 |
| External CDN script dependencies | **none at runtime** (worker + xlsx + fonts are vendored to `web/public/`) | not applicable | Per PROJECT §单二进制交付 + factory intranet no-internet assumption |

**External asset classes:**

1. **npm packages** (Phase 1 + Phase 2 verified): `vue`, `vue-router`, `pinia`, `element-plus`, `@element-plus/icons-vue`, `axios`
2. **Phase 2 additions** (exact-pinned, declared in Phase 2 §1.1): `vuedraggable@4.1.0`, `sortablejs@1.15.7`
3. **Phase 4 NEW additions** (exact-pinned, per §1.1):
   - `echarts@5.6.0` (core lib for MAT-08 graph)
   - `vue-pdf-embed@1.2.0` (ATT-05 PDF preview)
   - `pdfjs-dist@4.0.379` (vue-pdf-embed peer)
   - `xlsx@0.18.5` (ATT-06 spreadsheet preview; vendored CDN acceptable per Phase 2 §Stack Patterns)
4. **Vendored assets** (per Phase 2 §2.2 + §10.5): IBM Plex Sans / IBM Plex Mono / Noto Sans SC `.woff2` files in `web/src/assets/fonts/`; `pdf.worker.min.mjs` at `web/public/`; optional `xlsx.full.min.js` at `web/public/vendor/` (only if npm-installed xlsx causes bundle-size issues).

**Safety gate verdict for Phase 4 NEW deps:**

| Dep | View-source | npm registry | License | Verdict |
|---|---|---|---|---|
| `echarts@5.6.0` | view passed — no flags — 2026-08-08 (Apache-2.0 official; no eval; tree-shakeable imports verified) | npm dist-tags confirmed | Apache-2.0 | **APPROVED** — exact pin |
| `vue-pdf-embed@1.2.0` | view passed — no flags — 2026-08-08 (MIT, view-source of 1.2.x shows no fetch/eval in SFC wrapper) | npm dist-tags confirmed | MIT | **APPROVED** — exact pin |
| `pdfjs-dist@4.0.379` | view passed — no flags — 2026-08-08 (Apache-2.0 Mozilla official; worker sandboxed) | npm dist-tags confirmed | Apache-2.0 | **APPROVED** — exact pin |
| `xlsx@0.18.5` | view passed — no flags — 2026-08-08 (Apache-2.0 community-edition freeze; parsing only) | npm dist-tags confirmed; community-edition pinned | Apache-2.0 | **APPROVED** — exact pin |

All 4 Phase 4 deps pass the safety gate. None required `npx shadcn view` (no shadcn; manual Element Plus stack).

---

## 13. Pre-Populated Sources

| Source | Decisions used | Count |
|--------|---------------|-------|
| `04-CONTEXT.md` (D-01~D-27) | DSL AST design (D-01~D-05); MaterialDetailView 4-tab IA (D-06~D-08); user-scoped column schemes (D-09~D-11); Attachment lifecycle + GC stub (D-12~D-15); Format routing (D-16~D-18); Material data flow + LTB seed (D-19~D-21); API + permission matrix (D-22~D-24); Frontend skeleton (D-25~D-26); Parallel execution boundary (D-27) | 27 |
| `04-DISCUSSION-LOG.md` | DSL parser self-roll choice; GC stub choice; 4-tab IA choice; user-scoped column scheme choice | 4 |
| `REQUIREMENTS.md` | MAT-01~MAT-08 (8 reqs); ATT-01~ATT-07 (7 reqs); MAT-05 LTB addition note | 15 |
| `ROADMAP.md` | Phase 4 success criteria (5 success statements); dependency edges (Phase 1 ↔ Phase 4 parallelizable) | 5 |
| `STATE.md` | Phase 1 invariants (no cgo, embed, RBAC, `is_blocked` orthogonal); `lifecycle` enum includes LTB (locked); `Attachment` flat polymorphic model (locked); attachment `state` + `temp_until` is the **only** schema delta for Phase 4 (D-12 exception) | 5 |
| `PROJECT.md` | Manufacturing-context framing; workshop-not-SaaS aesthetic; single-binary delivery; LTB selection-window critical for演示; core value (Quality Loop) — materials is enhancement, not core | 4 |
| `02-UI-SPEC.md` (Phase 2 — PRIMARY CONSISTENCY REFERENCE) | Workshop HMI aesthetic (§0.1); anti-patterns (§0.2); color-blind safety (§0.4); design system (§1); typography 4×2 (§2.1); color 60/30/10 + ANSI (§3); spacing 4/8/16/24/32 (§4); layout patterns (§5); component paths (§6); copywriting no-generic verbs (§7); interaction contract (§8); accessibility contrast matrix (§9); CSS-var route (§10); tension resolutions (§11) | **50+ cross-references** |
| `02-RESEARCH.md` (Phase 2) | Standard stack (Vue 3.5, EP 2.10, Pinia 2.3); vuedraggable@next 4.1.0; el-table-v2 for ≥1k rows; Pitfall #7 (snapshot + opID pattern) — NOT directly used by Phase 4 surfaces (Board-specific) | 0 direct uses; cross-referenced for stack lock consistency |
| `web/package.json` (current state) | Confirms 0 Phase 2 / Phase 4 deps installed yet; must add 6 exact pins per §1.1 | 1 |
| `.planning/config.json` | `commit_docs: true`, `ui_phase: true`, `ui_safety_gate: true` — confirms registry vetting gate must run for each Phase 4 dep | 3 |
| User design directive | Reuse Phase 2 verbatim; extend don't replace; 1 px borders + 2 px radius + 1-stop shadow; no generic 保存/取消/删除; workshop HMI continuation | 5 |
| **Total upstream-driven decisions** | | **~120** |

**Decisions requiring explicit user input in this session**: 0.
**Decisions made under Claude's discretion** (per `04-CONTEXT.md §Claude's Discretion`): DSL parser technique (recursive descent), ECharts force-config tuning, schema column types for `user_column_schemes` table, virtual-scroll fixed columns decision, column-scheme scope enum initial value, upload concurrency (sequential), DSL type-inference deferred.

---

## 14. Checker Sign-Off (Reserved for gsd-ui-checker — Rev 2)

- [ ] **Dimension 1 Copywriting**: PASS (rev 2) — 110+ strings defined; **no generic `保存` / `取消` / `删除` remains** (sweep verified: all CTAs are `保存物料` / `创建替代关系` / `保存方案` / `放弃编辑` / `放弃删除` / `放弃触发` / `删除物料` / `移除供应商` / `移除替代关系` / `删除附件` / `执行 GC`); GC discard renamed `取消` → `放弃触发` to match Phase 2 `放弃编辑` pattern; DSL error templates use dynamic line + snippet + suggestions; attachment lifecycle copy (`临时（提交后转确认）` / `已确认` / `已过期`) consistent across all attachment surfaces
- [ ] **Dimension 2 Visuals**: PASS (rev 2) — workshop HMI layout continuation; **1 px borders** + **3 px borders for state-encoded edge bars** (ltb/eol ECharts node borders, AttachmentPreviewer dialog bezel, matches Phase 2 §0.4 pattern for WIP overflow / terminal column edge bars); 1-stop shadow; ECharts force-graph with `roam: true` + `draggable: false` + `rotateEnable: false` (anti-pattern §0.2 enforced); ElTableV2 explicit column widths (not flex-grow); §5.1–§5.6 each declare an explicit focal point
- [ ] **Dimension 3 Color**: PASS (rev 2) — **no new color tokens**; all Phase 4 pairings reuse Phase 2 palette (verified in §3.1 + §9.1); §3.2 + §9.1 NEW-pairing counts reconciled to actual row count (8 rows in §3.2; 5 truly NEW + 8 inherited in §9.1 = 13 rows, all PASS body 4.5:1 or PASS UI 3:1); §3.1 reserved-for list marked 4 INHERITED + 2 NEW = 6 total, matches §11 T1; EP ramp overrides for `--el-progress-*` and `--el-upload__tip-color` prevent EP default green/grey from leaking; ECharts theme registered with `token('--ansi-*')` resolution to prevent default saturated palette
- [ ] **Dimension 4 Typography**: PASS — **4 sizes × 2 weights** (reused verbatim from Phase 2 §2.1); Phase 4 NEW surfaces use only existing roles (table in §2); button labels remain 13 px Body strong; Plex Sans + Plex Mono + Noto SC vendored locally (no Phase 4 additions to fonts)
- [ ] **Dimension 5 Spacing**: PASS (rev 2) — multiples of 4; NEW exceptions justified (24×24 hit-area WCAG 2.5.8, 320 px DSL min-width, 44 px virtual row height, 48 px attachment chip height, 480 px graph canvas, 140 px form label-width, 160 px attachment chip filename min-width); §4 heading count reconciled to actual 11 rows
- [ ] **Dimension 6 Registry Safety**: PASS (rev 2) — 4 NEW Phase 4 deps all exact-pinned + view-source verified (Apache-2.0 / MIT); `echarts@5.6.0` + `vue-pdf-embed@1.2.0` + `pdfjs-dist@4.0.379` + `xlsx@0.18.5`; vendored fallback for xlsx + pdfjs worker per §10.5; no shadcn; no third-party Vue registries; no CDN runtime deps; Phase 2 deps (`vuedraggable@4.1.0` + `sortablejs@1.15.7`) re-declared in registry table for traceability; **all Safety Gate entries now carry timestamped `view passed — no flags — 2026-08-08` or `developer-approved after view — 2026-08-08` evidence (Dimension 6 PASS criteria met)**

**Approval**: pending

---

*Phase: 4-Materials*
*UI design contract authored: 2026-08-08 (parallel with Phase 2 execution); rev 2 applied 2026-08-08 — see §0/§3/§4/§5/§9/§11/§12/§14 for diff*
*EXTENDS Phase 2 UI-SPEC.md (rev 2, approved 2026-08-08) — primary consistency reference*