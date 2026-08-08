<script setup lang="ts">
// NcrDetailView —— NCR 详情壳（Phase 5 05-02 Task 2，CONTEXT §D-05 + §D-06 + §D-07 + §D-08 + §D-12 + §D-15 + §D-22 + §D-25/26）。
//
// 顶部：el-descriptions 头信息 + 状态机条 + 「推荐推进至」按钮（v-perm ncr:approve）+ 「处置会签」按钮（v-perm ncr:approve）
// 左列：el-steps vertical（D1-D8，active=currentDStep，completed=completedSteps）
// 右列：D-step 表单区域（**05-03 落地子组件**，本 plan 仅占位 el-empty）
// Tab：鱼骨图（FishboneDiagram 嵌入）+ 附件（占位）+ audit（步骤列表）
//
// [Fix 2.3] canEdit 必须消费后端注入的 is_team_member / is_reporter，不能再用 owner_id 单条件。
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useNcrStore } from '@/stores/ncr'
import { useAuthStore } from '@/stores/auth'
import FishboneDiagram from '@/components/ncr/FishboneDiagram.vue'
import type { NcrStatus, DStep } from '@/api/ncr'

const route = useRoute()
const ncr = useNcrStore()
const auth = useAuthStore()

const ncrId = computed(() => Number(route.params.id))

// —— [Fix 2.3] canEdit 消费后端注入的 per-actor flag ——
const canEdit = computed(
  () =>
    !!ncr.currentNcr?.is_team_member ||
    !!ncr.currentNcr?.is_reporter ||
    auth.role === 'admin'
)

const activeTab = ref<'fishbone' | 'attachments' | 'audit'>('fishbone')

// D-step 顺序
const STEP_LABELS: Array<{ step: DStep; title: string; description: string }> = [
  { step: 'D1', title: 'D1 成立小组', description: '至少 1 成员 + 1 leader' },
  { step: 'D2', title: 'D2 描述问题', description: '5W2H：What / When / Where' },
  { step: 'D3', title: 'D3 临时对策 ICA', description: '库存/在制/已出货 三段' },
  { step: 'D4', title: 'D4 根本原因', description: '鱼骨图 + 根因勾选 + 5Why' },
  { step: 'D5', title: 'D5 永久对策 PCA', description: '内容 + 责任人 + 计划日' },
  { step: 'D6', title: 'D6 效果验证', description: '新检验记录 + 结论' },
  { step: 'D7', title: 'D7 预防再发', description: 'SOP / FMEA / 控制计划' },
  { step: 'D8', title: 'D8 结案', description: '结论 + 自动沉淀问题库' },
]

const STATUS_LABELS: Record<NcrStatus, string> = {
  open: '待处理',
  containment: '围堵中',
  investigation: '调查分析',
  pending_disposition: '待会签',
  corrective: '执行 PCA',
  closed: '已结案',
}

const STATUS_ORDER: NcrStatus[] = [
  'open',
  'containment',
  'investigation',
  'pending_disposition',
  'corrective',
  'closed',
]

const activeStatus = computed(() => ncr.currentNcr?.status || 'open')
const activeStatusIdx = computed(() => STATUS_ORDER.indexOf(activeStatus.value))

const nextStatus = computed(() => ncr.nextRecommendedStatus)
const canApprove = computed(() => ncr.currentNcr?.status === 'pending_disposition' && auth.hasPerm('ncr:approve'))

// —— D-step 切换 ——
function setStep(step: DStep): void {
  if (ncr.isStepUnlocked(step) || step === 'D1') {
    ncr.updateCurrentDStep(step)
  } else {
    const idx = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8'].indexOf(step)
    const prev = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8'][idx - 1] as DStep
    ElMessage.warning(`请先完成 ${prev}`)
  }
}

