// material_smoke_test.go —— Phase 4 物料 + 列方案 handler 烟测（happy path + DSL + RBAC + ownership）。
//
// 完整 RBAC 矩阵 handler 测试属 04-02 VALIDATION；本 plan 仅覆盖 happy path + 关键安全断言。
package handler

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMaterialSmoke_AdminHappyPath 覆盖 admin 五端点 happy path（list 30 / get / create / update / delete）。
func TestMaterialSmoke_AdminHappyPath(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// GET /materials?page=1&page_size=50 → 200 + 30 items（种子）
	w := doReq(t, r, "GET", "/api/v1/materials?page=1&page_size=50", adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
	var env struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, 0, env.Code)
	items := env.Data["items"].([]interface{})
	assert.Len(t, items, 30, "D-20 种子 30 物料")

	// GET /materials/1 → 200
	w = doReq(t, r, "GET", "/api/v1/materials/1", adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())

	// POST /materials → 200 + code 回显
	w = doReq(t, r, "POST", "/api/v1/materials", adminTok,
		`{"code":"R-TEST-01","name":"测试电阻","category":"电阻"}`)
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
	var createEnv struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &createEnv))
	assert.Equal(t, 0, createEnv.Code)
	assert.Equal(t, "R-TEST-01", createEnv.Data["code"])

	// PUT /materials/:id → 200（改名）
	newID := int(createEnv.Data["id"].(float64))
	w = doReq(t, r, "PUT", "/api/v1/materials/"+itoa(newID), adminTok, `{"name":"改后"}`)
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())

	// DELETE /materials/:id → 200
	w = doReq(t, r, "DELETE", "/api/v1/materials/"+itoa(newID), adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
}

// TestMaterialSmoke_DSLListWithExpr 覆盖 DSL 筛选 happy path + DSL 语法错误走业务码信封。
func TestMaterialSmoke_DSLListWithExpr(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// expr=lifecycle=ltb → 200 + 6 items 全 ltb
	w := doReq(t, r, "GET", "/api/v1/materials?expr="+urlencode("lifecycle=ltb"), adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
	var env struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, 0, env.Code)
	items := env.Data["items"].([]interface{})
	assert.Len(t, items, 6, "lifecycle=ltb 应返 6 条")
	for _, raw := range items {
		m := raw.(map[string]interface{})
		assert.Equal(t, "ltb", m["lifecycle"], "命中应为 ltb")
	}

	// expr=未知字段=1 → 200 + code=10030（CodeDSLInvalid，业务错误信封）+ 可读文案
	w = doReq(t, r, "GET", "/api/v1/materials?expr="+urlencode("未知字段=1"), adminTok, "")
	require.Equal(t, 200, w.Code, "DSL 错误走 200 + code≠0")
	var errEnv struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errEnv))
	assert.Equal(t, 10030, errEnv.Code, "CodeDSLInvalid=10030")
	assert.Contains(t, errEnv.Message, "未知字段", "错误文案应含可读提示")
}

// TestMaterialSmoke_ViewerWriteForbidden 覆盖 viewer POST → 403（路径级 RequirePerm 拦下）。
func TestMaterialSmoke_ViewerWriteForbidden(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, _, _, viewerTok := newMatrixRouter(t, gdb)

	// viewer GET → 200（有 material:read）
	w := doReq(t, r, "GET", "/api/v1/materials", viewerTok, "")
	require.Equal(t, 200, w.Code, "viewer GET 应 200")

	// viewer POST → 403
	w = doReq(t, r, "POST", "/api/v1/materials", viewerTok,
		`{"code":"V-NO","name":"不应成功"}`)
	assert.Equal(t, 403, w.Code, "viewer POST 应被路径级 RequirePerm 拦下 → 403")
}

// TestColumnSchemeSmoke_OwnerSaveAndList 覆盖列方案保存 + 列表读取 + ownership（admin 存 admin 读）。
func TestColumnSchemeSmoke_OwnerSaveAndList(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, _ := newMatrixRouter(t, gdb)

	// admin POST 方案 → 200
	w := doReq(t, r, "POST", "/api/v1/users/me/column-schemes", adminTok,
		`{"scope":"material","name":"A","columns_json":"[]","is_default":true}`)
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())

	// admin GET 同 scope → 200 + 含 A
	w = doReq(t, r, "GET", "/api/v1/users/me/column-schemes?scope=material", adminTok, "")
	require.Equal(t, 200, w.Code)
	var env struct {
		Code int `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, 0, env.Code)
	require.NotEmpty(t, env.Data)
	assert.Equal(t, "A", env.Data[0]["name"])

	// tester GET 同 scope → 不应看到 admin 的方案（user-scoped）
	w = doReq(t, r, "GET", "/api/v1/users/me/column-schemes?scope=material", testerTok, "")
	require.Equal(t, 200, w.Code)
	var testerEnv struct {
		Code int `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &testerEnv))
	assert.Empty(t, testerEnv.Data, "tester 不应看到 admin 的方案（user-scoped 隔离）")
}

// itoa 局部整数转字符串（避免引入 strconv 占用 package 级别名）。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// urlencode 极简 percent-encoding（仅 = 与中文字符等需编码的场景）。
func urlencode(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '-' || r == '_' || r == '.' || r == '~' {
			b.WriteRune(r)
		} else {
			// UTF-8 字节 %HH
			for _, byt := range []byte(string(r)) {
				const hex = "0123456789ABCDEF"
				b.WriteByte('%')
				b.WriteByte(hex[byt>>4])
				b.WriteByte(hex[byt&0x0F])
			}
		}
	}
	return b.String()
}
