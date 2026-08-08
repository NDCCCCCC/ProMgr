import type { Directive } from 'vue'
import { useAuthStore } from '@/stores/auth'

// v-perm：无权限时**直接移除元素**（v-if 语义），而非 disabled。
//
//   <el-button v-perm="'product:write'">新增产品</el-button>
//
// 为什么不用 disabled：disabled 的按钮仍占位，会让 UX 看起来「按钮坏了」。
// 演示叙事需要「按钮根本不存在」—— 评审者用 viewer 登录时菜单/按钮瞬间消失。
export const vPerm: Directive<HTMLElement, string> = {
  mounted(el, binding) {
    const auth = useAuthStore()
    if (!auth.hasPerm(binding.value)) {
      el.parentNode?.removeChild(el)
    }
  }
}