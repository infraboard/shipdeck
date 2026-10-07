<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">公共设施</h1>
          <a-tag color="arcoblue" size="medium">{{ filtered.length }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          平台所有环境共享的公共能力资产（网关 / 对象存储 / 数据库 / 缓存 / 消息队列 / 密钥库 /
          Kubernetes…）。这里用于全局盘点与检索；新增与变更仍在「环境详情 · 公共设施」完成。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="load">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <!-- 类型是第一分类：同一种设施才可比较 / 互换（顺序与计数都来自后端 catalog） -->
        <div class="status-chips">
          <button
            type="button"
            class="status-chip"
            :class="{ 'is-active': !activeKind }"
            @click="setKind('')"
          >
            全部
            <span class="status-chip-count">{{ facilities.length }}</span>
          </button>
          <button
            v-for="k in kindTabs"
            :key="k.kind"
            type="button"
            class="status-chip"
            :class="{ 'is-active': activeKind === k.kind }"
            @click="setKind(k.kind)"
          >
            {{ k.label }}
            <span class="status-chip-count">{{ k.count }}</span>
          </button>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="keyword"
            placeholder="搜索名称 / 地址 / 产品"
            allow-clear
            class="search-input"
            @search="onFilterChange"
            @press-enter="onFilterChange"
            @clear="onFilterChange"
          />
          <a-space :size="12" wrap>
            <EnvSelectField
              v-model="environmentId"
              placeholder="全部环境"
              class="env-filter"
            />
            <a-select
              v-model="filterStatus"
              placeholder="全部状态"
              allow-clear
              style="width: 130px"
              @change="onFilterChange"
            >
              <a-option v-for="opt in FACILITY_STATUS_OPTIONS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-checkbox v-model="onlyManaged" @change="onFilterChange">
              只看系统组件托管
            </a-checkbox>
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :columns="columns" :data="paged" :pagination="false" row-key="id">
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="openDetail(record)">
                    {{ record.name }}
                  </a>
                  <span class="muted-text">{{ record.provider || record.id }}</span>
                </div>
              </template>
              <template #kind="{ record }">
                <a-tag size="small" :color="kindColor(record.kind)">
                  {{ kindLabel(record.kind) }}
                </a-tag>
              </template>
              <template #environment="{ record }">
                <span>{{ envLabel(record.environment_id) }}</span>
              </template>
              <template #address="{ record }">
                <a
                  v-if="isHttpUrl(facilityDisplayAddress(record))"
                  class="address-link"
                  :href="facilityDisplayAddress(record)"
                  target="_blank"
                  rel="noopener"
                >
                  {{ facilityDisplayAddress(record) }}
                </a>
                <code v-else class="address-code">{{ facilityDisplayAddress(record) }}</code>
              </template>
              <template #criticality="{ record }">
                {{ facilityCriticalityLabel(record.criticality) }}
              </template>
              <template #status="{ record }">
                <a-space :size="4">
                  <a-tag size="small" :color="facilityStatusTagColor(record.status)">
                    {{ facilityStatusLabel(record.status) }}
                  </a-tag>
                  <a-tag v-if="record.enabled === false" size="small" color="gray">已停用</a-tag>
                </a-space>
              </template>
              <template #source="{ record }">
                <a-tag v-if="isManaged(record)" size="small" color="arcoblue">系统组件</a-tag>
                <span v-else class="muted-text">手工登记</span>
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-button type="text" @click="goEnvFacilities(record)">
                    <template #icon><icon-location /></template>
                    环境内查看
                  </a-button>
                  <a-dropdown
                    v-if="record.console_url || record.docs_url || record.kind === 'gateway'"
                    trigger="click"
                    position="br"
                  >
                    <a-button type="text" class="actions-more-trigger" title="更多">
                      <template #icon><icon-more-vertical /></template>
                    </a-button>
                    <template #content>
                      <a-doption v-if="record.console_url" @click="openExternal(record.console_url)">
                        <span class="actions-more-item"><icon-link />打开控制台</span>
                      </a-doption>
                      <a-doption v-if="record.docs_url" @click="openExternal(record.docs_url)">
                        <span class="actions-more-item"><icon-link />打开文档</span>
                      </a-doption>
                      <a-doption v-if="record.kind === 'gateway'" @click="goGatewayDetail(record)">
                        <span class="actions-more-item"><icon-cloud />网关详情</span>
                      </a-doption>
                    </template>
                  </a-dropdown>
                </div>
              </template>
              <template #empty>
                <a-empty :description="hasActiveFilters ? '没有匹配的公共设施' : '暂无公共设施'">
                  <a-button v-if="hasActiveFilters" type="primary" @click="resetFilters">
                    <template #icon><icon-refresh /></template>
                    清除筛选
                  </a-button>
                  <a-link v-else href="javascript:;" @click="goEnvManage">去「环境管理」登记</a-link>
                </a-empty>
              </template>
            </a-table>
          </div>

          <div v-if="filtered.length > pagination.pageSize" class="list-pagination">
            <a-pagination
              :total="filtered.length"
              :current="pagination.current"
              :page-size="pagination.pageSize"
              show-total
              @change="onPageChange"
            />
          </div>
        </a-spin>
      </div>
    </div>

    <!-- 只读详情：全局盘点不做变更，编辑仍在「环境详情 · 公共设施」 -->
    <a-drawer
      v-model:visible="detailVisible"
      :width="560"
      :title="detail?.name || '公共设施详情'"
      unmount-on-close
    >
      <template v-if="detail">
        <div class="drawer-tags">
          <a-tag :color="kindColor(detail.kind)" size="medium">{{ kindLabel(detail.kind) }}</a-tag>
          <a-tag :color="facilityStatusTagColor(detail.status)" size="medium">
            {{ facilityStatusLabel(detail.status) }}
          </a-tag>
          <a-tag v-if="detail.enabled === false" size="medium" color="gray">已停用</a-tag>
          <a-tag v-if="isManaged(detail)" size="medium" color="arcoblue">系统组件</a-tag>
        </div>

        <a-descriptions :column="1" bordered size="medium" class="drawer-desc">
          <a-descriptions-item label="归属环境">
            {{ envLabel(detail.environment_id) }}
          </a-descriptions-item>
          <a-descriptions-item label="来源">
            {{ isManaged(detail) ? `系统组件：${managedComponent(detail)}` : '手工登记' }}
          </a-descriptions-item>
          <a-descriptions-item label="接入地址">
            <a
              v-if="isHttpUrl(facilityDisplayAddress(detail))"
              class="address-link"
              :href="facilityDisplayAddress(detail)"
              target="_blank"
              rel="noopener"
            >
              {{ facilityDisplayAddress(detail) }}
            </a>
            <code v-else>{{ facilityDisplayAddress(detail) }}</code>
          </a-descriptions-item>
          <a-descriptions-item label="控制台">
            <a v-if="detail.console_url" :href="detail.console_url" target="_blank" rel="noopener">
              打开控制台
            </a>
            <span v-else class="muted-text">未配置</span>
          </a-descriptions-item>
          <a-descriptions-item label="文档">
            <a v-if="detail.docs_url" :href="detail.docs_url" target="_blank" rel="noopener">
              {{ detail.docs_url }}
            </a>
            <span v-else class="muted-text">未配置</span>
          </a-descriptions-item>
          <a-descriptions-item label="产品 / 供应商">
            {{ detail.provider || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="关键度">
            {{ facilityCriticalityLabel(detail.criticality) }}
          </a-descriptions-item>
          <a-descriptions-item label="协议 / 地址">
            {{ protocolHost(detail) }}
          </a-descriptions-item>
          <a-descriptions-item label="地域 / 可用区">
            {{ [detail.region, detail.zone].filter(Boolean).join(' / ') || '—' }}
          </a-descriptions-item>
          <a-descriptions-item v-if="detail.kind === 'kubernetes'" label="调度池">
            {{ detail.pool || '—' }}
          </a-descriptions-item>
          <a-descriptions-item v-if="detail.kind === 'gateway'" label="共享模式">
            {{ detail.share_mode === 'namespace' || detail.share_mode === 'dedicated' ? '空间独占' : '公共' }}
          </a-descriptions-item>
          <a-descriptions-item label="负责人">
            {{ (detail.owners || []).join('、') || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="负责团队">
            {{ detail.owner_team || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="支持渠道">
            {{ detail.support_channel || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="维护窗口">
            {{ detail.maintenance_window || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="版本">
            {{ detail.version || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="备注">
            {{ detail.note || '—' }}
          </a-descriptions-item>
        </a-descriptions>

        <div v-if="detail.usage_guide" class="drawer-guide">
          <div class="drawer-guide-title">使用说明</div>
          <MarkdownView :content="detail.usage_guide" />
        </div>
      </template>

      <template #footer>
        <a-space>
          <a-button v-if="detail?.kind === 'gateway'" @click="goGatewayDetail(detail)">
            <template #icon><icon-cloud /></template>
            网关详情
          </a-button>
          <a-button type="primary" @click="goEnvFacilities(detail)">
            <template #icon><icon-location /></template>
            环境内查看
          </a-button>
        </a-space>
      </template>
    </a-drawer>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  IconCloud,
  IconLink,
  IconLocation,
  IconMoreVertical,
  IconRefresh,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EnvSelectField from '@/components/EnvSelectField.vue'
import MarkdownView from '@/components/MarkdownView.vue'
import {
  FACILITY_KIND_OPTIONS,
  FACILITY_STATUS_OPTIONS,
  ensureFacilityCatalog,
  facilityCriticalityLabel,
  facilityDisplayAddress,
  facilityKindLabel,
  facilityStatusLabel,
  facilityStatusTagColor,
  isHttpUrl,
} from '@/utils/facility'

// 类型名与分组**只从后端 catalog 取**（见 utils/facility.js / skill backend-catalog）：
// 前端再抄一份枚举，就会出现"后端加了 agent、前端列表里显示成 agent"这种漂移。
// 这里只保留**颜色**（纯展示，catalog 不表达视觉）。
const KIND_COLORS = {
  gateway: 'orange',
  object_storage: 'cyan',
  database: 'purple',
  cache: 'red',
  mq: 'green',
  secret_store: 'gold',
  kubernetes: 'arcoblue',
  service_registry: 'arcoblue',
  agent: 'lime',
}

const route = useRoute()
const router = useRouter()

const facilities = ref([])
const loading = ref(false)
const activeKind = ref('')
const keyword = ref('')
const filterStatus = ref(undefined)
const onlyManaged = ref(false)
const envNames = ref({})
const detail = ref(null)
const detailVisible = ref(false)

const pagination = reactive({ current: 1, pageSize: 20 })

const kindLabel = (kind) => facilityKindLabel(kind) || kind || '未分类'
const kindColor = (kind) => KIND_COLORS[kind] || 'gray'
const isManaged = (f) => !!f?.labels?.['shipdeck.io/managed-component']
const managedComponent = (f) => f?.labels?.['shipdeck.io/managed-component'] || ''
const shortId = (id) => (id ? String(id).slice(0, 8) : '—')
const envLabel = (id) => envNames.value[id] || shortId(id)

// 环境是**上下文参数**，锚定到 URL，刷新 / 分享可恢复（其余筛选项留在内存）
const environmentId = computed({
  get: () => String(route.query.environment_id || ''),
  set: (value) => {
    const query = { ...route.query }
    if (value) query.environment_id = value
    else delete query.environment_id
    router.replace({ query })
  },
})

// 只展示"当前确实有设施"的类型，避免一排空标签。
// 顺序按 catalog 声明（推荐 → 可选 → 平台托管 → 其他），未声明的类型排最后。
const kindOrder = computed(() => {
  const idx = new Map()
  FACILITY_KIND_OPTIONS.forEach((o, i) => {
    if (o?.value) idx.set(o.value, i)
  })
  return idx
})
const kindTabs = computed(() => {
  const counts = new Map()
  for (const f of facilities.value) {
    if (!f?.kind) continue
    counts.set(f.kind, (counts.get(f.kind) || 0) + 1)
  }
  const order = kindOrder.value
  return [...counts.keys()]
    .sort((a, b) => {
      const ia = order.has(a) ? order.get(a) : Number.MAX_SAFE_INTEGER
      const ib = order.has(b) ? order.get(b) : Number.MAX_SAFE_INTEGER
      return ia === ib ? a.localeCompare(b) : ia - ib
    })
    .map((kind) => ({ kind, label: kindLabel(kind), count: counts.get(kind) }))
})

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return facilities.value.filter((f) => {
    if (activeKind.value && f.kind !== activeKind.value) return false
    if (filterStatus.value && f.status !== filterStatus.value) return false
    if (onlyManaged.value && !isManaged(f)) return false
    if (environmentId.value && f.environment_id !== environmentId.value) return false
    if (!kw) return true
    return (
      String(f.name || '').toLowerCase().includes(kw) ||
      String(f.address || '').toLowerCase().includes(kw) ||
      String(f.provider || '').toLowerCase().includes(kw)
    )
  })
})

const paged = computed(() => {
  const start = (pagination.current - 1) * pagination.pageSize
  return filtered.value.slice(start, start + pagination.pageSize)
})

const hasActiveFilters = computed(
  () =>
    !!activeKind.value ||
    !!keyword.value ||
    !!filterStatus.value ||
    onlyManaged.value ||
    !!environmentId.value,
)

const columns = [
  { title: '名称', slotName: 'name', width: 220, ellipsis: true },
  { title: '类型', slotName: 'kind', width: 130 },
  { title: '环境', slotName: 'environment', width: 150, ellipsis: true },
  { title: '接入地址', slotName: 'address', ellipsis: true },
  { title: '关键度', slotName: 'criticality', width: 90 },
  { title: '状态', slotName: 'status', width: 130 },
  { title: '来源', slotName: 'source', width: 110 },
  { title: '操作', slotName: 'actions', width: 160, align: 'center' },
]

const protocolHost = (f) => {
  if (!f) return '—'
  const proto = String(f.protocol || '')
  const host = String(f.host || '')
  const port = f.port ? `:${f.port}` : ''
  if (!host) return proto || '—'
  return proto ? `${proto}://${host}${port}` : `${host}${port}`
}

const setKind = (kind) => {
  activeKind.value = kind || ''
  onFilterChange()
}

const onFilterChange = () => {
  pagination.current = 1
}

const onPageChange = (page) => {
  pagination.current = page
}

const resetFilters = () => {
  activeKind.value = ''
  keyword.value = ''
  filterStatus.value = undefined
  onlyManaged.value = false
  environmentId.value = ''
  onFilterChange()
}

const openDetail = (record) => {
  detail.value = record
  detailVisible.value = true
}

const openExternal = (url) => {
  if (url) window.open(url, '_blank', 'noopener')
}

const goEnvFacilities = (record) => {
  if (!record?.environment_id) return
  detailVisible.value = false
  router.push({
    name: 'EnvDetail',
    params: { id: record.environment_id },
    query: { tab: 'facilities' },
  })
}

const goGatewayDetail = (record) => {
  if (!record?.id) return
  detailVisible.value = false
  router.push({ name: 'GatewayDetail', params: { id: record.id } })
}

const goEnvManage = () => router.push({ name: 'EnvManage' })

const load = async () => {
  loading.value = true
  try {
    // 类型字典从后端 catalog 取（列表的"类型"列 / 分组 chips 都依赖它）
    await ensureFacilityCatalog()
    // 设施是**按环境归属**的（接口要求 environment_id），
    // 所以"全局设施视图"= 遍历可见环境再合并 —— 这样才能一屏看到所有公共设施。
    const envResp = await API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 })
    const envs = envResp?.items || []
    envNames.value = Object.fromEntries(envs.map((e) => [e.id, e.display_name || e.name || e.id]))

    const results = await Promise.all(
      envs.map((e) =>
        API.cmdb
          .FacilityList({ environment_id: e.id, page_size: 500, page_number: 1 })
          .catch(() => null),
      ),
    )
    facilities.value = results.flatMap((r) => r?.items || [])
  } finally {
    loading.value = false
  }
}

watch(
  () => route.query.environment_id,
  () => onFilterChange(),
)

onMounted(load)
</script>

<style scoped>
.env-filter {
  width: 240px;
}

.status-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border-2);
}

.status-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  color: var(--color-text-2);
  font-size: 13px;
  cursor: pointer;
}

.status-chip:hover {
  border-color: var(--color-primary-light-3);
  color: var(--color-text-1);
}

.status-chip.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
  color: rgb(var(--primary-6));
}

.status-chip-count {
  font-size: 12px;
  color: var(--color-text-3);
}

.status-chip.is-active .status-chip-count {
  color: rgb(var(--primary-6));
}

.table-spin {
  display: block;
  width: 100%;
  min-height: 240px;
}

.address-link {
  color: rgb(var(--primary-6));
  word-break: break-all;
}

.address-code {
  font-family: var(--font-mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 12px;
}

.drawer-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 16px;
}

.drawer-guide {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--color-border-2);
}

.drawer-guide-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
</style>
