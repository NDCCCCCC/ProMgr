import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
// _tokens.css MUST come AFTER element-plus/dist/index.css so the cascade
// resolves EP defaults → our token overrides (UI-SPEC §3.3 single-mechanism
// CSS-var route; no SCSS dep). base.css consumes the tokens for body/button.
import './styles/_tokens.css'
import './styles/base.css'
// Phase 4 04-03 append：ECharts parchment 主题 + pdf worker（D-27：仅 append，不改 Phase 2 既有 import）
import { registerParchmentTheme } from './styles/_echarts-theme'
import * as pdfjs from 'pdfjs-dist'

// pdf.worker 走 vendored /public/pdf.worker.min.mjs（04-01 已 vendored，PITFALLS §11 防 main-thread 冻）
pdfjs.GlobalWorkerOptions.workerSrc = '/pdf.worker.min.mjs'
// 注册 ECharts 主题（必须在 app.mount 前，让 MaterialRelationshipGraph 能用 'parchment'）
registerParchmentTheme()

import App from './App.vue'
import router from './router'
import { vPerm } from './directives/v-perm'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElementPlus)
app.directive('perm', vPerm)
app.mount('#app')
