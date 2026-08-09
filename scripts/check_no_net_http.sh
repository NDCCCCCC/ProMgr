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
service_with_nethttp="$(go list -deps ./internal/service/... 2>/dev/null | grep -E '^net/http$' || true)"
if [[ -n "$service_with_nethttp" ]]; then
    echo "VIOLATION: internal/service/... 引用了被禁止的包："
    echo "$service_with_nethttp"
    echo ""
    echo "修复：service 层应只通过 handler 注入 actor ctx，不感知 HTTP transport。"
    exit 1
fi
echo "OK: internal/service/... 干净（无 net/http import）"
