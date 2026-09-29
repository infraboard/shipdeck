<template>
  <div class="fixed-header brand-header-light">
    <div class="header-content">
      <div class="logo-section">
        <span class="brand-mark" aria-hidden="true">D</span>
        <h1 class="brand-wordmark brand-wordmark-accent">研发交付平台</h1>
      </div>
      <div class="main-nav-section">
        <a-menu mode="horizontal" :selected-keys="selectedTopKeys">
          <a-menu-item v-for="item in menuItems" :key="item.key" @click="handleMenuClick(item)">
            {{ item.label }}
          </a-menu-item>
        </a-menu>
      </div>
      <div class="user-section">
        <button
          type="button"
          class="header-api-btn"
          title="ShipDeck 助手"
          aria-label="打开 ShipDeck 助手"
          @click="openGlobalAssistant"
        >
          <icon-bulb />
          <span>助手</span>
        </button>
        <a-dropdown trigger="click" position="br">
          <button type="button" class="header-api-btn" title="平台 API 文档">
            <icon-code-block />
            <span>API 文档</span>
          </button>
          <template #content>
            <div class="api-doc-panel" @click.stop>
              <div class="api-doc-panel-head">
                <strong>平台 API</strong>
                <span>OpenAPI / 在线文档，Bearer API Key 调用</span>
              </div>
              <div class="api-doc-panel-group">
                <button type="button" class="api-doc-item" @click="openApiDoc(apiDocUI)">
                  <icon-book />
                  <span class="api-doc-item-main">
                    <span class="api-doc-item-title">在线 API 文档</span>
                    <span class="api-doc-item-desc">Redoc 浏览全部接口</span>
                  </span>
                </button>
                <button type="button" class="api-doc-item" @click="openApiDoc(apiDocTryIt)">
                  <icon-play-arrow />
                  <span class="api-doc-item-main">
                    <span class="api-doc-item-title">Swagger 试用</span>
                    <span class="api-doc-item-desc">在浏览器里试调接口</span>
                  </span>
                </button>
                <button type="button" class="api-doc-item" @click="openApiDoc(apiDocOpenAPI)">
                  <icon-file />
                  <span class="api-doc-item-main">
                    <span class="api-doc-item-title">OpenAPI 规范</span>
                    <span class="api-doc-item-desc">openapi.json</span>
                  </span>
                </button>
              </div>
              <div class="api-doc-panel-divider" />
              <div class="api-doc-panel-group">
                <button type="button" class="api-doc-item" @click="goApiKeyGuide">
                  <icon-safe />
                  <span class="api-doc-item-main">
                    <span class="api-doc-item-title">获取 API Key</span>
                    <span class="api-doc-item-desc">项目管理 → 项目 → 服务账号</span>
                  </span>
                </button>
              </div>
            </div>
          </template>
        </a-dropdown>

        <a-dropdown
          v-if="showReviewBell"
          trigger="click"
          position="br"
          content-class="bell-dropdown-popup"
          :popup-visible="bellOpen"
          @popup-visible-change="onBellVisible"
        >
          <a-badge :count="bellBadgeCount" :max-count="99" :dot="false">
            <button type="button" class="header-icon-btn" aria-label="待处理审批">
              <icon-notification />
            </button>
          </a-badge>
          <template #content>
            <div class="bell-panel" @click.stop>
              <div class="bell-panel-head">
                <span>待处理审批</span>
                <span v-if="bellBadgeCount > 0" class="bell-panel-count">{{ bellBadgeCount }}</span>
              </div>
              <a-spin :loading="bellLoading" class="bell-spin" :class="{ 'is-loading': bellLoading }">
                <p v-if="bellInboxEmpty" class="bell-empty">没有待你处理的审批</p>
                <template v-else>
                  <template v-if="canReviewExecution() && bellExecItems.length">
                    <div class="bell-section-title">
                      高危 API 执行
                      <span class="bell-section-count">{{ pendingExecutionCount }}</span>
                    </div>
                    <div class="bell-list">
                      <div
                        v-for="item in bellExecItems"
                        :key="'ex-' + item.id"
                        class="bell-item"
                      >
                        <button
                          type="button"
                          class="bell-item-body"
                          @click="goExecutionInbox(item)"
                        >
                          <div class="bell-item-main">
                            <span class="bell-item-who">{{ executionApprovalTitle(item) }}</span>
                            <span class="bell-item-role">{{ executionApprovalSubtitle(item) }}</span>
                          </div>
                        </button>
                        <div class="bell-item-actions">
                          <a-button type="text" @click="goExecutionInbox(item)">去处理</a-button>
                        </div>
                      </div>
                    </div>
                    <button
                      v-if="execOverflowCount > 0"
                      type="button"
                      class="bell-overflow"
                      @click="goExecutionInbox()"
                    >
                      还有 {{ execOverflowCount }} 条，查看全部
                    </button>
                  </template>
                  <template v-if="canReview() && bellItems.length">
                    <div class="bell-section-title">
                      权限申请
                      <span class="bell-section-count">{{ pendingAccessCount }}</span>
                    </div>
                    <div class="bell-list">
                      <div
                        v-for="item in bellItems"
                        :key="'ar-' + item.id"
                        class="bell-item"
                      >
                        <button type="button" class="bell-item-body" @click="goAccessInbox">
                          <div class="bell-item-main">
                            <span class="bell-item-who">
                              {{ item.applicant_nick_name || item.applicant_name || '申请人' }}
                            </span>
                            <span class="bell-item-role">
                              申请「{{ item.target_role_display_name || item.target_role_name || '角色' }}」
                            </span>
                          </div>
                          <div v-if="item.reason" class="bell-item-reason">{{ item.reason }}</div>
                        </button>
                        <div class="bell-item-actions">
                          <a-button type="text" status="success" @click="openBellReview(item, 'approve')">
                            同意
                          </a-button>
                          <a-button type="text" status="danger" @click="openBellReview(item, 'reject')">
                            拒绝
                          </a-button>
                        </div>
                      </div>
                    </div>
                  </template>
                </template>
              </a-spin>
              <div v-if="showBellFoot" class="bell-panel-foot">
                <a-button
                  v-if="canReviewExecution() && pendingExecutionCount > 0"
                  type="text"
                  @click="goExecutionInbox()"
                >
                  执行审批全部
                </a-button>
                <a-button
                  v-if="canReview() && pendingAccessCount > 0"
                  type="text"
                  @click="goAccessInbox"
                >
                  权限申请全部
                </a-button>
              </div>
            </div>
          </template>
        </a-dropdown>
        <AccessReviewModal
          v-model:visible="reviewVisible"
          :record="reviewRecord"
          :action="reviewAction"
          @done="onBellReviewDone"
        />

        <a-dropdown
          trigger="click"
          position="br"
          :popup-visible="accountOpen"
          content-class="account-dropdown-popup"
          @popup-visible-change="onAccountVisible"
        >
          <button type="button" class="account-trigger" aria-label="账户菜单">
            <a-avatar :size="28" class="user-avatar">
              <icon-user />
            </a-avatar>
            <span class="account-trigger-name">{{ displayName }}</span>
            <icon-down class="account-trigger-caret" :class="{ 'is-open': accountOpen }" />
          </button>
          <template #content>
            <div class="account-panel" @click.stop>
              <div class="account-panel-head">
                <a-avatar :size="40" class="account-panel-avatar">
                  <icon-user />
                </a-avatar>
                <div class="account-panel-meta">
                  <div class="account-panel-name">{{ displayName }}</div>
                  <div class="account-panel-sub">{{ accountSubLine }}</div>
                  <div class="account-panel-tags">
                    <a-tag v-if="isAdmin" size="small" color="orangered">系统管理员</a-tag>
                    <a-tag size="small" color="arcoblue">{{ currentNamespace }}</a-tag>
                  </div>
                </div>
              </div>

              <div class="account-panel-group">
                <button
                  v-for="item in accountNavItems"
                  :key="item.key"
                  type="button"
                  class="account-menu-item"
                  @click="runAccountAction(item)"
                >
                  <span class="account-menu-icon">
                    <component :is="item.icon" />
                  </span>
                  <span class="account-menu-label">{{ item.label }}</span>
                  <a-badge
                    v-if="item.badge"
                    :count="item.badge"
                    :max-count="99"
                    class="account-menu-badge"
                  />
                </button>
              </div>

              <div class="account-panel-divider" />

              <div class="account-panel-group">
                <button
                  type="button"
                  class="account-menu-item is-danger"
                  @click="runAccountAction(logoutItem)"
                >
                  <span class="account-menu-icon">
                    <icon-export />
                  </span>
                  <span class="account-menu-label">退出登录</span>
                </button>
              </div>
            </div>
          </template>
        </a-dropdown>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { Message } from '@arco-design/web-vue'
