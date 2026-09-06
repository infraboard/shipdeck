<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">发布管控</h1>
          <a-tag color="arcoblue" size="medium">{{ heroCount }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          全局生产发布门禁（跨业务空间）：策略、变更窗口/封网、破窗审计。空间内发版执行仍在运维部署；多应用编排与确认在发布蓝图。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button v-if="activeTab === 'policies'" type="primary" @click="goCreatePolicy">
          <template #icon><icon-plus /></template>
          新建策略
        </a-button>
        <a-button v-else-if="activeTab === 'windows'" type="primary" @click="goCreateWindow">
          <template #icon><icon-plus /></template>
          新建窗口
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel detail-tabs-card">
        <a-tabs v-model:active-key="activeTab" type="line" destroy-on-hide>
          <a-tab-pane key="policies" title="管控策略">
            <div class="tab-body">
              <div class="list-toolbar">
                <a-input-search
                  v-model="policyKeywords"
                  placeholder="搜索作用域或备注"
                  allow-clear
                  class="search-input"
                  @search="loadPolicies"
                  @press-enter="loadPolicies"
                  @clear="loadPolicies"
                />
                <a-button @click="loadPolicies">
                  <template #icon><icon-refresh /></template>
                  刷新
                </a-button>
              </div>
              <a-spin :loading="policyLoading" class="table-spin">
                <a-table
                  :columns="policyColumns"
                  :data="policies"
                  :pagination="false"
                  :table-layout-fixed="true"
                  row-key="id"
                >
                  <template #scope="{ record }">
                    <div class="name-cell">
                      <a class="primary-link" href="javascript:;" @click.prevent="goEditPolicy(record)">
                        {{ scopeLabel(record) }}
                      </a>
                      <span class="muted-text">{{ record.scope_ref || '-' }}</span>
                    </div>
                  </template>
                  <template #direct_deploy="{ record }">
                    <a-tag :color="record.direct_deploy === 'deny' ? 'orangered' : 'green'">
                      {{ record.direct_deploy === 'deny' ? '禁止直发' : '允许直发' }}
                    </a-tag>
                  </template>
                  <template #enabled="{ record }">
                    <a-tag :color="record.enabled ? 'green' : 'gray'">
                      {{ record.enabled ? '启用' : '停用' }}
                    </a-tag>
                  </template>
                  <template #breakglass="{ record }">
                    {{ record.breakglass_enabled ? '开' : '关' }}
                  </template>
                  <template #actions="{ record }">
                    <a-space>
                      <a-button type="text" size="small" @click="goEditPolicy(record)">
                        <template #icon><icon-edit /></template>
                        编辑
                      </a-button>
                      <a-dropdown trigger="hover">
                        <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                          <template #icon><icon-more-vertical /></template>
                        </a-button>
                        <template #content>
                          <a-doption class="actions-more-item actions-more-danger" @click="removePolicy(record)">
                            <icon-delete /> 删除
                          </a-doption>
                        </template>
                      </a-dropdown>
                    </a-space>
                  </template>
                  <template #empty>
                    <a-empty description="暂无策略；生产环境将使用派生默认（禁止直发）">
                      <a-button type="primary" @click="goCreatePolicy">新建策略</a-button>
                    </a-empty>
                  </template>
                </a-table>
              </a-spin>
            </div>
          </a-tab-pane>

          <a-tab-pane key="windows" title="变更窗口">
            <div class="tab-body">
              <div class="list-toolbar">
                <a-input-search
                  v-model="windowKeywords"
                  placeholder="搜索原因或作用域"
                  allow-clear
                  class="search-input"
                  @search="loadWindows"
                  @press-enter="loadWindows"
                  @clear="loadWindows"
                />
                <a-select
                  v-model="windowKind"
                  placeholder="全部类型"
                  allow-clear
                  style="width: 140px"
                  @change="loadWindows"
                >
                  <a-option value="deny">封网</a-option>
                  <a-option value="allow">变更窗口</a-option>
                </a-select>
                <a-button @click="loadWindows">
                  <template #icon><icon-refresh /></template>
                  刷新
                </a-button>
              </div>
              <a-spin :loading="windowLoading" class="table-spin">
                <a-table
                  :columns="windowColumns"
                  :data="windows"
                  :pagination="false"
                  :table-layout-fixed="true"
                  row-key="id"
                >
                  <template #kind="{ record }">
                    <a-tag :color="record.kind === 'deny' ? 'red' : 'arcoblue'">
                      {{ record.kind === 'deny' ? '封网' : '变更窗口' }}
                    </a-tag>
                  </template>
                  <template #scope="{ record }">
                    <div class="name-cell">
                      <a class="primary-link" href="javascript:;" @click.prevent="goEditWindow(record)">
                        {{ scopeLabel(record) }}
                      </a>
                      <span class="muted-text">{{ record.reason }}</span>
                    </div>
                  </template>
                  <template #range="{ record }">
                    <span class="muted-text">{{ formatRange(record) }}</span>
                  </template>
                  <template #actions="{ record }">
                    <a-space>
                      <a-button type="text" size="small" @click="goEditWindow(record)">
                        <template #icon><icon-edit /></template>
                        编辑
                      </a-button>
                      <a-dropdown trigger="hover">
                        <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                          <template #icon><icon-more-vertical /></template>
                        </a-button>
                        <template #content>
                          <a-doption class="actions-more-item actions-more-danger" @click="removeWindow(record)">
                            <icon-delete /> 删除
                          </a-doption>
                        </template>
                      </a-dropdown>
                    </a-space>
                  </template>
                  <template #empty>
                    <a-empty description="暂无窗口；可创建大促封网或定期变更窗" />
                  </template>
                </a-table>
              </a-spin>
            </div>
          </a-tab-pane>

          <a-tab-pane key="breakglass" title="破窗审计">
            <div class="tab-body">
              <a-alert type="info" class="breakglass-lead" :show-icon="true">
                记录生产环境「紧急上线」操作，供事后审阅与合规留痕；部署已放行，此处不做事前审批。
              </a-alert>

              <div class="breakglass-kpi">
                <div class="breakglass-kpi-item">
                  <span class="breakglass-kpi-value">{{ breakglassEvents.length }}</span>
                  <span class="breakglass-kpi-label">总记录</span>
                </div>
                <div class="breakglass-kpi-item is-warn">
                  <span class="breakglass-kpi-value">{{ breakglassPendingCount }}</span>
                  <span class="breakglass-kpi-label">待审阅</span>
                </div>
                <div class="breakglass-kpi-item is-ok">
                  <span class="breakglass-kpi-value">{{ breakglassReviewedCount }}</span>
                  <span class="breakglass-kpi-label">已审阅</span>
                </div>
              </div>

              <div class="list-toolbar">
                <a-input-search
                  v-model="breakglassOperator"
                  placeholder="搜索操作人"
                  allow-clear
                  class="search-input"
                  @search="loadBreakglass"
                  @press-enter="loadBreakglass"
                  @clear="loadBreakglass"
                />
                <a-select
                  v-model="breakglassReviewFilter"
                  placeholder="审阅状态"
                  allow-clear
                  style="width: 140px"
                  @change="applyBreakglassFilter"
                >
                  <a-option value="pending">待审阅</a-option>
                  <a-option value="reviewed">已审阅</a-option>
                </a-select>
                <a-button @click="loadBreakglass">
                  <template #icon><icon-refresh /></template>
                  刷新
                </a-button>
              </div>

              <a-spin :loading="breakglassLoading" class="table-spin">
                <a-table
                  :columns="breakglassColumns"
                  :data="breakglassFiltered"
                  :pagination="false"
                  :table-layout-fixed="true"
                  row-key="id"
                >
                  <template #time="{ record }">
                    <span class="breakglass-time">{{ formatBreakglassTime(record.time) }}</span>
                  </template>
                  <template #operator="{ record }">
                    <span class="breakglass-operator">{{ record.operator || '-' }}</span>
                  </template>
                  <template #deploy_unit="{ record }">
                    <div class="name-cell">
                      <router-link
                        v-if="record.deploy_unit_id"
                        class="primary-link"
                        :to="{ name: 'DeployUnitDetail', params: { id: record.deploy_unit_id } }"
                      >
                        {{ breakglassDisplayName(record.deploy_unit_name) }}
                      </router-link>
                      <span v-else class="is-muted">-</span>
                    </div>
                  </template>
                  <template #environment="{ record }">
                    <div class="name-cell">
                      <router-link
                        v-if="record.environment_id"
                        class="primary-link"
                        :to="{ name: 'EnvDetail', params: { id: record.environment_id } }"
                      >
                        {{ breakglassDisplayName(record.environment_name) }}
                      </router-link>
                      <span v-else class="is-muted">-</span>
                    </div>
                  </template>
                  <template #reason="{ record }">
                    <div class="name-cell">
                      <router-link
                        class="primary-link"
                        :to="{ name: 'BreakglassEventDetail', params: { id: record.id } }"
                      >
                        {{ breakglassReasonText(record) }}
                      </router-link>
                    </div>
                  </template>
                  <template #review_status="{ record }">
                    <a-tag v-if="record.reviewed_at" color="green" size="small">已审阅</a-tag>
                    <a-tag v-else color="orangered" size="small">待审阅</a-tag>
                  </template>
                  <template #actions="{ record }">
                    <a-button type="text" size="small" @click="goBreakglassDetail(record)">
                      <template #icon><icon-eye /></template>
                      {{ record.reviewed_at ? '查看' : '审阅' }}
                    </a-button>
                  </template>
                  <template #empty>
                    <a-empty description="暂无破窗记录；生产环境紧急上线后将在此留痕" />
                  </template>
                </a-table>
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
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconDelete,
  IconEdit,
  IconEye,
  IconMoreVertical,
  IconPlus,
  IconRefresh,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  breakglassDisplayName,
  breakglassReasonText,
  enrichBreakglassEventNames,
  formatBreakglassTime,
} from '@/utils/deployControl'

