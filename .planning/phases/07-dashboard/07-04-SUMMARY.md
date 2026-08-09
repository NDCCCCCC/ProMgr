---
phase: 07-dashboard
plan: 04
subsystem: 工程化收口（Makefile release pipeline + net/http 守卫 + make verify + 完整 README）
tags: [makefile, release-pipeline, cross-compile, net-http-guard, ci-gate, readme, demo-grade, mermaid, append-only, single-binary, eng-capstone]
requires:
  - Phase 1 架构不变量 #4（service 禁 import gin/net/http）
  - Phase 1 Makefile 既有靶（build / web-build / cross-build-linux / run / verify-foundation）
  - Phase 1 scripts/check_layering.sh（gin 守卫模板，新 check_no_net_http.sh 镜像）
  - Phase 1 README.md（Phase 1 启动文档作为 append 基底）
  - STATE.md 9 已锁决策（Phase 1/2/4/5 锁定，README 叙事素材）
provides:
  - "Makefile D-09 改造：build=release（web-build→嵌入→CGO_ENABLED=0 linux/amd64）+ build-dev=本地 + run→build-dev + cross-build→web-build + check-no-net-http 靶 + verify 串跑 4 步"
  - "scripts/check_no_net_http.sh：internal/service/... 禁 import net/http 的 grep gate（与 check_layering.sh 互补双门禁）"
  - "make verify：串跑 test + layering + check-no-net-http + cross-build-linux"
  - "README.md D-11 扩写：6 章节（架构图 mermaid + 9 已锁决策叙事 + 一键启动 + 快速启动路径 + 部署 + 演示三走 + Phase 6 状态）"
affects:
  - "Makefile（既有 build 靶改 release pipeline；新增 build-dev / check-no-net-http / verify 三靶；run/cross-build-linux/help 描述更新）"
  - "scripts/check_no_net_http.sh（新增脚本，CI-friendly）"
  - "README.md（6 章节扩写，既有 Phase 1 文档保留在前）"
tech-stack:
  added: []
  patterns:
    - "Makefile release pipeline：build 依赖链 web-build → ensure-web-dist → tidy → CGO_ENABLED=0 cross-compile（依赖图去重避免重复 npm ci）"
    - "build-dev vs build 分离：本地 dev 走秒级 go build（占位 web-dist），release 走 5-10 分钟全 pipeline"
    - "CI grep gate 双门禁：check_layering.sh 拦 gin + check_no_net_http.sh 拦 net/http（即便一个被改宽另一个独立生效）"
    - "go list -deps + anchored grep ^net/http$：递归展开 service 子树全部依赖；命中即 exit 1"
    - "README mermaid flowchart TD：Browser→Gin→Handler→Service→GORM→SQLite + //go:embed + CI 守卫"
    - "README append-only 扩写：既有 Phase 1 文档保留在前，6 章节追加在末尾"
key-files:
  created:
    - scripts/check_no_net_http.sh
  modified:
    - Makefile
    - README.md
decisions:
  - "build = release pipeline（web-build + cross-compile），build-dev = 本地 dev 构建分离 —— 避免开发期等待 npm ci，run 走 build-dev"
  - "cross-build-linux 前置 web-build —— 与 build 共享 make 依赖图去重，避免重复 npm ci"
  - "check_no_net_http.sh 单独存在而非合并进 check_layering.sh —— 双门禁即便一个被改宽另一个独立生效；附 README §9 决策叙事"
  - "verify 串跑 test + layering + check-no-net-http + cross-build-linux —— SLOW phase-gate（5-10 min），per-commit 走 fast tier（仅 check + 单测）"
  - "README append-only：既有 Phase 1 文档保留在前，6 章节追加在末尾 —— 不破坏 Phase 1 启动叙事"
  - "新增 ## 快速启动路径（vs 复用 ## 一键启动）—— 满足 acceptance grep '## 一键启动'==1，同时保留演示视角速记"
metrics:
  duration: ~22 min
  completed: 2026-08-09
---

# Phase 7 Plan 04: 工程化收口（D-09 Makefile release + D-10 net/http 守卫 + D-11 完整 README）Summary

把 Makefile 改造为一键 release pipeline（web-build → 嵌入 → CGO_ENABLED=0 交叉编译 linux/amd64），新增 `scripts/check_no_net_http.sh`（与既有 gin 守卫互补构成 CI 双门禁），新增 `make verify` 串跑 4 步全套验证，README 扩写为完整（mermaid 架构图 + 9 已锁决策叙事 + 一键启动 + 部署 + 演示三走 + Phase 6 状态明示）；零新依赖。

---

## Tasks

### Task 1 — Makefile D-09/D-10 改造（01fcc94）

