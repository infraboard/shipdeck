<template>
  <div class="operation-log-panel">
    <DetailTabOverviewShell
      v-if="showOverviewHeader"
      :title="overviewTitle"
      :subtitle="overviewSubtitle"
    >
      <template #actions>
        <a-space wrap>
          <a-select
            v-if="kindFilterable"
            v-model="localKind"
            placeholder="资源类型"
            allow-clear
            style="width: 160px"
            @change="reload"
          >
            <a-option
              v-for="opt in resolvedKindOptions"
              :key="opt.value"
              :value="opt.value"
            >
              {{ opt.label }}
            </a-option>
          </a-select>
          <a-button :loading="loading" @click="reload">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </a-space>
      </template>

      <template #metrics>
        <DetailTabMetricChip label="总记录" :value="pagination.total" highlight>
          <template #icon><icon-history /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="本页展示" :value="items.length">
          <template #icon><icon-list /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="本页有差异" :value="diffOnPageCount">
          <template #icon><icon-exclamation-circle /></template>
        </DetailTabMetricChip>
        <DetailTabStatusPanel label="筛选与最近">
          <a-tag v-if="filterLabel" size="small">{{ filterLabel }}</a-tag>
          <span v-if="latestEventText" class="latest-event is-muted" :title="latestEventText">
            {{ latestEventText }}
          </span>
          <span v-else class="is-muted">{{ loadError || '暂无记录' }}</span>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <div v-else-if="showToolbar" class="operation-log-toolbar">
      <a-select
        v-if="kindFilterable"
        v-model="localKind"
        placeholder="资源类型"
        allow-clear
        style="width: 160px"
        @change="reload"
      >
        <a-option
          v-for="opt in resolvedKindOptions"
          :key="opt.value"
          :value="opt.value"
        >
          {{ opt.label }}
        </a-option>
      </a-select>
      <a-button @click="reload">
        <template #icon><icon-refresh /></template>
        刷新
      </a-button>
    </div>

    <a-spin :loading="loading" class="operation-log-spin">
      <div :class="tableWrapClass">
        <a-table
          :columns="columns"
          :data="items"
          :pagination="false"
          row-key="id"
          :table-layout-fixed="true"
          :expandable="expandable"
          size="small"
        >
          <template #expand-icon="{ expanded }">
            <icon-right :style="{ transform: expanded ? 'rotate(90deg)' : 'none' }" />
          </template>
          <template #expand-row="{ record }">
            <EventDiffView :record="record" />
          </template>
          <template #time="{ record }">
            {{ formatEventTime(record.time || record.created_at) }}
          </template>
          <template #operator="{ record }">
            {{ eventOperator(record) }}
          </template>
          <template #type="{ record }">
            <a-tag size="small" color="arcoblue">{{ eventTypeLabel(record.type) }}</a-tag>
          </template>
          <template #kind="{ record }">
            {{ eventKindLabel(record.resource_kind) }}
          </template>
          <template #resource="{ record }">
            <div class="resource-cell">
              <a
                v-if="canOpenEventResource(record)"
                class="primary-link"
                href="javascript:;"
                @click.prevent="openResource(record)"
              >
                {{ record.resource_name || '-' }}
              </a>
              <span v-else class="primary-text">{{ record.resource_name || '-' }}</span>
              <span class="muted-text">{{ eventSummary(record) }}</span>
            </div>
          </template>
          <template #diff="{ record }">
            <a-tag v-if="record.is_diff" size="small" color="orangered">有差异</a-tag>
            <span v-else class="muted-text">-</span>
          </template>
          <template #empty>
            <a-empty :description="loadError || '暂无操作记录'" />
          </template>
        </a-table>
      </div>

      <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
        <a-pagination
          :total="pagination.total"
          :current="pagination.current"
          :page-size="pagination.pageSize"
          show-total
          @change="onPageChange"
        />
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  IconExclamationCircle,
  IconHistory,
  IconList,
  IconRefresh,
  IconRight,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EventDiffView from '@/components/EventDiffView.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  canOpenEventResource,
  ensureEventCatalog,
  eventKindLabel,
  eventOperator,
  eventResourceRoute,
  eventSummary,
  eventTypeLabel,
  formatEventTime,
  resolveEventOperatorLabels,
} from '@/utils/operationLog'

