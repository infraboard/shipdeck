<template>
  <div class="detail-hero-page page-container">
    <section class="detail-hero">
      <a-button type="text" class="detail-hero-back" @click="goBack">
        <template #icon><icon-left /></template>
      </a-button>
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">我的权限</h1>
          <a-tag v-if="overview?.is_admin" color="orangered" size="medium">系统管理员</a-tag>
          <a-tag color="arcoblue" size="medium">
            全局 {{ overview?.global_role_count || 0 }} · 空间
            {{ overview?.namespace_count || 0 }}
          </a-tag>
        </div>
        <p class="detail-hero-desc">
          完整角色画像不受工作空间切换影响；能力明细可按空间查看（鉴权仍以当前工作空间为准）。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button :loading="loading" @click="reloadAll">刷新</a-button>
          <a-button @click="goMyRequests">我的申请</a-button>
          <PermAction code="mcenter.access_request:create">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" @click="goApply">申请更多权限</a-button>
            </template>
          </PermAction>
        </a-space>
      </div>
    </section>

    <div class="detail-body">
      <div class="detail-tabs-card page-panel">
        <a-tabs v-model:active-key="activeTab" type="line">
          <a-tab-pane key="roles" title="角色总览">
            <div class="detail-tab-panel">
              <a-spin :loading="loading" class="authz-spin">
                <a-alert
                  v-if="expiryBanner"
                  class="expiry-banner"
                  :type="expiryBanner.type"
                  :title="expiryBanner.title"
                  show-icon
                >
                  {{ expiryBanner.desc }}
                  <template v-if="canCreateApply" #action>
                    <a-button type="text" @click="goApply">续期申请</a-button>
                  </template>
                </a-alert>

                <DetailTabOverviewShell
                  title="角色构成"
                  subtitle="全局角色覆盖平台面；空间角色决定你在各项目空间内的能力包"
                >
                  <template #metrics>
                    <DetailTabMetricChip
                      label="全局角色"
                      :value="overview?.global_role_count || 0"
                      highlight
                    >
                      <template #icon><icon-user-group /></template>
                    </DetailTabMetricChip>
                    <DetailTabMetricChip label="加入空间" :value="overview?.namespace_count || 0">
                      <template #icon><icon-folder /></template>
                    </DetailTabMetricChip>
                    <DetailTabMetricChip
                      label="空间角色绑定"
                      :value="overview?.namespace_role_binding_count || 0"
                    >
                      <template #icon><icon-safe /></template>
                    </DetailTabMetricChip>
                    <DetailTabStatusPanel label="说明">
                      <span class="is-muted">二者合计 = 你的完整角色情况</span>
                    </DetailTabStatusPanel>
                  </template>
                </DetailTabOverviewShell>

                <div class="detail-blocks">
                  <section class="detail-block">
                    <h3 class="detail-block-title">全局角色</h3>
                    <div v-if="globalRoles.length" class="role-grid">
                      <div
                        v-for="r in globalRoles"
                        :key="`g-${r.role_id || r.name}`"
                        class="role-card"
                      >
                        <div class="role-card-head">
                          <span class="role-name">{{ r.display_name || roleDisplayName(r.name) }}</span>
                          <div class="role-tags">
                            <a-tag size="small" color="purple">全局</a-tag>
                            <a-tag v-if="r.grant_type === 'temporary'" size="small" color="orangered">
                              临时
                            </a-tag>
                            <a-tag v-else-if="r.grant_type === 'permanent'" size="small" color="green">
                              长期
                            </a-tag>
                            <a-tag v-if="r.source === 'access_request'" size="small" color="arcoblue">
                              申请获得
                            </a-tag>
                          </div>
                        </div>
                        <p v-if="r.description" class="role-desc">{{ r.description }}</p>
                        <p v-if="r.grant_type === 'temporary' && r.expired_at" class="role-expiry">
                          有效期至 {{ formatExpiry(r.expired_at) }}
                        </p>
                      </div>
                    </div>
                    <a-empty v-else description="暂无全局角色" />
                  </section>

                  <section class="detail-block">
                    <h3 class="detail-block-title">空间角色</h3>
                    <div v-if="namespaceGroups.length" class="ns-stack">
                      <article v-for="ns in namespaceGroups" :key="ns.code" class="ns-card">
                        <header class="ns-card-head">
                          <div>
                            <h4 class="ns-card-title">{{ ns.name || ns.code }}</h4>
                            <code class="ns-card-code">{{ ns.code }}</code>
                          </div>
                          <a-button type="text" size="small" @click="inspectNamespace(ns.code)">
                            查看该空间能力
                          </a-button>
                        </header>
                        <div class="role-grid">
                          <div
                            v-for="r in ns.roles || []"
                            :key="`${ns.code}-${r.role_id || r.name}`"
                            class="role-card"
                          >
                            <div class="role-card-head">
                              <span class="role-name">
                                {{ r.display_name || roleDisplayName(r.name) }}
                              </span>
                              <div class="role-tags">
                                <a-tag size="small">空间</a-tag>
                                <a-tag
                                  v-if="r.grant_type === 'temporary'"
                                  size="small"
                                  color="orangered"
                                >
                                  临时
                                </a-tag>
                                <a-tag
                                  v-else-if="r.grant_type === 'permanent'"
                                  size="small"
                                  color="green"
                                >
                                  长期
                                </a-tag>
                              </div>
                            </div>
                            <p v-if="r.description" class="role-desc">{{ r.description }}</p>
                            <p
                              v-if="r.grant_type === 'temporary' && r.expired_at"
                              class="role-expiry"
                            >
                              有效期至 {{ formatExpiry(r.expired_at) }}
                            </p>
                          </div>
                        </div>
                      </article>
                    </div>
                    <a-empty v-else description="暂无空间角色；加入项目空间后会出现">
                      <a-button type="primary" @click="goProjects">查看项目空间</a-button>
                    </a-empty>
                  </section>
                </div>
              </a-spin>
            </div>
          </a-tab-pane>

          <a-tab-pane key="capability" title="能力查看">
            <div class="detail-tab-panel">
              <DetailTabOverviewShell
                title="按空间查看有效能力"
                subtitle="此处仅预览；顶栏/侧栏与接口鉴权仍跟随当前工作空间"
              >
                <template #actions>
                  <a-select
                    v-model="inspectNs"
                    placeholder="选择空间"
                    allow-search
                    style="width: 240px"
                    @change="loadInspect"
                  >
                    <a-option
                      v-for="opt in inspectOptions"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    >
                      {{ opt.label }}
                      <span v-if="opt.value === workspaceNs" class="option-muted">（当前工作空间）</span>
                    </a-option>
                  </a-select>
                  <a-button :loading="inspectLoading" @click="loadInspect">刷新</a-button>
                </template>
                <template #metrics>
                  <DetailTabMetricChip
                    label="有效角色"
                    :value="inspectAuthz?.role_details?.length || inspectAuthz?.roles?.length || 0"
                    highlight
                  >
                    <template #icon><icon-user-group /></template>
                  </DetailTabMetricChip>
                  <DetailTabMetricChip label="能力数" :value="inspectPermLabel">
                    <template #icon><icon-safe /></template>
                  </DetailTabMetricChip>
                  <DetailTabMetricChip label="可见菜单" :value="inspectMenuLeafCount">
                    <template #icon><icon-apps /></template>
                  </DetailTabMetricChip>
                  <DetailTabStatusPanel label="查看空间">
                    <a-tag size="small" color="arcoblue">{{ inspectNsLabel }}</a-tag>
                  </DetailTabStatusPanel>
                </template>
              </DetailTabOverviewShell>

              <a-spin :loading="inspectLoading" class="authz-spin">
                <div class="authz-workbench">
                  <section class="detail-block">
                    <h3 class="detail-block-title">我能做什么</h3>
                    <div v-if="capabilityHighlights.length" class="cap-grid">
                      <div v-for="item in capabilityHighlights" :key="item.code" class="cap-tile">
                        <span class="cap-label">{{ item.label }}</span>
                      </div>
                    </div>
                    <a-empty v-else description="该空间暂无功能入口摘要" />
                  </section>
                  <aside class="detail-block authz-nav-card">
                    <h3 class="detail-block-title">可见导航</h3>
                    <RoleMenuPreview
                      :menu-tree="inspectAuthz?.menu_tree || []"
                      empty-text="该空间暂无业务导航"
                    />
                  </aside>
                </div>

                <section class="detail-block">
                  <h3 class="detail-block-title">能力明细</h3>
                  <PermCapabilityMatrix
                    :items="inspectAuthz?.permissions || []"
                    :wildcard="(inspectAuthz?.permissions || []).includes('*')"
                    dense
                    empty-text="该空间无匹配能力"
                  />
                </section>
              </a-spin>
            </div>
          </a-tab-pane>
        </a-tabs>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconApps, IconFolder, IconLeft, IconSafe, IconUserGroup } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import RoleMenuPreview from '@/pages/settings/components/RoleMenuPreview.vue'
