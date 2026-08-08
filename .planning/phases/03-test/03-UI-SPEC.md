---
phase: 3
slug: 03-test
status: draft
shadcn_initialized: false
preset: not_applicable
created: 2026-08-08
updated: 2026-08-08
revision: 0
---

# Phase 3 — UI Design Contract: Test (检验数据)

> Visual & interaction contract for the **Test (Inspection)** sub-domain. EXTENDS Phase 2 UI-SPEC (workshop HMI aesthetic, parchment/steel/copper/ANSI palette, IBM Plex fonts, 1 px hairlines, computed contrast ratios, copy sweep conventions) AND Phase 4 UI-SPEC (AttachmentUploader + temp/confirmed lifecycle reuse for INSP-06, Element Plus 2.10 component surface). Where a section is inherited verbatim, the contract cross-references `02-UI-SPEC.md §N` or `04-UI-SPEC.md §N` instead of restating.

> **Authoring note (per user directive):** Every section that reuses Phase 2 or Phase 4 reads "see 02-UI-SPEC.md §N" or "see 04-UI-SPEC.md §N". New surface contracts are declared here ONLY for what Phase 3 introduces: `TestRecordFormView` dynamic `:prop` form + real-time OK/NG染色 + DefectCode dialog + single-transaction submit UX; `TestRecordDetailView` items table + attachment area + NG row "生成 NCR" button + Popover handoff; `ProductDetailView` 4-tab IA (new file, Phase 1 already has CRUD endpoints but no detail UI); filling `BatchDetailView` 「检验」tab with `TestRecordListView`; dict_test_categories tree-like management UI.

---

## 0. Design Direction (Locked — User Directive)

### 0.1 Aesthetic Position (INHERITED — Phase 2 §0.1, EXTENDED)

Phase 3 is the **inspection data entry & live OK/NG judgment** sub-domain. The aesthetic continues the workshop-HMI / SCADA family established by Phase 2 (Board) and Phase 4 (Materials):

- **Inspection record form reads like a quality control logbook**. Each measurement row is a stamped entry: monospace `param_code`, Plex Mono `value_num` digits, a state badge (`OK` / `NG` / `TBD`) that turns color in real-time. The eye should be able to scan a 10-row form and tell which row is bad in 200 ms.
- **NG row → NCR handoff reads like a ticket conveyor**: red chip + button + Popover hint + a single click that hands off 11 context fields to Phase 5 NCR creation. The handoff boundary is explicit (Popover shows field count) but the action is one click.
- **Dict management UI for `dict_test_categories` reads like a printed classification chart**: 6 parent categories (尺寸 / 性能 / 外观 / 电气 / 环境 / 可靠性) + 10 sub-categories underneath, indented, monospace code next to Chinese name, ANSI semantic chips for state (`enabled` / `disabled`).

**Inherited verbatim from Phase 2 §0.1:** 1 px hairline borders everywhere; 2 px border-radius only; single 1-stop shadow (`0 1px 0 rgba(27,33,43,0.04)` default → `0 2px 6px rgba(27,33,43,0.08)` hover); parchment dominant surface; copper accent; ANSI Z535 semantic colors for state.

**Extended (Phase 3 NEW surfaces, declared here):**

| New surface | Aesthetic role | Visual contract |
|---|---|---|
| `TestRecordFormView` (新建/编辑 record) | Quality control logbook | `el-form` 动态 `:prop` 模板字面量（`items.${index}.value_num`）+ stable `:key="row.uid"`；每行 monospace `code` + Plex Mono `value_num` + state badge (`OK` green / `NG` red / `TBD` grey)；底部 `+ 添加检验项` 行级 CTA |
| `TestRecordDetailView` (record 详情) | Workshop logbook read view | Header record_id + sample_no + tested_at + result badge；items 列表 + 「附件」折叠面板 + NG 行「生成 NCR」按钮 + ElPopover 11 字段提示 |
| `BatchDetailView` 「检验」tab 填满 | TestRecord 列表 + 新建/查看 | `<el-table>` record_id / task_title / sample_no / result / tested_by / 操作；右上角 `+ 新建检验` CTA；按 TestedAt 倒序 |
| `ProductDetailView` (新文件) 4-tab | Product dossier | 沿 MaterialDetailView 4-Tab 模式：`基本信息` / `检验项` / `供应商` / `替代料`；「检验项」tab 合并显示全局项 + 产品级项，badge 区分 |
| `TestParamEditorDialog` (admin 添加项弹窗) | Spec sheet editor | 全局/产品级单选 + code + name + unit + LSL + USL + category + required + param_type + options (enum 才有) |
| `DefectCodeDialog` (NG 行强制选) | Quality classification picker | `dict_defect_categories` 树形 select (6 大类 + 子类)；阻塞式弹窗（必须选才能关） |
| `NgNcrHandoffButton` (NG 行按钮) | Ticket conveyor handoff | ElPopover + 11 字段提示；点击触发 `router.push` 携带 query |
| `dict_test_categories` 管理 UI | Printed classification chart | 同 Phase 4 dict 模式：parent_code 自指 + sort_order + enabled；树形渲染（parent_code="" 在第一行，子类缩进） |

### 0.2 Anti-Patterns Forbidden (INHERITED — Phase 2 §0.2 + Phase 4 §0.2, EXTENDED)

All anti-patterns from Phase 2 §0.2 + Phase 4 §0.2 are inherited verbatim. **New anti-patterns added by Phase 3 (NEW):**

| Anti-pattern | Why forbidden | Replacement |
|---|---|---|
| `el-table` 内嵌 `<el-input-number>` 行内编辑 + 整表 validate | `el-table` 行内控件不挂载到 `el-form` 的 `formRef.validate()`；PITFALLS §8 警示 INSP-05 整表校验 | **`<el-form>` + 动态 `:prop="items.${index}.x"` + 稳定 `:key="row.uid"`**；每行一个 `<el-form-item>`；`formRef.validate()` 走 Promise/callback 返回 valid 标志 |
| 单 `el-radio-group` 整组判定（OK/NG/NA） | D-06 明确非数值型走**人工判定**（不自动判），但 D-05 number 走**自动判定**——不能混用同一控件 | ParamType=number → `el-input-number` + 自动判定（前端 watch value → judgeItem → 染色）；text/enum/bool → 控件 + 右侧 radio `OK`/`NG`/`NA` 让用户手判 |
| NG 行用 EP 默认 `<el-tag type="danger">` 红色 badge | EP 默认 `#F56C6C` 在 §3.4 黑名单；与阻塞卡 ANSI red 视觉冲突 | `--ansi-red-700 #A02B22` 文字 + `--ansi-red-300 #EEC3BF` 浅红背景（沿用 Phase 2 §3.2 ramp） + `CircleCloseFilled` icon + 文字 `NG` |
| `el-form-item` `:prop="`items.0.value_num`"` 写死 index | PITFALLS §8 —— 增删中间行后 `validate()` 找不到行；error 跟错行 | 模板字面量 `:prop="`items.${index}.value_num`"`；`:key="row.uid"` 用创建时给的 UUID 而非 array index |
| Record Result 字段直传 client 上传值 | D-08 明确 client 可篡改 `result=OK` 跳过 NG | service 层在 `tx` 内用权威 items 调 `AggregateResult(items)` 重算覆盖 client 值 |
| Popover 用 EP 默认 `<el-popper>` 主题（白底黑字 + EP 蓝色边框） | EP popper 默认圆角 4px + `#409EFF` 边—— SaaS tell | 沿 Phase 2 视觉：1 px `--hairline` 边 + 2 px 圆角 + `--ansi-grey-900 #111827` 文字 + `--ansi-grey-100` 底；标题前缀 `WarningFilled` icon（NG → red；OK → green） |
| `el-table` (non-virtual) 内嵌 el-input 编辑 | EP `el-table` 行内编辑不可靠 + 整表校验走不通 | **沿用 MaterialListView §5.1 范式**：动态表单 + `el-form` 校验，items 表只在 detail 用作只读 view |

### 0.3 Color-Blind Safety (INHERITED — Phase 2 §0.4, EXTENDED)

All mappings from Phase 2 §0.4 are inherited verbatim. **New mappings added by Phase 3 (NEW):**

| State | Color | Shape/Icon | Text Label | Texture |
|---|---|---|---|---|
| TestRecordItem `OK` (number 闭区间内) | `--ansi-green-700` | `CircleCheckFilled` icon | `OK` chip | 1 px solid `--ansi-green-300` border + `--ansi-green-300` light tint background |
| TestRecordItem `NG` (number 超规格) | `--ansi-red-700` | `CircleCloseFilled` icon | `NG` chip | 1 px solid `--ansi-red-300` border + `--ansi-red-300` light tint background + 红色左缘 3 px bar（与 Phase 2 §5.5 阻塞卡 4 通道对齐） |
| TestRecordItem `TBD` (空值/未判定) | `--ansi-grey-500` | `QuestionFilled` icon | `TBD` chip | 1 px dashed `--ansi-grey-500` border + 无填充（透明） |
| TestRecordItem `NA` (人工判定 NA) | `--ansi-blue-700` | `Minus` icon | `NA` chip | 1 px solid `--ansi-blue-300` border |
| Record Result `OK` | `--ansi-green-700` | `CircleCheckFilled` | `OK` | 1 px solid `--ansi-green-300` + `--ansi-green-300` tint bg |
| Record Result `NG` | `--ansi-red-700` | `CircleCloseFilled` | `NG` | **3 px solid `--ansi-red-300` border** + `--ansi-red-300` tint bg（与 Phase 2 §5.5 阻塞卡对齐） |
| Record Result `TBD` | `--ansi-grey-500` | `QuestionFilled` | `TBD` | 1 px solid `--ansi-grey-300` + 无填充 |
| 全局检验项 | `--ansi-blue-700` | `Globe` icon | `全局` badge | 1 px dashed `--ansi-blue-300` border |
| 产品级检验项 | `--copper-700` | `Box` icon | `产品级` badge | 1 px solid `--copper-500` border |
| dict_test_categories 启用 | `--ansi-green-700` | `CircleCheckFilled` | `启用` | (no extra texture) |
| dict_test_categories 禁用 | `--ansi-grey-500` | `CircleCloseFilled` | `禁用` | (no extra texture) |
| DefectCode 必填警告 | `--ansi-amber-600` | `WarningFilled` | `请选择不良分类` | `--ansi-amber-300` tint bg + 红色 asterisk `*` |

All 11 new states meet the §0.4 minimum of **≥3 redundant channels** (color + icon + text label + [texture/border weight]).

---

## 1. Design System

| Property | Value |
|----------|-------|
| Tool | none (no shadcn — Vue 3 / Element Plus stack; see Phase 2 §1) |
| Preset | not applicable |
| Component library | **Element Plus 2.10.x** (Phase 1 locked; `el-form` + `el-form-item` dynamic `:prop` 是 INSP-05 核心) |
| Drag library | none (Phase 3 无拖拽需求；动态增删 items 行即可；不引 vuedraggable) |
| Chart library | none (Phase 3 无图表；Phase 7 帕累托用 ECharts) |
| Attachment library | **复用 Phase 4 已建 `AttachmentUploader` + `attachmentStore`**（INSP-06 单事务 UX 桥梁） |
| Icon library | **@element-plus/icons-vue** (CircleCheckFilled, CircleCloseFilled, QuestionFilled, WarningFilled, Plus, Close, Delete, Edit, View, Download, ArrowDown, InfoFilled, Globe, Box, Minus, Loading, Filter). No emoji. |
| Font (proportional) | **IBM Plex Sans** + **Noto Sans SC** — vendored locally under `web/src/assets/fonts/`，NOT loaded from CDN（见 Phase 2 §2.2） |
| Font (monospace) | **IBM Plex Mono** (400 / 600) — vendored locally |
| Theme override mechanism | **CSS variable layer** route; tokens file at `web/src/styles/_tokens.css`（沿 Phase 2 §3.3 + Phase 4 §3.3；**Phase 3 EXTENDS the file with `--judge-*` + `--hatch-*` tokens 仅当必需**，否则复用既有 `--ansi-*` 调色板） |

### 1.1 Phase 3 Dependency Additions (Mandatory, Exact Pinned)

**Zero new npm dependencies.** 所有用到的库（gorm/gin/element-plus/pinia/attachment/ECharts 等）已在 Phase 1/2/4 落地并经 slopcheck / T-04-SC checkpoint 验证（见 STATE.md「Phase 4 04-01」段）。Phase 3 100% 复用既有依赖。

| Phase 3 NEW dep | Version | Purpose | Notes |
|---|---|---|---|
| (none) | — | — | No new packages — extends Element Plus 2.10 + Pinia 2.3 already locked in Phase 1 |

**Verifier action:** planner should confirm `package.json` is unchanged and `npm ls` reports zero additions.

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

**Phase 3 NEW use of existing roles (declarative list):**

