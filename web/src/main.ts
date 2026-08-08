import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
// _tokens.css MUST come AFTER element-plus/dist/index.css so the cascade
// resolves EP defaults → our token overrides (UI-SPEC §3.3 single-mechanism
// CSS-var route; no SCSS dep). base.css consumes the tokens for body/button.
import './styles/_tokens.css'
import './styles/base.css'
import App from './App.vue'
import router from './router'
import { vPerm } from './directives/v-perm'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElementPlus)
app.directive('perm', vPerm)
app.mount('#app')