const router = useRouter()
const { activeTab } = useTabAnchor(['policies', 'windows', 'breakglass'], {
  defaultTab: 'policies',
})

const policyLoading = ref(false)
const policies = ref([])
const policyKeywords = ref('')

const windowLoading = ref(false)
const windows = ref([])
const windowKeywords = ref('')
const windowKind = ref(undefined)

const breakglassLoading = ref(false)
const breakglassEvents = ref([])
const breakglassOperator = ref('')
const breakglassReviewFilter = ref(undefined)

const breakglassPendingCount = computed(
  () => breakglassEvents.value.filter((e) => !e.reviewed_at).length,
)
const breakglassReviewedCount = computed(
  () => breakglassEvents.value.filter((e) => e.reviewed_at).length,
)
const breakglassFiltered = computed(() => {
  let rows = breakglassEvents.value
  if (breakglassReviewFilter.value === 'pending') {
    rows = rows.filter((e) => !e.reviewed_at)
  } else if (breakglassReviewFilter.value === 'reviewed') {
    rows = rows.filter((e) => e.reviewed_at)
  }
  return rows
})

const heroCount = computed(() => {
  if (activeTab.value === 'policies') return policies.value.length
  if (activeTab.value === 'windows') return windows.value.length
  if (breakglassPendingCount.value > 0) return breakglassPendingCount.value
  return breakglassEvents.value.length
})

