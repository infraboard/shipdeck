<template>
  <div class="login-page">
    <div class="decoration-circle circle-1" />
    <div class="decoration-circle circle-2" />
    <div class="decoration-wave" />

    <div class="login-shell">
      <!-- 品牌展示区 -->
      <section class="brand-panel">
        <div class="brand-content">
          <div class="brand-logo" @click="goHome">
            <div class="logo-icon">
              <icon-apps />
            </div>
            <div>
              <h1 class="brand-name">
                <span class="brand-name-accent">研发交付</span>平台
              </h1>
              <p class="brand-slogan">DevOps Delivery Platform</p>
            </div>
          </div>

          <h2 class="brand-headline">
            统一研发交付入口
            <span>安全 · 高效 · 可观测</span>
          </h2>
          <p class="brand-desc">
            登录后即可管理流水线、部署任务与团队协作，让每一次发布都稳定可控。
          </p>

          <ul class="brand-features">
            <li v-for="item in highlights" :key="item.title">
              <div class="feature-icon">
                <component :is="item.icon" />
              </div>
              <div>
                <div class="feature-title">{{ item.title }}</div>
                <div class="feature-desc">{{ item.desc }}</div>
              </div>
            </li>
          </ul>
        </div>
      </section>

      <!-- 登录表单区 -->
      <section class="form-panel">
        <a-button type="text" class="back-btn" @click="goHome">
          <template #icon><icon-arrow-left /></template>
          返回首页
        </a-button>

        <div class="login-card">
          <div class="login-header">
            <h2 class="login-title">欢迎登录</h2>
            <p class="login-subtitle">使用企业账号访问研发交付控制台</p>
          </div>

          <a-form class="login-form" :model="form" size="large" @submit="handleSubmit">
            <a-form-item
              hide-label
              field="parameter.username"
              :rules="{ required: true, message: '请输入用户名' }"
            >
              <a-input v-model="form.parameter.username" placeholder="用户名 / 邮箱" allow-clear>
                <template #prefix>
                  <icon-user class="input-icon" />
                </template>
              </a-input>
            </a-form-item>

            <a-form-item
              hide-label
              field="parameter.password"
              :rules="{ required: true, message: '请输入密码' }"
            >
              <a-input-password
                v-model="form.parameter.password"
                :invisible-button="false"
                placeholder="登录密码"
                allow-clear
              >
                <template #prefix>
                  <icon-lock class="input-icon" />
                </template>
              </a-input-password>
            </a-form-item>

            <div class="form-actions">
              <a-form-item hide-label field="remember">
                <a-checkbox v-model="form.remember">记住我</a-checkbox>
              </a-form-item>
              <a-link class="forgot-password-link">忘记密码？</a-link>
            </div>

            <a-form-item hide-label>
              <a-button
                type="primary"
                long
                html-type="submit"
                class="login-btn"
                :loading="submitting"
              >
                登 录
              </a-button>
            </a-form-item>

            <div class="other-login-methods">
              <a-divider orientation="center">其他登录方式</a-divider>
              <div class="oauth-icons">
                <a-tooltip v-for="oauth in oauthProviders" :key="oauth.name" :content="oauth.tip">
                  <a-button class="oauth-btn" @click="handleOAuth(oauth.name)">
                    <component :is="oauth.icon" />
                  </a-button>
                </a-tooltip>
              </div>
            </div>
          </a-form>
        </div>

        <p class="login-footer">© 2026 研发交付平台 · 让软件交付更高效</p>
      </section>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconApps,
  IconArrowLeft,
  IconUser,
  IconLock,
  IconGitlab,
  IconGithub,
  IconUserGroup,
  IconSync,
  IconSafe,
  IconDashboard,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import token from '@/stores/token'
import app from '@/stores/app'
import { isSafeRedirectPath } from '@/utils/authRedirect'

const router = useRouter()
const route = useRoute()
const submitting = ref(false)

const form = ref({
  issuer: 'password',
  parameter: {
    username: '',
    password: '',
  },
  source: 1,
  remember: false,
})

const highlights = [
  { icon: IconSync, title: '流水线一目了然', desc: '构建、测试、部署状态实时可见' },
  { icon: IconSafe, title: '企业级安全', desc: '统一身份认证与权限管控' },
  { icon: IconDashboard, title: '交付数据驱动', desc: '发布效率与质量指标一屏掌握' },
]

