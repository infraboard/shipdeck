<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ detail.display_name || detail.name }}</h1>
              <a-tag :color="detail.scope === 'namespace' ? 'orangered' : 'green'" size="medium">
                {{ detail.scope === 'namespace' ? '空间角色' : '全局角色' }}
              </a-tag>
              <a-tag :color="detail.enabled !== false ? 'green' : 'gray'" size="medium">
                {{ detail.enabled !== false ? '已启用' : '已禁用' }}
              </a-tag>
              <a-tag v-if="isBuiltin" color="purple" size="medium">系统内置</a-tag>
            </div>
            <p class="detail-hero-desc">{{ detail.description || '暂无描述' }}</p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="mcenter.role:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value">{{ detail.id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">显示名称</div>
                          <div class="detail-field-value">{{ detail.display_name || detail.name }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">角色名称</div>
                          <div class="detail-field-value"><code>{{ detail.name }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">作用域</div>
                          <div class="detail-field-value">
                            {{ detail.scope === 'namespace' ? '空间角色' : '全局角色' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.enabled !== false ? 'success' : 'default'"
                              :text="detail.enabled !== false ? '已启用' : '已禁用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.created_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">标签</div>
                          <div class="detail-field-value">
                            <a-space v-if="Object.keys(detail.labels || {}).length" wrap>
                              <a-tag
                                v-for="(value, key) in detail.labels"
                                :key="key"
                                size="small"
                                color="arcoblue"
                              >
                                {{ key }}={{ value }}
                              </a-tag>
                            </a-space>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="permissions" :title="`能力矩阵${permCountLabel}`">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block detail-block-wide">
                      <div class="panel-title-row">
                        <h3 class="detail-block-title">这个角色能做什么</h3>
                        <a-tag size="small" color="purple">{{ permCountText }}</a-tag>
                      </div>
                      <p class="panel-lead">
                        只读展示已绑定能力；修改请在编辑页调整（内置角色由系统 Ensure）。
                      </p>
                      <a-spin :loading="permLoading" class="matrix-spin">
                        <PermCapabilityMatrix
                          :items="permItems"
                          :wildcard="grantedCodes.includes('*')"
                          empty-text="暂未绑定任何能力点"
                        />
                      </a-spin>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="menus" :title="`可见菜单${menuCountLabel}`">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="持有者会看见哪些入口"
                    subtitle="与侧栏同源（MenuCatalog 裁剪），不可单独勾选菜单。调整能力矩阵即可改变可见性。"
                  >
                    <template #metrics>
                      <DetailTabMetricChip
                        label="可见入口"
                        :value="menuMetricValue"
                        highlight
                      />
                      <DetailTabMetricChip label="产品域" :value="menuDomainCount" />
                      <DetailTabMetricChip label="投影来源" value="能力矩阵" />
                      <DetailTabStatusPanel label="说明">
                        <span class="is-muted">菜单随权限包自动裁剪，与侧栏一致</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <section class="detail-block detail-block-wide">
                    <a-spin :loading="permLoading" class="matrix-spin">
                      <RoleMenuPreview
                        :menu-tree="menuTree"
                        :menus="visibleMenus"
                        :wildcard="grantedCodes.includes('*')"
                      />
                    </a-spin>
                  </section>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="角色不存在" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconLeft, IconEdit } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import RoleMenuPreview from '@/pages/settings/components/RoleMenuPreview.vue'
import PermCapabilityMatrix from '@/pages/settings/components/PermCapabilityMatrix.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { ensurePermissionCatalog, permLabel } from '@/utils/perm'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'RoleList' })
const { activeTab } = useTabAnchor(['basic', 'permissions', 'menus'])
const loading = ref(false)
const permLoading = ref(false)
const detail = ref(null)
const grantedCodes = ref([])
const catalogItems = ref([])
const visibleMenus = ref([])
const menuTree = ref([])

const isBuiltin = computed(() => detail.value?.labels?.builtin === 'true')

const permMeta = computed(() => {
  const map = new Map()
  for (const item of catalogItems.value || []) {
    if (item?.code) map.set(item.code, item)
  }
  return map
})

const permItems = computed(() => {
  const codes = grantedCodes.value || []
  if (codes.includes('*')) {
    return [{ code: '*', label: '平台全部能力（超管）', sensitive: true, domain: '*' }]
  }
  return codes.map((code) => {
    const meta = permMeta.value.get(code) || {}
    return {
      code,
      label: meta.display_name || permLabel(code) || code,
      sensitive: !!meta.sensitive,
      scope: meta.scope,
      domain: meta.domain || String(code).split('.')[0] || 'other',
    }
  })
})

const permCountText = computed(() => {
  if (permLoading.value) return '加载中'
  if (grantedCodes.value.includes('*')) return '全部'
  return `${grantedCodes.value.length} 项`
})

const permCountLabel = computed(() => {
  if (permLoading.value) return ''
  const n = grantedCodes.value.includes('*') ? '∞' : grantedCodes.value.length
  return n ? `（${n}）` : ''
})

const menuLeafCount = computed(() => {
  const n = countMenuLeaves(menuTree.value)
  if (n) return n
  return visibleMenus.value.length
})

const menuMetricValue = computed(() => {
  if (permLoading.value) return '…'
  if (grantedCodes.value.includes('*')) return '全部'
  return menuLeafCount.value
})

const menuDomainCount = computed(() => {
  if (permLoading.value) return '…'
  const tree = menuTree.value || []
  const fromTree = tree.filter(
    (s) => s?.key && (s.always_visible || (s.menus || []).length || s.key === 'DashBoard'),
  )
  if (fromTree.length) return fromTree.length
  const groups = new Set()
  for (const item of visibleMenus.value || []) {
    if (item?.group) groups.add(item.group)
  }
  return groups.size || (visibleMenus.value.length ? 1 : 0)
})

const menuCountLabel = computed(() => {
  if (permLoading.value) return ''
  if (grantedCodes.value.includes('*')) return '（全部）'
  const n = menuLeafCount.value
  return n ? `（${n}）` : ''
})

function countMenuLeaves(tree = []) {
  let n = 0
  const walk = (menus) => {
    for (const m of menus || []) {
      if (m.children?.length) walk(m.children)
      else n += 1
    }
  }
  for (const s of tree || []) walk(s.menus)
  return n
}

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const goEdit = () => {
  router.push({ name: 'RoleEdit', params: { id: route.params.id } })
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.mcenter.RoleDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const loadPermissions = async () => {
  try {
    permLoading.value = true
    await ensurePermissionCatalog()
    const [rolePerms, catalog] = await Promise.all([
      API.mcenter.RolePermissions(route.params.id),
      API.mcenter.PermissionList({ page_size: 500, page_number: 1 }),
    ])
    grantedCodes.value = [...(rolePerms?.perm_codes || [])]
    catalogItems.value = catalog?.items || []
    visibleMenus.value = [...(rolePerms?.visible_menus || [])]
    menuTree.value = [...(rolePerms?.menu_tree || [])]
  } catch {
    grantedCodes.value = []
    catalogItems.value = []
    visibleMenus.value = []
    menuTree.value = []
  } finally {
    permLoading.value = false
  }
}

onMounted(async () => {
  await loadDetail()
  if (detail.value) await loadPermissions()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.panel-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.panel-title-row .detail-block-title {
  margin: 0;
}

.panel-lead {
  margin: 0 0 16px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.is-muted {
  color: var(--color-text-3);
}

.detail-block-wide {
  width: 100%;
  min-width: 0;
}

.matrix-spin {
  display: block;
  width: 100%;
}

.matrix-spin :deep(.arco-spin-children) {
  display: block;
  width: 100%;
}
</style>