import {
  IconUser,
  IconNotification,
  IconDown,
  IconSafe,
  IconFile,
  IconUserGroup,
  IconExport,
  IconCodeBlock,
  IconBook,
  IconPlayArrow,
  IconBulb,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import token from '@/stores/token'
import app, { TOP_NAV_SYSTEM_KEYS } from '@/stores/app'
import { useRouter } from 'vue-router'
import { useAuthzStore } from '@/stores/authz'
import { isSystemVisibleInAuthz } from '@/utils/perm'
import { usePendingAccessRequests } from '@/composables/usePendingAccessRequests'
import { usePendingExecutionApprovals } from '@/composables/usePendingExecutionApprovals'
import AccessReviewModal from '@/components/AccessReviewModal.vue'
import { goCurrentNamespaceMembers, goCurrentNamespaceExecutionApprovals } from '@/utils/namespaceNav'
import { useAssistant } from '@/composables/useAssistant'
import {
  executionApprovalTitle,
  executionApprovalSubtitle,
} from '@/utils/executionApproval'
import { ensureInstanceOpsCatalog } from '@/utils/instanceOps'

const router = useRouter()
const assistant = useAssistant()
const authzStore = useAuthzStore()
const { count: pendingAccessCount, canReview, refresh } = usePendingAccessRequests()
const {
  count: pendingExecutionCount,
  refresh: refreshPendingExecution,
  canReview: canReviewExecution,
} = usePendingExecutionApprovals()
const emit = defineEmits(['system-change', 'user-option-click'])

/** 与服务账号 API Key 详情页同源默认路径，全局入口避免再钻进 Key 详情 */
const apiDocUI = '/api/devops-server/v1/apidoc/ui.html'
const apiDocTryIt = '/api/devops-server/v1/apidoc/swagger.html'
const apiDocOpenAPI = '/api/devops-server/v1/apidoc/openapi.json'

const openApiDoc = (url) => {
  if (!url) return
  window.open(url, '_blank', 'noopener,noreferrer')
}

const goApiKeyGuide = () => {
  Message.info('在项目详情中打开服务账号，即可创建与管理 API Key')
  router.push({ name: 'ProjectList' })
}

const openGlobalAssistant = () => {
  assistant.open({
    namespace: token.value?.namespace_name || 'default',
    surface: 'generic',
    resource_kind: '',
    resource_id: '',
    preset_prompt: '',
  })
}

const showReviewBell = computed(
  () => authzStore.loaded && (canReview() || canReviewExecution()),
)
const bellBadgeCount = computed(
  () => Number(pendingAccessCount.value || 0) + Number(pendingExecutionCount.value || 0),
)
const bellOpen = ref(false)
const bellLoading = ref(false)
const bellItems = ref([])
const bellExecItems = ref([])
const bellInboxEmpty = computed(
  () =>
    !bellLoading.value &&
    !(canReview() && bellItems.value.length) &&
    !(canReviewExecution() && bellExecItems.value.length),
)
const showBellFoot = computed(
  () =>
    (canReviewExecution() && Number(pendingExecutionCount.value || 0) > 0) ||
    (canReview() && Number(pendingAccessCount.value || 0) > 0),
)
const BELL_PAGE_SIZE = 8

const execOverflowCount = computed(() => {
  const shown = bellExecItems.value.length
  const total = Number(pendingExecutionCount.value || 0)
  if (shown === 0 || shown < BELL_PAGE_SIZE) return 0
  return Math.max(0, total - shown)
})
const reviewVisible = ref(false)
const reviewAction = ref('approve')
const reviewRecord = ref(null)
const accountOpen = ref(false)

const displayName = computed(
  () => token.value?.nick_name || token.value?.user_name || '用户',
)
const accountSubLine = computed(() => {
  const name = token.value?.user_name
  if (name && name !== displayName.value) return `@${name}`
  return '当前登录账户'
})
const isAdmin = computed(() => !!(token.value?.is_admin || authzStore.isAdmin))
const currentNamespace = computed(() => token.value?.namespace_name || 'default')

const loadBellItems = async () => {
  try {
    bellLoading.value = true
    await ensureInstanceOpsCatalog()
    const ns = token.value?.namespace_name
    const tasks = []
    if (canReview()) {
      tasks.push(
        refresh().then(async () => {
          const data = await API.mcenter.AccessRequestList({
            status: 'pending',
            namespace: ns,
            page_number: 1,
            page_size: BELL_PAGE_SIZE,
          })
          bellItems.value = data?.items || []
        }),
      )
    } else {
      bellItems.value = []
    }
    if (canReviewExecution()) {
      tasks.push(
        refreshPendingExecution().then(async () => {
          const data = await API.mcenter.ExecutionApprovalList({
            status: 'pending',
            namespace: ns,
            page_number: 1,
            page_size: BELL_PAGE_SIZE,
          })
          bellExecItems.value = data?.items || []
        }),
      )
    } else {
      bellExecItems.value = []
    }
    await Promise.all(tasks)
  } catch {
    bellItems.value = []
    bellExecItems.value = []
  } finally {
    bellLoading.value = false
  }
}

const onBellVisible = async (visible) => {
  bellOpen.value = visible
  if (visible) await loadBellItems()
}

const onAccountVisible = (visible) => {
  accountOpen.value = visible
}

const goAccessInbox = async () => {
  bellOpen.value = false
  accountOpen.value = false
  try {
    await goCurrentNamespaceMembers(router)
  } catch {
    Message.error('打开空间成员失败')
  }
}

const goExecutionInbox = async (item) => {
  bellOpen.value = false
  accountOpen.value = false
  try {
    const extra = { status: 'pending' }
    if (item?.id) extra.focus = String(item.id)
    await goCurrentNamespaceExecutionApprovals(router, extra)
  } catch {
    Message.error('打开执行审批失败')
  }
}

const openBellReview = (item, action) => {
  reviewRecord.value = item
  reviewAction.value = action
  reviewVisible.value = true
}

const onBellReviewDone = async () => {
  await loadBellItems()
}

const menuItems = computed(() => {
  const systemMenu = app.value.system_menu || []
  const topKeySet = new Set(TOP_NAV_SYSTEM_KEYS)
  const treeByKey = new Map(
    (authzStore.menuTree || []).map((s) => [s.key, s]),
  )
  return systemMenu
    .filter((item) => topKeySet.has(item.key) && !item.hiddenFromTopNav)
    .filter((item) => {
      if (!authzStore.loaded) return true
      return isSystemVisibleInAuthz(item.key, authzStore)
    })
    .map((item) => ({
      key: item.key,
      // 标题优先跟 MenuCatalog，避免前后端文案漂移
      label: treeByKey.get(item.key)?.title || item.title,
    }))
})

const selectedTopKeys = computed(() => {
  const current = app.value.current_system
  return menuItems.value.some((item) => item.key === current) ? [current] : []
})

const accountNavItems = computed(() => {
  const items = [
    {
      key: 'profile',
      label: '个人中心',
      icon: IconUser,
      handler: () => emit('user-option-click', 'profile'),
    },
    {
      key: 'my-authz',
      label: '我的权限',
      icon: IconSafe,
      handler: () => emit('user-option-click', 'my-authz'),
    },
  ]
  // 个人面入口：登录即可见，不跟当前空间能力裁剪（与侧栏 ProfileSystem 一致）
  items.push({
    key: 'access-request',
    label: '我的申请',
    icon: IconFile,
    handler: () => emit('user-option-click', 'access-request'),
  })
  if (authzStore.canReviewAccess() && pendingAccessCount.value > 0) {
    items.push({
      key: 'space-review',
      label: '空间审批',
      icon: IconUserGroup,
      badge: pendingAccessCount.value,
      handler: () => emit('user-option-click', 'space-review'),
    })
  }
  if (authzStore.canReviewExecution() && pendingExecutionCount.value > 0) {
    items.push({
      key: 'execution-review',
      label: '执行审批',
      icon: IconSafe,
      badge: pendingExecutionCount.value,
      handler: () => emit('user-option-click', 'execution-review'),
    })
  }
  return items
})

const logoutItem = {
  key: 'logout',
  handler: () => {
    token.value = null
    router.push({ name: 'LoginPage' })
  },
}

const runAccountAction = (item) => {
  accountOpen.value = false
  item?.handler?.()
}

const handleMenuClick = (menuItem) => {
  app.value.current_system = menuItem.key
  emit('system-change', menuItem.key)
}
</script>

<style lang="less" scoped>
.fixed-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 60px;
  background-color: var(--brand-header-bg, #fff);
  border-bottom: 1px solid var(--brand-header-border, #e5e6eb);
  box-shadow: none;
  z-index: 100;

  .header-content {
    max-width: 100%;
    height: 100%;
    padding: 0 24px;
    margin: 0 auto;
    display: flex;
    align-items: center;

    .logo-section {
      display: flex;
      align-items: center;
      gap: 10px;
      flex-shrink: 0;
    }

    .main-nav-section {
      flex: 1;
      margin: 0 40px;
      overflow-x: auto;
      overflow-y: hidden;

      :deep(.arco-menu),
      :deep(.arco-menu-horizontal),
      :deep(.arco-menu-inner) {
        height: 60px;
        background: transparent !important;
        border-bottom: none !important;
        box-shadow: none !important;
      }

      :deep(.arco-menu-item) {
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
      gap: 12px;
      flex-shrink: 0;
    }

    .header-api-btn {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      height: 32px;
      padding: 0 8px;
      border: none;
      background: transparent;
      color: var(--color-text-2);
      font-size: 13px;
      font-weight: 400;
      line-height: 1;
      cursor: pointer;
      transition: color 0.2s, background 0.2s;

      &:hover {
        color: rgb(var(--primary-6));
        background: rgba(var(--primary-6), 0.08);
      }

      :deep(.arco-icon) {
        font-size: 16px;
      }
    }

    .header-icon-btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 32px;
      height: 32px;
      padding: 0;
      border: none;
      background: transparent;
      color: var(--color-text-2);
      cursor: pointer;
      transition: color 0.2s, background 0.2s;

      &:hover {
        color: rgb(var(--primary-6));
        background: rgba(var(--primary-6), 0.08);
      }

      :deep(.arco-icon) {
        font-size: 18px;
      }
    }

    .account-trigger {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      max-width: 180px;
      height: 36px;
      padding: 0 8px 0 4px;
      border: 1px solid transparent;
      background: transparent;
      color: var(--color-text-1);
      cursor: pointer;
      transition: background 0.2s, border-color 0.2s;

      &:hover {
        background: var(--color-fill-1);
        border-color: var(--color-border-2);
      }
    }

    .account-trigger-name {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      font-size: 13px;
      font-weight: 500;
      text-align: left;
    }

    @media (max-width: 768px) {
      .account-trigger-name,
      .account-trigger-caret {
        display: none;
      }

      .account-trigger {
        max-width: none;
        width: 36px;
        padding: 0;
        justify-content: center;
      }
    }

    .account-trigger-caret {
      flex-shrink: 0;
      font-size: 12px;
      color: var(--color-text-3);
      transition: transform 0.2s;

      &.is-open {
        transform: rotate(180deg);
      }
    }

    .user-avatar {
      flex-shrink: 0;
      background: rgba(var(--primary-6), 0.1);
      color: rgb(var(--primary-6));
      border: none;
    }
  }
}

.account-panel {
  width: 280px;
  max-width: 90vw;
  padding: 0;
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.account-panel-head {
  display: flex;
  gap: 12px;
  padding: 14px 14px 12px;
  border-bottom: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.account-panel-avatar {
  flex-shrink: 0;
  background: rgba(var(--primary-6), 0.12);
  color: rgb(var(--primary-6));
}

.account-panel-meta {
  flex: 1;
  min-width: 0;
}

.account-panel-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-panel-sub {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-panel-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.account-panel-group {
  padding: 6px;
}

.account-panel-divider {
  height: 1px;
  background: var(--color-border-2);
}

.account-menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 9px 10px;
  border: none;
  background: transparent;
  color: var(--color-text-1);
  cursor: pointer;
  text-align: left;
  transition: background 0.15s;

  &:hover {
    background: rgba(var(--primary-6), 0.06);
  }

  &.is-danger {
    color: rgb(var(--red-6));

    .account-menu-icon {
      color: rgb(var(--red-6));
    }

    &:hover {
      background: rgba(var(--red-6), 0.06);
    }
  }
}

.account-menu-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  color: var(--color-text-3);
  font-size: 16px;
}

.account-menu-label {
  flex: 1;
  min-width: 0;
  font-size: 13px;
}

.account-menu-badge {
  flex-shrink: 0;
}

.bell-panel {
  width: 320px;
  max-width: calc(100vw - 24px);
  max-height: 360px;
  padding: 0;
  background: #fff;
  border: 1px solid var(--color-border-2);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.bell-panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 40px;
  padding: 0 12px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  border-bottom: 1px solid var(--color-border-2);
}

.bell-panel-count,
.bell-section-count {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-3);
  line-height: 1;
}

.bell-spin {
  display: block;
  min-height: 0;
}

.bell-spin.is-loading {
  min-height: 72px;
}

.bell-section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 32px;
  padding: 0 12px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
}

.bell-empty {
  margin: 0;
  padding: 20px 12px;
  text-align: center;
  font-size: 13px;
  color: var(--color-text-3);
}

.bell-overflow {
  display: flex;
  align-items: center;
  width: 100%;
  height: 32px;
  padding: 0 12px;
  border: none;
  background: transparent;
  color: rgb(var(--primary-6));
  font-size: 12px;
  cursor: pointer;
  text-align: left;
}

.bell-list {
  max-height: 192px;
  overflow-y: auto;
}

.bell-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 48px;
  padding: 6px 4px 6px 12px;
  border-bottom: 1px solid var(--color-border-1);
  background: transparent;

  &:last-child {
    border-bottom: none;
  }

  &:hover {
    background: var(--color-fill-1);
  }
}