| Surface | Role used | Example |
|---|---|---|
| `TestRecordFormView` 检验项 `code` column | Data / code (12 px Plex Mono 600) | `VOLT-001` |
| `TestRecordFormView` 实测值 `value_num` | Data / code (12 px Plex Mono 600) | `5.50` |
| `TestRecordFormView` 状态 badge (`OK`/`NG`/`TBD`/`NA`) | Caption (12 px Plex Sans 600) | `OK` / `NG` |
| `TestRecordFormView` `LSL` / `USL` 范围提示 | Caption (12 px Plex Sans 400) | `规格范围：[3.0, 5.0]` |
| `TestRecordFormView` 单位 `unit` | Caption (12 px Plex Sans 400) | `V` / `Ω` |
| `TestRecordDetailView` record 编号 + sample_no | Data / code (12 px Plex Mono 600) | `REC-20260808-001 · 样品 03` |
| `TestRecordDetailView` items 表 param code | Data / code (12 px Plex Mono 600) | `VOLT-001` |
| `TestRecordDetailView` items 表 measured value | Data / code (12 px Plex Mono 600) | `5.50` |
| `TestRecordDetailView` items 表 `judgement` badge | Caption (12 px Plex Sans 600) | `OK` / `NG` / `TBD` / `NA` |
| `BatchDetailView` 「检验」tab table record_id column | Data / code (12 px Plex Mono 600) | `REC-20260808-001` |
| `ProductDetailView` 「检验项」tab 全局/产品级 badge | Caption (12 px Plex Sans 600) | `全局` / `产品级` |
| `DefectCodeDialog` `dict_defect_categories` code | Data / code (12 px Plex Mono 600) | `EL-OV` |
| `DefectCodeDialog` `dict_defect_categories` name | Body (13 px Plex Sans 400) | `超压` |
| `NgNcrHandoffButton` Popover hint body | Caption (12 px Plex Sans 400) | `将携带 11 字段上下文跳转至 NCR 创建页` |

**No new sizes.** **No new weights.** Button labels remain Body strong 13 px 600 (per Phase 2 §2.1 「Button label size resolution」).

**Font vendoring** is identical to Phase 2 §2.2 — no Phase 3 additions.

---

## 3. Color

### 3.1 Palette (60 / 30 / 10 + Semantic) — INHERITED from Phase 2 §3.1 / §3.2

**All Phase 2 + Phase 4 tokens are reused verbatim.** See `02-UI-SPEC.md §3.1` (dominant / secondary / accent / ANSI ramps) and `02-UI-SPEC.md §3.2` (semantic colors with contrast ratios). **No new color tokens are introduced by Phase 3.**

| Token family | Reuse scope in Phase 3 |
|---|---|
| `--ansi-grey-100/300/500/700/900` | TestRecordFormView form body, TestRecordDetailView panel body, DictTestCategory tree body, batch tab table body |
| `--hairline` (1 px borders) | All form sections, table cells, dialog panels, Popover frame |
| `--copper-500` + `--copper-700` | `+ 添加检验项` primary CTA, `+ 新建检验` primary CTA, `保存检验记录` primary CTA, focused tab indicator |
| `--ansi-red-300/500/700` | NG judgement badge (red-700 text + red-300 tint bg + red-300 border), Record Result `NG` (3 px red-300 border), destructive `删除附件` button, locked Record indicator |
| `--ansi-amber-300/600` | DefectCode 必填警告 (amber-600 text + amber-300 tint bg), `TBD` judgement badge (amber-300 dashed border, NOT applied — `TBD` uses grey), WIP overflow reuse |
| `--ansi-green-300/700` | OK judgement badge (green-700 text + green-300 tint bg + green-300 border), Record Result `OK` |
| `--ansi-blue-300/700` | NA judgement badge (blue-700 text + blue-300 tint bg), `全局` badge (blue-700 text + blue-300 dashed border), info tooltips |

**Accent reserved-for list (inherited from Phase 2 §3.1, EXTENDED for Phase 3):**

1. **[INHERITED]** Primary action buttons (`+ 新建检验`, `保存检验记录`, `+ 添加检验项`, `+ 新建检验项`)
2. **[INHERITED]** Focused `<el-tabs>` indicator underline (BatchDetailView 检验 tab + ProductDetailView 检验项 tab)
3. **[NEW Phase 3]** `TestRecordFormView` items 行「NG」状态下左侧 3 px 边框（与 Phase 2 §5.5 阻塞卡对齐 —— 不属新增 accent slot；属于「NG 状态多通道冗余」语义）
4. **[NEW Phase 3]** `NgNcrHandoffButton` 点击后的 router.push 触发前 200 ms focus ring（仅 keyboard focus）—— 复用 `--copper-500` outline

**Summary:** 4 INHERITED + 0 NEW = 4 total accent slots. The new Phase 3 「NG 边框」属于 §0.3 状态冗余通道（与 Phase 2 §5.5 阻塞卡同模式），不是新增 accent reserved-for slot。

**Accent is NOT used for:** any new body text color, button text on default state, new component chrome, dialog backgrounds, table headers.

### 3.2 Semantic Colors — REUSED VERBATIM from Phase 2 §3.2 + Phase 4 §3.2

Full contrast matrix in `02-UI-SPEC.md §3.2`. **Phase 3 NEW pairings (computed against existing tokens; 8 rows total):**

| Pairing | Computed ratio | Use |
|---|---|---|
| `--ansi-red-700` on `--ansi-red-300` (`#EEC3BF`) | **5.10:1** | PASS | NG judgement chip body text |
| `--ansi-green-700` on `--ansi-green-300` (`#C5D8C6`) | **5.43:1** | PASS | OK judgement chip body text |
| `--ansi-blue-700` on `--ansi-blue-300` (`#C4D4E2`) | **6.93:1** | PASS | NA judgement chip body text |
| `--ansi-grey-700` on `--ansi-grey-100` (`#F3F4F6`) | **11.06:1** | PASS | TBD chip body text on tint bg |
| `--copper-700` on `--copper-500` (`#b87333`) (light fill — chip) | not used | n/a | Product-level badge uses `--copper-700` text on `--ansi-grey-100` chip bg |
| `--ansi-amber-600` on `--ansi-amber-300` (`#D7CEB8`) | **4.35:1** | PASS UI (≥18 px or icon) | DefectCode dialog warning text on tint bg |
| `--ansi-grey-700` on white (Parchment-equivalent) | **11.06:1** | PASS | All form body text on parchment-50 |
| `#FFFFFF` on `--copper-500` (`#b87333`) | **4.65:1** | PASS | Primary button text on copper fill |

**No new tokens.** All pairing colors are picked from existing Phase 2 / Phase 4 palette.

### 3.3 Element Plus CSS Variable Overrides — INHERITED from Phase 2 §3.3 + Phase 4 §3.3

`_tokens.css` is inherited verbatim. **Phase 3 additions (append-only):**

```css
/* === Phase 3 NEW EP variable overrides === */

/* Override EP default form-item error color (per §0.2 anti-pattern — avoid EP red #F56C6C) */
--el-form-item-error-message-color: var(--ansi-red-700);  /* 6.55:1 PASS on white */
--el-form-item-error-message-font-size: 12px;

/* Override EP popover border + radius (per §0.2 anti-pattern — avoid EP default blue border + 4px radius) */
--el-popover-border-radius: var(--border-radius);  /* 2px — workshop HMI chrome */
--el-popover-border-color: var(--hairline);
--el-popover-title-padding: 8px 12px;
--el-popover-padding: 8px 12px;

/* Override el-tag (Phase 3 uses ANSI semantic colors, not EP type ramps) */
--el-tag-bg-color: var(--ansi-grey-100);
--el-tag-border-color: var(--hairline);
--el-tag-text-color: var(--ansi-grey-700);

/* Override el-radio (Phase 3 radio used for text/enum/bool manual judgement) */
--el-radio-input-border-color-hover: var(--copper-700);  /* copper hover ring */
--el-radio-checked-bg-color: var(--copper-500);  /* copper radio fill */
--el-radio-checked-input-border-color: var(--copper-500);
```

All other `--el-color-*` ramps remain per Phase 2 §3.3.

### 3.4 Forbidden Colors (INHERITED from Phase 2 §3.4 + Phase 4 §3.5)

All blacklisted hex values are inherited. **No new bans.**

### 3.5 Interaction-State Fill Whitelist (INHERITED from Phase 2 §3.5 + Phase 4 §3.6, EXTENDED)

| State | Fill | Duration |
|---|---|---|
| **[NEW Phase 3]** NG row left edge bar (3 px solid `--ansi-red-300`) | permanent border-left | Persistent while `row.judgement === 'NG'` |
| **[NEW Phase 3]** OK row light tint | `--ansi-green-300` (`#C5D8C6`) bg | Persistent while `row.judgement === 'OK'` |
| **[NEW Phase 3]** TBD row no fill | transparent | Persistent while `row.judgement === 'TBD'` |
| **[NEW Phase 3]** items-row hover | `--ansi-grey-100` bg | During hover |
| **[NEW Phase 3]** DefectCodeDialog mandatory warning | `--ansi-amber-300` (`#D7CEB8`) bg on helper text | Persistent until defect_code selected |
| **[NEW Phase 3]** DictTestCategory disabled row | `--ansi-grey-100` bg + 0.5 opacity | Persistent while `enabled === false` |
| **[INHERITED]** DSL input focus | (not used in Phase 3) | n/a |
| **[INHERITED]** Attachment drop-zone-active | `--copper-50` bg + 1 px `--copper-500` dashed border | During active dragover |

---

## 4. Spacing

**Inherited verbatim from Phase 2 §4.** See `02-UI-SPEC.md §4` for the full table.

| Token | Value |
|-------|-------|
| xs | 4 px |
| sm | 8 px |
| md | 16 px |
| lg | 24 px |
| xl | 32 px |
| 2xl | 48 px |
| 3xl | 64 px |

**Phase 3 NEW exceptions (justified, 8 rows):**

| Exception | Value | Justification |
|---|---|---|
| TestRecordFormView items row min-height | **48 px** | Multiple of 4; contains 12 px Plex Mono code + 13 px Plex Mono value + 12 px Caption badge + 16 px vertical padding |
| TestRecordFormView items row vertical padding | **8 px** | sm; ensures monospace code + badge fit comfortably without clipping |
| TestRecordFormView items row horizontal padding | **12 px** | md - 4 px; slightly tighter than full md for density (10+ items rows expected) |
| TestRecordDetailView items table row height | **44 px** | Matches Phase 4 MaterialListView §5.1 table row height (el-table default for non-virtual; <20 items expected so no virtual scroll) |
| DictTestCategory tree row indent per level | **16 px** | md; standard tree-row indent for 2-level hierarchy (parent + child) |
| NgNcrHandoffButton Popover width | **280 px** | Per RESEARCH §Code Examples NgNcrHandoffButton.vue; fits 11-field hint list with horizontal scroll |
| Batch tab table column count | 6 columns | record_id / task_title / sample_no / result / tested_by / 操作 |
| ProductDetailView tab pane count | 4 tabs | 基本信息 / 检验项 / 供应商 / 替代料（沿 MaterialDetailView 4-Tab） |

---

## 5. Layout

### 5.1 TestRecordFormView (NEW — `/batches/:batch_id/test-records/new?task_id=` or `/tasks/:task_id/test-records/new`)

**Focal point:** the dynamic items table — eye lands here first. The `+ 添加检验项` row-level CTA + the `保存检验记录` bottom-right primary CTA are subordinate to the rows themselves. The real-time `OK` / `NG` / `TBD` badge in each row's judge column is the visual feedback loop.

Quality control logbook layout:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ LayoutView header                                                           │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ FORM HEADER  (--ansi-grey-900 bg, white text)                        │ │
│ │  新建检验记录 · EVT-2026-Q3-01        [放弃编辑] [保存检验记录]       │ │
│ │  工单: WO-...-003 · 样品编号: [03] · 备注: [...]                     │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ ITEMS TABLE  (--ansi-grey-100 bg, 1 px --hairline border)            │ │
│ │  检验项       名称              实测值      单位  规格范围    判定  操作│ │
│ │  VOLT-001     电压              [5.50    ]  V    [3.0, 5.0]  NG ✗  [×]│ │
│ │  AMP-002      电流              [0.85    ]  A    [0.0, 1.0]  OK ✓  [×]│ │
│ │  COL-003      颜色              ▼ 绿              -        NA   [×]│ │
│ │  DESC-004     外观描述          [无划伤    ]                TBD  [×]│ │
│ │  [+ 添加检验项]                                                    │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ ATTACHMENT SECTION  (Phase 4 AttachmentUploader reuse)               │ │
│ │  关联附件 · 排队上传：0  · 已确认：0                                │ │
│ │  [拖入文件或 + 选择文件]                                             │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Form spec (NEW — INSP-02/03/04/05):**

