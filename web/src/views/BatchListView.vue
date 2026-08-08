<script setup lang="ts">
// 01-02 占位。01-03 起实现批次列表 + 看板入口。
</script>

<template>
  <div>
    <div class="header-row">
      <h2>试制批次</h2>
      <el-button v-perm="'batch:write'" type="primary">新增批次</el-button>
    </div>
    <el-alert type="info" :closable="false">
      01-03 起实现：批次列表（按产品 / 阶段 / 状态筛选）+ 进入看板按钮。
    </el-alert>
  </div>
</template>

<style scoped>
.header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
</style>