const oauthProviders = [
  { name: 'GitLab', icon: IconGitlab, tip: 'GitLab 登录' },
  { name: 'GitHub', icon: IconGithub, tip: 'GitHub 登录' },
  { name: 'LDAP', icon: IconUserGroup, tip: 'LDAP 登录' },
]

function goHome() {
  router.push({ name: 'ProductPage' })
}

function handleOAuth(name) {
  Message.info(`${name} 登录即将上线`)
}

const handleSubmit = async (data) => {
  // 表单校验一定要是通过的
  if (data.errors != null) return

  submitting.value = true
  try {
    const resp = await API.mcenter.Login(data.values)
    if (!resp?.access_token) return
    token.value = resp
    app.value.current_system = 'DashBoard'
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    if (isSafeRedirectPath(redirect)) {
      router.replace(redirect)
    } else {
      router.replace({ name: 'DashboardPage' })
    }
  } catch {
    // 错误信息已在 client 拦截器中展示
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="less" scoped>
.login-page {
  min-height: 100vh;
  background: var(--brand-stage-bg);
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: stretch;
  justify-content: center;
  padding: 0;
  box-sizing: border-box;

  .decoration-circle {
    position: absolute;
    border-radius: 50%;
    pointer-events: none;
    z-index: 0;

    &.circle-1 {
      width: 720px;
      height: 720px;
      top: -280px;
      left: -200px;
      background: radial-gradient(circle, rgba(255, 255, 255, 0.14) 0%, transparent 68%);
    }

    &.circle-2 {
      width: 560px;
      height: 560px;
      bottom: -200px;
      right: -120px;
      background: radial-gradient(circle, rgba(255, 255, 255, 0.1) 0%, transparent 70%);
    }
  }

  .decoration-wave {
    position: absolute;
    bottom: 0;
    left: 0;
    width: 100%;
    height: 100px;
    background: url('@/assets/svg/wave.svg') repeat-x;
    background-size: 1200px 120px;
    opacity: 0.18;
    filter: brightness(2);
    pointer-events: none;
    z-index: 0;
  }
}

.login-shell {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 1120px;
  min-height: 100vh;
  margin: 0 auto;
  display: grid;
  grid-template-columns: 1.15fr 0.85fr;
  align-items: center;
  gap: 0;
  padding: 48px 40px;
  box-sizing: border-box;
  background: transparent;
  border: none;
  box-shadow: none;
  border-radius: 0;
}

.brand-panel {
  padding: 24px 48px 24px 8px;
  background: transparent;
  color: #fff;
  display: flex;
  align-items: center;

  .brand-content {
    width: 100%;
    max-width: 480px;
  }

  .brand-logo {
    display: flex;
    align-items: center;
    gap: 14px;
    margin-bottom: 48px;
    cursor: pointer;

    .logo-icon {
      width: 48px;
      height: 48px;
      border-radius: 0;
      background: rgba(255, 255, 255, 0.18);
      backdrop-filter: blur(8px);
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 22px;
      border: 1px solid rgba(255, 255, 255, 0.22);
      box-shadow: 0 8px 24px rgba(0, 0, 0, 0.16);
    }

    .brand-name {
      margin: 0;
      font-size: 22px;
      font-weight: 600;
      line-height: 1.2;
    }

    .brand-name-accent {
      font-weight: 700;
      letter-spacing: -0.02em;
    }

    .brand-slogan {
      margin: 4px 0 0;
      font-size: 12px;
      opacity: 0.78;
      letter-spacing: 0.6px;
      text-transform: uppercase;
    }
  }

  .brand-headline {
    margin: 0 0 14px;
    font-size: 34px;
    font-weight: 700;
    line-height: 1.28;
    letter-spacing: -0.02em;

    span {
      display: block;
      margin-top: 10px;
      font-size: 18px;
      font-weight: 500;
      opacity: 0.88;
      letter-spacing: 0.04em;
    }
  }

  .brand-desc {
    margin: 0 0 40px;
    font-size: 15px;
    line-height: 1.75;
    opacity: 0.86;
    max-width: 420px;
  }

  .brand-features {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 18px;

    li {
      display: flex;
      align-items: flex-start;
      gap: 14px;
    }

    .feature-icon {
      width: 40px;
      height: 40px;
      border-radius: 0;
      background: rgba(255, 255, 255, 0.14);
      border: 1px solid rgba(255, 255, 255, 0.16);
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;
      font-size: 18px;
    }

    .feature-title {
      font-size: 14px;
      font-weight: 600;
      margin-bottom: 2px;
    }

    .feature-desc {
      font-size: 12px;
      opacity: 0.78;
      line-height: 1.5;
    }
  }
}

.form-panel {
  background: #fff;
  padding: 40px 36px 28px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  position: relative;
  min-height: 560px;
  border-radius: 0;
  box-shadow:
    0 24px 64px rgba(var(--primary-9), 0.35),
    0 0 0 1px rgba(255, 255, 255, 0.12);
  border-left: 4px solid rgba(255, 255, 255, 0.55);

  .back-btn {
    position: absolute;
    top: 16px;
    left: 16px;
    color: var(--color-text-3);
    padding: 0 8px;

    &:hover {
      color: rgb(var(--primary-6));
    }
  }
}

.login-card {
  width: 100%;
  max-width: 360px;
  margin: 0 auto;
}

.login-header {
  text-align: left;
  margin-bottom: 28px;
  padding-top: 12px;

  .login-title {
    margin: 0 0 8px;
    font-size: 24px;
    font-weight: 650;
    color: var(--color-text-1);
  }

  .login-subtitle {
    margin: 0;
    font-size: 14px;
    color: var(--color-text-3);
  }
}

.login-form {
  :deep(.arco-input-wrapper),
  :deep(.arco-input-password) {
    border-radius: 0;
    background: var(--color-fill-1);
    border-color: transparent;

    &:hover,
    &.arco-input-focus {
      background: #fff;
      border-color: rgb(var(--primary-6));
    }
  }

  .input-icon {
    color: var(--color-text-3);
  }

  .form-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;

    :deep(.arco-form-item) {
      margin-bottom: 0;
      flex: 1;
      min-width: 0;
    }

    .forgot-password-link {
      flex-shrink: 0;
      white-space: nowrap;
    }
  }

  .login-btn {
    height: 44px;
    font-size: 15px;
    font-weight: 500;
    margin-top: 4px;
    background: var(--brand-gradient-cta);
    border: none;
    box-shadow: 0 4px 14px rgba(var(--primary-6), 0.3);

    &:hover {
      background: var(--brand-gradient-cta-hover);
    }
  }

  .other-login-methods {
    margin-top: 8px;

    :deep(.arco-divider-text) {
      font-size: 12px;
      color: var(--color-text-4);
    }
  }

  .oauth-icons {
    display: flex;
    justify-content: flex-start;
    gap: 12px;
    margin-top: 4px;
  }

  .oauth-btn {
    width: 40px;
    height: 40px;
    color: var(--color-text-2);
    background: var(--color-fill-2);
    border: 1px solid var(--color-border-2);
    border-radius: 0;
    transition: all 0.2s;

    &:hover {
      color: rgb(var(--primary-6));
      border-color: rgb(var(--primary-6));
      background: rgb(var(--primary-1));
    }
  }
}

.login-footer {
  margin: 28px auto 0;
  text-align: left;
  font-size: 12px;
  color: var(--color-text-4);
  max-width: 360px;
  width: 100%;
}

@media (max-width: 900px) {
  .login-shell {
    grid-template-columns: 1fr;
    min-height: auto;
    max-width: 100%;
    padding: 32px 20px 40px;
    gap: 24px;
  }

  .brand-panel {
    padding: 8px 4px 0;

    .brand-headline {
      font-size: 26px;

      span {
        font-size: 15px;
      }
    }

    .brand-features {
      display: none;
    }

    .brand-desc {
      margin-bottom: 0;
    }
  }

  .form-panel {
    min-height: auto;
    padding: 32px 24px 24px;
    border-left: none;
    border-top: 4px solid rgba(255, 255, 255, 0.5);
  }

  .back-btn {
    position: static;
    align-self: flex-start;
    margin-bottom: 8px;
  }
}
</style>
