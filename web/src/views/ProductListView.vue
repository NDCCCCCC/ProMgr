<script setup lang="ts">
// 01-02 占位。01-03 起实现列表 + 新增 / 编辑 / 停用。
</script>

<template>
  <div>
    <div class="header-row">
      <h2>产品型号</h2>
      <el-button v-perm="'product:write'" type="primary">新增产品</el-button>
    </div>
    <el-alert type="info" :closable="false">
      01-03 起实现：列表（按 code / 名称筛选） + 新增 / 编辑表单 + 停用按钮（仅 admin）。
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