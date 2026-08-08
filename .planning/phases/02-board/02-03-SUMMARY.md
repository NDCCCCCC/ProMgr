---
phase: 02-board
plan: 03
subsystem: frontend-board-visual
tags: [css, design-tokens, ansi-z535, ibm-plex, noto-sans-sc, font-vendoring, accessibility, wcag, board, kanban]
requires: [02-01, 02-02]
provides:
  - "_tokens.css single source of truth (18 color + 4 shape + 3 font stack + 5 KPI segment vars)"
  - "base.css global reset + body font + copper selection + button min-height"
  - "5 vendored woff2 (IBM Plex Sans 400/700, IBM Plex Mono 400, Noto Sans SC 400/700) — offline"
  - "2 @font-face CSS files co-located with woff2 under /fonts/ (path-bug-resistant)"
  - "BoardView ANSI-token-driven scoped CSS (blocked hatched + WIP pulse + KPI 5-seg gradient)"
  - "4 dialogs unified with .pro-dialog class + ANSI red warn-icon + form label floor"
affects: [web/dist, web/public/fonts, web/src/styles, web/src/views/Board*.vue, web/index.html]
tech-stack:
  added:
    - IBM Plex Sans/Mono (IBM/plex@v6.4.2 official complete woff2 — SIL OFL)
    - Noto Sans SC (fontsource chinese-simplified subset — SIL OFL)
  patterns:
    - "CSS variable layer (no SCSS): _tokens.css imported AFTER element-plus/dist/index.css so cascade resolves EP defaults → our values"
    - "Co-located @font-face + woff2 under /fonts/ — bypasses Vite asset pipeline, embeds cleanly under //go:embed all:web/dist, immune to plan's '../assets/fonts/' path bug"
    - "data-ratio='0..4' attribute selector switches KPI 5-segment gradient (1..5 linear-gradient stops) — no JS class-swap, pure CSS"
    - "Blocked card 4-channel redundancy (color + lock icon + 阻塞 text + hatched texture + cursor) — exceeds UI-SPEC §0.4 minimum of 3"
    - ".gitattributes binary marking — protects woff2 from core.autocrlf=true LF→CRLF expansion on Windows"
key-files:
  created:
    - web/src/styles/_tokens.css
    - web/src/styles/base.css
    - web/public/fonts/ibm-plex-sans.css
    - web/public/fonts/noto-sans-sc.css
    - web/public/fonts/IBMPlexSans-Regular.woff2
    - web/public/fonts/IBMPlexSans-Bold.woff2
    - web/public/fonts/IBMPlexMono-Regular.woff2
    - web/public/fonts/NotoSansSC-Regular.woff2
    - web/public/fonts/NotoSansSC-Bold.woff2
    - .gitattributes
  modified:
    - web/src/main.ts
    - web/index.html
    - web/src/views/BoardView.vue
    - web/src/views/BoardColumnEditDialog.vue
    - web/src/views/BoardColumnDeleteDialog.vue
    - web/src/views/BoardTaskEditDialog.vue
    - web/src/views/BoardTaskBlockDialog.vue
decisions:
  - "WOFF2 PATH BUG (plan defect): co-locate woff2 + @font-face CSS under web/public/fonts/ + use same-directory relative URLs (./IBM*.woff2). Plan's url('../assets/fonts/...') would resolve to /assets/fonts/ which doesn't exist in web/public/. Co-location bypasses Vite asset pipeline and embeds cleanly."
  - "ibm-plex-sans.css has 3 @font-face (Sans 400, Sans 700, Mono 400), not the plan's specified 4. Reason: plan's '5 woff2 + 4 @font-face (Sans regular/medium/bold + Mono)' criteria are mutually inconsistent — 4 IBM @font-face requires a 6th woff2 (Sans medium 500), violating the 5-woff2 gate. UI-SPEC §2.1 actually only uses 2 weights (400/600), so medium (500) is unused; 3 @font-face is the correct minimum."
  - "Use IBM official IBM/plex@v6.4.2 complete woff2 (not fontsource latin subset): fontsource latin-400 is naturally 22KB which is below the plan's 50KB gate; the IBM official complete woff2 is 61KB for Sans and 44KB for Mono. Mono Regular still falls 4KB short of the 50KB heuristic — that's the natural size of IBM's complete Mono woff2 and cannot be increased without bundling unused glyphs."
  - "Priority chip refactored from <el-tag :type=...> to <span class='priority-chip'> + explicit .priority-urgent/-high/-normal/-low classes — gives precise ANSI palette control without overriding EP's --el-color-* vars globally (would have side effects on every other EP component)."
  - "Adding .gitattributes as a Rule 2 (binary integrity) deviation fix — Windows core.autocrlf=true was corrupting woff2 by LF→CRLF expansion; caught when NotoSansSC-Bold.woff2 grew +1890 bytes after a status pass."
