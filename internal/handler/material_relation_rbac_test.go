package handler

// material_relation_rbac_test.go —— 04-02 物料关系 handler 端到端 RBAC 矩阵 + 业务错误信封 +
// single-primary 不变量 + 列方案 ownership handler 端到端。
//
// 复用 handler_rbac_matrix_test.go 的 newMatrixDB/newMatrixRouter/doReq/userIDByName helper。

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
)

// TestRBACMatrixOnMaterialRelations 覆盖 3 角色 × 6 新端点的状态矩阵。
func TestRBACMatrixOnMaterialRelations(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)

	// 为 POST alts 准备独立目标物料（避免与种子 alt 冲突 / 成环）
	altA := &model.Material{Code: "T-MTX-ALT-A", Name: "矩阵替代A", Lifecycle: model.LifecycleMassProduction}
	altB := &model.Material{Code: "T-MTX-ALT-B", Name: "矩阵替代B", Lifecycle: model.LifecycleMassProduction}
	altC := &model.Material{Code: "T-MTX-ALT-C", Name: "矩阵替代C", Lifecycle: model.LifecycleMassProduction}
	require.NoError(t, gdb.Create(altA).Error)
	require.NoError(t, gdb.Create(altB).Error)
	require.NoError(t, gdb.Create(altC).Error)

	// 为 DELETE /alts/:id 准备一条 alt（admin 删；tester/viewer 被路径层 PermMaterialDelete 拦）
	delAlt := &model.MaterialAlt{MaterialID: 1, AltMaterialID: altA.ID, AltType: model.AltTypeFull, Verified: true}
	// 注意：material 1 已可能有 seed alt 到 altA？altA 是新建唯一 code，不会与种子冲突。
	// 但 (1, altA.ID) 可能与下面 admin POST alts 用的 (1, altA) 重复 → 用独立物料构造 DELETE 目标。
	delDst := &model.Material{Code: "T-MTX-DEL-DST", Name: "删替代目标", Lifecycle: model.LifecycleMassProduction}
	require.NoError(t, gdb.Create(delDst).Error)
	delAlt = &model.MaterialAlt{MaterialID: 1, AltMaterialID: delDst.ID, AltType: model.AltTypeFull, Verified: true}
	require.NoError(t, gdb.Create(delAlt).Error)

	// 物料 1 的现有 supplier_id（PUT suppliers/:sid 用）
	var ms1 model.MaterialSupplier
	require.NoError(t, gdb.Where("material_id = ?", 1).First(&ms1).Error)
	sid := ms1.SupplierID

	type tc struct {
		name   string
		method string
		path   string
		body   string
		token  string
		want   int
	}
	cases := []tc{
		// GET /materials/:id/suppliers —— 全员 200
		{"admin GET suppliers", "GET", "/api/v1/materials/1/suppliers", "", adminTok, 200},
		{"tester GET suppliers", "GET", "/api/v1/materials/1/suppliers", "", testerTok, 200},
		{"viewer GET suppliers", "GET", "/api/v1/materials/1/suppliers", "", viewerTok, 200},
		// PUT /materials/:id/suppliers/:sid —— admin/tester 200；viewer 403
		{"admin PUT suppliers", "PUT", fmt.Sprintf("/api/v1/materials/1/suppliers/%d", sid), `{"is_primary":true}`, adminTok, 200},
		{"tester PUT suppliers", "PUT", fmt.Sprintf("/api/v1/materials/1/suppliers/%d", sid), `{"lead_time":30}`, testerTok, 200},
		{"viewer PUT suppliers → 403", "PUT", fmt.Sprintf("/api/v1/materials/1/suppliers/%d", sid), `{"lead_time":30}`, viewerTok, 403},
		// GET /materials/:id/alts —— 全员 200
		{"admin GET alts", "GET", "/api/v1/materials/1/alts", "", adminTok, 200},
		{"viewer GET alts", "GET", "/api/v1/materials/1/alts", "", viewerTok, 200},
		// POST /materials/:id/alts —— admin/tester 200；viewer 403
		{"admin POST alts", "POST", "/api/v1/materials/1/alts", fmt.Sprintf(`{"alt_material_id":%d,"alt_type":"full"}`, altA.ID), adminTok, 200},
		{"tester POST alts", "POST", "/api/v1/materials/1/alts", fmt.Sprintf(`{"alt_material_id":%d,"alt_type":"full"}`, altB.ID), testerTok, 200},
		{"viewer POST alts → 403", "POST", "/api/v1/materials/1/alts", fmt.Sprintf(`{"alt_material_id":%d,"alt_type":"full"}`, altC.ID), viewerTok, 403},
		// DELETE /alts/:id —— admin 200；tester/viewer 403（PermMaterialDelete admin only）
		{"admin DELETE alts", "DELETE", fmt.Sprintf("/api/v1/alts/%d", delAlt.ID), "", adminTok, 200},
		{"tester DELETE alts → 403", "DELETE", fmt.Sprintf("/api/v1/alts/%d", delAlt.ID), "", testerTok, 403},
		{"viewer DELETE alts → 403", "DELETE", fmt.Sprintf("/api/v1/alts/%d", delAlt.ID), "", viewerTok, 403},
		// GET /materials/:id/graph —— 全员 200
		{"admin GET graph", "GET", "/api/v1/materials/1/graph?depth=2", "", adminTok, 200},
		{"tester GET graph", "GET", "/api/v1/materials/1/graph?depth=2", "", testerTok, 200},
		{"viewer GET graph", "GET", "/api/v1/materials/1/graph?depth=2", "", viewerTok, 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := doReq(t, r, c.method, c.path, c.token, c.body)
			assert.Equalf(t, c.want, w.Code, "body=%s", w.Body.String())
		})
	}
}