const policyColumns = [
  { title: '作用域', slotName: 'scope', width: 200 },
  { title: '直发', slotName: 'direct_deploy', width: 120 },
  { title: '状态', slotName: 'enabled', width: 88 },
  { title: '破窗', slotName: 'breakglass', width: 88 },
  { title: '备注', dataIndex: 'remark', ellipsis: true },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const windowColumns = [
  { title: '类型', slotName: 'kind', width: 100 },
  { title: '作用域 / 原因', slotName: 'scope', width: 240 },
  { title: '时间', slotName: 'range' },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const breakglassColumns = [
  { title: '时间', slotName: 'time', width: 168 },
  { title: '操作人', slotName: 'operator', width: 100 },
  { title: '部署单元', slotName: 'deploy_unit', width: 180, ellipsis: true },
  { title: '环境', slotName: 'environment', width: 160, ellipsis: true },
  { title: '紧急原因', slotName: 'reason', ellipsis: true },
  { title: '状态', slotName: 'review_status', width: 88 },
  { title: '操作', slotName: 'actions', width: 96, align: 'center' },
]

const applyBreakglassFilter = () => {
  // client-side filter via computed
}

const scopeLabel = (record) => {
  const map = {
    environment: '环境',
    env_type: '环境类型',
    namespace: '空间',
    global: '全局',
  }
  return map[record.scope_type] || record.scope_type
}

const formatRange = (record) => {
  const s = record.start_at ? String(record.start_at).replace('T', ' ').slice(0, 19) : '-'
  const e = record.end_at ? String(record.end_at).replace('T', ' ').slice(0, 19) : '-'
  return `${s} ~ ${e}`
}

const loadPolicies = async () => {
  policyLoading.value = true
  try {
    const res = await API.mdeploy.DeployPolicyList({
      page_size: 100,
      keywords: policyKeywords.value || undefined,
    })
    policies.value = res?.items || []
  } catch (e) {
    Message.error(e?.message || '加载策略失败')
  } finally {
    policyLoading.value = false
  }
}

const loadWindows = async () => {
  windowLoading.value = true
  try {
    const res = await API.mdeploy.DeployWindowList({
      page_size: 100,
      keywords: windowKeywords.value || undefined,
      kind: windowKind.value || undefined,
    })
    windows.value = res?.items || []
  } catch (e) {
    Message.error(e?.message || '加载窗口失败')
  } finally {
    windowLoading.value = false
  }
}

const loadBreakglass = async () => {
  breakglassLoading.value = true
  try {
    const res = await API.mdeploy.BreakglassEventList({
      page_size: 200,
      operator: breakglassOperator.value || undefined,
    })
    breakglassEvents.value = await enrichBreakglassEventNames(res?.items || [], API)
  } catch (e) {
    Message.error(e?.message || '加载破窗审计失败')
  } finally {
    breakglassLoading.value = false
  }
}

const goBreakglassDetail = (record) => {
  if (!record?.id) return
  router.push({ name: 'BreakglassEventDetail', params: { id: record.id } })
}

const onTabChange = (key) => {
  if (key === 'policies') loadPolicies()
  else if (key === 'windows') loadWindows()
  else if (key === 'breakglass') loadBreakglass()
}

watch(activeTab, (key) => onTabChange(key))

const goCreatePolicy = () => {
  router.push({ name: 'DeployPolicyCreate' })
}

const goEditPolicy = (record) => {
  if (!record?.id) return
  router.push({ name: 'DeployPolicyEdit', params: { id: record.id } })
}

const removePolicy = (record) => {
  Modal.warning({
    title: '删除策略',
    content: `确认删除 ${scopeLabel(record)} / ${record.scope_ref || 'global'}？`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.mdeploy.DeleteDeployPolicy(record.id)
        Message.success('已删除')
        await loadPolicies()
      } catch (e) {
        Message.error(e?.message || '删除失败')
      }
    },
  })
}

