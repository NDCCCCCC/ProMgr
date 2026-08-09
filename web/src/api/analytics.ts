// Analytics API 客户端封装（Phase 7 07-03 Task 1）。
//
// 与后端 internal/handler/analytics.go 的 5 个 GET endpoint 一一对应；字段类型严格
// 对齐 analytics service DTO（snake_case，由 service.go json tag 保证）。复用 http.ts
// 的 axios envelope + Bearer interceptor + 非 0 code toast 拦截器。
import http, { type ApiEnvelope } from './http'
import type {
  AnalyticsFilter,
  ParetoPoint,
  TrendPoint,
  CauseBucket,
  StageBucket,
  LibraryEntry,
} from '@/types/analytics'

/**
 * filterToParams —— 把 AnalyticsFilter 翻译为 axios query params。
 *
 * - time_range 始终发送（后端 ParseTimeRange default = nil 等价 "all"）；
 * - product_id / batch_id 仅在非 null 时发送（避免 axios 把 null 序列化为字符串 "null"）。
 */
function filterToParams(filter: AnalyticsFilter): Record<string, string | number> {
  const p: Record<string, string | number> = { time_range: filter.time_range }
  if (filter.product_id !== null) p.product_id = filter.product_id
  if (filter.batch_id !== null) p.batch_id = filter.batch_id
  return p
}

// —— 4 聚合图（D-01：顶部全局筛选驱动）——

/** GET /api/v1/analytics/pareto —— 不良原因帕累托（柱状 + 累计 % + 80% 标记）。 */
export function getPareto(params: AnalyticsFilter): Promise<ApiEnvelope<{ points: ParetoPoint[] }>> {
  return http
    .get<ApiEnvelope<{ points: ParetoPoint[] }>>('/analytics/pareto', { params: filterToParams(params) })
    .then((r) => r.data)
}

/** GET /api/v1/analytics/trend —— NG 率按天趋势（D-01 全局筛选驱动）。 */
export function getTrend(params: AnalyticsFilter): Promise<ApiEnvelope<{ points: TrendPoint[] }>> {
  return http
    .get<ApiEnvelope<{ points: TrendPoint[] }>>('/analytics/trend', { params: filterToParams(params) })
    .then((r) => r.data)
}

/** GET /api/v1/analytics/five-m-one-e —— 5M1E 根因分布饼图（always-return-6，仅 is_root=true）。 */
export function getFiveMOneE(params: AnalyticsFilter): Promise<ApiEnvelope<{ items: CauseBucket[] }>> {
  return http
    .get<ApiEnvelope<{ items: CauseBucket[] }>>('/analytics/five-m-one-e', { params: filterToParams(params) })
    .then((r) => r.data)
}

/** GET /api/v1/analytics/stage —— 工单阶段分布（按 board_columns.is_terminal 分桶，always-return-2）。 */
export function getStage(params: AnalyticsFilter): Promise<ApiEnvelope<{ items: StageBucket[] }>> {
  return http
    .get<ApiEnvelope<{ items: StageBucket[] }>>('/analytics/stage', { params: filterToParams(params) })
    .then((r) => r.data)
}

// —— 问题库检索（ANLY-05，独立 URL group /library）——

/** GET /api/v1/library/search —— 问题库三列 OR LIKE %kw% 检索（Limit 50）。 */
export function searchLibrary(
  kw: string,
  params: AnalyticsFilter
): Promise<ApiEnvelope<{ items: LibraryEntry[]; total: number }>> {
  return http
    .get<ApiEnvelope<{ items: LibraryEntry[]; total: number }>>('/library/search', {
      params: { ...filterToParams(params), kw },
    })
    .then((r) => r.data)
}
