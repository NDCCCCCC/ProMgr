---
status: complete
phase: 02-board
source: [02-01-SUMMARY.md, 02-02-SUMMARY.md, 02-03-SUMMARY.md]
method: automated (chrome-devtools MCP against a clean throwaway instance — PROMGR_PORT=8090, PROMGR_DSN=uat-02.db, fresh seed)
started: 2026-08-08T16:44:00+08:00
updated: 2026-08-08T17:00:00+08:00
---

## Current Test

[testing complete]

## Note on scope

Phase goal `"用户可在试制批次看板拖动工单、阻塞卡片、约束 WIP 上限。"` is not in strict
`As a… I want… so that…` user-story format (`user-story.validate → false`), but it is clear
and actionable — it names three user actions. UAT proceeded treating the goal as the user
story; the three named actions (拖动工单 / 阻塞卡片 / 约束 WIP) are the primary user-flow tests
below, run first per MVP verify-mvp-mode ordering.

Visual assertions are backed by **objective computed-CSS / DOM / Font-Loading-API evidence**
(captured via `evaluate_script`), not subjective screenshot reading. Screenshots are kept in
`uat-shots/` as supplementary visual reference.

## Tests

### 1. Cold Start Smoke Test
expected: Fresh SQLite DB → AutoMigrate + seed + serve SPA without errors; demo batch
PRJ001-EVT-01 has 4 BoardColumn + 8 TestTask.
result: pass
evidence: boot log — `migrate: schema ready tables=28`; `seed: auth done inserted=76`;
`seed: business done inserted=170` (biz_inserted=94 incl. 4 columns + 8 tasks);
`jwt cache loaded users=4`; `http listening :8090`; root → 200 text/html, title
"ProMgr — 试制测试管理平台". Binary built with CGO_ENABLED=0, `//go:embed all:web/dist`.

### 2. Login as admin (real form submit)
expected: Fill 用户名=admin / 密码=123456 → 登录 → land on /dashboard as 系统管理员（admin）.
result: pass

### 3. Open demo batch board (BatchDetailView 看板 tab)
expected: BatchDetailView shows 3 tabs with count badges (概览 8 / 看板 8 / 检验 0);
看板 tab mounts BoardView with 4 columns (待测 3/5, 测试中 2/3, 已完结 1, 阻塞 2) and 8 tasks;
header counts 批次/总工单/阻塞.
result: pass

### 4. Drag a work order between columns  [user-story: 拖动工单]
expected: Drag a task from 待测 into 测试中 → task moves, per-column counts update, persists
(optimistic update + PATCH).
result: pass
evidence: dragged 电源纹波测试 待测→测试中 (DOM: 待测 3→2, 测试中 2→3, 电源纹波_in_测试中=true);
second drag 绝缘电阻 待测→测试中. vuedraggable → Pinia store (begin/commit + snapshot/opCounter)
→ PATCH chain works end-to-end. (SortableJS drag triggered successfully via browser automation.)

### 5. Block a card via UI  [user-story: 阻塞卡片]
expected: Click a task's 阻塞 action-icon → block dialog opens with reason dropdown
(useBlockReasons composable) → confirm → toast "已标记阻塞" + card gains blocked visual +
header 阻塞 count increments + card becomes non-draggable.
result: pass
evidence: blocked 温升测试 (WO-2), reason 物料. Toast "已标记阻塞" appeared; header 阻塞 1→2;
card gained classes `card--blocked card--nodrag`; reason label "物料" shown. Block reasons
dropdown populated (物料) → /block-reasons API + composable work.

### 6. Constrain WIP — soft warning on over-limit  [user-story: 约束 WIP 上限]
expected: Push a column past its WipLimit → amber WarningFilled icon with 1.4s pulse animation
on that column header.
result: pass
evidence: pushed 测试中 to 4/3 (over WipLimit 3) → `.wip-icon` element appeared, color
`rgb(122,90,18)` = `--ansi-amber-600`, `animation: wip-pulse 1.4s`, located in `.col-header`
of 测试中. (At-limit 3/3 did NOT trigger — warning is strictly over-limit, as designed.)

