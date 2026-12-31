<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">应用制品</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看当前空间可发布的构建产物。按应用、环境、门禁结论和缺检筛出版本；图表走质量分析。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goAnalytics">
          <template #icon><icon-dashboard /></template>
          质量分析
        </a-button>
        <a-button @click="goSbomSearch">
          <template #icon><icon-search /></template>
          SBOM 组件
        </a-button>
        <a-button @click="goSecurityImpact">
          <template #icon><icon-exclamation-circle /></template>
          安全影响面
        </a-button>
        <a-button @click="goPluginManifests">
          <template #icon><icon-code /></template>
          插件契约
        </a-button>
        <a-button type="primary" @click="openCreate">
          <template #icon><icon-plus /></template>
          登记可用版本
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="keywords"
            placeholder="搜索 tag / digest / 仓库 / 名称"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterAppId"
              placeholder="应用"
              allow-clear
              allow-search
              style="width: 160px"
              :loading="metaLoading"
              @change="onAppChange"
            >
              <a-option
                v-for="app in appOptions"
                :key="app.id"
                :value="app.id"
                :label="app.display_name || app.name"
              />
            </a-select>
            <a-select
              v-model="filterServiceId"
              placeholder="服务"
              allow-clear
              allow-search
              style="width: 160px"
              :disabled="!filterAppId"
              @change="handleSearch"
            >
              <a-option
                v-for="svc in serviceOptions"
                :key="svc.id"
                :value="svc.id"
                :label="svc.name"
              />
            </a-select>
            <a-select
              v-model="filterEnvId"
              placeholder="环境"
              allow-clear
              allow-search
              style="width: 160px"
              :loading="metaLoading"
              @change="handleSearch"
            >
              <a-option
                v-for="env in envOptions"
                :key="env.id"
                :value="env.id"
                :label="env.display_name || env.name"
              />
            </a-select>
            <a-select
              v-model="filterWindow"
              placeholder="全部时间"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in ARTIFACT_DURATION_WINDOW_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterStatus"
              placeholder="状态"
              allow-clear
              style="width: 120px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in ARTIFACT_STATUS_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterEval"
              placeholder="门禁结论"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in ARTIFACT_EVAL_RESULT_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterMissing"
              placeholder="缺检类型"
              allow-clear
              style="width: 150px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in missingKindOptions"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterCriticality"
              placeholder="服务关键级"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in ARTIFACT_CRITICALITY_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterMinCritical"
              placeholder="严重漏洞"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in ARTIFACT_VULN_FILTER_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="items"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a-tooltip :content="displayName(record)" position="top">
                    <span class="name-ellipsis">
                      <a
                        class="primary-link"
                        href="javascript:;"
                        @click.prevent="goDetail(record)"
                      >
                        {{ displayName(record) }}
                      </a>
                    </span>
                  </a-tooltip>
                  <a-tooltip :content="coordText(record)" position="top">
                    <span class="muted-text mono name-ellipsis">{{ coordText(record) }}</span>
                  </a-tooltip>
                </div>
              </template>
              <template #scope="{ record }">
                <div class="name-cell">
                  <a-tooltip :content="appLabel(record)" position="top">
                    <span class="name-ellipsis">{{ appLabel(record) }}</span>
                  </a-tooltip>
                  <a-tooltip :content="serviceLabel(record)" position="top">
                    <span class="muted-text name-ellipsis">{{ serviceLabel(record) }}</span>
                  </a-tooltip>
                </div>
              </template>
              <template #env="{ record }">
                <a
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goEnvArtifacts(record)"
                >
                  {{ envLabel(record) }}
                </a>
              </template>
              <template #digest="{ record }">
                <a-tooltip :content="record.digest || '-'" position="top">
                  <span class="mono name-ellipsis">{{ shortDigest(record.digest) }}</span>
                </a-tooltip>
              </template>
              <template #status="{ record }">
                <a-space :size="4">
                  <a-tag size="small" :color="statusColor(record.status)">
                    {{ statusLabel(record.status) }}
                  </a-tag>
                  <a-tag v-if="record.pinned" size="small" color="orangered">钉住</a-tag>
                  <a-tag
                    v-if="qualityMap[record.id]"
                    size="small"
                    :color="qualityEvalColor(qualityMap[record.id].result)"
                  >
                    {{ qualityEvalLabel(qualityMap[record.id].result) }}
                  </a-tag>
                </a-space>
              </template>
              <template #create_at="{ record }">
                {{ formatTime(record.create_at) }}
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <a-button type="text" size="small" @click="togglePin(record)">
                      <template #icon><icon-pushpin /></template>
                      {{ record.pinned ? '取消钉住' : '钉住' }}
                    </a-button>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <a-doption
                          v-if="record.status === 'available'"
                          @click="onDeprecate(record)"
                        >
                          <span class="actions-more-item">弃用</span>
                        </a-doption>
                        <a-doption @click="goDetail(record)">
                          <span class="actions-more-item">详情</span>
                        </a-doption>
                        <a-doption @click="goEnvArtifacts(record)">
                          <span class="actions-more-item">环境制品</span>
                        </a-doption>
                        <a-doption @click="onYank(record)">
                          <span class="actions-more-item actions-more-danger">
                            <icon-delete />
                            下架
                          </span>
                        </a-doption>
                      </template>
                    </a-dropdown>
                  </a-space>
                </div>
              </template>
              <template #empty>
                <a-empty description="当前筛选下暂无制品">
                  <a-button type="primary" @click="openCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个制品
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            :total="pagination.total"
            :current="pagination.current"
            :page-size="pagination.pageSize"
            show-total
            @change="handlePageChange"
          />
        </div>
      </div>
    </div>

    <a-modal
      v-model:visible="createVisible"
      title="选择登记环境"
      :ok-loading="false"
      ok-text="继续登记"
      unmount-on-close
      @ok="confirmCreate"
    >
      <p class="create-hint">制品按环境登记。请选择要写入的目标环境，随后进入登记页。</p>
      <a-select
        v-model="createEnvId"
        placeholder="选择环境"
        allow-search
        style="width: 100%"
      >
        <a-option
          v-for="env in envOptions"
          :key="env.id"
          :value="env.id"
          :label="env.display_name || env.name"
        />
      </a-select>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconPlus,
  IconRefresh,
  IconMoreVertical,
  IconDelete,
  IconPushpin,
  IconDashboard,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  ARTIFACT_CRITICALITY_OPTIONS,
  ARTIFACT_DURATION_WINDOW_OPTIONS,
  ARTIFACT_EVAL_RESULT_OPTIONS,
  ARTIFACT_STATUS_OPTIONS,
  ARTIFACT_VULN_FILTER_OPTIONS,
  ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS,
  ARTIFACT_EVIDENCE_KIND_OPTIONS,
  artifactSelectLabel,
  artifactStatusColor,
  artifactStatusLabel,
  ensureArtifactCatalog,
  loadQualityEvalMap,
  qualityEvalColor,
  qualityEvalLabel,
} from '@/utils/artifact'

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const metaLoading = ref(false)
const items = ref([])
const qualityMap = ref({})
const keywords = ref('')
const filterAppId = ref(undefined)
const filterServiceId = ref(undefined)
const filterEnvId = ref(undefined)
const filterStatus = ref('available')
const filterWindow = ref(undefined)
const filterEval = ref(undefined)
const filterMissing = ref(undefined)
const filterCriticality = ref(undefined)
const filterMinCritical = ref(undefined)