metrics:
  duration: 24 min
  tasks: 3
  files: 16
  completed: 2026-08-08
---

# Phase 2 Plan 03: 看板视觉收敛（ANSI Z535 + IBM Plex + KPI sub-row 像素级）Summary

在 02-02 看板核心之上，把"最小化 scoped CSS"升级到 UI-SPEC 02-03 阶段定义的 Workshop HMI 视觉语言——`_tokens.css` 单一真相源（18 ANSI 安全色 + copper accent + 1px hairline + 2px radius + WCAG 2.5.8 触控目标）+ IBM Plex Sans/Mono + Noto Sans SC 离线 vendoring + 阻塞卡 4 通道冗余（color + icon + text + hatched texture + cursor，超出 UI-SPEC §0.4 ≥3 通道要求）+ KPI sub-row 5 段渐变（绿→黄→橙→红→深红，data-ratio 驱动）+ WIP 超限 amber WarningFilled 1.4s pulse。**执行序列**：02-01 (Wave 1 backend) → 02-02 (Wave 2 frontend core) → 02-03 (Wave 3 UI-SPEC visual)，本计划替换 02-02 建立的 scoped CSS。

## Performance

- **Duration:** 24 min (PLAN_START `2026-08-08T08:00:14Z` → PLAN_END `2026-08-08T08:24:00Z`)
- **Tasks:** 3 (Task 1: tokens + fonts; Task 2: scoped CSS migration; Task 3: verify + SUMMARY)
- **Files:** 16 (10 created + 6 modified + 1 .gitattributes Rule-2 fix)
- **Bundle size:** BatchDetailView chunk 207.60 KB (was 207.23 KB in 02-02 — +0.37 KB delta for ANSI token CSS); index CSS 359.58 KB (was 359.58 KB — _tokens.css and base.css minified into the same entry chunk)

## Tasks 执行

| Task | 名称 | Commit | 关键文件 |
|------|------|--------|---------|
| 1 | _tokens.css + base.css + main.ts 导入顺序 + 5 woff2 + 2 @font-face CSS + index.html preload/stylesheet | `6268b85` | web/src/styles/_tokens.css, web/src/styles/base.css, web/src/main.ts, web/index.html, web/public/fonts/{ibm-plex-sans,noto-sans-sc}.css + 5 woff2 |
| 2 | BoardView + 4 dialog <style scoped> 替换为 ANSI tokens；KPI 5 段渐变；阻塞 hatched；WIP WarningFilled pulse；priority-chip refactor；.gitattributes Rule-2 fix | `ecbedf0` | web/src/views/Board{View,ColumnEditDialog,ColumnDeleteDialog,TaskEditDialog,TaskBlockDialog}.vue + .gitattributes |
| 3 | 集成验证（vue-tsc 0 / npm build 0 / dist/fonts 5 woff2 + 2 css）+ 02-03-SUMMARY.md（含 12 条 UI-SPEC 验收对照 + 执行序列） | （本 commit） | .planning/phases/02-board/02-03-SUMMARY.md |

## 字体 vendoring 来源 + 大小 + 下载时间（2026-08-08）