import PermCapabilityMatrix from '@/pages/settings/components/PermCapabilityMatrix.vue'
import { useAuthzStore } from '@/stores/authz'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import {
  accessRequestRoute,
  ensurePermissionCatalog,
  permLabel,
  roleDisplayName,
} from '@/utils/perm'

const router = useRouter()
const authz = useAuthzStore()
const { goBack } = useFootprintBack({ name: 'ProfilePage' })
const { activeTab } = useTabAnchor(['roles', 'capability'], { defaultTab: 'roles' })

const loading = ref(false)
const inspectLoading = ref(false)
const overview = ref(null)
const inspectNs = ref('')
const inspectAuthz = ref(null)
const mineNamespaces = ref([])

const canCreateApply = computed(() => authz.canCreateAccessRequest())
const workspaceNs = computed(() => token.value?.namespace_name || overview.value?.current_namespace || '')

const globalRoles = computed(() => overview.value?.global_roles || [])
const namespaceGroups = computed(() => overview.value?.namespaces || [])

const inspectOptions = computed(() => {
  const opts = []
  const seen = new Set()
  const push = (value, label) => {
    if (!value || seen.has(value)) return
    seen.add(value)
    opts.push({ value, label: label || value })
  }
  if (workspaceNs.value) {
    push(workspaceNs.value, `${workspaceNs.value}（当前）`)
  }
  for (const ns of namespaceGroups.value) {
    push(ns.code, ns.name || ns.code)
  }
  for (const ns of mineNamespaces.value) {
    push(ns.code, ns.name || ns.code)
  }
  return opts
})