.bell-item-body {
  flex: 1;
  min-width: 0;
  text-align: left;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
}

.bell-item-actions {
  flex-shrink: 0;
  display: flex;
  flex-direction: row;
  align-items: center;
}

.bell-item-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.bell-item-who {
  font-size: 13px;
  font-weight: 500;
  line-height: 1.3;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bell-item-role {
  font-size: 12px;
  line-height: 1.3;
  color: var(--color-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bell-item-reason {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bell-panel-foot {
  display: flex;
  border-top: 1px solid var(--color-border-2);
  padding: 0;

  :deep(.arco-btn) {
    flex: 1;
    height: 40px;
    padding: 0 12px;
    font-size: 13px;
  }

  :deep(.arco-btn + .arco-btn) {
    border-left: 1px solid var(--color-border-2);
  }
}

.api-doc-panel {
  width: 300px;
  padding: 4px 0;
}

.api-doc-panel-head {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 10px 14px 8px;
}

.api-doc-panel-head strong {
  font-size: 13px;
  color: var(--color-text-1);
}

.api-doc-panel-head span {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}

.api-doc-panel-group {
  padding: 4px 6px;
}

.api-doc-panel-divider {
  height: 1px;
  margin: 4px 0;
  background: var(--color-border-2);
}

.api-doc-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  width: 100%;
  padding: 8px 10px;
  border: none;
  background: transparent;
  color: var(--color-text-1);
  text-align: left;
  cursor: pointer;
  transition: background 0.15s;

  &:hover {
    background: rgba(var(--primary-6), 0.06);
  }

  :deep(.arco-icon) {
    margin-top: 2px;
    font-size: 16px;
    color: var(--color-text-3);
  }
}

.api-doc-item-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.api-doc-item-title {
  font-size: 13px;
  font-weight: 500;
}

.api-doc-item-desc {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>