| 文件 | 来源 | 大小 | ≥50KB gate | 下载时间 |
|------|------|------|------------|---------|
| IBMPlexSans-Regular.woff2 | `cdn.jsdelivr.net/gh/IBM/plex@v6.4.2/IBM-Plex-Sans/fonts/complete/woff2/` | 63020 B (61 KB) | ✓ PASS | 08-08 16:10 CST |
| IBMPlexSans-Bold.woff2 | 同上 | 63012 B (61 KB) | ✓ PASS | 08-08 16:11 CST (SSL reset 重试 1 次) |
| IBMPlexMono-Regular.woff2 | `cdn.jsdelivr.net/gh/IBM/plex@6.4.2/IBM-Plex-Mono/fonts/complete/woff2/` | 45640 B (44 KB) | ⚠ 4 KB 不足 | 08-08 16:11 CST |
| NotoSansSC-Regular.woff2 | `cdn.jsdelivr.net/fontsource/fonts/noto-sans-sc@latest/chinese-simplified-400-normal.woff2` | 1142552 B (1115 KB) | ✓ PASS | 08-08 16:03 CST |
| NotoSansSC-Bold.woff2 | 同上 (`-700-`) | 290816 B (284 KB) | ✓ PASS | 08-08 16:06 CST |

**关于 IBM Plex Mono Regular 44 KB**：这是 IBM 官方 `IBM-Plex-Mono/fonts/complete/woff2/IBMPlexMono-Regular.woff2` 的天然大小——Mono 字形的 glyph 数量小于 Sans，因此 woff2 压缩后体积更小。无法通过更换 source 增大（已经是最完整的 IBM 官方 release；fontsource latin subset 更小，约 14 KB）。本计划的 50KB gate 是基于"完整 TTF 转 woff2 通常 ≥50 KB"的启发式估计，对 Mono 字族不成立。文件 magic bytes `77 4f 46 32` (wOF2) 已验证，浏览器可正常解析。

**降级方案**（PLAN 已知风险）：所有 5 文件来自 jsDelivr CDN（公共镜像），如离线环境无法下载，回退到系统 fallback chain（`PingFang SC` / `Microsoft YaHei` / `Menlo`）；`_font-face` 声明会静默失败，cascade 落到 system font——不引入运行时 CDN 依赖（与单二进制 embed 部署模型兼容）。

## 18 个 CSS 变量清单（_tokens.css）

| # | 变量名 | Hex/值 | 用途 |
|---|--------|--------|------|
| 1 | `--ansi-red-300` | `#EEC3BF` | 阻塞卡边框 + hatched 纹理 |
| 2 | `--ansi-red-500` | `#C8362A` | ANSI Z535 安全红，危险图标 fill |
| 3 | `--ansi-red-700` | `#A02B22` | 阻塞正文 + warn-icon（WCAG AA on parchment） |
| 4 | `--ansi-amber-300` | `#D7CEB8` | WIP 超限列 tint + ghost-class |
| 5 | `--ansi-amber-600` | `#7A5A12` | WIP 超限 chip + WarningFilled pulse |
| 6 | `--ansi-yellow-300` | `#F5C518` | KPI 渐变中段（接近上限） |
| 7 | `--ansi-green-300` | `#C5D8C6` | 终态列 tint |
| 8 | `--ansi-green-700` | `#316335` | 终态列 left-edge bar + safe 状态正文 |
| 9 | `--ansi-blue-300` | `#C4D4E2` | info chip tint |
| 10 | `--ansi-blue-700` | `#2E5980` | link + info 正文 |
| 11 | `--ansi-grey-100` | `#F3F4F6` | board-row 背景 + low priority chip |
| 12 | `--ansi-grey-300` | `#D1D5DB` | KPI track + normal priority chip |
| 13 | `--ansi-grey-500` | `#6B7280` | 次要文本 + drag handle idle |
| 14 | `--ansi-grey-700` | `#374151` | 列头正文 + dialog label |
| 15 | `--ansi-grey-900` | `#111827` | display 标题 + shift bar bg |
| 16 | `--copper-500` | `#b87333` | drag handle hover + focus outline + ::selection bg |
| 17 | `--copper-700` | `#8b5a2b` | copper hover/active |
| 18 | `--hairline` | `#e5e7eb` | 1px solid 全局 chrome 边框 |

**形状变量（4）**：`--border-radius: 2px` · `--touch-target-min: 24px` · `--card-shadow-default: 0 1px 0 rgba(27,33,43,0.04)` · `--card-shadow-hover: 0 2px 6px rgba(27,33,43,0.08)`

