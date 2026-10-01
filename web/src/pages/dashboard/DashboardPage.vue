<template>
  <div class="dashboard-page page-container">
    <section class="detail-hero dashboard-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">{{ greeting }}，{{ displayName }}</h1>
          <a-tag v-if="token.is_admin" color="orangered" size="medium">管理员</a-tag>
          <a-tag color="arcoblue" size="medium">{{ currentNamespace }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          {{ todayText }} · 个人工作台，快速了解状态并进入常用功能
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="go('MyAuthzPage')">我的权限</a-button>
        <a-button @click="goMyRequests">我的申请</a-button>
        <a-button type="primary" @click="go('ProjectList')">项目空间</a-button>
      </div>
    </section>

    <a-alert
      v-if="pendingReviewBanner"
      class="dashboard-authz-alert"
      type="warning"
      show-icon
      :title="pendingReviewBanner.title"
    >
      {{ pendingReviewBanner.desc }}
      <template #action>
        <a-button type="text" @click="goPendingInbox">去处理</a-button>
      </template>
    </a-alert>

    <a-spin :loading="loading" class="dashboard-spin">
      <div class="stat-grid">
        <button
          v-for="stat in stats"
          :key="stat.key"
          type="button"
          class="stat-card"
          @click="stat.route && go(stat.route)"
        >
          <div class="stat-icon" :style="{ color: stat.color, background: stat.bg }">
            <component :is="stat.icon" />
          </div>
          <div class="stat-body">
            <div class="stat-value">{{ stat.value }}</div>
            <div class="stat-label">{{ stat.label }}</div>
          </div>
        </button>
      </div>

      <ProductModelCanvas @navigate="goProductNav" />

      <div class="dashboard-columns">
        <section class="page-panel dashboard-panel">
          <div class="panel-head">
            <h2 class="panel-title">{{ favoriteShortcuts.length ? '我的收藏' : '快捷入口' }}</h2>
            <a-button v-if="favoriteShortcuts.length" type="text" size="small" @click="go('MyFavorites')">
              管理
            </a-button>
          </div>
          <div class="shortcut-grid">
            <button
              v-for="item in displayShortcuts"
              :key="item.key || item.route"
              type="button"
              class="shortcut-item"
              @click="goShortcut(item)"
            >
              <div class="shortcut-icon" :style="{ color: item.color, background: item.bg }">
                <component :is="item.icon" />
              </div>
              <div class="shortcut-text">
                <div class="shortcut-title">{{ item.title }}</div>
                <div class="shortcut-desc">{{ item.desc }}</div>
              </div>
            </button>
          </div>
        </section>

        <section class="page-panel dashboard-panel">
          <div class="panel-head">
            <h2 class="panel-title">我的空间</h2>
            <a-button type="text" size="small" @click="go('ProjectList')">全部</a-button>
          </div>
          <div v-if="namespaces.length" class="ns-list">
            <button
              v-for="ns in namespaces.slice(0, 6)"
              :key="ns.id || ns.code"
              type="button"
              class="ns-item"
              @click="goNamespace(ns)"
            >
              <div class="ns-main">
                <span class="ns-name">{{ ns.name || ns.code }}</span>
                <a-tag v-if="ns.code === 'default'" size="small" color="orangered">系统</a-tag>
                <a-tag v-if="ns.code === currentNamespace" size="small" color="arcoblue">当前</a-tag>
              </div>
              <code class="ns-code">{{ ns.code }}</code>
            </button>
          </div>
          <a-empty v-else description="暂无可用空间" />
        </section>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  IconApps,
  IconFolder,
  IconRobot,
  IconSafe,
  IconStar,
  IconUserGroup,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import token from '@/stores/token'
import app from '@/stores/app'
import ProductModelCanvas from '@/components/ProductModelCanvas.vue'
import { useAuthzStore } from '@/stores/authz'
import { usePendingAccessRequests } from '@/composables/usePendingAccessRequests'
import { usePendingExecutionApprovals } from '@/composables/usePendingExecutionApprovals'

const router = useRouter()
const authzStore = useAuthzStore()
const { count: pendingAccessCount } = usePendingAccessRequests()
const { count: pendingExecutionCount } = usePendingExecutionApprovals()
const loading = ref(false)
const namespaces = ref([])
const agentTotal = ref(0)
const agentOnline = ref(0)
const secretTotal = ref(0)
const roleTotal = ref(0)
const favoriteShortcuts = ref([])

const displayName = computed(() => {
  return token.value?.user_name || token.value?.nick_name || '用户'
})

const currentNamespace = computed(() => token.value?.namespace_name || 'default')

const pendingReviewBanner = computed(() => {
  if (authzStore.canReviewExecution() && pendingExecutionCount.value > 0) {
    return {
      title: `当前空间有 ${pendingExecutionCount.value} 笔高危 API 执行待审批`,
      desc: '批准后可在「运维部署 → 执行审批」立即执行；脚本 / Agent 须带 ticket 重放。',
      kind: 'execution',
    }
  }
  if (!authzStore.canReviewAccess() || pendingAccessCount.value <= 0) return null
  return {
    title: `当前空间有 ${pendingAccessCount.value} 笔待审批权限申请`,
    desc: '可在项目详情「项目成员」中处理，或点顶栏铃铛。',
    kind: 'access',
  }
})

const goAccessInbox = async () => {
  try {
    const { goCurrentNamespaceMembers } = await import('@/utils/namespaceNav')
    await goCurrentNamespaceMembers(router)
  } catch {
    router.push({ name: 'ProjectList' })
  }
}

const goExecutionInbox = async () => {
  try {
    const { goCurrentNamespaceExecutionApprovals } = await import('@/utils/namespaceNav')
    await goCurrentNamespaceExecutionApprovals(router)
  } catch {
    router.push({ name: 'ExecutionApprovalList' })
  }
}

const goPendingInbox = async () => {
  if (pendingReviewBanner.value?.kind === 'execution') {
    await goExecutionInbox()
    return
  }
  await goAccessInbox()
}

const goMyRequests = () => {
  app.value.current_system = 'ProfileSystem'
  router.push({ name: 'AccessRequestList', query: { mine: 'true' } })
}

const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 12) return '上午好'
  if (hour < 18) return '下午好'
  return '晚上好'
})

