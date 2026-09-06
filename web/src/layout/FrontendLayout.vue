<template>
  <div class="layout-container">
    <div class="decoration-circle circle-1" />
    <div class="decoration-circle circle-2" />
    <div class="decoration-wave" />

    <header class="fixed-header brand-header-light" :class="{ 'header-scrolled': isScrolled }">
      <div class="header-content">
        <div class="logo-section" @click="goHome">
          <span class="brand-mark" aria-hidden="true">D</span>
          <div class="logo-text">
            <h1 class="platform-name brand-wordmark brand-wordmark-accent">研发交付平台</h1>
            <span class="platform-slogan">DevOps Delivery</span>
          </div>
        </div>

        <nav class="main-nav-section">
          <a-menu
            mode="horizontal"
            :selected-keys="[activeKey]"
            :ellipsis="false"
            @menu-item-click="handleMenuClick"
          >
            <a-menu-item v-for="item in menuItems" :key="item.key">
              {{ item.label }}
            </a-menu-item>
          </a-menu>
        </nav>

        <div class="user-section">
          <a-button type="text" class="login-btn" @click="handleLogin">登录</a-button>
          <a-button type="primary" class="trial-btn" @click="handleTrial">
            免费试用
          </a-button>
          <a-button class="mobile-menu-btn" type="text" @click="drawerVisible = true">
            <icon-menu />
          </a-button>
        </div>
      </div>
    </header>

    <div class="main-content-wrapper">
      <div ref="scrollContainerRef" class="scrollable-content" @scroll="handleScroll">
        <div class="content-scroll-wrapper">
          <main class="router-view-wrapper">
            <router-view />
          </main>

          <footer class="layout-footer">
            <div class="footer-inner">
              <div class="footer-brand">
                <div class="footer-logo">
                  <icon-apps />
                  <span>研发交付平台</span>
                </div>
                <p class="footer-desc">
                  面向企业的 CI/CD 研发交付平台，助力团队实现高效、稳定、可观测的软件发布。
                </p>
              </div>

              <div class="footer-links">
                <div v-for="group in footerLinks" :key="group.title" class="footer-group">
                  <h4>{{ group.title }}</h4>
                  <a
                    v-for="link in group.items"
                    :key="link.label"
                    href="#"
                    class="footer-link"
                    @click.prevent
                  >
                    {{ link.label }}
                  </a>
                </div>
              </div>
            </div>

            <div class="footer-bottom">
              <span>© 2026 研发交付平台 · 让软件交付更高效</span>
              <div class="footer-bottom-links">
                <a href="#" @click.prevent>隐私政策</a>
                <a href="#" @click.prevent>服务条款</a>
              </div>
            </div>
          </footer>
        </div>
      </div>
    </div>

    <a-drawer
      v-model:visible="drawerVisible"
      placement="right"
      :width="280"
      :footer="false"
      unmount-on-close
    >
      <template #title>导航菜单</template>
      <a-menu :selected-keys="[activeKey]" @menu-item-click="handleDrawerMenuClick">
        <a-menu-item v-for="item in menuItems" :key="item.key">
          {{ item.label }}
        </a-menu-item>
      </a-menu>
      <div class="drawer-actions">
        <a-button long @click="handleLogin">登录</a-button>
        <a-button type="primary" long @click="handleTrial">免费试用</a-button>
      </div>
    </a-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconApps, IconMenu } from '@arco-design/web-vue/es/icon'

interface MenuItem {
  key: string
  label: string
  routeName?: string
}

const route = useRoute()
const router = useRouter()

const scrollContainerRef = ref<HTMLElement | null>(null)
const isScrolled = ref(false)
const drawerVisible = ref(false)

const menuItems: MenuItem[] = [
  { key: 'product', label: '产品', routeName: 'ProductPage' },
  { key: 'solution', label: '解决方案' },
  { key: 'pricing', label: '定价' },
  { key: 'docs', label: '文档' },
]

