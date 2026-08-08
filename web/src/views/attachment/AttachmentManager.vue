<script setup lang="ts">
// AttachmentManager —— 附件管理（admin GC，04-03 Task 2b，ATT-03，UI-SPEC §5.5 + §7.10）。
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { runGC } from '@/api/attachment'

const gcDialogVisible = ref(false)
const gcLoading = ref(false)

async function triggerGC() {
  gcLoading.value = true
  try {
    const env = await runGC()
    const mb = (env.data.freed_bytes / 1024 / 1024).toFixed(2)
    ElMessage.success(`GC 已完成：删除 ${env.data.deleted} 条附件，释放 ${mb} MB`)
    gcDialogVisible.value = false
  } finally {
    gcLoading.value = false
  }
}
</script>

<template>
  <div class="att-manager">
    <el-card>
      <template #header>附件管理</template>
      <p class="desc">
        手动触发附件垃圾回收（GC）。扫描临时态超过 TTL 的附件并删除（含物理文件）。
        <strong>不影响已确认附件。</strong>操作可重复执行。
      </p>
      <el-button v-perm="'attachment:gc'" type="danger" plain @click="gcDialogVisible = true">
        触发附件 GC
      </el-button>
    </el-card>

    <el-dialog v-model="gcDialogVisible" title="触发附件 GC" width="440px">
      <p>扫描临时态超过 TTL 的附件并删除（含物理文件）。操作可重复执行，<strong>不影响已确认附件</strong>。</p>
      <template #footer>
        <el-button @click="gcDialogVisible = false">放弃触发</el-button>
        <el-button type="danger" :loading="gcLoading" @click="triggerGC">执行 GC</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.att-manager {
  max-width: 720px;
}
.desc {
  color: var(--ansi-grey-700);
  font-size: 13px;
  line-height: 1.6;
}
</style>
