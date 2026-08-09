// NCR API 客户端封装（Phase 5 05-02 Task 1，NCR-01..NCR-14）。
//
// 对齐后端 internal/handler/ncr.go 的 24 个 endpoint（含 listAttachments Fix 3.1）：
//   - 主 NCR CRUD：listNcrs / createNcr / getNcr / updateNcr / transitionNcr / approveNcr / closeNcr
//   - D-step 子资源：listSteps / updateStep
//   - 鱼骨图 cause 子资源：listCauses / addCause / updateCause / deleteCause / toggleCauseRoot
//   - 小组：listTeam / addTeamMember / deleteTeamMember
//   - ICA 三段：listIcaScopes / addIcaScope / deleteIcaScope
//   - D6 验证 / D8 沉淀：updateVerificationRecord / sinkToLibrary
//   - 附件：[Fix 3.1] listAttachments 直连 GET /ncrs/:id/attachments
//   - [Fix 2.2] parseHandoffFromQuery 纯函数（URL query → 创建表单预填片段，**无网络**）
//
// 复用 http.ts 的 axios envelope + Bearer interceptor；字段类型严格对齐
// ncrDTO / ncrDetailDTO（snake_case）。**不引 Vue / router / Pinia** —— parseHandoffFromQuery
// 必须能被 Node --test 直接加载。
import http, { type ApiEnvelope } from './http'
import type { Attachment } from './attachment'
// [Fix 2.2] 纯函数 parseHandoffFromQuery + HandoffFields 单独放在 ncr-handoff.ts，
// 便于 Node --test 直接加载（避免 http/axios 依赖）。本文件 re-export。
export { parseHandoffFromQuery, type HandoffFields } from './ncr-handoff'

// ============================================================
// 类型枚举（严格对齐 internal/model/ncr.go 的 6 态 / 6 处置 / 6 类别）
// ============================================================

/** NCR 状态机 6 态（CONTEXT §D-09）。 */
export type NcrStatus =
  | 'open'
  | 'containment'
  | 'investigation'
  | 'pending_disposition'
  | 'corrective'
  | 'closed'

/** NCR 严重度 3 档。 */
export type NcrSeverity = 'critical' | 'major' | 'minor'

/** 处置决议 6 选 1（CONTEXT §D-22）。 */
export type NcrDisposition =
  | 'rework'
  | 'repair'
  | 'use_as_is'
  | 'scrap'
  | 'return'
  | 'undecided'

/** 鱼骨图 6 类别（CONTEXT §D-12）。 */
export type NcrCauseCategory =
  | 'man'
  | 'machine'
  | 'material'
  | 'method'
  | 'measurement'
  | 'environment'

/** D3 ICA 三段 + D5 可选 post_pca。 */
export type NcrIcaSegment = 'stock' | 'wip' | 'shipped' | 'post_pca'

/** D3 ICA 处置动作 5 选。 */
export type NcrIcaAction = 'rework' | 'rework_select' | 'use_as_is' | 'scrap' | 'return'

/** 8D 步骤键（DStep）+ AUDIT（status transition 痕迹）。 */
export type DStep = 'D1' | 'D2' | 'D3' | 'D4' | 'D5' | 'D6' | 'D7' | 'D8'

// ============================================================
// 后端 NCR 业务错误码（单一真相源，逐字对齐 internal/service/errors.go）
// ============================================================
//
// 组件里**禁止**裸写数字错误码——一律引用 NCR_CODES.X。Phase 5 code-review CR-04
// 的根因就是 5 个组件各自写死了偏移过的码（执行期把 10050–10060 挪到 10054–10064，
// 前端却仍用旧码）→ 每个 catch 都 off-by-N。集中后再重排就不会悄悄错位。
export const NCR_CODES = {
  NotFound: 10054,
  InvalidStatus: 10055,
  TeamEmpty: 10056,
  NoLeader: 10057,
  NoRootCause: 10058,
  NoWhy5: 10059,
  IcaMissingSegment: 10060,
  NoVerificationRecord: 10061,
  FishboneTooLarge: 10062,
  AlreadySigned: 10063,
  CauseHasChildren: 10064,
  /** 命名别名：ErrNcrTeamMemberExists 映射到通用 ErrConflict (10005)。 */
  Conflict: 10005,
  /** 命名别名：ErrNcrIcaSegmentInvalid 映射到通用 ErrValidation (10003)。 */
  Validation: 10003,
} as const

// ============================================================
// 接口契约（snake_case 对齐后端 DTO）
// ============================================================