const appOptions = ref([])
const envOptions = ref([])
const createVisible = ref(false)
const createEnvId = ref('')

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const missingKindOptions = computed(() =>
  ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS.length
    ? ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS
    : ARTIFACT_EVIDENCE_KIND_OPTIONS,
)

const columns = [
  { title: '名称 / 坐标', slotName: 'name', width: 220, ellipsis: true },
  { title: '应用 / 服务', slotName: 'scope', width: 160, ellipsis: true },
  { title: '环境', slotName: 'env', width: 120, ellipsis: true },
  { title: '变体', dataIndex: 'variant', width: 88 },
  { title: '架构', dataIndex: 'platform', width: 110 },
  { title: 'Digest', slotName: 'digest', width: 120 },
  { title: '状态', slotName: 'status', width: 168 },
  { title: '登记时间', slotName: 'create_at', width: 160 },
  { title: '操作', slotName: 'actions', width: 148, align: 'center' },
]

const appMap = computed(() => {
  const m = new Map()
  for (const a of appOptions.value) m.set(a.id, a)
  return m
})

const envMap = computed(() => {
  const m = new Map()
  for (const e of envOptions.value) m.set(e.id, e)
  return m
})

const serviceOptions = computed(() => {
  if (!filterAppId.value) return []
  const app = appMap.value.get(filterAppId.value)
  return app?.services || []
})

