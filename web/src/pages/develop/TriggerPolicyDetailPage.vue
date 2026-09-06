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
              <h1 class="detail-hero-title">{{ detail.name }}</h1>
              <a-tag :color="detail.enabled !== false ? 'green' : 'gray'" size="medium">
                {{ detail.enabled !== false ? '启用' : '禁用' }}
              </a-tag>
              <a-tag color="cyan" size="medium">{{ eventProviderLabel(detail.event_provider) }}</a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || `${eventTypeLabel(detail.event_type)} · ${detail.pipeline_template_id || '-'}` }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="flow.trigger:manage">
              <template #default="{ disabled }">
                <a-button :disabled="disabled" :loading="triggering" @click="openManualModal">
                  <template #icon><icon-play-arrow /></template>
                  手动触发
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.trigger:manage">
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
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value"><code>{{ detail.namespace || 'default' }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.enabled !== false ? 'success' : 'default'"
                              :text="detail.enabled !== false ? '启用' : '禁用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">公开</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.is_public ? 'success' : 'default'"
                              :text="detail.is_public ? '公开' : '私有'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">优先级</div>
                          <div class="detail-field-value tabular-nums">{{ detail.priority || 0 }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">匹配条件</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">提供方</div>
                          <div class="detail-field-value">{{ eventProviderLabel(detail.event_provider) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">事件类型</div>
                          <div class="detail-field-value">{{ eventTypeLabel(detail.event_type) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">子事件</div>
                          <div class="detail-field-value">
                            <template v-if="(detail.sub_event_types || []).length">
                              <a-tag
                                v-for="se in detail.sub_event_types"
                                :key="se"
                                size="small"
                                style="margin-right: 6px"
                              >
                                {{ subEventTypeLabel(se) }}
                              </a-tag>
                            </template>
                            <span v-else class="is-muted">不限</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">分支模式</div>
                          <div class="detail-field-value">
                            {{ (detail.branch_patterns || []).join(', ') || '不限' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Tag 模式</div>
                          <div class="detail-field-value">
                            {{ (detail.tag_patterns || []).join(', ') || '不限' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">路径 include</div>
                          <div class="detail-field-value">
                            {{ (detail.path_patterns || []).join(', ') || '不限' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">路径 ignore</div>
                          <div class="detail-field-value">
                            {{ (detail.path_ignore_patterns || []).join(', ') || '无' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">绑定服务</div>
                          <div class="detail-field-value">
                            <template v-if="boundServices.length">
                              <a
                                v-for="svc in boundServices"
                                :key="svc.id"
                                class="service-chip"
                                href="javascript:;"
                                @click.prevent="goService(svc)"
                              >
                                <a-tag
                                  size="small"
                                  :color="svc.status && svc.status !== 'active' ? 'gray' : 'purple'"
                                >
                                  {{ svc.display_name || svc.name || svc.id }}
                                  <span class="is-muted">({{ svc.path || '/' }})</span>
                                  <span v-if="svc.status && svc.status !== 'active'" class="is-muted">
                                    · 已停用
                                  </span>
                                </a-tag>
                              </a>
                            </template>
                            <span v-else-if="(detail.service_ids || []).length" class="is-muted">
                              {{ detail.service_ids.join(', ') }}
                            </span>
                            <span v-else class="is-muted">未绑定（策略无效）</span>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">目标与入口</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">流水线模板</div>
                          <div class="detail-field-value">
                            <a
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTemplate"
                            >
                              {{ detail.pipeline_template?.name || detail.pipeline_template_id || '-' }}
                            </a>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">Webhook URL</div>
                          <div class="detail-field-value webhook-url">
                            <code>{{ webhookURL }}</code>
                            <a-button type="text" size="mini" @click="copyWebhook">复制</a-button>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">联调提示</div>
                          <div class="detail-field-value">
                            <ul class="webhook-tips">
                              <li v-for="(tip, idx) in webhookTips" :key="idx">{{ tip }}</li>
                            </ul>
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="records" title="触发记录">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="触发记录"
                    subtitle="Webhook / 手动 / 定时派发结果；失败与未匹配可重投"
                  >
                    <template #actions>
                      <a-space wrap>
                        <a-select
                          v-model="recordStatus"
                          placeholder="记录状态"
                          allow-clear
                          style="width: 160px"
                          @change="onRecordFilter"
                        >
                          <a-option
                            v-for="opt in TRIGGER_RECORD_STATUS_OPTIONS"
                            :key="opt.value"
                            :value="opt.value"
                          >
                            {{ opt.label }}
                          </a-option>
                        </a-select>
                        <a-button :loading="recordsLoading" @click="loadRecords">
                          <template #icon><icon-refresh /></template>
                          刷新
                        </a-button>
                      </a-space>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="总记录" :value="recordTotal" highlight>
                        <template #icon><icon-history /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="本页" :value="records.length">
                        <template #icon><icon-list /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="可重投" :value="retryableOnPage">
                        <template #icon><icon-refresh /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="筛选">
                        <a-tag v-if="recordStatus" size="small">
                          {{ triggerRecordStatusLabel(recordStatus) }}
                        </a-tag>
                        <span v-else class="is-muted">全部状态</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-block">
                    <a-spin :loading="recordsLoading">
                      <a-table
                        :columns="recordColumns"
                        :data="records"
                        :pagination="false"
                        row-key="id"
                      >
                        <template #status="{ record }">
                          <a-badge
                            :status="triggerRecordStatusBadge(record.status)"
                            :text="triggerRecordStatusLabel(record.status)"
                          />
                        </template>
                        <template #type="{ record }">
                          {{ triggerTypeLabel(record.trigger_type) }}
                        </template>
                        <template #service="{ record }">
                          <span v-if="record.service_name || record.service_id">
                            {{ record.service_name || record.service_id }}
                            <span v-if="record.service_path" class="is-muted">
                              · {{ record.service_path }}
                            </span>
                          </span>
                          <span v-else class="is-muted">-</span>
                        </template>
                        <template #pipeline="{ record }">
                          <a
                            v-if="record.pipeline_task_id"
                            class="primary-link"
                            href="javascript:;"
                            @click.prevent="goPipeline(record.pipeline_task_id)"
                          >
                            {{
                              record.pipeline_task?.status
                                ? `${record.pipeline_task.status} · ${record.pipeline_task_id.slice(0, 8)}…`
                                : `${record.pipeline_task_id.slice(0, 8)}…`
                            }}
                          </a>
                          <span v-else>-</span>
                        </template>
                        <template #time="{ record }">
                          {{ formatTriggerTime(record.create_at || record.trigger_at) }}
                        </template>
                        <template #actions="{ record }">
                          <PermAction
                            v-if="canRetryRecord(record)"
                            code="flow.trigger:manage"
                          >
                            <template #default="{ disabled }">
                              <a-button
                                type="text"
                                size="small"
                                :disabled="disabled"
                                :loading="retryingId === record.id"
                                @click="handleRetry(record)"
                              >
                                重投
                              </a-button>
                            </template>
                          </PermAction>
                          <span v-else class="is-muted">-</span>
                        </template>
                        <template #empty>
                          <a-empty description="暂无触发记录" />
                        </template>
                      </a-table>
                    </a-spin>
                    <div v-if="recordTotal > recordPageSize" class="list-pagination">
                      <a-pagination
                        v-model:current="recordPage"
                        :total="recordTotal"
                        :page-size="recordPageSize"
                        show-total
                        @change="onRecordPage"
                      />
                    </div>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :trigger-policy-id="String(route.params.id || '')"
                    resource-kind="trigger_policy"
                    show-overview-header
                    overview-title="操作记录"
                    overview-subtitle="策略变更与触发派发审计"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
    </a-spin>

    <a-modal
      v-model:visible="manualVisible"
      title="手动触发"
      :ok-loading="triggering"
      unmount-on-close
      @before-ok="onManualBeforeOk"
    >
      <a-form layout="vertical">
        <a-alert
          v-if="needsServicePick"
          type="info"
          style="margin-bottom: 12px"
        >
          本策略绑定多个服务，请选择要构建的服务
        </a-alert>
        <a-form-item v-if="manualServiceOptions.length" label="服务" :required="needsServicePick">
          <a-select
            v-model="manualForm.service_id"
            allow-search
            allow-clear
            placeholder="选择服务"
          >
            <a-option v-for="svc in manualServiceOptions" :key="svc.id" :value="svc.id">
              {{ svc.display_name || svc.name }} ({{ svc.path || '/' }})
            </a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="分支（可选）">
          <a-input v-model="manualForm.branch" placeholder="如 main" allow-clear />
        </a-form-item>
        <p v-if="!canManualSubmit" class="is-muted">{{ manualBlockReason }}</p>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconEdit,
  IconHistory,
  IconLeft,
  IconList,
  IconPlayArrow,
  IconRefresh,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  TRIGGER_RECORD_STATUS_OPTIONS,
  ensureTriggerCatalog,
  eventProviderLabel,
  eventTypeLabel,
  formatTriggerTime,
  subEventTypeLabel,
  triggerRecordStatusBadge,
  triggerRecordStatusLabel,
  triggerTypeLabel,
  webhookIngressURL,
} from '@/utils/trigger'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'TriggerPolicyList' })
const { activeTab } = useTabAnchor(['basic', 'records', 'events'])

const loading = ref(false)
const triggering = ref(false)
const detail = ref(null)
const boundServices = ref([])
const manualVisible = ref(false)
const manualForm = ref({ service_id: '', branch: '' })
const recordsLoading = ref(false)
const records = ref([])
const recordPage = ref(1)
const recordPageSize = 10
const recordTotal = ref(0)
const recordStatus = ref('')
const retryingId = ref('')

const manualServiceOptions = computed(() => boundServices.value)

const needsServicePick = computed(() => (detail.value?.service_ids || []).length > 1)

const canManualSubmit = computed(() => {
  if (!needsServicePick.value) return true
  return !!manualForm.value.service_id
})

const manualBlockReason = computed(() => {
  if (needsServicePick.value && !manualForm.value.service_id) return '请选择要触发的服务'
  return ''
})

const canRetryRecord = (record) => {
  const s = String(record?.status || '')
  return s === 'failed' || s === 'unmatched'
}

const retryableOnPage = computed(
  () => records.value.filter((r) => canRetryRecord(r)).length,
)

const recordColumns = [
  { title: '状态', slotName: 'status', width: 110 },
  { title: '方式', slotName: 'type', width: 90 },
  { title: '服务', slotName: 'service', width: 180 },
  { title: '流水线', slotName: 'pipeline', width: 160 },
  { title: '消息', dataIndex: 'message', ellipsis: true, tooltip: true },
  { title: '时间', slotName: 'time', width: 170 },
  { title: '操作', slotName: 'actions', width: 88, align: 'center' },
]

const webhookURL = computed(() =>
  webhookIngressURL(detail.value?.event_provider, detail.value?.namespace),
)

const webhookTips = computed(() => {
  const p = detail.value?.event_provider || 'gitlab'
  const common = [
    '仓库路径需能反查到应用；Push 请带文件变更列表以便命中服务 Path',
    '生产环境请配置 FLOW_TRIGGER_WEBHOOK_SECRET',
  ]
  if (p === 'github') {
    return [
      'GitHub：Settings → Webhooks，Content type 选 application/json',
      '鉴权头：X-Hub-Signature-256（与平台共享密钥做 HMAC）',
      ...common,
    ]
  }
  if (p === 'gitlab') {
    return [
      'GitLab：Settings → Webhooks，勾选 Push / Merge request 等',
      '鉴权头：X-Gitlab-Token（与 FLOW_TRIGGER_WEBHOOK_SECRET 一致）',
      ...common,
    ]
  }
  return [
    '自定义：POST JSON，Header 可带 X-Trigger-Webhook-Secret',
    ...common,
  ]
})

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.flow.TriggerPolicyDetail(route.params.id, {
      with_template: true,
      with_services: true,
    })
    boundServices.value = detail.value?.services || []
  } catch {
    Message.error('加载失败')
    detail.value = null
    boundServices.value = []
  } finally {
    loading.value = false
  }
}

const openManualModal = () => {
  const ids = detail.value?.service_ids || []
  manualForm.value = {
    service_id: ids.length === 1 ? ids[0] : '',
    branch: '',
  }
  manualVisible.value = true
}

const submitManual = async () => {
  if (!canManualSubmit.value) {
    Message.error(manualBlockReason.value || '请完善触发参数')
    return false
  }
  try {
    triggering.value = true
    const payload = { policy_id: route.params.id }
    if (manualForm.value.service_id) payload.service_id = manualForm.value.service_id
    else if (idsSingleService()) payload.service_id = idsSingleService()
    if (manualForm.value.branch?.trim()) payload.branch = manualForm.value.branch.trim()
    await API.flow.ManualTriggerPolicy(payload)
    Message.success('已提交触发')
    activeTab.value = 'records'
    await loadRecords()
    return true
  } catch (e) {
    Message.error(e?.message || '触发失败')
    return false
  } finally {
    triggering.value = false
  }
}

const onManualBeforeOk = async () => {
  return submitManual()
}

const idsSingleService = () => {
  const ids = detail.value?.service_ids || []
  return ids.length === 1 ? ids[0] : ''
}

const loadRecords = async () => {
  try {
    recordsLoading.value = true
    const params = {
      match_policy_id: route.params.id,
      page_number: recordPage.value,
      page_size: recordPageSize,
      with_refs: true,
    }
    if (recordStatus.value) params.status = recordStatus.value
    const resp = await API.flow.TriggerRecordList(params)
    records.value = resp?.items || []
    recordTotal.value = Number(resp?.total || 0)
  } catch {
    records.value = []
    recordTotal.value = 0
  } finally {
    recordsLoading.value = false
  }
}

const onRecordPage = (page) => {
  recordPage.value = page
  loadRecords()
}

const onRecordFilter = () => {
  recordPage.value = 1
  loadRecords()
}

const goEdit = () => router.push({ name: 'TriggerPolicyEdit', params: { id: route.params.id } })
const goTemplate = () => {
  const id = detail.value?.pipeline_template_id
  if (id) router.push({ name: 'PipelineTemplateDetail', params: { id } })
}
const goPipeline = (id) => router.push({ name: 'PipelineTaskDetail', params: { id } })
const goService = (svc) => {
  const appId = svc?.application_id
  const sid = svc?.id
  if (appId && sid) {
    router.push({ name: 'AppServiceDetail', params: { id: appId, serviceId: sid } })
    return
  }
  if (appId) router.push({ name: 'AppDetail', params: { id: appId } })
}

const copyWebhook = async () => {
  try {
    await navigator.clipboard.writeText(webhookURL.value)
    Message.success('已复制 Webhook URL')
  } catch {
    Message.error('复制失败')
  }
}

const handleRetry = async (record) => {
  try {
    retryingId.value = record.id
    await API.flow.RetryTriggerRecord(record.id)
    Message.success('已重投')
    await loadRecords()
  } catch (e) {
    Message.error(e?.message || '重投失败')
  } finally {
    retryingId.value = ''
  }
}

watch(activeTab, (tab) => {
  if (tab === 'records') loadRecords()
})

onMounted(async () => {
  await ensureTriggerCatalog()
  await loadDetail()
  if (activeTab.value === 'records') await loadRecords()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}
.webhook-url {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.webhook-url code {
  word-break: break-all;
}
.webhook-tips {
  margin: 0;
  padding-left: 18px;
  color: var(--color-text-2);
  line-height: 1.7;
}
.is-muted {
  color: var(--color-text-3);
}
.tabular-nums {
  font-variant-numeric: tabular-nums;
}
.service-chip {
  display: inline-block;
  margin-right: 6px;
  margin-bottom: 4px;
  text-decoration: none;
}
.service-chip:hover :deep(.arco-tag) {
  opacity: 0.85;
}
</style>