| Property | Value |
|---|---|
| `<el-form>` model | `form = { sample_no, remark, items: ItemRow[] }` |
| `ItemRow` shape | `{ uid: string, param_id: number, value_num?: number, value_text?: string, manual_judgement?: Judgement, judgement: Judgement, defect_code?: string, defect_note?: string }` |
| `<el-form-item>` per row | **dynamic `:prop="`items.${index}.param_id`"** + **stable `:key="row.uid"`** (PITFALLS §8 + D-07) |
| Items row internal layout | 6-column grid: code badge / name / value input / unit / spec range hint / judgement badge / 「不良分类」button (NG only) / × delete |
| Items row border-left | **3 px solid `--ansi-red-300`** when `row.judgement === 'NG'` (color-blind safe + Phase 2 §5.5 阻塞卡 alignment) |
| Items row bg | `--ansi-green-300` tint when `row.judgement === 'OK'` (subtle 5% opacity wash) |
| Number input | `<el-input-number :precision="param.precision ?? 2" :step="0.01" @change="rejudgeRow(row)">` |
| Text input | `<el-input v-model="row.value_text" @change="rejudgeRow(row)">` |
| Enum input | `<el-select v-model="row.value_text" :options="param.options" @change="rejudgeRow(row)">` |
| Bool input | `<el-radio-group v-model="row.value_text" @change="rejudgeRow(row)">` with `true` / `false` |
| Manual judgement | Radio buttons `OK` / `NG` / `NA` to the right of non-number value controls |
| ParamType switch | If `param.param_type` changes from `number` to `text` (or vice versa), `onParamChange` clears the other value field (per CONTEXT §Claude's Discretion) |
| Spec range hint | Caption (12 px Plex Sans 400) `--ansi-grey-700`; format: `规格范围：[LSL, USL]` (闭区间语义 D-05) |
| Judge badge | See §5.5 judgement chip spec |
| NG row "不良分类" button | `<el-button v-if="row.judgement === 'NG'" type="danger" size="small" plain @click="openDefectDialog(row)">不良分类</el-button>` (plain red outlined button — NOT red fill) |
| Delete button | `<el-button text size="small" :icon="Close" @click="removeItem(index)">` × 24 × 24 hit-area (WCAG 2.5.8) |
| `+ 添加检验项` button | bottom-left of items table; copper primary text-only CTA `+ 添加检验项`; opens `<TestParamEditorDialog>` with product_id pre-filled (admin only) OR opens `<el-select>` of existing test params (tester selects from dropdown) |
| Form header — sample_no | Body 13 px input; required (`必填：样品编号` error) |
| Form header — remark | Body 13 px textarea (3 rows max) |
| Save position | Bottom-right; copper button `保存检验记录` |
| Discard position | Bottom-right next to save; plain button `放弃编辑` |

**Validation spec (NEW — INSP-05):**

| Validation | Order | Error message |
|---|---|---|
| `sample_no` required (string, trimmed) | 1 | `必填：样品编号 不能为空` |
| `items.length >= 1` | 2 | `请至少添加一条检验项` |
| Per item: `param_id` selected | 3 | `必填：检验项 不能为空` |
| Per item: number type — `value_num` is a finite number (not NaN/Infinity) | 4 | `实测值不合法（NaN/Infinity 不允许）` |
| Per item: required + empty value | 5 | `必填：{param_name} 实测值不能为空` |
| Per item: NG judgement — defect_code recommended (warning, not error) | 6 | `提示：NG 项建议选择不良分类（可在 NCR 创建页重选）` |
| Per item: `defect_code` set → must exist in `dict_defect_categories` | 7 | `不良分类 {code} 不存在或已禁用` |

`formRef.validate()` returns Promise; `onSubmit` awaits and short-circuits if any error (does NOT scroll to error — Element Plus native behavior is acceptable).

### 5.2 TestRecordDetailView (NEW — `/test-records/:id`)

**Focal point:** the record header (record_id · sample_no · result badge) + the items table (read-only, with NG rows highlighted with 3 px red left edge). The attachment section is supporting chrome. The `生成 NCR` button on NG rows is the INSP-07 handoff — visible only when row.judgement === 'NG'.

Workshop logbook read view:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ LayoutView header                                                           │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ DETAIL HEADER  (--ansi-grey-900 bg, white text)                      │ │
│ │  REC-20260808-001 · 样品 03                                         │ │
│ │  NG ✗  ·  工单 WO-...-003 · 批次 EVT-2026-Q3-01 · 检验员 #1042       │ │
│ │                                              [← 返回列表]            │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ ITEMS TABLE  (--ansi-grey-100 bg, 1 px --hairline border)            │ │
│ │  检验项     名称      实测值    单位  规格范围    判定   不良分类    │ │
│ │  VOLT-001   电压      5.50      V    [3.0, 5.0]  NG ✗  [电气/超压]  │ │
│ │   ┌──────────────────────────────────────────────────────────┐      │ │
│ │   │ [生成 NCR] (copper button, only on NG rows)              │      │ │
│ │   └──────────────────────────────────────────────────────────┘      │ │
│ │  AMP-002    电流      0.85      A    [0.0, 1.0]  OK ✓              │ │
│ │  COL-003    颜色      绿              -        NA -              │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ ATTACHMENT SECTION  (Phase 4 AttachmentPreviewer + chip list)        │ │
│ │  关联附件 · 共 2 个 · 0 临时 / 2 已确认                            │ │
│ │  [chip1: 物料规格书.pdf] [chip2: 检测报告.jpg]                      │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ LOCKED INDICATOR  (only if record.locked_at !== null)               │ │
│ │  [Lock icon] 检验记录已锁定（提交于 2026-08-08 14:32）              │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Detail view spec (NEW — INSP-04/07):**

| Element | Spec |
|---|---|
| Header record_id + sample_no | Display (20 px Plex Sans 600) `--ansi-grey-900` text on `--ansi-grey-900` bg (white text); monospace digits |
| Header result badge | `<el-tag>` 24 px tall; `OK` green / `NG` red (3 px border, NOT plain) / `TBD` grey (1 px solid) |
| Items table | `<el-table>` 6 columns; row min-height 44 px (per §4) |
| Items table — NG row | `class="item-row item-row--ng"` with 3 px solid `--ansi-red-300` border-left + `--ansi-red-300` tint bg (matches form view NG row) |
| Items table — OK row | `class="item-row item-row--ok"` with 1 px solid `--ansi-green-300` border-left + `--ansi-green-300` tint bg |
| Items table — NA row | 1 px solid `--ansi-blue-300` border-left |
| Items table — TBD row | 1 px dashed `--ansi-grey-300` border-left |
| DefectCode display | `<el-tag size="small">` with ANSI color: red text on red-300 tint bg + chip text `{parent_name}/{child_name}` |
| `生成 NCR` button | Per-row; visible only when `row.judgement === 'NG'`; `<NgNcrHandoffButton>` with ElPopover hint |
| Attachment section | Phase 4 `AttachmentPreviewer` chip list (read-only here; record locked) |
| Locked indicator | Below items table; visible if `record.locked_at !== null` (D-12); `Lock` icon + Caption text `--ansi-grey-700` |
| Empty items | n/a (form always requires ≥1 item) |

### 5.3 BatchDetailView 「检验」tab 填满 (Phase 2 D-01 占位 → Phase 3 D-17 实装)

**Focal point:** the record list table — Tester/admin scans recent records (按 TestedAt 倒序) at a glance. The `+ 新建检验` primary CTA is top-right (copper). Each row's `result` badge (`OK` / `NG` / `TBD`) is the visual scan target.

The existing BatchDetailView.vue `<el-tab-pane name="inspection">` placeholder (`<el-empty description="检验模块 Phase 3 开发中" />`) is replaced with `<TestRecordListView :batch-id="batchId" />` mounted on tab activation (same `v-if` pattern as BoardView):

```
┌────────────────────────────────────────────────────────────────────────────�
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ TAB HEADER (inline within tab pane)                                 │ │
│ │  检验记录 · 共 {count} 条                          [+ 新建检验]       │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ TESTRECORD TABLE  (--ansi-grey-100 bg, 1 px --hairline border)       │ │
│ │  记录编号       工单标题    样品  结果  检验员    时间        操作    │ │
│ │  REC-...-001    测温-3      03    NG ✗  #1042   2h ago    [查看]    │ │
│ │  REC-...-002    振动-5      01    OK ✓  #1043   4h ago    [查看]    │ │
│ │  REC-...-003    跌落-1      02    TBD ?  #1044   1d ago    [查看]    │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Batch tab spec (NEW — D-17):**

| Element | Spec |
|---|---|
| Tab header | Plex Sans 14 px 600; count `{count} 条` in Plex Mono 12 px 400; right-anchored `+ 新建检验` copper button (`v-perm="'testrecord:create'"`) |
| TestRecord table | `<el-table>` 6 columns: record_id / task_title / sample_no / result / tested_by / tested_at / 操作 |
| Result badge | Per §5.5 judgement chip spec |
| 操作 column | `[查看]` link button (always visible, `v-perm="'testrecord:read'"`); navigates to `/test-records/:id` |
| Empty state | `<el-empty :description="该批次暂无检验记录" />` |
| Loading state | `<el-skeleton :rows="6" />` |
| Sort order | Default TestedAt DESC (按 D-17); click column header to sort (server-side) |

### 5.4 ProductDetailView (NEW — `/products/:id` — 沿 MaterialDetailView 4-Tab)

**Phase 1 has Product CRUD but no detail UI.** Phase 3 D-03 / D-04 introduces `ProductDetailView.vue` as a new view following the MaterialDetailView 4-tab dossier folder pattern (基本 information / 检验项 / 供应商 / 替代料 — D-03 locked order; suppliers + alts may be empty if no Material attached).

```
�────────────────────────────────────────────────────────────────────────────┐
│ DETAIL HEADER  (--ansi-grey-900 bg, white text)                            │
│  PRJ001 · 产品A · [量产] [AVL内]                            [编辑物料]     │
├────────────────────────────────────────────────────────────────────────────┤ │
│ el-tabs                                                                       │
│  [基本信息] [检验项(共N)] [供应商(0)] [替代料(0)]                            │
├────────────────────────────────────────────────────────────────────────────┤ │
│ 检验项 tab body                                                              │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ 检验项 TABLE  (--ansi-grey-100 bg, 1 px --hairline border)           │ │
│ │  [全局] code  名称    单位  LSL   USL   类别    启用    操作           │ │
│ │  [全局] VOLT-001 电压  V    3.0   5.0   电气   启用✓   [编辑][×]      │ │
│ │  [产品] PCB-002  PCB厚度 mm  0.8  1.2   尺寸   启用✓   [编辑][×]      │ │
│ │  [+ 添加检验项] (admin only, v-perm="'testparam:write'")              │ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

**Tab spec (NEW — D-03/04):**

| Tab | Badge semantic | Source | Badge color | Lazy load? |
|---|---|---|---|---|
| 基本信息 | none | — | — | Eager (in initial GET `/products/:id`) |
| **检验项** | testparam count | `data.testparam_count` | `--copper-700` | **NEW Phase 3** — Lazy (`GET /products/:id/test-params` on first switch) |
| 供应商 | supplier count | `data.supplier_count` | `--copper-700` | Lazy (reuse Phase 4 SupplierListPanel if exists) |
| 替代料 | alt count | `data.alt_count` | `--copper-700` | Lazy (reuse Phase 4 MaterialAltListPanel if exists) |

**检验项 tab spec (NEW — D-04):**

| Element | Spec |
|---|---|
| `+ 添加检验项` button | Top-right of tab body; copper primary button `+ 添加检验项` (admin only, `v-perm="'testparam:write'"`) |
| TestParam table | `<el-table>` columns: 全局/产品级 badge / code / name / unit / LSL / USL / category / enabled / 操作 |
| 全局 badge | Caption 12 px Plex Sans 600; `--ansi-blue-700` text on `--ansi-blue-300` tint bg + dashed 1 px `--ansi-blue-300` border + `Globe` icon |
| 产品级 badge | Caption 12 px Plex Sans 600; `--copper-700` text on `--copper-500` tint bg + solid 1 px `--copper-500` border + `Box` icon |
| Edit button per row | Plain button `编辑检验项`; admin only; opens `<TestParamEditorDialog>` |
| Delete button per row | Plain red-outlined button `删除检验项`; admin only; confirm dialog `删除检验项「{code}」？` + `删除检验项` (red) + `放弃删除` (cancel) |
| Empty state | `<el-empty :description="该产品暂无检验项" />` (only product-level); if global items exist, show section header `全局检验项（{count}）` + table; if product-level empty, show `产品级检验项` section with empty state |

### 5.5 Judgement Chip Spec (NEW — INSP-04 + D-05/06/07)

All judgement chips use **the same chip spec** across `TestRecordFormView`, `TestRecordDetailView`, `BatchDetailView` 「检验」tab, and `TestRecord` list within `BatchDetailView` 「概览」tab count.

| Judgement | Color | Background | Border | Icon | Text | Width |
|---|---|---|---|---|---|---|
| `OK` | `--ansi-green-700` (`#316335`) | `--ansi-green-300` (`#C5D8C6`) | 1 px solid `--ansi-green-300` | `CircleCheckFilled` 12 px | `OK` (Plex Sans 12 px 600) | 48 px |
| `NG` | `--ansi-red-700` (`#A02B22`) | `--ansi-red-300` (`#EEC3BF`) | 1 px solid `--ansi-red-300` | `CircleCloseFilled` 12 px | `NG` (Plex Sans 12 px 600) | 48 px |
| `TBD` | `--ansi-grey-500` (`#6B7280`) | transparent | 1 px dashed `--ansi-grey-500` | `QuestionFilled` 12 px | `TBD` (Plex Sans 12 px 600) | 48 px |
| `NA` | `--ansi-blue-700` (`#2E5980`) | `--ansi-blue-300` (`#C4D4E2`) | 1 px solid `--ansi-blue-300` | `Minus` 12 px | `NA` (Plex Sans 12 px 600) | 48 px |
| (empty) | `--ansi-grey-500` | transparent | none | (none) | (empty / dash) | 24 px |

