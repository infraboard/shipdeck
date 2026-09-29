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
              <a-tag color="cyan" size="medium">{{ targetTypeLabel(detail.target_type) }}</a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || `${detail.cron_expr} · ${detail.timezone || 'UTC'}` }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <FavoriteButton
              resource-kind="schedule"
              :resource-id="String(detail.id || route.params.id)"
              :title="detail.name"
              route-name="CronScheduleDetail"
              :route-params="{ id: String(detail.id || route.params.id) }"
            />
            <PermAction code="flow.crontab:manage">
              <template #default="{ disabled }">
                <a-button :disabled="disabled" :loading="triggering" @click="handleTrigger">
                  <template #icon><icon-play-arrow /></template>
                  手动触发
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.crontab:manage">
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
                  <DetailTabOverviewShell
                    title="调度概览"
                    subtitle="看清何时跑、跑什么、跑在哪；高级原始配置按需打开。"
                  >
                    <template #actions>
                      <a-button type="outline" @click="configModalVisible = true">
                        <template #icon><icon-code /></template>
                        查看完整配置
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        label="状态"
                        :value="detail.enabled !== false ? '启用' : '禁用'"
                        highlight
                      >
                        <template #icon><icon-check-circle /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="目标" :value="targetTypeLabel(detail.target_type)">
                        <template #icon><icon-apps /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        label="Agent 环境"
                        :value="agentEnvName"
                      >
                        <template #icon><icon-storage /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="下次触发">
                        <span>{{ formatScheduleTime(detail.next_triggered_at) }}</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <a-tag size="small" color="arcoblue">{{ detail.namespace || 'default' }}</a-tag>
                            <a-tag v-if="detail.is_public" size="small" color="green">公开</a-tag>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.creator || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatScheduleTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                        <div v-if="purposeLabel" class="detail-field is-full">
                          <div class="detail-field-label">用途标签</div>
                          <div class="detail-field-value">
                            <a-tag size="small" color="orangered">{{ purposeLabel }}</a-tag>
                            <a-tag v-if="pluginLabel" size="small" color="cyan">{{ pluginLabel }}</a-tag>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">调度</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">Cron</div>
                          <div class="detail-field-value"><code class="cron-code">{{ detail.cron_expr }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">时区</div>
                          <div class="detail-field-value">{{ detail.timezone || 'UTC' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">下次触发</div>
                          <div class="detail-field-value">{{ formatScheduleTime(detail.next_triggered_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">上次触发</div>
                          <div class="detail-field-value">{{ formatScheduleTime(detail.last_triggered_at) }}</div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <div class="block-title-row">
                        <h3 class="detail-block-title">执行目标</h3>
                        <a-button type="text" @click="configModalVisible = true">
                          <template #icon><icon-code /></template>
                          原始配置
                        </a-button>
                      </div>

                      <article class="target-hub">
                        <div class="target-hub-top">
                          <div class="target-hub-kicker">{{ targetTypeLabel(detail.target_type) }}</div>
                          <a-tag size="small" color="arcoblue">{{ agentEnvName }}</a-tag>
                        </div>

                        <template v-if="detail.target_type === 'job'">
                          <h4 class="target-hub-title">
                            <a
                              v-if="detail.target?.job_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goJob(detail.target.job_id)"
                            >
                              {{ detail.target.job_name || detail.target.job_id }}
                            </a>
                            <span v-else>{{ detail.target?.job_name || '-' }}</span>
                          </h4>
                          <p class="target-hub-desc">
                            Job 位于
                            <code>{{ detail.target?.namespace || detail.namespace || 'default' }}</code>
                            ；调度归属
                            <code>{{ detail.namespace || 'default' }}</code>
                            ，任务详情在调度空间可见。
                          </p>
                        </template>

                        <template v-else-if="detail.target_type === 'trigger_policy'">
                          <h4 class="target-hub-title">
                            <a
                              v-if="detail.target?.policy_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTriggerPolicy(detail.target.policy_id)"
                            >
                              {{ triggerPolicyName || detail.target.policy_id }}
                            </a>
                            <span v-else>-</span>
                          </h4>
                          <p v-if="detail.target?.service_id" class="target-hub-desc">
                            服务：{{ triggerServiceLabel || detail.target.service_id }}
                          </p>
                        </template>

                        <template v-else-if="detail.target_type === 'pipeline_template'">
                          <h4 class="target-hub-title">
                            <a
                              v-if="detail.target?.template_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTemplate(detail.target.template_id)"
                            >
                              {{ detail.target.template_id }}
                            </a>
                            <span v-else>-</span>
                          </h4>
                        </template>

                        <div v-if="jobInputParamEntries.length" class="param-panel">
                          <div class="param-panel-head">
                            <span class="param-panel-title">入参覆盖</span>
                            <span class="param-panel-hint">仅展示相对 Job 默认值的覆盖项</span>
                          </div>
                          <div class="param-grid">
                            <div
                              v-for="row in jobInputParamEntries"
                              :key="row.key"
                              class="param-card"
                            >
                              <div class="param-card-label">{{ row.label }}</div>
                              <div class="param-card-value" :title="row.value">{{ row.value }}</div>
                              <div v-if="row.label !== row.key" class="param-card-key">{{ row.key }}</div>
                            </div>
                          </div>
                        </div>
                        <div v-else-if="detail.target_type === 'job'" class="param-empty">
                          未覆盖入参，执行时沿用 Job 默认值。
                        </div>
                      </article>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">策略</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">重叠</div>
                          <div class="detail-field-value">{{ overlapPolicyLabel(detail.overlap_policy) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">漏跑</div>
                          <div class="detail-field-value">{{ misfirePolicyLabel(detail.misfire_policy) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">补跑上限</div>
                          <div class="detail-field-value">{{ detail.max_catch_up || 5 }}</div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="records" title="触发记录">
                <div class="detail-tab-panel">
                  <div class="records-toolbar">
                    <a-select
                      v-model="recordStatus"
                      placeholder="状态"
                      allow-clear
                      style="width: 140px"
                      @change="reloadRecords"
                    >
                      <a-option
                        v-for="opt in RECORD_STATUS_OPTIONS"
                        :key="opt.value"
                        :value="opt.value"
                      >
                        {{ opt.label }}
                      </a-option>
                    </a-select>
                    <a-button @click="reloadRecords">
                      <template #icon><icon-refresh /></template>
                      刷新
                    </a-button>
                  </div>
                  <a-spin :loading="recordsLoading">
                    <a-table
                      :columns="recordColumns"
                      :data="records"
                      :pagination="false"
                      row-key="id"
                    >
                      <template #status="{ record }">
                        <a-tag size="small" :color="recordStatusColor(record.status)">
                          {{ recordStatusLabel(record.status) }}
                        </a-tag>
                      </template>
                      <template #source="{ record }">
                        {{ triggerSourceLabel(record.trigger_source) }}
                      </template>
                      <template #time="{ record }">
                        {{ formatScheduleTime(record.triggered_at) }}
                      </template>
                      <template #downstream="{ record }">
                        <a
                          v-if="record.task_id"
                          class="primary-link"
                          href="javascript:;"
                          @click.prevent="goTask(record.task_id)"
                        >
                          任务 {{ shortId(record.task_id) }}
                        </a>
                        <a
                          v-else-if="record.pipeline_task_id"
                          class="primary-link"
                          href="javascript:;"
                          @click.prevent="goPipeline(record.pipeline_task_id)"
                        >
                          流水线 {{ shortId(record.pipeline_task_id) }}
                        </a>
                        <span v-else class="muted-text">-</span>
                      </template>
                      <template #empty>
                        <a-empty description="暂无触发记录" />
                      </template>
                    </a-table>
                    <div v-if="recordPager.total > recordPager.pageSize" class="list-pagination">
                      <a-pagination
                        v-model:current="recordPager.current"
                        :total="recordPager.total"
                        :page-size="recordPager.pageSize"
                        show-total
                        @change="loadRecords"
                      />
                    </div>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :cron-schedule-id="String(route.params.id || '')"
                    resource-kind="cron_schedule"
                    :show-toolbar="true"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="定时任务不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="configModalVisible"
      title="完整配置"
      :width="720"
      :footer="false"
      unmount-on-close
    >
      <p class="config-modal-hint">
        原始执行目标 JSON，供排障与对接使用；日常查看请以页面字段为准。
      </p>
      <div class="config-modal-toolbar">
        <a-button type="outline" size="small" @click="copyTargetJson">
          <template #icon><icon-copy /></template>
          复制
        </a-button>
      </div>
      <div class="config-json-viewer">
        <ConfigFileCodeViewer
          :content="targetJson"
          format="json"
          :min-height="200"
          :max-height="480"
        />
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconLeft,
  IconEdit,
  IconPlayArrow,
  IconRefresh,
  IconCode,
  IconCheckCircle,
  IconApps,
  IconStorage,
  IconCopy,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import FavoriteButton from '@/components/FavoriteButton.vue'
import PermAction from '@/components/PermAction.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import ConfigFileCodeViewer from '@/components/ConfigFileCodeViewer.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  RECORD_STATUS_OPTIONS,
  ensureCrontabCatalog,
  formatScheduleTime,
  misfirePolicyLabel,
  overlapPolicyLabel,
  recordStatusColor,
  recordStatusLabel,
  targetTypeLabel,
  triggerSourceLabel,
} from '@/utils/crontab'

/** 常见 Job 入参中文名（未知 key 仍展示原名） */
const INPUT_PARAM_LABELS = {
  environment: '环境',
  facility_ref: 'DNS 设施',
  instance_ids: '域名列表',
  region: '地域',
  sync_records: '同步解析记录',
  dry_run: '演练模式',
  debug: '调试',
}

const PURPOSE_LABELS = {
  resource_sync: '资源同步',
}

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'CronScheduleList' })
const { activeTab } = useTabAnchor(['basic', 'records', 'events'], { defaultTab: 'basic' })
const loading = ref(false)
const triggering = ref(false)
const recordsLoading = ref(false)
const configModalVisible = ref(false)
const detail = ref(null)
const records = ref([])
const recordStatus = ref(undefined)
const triggerPolicyName = ref('')
const triggerServiceLabel = ref('')

const recordPager = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const recordColumns = [
  { title: '时间', slotName: 'time', width: 170 },
  { title: '来源', slotName: 'source', width: 80 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '下游', slotName: 'downstream', width: 160 },
  { title: '说明', dataIndex: 'message', ellipsis: true, tooltip: true },
]

const targetJson = computed(() => JSON.stringify(detail.value?.target || {}, null, 2))

const agentEnvName = computed(() => {
  const t = detail.value?.target
  return t?.env_name || t?.agent_label?.env_name || '-'
})

const purposeLabel = computed(() => {
  const purpose = String(detail.value?.labels?.purpose || '').trim()
  if (!purpose) return ''
  return PURPOSE_LABELS[purpose] || purpose
})

const pluginLabel = computed(() => {
  const plugin = String(detail.value?.labels?.plugin || '').trim()
  return plugin || ''
})

const jobInputParamEntries = computed(() => {
  const params = detail.value?.target?.input_params
  if (!params || typeof params !== 'object') return []
  return Object.keys(params)
    .sort()
    .map((key) => {
      const raw = params[key]
      let value = ''
      if (raw == null) value = ''
      else if (typeof raw === 'object') value = JSON.stringify(raw)
      else value = String(raw)
      return {
        key,
        label: INPUT_PARAM_LABELS[key] || key,
        value: value || '—',
      }
    })
})

const copyTargetJson = async () => {
  try {
    await navigator.clipboard.writeText(targetJson.value)
    Message.success('已复制完整配置')
  } catch {
    Message.error('复制失败')
  }
}

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 8 ? `${s.slice(0, 8)}…` : s
}

const goEdit = () => router.push({ name: 'CronScheduleEdit', params: { id: route.params.id } })
const goTask = (id) => router.push({ name: 'TaskDetail', params: { id } })
const goPipeline = (id) => router.push({ name: 'PipelineTaskDetail', params: { id } })
const goTriggerPolicy = (id) => router.push({ name: 'TriggerPolicyDetail', params: { id } })
const goTemplate = (id) => router.push({ name: 'PipelineTemplateDetail', params: { id } })
const goJob = (id) => router.push({ name: 'JobDetail', params: { id } })

const resolveTriggerTargetLabels = async () => {
  triggerPolicyName.value = ''
  triggerServiceLabel.value = ''
  const target = detail.value?.target
  if (detail.value?.target_type !== 'trigger_policy' || !target?.policy_id) return
  try {
    const pol = await API.flow.TriggerPolicyDetail(target.policy_id, { with_services: true })
    triggerPolicyName.value = pol?.name || ''
    const sid = String(target.service_id || '').trim()
    if (!sid) return
    const svc = (pol?.services || []).find((s) => s.id === sid)
    if (svc) {
      triggerServiceLabel.value = `${svc.display_name || svc.name || sid}${svc.path ? ` (${svc.path})` : ''}`
    }
  } catch {
    // keep ids as fallback
  }
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.flow.ScheduleDetail(route.params.id)
    await resolveTriggerTargetLabels()
  } catch {
    detail.value = null
    triggerPolicyName.value = ''
    triggerServiceLabel.value = ''
  } finally {
    loading.value = false
  }
}

const loadRecords = async () => {
  try {
    recordsLoading.value = true
    const params = {
      schedule_id: route.params.id,
      page_number: recordPager.current,
      page_size: recordPager.pageSize,
    }
    if (recordStatus.value) params.status = recordStatus.value
    const resp = await API.flow.CronRecordList(params)
    records.value = resp?.items || []
    recordPager.total = Number(resp?.total || 0)
  } catch {
    records.value = []
    recordPager.total = 0
  } finally {
    recordsLoading.value = false
  }
}

const reloadRecords = () => {
  recordPager.current = 1
  loadRecords()
}

const handleTrigger = async () => {
  try {
    triggering.value = true
    await API.flow.TriggerSchedule(route.params.id)
    Message.success('已提交触发')
    activeTab.value = 'records'
    await Promise.all([loadDetail(), reloadRecords()])
  } catch (e) {
    Message.error(e?.message || '触发失败')
  } finally {
    triggering.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'records' && !records.value.length) loadRecords()
})

onMounted(async () => {
  await ensureCrontabCatalog()
  await loadDetail()
  if (activeTab.value === 'records') await loadRecords()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.block-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.block-title-row .detail-block-title {
  margin: 0;
}

.cron-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  padding: 2px 6px;
  background: var(--color-fill-2);
}

.target-hub {
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.target-hub-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.target-hub-kicker {
  color: var(--color-text-3);
  font-size: 12px;
  letter-spacing: 0.02em;
}

.target-hub-title {
  margin: 0 0 6px;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--color-text-1);
}

.target-hub-desc {
  margin: 0;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}

.target-hub-desc code {
  font-size: 12px;
}

.param-panel {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--color-border-2);
}

.param-panel-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.param-panel-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.param-panel-hint {
  font-size: 12px;
  color: var(--color-text-3);
}

.param-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 12px;
}

.param-card {
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.param-card-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}

.param-card-value {
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
  font-variant-numeric: tabular-nums;
  line-height: 1.45;
}

.param-card-key {
  margin-top: 4px;
  font-size: 11px;
  color: var(--color-text-4);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.param-empty {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--color-border-2);
  font-size: 13px;
  color: var(--color-text-3);
}

.config-modal-hint {
  margin: 0 0 12px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.5;
}

.config-modal-toolbar {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 8px;
}

.config-json-viewer {
  border: 1px solid var(--color-border-2);
  overflow: hidden;
}

.config-json-viewer :deep(.config-file-viewer) {
  border-top: none;
}

.records-toolbar {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-bottom: 12px;
}

@media (max-width: 720px) {
  .param-grid {
    grid-template-columns: 1fr;
  }
}
</style>