// TestMaterialRelation_BusinessErrorEnvelope 验证业务错误信封（D-16，HTTP 200 + code≠0）：
// POST alts 成环 → code=10032；GET graph >50 节点 → code=10033。
func TestMaterialRelation_BusinessErrorEnvelope(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// 先建一对 src→dst（用独立物料避免与种子冲突）
	src := &model.Material{Code: "T-ENV-SRC", Name: "信封源", Lifecycle: model.LifecycleMassProduction}
	dst := &model.Material{Code: "T-ENV-DST", Name: "信封目标", Lifecycle: model.LifecycleMassProduction}
	require.NoError(t, gdb.Create(src).Error)
	require.NoError(t, gdb.Create(dst).Error)

	// 正向 src→dst 成功
	w := doReq(t, r, "POST", fmt.Sprintf("/api/v1/materials/%d/alts", src.ID),
		adminTok, fmt.Sprintf(`{"alt_material_id":%d,"alt_type":"full"}`, dst.ID))
	require.Equal(t, 200, w.Code, "正向建关系 body=%s", w.Body.String())

	// 反向 dst→src → 成环 → code=10032
	w2 := doReq(t, r, "POST", fmt.Sprintf("/api/v1/materials/%d/alts", dst.ID),
		adminTok, fmt.Sprintf(`{"alt_material_id":%d,"alt_type":"full"}`, src.ID))
	require.Equal(t, 200, w2.Code, "成环仍走 HTTP 200 信封 body=%s", w2.Body.String())
	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &env))
	assert.Equal(t, 10032, env.Code, "成环 → CodeAltCycle=10032")
	assert.Contains(t, env.Message, "循环")

	// 图谱 >50 节点 → code=10033
	center := &model.Material{Code: "T-ENV-BIG-CENTER", Name: "超大中心", Lifecycle: model.LifecycleMassProduction}
	require.NoError(t, gdb.Create(center).Error)
	for i := 0; i < 51; i++ {
		ai := &model.Material{Code: fmt.Sprintf("T-ENV-BIG-A-%d", i), Name: "超大邻", Lifecycle: model.LifecycleMassProduction}
		require.NoError(t, gdb.Create(ai).Error)
		alt := &model.MaterialAlt{MaterialID: center.ID, AltMaterialID: ai.ID, AltType: model.AltTypeFull, Verified: true}
		require.NoError(t, gdb.Create(alt).Error)
	}
	w3 := doReq(t, r, "GET", fmt.Sprintf("/api/v1/materials/%d/graph?depth=2", center.ID), adminTok, "")
	require.Equal(t, 200, w3.Code)
	var env3 struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w3.Body.Bytes(), &env3))
	assert.Equal(t, 10033, env3.Code, ">50 节点 → CodeGraphTooLarge=10033")
}

