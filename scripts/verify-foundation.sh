#!/usr/bin/env bash
# scripts/verify-foundation.sh —— Phase 1 端到端冒烟脚本
#
# 01-02 交付物；01-03 Task 3 直接复用。
# 跑通以下五道闸：
#   1. smoke-cgo  —— 依赖链无 cgo SQLite 驱动
#   2. test        —— go test ./... -count=1 全 PASS
#   3. layering    —— scripts/check_layering.sh PASS
#   4. swag        —— swag init 产出 docs/swagger
#   5. build       —— make build（含 web-build + embed）跑通
#   6. cross-build-linux —— linux/amd64 ELF 静态链接
#   7. e2e         —— 启动二进制，curl 验证 /api/* 404 + /login 200 + /auth/login 200 + /swagger 200
#
# 退出码：0=PASS；1=任一闸失败。
set -euo pipefail

# 切到仓库根
cd "$(dirname "$0")/.."
ROOT="$(pwd)"

# 优先用 GNU make（mingw32-make / gmake / make 都接受）
if command -v mingw32-make >/dev/null 2>&1; then
  MAKE="mingw32-make"
elif command -v make >/dev/null 2>&1; then
  MAKE="make"
else
  echo "FAIL: make not found on PATH"
  exit 1
fi

BIN_DIR="$ROOT/bin"
PORT="${PROMGR_PORT:-8090}"
SERVER_BIN="$BIN_DIR/server"

echo "=== Phase 1 verify-foundation ==="
echo "ROOT=$ROOT"
echo "MAKE=$MAKE"
echo "PORT=$PORT"
echo ""

# —— 0. 清理旧产物 ——
echo "[0/7] cleanup ..."
rm -f data.db data.db-shm data.db-wal
rm -f "$SERVER_BIN" "$BIN_DIR/server-linux-amd64"
rm -f docs/swagger/docs.go docs/swagger/swagger.json docs/swagger/swagger.yaml

# 确保 web/dist 至少含占位（embed.go 编译要求目录存在）；
# 下游 web-build 会用真实 SPA 覆盖 index.html + 加 assets/
"$MAKE" ensure-web-dist

# —— 1. smoke-cgo ——
echo "[1/7] smoke-cgo ..."
"$MAKE" smoke-cgo

# —— 2. test ——
echo ""
echo "[2/7] go test ..."
"$MAKE" test

# —— 3. layering ——
echo ""
echo "[3/7] layering ..."
bash scripts/check_layering.sh

# —— 4. swag + web-build + build —— 5 + 6 + 7 链式
echo ""
echo "[4/7] swag ..."
"$MAKE" swag

echo ""
echo "[5/7] web-build ..."
"$MAKE" web-build

echo ""
echo "[6/7] build ..."
"$MAKE" build

# —— 7. e2e curl ———
echo ""
echo "[7/7] e2e curl on :$PORT ..."

# 启动后端（后台）
PROMGR_PORT="$PORT" "$SERVER_BIN" > /tmp/promgr-server.log 2>&1 &
SERVER_PID=$!
echo "  server pid=$SERVER_PID"

cleanup() {
  kill "$SERVER_PID" 2>/dev/null || true
  wait "$SERVER_PID" 2>/dev/null || true
}
trap cleanup EXIT

# 等服务起来
for i in 1 2 3 4 5 6 7 8 9 10; do
  if curl -sf "http://localhost:$PORT/api/v1/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.5
done

fail=0

# (a) /api/v1/nope → 404 JSON 含 NOT_FOUND
echo "  - GET /api/v1/nope (expect 404 JSON NOT_FOUND)"
resp=$(curl -s "http://localhost:$PORT/api/v1/nope")
code=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:$PORT/api/v1/nope")
ct=$(curl -s -o /dev/null -w "%{content_type}" "http://localhost:$PORT/api/v1/nope")
if [[ "$code" != "404" ]]; then echo "    FAIL: expected 404, got $code"; fail=1; fi
if [[ "$resp" != *"NOT_FOUND"* ]]; then echo "    FAIL: body does not contain NOT_FOUND: $resp"; fail=1; fi
if [[ "$ct" != *"application/json"* ]]; then echo "    FAIL: expected JSON content type, got $ct"; fail=1; fi
echo "    OK (code=$code, body=$resp)"

# (b) /login → 200 HTML（含 <div id="app">，非占位）
echo "  - GET /login (expect 200 HTML real SPA)"
login_body=$(curl -s "http://localhost:$PORT/login")
login_code=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:$PORT/login")
if [[ "$login_code" != "200" ]]; then echo "    FAIL: expected 200, got $login_code"; fail=1; fi
if ! grep -q '<div id="app">' <<<"$login_body"; then echo "    FAIL: body missing <div id=\"app\"> — got placeholder?"; fail=1; fi
if grep -qi 'placeholder' <<<"$login_body"; then echo "    FAIL: SPA still placeholder"; fail=1; fi
echo "    OK (contains <div id=\"app\">)"

