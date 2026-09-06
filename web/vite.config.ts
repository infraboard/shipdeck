import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueJsx from '@vitejs/plugin-vue-jsx'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
// 主题定制：https://arco.design/vue/docs/theme — 用 less modifyVars 替换主色粒子
export default defineConfig({
  plugins: [
    vue(),
    vueJsx(),
    vueDevTools(),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  css: {
    preprocessorOptions: {
      less: {
        // Arco 默认主色为 arcoblue；改为 purple-6，算法衍生完整主色阶
        modifyVars: {
          'arcoblue-6': '#722ED1',
        },
        javascriptEnabled: true,
      },
    },
  },
  server: {
    proxy: {
      '/api/devops-server': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      '/ws/devops-server': {
        target: 'http://127.0.0.1:8080',
        ws: true,
        changeOrigin: true,
      },
    },
  },
})
