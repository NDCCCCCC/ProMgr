// Package handler — analytics.go 提供 Phase 7 仪表盘 / 问题库检索的 HTTP 边界（ANLY-01..05）。
//
// 业务逻辑全部委托 internal/service/analytics.Service；本文件只做 query 解析 + service 调用 +
// 信封序列化。与 material.go 同构：每 handler = parse → FromGin → service 调用 → Envelope。
//
// 设计要点（D-08 / 架构不变量 #4）：
//   - 6 个 GET 全只读，无 POST/PUT/DELETE；
//   - 每路由组挂 middleware.JWT + middleware.RequirePerm（双端 RBAC：path-level + service inline）；
//   - service 层零 gin/net/http import（scripts/check_layering.sh + check_no_net_http.sh 守卫）；
//   - query 解析用 parseUintPtr（非法串返 nil，不抛错 —— T-07-10 mitigate）。
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/CPIC/promgr/internal/middleware"
	"github.com/CPIC/promgr/internal/service"
	"github.com/CPIC/promgr/internal/service/analytics"
)

// HandlePareto GET /api/v1/analytics/pareto
//
// @Summary    不良原因帕累托图（柱状 + 累计 % + 80% 标记）
// @Tags       Analytics
// @Security   BearerAuth
// @Produce    json
// @Param      product_id  query     int     false  "产品 ID（筛选用）"
// @Param      batch_id    query     int     false  "批次 ID（筛选用）"
// @Param      time_range  query     string  false  "时间范围：7d/30d/90d/1y/all（默认 all）"
// @Success    200         {object}  Envelope{data=object{points=[]analytics.ParetoPoint}}
// @Failure    403         {object}  APIError
// @Router     /analytics/pareto [get]
func (h *API) HandlePareto(c *gin.Context) {
	productID := parseUintPtr(c.Query("product_id"))
	batchID := parseUintPtr(c.Query("batch_id"))
	since := analytics.ParseTimeRange(c.Query("time_range"))

	a, _ := middleware.FromGin(c)
	points, err := h.Analytics.ParetoByDefect(c.Request.Context(), a,
		analytics.BuildFilter(productID, batchID, since))
	if err != nil {
		writeAnalyticsError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"points": points,
	}})
}

// HandleTrend GET /api/v1/analytics/trend
//
// @Summary    NG 率趋势图（按天聚合）
// @Tags       Analytics
// @Security   BearerAuth
// @Produce    json
// @Param      product_id  query     int     false  "产品 ID（筛选用）"
// @Param      batch_id    query     int     false  "批次 ID（筛选用）"
// @Param      time_range  query     string  false  "时间范围：7d/30d/90d/1y/all（默认 all）"
// @Success    200         {object}  Envelope{data=object{points=[]analytics.TrendPoint}}
// @Failure    403         {object}  APIError
// @Router     /analytics/trend [get]
func (h *API) HandleTrend(c *gin.Context) {
	productID := parseUintPtr(c.Query("product_id"))
	batchID := parseUintPtr(c.Query("batch_id"))
	since := analytics.ParseTimeRange(c.Query("time_range"))

	a, _ := middleware.FromGin(c)
	trend, err := h.Analytics.NGTrend(c.Request.Context(), a,
		analytics.BuildFilter(productID, batchID, since))
	if err != nil {
		writeAnalyticsError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"points": trend,
	}})
}

// HandleFiveMOneE GET /api/v1/analytics/five-m-one-e
//
// @Summary    5M1E 根因分布饼图（仅 is_root=true，always-return-6）
// @Tags       Analytics
// @Security   BearerAuth
// @Produce    json
// @Param      product_id  query     int     false  "产品 ID（筛选用）"
// @Param      batch_id    query     int     false  "批次 ID（筛选用）"
// @Param      time_range  query     string  false  "时间范围：7d/30d/90d/1y/all（默认 all）"
// @Success    200         {object}  Envelope{data=object{items=[]analytics.CauseBucket}}
// @Failure    403         {object}  APIError
// @Router     /analytics/five-m-one-e [get]
func (h *API) HandleFiveMOneE(c *gin.Context) {
	productID := parseUintPtr(c.Query("product_id"))
	batchID := parseUintPtr(c.Query("batch_id"))
	since := analytics.ParseTimeRange(c.Query("time_range"))

	a, _ := middleware.FromGin(c)
	buckets, err := h.Analytics.FiveMOneEDistribution(c.Request.Context(), a,
		analytics.BuildFilter(productID, batchID, since))
	if err != nil {
		writeAnalyticsError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": buckets,
	}})
}