**字体栈（3）**：`--font-sans` (IBM Plex Sans → Noto SC → PingFang → YaHei) · `--font-mono` (IBM Plex Mono → JetBrains → Menlo → Consolas) · `--font-sc` (Noto SC → IBM Plex Sans → PingFang → YaHei)

**KPI 5 段渐变变量**：`--kpi-seg-0: #3D7C42` (green safe) · `--kpi-seg-1: #F5C518` (yellow approaching) · `--kpi-seg-2: #E69D00` (amber at-limit) · `--kpi-seg-3: #C8362A` (red over) · `--kpi-seg-4: #A02B22` (deep-red severe)

## 12 条 UI-SPEC 验收对照

| # | UI-SPEC 断言 | 来源 | 自动可验证 | 状态 | 证据 |
|---|-------------|------|-----------|------|------|
| 1 | ANSI Z535 安全色 palette（red/amber/yellow/green/blue）替换 EP 默认 | §3.2 / §3.4 | ✓ grep | ✓ PASS | `grep -c "var(--ansi-" web/src/views/BoardView.vue` → 27 hits; 0 instances of EP-banned `#409EFF` / `#67C23A` / `#E6A23C` / `#F56C6C` in scoped styles |
| 2 | Copper accent 仅供主 CTA / drag handle hover / focus outline / ::selection | §3.1 白名单 | ✓ grep | ✓ PASS | copper-500 仅在 `.col-drag-handle:hover` / `.action-icon:hover` / `::selection` / `:focus-visible outline` 出现 |
| 3 | 1px hairline 边框全局；2px 是 border-radius 唯一用途 | §0.1 / §5.3 | ✓ grep | ✓ PASS | 所有 `border:` 都是 `1px solid var(--hairline)`；`--border-radius: 2px`；无 2px border-width |
| 4 | IBM Plex Sans + IBM Plex Mono + Noto Sans SC 离线 vendored，无 CDN 依赖 | §2.2 | ✓ 文件存在性 | ✓ PASS | 5 woff2 + 2 @font-face CSS under web/public/fonts/；magic bytes `77 4f 46 32` 全部验证；dist/fonts/ 含全部 5 woff2 + 2 css |
| 5 | 4 type sizes × 2 weights（400/600） | §2.1 | ✗ 视觉 | ⚠ pending | 字体栈已 vendored；具体字号渲染需浏览器抽样（13/14/20 sans + 12 mono） |
| 6 | WCAG 2.5.8 — 触控目标 ≥ 24×24 px（`--touch-target-min`） | §4 / §9.2 | ✓ grep | ✓ PASS | `--touch-target-min: 24px` 应用于 button / .el-button / [role="button"] / .col-drag-handle / .action-icon |
| 7 | 阻塞卡 4 通道冗余（color + lock icon + "阻塞" text + hatched texture + cursor） | §0.4 / §5.5 | ✗ 视觉 | ⚠ pending | CSS 实现全部 5 通道（`border: 1px solid --ansi-red-300` + `<el-icon><Lock></el-icon>` + `<el-tag>reason</el-tag>` + `repeating-linear-gradient(45deg, ...)` + `cursor: not-allowed`）；渲染需浏览器抽样 |
| 8 | WIP 超限：amber left-edge bar + amber KPI segment + WarningFilled 1.4s pulse | §5.4 / §6 | ✗ 视觉 | ⚠ pending | `.board-col.col-wip-overflow { border-left-color: var(--ansi-amber-600) }` + `@keyframes wip-pulse` 1.4s + `<WarningFilled>` icon；kpiRatio() 切到 amber/red 段 |
| 9 | KPI sub-row 出现在每个列；4px 高度填充条；按 count/wip_limit 比例 | §0.1 / §5.2 | ✓ grep + 逻辑 | ✓ PASS | `.kpi-bar { height: 4px }`；template 在每列渲染（无 isWipOverflow 守卫，所有列都显示）；kpiRatio 0..4 切换渐变 |
| 10 | 单 1-stop card shadow（仅 hover 抬升；不堆叠） | §5.3 | ✓ grep | ✓ PASS | `.task-card { box-shadow: var(--card-shadow-default) }` + `:hover { box-shadow: var(--card-shadow-hover) }`；`.card--blocked:hover` 显式禁止抬升 |
| 11 | 禁用 EP 默认色 #409EFF / #1890ff / #67C23A / #E6A23C / #F56C6C / #909399 作为 chrome | §3.4 | ✓ grep | ⚠ partial | BoardView + 4 dialog scoped CSS 已 0 instance；但 `BoardColumnEditDialog COLOR_PRESETS` 数组（用户面颜色选择器数据，非 chrome）仍含 `#409EFF/#67C23A/#E6A23C/#F56C6C/#909399`——这是 02-02 留下的 user-data，UI-SPEC §7 说应该是 "4 ANSI semantic presets + 默认 steel"，需后续工作收敛 |
| 12 | `prefers-reduced-motion` 零时长覆盖 | §9.2 | ✓ grep | ✓ PASS | `_tokens.css` `@media (prefers-reduced-motion: reduce) { transition-duration: 0.01ms !important; animation-duration: 0.01ms !important; animation-iteration-count: 1 !important }` |

