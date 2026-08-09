<script setup lang="ts">
// NcrDetailView —— NCR 详情完整集成（Phase 5 05-03 Task 3，CONTEXT §D-05 + §D-06 + §D-07 + §D-08 + §D-12 + §D-15 + §D-22 + §D-25/26）。
//
// 集成清单（05-03 完整落地）：
//   - 顶部：el-descriptions 头信息 + NcrStatusMachine 状态机条独立组件
//   - 左列：NcrStepper 8 D 垂直步骤
//   - 右列：动态 <component :is="formMap[currentDStep]" /> 加载 8 个 DStepForm 子组件
//   - Tab「鱼骨图」：FishboneDiagram 嵌入（与 D4 表单共用组件，独立路径）
//   - Tab「附件」：AttachmentUploader biz_type='ncr' + ncrApi.listAttachments 列表 + AttachmentPreviewer 4 路预览
//   - Tab「audit」：ncr.currentNcr.steps 过滤 Content startsWith [AUDIT] 行
//   - ApproveDialog 弹窗（v-perm ncr:approve + status=='pending_disposition'）
//
// [Fix 3.1] 附件列表走 ncrApi.listAttachments（直连后端 NCR 专用路由），**不调**attachmentApi.listBizAttachments
// [Fix 3.4] D-step 表单层 UX 守卫（D7 try-catch、D6 空结果 disable、D3 qty≤0 disable）已落子组件
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useNcrStore } from '@/stores/ncr'
import { useAuthStore } from '@/stores/auth'
import * as ncrApi from '@/api/ncr'
import type { NcrStatus, DStep } from '@/api/ncr'

// —— 8 个 DStepForm 子组件 ——
import DStepFormD1Team from '@/components/ncr/DStepFormD1Team.vue'
import DStepFormD2Describe from '@/components/ncr/DStepFormD2Describe.vue'
import DStepFormD3Ica from '@/components/ncr/DStepFormD3Ica.vue'
import DStepFormD4Fishbone from '@/components/ncr/DStepFormD4Fishbone.vue'
import DStepFormD5Pca from '@/components/ncr/DStepFormD5Pca.vue'
import DStepFormD6Verify from '@/components/ncr/DStepFormD6Verify.vue'
import DStepFormD7Prevent from '@/components/ncr/DStepFormD7Prevent.vue'
import DStepFormD8Close from '@/components/ncr/DStepFormD8Close.vue'
import NcrStepper from '@/components/ncr/NcrStepper.vue'
import NcrStatusMachine from '@/components/ncr/NcrStatusMachine.vue'
import ApproveDialog from '@/components/ncr/ApproveDialog.vue'
import FishboneDiagram from '@/components/ncr/FishboneDiagram.vue'
import AttachmentUploader from '@/components/attachment/AttachmentUploader.vue'
import AttachmentPreviewer from '@/views/attachment/AttachmentPreviewer.vue'
import type { Attachment } from '@/api/attachment'

const route = useRoute()
const ncr = useNcrStore()
const auth = useAuthStore()

const ncrId = computed(() => Number(route.params.id))

// —— canEdit 消费后端注入的 per-actor flag ——
const canEdit = computed(
  () =>
    !!ncr.currentNcr?.is_team_member ||
    !!ncr.currentNcr?.is_reporter ||
    auth.role === 'admin'
)

// —— D-step → 子组件映射 ——
const formMap: Record<DStep, unknown> = {
  D1: DStepFormD1Team,
  D2: DStepFormD2Describe,
  D3: DStepFormD3Ica,
  D4: DStepFormD4Fishbone,
  D5: DStepFormD5Pca,
  D6: DStepFormD6Verify,
  D7: DStepFormD7Prevent,
  D8: DStepFormD8Close,
}
const CurrentForm = computed(() => formMap[ncr.currentDStep])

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