// HandleStage GET /api/v1/analytics/stage
//
// @Summary    工单阶段分布（按 board_columns.is_terminal 分桶，always-return-2）
// @Tags       Analytics
// @Security   BearerAuth
// @Produce    json
// @Param      product_id  query     int     false  "产品 ID（筛选用）"
// @Param      batch_id    query     int     false  "批次 ID（筛选用）"
// @Param      time_range  query     string  false  "时间范围：7d/30d/90d/1y/all（默认 all）"
// @Success    200         {object}  Envelope{data=object{items=[]analytics.StageBucket}}
// @Failure    403         {object}  APIError
// @Router     /analytics/stage [get]
func (h *API) HandleStage(c *gin.Context) {
	productID := parseUintPtr(c.Query("product_id"))
	batchID := parseUintPtr(c.Query("batch_id"))
	since := analytics.ParseTimeRange(c.Query("time_range"))

	a, _ := middleware.FromGin(c)
	buckets, err := h.Analytics.StageDistribution(c.Request.Context(), a,
		analytics.BuildFilter(productID, batchID, since))
	if err != nil {
		writeAnalyticsError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": buckets,
	}})
}

// HandleSearchLibrary GET /api/v1/library/search
//
// @Summary    问题库检索（三列 OR LIKE %kw%，Limit 50）
// @Tags       Library
// @Security   BearerAuth
// @Produce    json
// @Param      kw          query     string  false  "关键字（defect_code / root_causes_json / pca_summary 三列 OR LIKE）"
// @Param      product_id  query     int     false  "产品 ID（筛选用）"
// @Param      batch_id    query     int     false  "批次 ID（筛选用）"
// @Param      time_range  query     string  false  "时间范围：7d/30d/90d/1y/all（默认 all）"
// @Success    200         {object}  Envelope{data=object{items=[]analytics.LibraryEntry,total=int}}
// @Failure    403         {object}  APIError
// @Router     /library/search [get]
func (h *API) HandleSearchLibrary(c *gin.Context) {
	kw := c.Query("kw")
	productID := parseUintPtr(c.Query("product_id"))
	batchID := parseUintPtr(c.Query("batch_id"))
	since := analytics.ParseTimeRange(c.Query("time_range"))

	a, _ := middleware.FromGin(c)
	entries, err := h.Analytics.SearchLibrary(c.Request.Context(), a,
		analytics.BuildFilter(productID, batchID, since), kw)
	if err != nil {
		writeAnalyticsError(c, err)
		return
	}
	c.JSON(http.StatusOK, Envelope{Code: 0, Message: "ok", Data: gin.H{
		"items": entries,
		"total": len(entries),
	}})
}

// writeAnalyticsError 把 service 错误翻译成统一信封（D-16 业务错误 HTTP 200 + code≠0）。
//
// 错误映射（mirror writeMaterialError）：
//   - ErrForbidden              → HTTP 403
//   - ErrValidation             → envelope code=10003
//   - analytics.ErrAnalyticsEmpty       → envelope code=10075（reserved；当前 service
//                                         按 D-12 契约对空集聚合返 []T{}，本分支为未来
//                                         「dashboard health-check」类端点预留）
//   - analytics.ErrLibrarySearchFailed  → envelope code=10076（analytics 子域所有 DB
//                                         异常统一映射；service.go 5 个方法在 DB 错误
//                                         时构造 BusinessError{Code: CodeLibrarySearchFailed}）
//   - 其它                       → HTTP 500
func writeAnalyticsError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		HTTPError(c, http.StatusForbidden, "无权限")
	case errors.Is(err, service.ErrValidation):
		Fail(c, service.CodeValidation, err.Error())
	case errors.Is(err, analytics.ErrAnalyticsEmpty):
		Fail(c, analytics.CodeAnalyticsEmpty, err.Error())
	case errors.Is(err, analytics.ErrLibrarySearchFailed):
		Fail(c, analytics.CodeLibrarySearchFailed, err.Error())
	default:
		HTTPError(c, http.StatusInternalServerError, "internal error")
	}
}

// parseUintPtr 把 query string 解析为 *uint。空串 / 非法串 → nil（不抛错）。
//
// 用于可选 query 参数（product_id / batch_id）：非法值不加 filter，等同于「不筛选该维度」。
// 安全（T-07-10 mitigate）：service 收 *uint 强类型，无 SQL 注入面。
func parseUintPtr(s string) *uint {
	if s == "" {
		return nil
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return nil
	}
	u := uint(n)
	return &u
}