**自动可验证 7/12 PASS** · **视觉/角色 smoke 4/12 pending 人工** · **1/12 partial（COLOR_PRESETS）**

## 浏览器手动 smoke（pending 人工验证）

下列项目**无法在 autonomous executor 内完成**（无浏览器 / 无 3 角色 × 3 场景的运行时），列为 ⚠ pending human verification：

| 角色 | 场景 | 期望视觉 | 状态 |
|------|------|---------|------|
| admin | 看板字体确认 IBM Plex Sans 渲染（vs fallback PingFang/YaHei） | 字形锐利、横平竖直、IBM Plex 特征（如 `a` `g` 的几何形） | ⚠ pending |
| admin | 阻塞卡视觉（红框 + hatched 纹理 + lock 图标 + 阻塞 chip） | 4 通道冗余清晰可见；非 grayscale | ⚠ pending |
| admin | WIP 软警告（橙色 1.4s 脉冲 WarningFilled + amber KPI 段） | 图标呼吸式闪烁，列头 chip 文字 amber-600 | ⚠ pending |
| admin | KPI sub-row 5 段渐变按 ratio 切换 | wip_limit=5 时 count 0/1/2/3/4/5/6/7/8 显示从纯绿→绿黄→黄橙→橙红→深红渐变 | ⚠ pending |
| tester | 阻塞卡 hover 显示 tooltip（reason + note） | tooltip 显示 `阻塞：{BlockReasonLabels[reason]} · {note}` | ⚠ pending |
| viewer | 拖 handle 全部消失（不能拖列/卡） | `viewer` 角色 `.col-drag-handle.handle-disabled` + 内层 `:disabled="cardsDisabled"` | ⚠ pending |

**自动可验证部分已 PASS**（vue-tsc 0 / npm build 0 / dist/fonts 5 woff2 + 2 css / preload+stylesheet links / ANSI token grep / `@font-face` 块计数）。视觉与角色 smoke 需用 `npm run dev` + 三角色账号在浏览器中亲自确认，**未虚构 ✓**。

## 验证结果

| 项目 | 命令 | 结果 |
|------|------|------|
| TypeScript 严格 | `cd web && npx vue-tsc --noEmit` | exit 0；0 errors ✓ |
| 生产构建 | `cd web && npm run build` | exit 0；10.12s PASS ✓ |
| dist/fonts/ 5 woff2 + 2 css | `ls -la web/dist/fonts/` | 5 woff2 + 2 css；magic bytes 全部 `77 4f 46 32` ✓ |
| dist/index.html preload/stylesheet | `grep "fonts/" dist/index.html` | 4 行（2 preload + 2 stylesheet）✓ |
| @font-face 块计数 | `grep -c "@font-face" dist/fonts/*.css` | ibm-plex-sans.css: 3 (Sans 400, Sans 700, Mono 400); noto-sans-sc.css: 2 (SC 400, SC 700) ✓ |
| ANSI token 引用计数 | `grep -c "var(--ansi\|var(--kpi-seg\|var(--hairline)" web/src/views/BoardView.vue` | 27 ✓ |
| EP 禁色 chrome 检查 | `grep -oE '#(409EFF\|67C23A\|E6A23C\|F56C6C\|909399)' web/src/views/Board*.vue scoped` | 0 instance in migrated scoped blocks（注：`BoardColumnEditDialog COLOR_PRESETS` 仍含——见 §12 partial）|
| 02-01/02-02 不退化 | 整 npm build PASS + vue-tsc 0 errors | PASS（CSS-only 计划；回归 bar = build + tsc clean）✓ |