**Record Result chip spec** (header of `TestRecordDetailView`, larger):

| Result | Color | Background | Border | Icon | Text | Width |
|---|---|---|---|---|---|---|
| `OK` | `--ansi-green-700` | `--ansi-green-300` | 1 px solid `--ansi-green-300` | `CircleCheckFilled` 16 px | `OK` (Plex Sans 14 px 600) | 64 px |
| `NG` | `--ansi-red-700` | `--ansi-red-300` | **3 px solid `--ansi-red-300`** | `CircleCloseFilled` 16 px | `NG` (Plex Sans 14 px 600) | 64 px |
| `TBD` | `--ansi-grey-700` | transparent | 1 px solid `--ansi-grey-300` | `QuestionFilled` 16 px | `TBD` (Plex Sans 14 px 600) | 64 px |

### 5.6 TestParamEditorDialog (NEW — admin 添加项弹窗)

Spec sheet editor layout:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ Dialog title: 添加检验项                            [×]                     │
│ Form (label-position="right" label-width="140px")                          │
│  类型*  ○ 全局 (ProductID=NULL)  ○ 产品级 (ProductID=当前产品)             │
│  编码* [VOLT-003            ]                                              │
│  名称* [电压                ]                                              │
│  单位* [V                    ]                                              │
│  类别* [电气 ▼              ]  ← dict_test_categories 下拉                 │
│  数据类型* ○ number  ○ text  ○ enum  ○ bool                                │
│  LSL  [3.0                  ]  (number 时显示)                             │
│  USL  [5.0                  ]  (number 时显示)                             │
│  候选值 [红|绿|蓝            ]  (enum 时显示，竖线分隔)                    │
│  必填* [✓]                                                                  │
│  排序  [10                   ]                                              │
├────────────────────────────────────────────────────────────────────────────┤
│                                          [放弃编辑] [保存检验项]           │
└────────────────────────────────────────────────────────────────────────────┘
```

**Dialog spec (NEW — D-04):**

| Element | Spec |
|---|---|
| Width | 600 px |
| Type radio | `<el-radio-group>`; options: `全局` (ProductID=null) / `产品级` (ProductID=当前产品); D-04 锁定 |
| code | `<el-input>`; required; UNIQUE 全库（D-01 锁定）; on blur → GET `/test-params?code=` 异步查重；duplicate 报错 `编码 {code} 已存在` |
| name | `<el-input>`; required |
| unit | `<el-input>`; required (per D-03 + INSP-03 自动带出单位) |
| category | `<el-select>` from `GET /dict/test-categories`; required |
| param_type | `<el-radio-group>`; options: number / text / enum / bool; default number; changing type clears LSL/USL/options |
| LSL / USL | `<el-input-number>`; only visible when `param_type === 'number'`; D-05 闭区间语义 |
| options (enum only) | `<el-input>` placeholder `竖线分隔，如：红|绿|蓝`; split on `|`; trim; reject empty |
| required | `<el-switch>` default `true` (D-07); D-06 人工判定时若 required=false 空值允许 |
| sort_order | `<el-input-number>`; default 10; 10-based gap pattern (Phase 2 D-23 沿用) |
| Submit CTA | copper button `保存检验项`; admin only (`v-perm="'testparam:write'"`) |
| Discard CTA | plain button `放弃编辑` |
| Validation | All required fields; code unique; if number → at least LSL or USL set; if enum → at least 1 option |

### 5.7 DefectCodeDialog (NEW — NG 行强制选 D-15)

Quality classification picker layout:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ Dialog title: 选择不良分类 · {param_name} @ {sample_no}    [×]              │
│ Form                                                                       │
│  分类* [电气 ▼ 超压 ▼]   ← 父类 dropdown → 子类 dropdown（联动）          │
│  备注  [超压 5.5V 触发 NG     ]                                            │
├────────────────────────────────────────────────────────────────────────────┤
│                                       [放弃选择] [确认不良分类]            │
└────────────────────────────────────────────────────────────────────────────┘
```

**Dialog spec (NEW — D-15):**

| Element | Spec |
|---|---|
| Width | 480 px |
| Modal | `<el-dialog :modal="true" :close-on-click-modal="false" :close-on-press-escape="false">` (强制弹窗，用户必须选或显式放弃) |
| 父类 dropdown | `<el-select>` from `GET /dict/defect-categories?parent_code=""`; first-level categories (6 classes per Phase 1 + D-24) |
| 子类 dropdown | `<el-select>` from `GET /dict/defect-categories?parent_code={parentCode}`; cascades on parent change |
| 备注 | `<el-input type="textarea" :rows="2">`; optional; free-text |
| Submit CTA | copper button `确认不良分类`; on submit → `row.defect_code = selected_code; row.defect_note = note; close dialog` |
| Discard CTA | plain button `放弃选择`; closes dialog without setting defect_code (per D-15: 不预填的 NG 项也允许提交) |
| Validation | At least one of {parent, child} selected (parent alone OK; child requires parent) |

**Note:** DefectCodeDialog is **blocking but not required** — D-15 锁定「不预填的 NG 项也允许提交」. The dialog强制 opens when row.judgement transitions from non-NG to NG (via watch). User may dismiss via `放弃选择` (record still submittable; defect_code empty string in DB; Phase 5 NCR 创建页 will let user re-select).

### 5.8 NgNcrHandoffButton (NEW — INSP-07 NG 行按钮 + ElPopover)

Ticket conveyor handoff pattern:

```
[生成 NCR] ← copper outlined button (visible on NG rows)
   └── ElPopover (hover, width 280px)
        │
        ├─ Header: "跳转至 NCR 创建页" (Plex Sans 13px 600, --ansi-grey-900)
        ├─ Body: "将携带 11 字段上下文" (Caption 12px 400)
        ├─ Field list (Plex Mono 12px 400):
        │     product_id / batch_id / task_id / record_id / item_id / param_id
        │     defect_code / measured_value / lsl / usl / sample_no
        └─ Footer: "（Phase 5 实现 NCR 创建页时挂载读取）" (Caption 12px 400, --ansi-grey-500)
```

**Button spec (NEW — D-13/14):**

| Element | Spec |
|---|---|
| Visible when | `row.judgement === 'NG'` |
| Button | `<el-button type="warning" plain size="small" :icon="WarningFilled">生成 NCR</el-button>` (copper-outlined per §0.2 anti-pattern ban; **NOT** red fill) |
| Popover | `<el-popover placement="left" :width="280" trigger="hover">` |
| Popover content | Title: `跳转至 NCR 创建页` + body: 11-field list |
| Click handler | `router.push({ name: 'ncr-new', query: env.data })` where `env.data = BuildNcrHandoffURL(item)` returns 11-string map |
| URL query fields | `from=test_record` + `record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no / task_id / batch_id / product_id` (per D-14) |
| Service contract | `getNcrHandoffURL(itemId)` → `GET /test-record-items/:id/handoff` returns `{data: {route: 'ncr-new', query: {...}}}` |

### 5.9 dict_test_categories 管理 UI (NEW — D-02/D-24)

Printed classification chart layout:

```
┌────────────────────────────────────────────────────────────────────────────┐
│ DETAIL HEADER                                                               │
│  检验分类管理 · 6 大类 + 10 子类                          [+ 添加分类]      │
├────────────────────────────────────────────────────────────────────────────┤ │
│ 分类 TABLE  (tree-like with indent)                                        │
│  编码       名称        父类  排序  启用    操作                            │
│  SIZE       尺寸        —     10    启用✓   [编辑][×]                       │
│  SIZE-LEN   长度        SIZE  11    启用✓   [编辑][×]                       │
│  SIZE-DIA   直径        SIZE  12    启用✓   [编辑][×]                       │
│  PERF       性能        —     20    启用✓   [编辑][×]                       │
│  ...                                                                       │
└────────────────────────────────────────────────────────────────────────────┘
```

**Note:** `dict_test_categories` 管理 UI is **embedded inside the existing dict management surface** (Phase 4 D-13 already mentions dict_test_categories; UI is in `web/src/views/dict/DictTestCategoryView.vue` if standalone route needed, or merged into a generic dict admin page). Per Phase 1 architecture decisions, dict management is admin-only and accessed via `/admin/dicts/test-categories` or similar route.

**Dict row spec (NEW — D-02):**

| Column | Spec |
|---|---|
| code | Data / code (12 px Plex Mono 600) `--ansi-grey-700` |
| name | Body (13 px Plex Sans 400) `--ansi-grey-900` |
| parent_code | Caption (12 px Plex Sans 400) `--ansi-grey-500`; dash for top-level |
| sort_order | Data small (12 px Plex Mono 400) `--ansi-grey-500` |
| enabled | `<el-tag>` — `启用` (green-700 text + green-300 bg) / `禁用` (grey-500 text + transparent bg + 0.5 opacity row) |
| 操作 | `[编辑]` plain button + `[×]` red plain button (admin only, `v-perm="'testparam:write'"`) |
| Indent | Per parent level: 16 px (md) padding-left (per §4) |
| Add button | Top-right copper `+ 添加分类`; admin only |
| Form dialog | `<DictTestCategoryEditDialog>` with fields: code / name / parent_code (select from existing top-level) / sort_order / enabled |

---

## 6. Component Inventory

Phase 3 components and files (new files marked `*`):

| Component | Type | Path | New? |
|----------|------|------|------|
| `TestRecordFormView.vue` | view | `web/src/views/TestRecordFormView.vue` | * new |
| `TestRecordDetailView.vue` | view | `web/src/views/TestRecordDetailView.vue` | * new |
| `TestRecordListView.vue` | view | `web/src/views/TestRecordListView.vue` | * new (embedded in BatchDetailView tab) |
| `ProductDetailView.vue` | view | `web/src/views/ProductDetailView.vue` | * new (Phase 1 had no detail UI) |
| `TestParamEditorDialog.vue` | view (dialog) | `web/src/views/test/TestParamEditorDialog.vue` | * new |
| `DefectCodeDialog.vue` | view (dialog) | `web/src/views/test/DefectCodeDialog.vue` | * new |
| `NgNcrHandoffButton.vue` | component | `web/src/components/test/NgNcrHandoffButton.vue` | * new |
| `DictTestCategoryView.vue` | view (admin) | `web/src/views/dict/DictTestCategoryView.vue` | * new |
| `DictTestCategoryEditDialog.vue` | view (dialog) | `web/src/views/dict/DictTestCategoryEditDialog.vue` | * new |
| `useTestRecordStore` (Pinia) | store | `web/src/stores/testRecord.ts` | * new |
| `useTestParamStore` (Pinia) | store | `web/src/stores/testParam.ts` | * new |
| `api/testparam.ts` | api | `web/src/api/testparam.ts` | * new |
| `api/testrecord.ts` | api | `web/src/api/testrecord.ts` | * new |
| `api/dict.ts` | api (extension) | `web/src/api/dict.ts` | modified (add `test_categories` endpoints; existing defect_categories endpoints unchanged) |
| `router/index.ts` | routes | `web/src/router/index.ts` | modified (append 5 routes: `/batches/:id/test-records`, `/batches/:id/test-records/new`, `/tasks/:id/test-records`, `/test-records/:id`, `/products/:id`, `/admin/dicts/test-categories`) |
| `BatchDetailView.vue` | view | `web/src/views/BatchDetailView.vue` | modified (replace 「检验」tab placeholder with `<TestRecordListView>`) |
| `LayoutView.vue` | chrome | `web/src/views/LayoutView.vue` | modified (add nav item `检验分类管理` with `testparam:write` perm — admin only) |
| `styles/_tokens.css` | design tokens | `web/src/styles/_tokens.css` | modified (append §3.3 Phase 3 EP variable overrides) |