# (c) /api/v1/auth/login admin/123456 → 200 + token
echo "  - POST /api/v1/auth/login admin/123456"
login_resp=$(curl -s -X POST "http://localhost:$PORT/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123456"}')
token=$(echo "$login_resp" | python -c "import sys,json;print(json.load(sys.stdin)['data']['token'])" 2>/dev/null || echo "")
if [[ -z "$token" ]]; then echo "    FAIL: no token in response: $login_resp"; fail=1; fi
echo "    OK (token len=${#token})"

# (d) /api/v1/me with token → 200 + perms
echo "  - GET /api/v1/me with Bearer token"
me_body=$(curl -s "http://localhost:$PORT/api/v1/me" -H "Authorization: Bearer $token")
perms_len=$(echo "$me_body" | python -c "import sys,json;print(len(json.load(sys.stdin)['data']['perms']))" 2>/dev/null || echo "0")
if [[ "$perms_len" -lt 4 ]]; then echo "    FAIL: expected >=4 perms, got $perms_len: $me_body"; fail=1; fi
echo "    OK (perms=$perms_len)"

# (e) /api/v1/me without token → 401
echo "  - GET /api/v1/me WITHOUT token (expect 401)"
no_auth_code=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:$PORT/api/v1/me")
if [[ "$no_auth_code" != "401" ]]; then echo "    FAIL: expected 401, got $no_auth_code"; fail=1; fi
echo "    OK (code=$no_auth_code)"

# (f) /swagger/index.html → 200
echo "  - GET /swagger/index.html (expect 200)"
swagger_code=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:$PORT/swagger/index.html")
if [[ "$swagger_code" != "200" ]]; then echo "    FAIL: expected 200, got $swagger_code"; fail=1; fi
echo "    OK (code=$swagger_code)"

if [[ "$fail" -ne 0 ]]; then
  echo ""
  echo "FAIL: foundation verification failed"
  exit 1
fi

# —— 8. Product / Batch CRUD 矩阵 + BatchDetail 真实聚合（01-03）——
echo ""
echo "[8/8] Product/Batch RBAC matrix + BatchDetail aggregation ..."

# 取 admin / tester / viewer 三个 token
admin_tok=$(echo "$login_resp" | python -c "import sys,json;print(json.load(sys.stdin)['data']['token'])")
tester_resp=$(curl -s -X POST "http://localhost:$PORT/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username":"tester1","password":"123456"}')
tester_tok=$(echo "$tester_resp" | python -c "import sys,json;print(json.load(sys.stdin)['data']['token'])")
viewer_resp=$(curl -s -X POST "http://localhost:$PORT/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username":"viewer","password":"123456"}')
viewer_tok=$(echo "$viewer_resp" | python -c "import sys,json;print(json.load(sys.stdin)['data']['token'])")

# (a) admin 创建产品 → 200
echo "  - admin POST /products"
admin_create=$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost:$PORT/api/v1/products" \
  -H "Authorization: Bearer $admin_tok" -H "Content-Type: application/json" \
  -d '{"code":"PRD999","name":"Test","category":"A"}')
if [[ "$admin_create" != "200" ]]; then echo "    FAIL: admin POST /products expected 200, got $admin_create"; fail=1; fi
echo "    OK (code=$admin_create)"

# (b) tester 创建产品 → 200（tester 有 product:write）
echo "  - tester POST /products"
tester_create=$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost:$PORT/api/v1/products" \
  -H "Authorization: Bearer $tester_tok" -H "Content-Type: application/json" \
  -d '{"code":"PRD-T1","name":"t1","category":"A"}')
if [[ "$tester_create" != "200" ]]; then echo "    FAIL: tester POST /products expected 200, got $tester_create"; fail=1; fi
echo "    OK (code=$tester_create)"

# (c) viewer 创建产品 → 403
echo "  - viewer POST /products (expect 403)"
viewer_create=$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost:$PORT/api/v1/products" \
  -H "Authorization: Bearer $viewer_tok" -H "Content-Type: application/json" \
  -d '{"code":"PRD-V","name":"v","category":"A"}')
if [[ "$viewer_create" != "403" ]]; then echo "    FAIL: viewer POST /products expected 403, got $viewer_create"; fail=1; fi
echo "    OK (code=$viewer_create)"