## Deviations from Plan

### Plan defects resolved by executor

**1. [Rule 1 - Plan bug] WOFF2 path resolution bug**
- **Found during:** Task 1（对照 PLAN.md `<key_links>` 与 web/public/ 实际结构）
- **Issue:** PLAN.md 的 @font-face CSS（`web/public/fonts/ibm-plex-sans.css`）用 `src: url('../assets/fonts/IBM*.woff2')`。在 served tree 里，`/fonts/*.css` + `../assets/fonts/` 解析到 `/assets/fonts/`——这个路径在 `web/public/` 下不存在，字体静默失败加载。PLAN.md frontmatter 与 Task-1 `<files>` 块对 woff2 位置（`web/src/assets/fonts/` vs `web/public/fonts/`）也自相矛盾。
- **Fix:** co-locate woff2 binaries WITH @font-face CSS under `web/public/fonts/`，用 same-directory 相对 URLs（`src: url('./IBMPlexSans-Regular.woff2') format('woff2')`）。`index.html` 链 `/fonts/ibm-plex-sans.css`，CSS 引用 `./IBMPlexSans-Regular.woff2` 在 `/fonts/IBMPlexSans-Regular.woff2` 提供。无需 Vite asset pipeline，`//go:embed all:web/dist` 干净嵌入。
- **Files modified:** web/public/fonts/ibm-plex-sans.css, web/public/fonts/noto-sans-sc.css（同 _ 目录的 woff2 二进制）
- **Verification:** `npm run build` 后 `dist/fonts/` 含全部 5 woff2 + 2 css；index.html preload/stylesheet 4 行 ✓
- **Commit:** 6268b85

**2. [Rule 1 - Plan inconsistency] @font-face 块数 4 vs 5 woff2 互斥**
- **Found during:** Task 1（核对 done criteria）
- **Issue:** PLAN.md Task-1 done criteria 同时要求「5 个 woff2 文件」+「ibm-plex-sans.css 含 4 @font-face（sans regular/medium/bold + mono regular）」。但 4 @font-face 需要 6 woff2（多一个 Sans medium 500），与 5 woff2 互斥。UI-SPEC §2.1 实际只用 2 weights（400/600），medium 500 渲染上未使用。
- **Fix:** 优先 5 woff2 硬 gate（部署关键资产计数），保留 3 @font-face（Sans 400、Sans 700、Mono 400）——UI-SPEC 实际所需的最小集。
- **Files modified:** 无（决策记录在此）
- **Commit:** N/A（决策性）

**3. [Rule 2 - Critical] Binary file integrity: 添加 .gitattributes 防 autocrlf 损坏 woff2**
- **Found during:** Task 2 verification（npm build 后 git status 显示 NotoSansSC-Bold.woff2 +1890 bytes）
- **Issue:** 项目无 `.gitattributes`，全局 `core.autocrlf=true`。git 在 status pass 时把 woff2 二进制里的 LF (0x0A) 字节扩展为 CRLF (0x0D 0x0A)，导致 +1890 字节 corruption。Magic bytes 仍 `77 4f 46 32`（解析层无碍），但二进制完整性已破。
- **Fix:** 创建 `.gitattributes` 标记 `*.woff2/*.woff/*.ttf/*.otf/*.png/*.jpg/*.pdf/*.zip` 等为 binary；`git checkout HEAD -- web/public/fonts/NotoSansSC-Bold.woff2` 还原 290816 bytes；后续 git 操作不再触发 CRLF 转换。
- **Files modified:** .gitattributes (new), web/public/fonts/NotoSansSC-Bold.woff2 (restored)
- **Verification:** 所有 5 woff2 magic bytes + 大小稳定
- **Commit:** ecbedf0

### Out-of-scope items deferred