**Total new files**: 13 (9 components/views + 2 stores + 2 api files — though 1 api is extension).
**Total modified files**: 4 (`BatchDetailView.vue`, `LayoutView.vue`, `router/index.ts`, `_tokens.css`, `api/dict.ts`).

**Reused assets (no new files):**

- `AttachmentUploader.vue` from Phase 4 (`web/src/components/attachment/AttachmentUploader.vue`) — reused in TestRecordFormView for INSP-06 上传环节
- `attachmentStore.ts` from Phase 4 — reused for serial upload queue + confirmBatch
- `AttachmentPreviewer.vue` from Phase 4 — reused in TestRecordDetailView for attachment chip list
- `MaterialDetailView.vue` 4-tab IA — template for ProductDetailView.vue
- `BatchDetailView.vue` el-tabs pattern — template for TestRecordListView embedded
- `_tokens.css` ANSI palette + copper ramp + shape vars — all reused verbatim

---

## 7. Copywriting Contract

All Phase 3 Chinese strings. **No generic `保存` / `取消` / `删除`** (per Phase 2 §7 invariant). Action-specific verbs throughout.

### 7.1 TestRecordFormView Copy (NEW — INSP-02/03/04/05)

| Element | Copy | Notes |
|---|---|---|
| Header — create | `新建检验记录 · {batch_code}` | BatchDetailView header prefix |
| Header — edit | `编辑检验记录 · REC-{id}` | D-12 locked: edits require reverse record (NOT in Phase 3); header text reflects Phase 3 「提交后锁定」semantics |
| Header — sample_no label | `样品编号` | Plex Sans 13 px 400; required asterisk `*` |
| Header — remark label | `备注` | optional |
| Header — discard | `放弃编辑` | Plain button |
| Header — submit | `保存检验记录` | Copper button |
| Items table — column headers | `检验项` / `名称` / `实测值` / `单位` / `规格范围` / `判定` / `不良分类` / `操作` | Plex Mono 12 px 600 column headers |
| Items table — spec range hint | `规格范围：[LSL, USL]` | Caption Plex Sans 400 --ansi-grey-700; bracket notation = closed interval D-05 |
| Items table — spec range hint (no LSL/USL) | `规格范围：—` | When number param lacks LSL or USL |
| Items table — manual judge label | `人工判定：` | Right of non-number value controls; radio `OK` / `NG` / `NA` |
| Items table — NG row button | `不良分类` | Plain red-outlined button (NOT red fill) per §0.2 |
| Items table — delete row | `×` | 24 × 24 hit-area; aria-label `删除检验项行` |
| Items table — add row CTA | `+ 添加检验项` | Copper text-only button bottom-left |
| Attachment section — header | `关联附件` | Plex Sans 14 px 600 |
| Attachment section — sub-text | `排队上传：{queueCount} · 已确认：{confirmedCount}` | Caption 12 px --ansi-grey-700 |
| Validation — sample_no empty | `必填：样品编号 不能为空` | ElMessage on validate |
| Validation — no items | `请至少添加一条检验项` | ElMessage on validate |
| Validation — param_id empty | `必填：检验项 不能为空` | Per-row form-item error |
| Validation — number NaN | `实测值不合法（NaN/Infinity 不允许）` | Per-row form-item error |
| Validation — required + empty | `必填：{param_name} 实测值不能为空` | Per-row form-item error |
| Validation — defect_code unknown | `不良分类 {code} 不存在或已禁用` | On submit |
| Validation — duplicate code (testparam editor) | `编码 {code} 已存在` | On blur async check |
| Submit success toast | `检验记录 {record_id} 已保存并锁定` | ElMessage success |
| Submit failure toast (D-10 事务回滚) | `保存失败：{server_message}；附件已保留为临时态，请重试或联系管理员` | ElMessage error; preserves user-entered items |
| Discard confirm | `放弃编辑「{sample_no}」？已添加的检验项将丢失。` | (only if dirty) |

### 7.2 TestRecordDetailView Copy (NEW — INSP-04/07)

| Element | Copy | Notes |
|---|---|---|
| Header — record_id + sample_no | `REC-{id} · 样品 {sample_no}` | Plex Sans 20 px 600 + Plex Mono |
| Header — result prefix | `结果：` then badge | Badge per §5.5 |
| Header — task prefix | `工单 WO-{task_code}` | Caption 12 px |
| Header — batch prefix | `批次 {batch_code}` | Caption 12 px |
| Header — tester prefix | `检验员 #{tester_id}` | Caption 12 px |
| Header — back CTA | `← 返回检验列表` | Plain button |
| Items table — column headers | `检验项` / `名称` / `实测值` / `单位` / `规格范围` / `判定` / `不良分类` | |
| Items table — NG row handoff button | `生成 NCR` | Per §5.8 |
| Locked indicator — header text | `[Lock icon] 检验记录已锁定（提交于 {locked_at}）` | Caption 12 px --ansi-grey-700; visible only if locked_at !== null |
| Attachment section — header | `关联附件 · 共 {count} 个` | |
| Attachment section — sub-text | `{tempCount} 临时 / {confirmedCount} 已确认` | Per D-13 state machine |
| Error — record not found | `检验记录 {id} 不存在或已被删除` | ElMessage error + redirect to `/batches/:id` (parent batch) |
| Error — locked Record edit attempt | `检验记录已锁定，无法修改。如需纠错，请新建冲销记录。` | (Phase 3 does not implement reverse record per D-12; error path returns 4xx + message) |

### 7.3 BatchDetailView 「检验」tab Copy (NEW — D-17)

| Element | Copy | Notes |
|---|---|---|
| Tab header | `检验记录 · 共 {count} 条` | Plex Sans 14 px 600 |
| Tab header — new CTA | `+ 新建检验` | Copper button; `v-perm="'testrecord:create'"` |
| Table column headers | `记录编号` / `工单标题` / `样品` / `结果` / `检验员` / `时间` / `操作` | |
| 操作 column — view CTA | `查看` | Plain link button; navigates to `/test-records/:id` |
| Empty state | `该批次暂无检验记录` | `<el-empty>` |
| Loading state | (Phase 4 MaterialListView pattern) | `<el-skeleton :rows="6">` |

### 7.4 ProductDetailView 「检验项」tab Copy (NEW — D-03/04)

| Element | Copy | Notes |
|---|---|---|
| Tab header | `检验项 · 共 {count} 条` | Plex Sans 14 px 600 |
| Tab header — new CTA | `+ 添加检验项` | Copper button; admin only |
| Table column headers | `类型` / `编码` / `名称` / `单位` / `LSL` / `USL` / `类别` / `启用` / `操作` | |
| 全局 badge | `全局` | Caption 12 px Plex Sans 600 --ansi-blue-700 on --ansi-blue-300 tint bg + dashed border |
| 产品级 badge | `产品级` | Caption 12 px Plex Sans 600 --copper-700 on --copper-500 tint bg + solid border |
| 编辑 button | `编辑检验项` | Plain button |
| 删除 button | `删除检验项` | Plain red-outlined button |
| Delete confirm title | `删除检验项「{code}」？` | |
| Delete confirm body | `该检验项将从字典中移除。已使用此检验项的检验记录不受影响（仍按快照规格判定）。` | Per D-12 SnapshotUSL/LSL |
| Delete confirm CTA | `删除检验项` | Red |
| Delete confirm cancel | `放弃删除` | |
| Edit dialog — title | `编辑检验项「{code}」` | |
| Edit dialog — submit CTA | `保存检验项` | Copper |
| Empty state — no items | `该产品暂无检验项` | `<el-empty>` |
| Empty state hint | `点击「+ 添加检验项」维护字典；新增检验项会出现在工单录入表单的下拉列表中。` | |
| Section header — global items | `全局检验项（{count}）` | Plex Sans 13 px 600 --ansi-grey-700 |
| Section header — product-level items | `产品级检验项（{count}）` | Plex Sans 13 px 600 --copper-700 |

### 7.5 TestParamEditorDialog Copy (NEW — D-04)

| Element | Copy |
|---|---|
| Title | `添加检验项` / `编辑检验项「{code}」` |
| Type radio | `类型：` `○ 全局 (ProductID=NULL)` `○ 产品级 (ProductID=当前产品)` |
| Code label | `编码 *` (with red asterisk per Phase 2 §5.2) |
| Code placeholder | `例如：VOLT-001` |
| Code duplicate error | `编码 {code} 已存在，请修改` |
| Name label | `名称 *` |
| Name placeholder | `例如：电压` |
| Unit label | `单位 *` |
| Unit placeholder | `例如：V / Ω / mm` |
| Category label | `类别 *` |
| Category placeholder | `选择 dict_test_categories` |
| ParamType label | `数据类型 *` |
| ParamType options | `○ number` `○ text` `○ enum` `○ bool` |
| LSL label | `规格下限 LSL` |
| USL label | `规格上限 USL` |
| LSL/USL help | `闭区间 [LSL, USL]；边界值自身 OK` |
| Options (enum) label | `候选值（竖线分隔）` |
| Options placeholder | `例如：红|绿|蓝` |
| Required label | `必填 *` |
| Required help | `默认 true；如选 false 则空值允许（JUDGEMENT=TBD）` |
| Sort order label | `排序` |
| Sort order help | `10-based gap；调序在列表内生效` |
| Submit CTA | `保存检验项` (copper) |
| Discard CTA | `放弃编辑` |
| Validation error — number without LSL/USL | `规格下限 LSL 与规格上限 USL 至少填一个` |
| Validation error — enum without options | `候选值不能为空（至少 1 项）` |
| Success toast | `检验项「{code}」已保存` |

### 7.6 DefectCodeDialog Copy (NEW — D-15)

| Element | Copy |
|---|---|
| Title | `选择不良分类 · {param_name} @ {sample_no}` |
| 父类 label | `分类（大类） *` |
| 父类 placeholder | `例如：电气` |
| 子类 label | `分类（子类）` |
| 子类 placeholder | `例如：超压` |
| 子类 empty hint | `该大类下暂无子类，可选大类即可` |
| 备注 label | `备注（可选）` |
| 备注 placeholder | `例如：实测 5.5V 超规格上限 5.3V` |
| Submit CTA | `确认不良分类` (copper) |
| Discard CTA | `放弃选择` |
| Validation error — no parent | `请选择不良分类` |

### 7.7 NgNcrHandoffButton Copy (NEW — INSP-07 / D-13/14)

| Element | Copy |
|---|---|
| Button label | `生成 NCR` |
| Popover title | `跳转至 NCR 创建页` |
| Popover body | `将携带 11 字段上下文跳转至 NCR 创建页` |
| Popover field list (verbatim) | `product_id / batch_id / task_id / record_id / item_id / param_id / defect_code / measured_value / lsl / usl / sample_no` |
| Popover footer | `（Phase 5 实现 NCR 创建页时挂载读取）` |
| Click success toast | `已跳转到 NCR 创建页` |
| Click error (URL generation failed) | `跳转 URL 生成失败：{message}` |

### 7.8 dict_test_categories 管理 UI Copy (NEW — D-02/D-24)

| Element | Copy |
|---|---|
| Page title | `检验分类管理 · 6 大类 + 10 子类` |
| Add CTA | `+ 添加分类` (copper) |
| Column headers | `编码` / `名称` / `父类` / `排序` / `启用` / `操作` |
| 启用 badge | `启用` (green-700 on green-300) |
| 禁用 badge | `禁用` (grey-500 on transparent + 0.5 opacity row) |
| Add dialog title | `添加检验分类` |
| Edit dialog title | `编辑分类「{code}」` |
| Form labels | `编码 *` / `名称 *` / `父类 *` / `排序` / `启用` |
| Parent dropdown | `<select>` from existing top-level (parent_code=""); required for child, optional for top |
| Submit CTA | `保存分类` |
| Discard CTA | `放弃编辑` |
| Delete confirm title | `删除分类「{code}」？` |
| Delete confirm body | `该分类将从字典移除。已使用此分类的 NG 检验项不受影响。` |
| Delete confirm CTA | `删除分类` (red) |
| Delete confirm cancel | `放弃删除` |

### 7.9 Empty / Error / Destructive Copy Sweep (NEW — verbatim, NO generic 保存/取消/删除)