const footerLinks = [
  {
    title: '产品',
    items: [{ label: '功能特性' }, { label: '流水线编排' }, { label: '质量门禁' }],
  },
  {
    title: '资源',
    items: [{ label: '帮助文档' }, { label: 'API 参考' }, { label: '最佳实践' }],
  },
  {
    title: '公司',
    items: [{ label: '关于我们' }, { label: '联系我们' }, { label: '加入我们' }],
  },
]

const activeKey = computed(() => {
  if (route.name === 'ProductPage') return 'product'
  return 'product'
})

function handleScroll() {
  const el = scrollContainerRef.value
  isScrolled.value = (el?.scrollTop ?? 0) > 8
}

function goHome() {
  router.push({ name: 'ProductPage' })
}

function navigateMenu(key: string) {
  const item = menuItems.find((m) => m.key === key)
  if (item?.routeName) {
    router.push({ name: item.routeName })
    return
  }
  Message.info('功能即将上线，敬请期待')
}

function handleMenuClick(key: string) {
  navigateMenu(key)
}

function handleDrawerMenuClick(key: string) {
  drawerVisible.value = false
  navigateMenu(key)
}

function handleLogin() {
  router.push({ name: 'LoginPage' })
}

function handleTrial() {
  Message.success('已收到试用申请，顾问将尽快与您联系')
}
</script>