const serviceMap = computed(() => {
  const m = new Map()
  for (const a of appOptions.value) {
    for (const s of a.services || []) {
      m.set(s.id, { ...s, app_name: a.display_name || a.name })
    }
  }
  return m
})

function statusLabel(s) {
  return artifactStatusLabel(s)
}

function statusColor(s) {
  return artifactStatusColor(s)
}

function shortDigest(d) {
  if (!d) return '-'
  const x = String(d).replace(/^sha256:/, '')
  return x.length > 12 ? `${x.slice(0, 12)}…` : x
}

function displayName(record) {
  return artifactSelectLabel(record)
}

function coordText(record) {
  if (record.uri) return record.uri
  const repo = record.repository || ''
  const tag = record.tag || ''
  if (repo && tag) return `${repo}:${tag}`
  return repo || tag || '-'
}

function formatTime(t) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}

function appLabel(record) {
  if (record.application_name) return record.application_name
  const app = appMap.value.get(record.application_id)
  if (app) return app.display_name || app.name
  const svc = serviceMap.value.get(record.service_id)
  return svc?.app_name || '-'
}

function serviceLabel(record) {
  if (record.service_name) return record.service_name
  const svc = serviceMap.value.get(record.service_id)
  return svc?.name || record.service_id || '-'
}

function envLabel(record) {
  if (record.environment_name) return record.environment_name
  if (record.env_name) return record.env_name
  const env = envMap.value.get(record.environment_id)
  return env ? env.display_name || env.name : record.environment_id || '-'
}

async function loadMeta() {
  metaLoading.value = true
  try {
    const [appsResp, envsResp] = await Promise.all([
      API.flow.ApplicationList({ page_size: 500, page_number: 1, with_services: true }),
      API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 }),
    ])
    appOptions.value = appsResp?.items || []
    envOptions.value = envsResp?.items || []
  } catch (e) {
    Message.error(e?.message || '加载筛选选项失败')
  } finally {
    metaLoading.value = false
  }
}

async function loadList() {
  loading.value = true
  try {
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
    }
    if (keywords.value?.trim()) params.keywords = keywords.value.trim()
    if (filterAppId.value) params.application_id = filterAppId.value
    if (filterServiceId.value) params.service_id = filterServiceId.value
    if (filterEnvId.value) params.environment_id = filterEnvId.value
    if (filterStatus.value) params.status = filterStatus.value
    if (filterWindow.value) params.window = filterWindow.value
    if (filterEval.value) params.eval = filterEval.value
    if (filterMissing.value) params.missing = filterMissing.value
    if (filterCriticality.value) params.criticality = filterCriticality.value
    if (filterMinCritical.value) params.min_critical = Number(filterMinCritical.value)
    const data = await API.flow.ArtifactList(params)
    items.value = data?.items || []
    pagination.total = Number(data?.total || 0)
    qualityMap.value = await loadQualityEvalMap(
      items.value.map((x) => x.id),
      filterEnvId.value || undefined,
    )
  } catch (e) {
    Message.error(e?.message || '加载制品失败')
    items.value = []
    pagination.total = 0
    qualityMap.value = {}
  } finally {
    loading.value = false
  }
}

function hydrateFromQuery() {
  const q = route.query || {}
  keywords.value = String(q.keywords || '')
  filterAppId.value = String(q.application_id || '').trim() || undefined
  filterServiceId.value = String(q.service_id || '').trim() || undefined
  filterEnvId.value = String(q.environment_id || '').trim() || undefined
  filterStatus.value = q.status != null && String(q.status) !== '' ? String(q.status) : 'available'
  const win = String(q.window || '').trim()
  filterWindow.value = ARTIFACT_DURATION_WINDOW_OPTIONS.some((opt) => opt.value === win)
    ? win
    : undefined
  filterEval.value = String(q.eval || '').trim() || undefined
  filterMissing.value = String(q.missing || '').trim() || undefined
  filterCriticality.value = String(q.criticality || '').trim() || undefined
  filterMinCritical.value = String(q.min_critical || '').trim() || undefined
  const page = Number(q.page_number || 1)
  pagination.current = Number.isFinite(page) && page > 0 ? page : 1
}

