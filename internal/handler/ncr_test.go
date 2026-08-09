package handler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/ncr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNcrStaticRoutePriority confirms GET /ncrs/:id/team resolves to the team
// handler and not to the steps/:step handler (Pitfall #7 mitigation).
func TestNcrStaticRoutePriority(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error)

	w := doReq(t, r, "GET", fmt.Sprintf("/api/v1/ncrs/%d/team", n.ID), adminTok, "")
	require.Equal(t, 200, w.Code, "/team route should resolve to HandleListTeam, got: %s", w.Body.String())
	var env struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, 0, env.Code)
}

// TestNcrCloseAdminOnly exercises the admin-only path-level perm for /close.
func TestNcrCloseAdminOnly(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, _ := newMatrixRouter(t, gdb)
	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-002").First(&n).Error)

	body := `{"conclusion":"first"}`
	wAdmin := doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/close", n.ID), adminTok, body)
	require.Equal(t, 200, wAdmin.Code, "admin close body=%s", wAdmin.Body.String())

	var n2 model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n2).Error)
	wTester := doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/close", n2.ID), testerTok, body)
	require.Equal(t, 403, wTester.Code, "tester close must 403; got %d", wTester.Code)
}

// TestNcrFishboneTooLargeViaHTTP exercises the 51st cause through the API.
func TestNcrFishboneTooLargeViaHTTP(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)
	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error)

	categories := []model.CauseCategory{
		model.CauseCategoryMan, model.CauseCategoryMachine, model.CauseCategoryMaterial,
		model.CauseCategoryMethod, model.CauseCategoryMeasurement, model.CauseCategoryEnvironment,
	}
	for i := 0; i < ncr.FishboneMaxNodes; i++ {
		require.NoError(t, gdb.Create(&model.NcrCause{
			NcrID: n.ID, Category: categories[i%len(categories)], Content: fmt.Sprintf("c%d", i), Level: 1,
		}).Error)
	}

	body := `{"category":"machine","content":"overflow"}`
	w := doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/causes", n.ID), adminTok, body)
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
	var env struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, ncr.CodeNcrFishboneTooLarge, env.Code)
}

// TestDeleteCauseWithChildrenViaHTTP verifies the 10060 envelope over HTTP.
func TestDeleteCauseWithChildrenViaHTTP(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)
	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error)

	parent := model.NcrCause{NcrID: n.ID, Category: model.CauseCategoryMachine, Content: "p", Level: 1}
	require.NoError(t, gdb.Create(&parent).Error)
	child := model.NcrCause{NcrID: n.ID, Category: model.CauseCategoryMachine, Content: "c", Level: 2, ParentID: &parent.ID}
	require.NoError(t, gdb.Create(&child).Error)

	w := doReq(t, r, "DELETE", fmt.Sprintf("/api/v1/ncrs/%d/causes/%d", n.ID, parent.ID), adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
	var env struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, ncr.CodeNcrCauseHasChildren, env.Code)
}

// TestNcrLifecycle walks the end-to-end happy path.
//
// Note: Close() flips status → closed and then runs SinkToLibrary in a separate
// transaction. To satisfy SinkToLibrary preconditions (≥1 root cause, ≥1 ICA
// scope), we add the cause + ICA rows before close. The NCR starts at "open"
// but the lifecycle drives it forward to "pending_disposition" via admin-only
// transitions (status is the trigger for SinkToLibrary when close happens).
func TestNcrLifecycle(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error)

	w := doReq(t, r, "GET", "/api/v1/ncrs", adminTok, "")
	require.Equal(t, 200, w.Code)

	w = doReq(t, r, "GET", fmt.Sprintf("/api/v1/ncrs/%d/team", n.ID), adminTok, "")
	require.Equal(t, 200, w.Code)

	// Add a cause + mark it root before any state machine moves.
	w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/causes", n.ID), adminTok,
		`{"category":"machine","content":"主轴磨损"}`)
	require.Equal(t, 200, w.Code)
	var causes []model.NcrCause
	require.NoError(t, gdb.Where("ncr_id = ?", n.ID).Order("id").Find(&causes).Error)
	require.NotEmpty(t, causes)
	w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/causes/%d/toggle-root", n.ID, causes[0].ID), adminTok, "")
	require.Equal(t, 200, w.Code)

	// Add ICA scopes for the three required segments.
	for _, seg := range []string{"stock", "wip", "shipped"} {
		body := fmt.Sprintf(`{"segment":"%s","qty":1,"action":"rework","effective_at":"2026-08-09T10:00:00Z"}`, seg)
		w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/ica-scopes", n.ID), adminTok, body)
		require.Equal(t, 200, w.Code, "ica %s body=%s", seg, w.Body.String())
	}

	// Drive status forward to closed via admin transitions.
	body := `{"to_status":"containment","reason":""}`
	w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/transition", n.ID), adminTok, body)
	require.Equal(t, 200, w.Code, "transition body=%s", w.Body.String())
	for _, status := range []string{"investigation", "pending_disposition"} {
		body = fmt.Sprintf(`{"to_status":"%s","reason":""}`, status)
		w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/transition", n.ID), adminTok, body)
		require.Equal(t, 200, w.Code, "transition %s body=%s", status, w.Body.String())
	}

	// Approve (D3 sign → corrective)
	approveBody := `{"disposition":"rework","sign_note":"评"}`
	w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/approve", n.ID), adminTok, approveBody)
	require.Equal(t, 200, w.Code, "approve body=%s", w.Body.String())

	// Close → flips status to closed and runs SinkToLibrary.
	closeBody := `{"conclusion":"结案总结"}`
	w = doReq(t, r, "POST", fmt.Sprintf("/api/v1/ncrs/%d/close", n.ID), adminTok, closeBody)
	require.Equal(t, 200, w.Code, "close body=%s", w.Body.String())

	var probCount int64
	gdb.Model(&model.ProblemLibrary{}).Where("ncr_id = ?", n.ID).Count(&probCount)
	assert.EqualValues(t, 1, probCount)
}