// —— Tabs ——
const activeTab = ref<'dstep' | 'fishbone' | 'attachments' | 'audit'>('dstep')

// —— 附件 ——
const attachments = ref<Attachment[]>([])
const loadingAttachments = ref(false)
const previewerVisible = ref(false)
const previewerAttachment = ref<Attachment | null>(null)

async function loadAttachments(): Promise<void> {
  if (!ncr.currentNcr) return
  loadingAttachments.value = true
  try {
    // [Fix 3.1] 直连后端 NCR 专用路由（attachmentApi.listBizAttachments 对 ncr 只返空数组占位）
    const env = await ncrApi.listAttachments(ncr.currentNcr.id)
    attachments.value = env.data?.items || []
  } catch (e) {
    attachments.value = []
  } finally {
    loadingAttachments.value = false
  }
}

function openPreviewer(att: Attachment): void {
  previewerAttachment.value = att
  previewerVisible.value = true
}

// —— ApproveDialog ——
const approveDialogVisible = ref(false)

// —— D-step 切换 ——
function setStep(step: DStep): void {
  if (ncr.isStepUnlocked(step) || step === 'D1') {
    ncr.updateCurrentDStep(step)
    // 切回 D-step 表单 tab（如果当前在别的 tab）
    activeTab.value = 'dstep'
  } else {
    const idx = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8'].indexOf(step)
    const prev = ['D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8'][idx - 1] as DStep
    ElMessage.warning(`请先完成 ${prev}`)
  }
}