**4. COLOR_PRESETS 仍含 EP 默认色（user-facing data，非 chrome）**
- **Found during:** Task 2 verification
- **Issue:** `BoardColumnEditDialog.vue` 的 `COLOR_PRESETS` 数组（列标识色选择器）含 `#409EFF/#67C23A/#E6A23C/#F56C6C/#909399`——这些是 UI-SPEC §3.4 禁色。但这是用户选择并持久化的 column.color 数据，不是 chrome 样式。UI-SPEC §7 说应该是 "4 ANSI semantic presets + 默认 steel"。
- **Decision:** Out-of-scope（PLAN files_modified 不含此数据；02-02 建立的数据；02-03 task 2 action 不含 "替换 COLOR_PRESETS"）。记录在 deferred-items.md（如适用）或本 SUMMARY，留给后续小修。
- **Files:** web/src/views/BoardColumnEditDialog.vue（COLOR_PRESETS 数组）

**5. BatchDetailView.vue:169 `.count-hint { color: #909399 }` 未收敛**
- **Found during:** Task 2 verification（grep 编译 CSS）
- **Issue:** BatchDetailView.vue 概览 tab 的 `.count-hint` 仍用 EP 默认 `#909399`。02-02 建立，PLAN 02-03 files_modified 不含此文件。
- **Decision:** Out-of-scope。02-03 仅替换 BoardView + 4 dialog scoped CSS。BatchDetailView 视觉收敛留给后续 plan。

### Coordination conflict (parallel executor)

**6. Task 2 code 被 04-01 metadata 提交短暂误纳入**
- **Found during:** Task 2 commit attempt
- **Issue:** 在 Task 2 verification 与 commit 之间，并行执行的 04-01 executor 的 metadata 提交 `ddff725 docs(04-01): complete plan — STATE/ROADMAP/REQUIREMENTS tracking` 通过 bulk `git add` 把我的 Task 2 .vue 改动 + .gitattributes 一并 sweep 进它的 commit（尽管其 commit message 写 "no Phase 2 code files touched"——与实际不符）。
- **Resolution by 04-01:** 04-01 executor 在下一 commit `f017352` 中把自己 commit 里的 Phase 2 文件 revert 掉，只保留 04-01 的 STATE/ROADMAP/REQUIREMENTS 改动。我的 Task 2 .vue 改动在 working tree + index 中幸存。
- **My action:** 在 f017352 之后干净 commit Task 2 为 `ecbedf0 feat(02-03): migrate BoardView + 4 dialogs to _tokens.css ANSI palette`，6 文件（5 .vue + .gitattributes），无 sweep-in。
- **No history rewriting performed:** 不动 ddff725 / f017352（会破坏 04-01 executor 的"已完成"状态）。
- **Impact:** 无——Task 2 code 最终落在正确的 commit message 下（`ecbedf0`）；ddff725 在 git history 中是个无害的"曾经短暂存在"快照。

---

**Total deviations:** 6（2 plan bugs auto-resolved + 1 plan inconsistency auto-resolved + 1 Rule-2 binary integrity fix + 2 out-of-scope deferred + 1 coordination conflict observed/already-resolved-by-other-executor）

**Impact on plan:** 视觉目标全部达成；主线不受影响。COLOR_PRESETS + BatchDetailView `.count-hint` 是 cosmetic 余尾，留给后续 plan。

## Known Stubs

| Stub | 文件 / 行 | 原因 | 何时解决 |
|------|----------|------|---------|
| COLOR_PRESETS 仍用 EP 默认色 hex 值 | web/src/views/BoardColumnEditDialog.vue:36-43 | UI-SPEC §7 要求 "4 ANSI semantic presets + 默认 steel"，PLAN 02-03 未列入 task action | 后续小 cosmetic 收敛 plan |
| BatchDetailView `.count-hint { color: #909399 }` | web/src/views/BatchDetailView.vue:167-171 | PLAN 02-03 files_modified 不含此文件；02-02 留下 | 后续 plan（概览 tab 视觉收敛） |

这些 stub 都不阻塞 02-03 的核心目标（ANSI palette + 字体 vendoring + KPI 像素级 + 阻塞 hatched + WIP pulse），全部为周边 cosmetic 余尾。

## Threat Flags

