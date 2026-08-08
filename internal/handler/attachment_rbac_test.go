package handler

// attachment_rbac_test.go —— 04-03 附件 handler 端到端 RBAC 矩阵 + /uploads JWT 守卫 + 生命周期信封。
//
// 复用 handler_rbac_matrix_test.go 的 newMatrixDB/newMatrixRouter/doReq/userIDByName helper。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newMultipartUpload 构造一个 multipart/form-data 上传请求（field name = "file"）。
func newMultipartUpload(t *testing.T, fileName, contentType string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	hdr := make(map[string][]string)
	hdr["Content-Disposition"] = []string{`form-data; name="file"; filename="` + fileName + `"`}
	hdr["Content-Type"] = []string{contentType}
	part, err := w.CreatePart(hdr)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return body, w.FormDataContentType()
}

// TestRBACMatrixOnAttachments 覆盖 3 角色 × 6 附件端点的状态矩阵。
func TestRBACMatrixOnAttachments(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, testerTok, viewerTok := newMatrixRouter(t, gdb)

	// admin 上传一个附件（用作 GET/DELETE/confirm 的目标）
	body, ct := newMultipartUpload(t, "matrix.pdf", "application/pdf", []byte("%PDF-1.4 matrix"))
	req := httptest.NewRequest("POST", "/api/v1/attachments", body)
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equalf(t, 200, w.Code, "admin upload body=%s", w.Body.String())
	var upEnv struct {
		Code int `json:"code"`
		Data struct {
			ID    uint   `json:"id"`
			State string `json:"state"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &upEnv))
	require.Equal(t, 0, upEnv.Code)
	require.Equal(t, "temp", upEnv.Data.State, "新上传 state=temp")
	attID := upEnv.Data.ID

	// 先 confirm（admin owner）→ confirmed 后全员可见（temp 态仅 owner 可见，D-16 可见性）
	wConfirm := doReq(t, r, "POST", "/api/v1/attachments/confirm", adminTok,
		fmt.Sprintf(`{"attachment_ids":[%d],"biz_type":"material","biz_id":1}`, attID))
	require.Equalf(t, 200, wConfirm.Code, "confirm body=%s", wConfirm.Body.String())

	type tc struct {
		name   string
		method string
		path   string
		body   string
		ct     string
		token  string
		want   int
	}
	cases := []tc{
		// POST /attachments 上传 —— 全员（admin/tester/viewer 均有 attachment:upload）
		{"admin POST /attachments", "POST", "/api/v1/attachments", "", "multipart", adminTok, 200},
		{"tester POST /attachments", "POST", "/api/v1/attachments", "", "multipart", testerTok, 200},
		{"viewer POST /attachments", "POST", "/api/v1/attachments", "", "multipart", viewerTok, 200},
		// GET /attachments/:id —— 全员有 attachment:download（目标已是 confirmed，全员可见）
		{"admin GET /attachments/:id", "GET", fmt.Sprintf("/api/v1/attachments/%d", attID), "", "", adminTok, 200},
		{"tester GET /attachments/:id", "GET", fmt.Sprintf("/api/v1/attachments/%d", attID), "", "", testerTok, 200},
		{"viewer GET /attachments/:id", "GET", fmt.Sprintf("/api/v1/attachments/%d", attID), "", "", viewerTok, 200},
		// POST /attachments/confirm —— 全员（视为 upload 的延续）
		{"admin POST /confirm", "POST", "/api/v1/attachments/confirm",
			fmt.Sprintf(`{"attachment_ids":[%d],"biz_type":"material","biz_id":1}`, attID), "json", adminTok, 200},
		// POST /attachments/gc —— admin only（tester/viewer 403）
		{"admin POST /gc", "POST", "/api/v1/attachments/gc", "", "json", adminTok, 200},
		{"tester POST /gc → 403", "POST", "/api/v1/attachments/gc", "", "json", testerTok, 403},
		{"viewer POST /gc → 403", "POST", "/api/v1/attachments/gc", "", "json", viewerTok, 403},
		// GET /materials/:id/attachments —— 全员
		{"admin GET biz attachments", "GET", "/api/v1/materials/1/attachments", "", "", adminTok, 200},
		{"viewer GET biz attachments", "GET", "/api/v1/materials/1/attachments", "", "", viewerTok, 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var req *http.Request
			if c.ct == "multipart" {
				// 上传用例：构造真实 multipart
				b, mct := newMultipartUpload(t, "m.pdf", "application/pdf", []byte("%PDF-1.4 x"))
				req = httptest.NewRequest(c.method, c.path, b)
				req.Header.Set("Content-Type", mct)
			} else {
				req = httptest.NewRequest(c.method, c.path, bytes.NewBufferString(c.body))
				if c.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
			}
			req.Header.Set("Authorization", "Bearer "+c.token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equalf(t, c.want, w.Code, "name=%s body=%s", c.name, w.Body.String())
		})
	}
}

// TestUploadsRouteRequiresJWT 验证 /uploads/* 路由挂了 JWT 守卫：无 Authorization → 401（不返文件）。
func TestUploadsRouteRequiresJWT(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// 无 Authorization 头 → 401
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/uploads/anything.pdf", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code, "无 Authorization 请求 /uploads/* 必须 401，got body=%s", w.Body.String())

	// 带 admin token 但文件不存在 → 非 401（404 或 403 等，证明 JWT 通过；关键是「不是 401」也「不是文件内容」）
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest("GET", "/uploads/no-such-file.pdf", nil)
	req2.Header.Set("Authorization", "Bearer "+adminTok)
	r.ServeHTTP(w2, req2)
	assert.NotEqual(t, http.StatusUnauthorized, w2.Code, "带 token 应过 JWT 守卫（不再 401），got %d", w2.Code)
}

// TestAttachment_LifecycleEnvelope 完整 lifecycle：upload(temp) → confirm → list biz → gc(0)。
func TestAttachment_LifecycleEnvelope(t *testing.T) {
	gdb := newMatrixDB(t)
	r, _, adminTok, _, _ := newMatrixRouter(t, gdb)

	// 1. 上传 PDF（multipart）→ state=temp
	body, ct := newMultipartUpload(t, "life.pdf", "application/pdf", []byte("%PDF-1.4 lifecycle"))
	req := httptest.NewRequest("POST", "/api/v1/attachments", body)
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equalf(t, 200, w.Code, "upload body=%s", w.Body.String())
	var upEnv struct {
		Code int `json:"code"`
		Data struct {
			ID    uint   `json:"id"`
			State string `json:"state"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &upEnv))
	require.Equal(t, 0, upEnv.Code)
	require.Equal(t, "temp", upEnv.Data.State)
	attID := upEnv.Data.ID

	// 2. confirm → 200 + code==0
	confirmBody := fmt.Sprintf(`{"attachment_ids":[%d],"biz_type":"material","biz_id":1}`, attID)
	w2 := doReq(t, r, "POST", "/api/v1/attachments/confirm", adminTok, confirmBody)
	require.Equalf(t, 200, w2.Code, "confirm body=%s", w2.Body.String())
	var confEnv struct{ Code int `json:"code"` }
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &confEnv))
	assert.Equal(t, 0, confEnv.Code, "confirm envelope code==0")

	// 3. GET /materials/1/attachments → 含该附件 state==confirmed
	w3 := doReq(t, r, "GET", "/api/v1/materials/1/attachments", adminTok, "")
	require.Equal(t, 200, w3.Code)
	var listEnv struct {
		Code int `json:"code"`
		Data struct {
			Items []struct {
				ID    uint   `json:"id"`
				State string `json:"state"`
			} `json:"items"`
			Total int `json:"total"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w3.Body.Bytes(), &listEnv))
	assert.GreaterOrEqual(t, listEnv.Data.Total, 1)
	found := false
	for _, it := range listEnv.Data.Items {
		if it.ID == attID {
			assert.Equal(t, "confirmed", it.State, "确认后附件应 confirmed")
			found = true
		}
	}
	assert.True(t, found, "biz 列表应含刚确认的附件 %d", attID)

	// 4. POST /attachments/gc → deleted==0（无 temp 过期；confirmed 不被回收）
	w4 := doReq(t, r, "POST", "/api/v1/attachments/gc", adminTok, "")
	require.Equal(t, 200, w4.Code)
	var gcEnv struct {
		Code int `json:"code"`
		Data struct {
			Deleted int `json:"deleted"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w4.Body.Bytes(), &gcEnv))
	assert.Equal(t, 0, gcEnv.Data.Deleted, "无 temp 过期，GC 删除 0（confirmed 不回收）")
}
