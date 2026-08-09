#!/usr/bin/env bash
# scripts/check_no_net_http.sh —— Phase 7 D-10 / ENG-01 net/http import 守卫。
#
# 架构不变量 #4：internal/service/... 不得 import net/http（与 gin 并列）。
# 用法：bash scripts/check_no_net_http.sh
# 退出码：0=OK，1=违规。
#
# 原理：go list -deps 递归展开 internal/service/... 的全部依赖；
#       出现 net/http 即视为 service 越界（业务层不该感知 transport）。
# 与 check_layering.sh 互补：前者拦 gin-gonic/gin；本脚本单独拦 net/http，
# 构成 CI gate 的双门禁（即便 check_layering.sh 被改宽，本脚本仍独立生效）。

set -euo pipefail

# 切到脚本所在目录的上一级（仓库根），确保 go 命令在正确的工作树跑。
cd "$(dirname "$0")/.."

echo "=== check_no_net_http: internal/service/... 不得 import net/http ==="

# Phase 7 07-REVIEW WR-04 fix：分离 go list 失败路径与 grep 命中，fail-closed。
# 原实现 `$(go list ... 2>/dev/null | grep ... || true)` 会把 go list 自身的失败
# （编译错、缺 go.mod、cache stale）一并吞掉，导致 service_with_nethttp 为空 →
# 脚本打印 OK 退出 0。这恰好是 ENG-01 proof-point guard 应该拦截的条件。
# 现在：go list 失败 → 退出 1 + 打印失败原因；grep 命中 → 退出 1 + 打印违规包；
# 否则才打印 OK 退出 0。
list_out="$(go list -deps ./internal/service/... 2>&1)" || {
    echo "VIOLATION: go list 失败，无法验证 internal/service/... 的依赖图："
    echo "$list_out"
    echo ""
    echo "修复：先解决上述 go list 错误（编译错 / 缺 go.mod / stale cache），再重跑本守卫。"
    echo "      guard 设计为 fail-closed：无法验证时一律拒绝，避免静默放过真实 net/http 引入。"
    exit 1
}
if echo "$list_out" | grep -Eq '^net/http$'; then
    echo "VIOLATION: internal/service/... 引用了被禁止的包："
    echo "$list_out" | grep -E '^net/http$'
    echo ""
    echo "修复：service 层应只通过 handler 注入 actor ctx，不感知 HTTP transport。"
    exit 1
fi
echo "OK: internal/service/... 干净（无 net/http import）"