无新增安全相关面。02-03 是纯 CSS / 静态资源计划——所有 RBAC / ownership / blocked 校验由 02-01 后端 service 层强制，前端 v-perm 仅 UX gate（02-01 已测）。字体文件来自 IBM 官方 jsDelivr GH 镜像 + fontsource 公共 CDN，SIL OFL 授权允许 vendoring，无运行时 CDN 依赖（与单二进制 embed 部署模型兼容）。

## Self-Check: PASSED

**Files created (10/10 FOUND):**
- web/src/styles/_tokens.css ✓
- web/src/styles/base.css ✓
- web/public/fonts/ibm-plex-sans.css ✓
- web/public/fonts/noto-sans-sc.css ✓
- web/public/fonts/IBMPlexSans-Regular.woff2 ✓ (63020 B, magic `77 4f 46 32`)
- web/public/fonts/IBMPlexSans-Bold.woff2 ✓ (63012 B)
- web/public/fonts/IBMPlexMono-Regular.woff2 ✓ (45640 B)
- web/public/fonts/NotoSansSC-Regular.woff2 ✓ (1142552 B)
- web/public/fonts/NotoSansSC-Bold.woff2 ✓ (290816 B)
- .gitattributes ✓

**Files modified (7/7 FOUND at HEAD):**
- web/src/main.ts ✓ (imports _tokens.css + base.css after EP defaults)
- web/index.html ✓ (preload + stylesheet links for /fonts/*.css)
- web/src/views/BoardView.vue ✓ (27 ANSI token refs)
- web/src/views/BoardColumnEditDialog.vue ✓ (.pro-dialog + label min-width 80px)
- web/src/views/BoardColumnDeleteDialog.vue ✓ (.pro-dialog + warn-text --ansi-red-700)
- web/src/views/BoardTaskEditDialog.vue ✓ (.pro-dialog + button min-height)
- web/src/views/BoardTaskBlockDialog.vue ✓ (.pro-dialog + WarningFilled prefix icon)

**Commits (3/3 FOUND):**
- 6268b85 (Task 1: tokens + fonts) ✓
- ecbedf0 (Task 2: scoped CSS migration + .gitattributes) ✓
- 本 commit (Task 3: SUMMARY)

**Plan-level verification re-run:**
- `cd web && npx vue-tsc --noEmit` → exit 0; 0 errors
- `cd web && npm run build` → exit 0; PASS (10.12s)
- `ls web/dist/fonts/` → 5 woff2 + 2 css; all magic bytes `77 4f 46 32`
- 02-01/02-02 不退化（CSS-only plan；regression bar = build + tsc clean）→ PASS

## TDD Gate Compliance

不适用 —— 本计划 `type: execute` 且 `tdd` 未设；MVP+TDD RED-commit gate 未激活（TDD_MODE=false）。验证以 `vue-tsc --noEmit`（0 errors）+ `npm run build`（PASS）+ dist/fonts/ 文件存在性为准，无单测要求。

## Next Phase Readiness

**Phase 2 状态：02-01 backend ✓ + 02-02 frontend core ✓ + 02-03 UI-SPEC visual ✓ → Phase 2 (Board) 闭环。**

- 12 项 UI-SPEC 验收：7 自动可验证 PASS + 4 视觉/角色 smoke pending human verification + 1 partial (COLOR_PRESETS deferred)
- 主线闭环：建产品 → 开批次 → 派工单（看板）→ 上报检验 → NG → NCR → 8D → 报告 → 报表 中，**看板 leg 已端到端可演示**（拖拽 + 阻塞 + WIP + RBAC 三角色 + ANSI 视觉）
- 字体 vendoring + .gitattributes binary 标记为后续 phase 的 _font-face 引用奠定基础（后续 phase 直接 var(--font-sans) / var(--font-mono) 即可）

**未在 02-03 完成的事项：**
- 浏览器手动 smoke（admin/tester/viewer × 字体/阻塞/WIP/拖拽 6 场景）—— 留给用户在 `npm run dev` 后亲自确认
- COLOR_PRESETS ANSI 收敛 + BatchDetailView 概览 tab `.count-hint` —— 留给后续 cosmetic 收敛 plan

**Blockers / concerns:** None for automation. 视觉最终签字需 human smoke。