### 7. RBAC — viewer role is fully read-only
expected: Login as viewer → board content visible (read perm) but NO create/edit/delete/drag
controls; task cards not draggable; batch list hides 编辑 button.
result: pass
evidence (as viewer): visible buttons = {退出, 返回列表} only; `新建列`=false, `新建工单`=false;
columnMenuButtons=0; grabCursors=0; draggableAttrs=0; all 8 task cards `card--nodrag`. Batch
list rows show only 详情 (编辑 hidden vs admin). Read preserved (8 cards render). Frontend
v-perm gating confirmed; backend RequirePerm + service checks are the real enforcement
(02-01 unit-tested).

### 8. 02-03 Visual — design tokens (_tokens.css single source of truth)
expected: ANSI Z535 palette + copper accent + hairline/radius + --touch-target-min + font
stacks + KPI segment vars all defined on :root.
result: pass
evidence (computed): `--ansi-red-300:#EEC3BF`, `--ansi-red-700:#A02B22`,
`--ansi-amber-600:#7A5A12`, `--copper-500:#b87333`, `--hairline:#e5e7eb`, `--border-radius:2px`,
`--touch-target-min:24px`, `--font-sans:"IBM Plex Sans","Noto Sans SC",...`,
`--font-mono:"IBM Plex Mono",...`, `--kpi-seg-0:#3D7C42`, `--kpi-seg-4:#A02B22`.

### 9. 02-03 Visual — fonts vendored offline (no CDN)
expected: IBM Plex Sans / IBM Plex Mono / Noto Sans SC woff2 load and are usable; @font-face
CSS served locally.
result: pass
evidence: `document.fonts.check` = true for IBM Plex Sans, IBM Plex Mono, Noto Sans SC;
`fonts/ibm-plex-sans.css` + `fonts/noto-sans-sc.css` served HTTP 200; body font-family resolves
to Noto Sans SC + IBM Plex Sans. Woff2 path resolution (co-located under web/public/fonts/
with same-dir relative URLs — the plan's `../assets/fonts/` path bug was fixed in 02-03) works.

### 10. 02-03 Visual — blocked card (hatched + lock + nodrag)
expected: Blocked card = 1px solid --ansi-red-300 border + 45° hatched background + lock icon +
non-draggable.
result: pass
evidence (computed on `.task-card.card--blocked.card--nodrag`): border-top/right color
`rgb(238,195,191)` = #EEC3BF (--ansi-red-300), 1px; background
`repeating-linear-gradient(45deg, white, white 8px, #EEC3BF 8px, #EEC3BF 9px)`; 6 lock-icon
elements inside blocked cards; `card--nodrag` class present. (02-03 correctly replaced 02-02's
`grayscale(0.6)` compromise.)

### 11. 02-03 Visual — KPI sub-row 5-segment gradient
expected: 4px fill bar with data-ratio-driven gradient (green→yellow→amber→red).
result: pass
evidence (computed): `.kpi-bar` height 4px, grey track `rgb(209,213,219)`; `.kpi-bar-fill`
[data-ratio="0"] solid `rgb(61,124,66)` = #3D7C42 (green, --kpi-seg-0); [data-ratio="1"]
`linear-gradient(to right, green 0%, yellow 100%)`. Ratio switching mechanism wired.

### 12. 02-03 Visual — priority chips use ANSI tokens
expected: priority chips colored via _tokens.css (normal = grey-300 bg, dark text).
result: pass
evidence (computed): `.priority-chip.priority-normal` background `rgb(209,213,219)` = #d1d5db
(--ansi-grey-300), color dark. All 8 seeded tasks are P3/normal.

## Summary

total: 12
passed: 12
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

[none]

## Evidence artifacts

Screenshots (local, supplementary visual reference — not authoritative; computed-CSS values
in each test above are the authoritative record):
- `uat-shots/01-dashboard.png` — admin dashboard after login
- `uat-shots/02-board-baseline.png` — full board baseline (4 cols, 8 tasks, KPI bars, blocked card)
- `uat-shots/03-wip-overlimit.png` — 测试中 at 4/3, WIP pulse active
- `uat-shots/04-blocked-and-wip.png` — 温升测试 newly blocked + WIP over-limit