const goCreateWindow = () => {
  router.push({ name: 'DeployWindowCreate' })
}

const goEditWindow = (record) => {
  if (!record?.id) return
  router.push({ name: 'DeployWindowEdit', params: { id: record.id } })
}

const removeWindow = (record) => {
  Modal.warning({
    title: '删除窗口',
    content: `确认删除「${record.reason}」？`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.mdeploy.DeleteDeployWindow(record.id)
        Message.success('已删除')
        await loadWindows()
      } catch (e) {
        Message.error(e?.message || '删除失败')
      }
    },
  })
}

onMounted(() => {
  onTabChange(activeTab.value)
})
</script>

<style scoped>
.tab-body {
  margin-top: 4px;
}
.table-spin {
  display: block;
  width: 100%;
}
.breakglass-lead {
  margin-bottom: 16px;
}
.breakglass-kpi {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}
.breakglass-kpi-item {
  flex: 1;
  min-width: 0;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.breakglass-kpi-value {
  display: block;
  font-size: 22px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-1);
}
.breakglass-kpi-label {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}
.breakglass-kpi-item.is-warn .breakglass-kpi-value {
  color: rgb(var(--orange-6));
}
.breakglass-kpi-item.is-ok .breakglass-kpi-value {
  color: rgb(var(--green-6));
}
.breakglass-time {
  font-size: 13px;
  color: var(--color-text-2);
  white-space: nowrap;
}
.breakglass-operator {
  font-weight: 500;
}
.is-muted {
  color: var(--color-text-3);
}
</style>