const todayText = computed(() =>
  new Date().toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  }),
)

const stats = computed(() => [
  {
    key: 'ns',
    label: '我的空间',
    value: namespaces.value.length,
    route: 'ProjectList',
    icon: IconFolder,
    color: 'rgb(var(--primary-6))',
    bg: 'rgb(var(--primary-1))',
  },
  {
    key: 'agent',
    label: 'Agent 在线',
    value: `${agentOnline.value}/${agentTotal.value}`,
    route: 'AgentList',
    icon: IconRobot,
    color: '#0d9488',
    bg: 'rgba(13, 148, 136, 0.12)',
  },
  {
    key: 'secret',
    label: 'Secret',
    value: secretTotal.value,
    route: 'SecretList',
    icon: IconSafe,
    color: '#ea580c',
    bg: 'rgba(234, 88, 12, 0.12)',
  },
  {
    key: 'role',
    label: '我的角色',
    value: roleTotal.value,
    route: 'MyAuthzPage',
    icon: IconUserGroup,
    color: '#722ED1',
    bg: 'rgba(37, 99, 235, 0.12)',
  },
])

const shortcuts = computed(() => {
  const items = [
    {
      title: '项目空间',
      desc: '管理与切换研发空间',
      route: 'ProjectList',
      icon: IconFolder,
      color: 'rgb(var(--primary-6))',
      bg: 'rgb(var(--primary-1))',
    },
    {
      title: '我的权限',
      desc: '查看本空间角色与能力',
      route: 'MyAuthzPage',
      icon: IconUserGroup,
      color: '#722ED1',
      bg: 'rgba(114, 46, 209, 0.12)',
    },
    {
      title: '我的申请',
      desc: '跟踪角色申请进度',
      route: 'AccessRequestList',
      icon: IconSafe,
      color: '#ea580c',
      bg: 'rgba(234, 88, 12, 0.12)',
    },
  ]
  if (authzStore.canReviewAccess() && pendingAccessCount.value > 0) {
    items.push({
      title: '待审批申请',
      desc: `${pendingAccessCount.value} 笔 · 项目成员`,
      route: 'ProjectMembersReview',
      icon: IconUserGroup,
      color: '#d97706',
      bg: 'rgba(217, 119, 6, 0.12)',
    })
  }
  if (authzStore.canReviewExecution() && pendingExecutionCount.value > 0) {
    items.push({
      title: '执行审批',
      desc: `${pendingExecutionCount.value} 笔 · 高危 API`,
      route: 'ProjectExecutionReview',
      icon: IconSafe,
      color: '#dc2626',
      bg: 'rgba(220, 38, 38, 0.12)',
    })
  }
  items.push(
    {
      title: 'Agent',
      desc: '查看执行节点与状态',
      route: 'AgentList',
      icon: IconRobot,
      color: '#0d9488',
      bg: 'rgba(13, 148, 136, 0.12)',
    },
    {
      title: '流水线',
      desc: '进入交付流水线入口',
      route: 'PipelineManage',
      icon: IconApps,
      color: '#722ED1',
      bg: 'rgba(37, 99, 235, 0.12)',
    },
  )
  return items
})

const displayShortcuts = computed(() =>
  favoriteShortcuts.value.length ? favoriteShortcuts.value : shortcuts.value,
)

const go = (name) => {
  const systemMap = {
    ProjectList: 'ProjectSystem',
    AgentList: 'DevelopSystem',
    SecretList: 'DevelopSystem',
    PipelineManage: 'DevelopSystem',
    JobList: 'DevelopSystem',
    JobDetail: 'DevelopSystem',
    CronScheduleList: 'DevelopSystem',
    TriggerPolicyList: 'DevelopSystem',
    CronScheduleDetail: 'DevelopSystem',
    ProfilePage: 'ProfileSystem',
    MyFavorites: 'ProfileSystem',
    MyAuthzPage: 'ProfileSystem',
    AccessRequestList: 'ProfileSystem',
    AccessTokenPage: 'ProfileSystem',
    StorageRetention: 'SettingsSystem',
    SystemEventList: 'SettingsSystem',
    DeployControl: 'SettingsSystem',
  }
  if (systemMap[name]) {
    app.value.current_system = systemMap[name]
  }
  router.push({ name })
}

