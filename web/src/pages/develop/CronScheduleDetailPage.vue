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
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">调度</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">Cron</div>
                          <div class="detail-field-value"><code>{{ detail.cron_expr }}</code></div>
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
                      <h3 class="detail-block-title">目标</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">类型</div>
                          <div class="detail-field-value">{{ targetTypeLabel(detail.target_type) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Agent 环境</div>
                          <div class="detail-field-value">
                            {{ detail.target?.env_name || detail.target?.agent_label?.env_name || '-' }}
                          </div>
                        </div>
                        <div
                          v-if="detail.target_type === 'trigger_policy' && detail.target?.policy_id"
                          class="detail-field is-full"
                        >
                          <div class="detail-field-label">触发策略</div>
                          <div class="detail-field-value">
                            <a
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTriggerPolicy(detail.target.policy_id)"
                            >
                              {{ triggerPolicyName || detail.target.policy_id }}
                            </a>
                          </div>
                        </div>
                        <div
                          v-if="detail.target_type === 'trigger_policy' && detail.target?.service_id"
                          class="detail-field is-full"
                        >
                          <div class="detail-field-label">服务</div>
                          <div class="detail-field-value">
                            <template v-if="triggerServiceLabel">
                              {{ triggerServiceLabel }}
                              <span class="is-muted"> · <code>{{ detail.target.service_id }}</code></span>
                            </template>
                            <code v-else>{{ detail.target.service_id }}</code>
                          </div>
                        </div>
                        <div
                          v-else-if="detail.target_type === 'pipeline_template' && detail.target?.template_id"
                          class="detail-field is-full"
                        >
                          <div class="detail-field-label">流水线模板</div>
                          <div class="detail-field-value">
                            <a
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTemplate(detail.target.template_id)"
                            >
                              {{ detail.target.template_id }}
                            </a>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">配置</div>
                          <div class="detail-field-value">
                            <pre class="target-json">{{ targetJson }}</pre>
                          </div>
                        </div>
                      </div>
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
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconEdit, IconPlayArrow, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import FavoriteButton from '@/components/FavoriteButton.vue'
import PermAction from '@/components/PermAction.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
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

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'CronScheduleList' })
const loading = ref(false)
const triggering = ref(false)
const recordsLoading = ref(false)
const detail = ref(null)
const records = ref([])
const recordStatus = ref(undefined)
const activeTab = ref(String(route.query.tab || 'basic'))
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

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 8 ? `${s.slice(0, 8)}…` : s
}

const goEdit = () => router.push({ name: 'CronScheduleEdit', params: { id: route.params.id } })
const goTask = (id) => router.push({ name: 'TaskDetail', params: { id } })
const goPipeline = (id) => router.push({ name: 'PipelineTaskDetail', params: { id } })
const goTriggerPolicy = (id) => router.push({ name: 'TriggerPolicyDetail', params: { id } })
const goTemplate = (id) => router.push({ name: 'PipelineTemplateDetail', params: { id } })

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

watch(
  () => route.query.tab,
  (tab) => {
    if (tab) activeTab.value = String(tab)
  },
)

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
.target-json {
  margin: 0;
  padding: 12px;
  background: var(--color-fill-2);
  font-size: 12px;
  line-height: 1.5;
  overflow: auto;
  max-height: 240px;
}
.records-toolbar {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-bottom: 12px;
}
</style>