// —— 鱼骨图事件 ——
async function onAddCause(payload: { category: string; content: string }): Promise<void> {
  // 本 plan 占位：父组件弹 dialog 录入 content（05-03 完整落地）
  // v1 简化：content 留空时跳过（用户需在 dialog 录入）
  if (!payload.content) {
    ElMessage.info('05-03 落地弹 dialog 录入内容')
    return
  }
  try {
    await ncr.addCause(payload.category as 'man' | 'machine' | 'material' | 'method' | 'measurement' | 'environment', payload.content)
    ElMessage.success('已添加原因')
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

async function onToggleRoot(causeId: number): Promise<void> {
  try {
    await ncr.toggleRoot(causeId)
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

async function onDeleteCause(causeId: number): Promise<void> {
  try {
    await ncr.deleteCause(causeId)
    ElMessage.success('已删除')
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

// —— 状态机推进 ——
async function onAdvance(): Promise<void> {
  const next = nextStatus.value
  if (!next) {
    ElMessage.info('暂无可推荐推进状态（请先完成 D-step）')
    return
  }
  if (!ncr.availableTransitions.includes(next)) {
    ElMessage.warning(`当前状态不允许推进至 ${STATUS_LABELS[next]}（服务端拒收）`)
    return
  }
  try {
    await ncr.transition(next)
    ElMessage.success(`已推进至 ${STATUS_LABELS[next]}`)
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

// —— 处置会签按钮（占位：05-03 弹 ApproveDialog）——
async function onApprove(): Promise<void> {
  // 占位：05-03 弹 ApproveDialog 选 disposition + sign_note
  ElMessage.info('05-03 落地弹 ApproveDialog')
}

// —— 加载详情 ——
onMounted(async () => {
  try {
    await ncr.loadDetail(ncrId.value)
    // URL ?d=D4 同步 currentDStep（已在 store.loadDetail 内部处理）
  } catch (e) {
    // 404 时 ncr.currentNcr 仍为 null；UI 显示 el-empty
  }
})

// 监听路由变化（如鱼骨图 D4 表单触发 router.push({query: {d:'D4'}}））
watch(
  () => route.query.d,
  (newD) => {
    if (newD && typeof newD === 'string') {
      const d = newD as DStep
      if (['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8'].includes(d)) {
        ncr.updateCurrentDStep(d)
      }
    }
  }
)
</script>

<template>
  <div class="ncr-detail-view" v-loading="!ncr.currentNcr">
    <div v-if="!ncr.currentNcr">
      <el-empty description="NCR 不存在或加载失败" />
    </div>
    <div v-else>
      <!-- 顶部头信息 -->
      <div class="detail-header">
        <div class="header-left">
          <el-button link @click="$router.push('/ncrs')">← 返回列表</el-button>
        </div>
        <div class="header-actions">
          <el-button v-if="canApprove && ncr.currentNcr.status === 'pending_disposition'" type="warning" @click="onApprove">
            处置会签
          </el-button>
          <el-button v-perm="'ncr:approve'" :disabled="!nextStatus" type="primary" plain @click="onAdvance">
            推荐推进至{{ nextStatus ? ' ' + STATUS_LABELS[nextStatus] : '' }}
          </el-button>
        </div>
      </div>

      <el-descriptions :column="3" border size="small" title="基本信息">
        <el-descriptions-item label="编码">{{ ncr.currentNcr.code }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag size="small">{{ STATUS_LABELS[ncr.currentNcr.status] }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="严重度">{{ ncr.currentNcr.severity }}</el-descriptions-item>
        <el-descriptions-item label="标题" :span="3">{{ ncr.currentNcr.title }}</el-descriptions-item>
        <el-descriptions-item label="问题描述" :span="3">{{ ncr.currentNcr.description || '-' }}</el-descriptions-item>
        <el-descriptions-item label="批次 ID">{{ ncr.currentNcr.batch_id ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="工单 ID">{{ ncr.currentNcr.task_id ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="检验记录 ID">{{ ncr.currentNcr.record_id ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="不良分类">{{ ncr.currentNcr.defect_code || '-' }}</el-descriptions-item>
        <el-descriptions-item label="负责人">{{ ncr.currentNcr.owner_id ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="截止">{{ ncr.currentNcr.due_at ? ncr.currentNcr.due_at.slice(0, 10) : '-' }}</el-descriptions-item>
      </el-descriptions>

      <!-- 状态机条 -->
      <div class="status-bar">
        <span class="label">状态机：</span>
        <el-steps :active="activeStatusIdx + 1" finish-status="success" simple>
          <el-step v-for="s in STATUS_ORDER" :key="s" :title="STATUS_LABELS[s]" />
        </el-steps>
      </div>

      <!-- 主舞台：左 stepper + 右 D-step 表单 -->
      <div class="main-stage">
        <div class="stepper-col">
          <el-steps direction="vertical" :active="STEP_LABELS.findIndex(s => s.step === ncr.currentDStep) + 1">
            <el-step
              v-for="s in STEP_LABELS"
              :key="s.step"
              :title="s.title"
              :description="ncr.isStepCompleted(s.step) ? '已完成' : s.description"
              :status="ncr.isStepCompleted(s.step) ? 'success' : (ncr.currentDStep === s.step ? 'process' : (ncr.isStepUnlocked(s.step) ? 'wait' : 'error'))"
              @click="setStep(s.step)"
              style="cursor: pointer"
            />
          </el-steps>
        </div>

        <div class="form-col">
          <div class="dstep-form-placeholder">
            <h3>{{ STEP_LABELS.find(s => s.step === ncr.currentDStep)?.title }}</h3>
            <el-empty
              :description="`${ncr.currentDStep} 表单组件 05-03 落地（DStepForm${ncr.currentDStep}.vue 子组件）`"
            />
            <p class="hint">
              <template v-if="canEdit">
                你有编辑权限。05-03 子组件将嵌入此处，提供 D-step 提交按钮（disabled 当前序未过）。
              </template>
              <template v-else>
                当前为只读模式：非小组成员且非 admin，仅可浏览 NCR 内容。如需编辑请联系 NCR 小组管理员。
              </template>
            </p>
          </div>

          <el-tabs v-model="activeTab" class="detail-tabs" style="margin-top: 16px">
            <el-tab-pane label="鱼骨图" name="fishbone">
              <FishboneDiagram
                :causes="ncr.currentNcr.causes"
                @add-cause="onAddCause"
                @toggle-root="onToggleRoot"
                @delete-cause="onDeleteCause"
              />
            </el-tab-pane>
            <el-tab-pane label="附件" name="attachments">
              <el-empty description="NCR 附件上传 05-03 落地（沿用 Phase 4 AttachmentUploader 复用 biz_type=ncr）" />
            </el-tab-pane>
            <el-tab-pane label="audit" name="audit">
              <ul class="audit-list">
                <li v-for="s in ncr.currentNcr.steps" :key="s.id" :class="{ audit: s.step === 'AUDIT' }">
                  <span class="step-tag">{{ s.step }}</span>
                  <span class="step-time">{{ s.completed_at ? s.completed_at.slice(0, 16) : '-' }}</span>
                  <span class="step-content">{{ s.content }}</span>
                  <span class="step-conclusion" v-if="s.conclusion">{{ s.conclusion }}</span>
                </li>
                <el-empty v-if="ncr.currentNcr.steps.length === 0" description="暂无 audit 记录" />
              </ul>
            </el-tab-pane>
          </el-tabs>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ncr-detail-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-actions {
  display: flex;
  gap: 8px;
}
.status-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fafafa;
}
.status-bar .label {
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.status-bar :deep(.el-steps) {
  flex: 1;
}
.main-stage {
  display: grid;
  grid-template-columns: 240px 1fr;
  gap: 16px;
  align-items: start;
}
.stepper-col {
  border-right: 1px solid var(--hairline, #e5e7eb);
  padding-right: 12px;
}
.form-col {
  min-width: 0;
}
.dstep-form-placeholder {
  border: 1px dashed var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  padding: 16px;
  background: #fafafa;
}
.dstep-form-placeholder h3 {
  margin: 0 0 12px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.dstep-form-placeholder .hint {
  margin: 12px 0 0 0;
  font-size: 12px;
  color: var(--ansi-grey-500, #6B7280);
  line-height: 1.6;
}
.detail-tabs {
  margin-top: 16px;
}
.audit-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.audit-list li {
  display: flex;
  gap: 12px;
  padding: 8px;
  border: 1px solid var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  background: #fff;
  font-size: 13px;
  align-items: flex-start;
}
.audit-list li.audit {
  background: var(--ansi-grey-100, #F3F4F6);
  font-family: var(--font-mono, 'IBM Plex Mono', monospace);
}
.step-tag {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 2px;
  background: var(--copper-500);
  color: #fff;
  font-weight: 600;
  font-size: 11px;
  flex-shrink: 0;
}
.step-time {
  color: var(--ansi-grey-500, #6B7280);
  font-size: 12px;
  flex-shrink: 0;
  min-width: 120px;
}
.step-content {
  flex: 1;
}
.step-conclusion {
  font-style: italic;
  color: var(--ansi-grey-700, #374151);
}
</style>
