<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const username = ref('')
const password = ref('')
const loading = ref(false)

async function doLogin(u: string, p: string) {
  loading.value = true
  try {
    await auth.login(u, p)
    ElMessage.success(`欢迎，${auth.me?.display_name || u}`)
    const ret = (route.query.returnUrl as string) || '/dashboard'
    router.push(ret)
  } catch (e) {
    // 拦截器已弹错误提示
  } finally {
    loading.value = false
  }
}

function onSubmit() {
  if (!username.value || !password.value) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  doLogin(username.value, password.value)
}

function quickLogin(role: 'admin' | 'tester' | 'viewer') {
  doLogin(role, '123456')
}
</script>

<template>
  <div class="login-page">
    <el-card class="login-card" shadow="hover">
      <template #header>
        <h2>ProMgr 登录</h2>
        <p class="hint">制造业试制测试管理平台</p>
      </template>

      <el-form @submit.prevent="onSubmit" label-position="top">
        <el-form-item label="用户名">
          <el-input v-model="username" placeholder="admin / tester / viewer" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" type="password" show-password placeholder="演示密码 123456" />
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%">登录</el-button>
      </el-form>

      <el-divider>演示一键登录</el-divider>

      <div class="quick-row">
        <el-button @click="quickLogin('admin')" type="primary" plain>一键登录 admin</el-button>
        <el-button @click="quickLogin('tester')" type="success" plain>一键登录 tester</el-button>
        <el-button @click="quickLogin('viewer')" type="info" plain>一键登录 viewer</el-button>
      </div>
      <p class="hint">密码统一为 <code>123456</code></p>
    </el-card>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f0f4ff, #ffffff);
}
.login-card {
  width: 380px;
}
.login-card h2 {
  margin: 0;
}
.hint {
  margin: 4px 0 0;
  color: #888;
  font-size: 12px;
}
.quick-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>