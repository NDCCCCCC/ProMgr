// rbac_test.go —— JWT + RequirePerm 三角色矩阵单测。
package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/auth"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "file::memory:?cache=shared&_pragma=foreign_keys(on)"
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(gdb))
	_, err = db.SeedIfEmpty(gdb)
	require.NoError(t, err)
	return gdb
}

func TestRequirePermMiddleware(t *testing.T) {
	gdb := newTestDB(t)
	InvalidateCache()
	require.NoError(t, LoadActorCache(gdb))

	svc := auth.NewService(gdb, []byte("test-secret"))

	r := gin.New()
	r.Use(Recovery(), RequestID())
	v1 := r.Group("/api/v1")
	v1.GET("/me", JWT(svc), RequirePerm(model.PermUserRead), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	v1.POST("/items", JWT(svc), RequirePerm(model.PermProductWrite), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// 给 3 个角色发 token
	adminTok, _ := svc.IssueToken(userIDByUsername(t, gdb, "admin"), model.RoleAdmin)
	testerTok, _ := svc.IssueToken(userIDByUsername(t, gdb, "tester1"), model.RoleTester)
	viewerTok, _ := svc.IssueToken(userIDByUsername(t, gdb, "viewer"), model.RoleViewer)

	cases := []struct {
		name   string
		token  string
		method string
		path   string
		want   int
	}{
		{"anon GET /me", "", "GET", "/api/v1/me", 401},
		{"anon POST /items", "", "POST", "/api/v1/items", 401},
		{"admin POST /items", adminTok, "POST", "/api/v1/items", 200},
		{"admin GET /me", adminTok, "GET", "/api/v1/me", 200},
		{"tester POST /items", testerTok, "POST", "/api/v1/items", 200},
		{"viewer POST /items", viewerTok, "POST", "/api/v1/items", 403},
		{"tester GET /me", testerTok, "GET", "/api/v1/me", 200},
		{"viewer GET /me", viewerTok, "GET", "/api/v1/me", 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString("{}"))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			r.ServeHTTP(w, req)
			require.Equal(t, tc.want, w.Code, "body=%s", w.Body.String())
		})
	}
}

func TestJWTMiddleware(t *testing.T) {
	gdb := newTestDB(t)
	InvalidateCache()
	require.NoError(t, LoadActorCache(gdb))
	svc := auth.NewService(gdb, []byte("test-secret"))

	r := gin.New()
	r.Use(Recovery())
	r.GET("/x", JWT(svc), func(c *gin.Context) {
		a, ok := FromGin(c)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"err": "no actor"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"uid": a.UserID})
	})

	// 缺 Bearer
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	r.ServeHTTP(w, req)
	require.Equal(t, 401, w.Code)

	// Bearer 但格式错
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Token foo")
	r.ServeHTTP(w, req)
	require.Equal(t, 401, w.Code)

	// 过期 token
	expSvc := &auth.Service{DB: gdb, Secret: []byte("test-secret"), TokenTTL: -time.Minute}
	expTok, _ := expSvc.IssueToken(1, model.RoleAdmin)
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Bearer "+expTok)
	r.ServeHTTP(w, req)
	require.Equal(t, 401, w.Code)

	// 合法 token
	tok, _ := svc.IssueToken(userIDByUsername(t, gdb, "admin"), model.RoleAdmin)
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.NotZero(t, body["uid"])
}

// userIDByUsername 通过 username 反查 user_id（测试 helper）。
func userIDByUsername(t *testing.T, db *gorm.DB, username string) uint {
	t.Helper()
	var u model.User
	require.NoError(t, db.Where("username = ?", username).First(&u).Error)
	return u.ID
}