export interface Ncr {
  id: number
  code: string
  title: string
  description: string
  status: NcrStatus
  severity: NcrSeverity
  disposition: NcrDisposition
  batch_id: number | null
  task_id: number | null
  record_id: number | null
  defect_code: string
  owner_id: number | null
  reported_by_id: number | null
  due_at: string | null
  closed_at: string | null
  verification_record_id: number | null
  signed_by_id: number | null
  signed_at: string | null
  created_at: string
  updated_at: string
}

export interface NcrCause {
  id: number
  ncr_id: number
  category: NcrCauseCategory
  content: string
  parent_id: number | null
  level: number
  is_root: boolean
  sort_order: number
}

export interface NcrTeamMember {
  id: number
  ncr_id: number
  user_id: number
  user_display_name: string
  role_in_d8: string
  is_leader: boolean
}

export interface NcrIcaScope {
  id: number
  ncr_id: number
  segment: NcrIcaSegment
  qty: number
  action: NcrIcaAction
  effective_at: string
  note: string
}

export interface NcrStep {
  id: number
  ncr_id: number
  step: DStep | 'AUDIT'
  content: string
  conclusion: string
  owner_id: number | null
  /** D-step 计划完成日（D5；RFC3339 或 null）。 */
  due_at: string | null
  completed_at: string | null
}

export interface NcrDetail extends Ncr {
  causes: NcrCause[]
  team_members: NcrTeamMember[]
  ica_scopes: NcrIcaScope[]
  steps: NcrStep[]
  verification_record?: {
    id: number
    sample_no: string
    result: string
    tested_at: string
  } | null
  available_transitions: NcrStatus[]
  completed_steps: DStep[]
  /** 后端按当前 actor 注入：是否小组成员（仅展示用，如「小组成员」徽章） */
  is_team_member: boolean
  /** 后端按 admin || team || reporter-or-owner 一次性算好；前端 canEdit 唯一数据源（禁止前端重算 ownership） */
  can_mutate: boolean
}

// ============================================================
// Payload 类型
// ============================================================

export interface ListNcrsParams {
  status?: NcrStatus
  severity?: NcrSeverity
  defect_code?: string
  owner_id?: number
  batch_id?: number
  page?: number
  page_size?: number
}

export interface CreateNcrPayload {
  record_id?: number | null
  item_id?: number | null
  title: string
  description?: string
  owner_id?: number | null
  due_at?: string | null
  reported_by_id?: number | null
  severity?: NcrSeverity
  batch_id?: number | null
  task_id?: number | null
  defect_code?: string
}

export interface UpdateNcrPayload {
  title?: string
  description?: string
  owner_id?: number | null
  due_at?: string | null
  severity?: NcrSeverity
}

export interface TransitionNcrPayload {
  to_status: NcrStatus
  reason?: string
}

export interface ApproveNcrPayload {
  disposition: NcrDisposition
  sign_note?: string
}

export interface CloseNcrPayload {
  conclusion: string
}

export interface UpdateStepPayload {
  content: string
  conclusion?: string
  /** D5 计划完成日（YYYY-MM-DD 或 RFC3339；CR-05）。 */
  due_at?: string
  owner_id?: number
}

export interface AddCausePayload {
  category: NcrCauseCategory
  content: string
  parent_id?: number | null
}

export interface UpdateCausePayload {
  content?: string
  is_root?: boolean
  sort_order?: number
}

export interface AddTeamMemberPayload {
  user_id: number
  role_in_d8: string
  is_leader: boolean
}

export interface AddIcaScopePayload {
  segment: NcrIcaSegment
  qty: number
  action: NcrIcaAction
  effective_at: string
  note: string
}

// ============================================================
// 主 NCR CRUD（7 endpoints）
// ============================================================

export function listNcrs(params?: ListNcrsParams): Promise<ApiEnvelope<{ items: Ncr[]; total: number; page: number; page_size: number }>> {
  return http.get('/ncrs', { params }).then((r) => r.data)
}

export function createNcr(payload: CreateNcrPayload): Promise<ApiEnvelope<Ncr>> {
  return http.post('/ncrs', payload).then((r) => r.data)
}

export function getNcr(id: number): Promise<ApiEnvelope<NcrDetail>> {
  return http.get(`/ncrs/${id}`).then((r) => r.data)
}

export function updateNcr(id: number, payload: UpdateNcrPayload): Promise<ApiEnvelope<Ncr>> {
  return http.patch(`/ncrs/${id}`, payload).then((r) => r.data)
}