const inspectNsLabel = computed(() => {
  const hit = inspectOptions.value.find((o) => o.value === inspectNs.value)
  return hit?.label || inspectNs.value || '-'
})

const allRoleBindings = computed(() => {
  const list = [...(globalRoles.value || [])]
  for (const ns of namespaceGroups.value) {
    list.push(...(ns.roles || []))
  }
  return list
})

const NEAR_EXPIRY_MS = 7 * 24 * 60 * 60 * 1000

const expiryBanner = computed(() => {
  const temps = allRoleBindings.value.filter((r) => r.grant_type === 'temporary' && r.expired_at)
  if (!temps.length) return null
  const now = Date.now()
  const expired = temps.filter((r) => new Date(r.expired_at).getTime() <= now)
  const near = temps.filter((r) => {
    const t = new Date(r.expired_at).getTime()
    return t > now && t - now <= NEAR_EXPIRY_MS
  })
  if (expired.length) {
    return {
      type: 'error',
      title: `${expired.length} 个临时角色已过期`,
      desc: '对应能力可能已失效，请重新申请或联系空间负责人续期。',
    }
  }
  if (near.length) {
    const names = near
      .map((r) => r.display_name || roleDisplayName(r.name) || r.name)
      .join('、')
    return {
      type: 'warning',
      title: `${near.length} 个临时角色即将到期`,
      desc: `${names} 将在 7 天内失效，建议提前续期。`,
    }
  }
  return null
})

