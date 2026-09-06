<template>
  <div class="session-page">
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
        <div class="icon-stage" aria-hidden="true">
          <span class="pulse pulse-1" />
          <span class="pulse pulse-2" />
          <div class="icon-core">
            <icon-clock-circle class="icon" />
          </div>
        </div>

        <div class="status-pill">
          <span class="status-dot" />
          会话已结束
        </div>

        <h1 class="title">登录已过期</h1>
        <p class="desc">
          当前登录状态已失效。为保障账号安全，请重新登录后再继续操作。
        </p>

        <div class="actions">
          <a-button type="primary" size="large" class="primary-btn" @click="goLogin">
            重新登录 →
          </a-button>
          <a-button size="large" class="ghost-btn" @click="goHome">
            返回首页
          </a-button>
        </div>

        <p class="footnote">
          {{
            redirectPath
              ? '登录后将自动返回你刚才访问的页面'
              : '登录后将进入工作台'
          }}
        </p>
      </section>
    </main>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconClockCircle } from '@arco-design/web-vue/es/icon'
import { isSafeRedirectPath } from '@/utils/authRedirect'

const route = useRoute()
const router = useRouter()
const ready = ref(false)

const redirectPath = computed(() => {
  const value = typeof route.query.redirect === 'string' ? route.query.redirect : ''
  return isSafeRedirectPath(value) ? value : ''
})

onMounted(() => {
  requestAnimationFrame(() => {
    ready.value = true
  })
})

const goLogin = () => {
  router.replace({
    name: 'LoginPage',
    query: redirectPath.value ? { redirect: redirectPath.value } : undefined,
  })
}

const goHome = () => {
  router.replace({ name: 'ProductPage' })
}
</script>

<style scoped>
.session-page {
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
  background: rgba(37, 99, 235, 0.35);
  animation: drift 8s ease-in-out infinite;
}

.bg-orb-b {
  width: 360px;
  height: 360px;
  right: 8%;
  bottom: -80px;
  background: rgba(14, 165, 233, 0.22);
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
  background: var(--brand-gradient);
  color: #fff;
  font-weight: 700;
  box-shadow: 0 8px 20px var(--brand-primary-glow);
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

.icon-stage {
  position: relative;
  width: 108px;
  height: 108px;
  margin: 0 auto 22px;
  display: grid;
  place-items: center;
}

.pulse {
  position: absolute;
  inset: 8px;
  border-radius: 50%;
  border: 1px solid rgba(96, 165, 250, 0.45);
  animation: pulseRing 2.4s ease-out infinite;
}

.pulse-2 {
  animation-delay: 1.1s;
}

.icon-core {
  position: relative;
  z-index: 1;
  width: 72px;
  height: 72px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: linear-gradient(160deg, rgb(var(--primary-6)), rgb(var(--primary-4)));
  box-shadow:
    0 0 0 8px rgba(37, 99, 235, 0.16),
    0 16px 36px rgba(37, 99, 235, 0.4);
  animation: floatIcon 3.2s ease-in-out infinite;
}

.icon {
  font-size: 34px;
  color: #fff;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 28px;
  padding: 0 12px;
  border-radius: 999px;
  background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(248, 113, 113, 0.28);
  color: #fca5a5;
  font-size: 12px;
  font-weight: 650;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #f87171;
  box-shadow: 0 0 0 0 rgba(248, 113, 113, 0.7);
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

.actions {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 30px;
}

.primary-btn {
  min-width: 148px;
  box-shadow: 0 10px 24px rgba(37, 99, 235, 0.35);
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease;
}

.primary-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 14px 28px rgba(37, 99, 235, 0.45);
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
    box-shadow: 0 0 0 0 rgba(248, 113, 113, 0.55);
  }
  70% {
    box-shadow: 0 0 0 8px rgba(248, 113, 113, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(248, 113, 113, 0);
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