// TestMaterialRelation_SupplierSinglePrimaryViaHTTP 验证 single-primary 不变量（handler 端到端）。
func TestMaterialRelation_SupplierSinglePrimaryViaHTTP(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// 给物料 1 加一个非主供关系（种子已给一个主供）
	extra := &model.Supplier{Code: "T-SINGLE-EXTRA", Name: "单主供额外供", IsAVL: true, QualityRank: "A"}
	require.NoError(t, gdb.Create(extra).Error)
	ms2 := &model.MaterialSupplier{MaterialID: 1, SupplierID: extra.ID, IsPrimary: false, LeadTime: 21, MOQ: 500}
	require.NoError(t, gdb.Create(ms2).Error)

	// PUT 置额外供为主供
	w := doReq(t, r, "PUT", fmt.Sprintf("/api/v1/materials/1/suppliers/%d", extra.ID),
		adminTok, `{"is_primary":true}`)
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())

	// GET → 仅一行 is_primary==true，且为 extra
	w2 := doReq(t, r, "GET", "/api/v1/materials/1/suppliers", adminTok, "")
	require.Equal(t, 200, w2.Code)
	var env struct {
		Data struct {
			Items []map[string]interface{} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &env))
	primaryCount := 0
	primarySID := uint(0)
	for _, it := range env.Data.Items {
		if ip, ok := it["is_primary"].(bool); ok && ip {
			primaryCount++
			if v, ok := it["supplier_id"].(float64); ok {
				primarySID = uint(v)
			}
		}
	}
	assert.Equal(t, 1, primaryCount, "single-primary 不变量：仅一行 is_primary==true")
	assert.Equal(t, extra.ID, primarySID, "主供已切到 extra")
}

// TestColumnSchemeOwnershipHandlerEnforced 验证列方案 ownership（admin 不豁免）handler 端到端。
//
// 注：04-01 writeColumnSchemeError 把 ErrForbidden 映射为 HTTP 403（与全仓 ErrForbidden→403 一致），
// 故 admin 删他人方案 → HTTP 403（非 plan 草述的 200+code=10002）。安全属性（admin 被拦）一致。
func TestColumnSchemeOwnershipHandlerEnforced(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, _ := newMatrixRouter(t, gdb)

	// tester1 建方案
	w := doReq(t, r, "POST", "/api/v1/users/me/column-schemes",
		testerTok, `{"name":"t1scheme","columns_json":"[]"}`)
	require.Equal(t, 200, w.Code, "tester1 建方案 body=%s", w.Body.String())
	var env struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	schemeID, ok := env.Data["id"].(float64)
	require.True(t, ok, "建方案返回 id")

	// admin 删 tester1 的方案 → 403（ownership，admin 不豁免）
	w2 := doReq(t, r, "DELETE", fmt.Sprintf("/api/v1/users/me/column-schemes/%d", int(schemeID)), adminTok, "")
	assert.Equal(t, 403, w2.Code, "admin 删他人列方案 → 403（admin 不豁免 ownership）body=%s", w2.Body.String())

	// tester1 删自己的方案 → 200（owner 可删）
	w3 := doReq(t, r, "DELETE", fmt.Sprintf("/api/v1/users/me/column-schemes/%d", int(schemeID)), testerTok, "")
	assert.Equal(t, 200, w3.Code, "tester1 删本人方案 → 200 body=%s", w3.Body.String())
}
