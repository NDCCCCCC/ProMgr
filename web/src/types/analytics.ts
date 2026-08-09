// Phase 7 07-03 — 仪表盘 / 问题库检索 DTO 类型（snake_case 对齐后端 analytics service 走线）。
//
// 与 internal/service/analytics/service.go 的 5 个 DTO struct 严格 1:1（json tag 字段名）。
// 复用 http.ts 的 ApiEnvelope<T>；与 ncr.ts NCR_CODES 同 pattern 落 ANALYTICS_CODES。
//
// 设计要点：
//   - 所有时间字段是 string（后端 RFC3339 / YYYY-MM-DD），避免前端时区处理；
//   - CauseCategory 6 枚举与后端 model.AllCauseCategories 对齐；
//   - ANALYTICS_CODES 对齐后端 errors.go（10075=Empty / 10076=SearchFailed；
//     plan 原文 10070/10071 是 stale 引用，Phase 6 scheduler 已占 10070-10074）。

/** 帕累托图的一根柱（按 defect_code 降序）。 */
export interface ParetoPoint {
  /** 不良分类代码（defect_code） */
  code: string
  /** 该类目 NCR 计数 */
  count: number
  /** 累计百分比（保留 2 位小数） */
  cum_pct: number
  /** 是否落在「CumPct 严格 > 80 的第一根柱」上 —— 80% 关键少数高亮标记 */
  cum_fill_eighty: boolean
}

/** NG 率趋势图的一个日期点。 */
export interface TrendPoint {
  /** YYYY-MM-DD（按天聚合） */
  date: string
  ng_count: number
  total_count: number
  /** NgCount / TotalCount * 100，保留 2 位小数；TotalCount==0 时为 0 */
  ng_rate: number
}

/** 5M1E 鱼骨图 6 大主骨分类（与后端 model.AllCauseCategories 对齐）。 */
export type CauseCategory = 'man' | 'machine' | 'material' | 'method' | 'measurement' | 'environment'

/** 5M1E 分布的一类根因。后端永远返 6 桶（count=0 也保留，D-05）。 */
export interface CauseBucket {
  category: CauseCategory
  count: number
}

/** 工单阶段分布的一桶（进行中 / 已完结）。后端永远返 2 桶。 */
export interface StageBucket {
  terminal: boolean
  label: string // "进行中" / "已完结"
  count: number
}

/** 问题库检索的一条结果。 */
export interface LibraryEntry {
  id: number
  ncr_id: number
  ncr_code?: string
  ncr_title?: string
  defect_code: string
  severity: string
  root_causes_json: string
  pca_summary: string
  created_at: string
}

/** 时间范围下拉的 5 档预设（D-02：硬编码不做自定义 date picker）。 */
export type TimeRangePreset = '7d' | '30d' | '90d' | '1y' | 'all'

/**
 * AnalyticsFilter —— 顶部全局筛选条的 service 层表示（D-01 全维 / D-03）。
 *
 * product_id / batch_id 为 null 时表示「不筛选此维度」；time_range 始终有值（默认 30d）。
 * filterToParams() 在 api/analytics.ts 里负责把 null 字段剥离，避免 axios 发送 product_id=null。
 */
export interface AnalyticsFilter {
  product_id: number | null
  batch_id: number | null
  time_range: TimeRangePreset
}

/**
 * ANALYTICS_CODES —— 仪表盘业务错误码集中常量（mirror ncr.ts NCR_CODES pattern）。
 *
 * 与 internal/service/errors.go 对齐（Phase 7 append，D-27）：
 *   - 10075 = CodeAnalyticsEmpty（聚合无数据，业务错误信封 HTTP 200 + code≠0）
 *   - 10076 = CodeLibrarySearchFailed（LIKE 检索失败 / DB 异常）
 *   - 10002 = ErrForbidden（HTTP 403，无 analytics:read / library:read 权限）
 *   - 10003 = ErrValidation（HTTP 200 + code=10003，query 参数校验失败）
 *
 * 注：plan 07-03 Task 1 action 写「10070/10071」是 stale 引用 —— Phase 6 scheduler（06-01a）
 * 已占用 10070-10074，故 07-01 把 analytics 码顺延到 10075/10076（见 07-01-SUMMARY §Deviations #1）。
 */
export const ANALYTICS_CODES = {
  Forbidden: 10002,
  Validation: 10003,
  Empty: 10075,
  SearchFailed: 10076,
} as const
