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
          <div class="code-core">404</div>
        </div>

        <div class="status-pill">
          <span class="status-dot" />
          页面不存在
        </div>

        <h1 class="title">找不到这个页面</h1>
        <p class="desc">
          你访问的地址可能已被移除、暂时不可用，或输入有误。请检查链接后重试。
        </p>

        <p v-if="pathHint" class="path-hint">
          请求路径：<code>{{ pathHint }}</code>
        </p>

        <div class="actions">
          <a-button type="primary" size="large" class="primary-btn" @click="goBackOrHome">
            {{ hasHistory ? '返回上一页' : '回到工作台' }} →
          </a-button>
          <a-button size="large" class="ghost-btn" @click="goHome">
            返回首页
          </a-button>
        </div>

        <p class="footnote">如果问题持续出现，请联系平台管理员</p>
      </section>
    </main>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import token from '@/stores/token'

const route = useRoute()
const router = useRouter()
const ready = ref(false)
const hasHistory = ref(false)

const pathHint = computed(() => {
  const path = typeof route.params.pathMatch === 'string'
    ? route.params.pathMatch
    : Array.isArray(route.params.pathMatch)
      ? route.params.pathMatch.join('/')
      : ''
  return path ? `/${path}` : ''
})

onMounted(() => {
  hasHistory.value = window.history.length > 1
  requestAnimationFrame(() => {
    ready.value = true
  })
})

const goHome = () => {
  router.replace({ name: 'ProductPage' })
}

const goBackOrHome = () => {
  if (hasHistory.value) {
    router.back()
    return
  }
  if (token.value?.access_token) {
    router.replace({ name: 'DashboardPage' })
    return
  }
  goHome()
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
  background: rgba(14, 165, 233, 0.28);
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
  width: min(100%, 460px);
  padding: 40px 36px 32px;
  text-align: center;
  border-radius: 24px;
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
  border-radius: 24px;
  border: 1px solid rgba(96, 165, 250, 0.4);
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
  border-radius: 18px;
  display: grid;
  place-items: center;
  font-size: 36px;
  font-weight: 800;
  letter-spacing: 0.04em;
  color: #fff;
  background: linear-gradient(160deg, rgb(var(--primary-4)), rgb(var(--primary-6)));
  box-shadow:
    0 0 0 8px rgba(14, 165, 233, 0.14),
    0 16px 36px rgba(var(--primary-6), 0.4);
  animation: floatIcon 3.2s ease-in-out infinite;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 28px;
  padding: 0 12px;
  border-radius: 999px;
  background: rgba(14, 165, 233, 0.14);
  border: 1px solid rgba(56, 189, 248, 0.28);
  color: #7dd3fc;
  font-size: 12px;
  font-weight: 650;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #38bdf8;
  box-shadow: 0 0 0 0 rgba(56, 189, 248, 0.7);
  animation: blink 1.6s ease-out infinite;
}

.title {
  margin: 16px 0 10px;
  font-size: 34px;
  line-height: 1.2;
  font-weight: 760;
  letter-spacing: -0.02em;
  color: #f8fafc;
}

.desc {
  margin: 0 auto;
  max-width: 340px;
  color: #94a3b8;
  font-size: 14px;
  line-height: 1.75;
}

.path-hint {
  margin: 14px auto 0;
  max-width: 360px;
  color: #64748b;
  font-size: 12px;
  word-break: break-all;
}

.path-hint code {
  padding: 2px 6px;
  border-radius: 6px;
  background: rgba(148, 163, 184, 0.12);
  color: #cbd5e1;
}

.actions {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 30px;
}

.primary-btn {
  min-width: 148px;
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
    box-shadow: 0 0 0 0 rgba(56, 189, 248, 0.55);
  }
  70% {
    box-shadow: 0 0 0 8px rgba(56, 189, 248, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(56, 189, 248, 0);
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
    border-radius: 20px;
  }

  .title {
    font-size: 28px;
  }
}
</style>
