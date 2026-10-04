<template>
  <div class="error-page">
    <div class="bg-grid" aria-hidden="true" />
    <div class="bg-orb bg-orb-a" aria-hidden="true" />
    <div class="bg-orb bg-orb-b" aria-hidden="true" />

    <header class="top-bar">
      <button type="button" class="brand" @click="goHome">
        <span class="brand-mark">R</span>
        <span class="brand-text">研发交付平台</span>
      </button>
    </header>

    <main class="stage">
      <section class="card" :class="{ 'is-ready': ready }">
        <div class="code-stage" aria-hidden="true">
          <span class="pulse pulse-1" />
          <span class="pulse pulse-2" />
          <div class="code-core">{{ codeLabel }}</div>
        </div>

        <div class="status-pill">
          <span class="status-dot" />
          {{ statusLabel }}
        </div>

        <h1 class="title">{{ title }}</h1>
        <p class="desc">{{ desc }}</p>

        <ul class="hints" aria-label="排查建议">
          <li v-for="hint in hints" :key="hint">{{ hint }}</li>
        </ul>

        <div class="actions">
          <a-button type="primary" size="large" class="primary-btn" :loading="retrying" @click="retry">
            重试 →
          </a-button>
          <a-button size="large" class="ghost-btn" @click="goDashboardOrHome">
            {{ token?.access_token ? '回到工作台' : '返回首页' }}
          </a-button>
        </div>

        <p class="footnote">错误码 {{ codeLabel }} · 不会重复弹出多条失败提示</p>
      </section>
    </main>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import token from '@/stores/token'
import { isSafeRedirectPath } from '@/utils/authRedirect'
import { serviceUnavailableLabel } from '@/utils/httpError'

const route = useRoute()
const router = useRouter()
const ready = ref(false)
const retrying = ref(false)

const statusRaw = computed(() => String(route.query.status || '502'))
const codeLabel = computed(() => {
  if (statusRaw.value === 'network' || statusRaw.value === '0') return '—'
  return statusRaw.value
})
const isGatewayDown = computed(() => ['502', '503', '504'].includes(statusRaw.value))
const statusLabel = computed(() => {
  if (!isGatewayDown.value) return serviceUnavailableLabel(0)
  return serviceUnavailableLabel(Number(statusRaw.value))
})
const title = computed(() => (isGatewayDown.value ? '服务暂时不可用' : '无法连接服务'))
const desc = computed(() =>
  isGatewayDown.value
    ? '网关返回 502、503 或 504，表示上游进程没有正常应答。'
    : '浏览器这次没有拿到响应。没有在线 Agent、验证还在排队，不会进这一页。',
)
const hints = computed(() =>
  isGatewayDown.value
    ? ['确认 devops-server 已启动且端口可达', '检查反向代理是否把上游错误当成了 502', '查看服务端日志是否有 panic 或启动失败']
    : ['确认 devops-server 已启动且端口可达', '服务进程还在时，刷新即可回到刚才的页面'],
)

const redirectPath = computed(() => {
  const value = typeof route.query.redirect === 'string' ? route.query.redirect : ''
  return isSafeRedirectPath(value) ? value : ''
})

onMounted(() => {
  requestAnimationFrame(() => {
    ready.value = true
  })
})

const goHome = () => {
  router.replace({ name: 'ProductPage' })
}

const goDashboardOrHome = () => {
  if (token.value?.access_token) {
    router.replace({ name: 'DashboardPage' })
    return
  }
  goHome()
}

const retry = async () => {
  retrying.value = true
  try {
    if (redirectPath.value) {
      await router.replace(redirectPath.value)
      return
    }
    if (token.value?.access_token) {
      await router.replace({ name: 'DashboardPage' })
      return
    }
    goHome()
  } finally {
    retrying.value = false
  }
}
</script>

<style scoped>
.error-page {
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  background: #0b1220;
  color: #e2e8f0;
}

.bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(148, 163, 184, 0.08) 1px, transparent 1px),
    linear-gradient(90deg, rgba(148, 163, 184, 0.08) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(circle at center, black 20%, transparent 72%);
  opacity: 0.55;
}

.bg-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(72px);
  pointer-events: none;
}

.bg-orb-a {
  width: 420px;
  height: 420px;
  top: -120px;
  left: 50%;
  transform: translateX(-70%);
  background: rgba(249, 115, 22, 0.22);
  animation: drift 8s ease-in-out infinite;
}

.bg-orb-b {
  width: 360px;
  height: 360px;
  right: 8%;
  bottom: -80px;
  background: rgba(var(--primary-6), 0.28);
  animation: drift 10s ease-in-out infinite reverse;
}

.top-bar {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  height: 68px;
  padding: 0 32px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  border: none;
  background: transparent;
  cursor: pointer;
  padding: 0;
  color: inherit;
  transition: opacity 0.2s;
}

.brand:hover {
  opacity: 0.85;
}

.brand-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 0;
  background: linear-gradient(145deg, rgb(var(--primary-5)), rgb(var(--primary-7)));
  color: #fff;
  font-weight: 700;
  box-shadow: 0 8px 20px rgba(var(--primary-6), 0.35);
}