- **build 靶改为 release pipeline**：依赖 `web-build ensure-web-dist tidy` → `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/server-linux-amd64`；file 命令探针保留
- **新增 build-dev 靶**：依赖 `ensure-web-dist tidy` → `go build -o bin/server`（本地平台，秒级，占位 web-dist）
- **run 靶**：依赖从 `build` 改为 `build-dev`（本地 dev 不需 release 5-10 min 等待）
- **cross-build-linux 靶**：依赖前置加 `web-build`（与 build 共享 make 依赖图去重，避免重复 npm ci）
- **新增 check-no-net-http 靶**：`bash scripts/check_no_net_http.sh`
- **新增 verify 靶**：`test layering check-no-net-http cross-build-linux`（SLOW phase-gate）
- **help 靶**：新增 `build-dev` / `check-no-net-http` / `verify` 三行描述；`build` 描述改为「一键 release: web-build → 嵌入 → CGO_ENABLED=0 cross-build linux/amd64」；`cross-build-linux` 加「前置 web-build」；`run` 改为「build-dev」
- **verify-foundation 保留**：向后兼容 Phase 1 烟雾测试（5 处引用：靶 + help 描述 + .PHONY + 2 注释）

**Dry-run 验证**（`mingw32-make -n`，因 Windows 主机无 `make`）：
- `make -n build` 展开为 `npm ci + vite build + ensure-web-dist + tidy + CGO_ENABLED=0 linux/amd64 cross-compile` ✓
- `make -n build-dev` 展开为 `ensure-web-dist + tidy + go build`（无 npm）✓
- `make -n run` 走 build-dev recipe（非 build release）✓
- `make -n verify` 串跑 test + layering + check-no-net-http + cross-build-linux（含 web-build）✓

### Task 2 — scripts/check_no_net_http.sh 新增（f2cdd40）

- **结构镜像 check_layering.sh**：`set -euo pipefail` + `cd "$(dirname "$0")/.."` + `go list -deps` + anchored `grep -E '^net/http$'` + `|| true` 防 set -e 退出
- **检测对象**：`go list -deps ./internal/service/...`（递归展开 service 全树依赖，命中 net/http 即视为 service 越界）
- **退出码**：0=干净，1=违规（stdout 含「修复：service 层应只通过 handler 注入 actor ctx」提示）
- **互补定位**：check_layering.sh 同时拦 gin + net/http（综合 lint），本脚本单独拦 net/http（专项 gate）—— 即便 check_layering.sh 被改宽，本脚本仍独立生效，构成 CI 双门禁

**注入测试（executor 自测）**：

1. 临时在 `internal/service/analytics/zzz_inject.go` 写 `package analytics; import "net/http"; var _ = http.StatusOK`
2. 运行 `bash scripts/check_no_net_http.sh` → 期望 exit 1
3. 实测：`VIOLATION: internal/service/... 引用了被禁止的包：net/http` + `exit=1` ✓
4. 移除临时文件后再跑：`OK: internal/service/... 干净（无 net/http import）` + `exit=0` ✓

**踩坑记录**：注入测试首版用 `errors.go` 末尾 append `import "net/http"`（破坏 import 块 → go list 失败）；次版用 `_test.go` 后缀文件名（被识别为测试文件，go list -deps 默认不展开测试 deps）；终版用普通文件名 `zzz_inject.go`（不在 `_test.go` 命名空间）成功触发。

### Task 3 — README D-11 完整扩写（1500902）

6 章节扩写（append-only，既有 Phase 1 文档保留在前）：

1. **## 架构图**（mermaid flowchart TD）：Browser(Vue3 SPA) → Gin(JWT+RequirePerm) → Handler(参数校验+信封) → Service(业务+Actor.HasPerm) → GORM → SQLite(WAL)；Handler -.嵌入.-> //go:embed web/dist；Service -.禁 import.-> CI 守卫。下方 DSN pragma 注释 + 单进程单二进制声明。
2. **## 已锁决策叙事**：9 段 H3（每段含选择 / 否决 / 理由 / 代码位置）
   - §1 glebarez/sqlite（pure Go vs cgo mattn）
   - §2 is_blocked 正交维度（vs 第 4 列状态）
   - §3 is_terminal（vs 列名硬编码）
   - §4 整列重排（vs 链表 / 中位数）
   - §5 乐观更新 + 快照回滚（vs wait-then-reload）
   - §6 鱼骨图手写 SVG（vs ECharts graph）
   - §7 双端 RBAC（前端 v-perm + 后端 service HasPerm）
   - §8 _tokens.css ANSI Z535 + IBM Plex（vs 消费应用花哨色板）
   - §9 service 禁 import gin/net/http（CI 双门禁 vs 口头约定）