// TestRBACMatrixOnNcrs spot-checks the 3 roles across major endpoints.
func TestRBACMatrixOnNcrs(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)
	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error)
	idStr := strconv.FormatUint(uint64(n.ID), 10)

	cases := []struct {
		name, method, path, token, body string
		want                            int
	}{
		{"admin GET /ncrs", "GET", "/api/v1/ncrs", adminTok, "", 200},
		{"tester GET /ncrs", "GET", "/api/v1/ncrs", testerTok, "", 200},
		{"viewer GET /ncrs", "GET", "/api/v1/ncrs", viewerTok, "", 200},
		{"admin GET /ncrs/:id", "GET", "/api/v1/ncrs/" + idStr, adminTok, "", 200},
		{"viewer GET /ncrs/:id", "GET", "/api/v1/ncrs/" + idStr, viewerTok, "", 200},
		{"admin GET /ncrs/:id/team", "GET", "/api/v1/ncrs/" + idStr + "/team", adminTok, "", 200},
		{"tester GET /ncrs/:id/team", "GET", "/api/v1/ncrs/" + idStr + "/team", testerTok, "", 200},
		// WR-07: GET /ncrs/:id/team is a read (PermNcrRead), so a viewer can list
		// the team — it must not 403 on a read-only endpoint.
		{"viewer GET /ncrs/:id/team", "GET", "/api/v1/ncrs/" + idStr + "/team", viewerTok, "", 200},
		{"admin POST /ncrs/:id/transition", "POST", "/api/v1/ncrs/" + idStr + "/transition", adminTok, `{"to_status":"containment"}`, 200},
		{"tester POST /ncrs/:id/transition → 403", "POST", "/api/v1/ncrs/" + idStr + "/transition", testerTok, `{"to_status":"containment"}`, 403},
		{"viewer POST /ncrs/:id/transition → 403", "POST", "/api/v1/ncrs/" + idStr + "/transition", viewerTok, `{"to_status":"containment"}`, 403},
		{"tester POST /ncrs/:id/approve → 403", "POST", "/api/v1/ncrs/" + idStr + "/approve", testerTok, `{"disposition":"rework"}`, 403},
		{"tester POST /ncrs/:id/close → 403", "POST", "/api/v1/ncrs/" + idStr + "/close", testerTok, `{"conclusion":"x"}`, 403},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := doReq(t, r, c.method, c.path, c.token, c.body)
			assert.Equalf(t, c.want, w.Code, "body=%s", w.Body.String())
		})
	}
}

// TestHandoffEndpoint checks the /test-record-items/:id endpoint.
func TestHandoffEndpoint(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)
	var item model.TestRecordItem
	require.NoError(t, gdb.Where("record_id IS NOT NULL").First(&item).Error)

	wAdmin := doReq(t, r, "GET", fmt.Sprintf("/api/v1/test-record-items/%d", item.ID), adminTok, "")
	require.Equal(t, 200, wAdmin.Code, "admin handoff body=%s", wAdmin.Body.String())
	var env struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wAdmin.Body.Bytes(), &env))
	for _, key := range []string{"batch_id", "task_id", "record_id", "item_id", "param_id", "defect_code"} {
		_, ok := env.Data[key]
		assert.Truef(t, ok, "%s must be present", key)
	}

	wTester := doReq(t, r, "GET", fmt.Sprintf("/api/v1/test-record-items/%d", item.ID), testerTok, "")
	require.Equal(t, 200, wTester.Code, "tester should also pass perm gate")

	wViewer := doReq(t, r, "GET", fmt.Sprintf("/api/v1/test-record-items/%d", item.ID), viewerTok, "")
	require.Equal(t, 403, wViewer.Code, "viewer must be 403 (no ncr:write)")
}

// TestDictDefectCategoriesEndpoint checks the /dict/defect-categories endpoint.
func TestDictDefectCategoriesEndpoint(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)
	for _, tok := range []string{adminTok, testerTok, viewerTok} {
		w := doReq(t, r, "GET", "/api/v1/dict/defect-categories", tok, "")
		require.Equalf(t, 200, w.Code, "tok=%s body=%s", tok, w.Body.String())
		var env struct {
			Data map[string]interface{} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
		items, _ := env.Data["items"].([]interface{})
		assert.GreaterOrEqual(t, len(items), 6)
	}
}

// TestNcrAttachmentsEndpoint ensures the attachment listing is biz-scoped.
func TestNcrAttachmentsEndpoint(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)
	var n model.Ncr
	require.NoError(t, gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error)

	adminID := uint(1)
	require.NoError(t, gdb.Create(&model.Attachment{
		BizType: "ncr", BizID: n.ID, FileName: "a.png", StoredPath: "/x.png",
		ContentType: "image/png", SizeBytes: 1, UploadedByID: &adminID,
	}).Error)
	require.NoError(t, gdb.Create(&model.Attachment{
		BizType: "material", BizID: n.ID, FileName: "b.png", StoredPath: "/y.png",
		ContentType: "image/png", SizeBytes: 1, UploadedByID: &adminID,
	}).Error)

	w := doReq(t, r, "GET", fmt.Sprintf("/api/v1/ncrs/%d/attachments", n.ID), adminTok, "")
	require.Equal(t, 200, w.Code, "body=%s", w.Body.String())
	var env struct {
		Data map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	items, _ := env.Data["items"].([]interface{})
	for _, it := range items {
		m := it.(map[string]interface{})
		assert.Equal(t, "ncr", m["biz_type"])
	}
}