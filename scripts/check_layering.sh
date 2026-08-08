#!/usr/bin/env bash
# scripts/check_layering.sh —— 架构不变量 #6 的编译期守卫：
# internal/service/... 不得 import gin-gonic/gin 或 net/http。
#
# 用法：bash scripts/check_layering.sh
# 退出码：0=OK，1=违规。
#
# 原理：go list -deps 递归展开到全部依赖。
#       出现 gin-gonic/gin 或 net/http 即视为 service 越界。
#
# 同时检查 internal/db/... 不得 import gin（这是另一条轻约束）。

set -euo pipefail

# 切到脚本所在目录的上一级（仓库根），确保 go 命令在正确的工作树跑。
cd "$(dirname "$0")/.."

fail=0

echo "=== check_layering: internal/service/... 不得 import gin/net/http ==="
service_with_gin="$(go list -deps ./internal/service/... 2>/dev/null | grep -E 'gin-gonic/gin$|^net/http$' || true)"
if [[ -n "$service_with_gin" ]]; then
    echo "VIOLATION: internal/service/... 引用了被禁止的包："
    echo "$service_with_gin"
    fail=1
else
    echo "OK: internal/service/... 干净"
fi

echo "=== check_layering: internal/db/... 不得 import gin（DB 是 transport-agnostic）==="
db_with_gin="$(go list -deps ./internal/db/... 2>/dev/null | grep -E 'gin-gonic/gin$' || true)"
if [[ -n "$db_with_gin" ]]; then
    echo "VIOLATION: internal/db/... 引用了 gin："
    echo "$db_with_gin"
    fail=1
else
    echo "OK: internal/db/... 干净"
fi

echo "=== check_layering: internal/model/... 不得 import gin/bcrypt ==="
model_with_forbidden="$(go list -deps ./internal/model/... 2>/dev/null | grep -E 'gin-gonic/gin$|golang\.org/x/crypto/bcrypt$' || true)"
if [[ -n "$model_with_forbidden" ]]; then
    echo "VIOLATION: internal/model/... 引用了被禁止的包："
    echo "$model_with_forbidden"
    fail=1
else
    echo "OK: internal/model/... 干净"
fi

if [[ "$fail" -ne 0 ]]; then
    echo "FAIL layering checks"
    exit 1
fi

echo "PASS layering checks"