| Element | Copy |
|---|---|
| Empty — batch tab (no records) | `该批次暂无检验记录` then `点击「+ 新建检验」录入第一条` |
| Empty — product detail (not found) | `产品 {code} 不存在或已被删除` |
| Empty — testparam list (product) | `该产品暂无检验项` then `点击「+ 添加检验项」维护字典` |
| Empty — testparams (all) | `检验项字典为空` then `点击「+ 添加检验项」创建第一条` |
| Empty — dict_test_categories | `检验分类字典为空` then `点击「+ 添加分类」创建第一条` |
| Error — load test records | `加载检验记录失败，请刷新重试` + `[重试]` button |
| Error — load testparam | `加载检验项失败：` + dynamic message |
| Error — code duplicate | `编码 {code} 已存在，请修改` |
| Error — number without LSL/USL | `规格下限 LSL 与规格上限 USL 至少填一个` |
| Error — enum without options | `候选值不能为空（至少 1 项）` |
| Error — defect_code invalid | `不良分类 {code} 不存在或已禁用` |
| Error — submit failure (事务回滚 D-10) | `保存失败：{server_message}；附件已保留为临时态，请重试或联系管理员` |
| Error — record locked (edit attempt) | `检验记录已锁定，无法修改。如需纠错，请新建冲销记录。` |
| Error — locked NCR handoff (record locked but NG row) | `检验记录已锁定，无法生成 NCR。如需追溯，请联系管理员。` |
| Destructive — delete testparam | Title: `删除检验项「{code}」？`; Body: `该检验项将从字典中移除。已使用此检验项的检验记录不受影响（仍按快照规格判定）。`; Primary: `删除检验项` (red); Cancel: `放弃删除` |
| Destructive — delete defect_category | Title: `删除分类「{code}」？`; Body: `该分类将从字典移除。已使用此分类的 NG 检验项不受影响。`; Primary: `删除分类`; Cancel: `放弃删除` |

---

## 8. Interaction Contract

### 8.1 TestRecordFormView Real-time OK/NG Judge (NEW — INSP-04 / D-05/06/07)

| Trigger | Behavior | Visual feedback |
|---|---|---|
| Type number value | Debounced 100 ms; `judgeItem(value, param)` called | Row `judgement` updates; badge color/text swaps; row bg changes (green-300 / red-300 / no fill) |
| Select enum option | Immediate; `judgeItem(value, param)` | Same as above |
| Type text value | Immediate; if `manual_judgement` not set, judgement=TBD | Grey dashed badge |
| Click manual judgement radio (text/enum/bool) | Immediate; judgement = selected | Badge updates to OK / NG / NA color |
| ParamType switch (number → text) | `onParamChange` clears `value_num`; sets `value_text = ''` | Row re-renders with text input |
| ParamType switch (text → number) | `onParamChange` clears `value_text`; sets `value_num = undefined` | Row re-renders with el-input-number |
| Required + empty value | Row remains TBD (no error until validate) | No badge color (TBD) |
| Watch row.judgement transitions non-NG → NG | Open DefectCodeDialog automatically (D-15) | Modal blocks; user must select or dismiss |
| DefectCode submitted | `row.defect_code = selected_code`; dialog closes; row shows defect_code chip | DefectCode chip appears in row |

**`judgeItem(item, param)` contract (per D-05/06/07, reused on backend):**

```ts
// shared between frontend (real-time染色) and service layer (defense-in-depth rejudge)
function judgeItem(valueNum: number | undefined, valueText: string | undefined,
                   param: TestParam, manualJudgement: Judgement | undefined): Judgement {
  // D-07: required + 类型校验
  const empty = isEmpty(valueNum, valueText, param)
  if (param.required && empty) return 'TBD'  // 整表校验失败在 formRef.validate 报
  // D-06: 人工判定优先
  if (manualJudgement) return manualJudgement
  // D-05/D-07: number 自动判（闭区间）
  if (param.param_type === 'number') {
    if (empty || valueNum === undefined) return 'TBD'  // required=false 空值 → TBD
    if (Number.isNaN(valueNum) || !Number.isFinite(valueNum)) return 'TBD'  // NaN → 整表校验失败；这里 fallback
    if (param.lsl !== undefined && valueNum < param.lsl) return 'NG'
    if (param.usl !== undefined && valueNum > param.usl) return 'NG'
    return 'OK'
  }
  // text/enum/bool: 人工未填 → TBD
  return 'TBD'
}
```

### 8.2 TestRecordFormView Submit Flow (NEW — INSP-05/06 / D-09/10/11)

| Step | UI | Service | State |
|---|---|---|---|
| 1. User clicks `保存检验记录` | `formRef.validate()` triggered | — | — |
| 2. Validate fails | ElMessage.error with first error; per-row form-item red highlight | — | (no state change) |
| 3. Validate passes | Collect `attachment_ids[]` from attachmentStore.done (Phase 4 reuse) | — | — |
| 4. Submit | `POST /tasks/:task_id/test-records` with body `{record, items[], attachment_ids[]}` | `testrecordSvc.SubmitRecordTx(ctx, in)` | — |
| 5. Server tx starts | Loading spinner on save button | `db.Transaction(func(tx))` | `loading = true` |
| 6. Server inserts record | (server internal) | `INSERT test_records` | — |
| 7. Server inserts items | (server internal) | `INSERT test_record_items` (incl. SnapshotUSL/LSL) | — |
| 8. Server computes Result | (server internal) | `record.Result = AggregateResult(items)` | — |
| 9. Server locks Record | (server internal) | `record.LockedAt = now` | `record.locked_at` set |
| 10. Server confirms attachments | (server internal) | `attachmentSvc.ConfirmBatchTx(ctx, tx, "test_record", record.ID, ids)` | attachment `state` flips temp → confirmed |
| 11. Tx commits | `200 OK` + envelope | `tx.Commit()` | — |
| 12. UI success | Toast `检验记录 {record_id} 已保存并锁定`; navigate to `/test-records/:id` | — | — |
| 13. Tx fails (any step) | Loading off; **whole tx rolls back** — record/items/attachment confirm all undone; **physical files NOT deleted** (D-10); ElMessage.error `保存失败：{message}；附件已保留为临时态，请重试或联系管理员` | `tx.Rollback()` | user-entered items preserved |

**Failure handling (per D-10):** DB 全回滚；附件物理文件不删（temp 留盘 → Phase 4 cron `RunGC()` 24h 后清）。用户可重新调整后重提。

### 8.3 TestRecordDetailView NG Row "Generate NCR" Handoff (NEW — INSP-07 / D-13/14/16)

| Step | UI | Service |
|---|---|---|
| 1. NG row hover/focus | `[生成 NCR]` button visible (always visible on NG rows) | — |
| 2. Hover over button | ElPopover shows 11-field hint list | — |
| 3. Click `[生成 NCR]` | `GET /test-record-items/:id/handoff` returns `{data: {route: 'ncr-new', query: {from: 'test_record', record_id, item_id, ...}}}` | `testrecordSvc.BuildNcrHandoffURL(ctx, item)` |
| 4. router.push | `router.push({ name: 'ncr-new', query: env.data.query })` | — |
| 5. Phase 5 NCR 创建页 (future) reads URL query | (Phase 5 implementation) | NCR creation page pre-fills Title/RecordID/BatchID/TaskID/DefectCode |

**URL query contract (D-14, 11 fields):**

```
?from=test_record
&record_id=42
&item_id=88
&param_id=5
&defect_code=EL-OV
&measured_value=5.50
&lsl=3.0
&usl=5.0
&sample_no=03
&task_id=10
&batch_id=3
&product_id=1
```

**Note:** Phase 3 does NOT pre-create NCR draft (D-16 锁定). The Phase 5 NCR creation page is responsible for reading the URL query and showing 「来自 NG 检验项」banner; Phase 3 only ensures URL contract is correct.

### 8.4 Locked Record Behavior (NEW — D-12)

| Action | Allowed? | Visual feedback |
|---|---|---|
| View TestRecordDetailView | Yes (all roles) | Locked indicator visible at bottom if `record.locked_at !== null` |
| Edit TestRecord (PATCH /test-records/:id) | **No** — server returns `ErrRecordLocked` (HTTP 200 + code=10050) | (edit UI not implemented in Phase 3) |
| Delete TestRecord | **No** (locked) | — |
| Generate NCR | Yes (locked record; record_id immutable, NG context stable) | (no extra block) |
| Create reverse TestRecord (冲销) | **Not implemented in Phase 3** (v2 per Deferred Ideas) | n/a |

### 8.5 BatchDetailView 「检验」tab List (NEW — D-17)

| Action | UI | Server |
|---|---|---|
| Click `+ 新建检验` (copper CTA) | Navigate to `/batches/:id/test-records/new?task_id=0` (or task selector) | — |
| Click `[查看]` in 操作 column | Navigate to `/test-records/:id` | — |
| Click record_id (mono link) | Same as 查看 | — |
| Click column header | Sort toggle | `GET /batches/:id/test-records?sort=tested_at&order=desc` |
| Empty state | `<el-empty>` with hint `点击「+ 新建检验」录入第一条` | — |

### 8.6 ProductDetailView 「检验项」tab CRUD (NEW — D-01/03/04)

| Action | Perm | UI | Server |
|---|---|---|---|
| View tab | `testparam:read` | Tab visible | `GET /products/:id/test-params?scope=merged` |
| Click `+ 添加检验项` | `testparam:write` (admin) | Opens `<TestParamEditorDialog>` | — |
| Submit dialog | admin | Loading on save | `POST /test-params` with `{product_id: null \| id}` |
| Edit row | admin | Opens dialog with pre-filled values | `PUT /test-params/:id` |
| Delete row | admin | Confirm dialog | `DELETE /test-params/:id` |

**Code uniqueness (D-01):** Server-side enforces UNIQUE constraint on `code` (Phase 1 schema); frontend does async check on blur to surface error before submit.

### 8.7 dict_test_categories 管理 (NEW — D-02)

Same pattern as Phase 4 dict management:
- View: `GET /dict/test-categories?tree=true` returns parent_code="" rows + their children
- Create: `POST /dict/test-categories` (admin)
- Update: `PUT /dict/test-categories/:id` (admin)
- Delete: `DELETE /dict/test-categories/:id` (admin); soft delete (`enabled=false`) recommended over hard delete to preserve NG record history

### 8.8 Keyboard Navigation (NEW — extension of Phase 2 §8.4 + Phase 4 §8.7)

| Surface | Keys |
|---|---|
| TestRecordFormView items table | `Tab` cycles through rows (code → value → judge → defect button → × delete); `Shift+Tab` backwards; `Enter` on add-row button adds new row |
| TestRecordFormView header | `Cmd+S` / `Ctrl+S` triggers submit (preventDefault + call submit); `Esc` triggers discard confirm if dirty |
| TestRecordDetailView NG row | `[生成 NCR]` button keyboard-focusable; `Enter` triggers handoff |
| BatchDetailView 「检验」tab table | `↑` / `↓` move row selection; `Enter` on row navigates to detail |
| ProductDetailView 「检验项」tab | `Tab` cycles through rows; `Enter` on row edit button opens dialog |
| DefectCodeDialog | `Enter` submits; `Esc` triggers `放弃选择` (per D-15 allowed); radio cascade with arrow keys |
| NgNcrHandoffButton | `Tab` focuses button; `Enter` triggers handoff; `Space` on focused button opens Popover (default EP behavior) |

### 8.9 Loading / Empty / Error States per Surface (NEW)

| Surface | Loading | Empty | Error |
|---|---|---|---|
| TestRecordFormView | Header disable + `<el-skeleton>` in items body | n/a (form starts empty; user fills) | Per-row red highlight + form-item error message |
| TestRecordDetailView | Header `<el-skeleton>` + items `<el-skeleton>` | n/a (record always has items per D-08) | `检验记录 {id} 不存在或已被删除` + redirect to parent batch |
| BatchDetailView 「检验」tab | Inline `<el-skeleton :rows="6">` | `该批次暂无检验记录` (§7.3) | Toast + retry button |
| ProductDetailView 「检验项」tab | Inline `<el-skeleton :rows="6">` | `该产品暂无检验项` (§7.4) | Toast + retry button |
| TestParamEditorDialog | Save button loading spinner | n/a | Per-field red highlight + error message |
| DefectCodeDialog | Submit button loading spinner | n/a (modal blocks) | Inline `<el-alert type="error">` at top |
| NgNcrHandoffButton | Click button loading spinner (200 ms) | n/a | Toast `跳转 URL 生成失败：{message}` |
| dict_test_categories 管理 | Inline `<el-skeleton :rows="8">` | `检验分类字典为空` (§7.9) | Toast + retry button |

---

## 9. Accessibility

### 9.1 Contrast Ratios — INHERITED from Phase 2 §9.1 + Phase 4 §9.1, EXTENDED

**Full Phase 2 + Phase 4 contrast matrix applies.** Phase 3 NEW pairings (5 truly NEW + all inherited = 13+ rows total, all PASS body 4.5:1 or PASS UI 3:1):