# (d) admin 列出产品，含 PRJ001
echo "  - admin GET /products (should include seed PRJ001)"
list_resp=$(curl -s "http://localhost:$PORT/api/v1/products" -H "Authorization: Bearer $admin_tok")
prj001_id=$(echo "$list_resp" | python -c "
import sys, json
data = json.load(sys.stdin)
items = data.get('data', {}).get('items', [])
for it in items:
    if it.get('code') == 'PRJ001':
        print(it['id'])
        break
" 2>/dev/null || echo "")
if [[ -z "$prj001_id" ]]; then echo "    FAIL: PRJ001 not in list: $list_resp"; fail=1; fi
echo "    OK (PRJ001.id=$prj001_id)"

# (e) admin 列出 PRJ001 下批次，取 PRJ001-EVT-01
batch_list=$(curl -s "http://localhost:$PORT/api/v1/batches?product_id=$prj001_id&stage=EVT" \
  -H "Authorization: Bearer $admin_tok")
demo_id=$(echo "$batch_list" | python -c "
import sys, json
data = json.load(sys.stdin)
items = data.get('data', {}).get('items', [])
for it in items:
    if it.get('code') == 'PRJ001-EVT-01':
        print(it['id'])
        break
" 2>/dev/null || echo "")
if [[ -z "$demo_id" ]]; then echo "    FAIL: PRJ001-EVT-01 not found: $batch_list"; fail=1; fi
echo "    OK (demo_batch.id=$demo_id)"

# (f) BatchDetail 真实聚合：tasks=8（**非** 0）
echo "  - GET /batches/$demo_id/detail (counts.tasks must be 8, NOT 0)"
detail=$(curl -s "http://localhost:$PORT/api/v1/batches/$demo_id/detail" \
  -H "Authorization: Bearer $admin_tok")
tasks=$(echo "$detail" | python -c "
import sys, json
data = json.load(sys.stdin)
print(data.get('data', {}).get('counts', {}).get('tasks', -1))
" 2>/dev/null || echo "-1")
if [[ "$tasks" != "8" ]]; then echo "    FAIL: expected counts.tasks=8, got $tasks. detail=$detail"; fail=1; fi
echo "    OK (counts.tasks=$tasks)"

# (g) viewer 调 BatchDetail → 200 + 仍能看
echo "  - viewer GET /batches/$demo_id/detail"
viewer_detail=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:$PORT/api/v1/batches/$demo_id/detail" \
  -H "Authorization: Bearer $viewer_tok")
if [[ "$viewer_detail" != "200" ]]; then echo "    FAIL: viewer batch detail expected 200, got $viewer_detail"; fail=1; fi
echo "    OK (code=$viewer_detail)"

# (h) 停用产品 → 200
echo "  - admin POST /products/$prj001_id/deactivate"
deact=$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost:$PORT/api/v1/products/$prj001_id/deactivate" \
  -H "Authorization: Bearer $admin_tok")
if [[ "$deact" != "200" ]]; then echo "    FAIL: deactivate expected 200, got $deact"; fail=1; fi
echo "    OK (code=$deact)"

# (i) tester 调 deactivate → 403
echo "  - tester POST /products/$prj001_id/deactivate (expect 403)"
tester_deact=$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost:$PORT/api/v1/products/$prj001_id/deactivate" \
  -H "Authorization: Bearer $tester_tok")
if [[ "$tester_deact" != "403" ]]; then echo "    FAIL: tester deactivate expected 403, got $tester_deact"; fail=1; fi
echo "    OK (code=$tester_deact)"

# (j) 在已停用产品下创建批次 → 200 + envelope code=10010 (PRODUCT_INACTIVE)
echo "  - admin POST /batches on inactive product (expect 200 + envelope code=10010)"
inactive_resp=$(curl -s -X POST "http://localhost:$PORT/api/v1/batches" \
  -H "Authorization: Bearer $admin_tok" -H "Content-Type: application/json" \
  -d "{\"product_id\":$prj001_id,\"name\":\"after_deactivate\",\"stage\":\"EVT\"}")
inactive_code=$(echo "$inactive_resp" | python -c "import sys,json;print(json.load(sys.stdin).get('code', -1))" 2>/dev/null || echo "-1")
if [[ "$inactive_code" != "10010" ]]; then echo "    FAIL: expected envelope code=10010, got $inactive_code. resp=$inactive_resp"; fail=1; fi
echo "    OK (envelope code=$inactive_code = PRODUCT_INACTIVE)"

if [[ "$fail" -ne 0 ]]; then
  echo ""
  echo "FAIL: foundation verification failed"
  exit 1
fi

echo ""
echo "✓ foundation verification passed"