const router = useRouter()

const DEFAULT_APP_KIND_OPTIONS = [
  { value: 'application', label: '应用' },
  { value: 'app_service', label: '服务' },
]

const DEFAULT_ENV_KIND_OPTIONS = [
  { value: 'environment', label: '环境' },
  { value: 'facility', label: '公共设施' },
  { value: 'deploy_template', label: '部署模版' },
  { value: 'deploy_spec', label: '部署规格' },
]

const DEFAULT_DEPLOY_UNIT_KIND_OPTIONS = [
  { value: 'deploy_unit', label: '部署单元' },
  { value: 'deploy_config', label: '应用配置' },
  { value: 'service_deploy', label: '部署记录' },
  { value: 'service_instance', label: '运行实例' },
]

const DEFAULT_SPACE_KIND_OPTIONS = [
  { value: 'namespace', label: '项目空间 / 成员' },
  { value: 'secret', label: '密钥' },
  { value: 'api_key', label: 'API Key' },
  { value: 'service_account', label: '服务账号' },
  { value: 'space_build_policy', label: '构建策略' },
  { value: 'space_release_policy', label: '发版策略' },
  { value: 'space_quality_policy', label: '质量门禁' },
]

const props = defineProps({
  applicationId: { type: String, default: '' },
  serviceId: { type: String, default: '' },
  secretId: { type: String, default: '' },
  tokenId: { type: String, default: '' },
  jobId: { type: String, default: '' },
  agentId: { type: String, default: '' },
  namespaceId: { type: String, default: '' },
  /** 业务空间 code：开启空间治理聚合（成员 + 凭证 + 策略） */
  spaceCode: { type: String, default: '' },
  environmentId: { type: String, default: '' },
  facilityId: { type: String, default: '' },
  cronScheduleId: { type: String, default: '' },
  triggerPolicyId: { type: String, default: '' },
  deployUnitId: { type: String, default: '' },
  resourceKind: { type: String, default: '' },
  /** 按事件类型过滤，如 secret.rotated */
  eventType: { type: String, default: '' },
  showToolbar: { type: Boolean, default: false },
  /** 部署单元详情等场景：顶栏指标格 + 筛选，替代简易 toolbar */
  showOverviewHeader: { type: Boolean, default: false },
  overviewTitle: { type: String, default: '操作记录' },
  overviewSubtitle: {
    type: String,
    default: '审计事件；展开行可查看配置差异',
  },
  kindFilterable: { type: Boolean, default: false },
  /** 自定义资源类型筛选项；不传时按 applicationId / environmentId 推断 */
  kindOptions: { type: Array, default: null },
  pageSize: { type: Number, default: 20 },
})

const loading = ref(false)
const loadError = ref('')
const items = ref([])
const localKind = ref(props.resourceKind || undefined)
const pagination = reactive({
  current: 1,
  pageSize: props.pageSize,
  total: 0,
})

const resolvedKindOptions = computed(() => {
  if (Array.isArray(props.kindOptions) && props.kindOptions.length) {
    return props.kindOptions
  }
  if (props.spaceCode) return DEFAULT_SPACE_KIND_OPTIONS
  if (props.deployUnitId) return DEFAULT_DEPLOY_UNIT_KIND_OPTIONS
  if (props.environmentId) return DEFAULT_ENV_KIND_OPTIONS
  return DEFAULT_APP_KIND_OPTIONS
})

const expandable = {
  title: '',
  width: 36,
  expandedRowKeys: undefined,
}

const columns = [
  { title: '时间', slotName: 'time', width: 170 },
  { title: '操作人', slotName: 'operator', width: 110 },
  { title: '操作', slotName: 'type', width: 110 },
  { title: '资源类型', slotName: 'kind', width: 100 },
  { title: '资源 / 说明', slotName: 'resource' },
  { title: '差异', slotName: 'diff', width: 80, align: 'center' },
]

const tableWrapClass = computed(() =>
  props.showOverviewHeader ? 'operation-log-table-block' : '',
)