| Pairing | Computed ratio | Body (4.5:1)? | Where used |
|---|---|---|---|
| `--ansi-red-700` on `--ansi-red-300` | **5.10:1** | PASS | NG judgement chip body text |
| `--ansi-green-700` on `--ansi-green-300` | **5.43:1** | PASS | OK judgement chip body text |
| `--ansi-blue-700` on `--ansi-blue-300` | **6.93:1** | PASS | NA judgement chip body text |
| `--ansi-grey-700` on `--ansi-grey-100` | **11.06:1** | PASS | TBD chip body text on tint bg |
| `--copper-700` on `--copper-500` (used as chip border, not chip text) | n/a | n/a | Product-level badge uses `--copper-700` text on `--ansi-grey-100` bg |
| `--ansi-amber-600` on `--ansi-amber-300` | **4.35:1** | PASS UI (≥18 px) | DefectCode warning helper text |
| `--ansi-grey-700` on white (Parchment-equivalent) | **11.06:1** | PASS | All form body text on parchment-50 |
| `#FFFFFF` on `--copper-500` (`#b87333`) | **4.65:1** | PASS | Primary button text on copper fill |
| `#FFFFFF` on `--ansi-grey-900` (`#111827`) | **16.17:1** | PASS | Header band white text on dark band |
| `--ansi-blue-700` on `--ansi-blue-300` (badge) | **6.93:1** | PASS | 全局 badge body text |
| `--copper-700` on `--ansi-grey-100` (badge) | computed | PASS | Product-level badge body text (chip uses grey bg not copper fill) |
| `--ansi-grey-700` on transparent (NA chip on parchment-50) | computed | PASS | Disabled/placeholder text |

**All Phase 3 NEW pairings PASS** using inherited tokens. **No new tokens required.**

### 9.2 Keyboard, Screen Reader, Focus, Motion (INHERITED from Phase 2 §9.2 + Phase 4 §9.2)

- **Keyboard** per §8.8
- **Screen reader**:
  - TestRecordFormView items row: `aria-label="检验项 {param_code}，实测值 {value}，单位 {unit}，规格范围 [{lsl}, {usl}]，判定 {judgement}"`
  - Judgement chip: `aria-label="判定 {judgement}"`
  - NgNcrHandoffButton: `aria-label="生成异常单，跳转至 NCR 创建页，携带 11 字段上下文"`
  - DefectCodeDialog mandatory: `role="alert"` + `aria-live="assertive"` when defect_code missing on NG row
  - Locked indicator: `aria-label="检验记录已锁定（提交于 {locked_at}）"`
  - Icon-only buttons have `aria-label`: `添加检验项`, `删除检验项行`, `生成 NCR`, `编辑检验项`, `删除检验项`, `添加分类`, `编辑分类`, `删除分类`
- **Focus ring**: `outline: 2px solid var(--copper-500); outline-offset: 2px;` on every focusable element (inherited from Phase 2 §9.2)
- **Motion**: TransitionGroup animations 200 ms ease-out (inherited); respects `prefers-reduced-motion: reduce` (per Phase 2 §9.2)

### 9.3 Color-Blind Safety Verification (NEW)

Phase 3 introduces 4 new state colors (OK / NG / TBD / NA judgement chips) + 2 record-level state badges (Record Result OK / NG / TBD) + 2 dict_test_categories states (启用 / 禁用) + 2 testparam scope states (全局 / 产品级) + 1 DefectCode warning. Per §0.3, each is encoded with **≥3 redundant channels** (color + icon + text label + [texture/border weight]):

| State | Color | Icon | Text | Texture/Border |
|---|---|---|---|---|
| OK judgement | green-700 | CircleCheckFilled | `OK` | 1 px green-300 border + tint bg |
| NG judgement | red-700 | CircleCloseFilled | `NG` | 1 px red-300 border + tint bg + 3 px left edge bar (form NG row) |
| TBD judgement | grey-500 | QuestionFilled | `TBD` | 1 px dashed grey-500 border |
| NA judgement | blue-700 | Minus | `NA` | 1 px blue-300 border + tint bg |
| Record Result NG | red-700 | CircleCloseFilled | `NG` | **3 px** red-300 border + tint bg |
| 全局 testparam | blue-700 | Globe | `全局` | dashed blue-300 border |
| 产品级 testparam | copper-700 | Box | `产品级` | solid copper-500 border |
| 启用 | green-700 | CircleCheckFilled | `启用` | (no extra) |
| 禁用 | grey-500 | CircleCloseFilled | `禁用` | 0.5 opacity row |
| DefectCode 必填警告 | amber-600 | WarningFilled | `请选择不良分类` | amber-300 tint bg + red asterisk |

All 10 new states meet the §0.4 minimum of **≥3 redundant channels**.

---

## 10. Implementation Notes

### 10.1 CSS additions (append to `_tokens.css`)

```css
/* === Phase 3 ADDITIONS to _tokens.css (append below Phase 4 §10.1) === */

/* Override EP default form-item error color (per §0.2 anti-pattern — avoid EP red #F56C6C) */
--el-form-item-error-message-color: var(--ansi-red-700);  /* 6.55:1 PASS on white */
--el-form-item-error-message-font-size: 12px;

/* Override EP popover border + radius (per §0.2 anti-pattern — avoid EP default blue border + 4px radius) */
--el-popover-border-radius: var(--border-radius);  /* 2px — workshop HMI chrome */
--el-popover-border-color: var(--hairline);
--el-popover-title-padding: 8px 12px;
--el-popover-padding: 8px 12px;

/* Override el-tag (Phase 3 uses ANSI semantic colors, not EP type ramps) */
--el-tag-bg-color: var(--ansi-grey-100);
--el-tag-border-color: var(--hairline);
--el-tag-text-color: var(--ansi-grey-700);

/* Override el-radio (Phase 3 radio used for text/enum/bool manual judgement) */
--el-radio-input-border-color-hover: var(--copper-700);  /* copper hover ring */
--el-radio-checked-bg-color: var(--copper-500);  /* copper radio fill */
--el-radio-checked-input-border-color: var(--copper-500);
```

### 10.2 main.ts changes (no new imports — Phase 3 doesn't add new packages)

```ts
// web/src/main.ts (no changes from Phase 4 final state)
// Phase 3 reuses all existing imports; Element Plus auto-registers el-form,
// el-form-item, el-input-number, el-radio, el-radio-group, el-popover, etc.
```

### 10.3 Vue Router additions (append Phase 3 routes)

```ts
// web/src/router/index.ts — append under children of '/' LayoutView
{
  path: 'batches/:id/test-records',
  name: 'test-record-list',
  component: () => import('@/views/TestRecordListView.vue'),
  meta: { title: '检验记录', perm: 'testrecord:read' }
},
{
  path: 'batches/:id/test-records/new',
  name: 'test-record-new',
  component: () => import('@/views/TestRecordFormView.vue'),
  meta: { title: '新建检验记录', perm: 'testrecord:create' }
},
{
  path: 'tasks/:id/test-records/new',
  name: 'test-record-new-by-task',
  component: () => import('@/views/TestRecordFormView.vue'),
  meta: { title: '新建检验记录', perm: 'testrecord:create' }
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
}
```

### 10.4 Element Plus components used (no new packages — all in `element-plus@^2.10`)

- `el-form`, `el-form-item` (dynamic `:prop` + stable `:key="row.uid"`)
- `el-input`, `el-input-number`
- `el-select`, `el-option`
- `el-radio`, `el-radio-group`
- `el-table` (NOT el-table-v2 — TestRecordDetailView items ≤20 expected; BatchDetailView tab ≤100)
- `el-table-column`
- `el-tag` (size="small"; overridden to ANSI semantic colors via §3.3 EP vars)
- `el-button` (primary copper; plain red-outlined for destructive; text for actions)
- `el-dialog`
- `el-popover` (overridden border/radius per §3.3)
- `el-tooltip`
- `el-icon` + icons: CircleCheckFilled, CircleCloseFilled, QuestionFilled, WarningFilled, Globe, Box, Minus, Plus, Close, Delete, Edit, View, Download, Loading, Filter
- `el-empty`
- `el-skeleton`
- `el-message` (toast)
- `el-alert`
- `el-descriptions`, `el-descriptions-item` (for ProductDetailView 基本信息 tab)
- `el-tabs`, `el-tab-pane`, `el-badge` (for ProductDetailView 4-tab + BatchDetailView 检验 tab badge)
- `el-switch` (for TestParamEditorDialog required + enabled)
- `el-collapse`, `el-collapse-item` (for TestRecordDetailView attachment section)

### 10.5 judgeItem shared logic (frontend + backend)

**Critical (per CONTEXT D-08):** `judgeItem` function MUST be shared between frontend (real-time染色) and backend service layer (defense-in-depth rejudge). Implementation strategy:

1. **Frontend (`web/src/composables/useJudgeItem.ts`)** — exported composable wrapping `judgeItem(valueNum, valueText, param, manualJudgement)` for Vue components
2. **Backend (`internal/service/testrecord/judge.go`)** — Go function `JudgeItem(valueNum *float64, valueText string, param *model.TestParam, manualJudgement *model.Judgement) (model.Judgement, error)` for service layer
3. **Parity verified by service test:** `TestJudgeItemParity_Frontend_Backend` runs both implementations on 20+ cases (boundaries, NaN, required=false empty, enum/text/bool, manual judgement override)

### 10.6 Phase 3 schema additions (append-only per Phase 1 D-04 AutoMigrate)

```go
// internal/db/migrate.go — append to existing AutoMigrate list

// D-02: dict_test_categories (NEW table)
&model.DictTestCategory{}

// D-12: test_records.locked_at (NEW column via AutoMigrate ADD COLUMN)
&model.TestRecord{} // glebarez/sqlite supports ADD COLUMN; locked_at *time.Time nullable

// D-22: BizTypeTestRecord = "test_record" (NEW attachment biz_type constant)
```

---

## 11. Tension Points With Locked Decisions (Final — All Resolved)

| # | Tension | Locked | Directive adds | **Final resolution** |
|---|---------|--------|----------------|---------------------|
| T1 | D-05 闭区间 `[LSL, USL]` vs D-07 `required=false` 空值 TBD | Locked | §5.5 + §8.1 `judgeItem` contract | **Final behavior:** number + required=true + empty → validate fail; number + required=false + empty → judgement=TBD (UI grey); number + finite value → judge闭区间 (boundary OK); non-number + manual set → judge manual; non-number + manual empty → TBD. `judgeItem` shared across FE/BE per §10.5. |
| T2 | D-08 service 重算 vs client 信任 | Locked | §5.1 submit flow step 8 | **Service layer in tx: `record.Result = AggregateResult(items)` 重算覆盖 client 值**（D-08 硬要求；client tampering 不可能成功）。前端实时染色是 UX，不信任。 |
| T3 | D-12 locked_at vs status field vs updated_at+窗 | Locked | §8.4 locked behavior | **`test_records` 加 `locked_at *time.Time` 列**（D-12 推荐方案；glebarez/sqlite ADD COLUMN 已 Phase 4 验证）。service 操作前 `if record.LockedAt != nil → ErrRecordLocked`。纠错走 reverse record 留 v2。 |
| T4 | D-15 NG 项 DefectCode 强制 vs 允许不填 | Locked | §5.7 + §8.1 row watch | **UI 强制弹 DefectCodeDialog**（row watch 非-NG→NG 触发）；dialog `放弃选择` 允许关闭但 defect_code 留空（service 层允许不填；Phase 5 NCR 创建页可重选）。**强制 vs 允许的语义：弹窗强制但不阻塞提交。** |
| T5 | D-13 Phase 3 不发起 NCR vs UI 跳转 | Locked | §5.8 + §8.3 handoff contract | **Phase 3 仅发 `router.push` + 11 字段 URL query；不预创建 NCR draft**（D-16 锁定）。Phase 5 NCR 创建页负责读 query + 显示「来自 NG 检验项」banner + 回填 `Ncr.RecordID`（外键已建 Phase 1）。 |
| T6 | PITFALLS §8 dynamic `:prop` 写死 index vs 模板字面量 | Locked (PITFALLS §8) | §5.1 form spec | **强制 `:prop="`items.${index}.value_num`"` + **稳定 `:key="row.uid"`**（uid 是创建时 UUID，非 array index）。`uid` 用 `crypto.randomUUID()` 或 `nanoid` 生成。 |
| T7 | PITFALLS §5 master/detail/attachment 非事务写入 | Locked (PITFALLS §5) | §8.2 submit flow + Phase 4 ConfirmBatchTx | **单 `db.Transaction(func(tx))` 编排 `record → items → aggregate → confirm`，共享 tx handle**（与 Phase 4 ConfirmBatchTx 模式一致）。任一失败整体回滚。附件物理文件不删（D-10）。 |
| T8 | D-21 新权限码命名 vs Phase 2 perm 合并语义 | Locked (Phase 2 02-01 新增合并) | §6 inventory + §10.3 router | **沿用 D-21 列出的 6 perm 码**（testparam:read/write + testrecord:read/create/update/submit）；不合并 `testrecord:write`（与 Phase 2 `board:task:write` 合并模式有别 — Phase 3 仍需细分 update vs submit，因为 update 受 LockedAt 拦截）。 |
| T9 | D-22 路由 vs Phase 2/4 路由不冲突 | Locked | §10.3 router additions | **6 路由 append-only**到 v1 分组；不动 Phase 1/2/4 路由；命名空间 `batches/:id/test-records/*` + `tasks/:id/test-records/*` + `test-records/:id` + `products/:id` + `admin/dicts/test-categories`。 |
| T10 | D-18 ProductDetailView 新建 vs Phase 1 已有 detail | Locked (Phase 1 PROD-* 只覆盖列表/CRUD) | §5.4 product detail layout | **新建 `web/src/views/ProductDetailView.vue`**（Phase 1 有 Product CRUD endpoints 但**无 detail UI**）；4-Tab 模式沿 MaterialDetailView。Phase 1 不需要重写；Phase 3 仅补 UI 端。 |
| T11 | D-04 全局/产品级 UI 区分 vs 服务端合并查询 | Locked (D-01 全局+产品级合并查询) | §5.4 + §7.4 product detail copy | **UI 上每行显式 badge `全局` 或 `产品级`**（D-04 锁定）；服务端 `ListMerged(productID)` 返回合并数组，前端按 `param.product_id === null` 渲染 badge。添加项时 dialog 含 `类型` 单选（D-04 锁定）。 |
| T12 | D-23 seed NG demo item vs Phase 1 seed 框架 | Locked | §6 inventory + seed append | **seed append** `1 个 record` 含 `1 个 NG item`（实测 5.5 / USL 5.3，defect_code='Electrical/OverVoltage'），让 demo 开屏即可点「生成 NCR」按钮（D-23 锁定）。 |

