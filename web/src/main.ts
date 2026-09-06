import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { vPerm } from '@/directives/perm'

import ArcoVue from '@arco-design/web-vue'
// 使用 less 以便 Vite modifyVars 定制主色（见 vite.config.ts / Arco 主题文档）
import '@arco-design/web-vue/dist/arco.less'
import './styles/theme.css'
import './styles/page.css'
import './styles/ui.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(ArcoVue)
app.directive('perm', vPerm)

app.mount('#app')