const capabilityHighlights = computed(() => {
  const actions = inspectAuthz.value?.ui_actions || {}
  const labels = {
    'ui.pipeline:run': '运行流水线',
    'ui.flow:pipeline': '查看流水线',
    'ui.flow:application': '查看应用',
    'ui.mdeploy:deploy': '查看部署',
    'ui.mdeploy:release': '查看发布',
    'ui.cmdb:env': '查看环境',
    'ui.cmdb:facility': '查看公共设施',
    'ui.settings:deploy_control': '发布管控',
    'ui.authz:access_request': '权限申请',
    'ui.settings:user': '用户管理',
    'ui.settings:role': '角色管理',
    'ui.profile:token': '访问令牌',
  }
  return Object.entries(actions)
    .filter(([, on]) => on)
    .map(([code]) => ({ code, label: labels[code] || permLabel(code) }))
    .filter((x) => x.label && !String(x.code).startsWith('ui.settings:view'))
    .slice(0, 24)
})

const inspectMenuLeafCount = computed(() => {
  const tree = inspectAuthz.value?.menu_tree || []
  let n = 0
  const walk = (menus) => {
    for (const m of menus || []) {
      if (m.children?.length) walk(m.children)
      else n += 1
    }
  }
  for (const s of tree) walk(s.menus)
  return n
})

const inspectPermLabel = computed(() => {
  const list = inspectAuthz.value?.permissions || []
  if (list.includes('*')) return '全部'
  return list.length
})

const loadOverview = async () => {
  overview.value = await API.mcenter.AuthzMeOverview()
}

const loadMineNamespaces = async () => {
  try {
    const resp = await API.mcenter.MyNamespaceList()
    mineNamespaces.value = resp?.items || []
  } catch {
    mineNamespaces.value = []
  }
}

const loadInspect = async () => {
  if (!inspectNs.value) {
    inspectAuthz.value = null
    return
  }
  const allowed = inspectOptions.value.some((o) => o.value === inspectNs.value)
  if (!allowed) {
    Message.warning('只能查看你已加入或有角色绑定的空间')
    inspectAuthz.value = null
    return
  }
  try {
    inspectLoading.value = true
    await ensurePermissionCatalog()
    inspectAuthz.value = await API.mcenter.AuthzMe({ namespace: inspectNs.value })
  } catch {
    Message.error('加载空间能力失败')
    inspectAuthz.value = null
  } finally {
    inspectLoading.value = false
  }
}

const reloadAll = async () => {
  try {
    loading.value = true
    await Promise.all([loadOverview(), loadMineNamespaces()])
    if (!inspectNs.value) {
      inspectNs.value = workspaceNs.value || namespaceGroups.value[0]?.code || ''
    }
    if (activeTab.value === 'capability') {
      await loadInspect()
    }
  } catch {
    Message.error('加载权限总览失败')
  } finally {
    loading.value = false
  }
}

const inspectNamespace = (code) => {
  inspectNs.value = code
  activeTab.value = 'capability'
}

watch(activeTab, (tab) => {
  if (tab === 'capability' && !inspectAuthz.value) {
    if (!inspectNs.value) {
      inspectNs.value = workspaceNs.value || namespaceGroups.value[0]?.code || ''
    }
    loadInspect()
  }
})

onMounted(async () => {
  await reloadAll()
})

const goApply = () => {
  router.push(accessRequestRoute())
}

const goMyRequests = () => {
  router.push({ name: 'AccessRequestList', query: { mine: 'true' } })
}

const goProjects = () => {
  router.push({ name: 'ProjectList' })
}

const formatExpiry = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style scoped>
.authz-spin {
  display: block;
  width: 100%;
  min-height: 240px;
}

.expiry-banner {
  margin-bottom: 16px;
}

.role-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.role-card {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.role-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.role-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.role-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  justify-content: flex-end;
}

.role-desc,
.role-expiry {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.ns-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.ns-card {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.ns-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.ns-card-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}

.ns-card-code {
  font-size: 12px;
  color: var(--color-text-3);
}

.authz-workbench {
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  gap: 16px;
  margin-bottom: 16px;
  align-items: start;
}

.cap-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.cap-tile {
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.cap-label {
  font-size: 13px;
  color: var(--color-text-1);
}

.option-muted {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}

.is-muted {
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 960px) {
  .role-grid,
  .authz-workbench,
  .cap-grid {
    grid-template-columns: 1fr;
  }
}
</style>