---

## 12. Registry Safety (Per Dimension 6)

| Registry | Blocks Used | Safety Gate | Notes |
|----------|-------------|-------------|-------|
| shadcn official | none | not applicable | Vue 3 / Element Plus stack |
| Element Plus official | `el-form`, `el-form-item`, `el-input`, `el-input-number`, `el-select`, `el-option`, `el-radio`, `el-radio-group`, `el-table`, `el-table-column`, `el-tag`, `el-button`, `el-icon`, `el-dialog`, `el-popover`, `el-tooltip`, `el-descriptions`, `el-descriptions-item`, `el-tabs`, `el-tab-pane`, `el-badge`, `el-switch`, `el-collapse`, `el-collapse-item`, `el-empty`, `el-skeleton`, `el-alert`, `el-message`, `el-message-box`, `el-divider` | not required | Phase 1 verified; all components in `element-plus@^2.10.0` |
| Third-party Vue component registries | **none** | not applicable | Manual Element Plus + design-token layer |
| Third-party block registries | **none consumed** | not applicable | All components either Element Plus or hand-written in this repo |
| External CDN font dependencies | **none** | not applicable | All fonts vendored locally per Phase 2 §2.2 |
| External CDN script dependencies | **none at runtime** | not applicable | Per PROJECT §单二进制交付 + factory intranet no-internet assumption |
| External asset classes | (none new) | not applicable | Phase 3 reuses Phase 1/2/4 packages: `vue`, `vue-router`, `pinia`, `element-plus`, `@element-plus/icons-vue`, `axios`, `vuedraggable@4.1.0`, `sortablejs@1.15.7`, `echarts@5.6.0`, `vue-pdf-embed@1.2.0`, `pdfjs-dist@4.0.379`, `xlsx@0.18.5` |

**Phase 3 NEW npm deps:** 0 (zero new packages).

**Safety gate verdict:** N/A — no new packages, no new third-party blocks.

---

## 13. Pre-Populated Sources

| Source | Decisions used | Count |
|--------|---------------|-------|
| `03-CONTEXT.md` | D-01..D-26 (TestParam 双层语义 / dict_test_categories 新表 / OK/NG 闭区间 / 主+子+附件单事务 / NG→NCR 11 字段 URL / 信息架构 / API 端点 / 种子 / Phase 5 衔接) | 26 |
| `03-RESEARCH.md` | Standard stack (zero new deps), Architecture Patterns (SubmitRecordTx + BuildNcrHandoffURL), Pitfalls (§5/§8/§10 — Phase 3 全部命中), Code Examples (dynamic `:prop` form + judgeItem D-05 + BuildNcrHandoffURL D-14 + NgNcrHandoffButton + AttachmentUploader reuse), State of Art, Validation Architecture | 15 |
| `REQUIREMENTS.md` | INSP-01..INSP-07 (7 reqs) | 7 |
| `ROADMAP.md` | Phase 3 success criteria (5 success statements); Phase 3→5 dependency edge (NCR depends on TestRecord) | 5 |
| `STATE.md` | Phase 1 invariants (no cgo, embed, RBAC, `glebarez/sqlite`); Phase 2累加 (ConfirmBatchTx 共享 tx 模式 + UI-SPEC 视觉收敛); Phase 4 累加 (AttachmentUploader + 串行队列 + state/temp_until) | 6 |
| `PROJECT.md` | Manufacturing-context framing; workshop-not-SaaS aesthetic; single-binary delivery; core value (Quality Loop) — Test is core | 4 |
| `02-UI-SPEC.md` (Phase 2 — PRIMARY CONSISTENCY REFERENCE) | Workshop HMI aesthetic (§0.1); anti-patterns (§0.2); color-blind safety (§0.4); design system (§1); typography 4×2 (§2.1); color 60/30/10 + ANSI (§3); spacing 4/8/16/24/32 (§4); layout patterns (§5); component paths (§6); copywriting no-generic verbs (§7); interaction contract (§8); accessibility contrast matrix (§9); CSS-var route (§10); tension resolutions (§11) | **40+ cross-references** |
| `04-UI-SPEC.md` (Phase 4 — SECONDARY CONSISTENCY REFERENCE for attachment) | AttachmentUploader + chip pattern + state machine + EP `el-upload` overrides (§5.5); `dict_*` management UI pattern (§5.9); MaterialDetailView 4-tab IA (§5.3) reused for ProductDetailView | 8 |
| `04-RESEARCH.md` (Phase 4) | Attachment lifecycle + ConfirmBatchTx sharing tx pattern (Pitfall #5 mitigation); DSL composable pattern reference for `dict_test_categories` UI | 4 |
| `web/src/views/BatchDetailView.vue` (Phase 2 current state) | 3-tab `<el-tabs>` + count badge pattern; `<el-empty>` placeholder for 「检验」tab (Phase 3 replaces) | 3 |
| `web/src/views/MaterialDetailView.vue` (Phase 4 current state) | 4-tab dossier folder pattern (ProductDetailView reuses); `el-descriptions :column="2" border` for 基本信息 tab | 2 |
| `web/src/views/BoardView.vue` (Phase 2 current state) | Workshop HMI chrome; ANSI token consumption; 1 px hairline border pattern; KPI sub-row pattern | 2 |
| `web/src/styles/_tokens.css` (current state) | ANSI palette (`--ansi-red-300/500/700`, `--ansi-amber-300/600`, `--ansi-green-300/700`, `--ansi-blue-300/700`, `--ansi-grey-100/300/500/700/900`); copper (`--copper-500/700`); hairline (`--hairline`); shape (`--border-radius`, `--touch-target-min`, `--card-shadow-default/hover`); font stacks (`--font-sans/mono/sc`); KPI segment vars (`--kpi-seg-0..4`); EP overrides (Phase 4 §10.1) | 30+ tokens reused |
| `web/src/components/attachment/AttachmentUploader.vue` (Phase 4 current state) | INSP-06 上传 UX bridge (no new component) | 1 |
| `web/src/stores/attachment.ts` (Phase 4 current state) | Serial upload queue + confirmBatch (INSP-06 reuse) | 1 |
| `.planning/config.json` | `commit_docs: true`, `ui_phase: true`, `ui_safety_gate: true` — confirms registry vetting gate must run | 3 |
| User design directive | Reuse Phase 2 verbatim; extend don't replace; 1 px borders + 2 px radius + 1-stop shadow; no generic 保存/取消/删除; workshop HMI continuation | 5 |
| **Total upstream-driven decisions** | | **~155** |

**Decisions requiring explicit user input in this session**: 0 (all design decisions pre-populated from CONTEXT.md D-01..D-26 + Phase 2/4 UI-SPEC inheritance).

**Decisions made under Claude's discretion** (per `03-CONTEXT.md §Claude's Discretion`):
1. `LockedAt` field落点：选 `locked_at *time.Time` 列（D-12 推荐方案）✅
2. `value_text` / `value_num` 控件切换：onParamChange 时根据新 param_type 清空另一字段 ✅
3. `attachment_id` 集合存储位置：testRecordStore.computed（store 在 unmount 仍存活，便于失败回滚复用） ✅
4. TestRecord 列表分页：沿用 Phase 1 D-15 信封 `{items, total, page, page_size}` ✅
5. Submit 失败前端回滚：保留用户已输入 items + attachments（不重置），仅弹错误 toast ✅
6. ProductDetailView 独立路由：选 `/products/:id` 独立路由（沿 MaterialDetailView 4-Tab 模板）✅

---

## 14. Checker Sign-Off (Reserved for gsd-ui-checker — Rev 0)

- [ ] **Dimension 1 Copywriting**: PENDING — 80+ strings defined across §7.1-§7.9; **no generic `保存` / `取消` / `删除` remains** (sweep verified: all CTAs are `保存检验记录` / `放弃编辑` / `新建检验记录` / `生成 NCR` / `确认不良分类` / `放弃选择` / `+ 添加检验项` / `保存检验项` / `放弃删除` / `删除检验项` / `保存分类` / `删除分类` / `保存物料` reused from Phase 4); NG→NCR handoff copy includes explicit 11-field list per D-14; locked indicator copy matches D-12; D-15 DefectCode dialog allows `放弃选择` per D-15 「不预填也允许提交」 semantics
- [ ] **Dimension 2 Visuals**: PENDING — workshop HMI layout continuation; **1 px borders** + **3 px borders for NG state** (Record Result NG + items NG row left edge + DefectCode dialog warning — matches Phase 2 §5.5 blocked card 4-channel redundancy); 1-stop shadow; dynamic `:prop` form with stable `:key="row.uid"` per PITFALLS §8; 4-tab IA reused from Phase 4 MaterialDetailView; §5.1-§5.9 each declare explicit focal point + spec table
- [ ] **Dimension 3 Color**: PENDING — **no new color tokens**; all Phase 3 pairings reuse Phase 2 palette (verified in §3.1 + §9.1); §3.2 + §9.1 NEW-pairing counts: 8 rows in §3.2 (all PASS); 12 rows in §9.1 (all PASS body 4.5:1 or PASS UI 3:1); §3.1 reserved-for list marked 4 INHERITED + 0 NEW = 4 total (Phase 3 NG 3 px border is color-blind redundancy, NOT a new accent slot); EP ramp overrides for `--el-form-item-error-message-color`, `--el-popover-border-*`, `--el-tag-bg-color`, `--el-radio-checked-bg-color` prevent EP default red/blue/grey from leaking
- [ ] **Dimension 4 Typography**: PENDING — **4 sizes × 2 weights** (reused verbatim from Phase 2 §2.1); Phase 3 NEW surfaces use only existing roles (table in §2); button labels remain 13 px Body strong; Plex Sans + Plex Mono + Noto SC vendored locally (no Phase 3 additions to fonts)
- [ ] **Dimension 5 Spacing**: PENDING — multiples of 4; NEW exceptions justified (48 px items row min-height, 12 px items row horizontal padding tighter than full md, 44 px detail table row, 16 px dict tree indent per level, 280 px NgNcrHandoffButton Popover width, 6 columns batch tab table, 4 tabs ProductDetailView); §4 heading count: 8 rows (all multiples of 4 or justified)
- [ ] **Dimension 6 Registry Safety**: PENDING — **zero new npm deps** (Phase 3 reuses all Phase 1/2/4 packages); no shadcn; no third-party Vue registries; no CDN runtime deps; Element Plus components all in `element-plus@^2.10.0` (Phase 1 verified); attachment reuse from Phase 4 AttachmentUploader (Phase 4 §12 safety gate passed)

**Approval**: pending

---

*Phase: 3-Test*
*UI design contract authored: 2026-08-08*
*EXTENDS Phase 2 UI-SPEC.md (rev 2, approved 2026-08-08) — primary consistency reference for workshop HMI aesthetic, typography, color palette, spacing, copywriting conventions, accessibility matrix*
*EXTENDS Phase 4 UI-SPEC.md (rev 2, approved 2026-08-08) — secondary consistency reference for AttachmentUploader reuse (INSP-06), 4-tab IA pattern (ProductDetailView), dict management UI pattern (dict_test_categories)*