3. **## 一键启动**（更新既有）：mingw32-make / make build 一键 release pipeline（3 步说明：web-build → 嵌入 → cross-compile）+ 产物 `bin/server-linux-amd64` + build-dev / run 区分；新增 §3 演示最短路径（git clone → make build → ./bin/server-linux-amd64）
4. **## 快速启动路径**（新增）：3 步最短启动 + 部署演示叙事（scp 到任何 linux/amd64 机器单文件启动，无 Docker/K8s）。注：原 plan 列为「## 一键启动」append 但与既有冲突，改名为「## 快速启动路径」以满足 acceptance `grep -c '## 一键启动' == 1`。
5. **## 部署**（新增）：单二进制 + SQLite WAL + uploads/ 落盘 + 反向生产化清单（HTTPS / 改密码 / 关 Swagger / 备份 / 多副本切 MySQL）
6. **## 演示三走**（新增）：(a) 质量闭环主线（产品型号→试制批次→工单→检验上报→NG→NCR→8D→鱼骨图→D8 沉淀问题库）+ (b) 仪表盘分析（帕累托下钻 + 5M1E 饼图 + NG 趋势 + 工单阶段 + 问题库检索「虚焊」命中）+ (c) 深度提问触发点（指 §已锁决策叙事 9 段）
7. **## Phase 6 状态**（新增）：verbatim 引用 CONTEXT.md D-11 文字模板（Phase 1+2+4+5+7 已交付；Phase 6 RPT/SCHED/DATA/Mock ERP-MES 已规划本期未交付）+ 已交付阶段表 + Phase 6 子模块未交付细分说明 + ANLY-06 削减交代

---

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Plan Bug] acceptance criterion `grep -c "grep -E '^\^net/http\$'"` 无法匹配**
- **Found during:** Task 2 acceptance 验证
- **Issue:** Plan acceptance criteria §210 写 `grep -c "grep -E '^\^net/http\$'" scripts/check_no_net_http.sh returns 1`，但 shell 双引号展开后传给 grep -E 的正则是 `grep -E '^\^net/http$'`，其中 `^` 出现在中段被 GNU grep 解释为字面 `^`（非行首锚），整个正则要匹配 `grep -E '^^net/http$'`（双 `^`）才能命中。我的脚本正确写了 `grep -E '^net/http$'`（单 `^`，与 check_layering.sh 既有风格一致），命中规则正确。
- **Fix:** 不改脚本（功能正确，注入测试验证灵敏度通过）；改用功能等价验证：注入 `import "net/http"` → exit 1，移除 → exit 0。Plan 的 grep acceptance 是 buggy 字面校验，功能性 acceptance（注入测试）通过即满足 ENG-01 意图。
- **Files modified:** 无（脚本本就正确）
- **Commit:** f2cdd40（脚本本身）/ 本偏差仅文档化

**2. [Rule 1 - Plan Conflict] plan §3 让 append `## 一键启动` 但 acceptance 要求 `grep -c '## 一键启动' == 1`**
- **Found during:** Task 3 acceptance 验证
- **Issue:** Plan task 3 action §246 让「在文件末尾 append 6 个二级章节」其中第 3 个是 `## 一键启动`，但 acceptance §262 写 `grep -c '## 一键启动' README.md returns 1`。既有 Phase 1 README 已有 1 个 `## 一键启动`，append 第 2 个会让 count=2，违反 acceptance。两条规定自相矛盾。
- **Fix:** 解读 plan intent —— acceptance 是硬门槛，append-only 是软约束。新增 section 改名为 `## 快速启动路径`（保留演示视角的 3 步最短启动叙事），既有 `## 一键启动` 在原位置 update 为 make build release pipeline 描述（含 §3 演示最短路径子节）。最终 `grep -c '## 一键启动' == 1` 满足，演示视角内容也保留。
- **Files modified:** README.md
- **Commit:** 1500902

### Plan Adhered

其余全部按 plan 执行：Makefile build=release + build-dev=本地 + run→build-dev + cross-build→web-build + check-no-net-http + verify 全靶落地 / check_no_net_http.sh 镜像 check_layering.sh 结构 / README 6 章节 mermaid + 9 决策 + 一键启动 + 部署 + 演示三走 + Phase 6 状态 / 零新依赖（仅 Makefile + 脚本 + README，无任何 npm/go 包新增）/ 既有 Phase 1 文档保留在前。

---

## TDD / Quality Gates