<style lang="less" scoped>
.layout-container {
  min-height: 100vh;
  background: linear-gradient(180deg, #f3f0f8 0%, #ebe6f4 100%);
  position: relative;
  overflow: hidden;

  .decoration-circle {
    position: fixed;
    border-radius: 50%;
    pointer-events: none;
    z-index: 0;

    &.circle-1 {
      width: 560px;
      height: 560px;
      top: -220px;
      left: -180px;
      background: radial-gradient(circle, rgba(var(--primary-6), 0.12) 0%, rgba(var(--primary-6), 0) 70%);
    }

    &.circle-2 {
      width: 420px;
      height: 420px;
      bottom: -120px;
      right: -100px;
      background: radial-gradient(circle, rgba(var(--primary-4), 0.12) 0%, rgba(var(--primary-4), 0) 70%);
    }
  }

  .decoration-wave {
    position: fixed;
    bottom: 0;
    left: 0;
    width: 100%;
    height: 70px;
    background: url('@/assets/svg/wave.svg') repeat-x;
    background-size: 1000px 100px;
    opacity: 0.08;
    pointer-events: none;
    z-index: 0;
  }
}

.fixed-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 64px;
  background-color: #fff;
  background-color: var(--brand-header-bg, #fff);
  border-bottom: 1px solid var(--brand-header-border, #e5e6eb);
  box-shadow: none;
  z-index: 100;

  &.header-scrolled {
    border-bottom-color: var(--brand-header-border, #e5e6eb);
  }

  .header-content {
    max-width: 1200px;
    height: 100%;
    padding: 0 24px;
    margin: 0 auto;
    display: flex;
    align-items: center;
    gap: 24px;
  }
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  flex-shrink: 0;

  .logo-text {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .platform-name {
    font-size: 16px;
    margin: 0;
    line-height: 1.2;
    white-space: nowrap;
  }

  .platform-slogan {
    font-size: 11px;
    color: var(--color-text-3);
    letter-spacing: 0.5px;
    text-transform: uppercase;
  }
}

.main-nav-section {
  flex: 1;
  min-width: 0;
  overflow-x: auto;

  :deep(.arco-menu),
  :deep(.arco-menu-horizontal),
  :deep(.arco-menu-inner) {
    height: 64px;
    background: transparent !important;
    border-bottom: none !important;
  }

  :deep(.arco-menu-item) {
    font-size: 14px;
    color: var(--color-text-2) !important;
    background: transparent !important;

    &:hover {
      color: rgb(var(--primary-6)) !important;
      background: transparent !important;
    }

    &.arco-menu-selected {
      color: rgb(var(--primary-6)) !important;
      font-weight: 500;
      background: transparent !important;
    }

    &.arco-menu-selected::before {
      display: none !important;
      content: none !important;
    }
  }

  :deep(.arco-menu-selected-label) {
    background-color: rgb(var(--primary-6)) !important;
    height: 2px;
  }
}

.user-section {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;

  .login-btn {
    color: var(--color-text-2);

    &:hover {
      color: rgb(var(--primary-6));
      background: rgba(var(--primary-6), 0.06);
    }
  }

  .trial-btn {
    /* 沿用全局主色 CTA */
  }

  .mobile-menu-btn {
    display: none;
    font-size: 20px;
    color: var(--color-text-1);
  }
}

.main-content-wrapper {
  padding-top: 64px;
  height: 100vh;
  position: relative;
  z-index: 1;
}

.scrollable-content {
  height: 100%;
  overflow-y: auto;

  .content-scroll-wrapper {
    min-height: 100%;
    display: flex;
    flex-direction: column;
  }
}

.router-view-wrapper {
  flex: 1;
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
  padding: 24px 24px 32px;
  box-sizing: border-box;
}

.layout-footer {
  margin-top: auto;
  background: #fff;
  border-top: 1px solid var(--color-border-2);

  .footer-inner {
    max-width: 1200px;
    margin: 0 auto;
    padding: 48px 24px 32px;
    display: grid;
    grid-template-columns: 1.2fr 2fr;
    gap: 48px;
  }

  .footer-brand {
    .footer-logo {
      display: flex;
      align-items: center;
      gap: 10px;
      font-size: 16px;
      font-weight: 600;
      color: var(--color-text-1);
      margin-bottom: 12px;

      :deep(svg) {
        font-size: 20px;
        color: rgb(var(--primary-6));
      }
    }

    .footer-desc {
      margin: 0;
      font-size: 13px;
      line-height: 1.7;
      color: var(--color-text-3);
      max-width: 280px;
    }
  }

  .footer-links {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 24px;
  }

  .footer-group {
    h4 {
      margin: 0 0 14px;
      font-size: 14px;
      font-weight: 600;
      color: var(--color-text-1);
    }
  }

  .footer-link {
    display: block;
    margin-bottom: 10px;
    font-size: 13px;
    color: var(--color-text-3);
    text-decoration: none;
    transition: color 0.2s;

    &:hover {
      color: rgb(var(--primary-6));
    }
  }

  .footer-bottom {
    max-width: 1200px;
    margin: 0 auto;
    padding: 16px 24px 20px;
    border-top: 1px solid var(--color-border-2);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
    font-size: 12px;
    color: var(--color-text-3);
  }

  .footer-bottom-links {
    display: flex;
    gap: 20px;

    a {
      color: var(--color-text-3);
      text-decoration: none;

      &:hover {
        color: rgb(var(--primary-6));
      }
    }
  }
}

.drawer-actions {
  margin-top: 24px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

@media (max-width: 900px) {
  .main-nav-section {
    display: none;
  }

  .user-section {
    .login-btn,
    .trial-btn {
      display: none;
    }

    .mobile-menu-btn {
      display: inline-flex;
    }
  }

  .layout-footer {
    .footer-inner {
      grid-template-columns: 1fr;
      gap: 32px;
      padding: 32px 20px 24px;
    }

    .footer-links {
      grid-template-columns: repeat(2, 1fr);
    }

    .footer-bottom {
      flex-direction: column;
      align-items: flex-start;
      padding: 16px 20px;
    }
  }
}

@media (max-width: 480px) {
  .logo-section .platform-slogan {
    display: none;
  }

  .router-view-wrapper {
    padding: 16px 16px 24px;
  }

  .layout-footer .footer-links {
    grid-template-columns: 1fr;
  }
}
</style>