const goShortcut = (item) => {
  if (item.route === 'AccessRequestList') {
    goMyRequests()
    return
  }
  if (item.route === 'ProjectMembersReview') {
    goAccessInbox()
    return
  }
  if (item.route === 'ProjectExecutionReview') {
    goExecutionInbox()
    return
  }
  if (item.routeParams) {
    const systemMap = {
      JobDetail: 'DevelopSystem',
      SecretDetail: 'DevelopSystem',
      OpsSecretDetail: 'OpsSystem',
      CronScheduleDetail: 'DevelopSystem',
    }
    if (systemMap[item.route]) {
      app.value.current_system = systemMap[item.route]
    }
    router.push({ name: item.route, params: item.routeParams })
    return
  }
  go(item.route)
}

const goNamespace = (ns) => {
  app.value.current_system = 'ProjectSystem'
  if (ns?.id) {
    router.push({ name: 'ProjectDetail', params: { id: ns.id } })
    return
  }
  router.push({ name: 'ProjectList' })
}

const goProductNav = ({ route, system }) => {
  if (system) {
    app.value.current_system = system
  }
  router.push({ name: route })
}

const loadDashboard = async () => {
  loading.value = true
  try {
    const tasks = [
      API.mcenter.MyNamespaceList().catch(() => ({ items: [] })),
      API.flow.AgentList({ page_size: 1000, page_number: 1 }).catch(() => ({ items: [], total: 0 })),
      API.flow.SecretList({ page_size: 1000, page_number: 1 }).catch(() => ({ items: [], total: 0 })),
      API.mcenter.AuthzMeOverview().catch(() => null),
      API.mcenter.FavoriteList({ page_size: 20, page_number: 1 }).catch(() => ({ items: [] })),
    ]
    const [nsResp, agentResp, secretResp, overview, favResp] = await Promise.all(tasks)

    namespaces.value = nsResp?.items || []
    const agents = agentResp?.items || []
    agentTotal.value = agentResp?.total ?? agents.length
    agentOnline.value = agents.filter((item) => item.status === 'ONLINE').length
    secretTotal.value = secretResp?.total ?? (secretResp?.items || []).length
    const overviewRoleCount =
      Number(overview?.global_role_count || 0) + Number(overview?.namespace_role_binding_count || 0)
    roleTotal.value =
      overviewRoleCount ||
      authzStore.roleDetails?.length ||
      (Array.isArray(authzStore.roles) ? authzStore.roles.length : 0)
    favoriteShortcuts.value = (favResp?.items || []).map((f) => ({
      key: f.id,
      title: f.title,
      desc: f.resource_kind || '收藏',
      route: f.route_name,
      routeParams: f.route_params || {},
      icon: IconStar,
      color: '#f5a623',
      bg: 'rgba(245, 166, 35, 0.12)',
    }))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadDashboard()
})
</script>

<style scoped>
.dashboard-page {
  width: 100%;
}

.dashboard-hero {
  margin-bottom: 24px;
}

.dashboard-authz-alert {
  margin-bottom: 16px;
}

.dashboard-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 16px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 18px 20px;
  border: 1px solid var(--color-border-2);
  border-radius: 12px;
  background: #fff;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.stat-card:hover {
  border-color: rgb(var(--primary-3));
  box-shadow: 0 4px 16px rgba(15, 23, 42, 0.06);
}

.stat-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: 10px;
  font-size: 22px;
  flex-shrink: 0;
}

.stat-value {
  font-size: 24px;
  font-weight: 650;
  line-height: 1.2;
  color: var(--color-text-1);
}

.stat-label {
  margin-top: 4px;
  font-size: 13px;
  color: var(--color-text-3);
}

.dashboard-columns {
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 16px;
}

.dashboard-panel {
  padding: 24px 28px;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.panel-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.shortcut-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.shortcut-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  border-radius: 10px;
  background: #fff;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s;
}

.shortcut-item:hover {
  border-color: rgb(var(--primary-3));
  background: var(--color-fill-1);
}

.shortcut-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  font-size: 18px;
  flex-shrink: 0;
}

.shortcut-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.shortcut-desc {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
}

.ns-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.ns-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  border-radius: 10px;
  background: #fff;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s;
}

.ns-item:hover {
  border-color: rgb(var(--primary-3));
  background: var(--color-fill-1);
}

.ns-main {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.ns-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--color-text-1);
}

.ns-code {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

@media (max-width: 1100px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .dashboard-columns {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 640px) {
  .stat-grid,
  .shortcut-grid {
    grid-template-columns: 1fr;
  }
}
</style>