export function transitionNcr(id: number, payload: TransitionNcrPayload): Promise<ApiEnvelope<Ncr>> {
  return http.post(`/ncrs/${id}/transition`, payload).then((r) => r.data)
}

export function approveNcr(id: number, payload: ApproveNcrPayload): Promise<ApiEnvelope<Ncr>> {
  return http.post(`/ncrs/${id}/approve`, payload).then((r) => r.data)
}

export function closeNcr(id: number, payload: CloseNcrPayload): Promise<ApiEnvelope<Ncr>> {
  return http.post(`/ncrs/${id}/close`, payload).then((r) => r.data)
}

// ============================================================
// D-step 子资源（2 endpoints）
// ============================================================

export function listSteps(id: number): Promise<ApiEnvelope<NcrStep[]>> {
  return http.get(`/ncrs/${id}/steps`).then((r) => r.data)
}

export function updateStep(id: number, step: DStep, payload: UpdateStepPayload): Promise<ApiEnvelope<NcrStep>> {
  return http.put(`/ncrs/${id}/steps/${step}`, payload).then((r) => r.data)
}

// ============================================================
// 鱼骨图 cause 子资源（5 endpoints）
// ============================================================

export function listCauses(id: number): Promise<ApiEnvelope<NcrCause[]>> {
  return http.get(`/ncrs/${id}/causes`).then((r) => r.data)
}

export function addCause(id: number, payload: AddCausePayload): Promise<ApiEnvelope<NcrCause>> {
  return http.post(`/ncrs/${id}/causes`, payload).then((r) => r.data)
}

export function updateCause(id: number, cid: number, payload: UpdateCausePayload): Promise<ApiEnvelope<NcrCause>> {
  return http.patch(`/ncrs/${id}/causes/${cid}`, payload).then((r) => r.data)
}

export function deleteCause(id: number, cid: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/ncrs/${id}/causes/${cid}`).then((r) => r.data)
}

export function toggleCauseRoot(id: number, cid: number): Promise<ApiEnvelope<NcrCause>> {
  return http.post(`/ncrs/${id}/causes/${cid}/toggle-root`, {}).then((r) => r.data)
}

// ============================================================
// 小组（3 endpoints）
// ============================================================

export function listTeam(id: number): Promise<ApiEnvelope<NcrTeamMember[]>> {
  return http.get(`/ncrs/${id}/team`).then((r) => r.data)
}

export function addTeamMember(id: number, payload: AddTeamMemberPayload): Promise<ApiEnvelope<NcrTeamMember>> {
  return http.post(`/ncrs/${id}/team`, payload).then((r) => r.data)
}

export function deleteTeamMember(id: number, mid: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/ncrs/${id}/team/${mid}`).then((r) => r.data)
}

// ============================================================
// ICA 三段（3 endpoints）
// ============================================================

export function listIcaScopes(id: number): Promise<ApiEnvelope<NcrIcaScope[]>> {
  return http.get(`/ncrs/${id}/ica-scopes`).then((r) => r.data)
}

export function addIcaScope(id: number, payload: AddIcaScopePayload): Promise<ApiEnvelope<NcrIcaScope>> {
  return http.post(`/ncrs/${id}/ica-scopes`, payload).then((r) => r.data)
}

export function deleteIcaScope(id: number, sid: number): Promise<ApiEnvelope<null>> {
  return http.delete(`/ncrs/${id}/ica-scopes/${sid}`).then((r) => r.data)
}

// ============================================================
// D6 验证 / D8 沉淀（2 endpoints）
// ============================================================

export function updateVerificationRecord(id: number, payload: { record_id: number }): Promise<ApiEnvelope<Ncr>> {
  return http.post(`/ncrs/${id}/verification-record`, payload).then((r) => r.data)
}

export function sinkToLibrary(id: number): Promise<ApiEnvelope<{ id: number }>> {
  return http.post(`/ncrs/${id}/sink-to-library`, {}).then((r) => r.data)
}

// ============================================================
// 附件（[Fix 3.1] —— 直连 NCR 专用路由，避免 attachmentApi.listBizAttachments 的占位 stub）
// ============================================================

export function listAttachments(id: number): Promise<ApiEnvelope<{ items: Attachment[]; total: number }>> {
  return http.get(`/ncrs/${id}/attachments`).then((r) => r.data)
}

// ============================================================
// [Fix 2.2] parseHandoffFromQuery —— 见 ./ncr-handoff.ts
// ============================================================
// 实现已抽到 ./ncr-handoff.ts（纯函数模块，无 axios / vue 依赖，便于 Node --test 直接加载），
// 本文件顶部 re-export 暴露给调用方。