const diffOnPageCount = computed(
  () => items.value.filter((item) => item?.is_diff).length,
)

const filterLabel = computed(() => {
  const kind = localKind.value || props.resourceKind
  if (!kind) return '全部类型'
  const hit = resolvedKindOptions.value.find((opt) => opt.value === kind)
  return hit?.label || kind
})

const latestEventText = computed(() => {
  const latest = items.value[0]
  if (!latest) return ''
  const type = eventTypeLabel(latest.type)
  const time = formatEventTime(latest.time || latest.created_at)
  return `最近：${type} · ${time}`
})

const buildParams = () => {
  const params = {
    page_number: pagination.current,
    page_size: pagination.pageSize,
    order_by: 'DESC',
  }
  if (props.applicationId) params.application_id = props.applicationId
  if (props.serviceId) params.service_id = props.serviceId
  if (props.secretId) params.secret_id = props.secretId
  if (props.tokenId) params.token_id = props.tokenId
  if (props.jobId) params.job_id = props.jobId
  if (props.agentId) params.agent_id = props.agentId
  if (props.namespaceId) params.namespace_id = props.namespaceId
  if (props.environmentId) params.environment_id = props.environmentId
  if (props.facilityId) params.facility_id = props.facilityId
  if (props.cronScheduleId) params.cron_schedule_id = props.cronScheduleId
  if (props.triggerPolicyId) params.trigger_policy_id = props.triggerPolicyId
  if (props.deployUnitId) params.deploy_unit_id = props.deployUnitId
  if (props.eventType) params.type = props.eventType

  if (props.spaceCode) {
    // 空间治理聚合：成员(system) + 凭证/策略(业务 code)
    params.space_code = props.spaceCode
  } else if (
    props.environmentId ||
    props.facilityId ||
    props.namespaceId ||
    props.resourceKind === 'environment' ||
    props.resourceKind === 'facility' ||
    props.resourceKind === 'namespace' ||
    props.resourceKind === 'storage_retention'
  ) {
    params.namespace = 'system'
  }

  const kind = localKind.value || props.resourceKind
  if (kind) params.resource_kind = kind
  return params
}

const loadData = async () => {
  try {
    loading.value = true
    const resp = await API.flow.EventList(buildParams())
    items.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
    loadError.value = ''
    await resolveEventOperatorLabels(items.value)
  } catch {
    items.value = []
    pagination.total = 0
    loadError.value = '操作记录没加载出来'
  } finally {
    loading.value = false
  }
}

const reload = () => {
  pagination.current = 1
  loadData()
}

const onPageChange = (page) => {
  pagination.current = page
  loadData()
}

watch(
  () => [
    props.applicationId,
    props.serviceId,
    props.secretId,
    props.tokenId,
    props.jobId,
    props.agentId,
    props.namespaceId,
    props.environmentId,
    props.facilityId,
    props.cronScheduleId,
    props.triggerPolicyId,
    props.deployUnitId,
    props.resourceKind,
    props.eventType,
  ],
  () => {
    localKind.value = props.resourceKind || localKind.value
    reload()
  },
)

onMounted(async () => {
  await ensureEventCatalog()
  await loadData()
})

const openResource = (record) => {
  const route = eventResourceRoute(record)
  if (route) router.push(route)
}

defineExpose({ reload })
</script>

<style scoped>
.operation-log-toolbar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  margin-bottom: 12px;
}

.operation-log-spin {
  display: block;
  width: 100%;
  min-height: 160px;
}

.resource-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.primary-text {
  font-weight: 500;
  color: var(--color-text-1);
}

.primary-link {
  font-weight: 500;
  color: rgb(var(--link-6));
  text-decoration: none;
}

.primary-link:hover {
  color: rgb(var(--link-5));
}

.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}

.operation-log-table-block {
  margin-bottom: 0;
}

.latest-event {
  font-size: 12px;
  line-height: 1.45;
  word-break: break-all;
}

.list-pagination {
  margin-top: 12px;
  display: flex;
  justify-content: flex-end;
}

:deep(.arco-table-expand-content .arco-table-td) {
  background: var(--color-fill-1);
}
</style>