// —— 状态机推进 ——
async function onStatusTransition(to: NcrStatus, reason?: string): Promise<void> {
  try {
    await ncr.transition(to, reason || '')
    ElMessage.success(`状态已推进至 ${STATUS_LABELS[to]}`)
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

function onStatusApprove(): void {
  approveDialogVisible.value = true
}

function onStatusClose(): void {
  // D8 子组件已发 closeNcr；此处仅提示
  ElMessage.info('请在 D8 表单填写结案结论并提交')
}

// —— 鱼骨图事件（Tab「鱼骨图」独立路径）——
async function onTabAddCause(payload: { category: string; content: string }): Promise<void> {
  if (!payload.content) {
    ElMessage.info('请在 D4 表单中录入大骨内容')
    return
  }
  try {
    await ncr.addCause(payload.category as 'man' | 'machine' | 'material' | 'method' | 'measurement' | 'environment', payload.content)
    ElMessage.success('已添加原因')
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

async function onTabToggleRoot(causeId: number): Promise<void> {
  try {
    await ncr.toggleRoot(causeId)
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

async function onTabDeleteCause(causeId: number): Promise<void> {
  try {
    await ncr.deleteCause(causeId)
    ElMessage.success('已删除')
  } catch (e) {
    // http interceptor 已弹 ElMessage
  }
}

// —— 加载详情 ——
onMounted(async () => {
  try {
    await ncr.loadDetail(ncrId.value)
    await loadAttachments()
  } catch (e) {
    // 404 时 ncr.currentNcr 仍为 null；UI 显示 el-empty
  }
})

// 监听 currentDStep 切换 → 切回 dstep tab
watch(
  () => ncr.currentDStep,
  () => {
    activeTab.value = 'dstep'
  }
)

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

      <!-- 状态机条（独立组件） -->
      <NcrStatusMachine
        :ncr="ncr.currentNcr"
        :available-transitions="ncr.availableTransitions"
        :completed-steps="ncr.completedSteps"
        @transition="onStatusTransition"
        @approve="onStatusApprove"
        @close="onStatusClose"
      />

      <!-- 主舞台：左 stepper + 右 D-step 表单 -->
      <div class="main-stage">
        <div class="stepper-col">
          <NcrStepper
            :current-step="ncr.currentDStep"
            :completed-steps="ncr.completedSteps"
            @change="setStep"
          />
        </div>

        <div class="form-col">
          <div class="dstep-form-wrap">
            <h3>{{ STEP_LABELS.find(s => s.step === ncr.currentDStep)?.title }}</h3>

            <!-- D-step 动态组件（DStepForm 8 个子组件） -->
            <div v-if="canEdit" class="form-active">
              <component
                :is="CurrentForm"
                :ncr-id="ncr.currentNcr.id"
                :ncr="ncr.currentNcr"
                @saved="ncr.reloadLight()"
              />
            </div>
            <div v-else class="form-readonly">
              <el-alert
                type="info"
                :closable="false"
                title="当前为只读模式"
                description="非小组成员且非 admin，仅可浏览 NCR 内容。如需编辑请联系 NCR 小组管理员。"
              />
            </div>
          </div>

          <el-tabs v-model="activeTab" class="detail-tabs" style="margin-top: 16px">
            <el-tab-pane label="鱼骨图" name="fishbone">
              <FishboneDiagram
                :causes="ncr.currentNcr.causes"
                @add-cause="onTabAddCause"
                @toggle-root="onTabToggleRoot"
                @delete-cause="onTabDeleteCause"
              />
            </el-tab-pane>
            <el-tab-pane label="附件" name="attachments">
              <AttachmentUploader biz-type="ncr" :biz-id="ncr.currentNcr.id" />
              <div v-loading="loadingAttachments" class="attachment-list">
                <el-table :data="attachments" border stripe size="small" style="width: 100%">
                  <el-table-column label="文件名" min-width="240" prop="file_name" show-overflow-tooltip />
                  <el-table-column label="大小" width="120">
                    <template #default="{ row }">{{ Math.round((row.size_bytes || 0) / 1024) }} KB</template>
                  </el-table-column>
                  <el-table-column label="类型" width="120" prop="content_type" show-overflow-tooltip />
                  <el-table-column label="状态" width="100">
                    <template #default="{ row }">
                      <el-tag
                        :type="row.state === 'confirmed' ? 'success' : (row.state === 'expired' ? 'danger' : 'warning')"
                        size="small"
                      >
                        {{ row.state === 'confirmed' ? '已确认' : (row.state === 'expired' ? '已过期' : '临时') }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column label="操作" width="100" fixed="right">
                    <template #default="{ row }">
                      <el-button size="small" link type="primary" @click="openPreviewer(row)">预览</el-button>
                    </template>
                  </el-table-column>
                  <template #empty>
                    <el-empty description="暂无附件" />
                  </template>
                </el-table>
              </div>
            </el-tab-pane>
            <el-tab-pane label="audit" name="audit">
              <ul class="audit-list">
                <!-- WR-05: step values are 'AUDIT-corrective' / 'AUDIT-RESET-...' (not bare 'AUDIT'),
                     so the audit CSS class must match by prefix. -->
                <li v-for="s in ncr.currentNcr.steps" :key="s.id" :class="{ audit: String(s.step).startsWith('AUDIT') }">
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

      <!-- ApproveDialog 处置会签 -->
      <ApproveDialog
        v-model="approveDialogVisible"
        :ncr-id="ncr.currentNcr.id"
        @signed="ncr.reloadLight()"
      />

      <!-- AttachmentPreviewer 4 路预览 -->
      <AttachmentPreviewer
        v-if="previewerAttachment"
        :visible="previewerVisible"
        :attachment="previewerAttachment"
        @update:visible="previewerVisible = $event"
      />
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
.dstep-form-wrap {
  border: 1px dashed var(--hairline, #e5e7eb);
  border-radius: var(--border-radius, 2px);
  padding: 16px;
  background: #fafafa;
}
.dstep-form-wrap h3 {
  margin: 0 0 12px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--ink-900, #111827);
}
.form-active {
  background: #fff;
}
.form-readonly {
  padding: 12px;
}
.detail-tabs {
  margin-top: 16px;
}
.attachment-list {
  margin-top: 12px;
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