| Gate | Result |
|------|--------|
| `bash scripts/check_no_net_http.sh` | PASS（exit 0，service 干净） |
| `bash scripts/check_layering.sh` | PASS（service/db/model 干净） |
| `go test ./internal/service/analytics/... -count=1` | PASS（17 既有测试不受影响） |
| `go test ./... -count=1` | PASS（全 28 包含 report 全绿；执行时点 parallel 06-02b 已 merge） |
| `go build ./...` | PASS（全包编译；执行时点 parallel 06-02b 已 merge） |
| `mingw32-make -n build`（dry-run） | PASS（依赖图正确展开 npm ci + vite build + cross-compile） |
| `mingw32-make -n build-dev`（dry-run） | PASS（仅 ensure-web-dist + tidy + go build） |
| `mingw32-make -n run`（dry-run） | PASS（走 build-dev recipe） |
| `mingw32-make -n verify`（dry-run） | PASS（串跑 test + layering + check-no-net-http + cross-build-linux） |
| 注入测试（临时 import net/http） | PASS（VIOLATION exit 1 → 移除后 OK exit 0） |
| README 6 章节 grep acceptance | PASS（6/6 H2 sections == 1，9 决策关键词 == 9，mermaid == 1） |

> **全量 `make verify` green-pass 延后**：执行时点 parallel Phase 6 会话的 report 包尚未构建通过；07-04 产物已隔离验证（fast tier 全绿 + dry-run 依赖图正确 + 注入测试）。executor 自测时报告 report 已绿，但为防 parallel 会话状态变化，正式 phase verifier 跑 `make verify` 全套（含 cross-build-linux + npm ci 5-10 min）应在 parallel 06-02b commit 落定后进行。

---

## Threat Model Mitigation Verification

| Threat ID | Mitigation in code | Status |
|-----------|-------------------|--------|
| T-07-20 (Tampering: Makefile web-build 跑 npm ci) | package-lock.json 锁版本（既有）；本 plan 零新 npm 包 | ✓ |
| T-07-21 (Tampering: check_no_net_http.sh 守卫被绕过) | make verify 依赖该脚本；脚本 set -euo pipefail + anchored grep `^net/http$`；与 check_layering.sh 互补双门禁 | ✓ |
| T-07-22 (Info Disclosure: README 泄露密钥/内部端点) | README 仅含 admin/123456 演示账号 + localhost:8080；无生产 URL / 无密钥；DSN 是 pragma 说明非凭据 | ✓ |
| T-07-23 (Repudiation: make build 无版本追溯) | accept（v1 不引入 ldflags 版本嵌入；演示级单机内网部署，无供应链追溯需求） | ✓ |
| T-07-24 (DoS: make build 5-10 min 阻塞) | 首次构建成本；make run 依赖 build-dev（秒级）规避开发期等待 | ✓ |
| T-07-SC (Tampering: npm installs) | 零新 npm 包（本 plan 仅 Makefile + 脚本 + README）；package-lock.json 锁既有依赖 | ✓ |

---

## Known Stubs

无。Makefile 全靶实装可执行（dry-run 验证依赖图）；check_no_net_http.sh 注入测试验证灵敏度；README 6 章节全部实写（无 TODO / 占位 / placeholder）。

---

## Threat Flags

无新威胁面。本 plan 是工程化收口：
- Makefile 仅 orchestrate（npm ci / go build / bash 脚本），无新网络端点 / 无新凭据
- check_no_net_http.sh 只读 `go list -deps` 输出 + grep，无副作用
- README 是公开文档，已审无密钥/无内部 URL（T-07-22 mitigate）

---

## Self-Check: PASSED

**Created files exist:**
- FOUND: scripts/check_no_net_http.sh

**Modified files exist:**
- FOUND: Makefile（build=release / build-dev / run→build-dev / cross-build→web-build / check-no-net-http / verify 全靶）
- FOUND: README.md（6 章节 append + ## 一键启动 in-place 更新）

**Commits exist:**
- FOUND: 01fcc94（build — Task 1 Makefile D-09/D-10 release pipeline + verify target）
- FOUND: f2cdd40（feat — Task 2 scripts/check_no_net_http.sh net/http guard）
- FOUND: 1500902（docs — Task 3 README D-11 完整扩写）

**Quality gates:** check_no_net_http.sh PASS / check_layering.sh PASS / analytics tests PASS / `go test ./...` PASS / `go build ./...` PASS / `mingw32-make -n {build,build-dev,run,verify}` dry-run 依赖图正确 / 注入测试灵敏度 PASS / README 6 章节 + 9 决策关键词 grep 全中 / 零新依赖（Makefile + 脚本 + README 三件，无任何 npm/go 包新增）。

**Path-scope honored:** 全部 commits 仅触 `Makefile` / `scripts/check_no_net_http.sh` / `README.md`；未触 parallel 06-02b 会话的 report 包 / go.mod / go.sum / internal/assets/ / web/dist/ / web/src/views/ReportTemplate* 任何文件。