function persistQuery() {
  const next = {}
  const kw = keywords.value.trim()
  if (kw) next.keywords = kw
  if (filterAppId.value) next.application_id = filterAppId.value
  if (filterServiceId.value) next.service_id = filterServiceId.value
  if (filterEnvId.value) next.environment_id = filterEnvId.value
  if (filterStatus.value && filterStatus.value !== 'available') next.status = filterStatus.value
  if (filterWindow.value) next.window = String(filterWindow.value)
  if (filterEval.value) next.eval = filterEval.value
  if (filterMissing.value) next.missing = filterMissing.value
  if (filterCriticality.value) next.criticality = filterCriticality.value
  if (filterMinCritical.value) next.min_critical = String(filterMinCritical.value)
  if (pagination.current > 1) next.page_number = String(pagination.current)
  router.replace({ query: next })
}

function handleSearch() {
  pagination.current = 1
  persistQuery()
  loadList()
}

function onAppChange() {
  filterServiceId.value = undefined
  handleSearch()
}

function resetFilters() {
  keywords.value = ''
  filterAppId.value = undefined
  filterServiceId.value = undefined
  filterEnvId.value = undefined
  filterStatus.value = 'available'
  filterWindow.value = undefined
  filterEval.value = undefined
  filterMissing.value = undefined
  filterCriticality.value = undefined
  filterMinCritical.value = undefined
  handleSearch()
}

function handlePageChange(page) {
  pagination.current = page
  persistQuery()
  loadList()
}

function openCreate() {
  createEnvId.value = filterEnvId.value || envOptions.value[0]?.id || ''
  if (!envOptions.value.length) {
    Message.warning('当前空间暂无可用环境，请先在资产中心创建环境')
    return
  }
  if (createEnvId.value && filterEnvId.value) {
    confirmCreate()
    return
  }
  createVisible.value = true
}

function confirmCreate() {
  const envId = createEnvId.value || filterEnvId.value
  if (!envId) {
    Message.warning('请选择环境')
    return false
  }
  createVisible.value = false
  router.push({
    name: 'ArtifactCreate',
    params: { envId },
    query: filterServiceId.value ? { service_id: filterServiceId.value } : undefined,
  })
  return true
}

function goDetail(record) {
  if (!record?.id) return
  router.push({ name: 'AppArtifactDetail', params: { id: record.id } })
}

function goEnvArtifacts(record) {
  const envId = record?.environment_id
  if (!envId) {
    Message.warning('缺少环境信息')
    return
  }
  router.push({
    name: 'EnvDetail',
    params: { id: envId },
    query: { tab: 'artifacts' },
  })
}

async function togglePin(record) {
  try {
    await API.flow.PinArtifact(record.id, { pinned: !record.pinned })
    Message.success(record.pinned ? '已取消钉住' : '已钉住')
    loadList()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  }
}

async function onDeprecate(record) {
  try {
    await API.flow.DeprecateArtifact(record.id)
    Message.success('已弃用')
    loadList()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  }
}

function onYank(record) {
  Modal.warning({
    title: '确认下架',
    content: `确定下架制品「${record.name || record.tag || record.id}」吗？下架后不可用于快速部署。`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.flow.YankArtifact(record.id)
        Message.success('已下架')
        loadList()
      } catch (e) {
        Message.error(e?.message || '操作失败')
      }
    },
  })
}

function goSbomSearch() {
  router.push({ name: 'ArtifactSBOMSearch' })
}

function goSecurityImpact() {
  router.push({ name: 'ArtifactSecurityImpact' })
}

function goPluginManifests() {
  router.push({ name: 'ArtifactPluginManifest' })
}

function goAnalytics() {
  router.push({ name: 'ArtifactAnalytics' })
}

function syncAppFromService() {
  if (!filterServiceId.value || filterAppId.value) return
  for (const app of appOptions.value) {
    if ((app.services || []).some((s) => s.id === filterServiceId.value)) {
      filterAppId.value = app.id
      return
    }
  }
}

onMounted(async () => {
  await ensureArtifactCatalog(true)
  hydrateFromQuery()
  await loadMeta()
  syncAppFromService()
  await loadList()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.actions-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

/* a-tooltip 触发层 + 文本：块级截断，hover 出全文 */
.name-ellipsis {
  display: block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.name-ellipsis .primary-link {
  display: inline;
}

.create-hint {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}
</style>