.brand-text {
  font-size: 15px;
  font-weight: 650;
  letter-spacing: 0.02em;
}

.stage {
  position: relative;
  z-index: 2;
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: calc(100vh - 68px);
  padding: 24px 20px 72px;
}

.card {
  width: min(100%, 480px);
  padding: 40px 36px 32px;
  text-align: center;
  border-radius: 0;
  background: rgba(15, 23, 42, 0.72);
  border: 1px solid rgba(148, 163, 184, 0.18);
  box-shadow:
    0 24px 60px rgba(2, 6, 23, 0.45),
    inset 0 1px 0 rgba(255, 255, 255, 0.06);
  backdrop-filter: blur(18px);
  opacity: 0;
  transform: translateY(18px) scale(0.98);
  transition:
    opacity 0.45s ease,
    transform 0.45s cubic-bezier(0.22, 1, 0.36, 1);
}

.card.is-ready {
  opacity: 1;
  transform: translateY(0) scale(1);
}

.code-stage {
  position: relative;
  width: 128px;
  height: 108px;
  margin: 0 auto 22px;
  display: grid;
  place-items: center;
}

.pulse {
  position: absolute;
  inset: 4px;
  border-radius: 0;
  border: 1px solid rgba(251, 146, 60, 0.45);
  animation: pulseRing 2.4s ease-out infinite;
}

.pulse-2 {
  animation-delay: 1.1s;
}

.code-core {
  position: relative;
  z-index: 1;
  min-width: 108px;
  height: 72px;
  padding: 0 18px;
  border-radius: 0;
  display: grid;
  place-items: center;
  font-size: 36px;
  font-weight: 800;
  letter-spacing: 0.04em;
  color: #fff;
  background: linear-gradient(160deg, #fb923c, #ea580c);
  box-shadow:
    0 0 0 8px rgba(249, 115, 22, 0.14),
    0 16px 36px rgba(234, 88, 12, 0.35);
  animation: floatIcon 3.2s ease-in-out infinite;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 28px;
  padding: 0 12px;
  border-radius: 0;
  background: rgba(249, 115, 22, 0.14);
  border: 1px solid rgba(251, 146, 60, 0.28);
  color: #fdba74;
  font-size: 12px;
  font-weight: 650;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #fb923c;
  box-shadow: 0 0 0 0 rgba(251, 146, 60, 0.7);
  animation: blink 1.6s ease-out infinite;
}

.title {
  margin: 16px 0 10px;
  font-size: 32px;
  line-height: 1.2;
  font-weight: 760;
  letter-spacing: -0.02em;
  color: #f8fafc;
}

.desc {
  margin: 0 auto;
  max-width: 360px;
  color: #94a3b8;
  font-size: 14px;
  line-height: 1.75;
}

.hints {
  margin: 18px auto 0;
  padding: 12px 16px;
  max-width: 360px;
  text-align: left;
  list-style: none;
  background: rgba(148, 163, 184, 0.08);
  border: 1px solid rgba(148, 163, 184, 0.14);
  color: #94a3b8;
  font-size: 12px;
  line-height: 1.7;
}

.hints li {
  position: relative;
  padding-left: 14px;
}

.hints li::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0.55em;
  width: 5px;
  height: 5px;
  background: #fb923c;
}

.actions {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 28px;
}

.primary-btn {
  min-width: 132px;
  box-shadow: 0 10px 24px rgba(var(--primary-6), 0.35);
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease;
}

.primary-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 14px 28px rgba(var(--primary-6), 0.45);
}

.ghost-btn {
  min-width: 120px;
  color: #e2e8f0 !important;
  background: rgba(148, 163, 184, 0.1) !important;
  border-color: rgba(148, 163, 184, 0.28) !important;
  transition:
    transform 0.18s ease,
    background 0.18s ease;
}

.ghost-btn:hover {
  transform: translateY(-1px);
  background: rgba(148, 163, 184, 0.18) !important;
}

.footnote {
  margin: 22px 0 0;
  color: #64748b;
  font-size: 12px;
}

@keyframes pulseRing {
  0% {
    transform: scale(0.86);
    opacity: 0.7;
  }
  100% {
    transform: scale(1.28);
    opacity: 0;
  }
}

@keyframes floatIcon {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-5px);
  }
}

@keyframes blink {
  0% {
    box-shadow: 0 0 0 0 rgba(251, 146, 60, 0.55);
  }
  70% {
    box-shadow: 0 0 0 8px rgba(251, 146, 60, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(251, 146, 60, 0);
  }
}

@keyframes drift {
  0%,
  100% {
    transform: translateX(-70%) translateY(0);
  }
  50% {
    transform: translateX(-62%) translateY(18px);
  }
}

@media (max-width: 640px) {
  .top-bar {
    padding: 0 20px;
  }

  .card {
    padding: 32px 22px 28px;
  }

  .title {
    font-size: 26px;
  }
}
</style>
