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
              <h1 class="detail-hero-title">{{ detail.apex }}</h1>
              <a-tag :color="domainSyncStatusColor(detail.sync_status)" size="medium">
                {{ domainSyncStatusLabel(detail.sync_status) }}
              </a-tag>
              <a-tag color="cyan" size="medium">
                {{ domainProviderLabel(detail.provider) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.note || '平台级 DNS Zone：解析镜像与 Host 绑定；同步走插件 Job。' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="cmdb.domain:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="openSync">
                  <template #icon><icon-sync /></template>
                  同步
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="overview" title="概览">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="Zone 概览"
                    subtitle="纳管信息与最近同步；改解析请到云商或提交同步 Job 回写镜像。"
                  >
                    <template #metrics>
                      <DetailTabMetricChip label="活跃记录" :value="detail.record_count ?? 0" highlight>
                        <template #icon><icon-list /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="绑定" :value="bindingTotal" />
                      <DetailTabStatusPanel label="同步">
                        <a-tag :color="domainSyncStatusColor(detail.sync_status)" size="small">
                          {{ domainSyncStatusLabel(detail.sync_status) }}
                        </a-tag>
                        <span v-if="detail.last_sync_at" class="is-muted">
                          {{ formatDomainTime(detail.last_sync_at) }}
                        </span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基础信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <span class="detail-field-label">Zone Id</span>
                          <span class="detail-field-value is-mono">{{ detail.id }}</span>
                        </div>
                        <div class="detail-field">
                          <span class="detail-field-label">根域名</span>
                          <span class="detail-field-value">{{ detail.apex }}</span>
                        </div>
                        <div class="detail-field">
                          <span class="detail-field-label">提供商</span>
                          <span class="detail-field-value">{{ domainProviderLabel(detail.provider) }}</span>
                        </div>
                        <div class="detail-field is-full">
                          <span class="detail-field-label">DNS Facility</span>
                          <span class="detail-field-value is-mono">{{ detail.facility_ref || '-' }}</span>
                        </div>
                        <div class="detail-field">
                          <span class="detail-field-label">云侧域名 Id</span>
                          <span class="detail-field-value is-mono">
                            {{ detail.external_domain_id || '-' }}
                          </span>
                        </div>
                        <div class="detail-field">
                          <span class="detail-field-label">创建时间</span>
                          <span class="detail-field-value">{{ formatDomainTime(detail.create_at) }}</span>
                        </div>
                        <div class="detail-field is-full">
                          <span class="detail-field-label">备注</span>
                          <span class="detail-field-value" :class="{ 'is-muted': !detail.note }">
                            {{ detail.note || '-' }}
                          </span>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">最近同步</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <span class="detail-field-label">状态</span>
                          <span class="detail-field-value">
                            <a-tag :color="domainSyncStatusColor(detail.sync_status)" size="small">
                              {{ domainSyncStatusLabel(detail.sync_status) }}
                            </a-tag>
                          </span>
                        </div>
                        <div class="detail-field">
                          <span class="detail-field-label">时间</span>
                          <span class="detail-field-value">
                            {{ formatDomainTime(detail.last_sync_at) }}
                          </span>
                        </div>
                        <div class="detail-field is-full">
                          <span class="detail-field-label">说明</span>
                          <span
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.last_sync_message }"
                          >
                            {{ detail.last_sync_message || '-' }}
                          </span>
                        </div>
                        <div class="detail-field is-full">
                          <span class="detail-field-label">Task</span>
                          <span class="detail-field-value">
                            <router-link
                              v-if="detail.last_sync_task_id"
                              class="primary-link"
                              :to="{ name: 'TaskDetail', params: { id: detail.last_sync_task_id } }"
                            >
                              {{ detail.last_sync_task_id }}
                            </router-link>
                            <span v-else class="is-muted">-</span>
                          </span>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">周期同步</h3>
                      <article class="domain-sync-hub">
                        <div class="domain-sync-hub-main">
                          <p class="domain-sync-hub-desc">
                            周期回写走系统空间定时任务（Job
                            <code>tencent_domain_sync</code>，公开可见）；与上方「同步」共用同一插件。
                          </p>
                          <dl class="domain-sync-hub-facts">
                            <div class="domain-sync-hub-fact">
                              <dt>Facility</dt>
                              <dd :class="{ 'is-muted': !detail.facility_ref }">
                                {{ detail.facility_ref || '未绑定' }}
                              </dd>
                            </div>
                            <div class="domain-sync-hub-fact">
                              <dt>根域名</dt>
                              <dd>{{ detail.apex }}</dd>
                            </div>
                          </dl>
                        </div>
                        <div class="domain-sync-hub-actions">
                          <a-button type="outline" @click="goScheduleList">
                            查看定时任务
                          </a-button>
                          <PermAction code="flow.crontab:manage">
                            <template #default="{ disabled }">
                              <a-button type="primary" :disabled="disabled" @click="goCreateSchedule">
                                新建同步定时
                              </a-button>
                            </template>
                          </PermAction>
                        </div>
                      </article>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="records" title="解析记录">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="解析记录"
                    subtitle="云商 Pull 镜像；phase=missing 表示上次同步云侧已不见。"
                  >
                    <template #actions>
                      <a-button :loading="recordsLoading" @click="loadRecords">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="本页" :value="records.length" highlight>
                        <template #icon><icon-list /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="总数" :value="recordTotal" />
                      <DetailTabMetricChip label="漂移" :value="driftCount" />
                    </template>
                  </DetailTabOverviewShell>

                  <div class="list-toolbar tab-toolbar">
                    <a-input-search
                      v-model="recordKeywords"
                      placeholder="主机记录 / 值 / FQDN"
                      allow-clear
                      class="search-input"
                      @search="searchRecords"
                      @press-enter="searchRecords"
                      @clear="searchRecords"
                    />
                    <a-space :size="12" wrap>
                      <a-select
                        v-model="filterRecordType"
                        placeholder="RR 类型"
                        allow-clear
                        style="width: 120px"
                        @change="searchRecords"
                      >
                        <a-option
                          v-for="opt in recordTypeOptions"
                          :key="opt.value"
                          :value="opt.value"
                        >
                          {{ opt.label }}
                        </a-option>
                      </a-select>
                      <a-select
                        v-model="filterRecordPhase"
                        placeholder="相位"
                        allow-clear
                        style="width: 140px"
                        @change="searchRecords"
                      >
                        <a-option
                          v-for="opt in recordPhaseOptions"
                          :key="opt.value"
                          :value="opt.value"
                        >
                          {{ opt.label }}
                        </a-option>
                      </a-select>
                    </a-space>
                  </div>

                  <section class="detail-block">
                    <a-table
                      :columns="recordColumns"
                      :data="records"
                      :pagination="false"
                      :loading="recordsLoading"
                      row-key="id"
                      size="small"
                    >
                      <template #name="{ record }">
                        <div class="name-cell">
                          <span>{{ record.name }}</span>
                          <div v-if="record.fqdn" class="muted-text">{{ record.fqdn }}</div>
                        </div>
                      </template>
                      <template #phase="{ record }">
                        <a-tag :color="domainRecordPhaseColor(record.phase)" size="small">
                          {{ domainRecordPhaseLabel(record.phase) }}
                        </a-tag>
                        <a-tag v-if="record.drift" color="orangered" size="small">漂移</a-tag>
                      </template>
                      <template #enabled="{ record }">
                        <a-tag :color="record.enabled ? 'green' : 'gray'" size="small">
                          {{ record.enabled ? '启用' : '停用' }}
                        </a-tag>
                      </template>
                      <template #empty>
                        <a-empty description="暂无解析记录">
                          <a-button type="primary" @click="openSync">
                            <template #icon><icon-sync /></template>
                            去同步
                          </a-button>
                        </a-empty>
                      </template>
                    </a-table>
                    <div
                      v-if="recordTotal > recordPageSize"
                      class="list-pagination"
                    >
                      <a-pagination
                        :total="recordTotal"
                        :current="recordPage"
                        :page-size="recordPageSize"
                        show-total
                        @change="onRecordPageChange"
                      />
                    </div>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="bindings" title="Host 绑定">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="Host 绑定"
                    subtitle="消费意图元数据；漂移只标记，第一期不强制推云。"
                  >
                    <template #actions>
                      <PermAction code="cmdb.domain:manage">
                        <template #default="{ disabled }">
                          <a-button type="primary" :disabled="disabled" @click="openBindModal">
                            <template #icon><icon-plus /></template>
                            绑定主机名
                          </a-button>
                        </template>
                      </PermAction>
                      <a-button :loading="bindingsLoading" @click="loadBindings">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="绑定数" :value="bindingTotal" highlight>
                        <template #icon><icon-link /></template>
                      </DetailTabMetricChip>
                    </template>
                  </DetailTabOverviewShell>

                  <section class="detail-block">
                    <a-table
                      :columns="bindingColumns"
                      :data="bindings"
                      :pagination="false"
                      :loading="bindingsLoading"
                      row-key="id"
                      size="small"
                    >
                      <template #hostname="{ record }">
                        <span class="is-mono">{{ record.hostname }}</span>
                      </template>
                      <template #actions="{ record }">
                        <div class="actions-cell">
                          <PermAction code="cmdb.domain:manage">
                            <template #default="{ disabled }">
                              <a-button
                                type="text"
                                status="danger"
                                :disabled="disabled"
                                @click="confirmUnbind(record)"
                              >
                                <template #icon><icon-delete /></template>
                                解除
                              </a-button>
                            </template>
                          </PermAction>
                        </div>
                      </template>
                      <template #empty>
                        <a-empty description="暂无 Host 绑定">
                          <a-button type="primary" @click="openBindModal">
                            <template #icon><icon-plus /></template>
                            创建第一个绑定
                          </a-button>
                        </a-empty>
                      </template>
                    </a-table>
                  </section>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="Zone 不存在或已删除" />
    </a-spin>

    <DomainSyncModal
      v-model:visible="syncModalVisible"
      :zone="detail"
      @success="onSyncSuccess"
    />

    <a-modal
      v-model:visible="bindModalVisible"
      title="绑定主机名"
      :ok-loading="bindSubmitting"
      :ok-button-props="{ disabled: !!bindBlockReason }"
      ok-text="绑定"
      unmount-on-close
      width="520px"
      @ok="submitBind"
    >
      <a-form :model="bindForm" layout="vertical">
        <a-form-item label="完整主机名" required>
          <a-input
            v-model="bindForm.hostname"
            placeholder="如 api.example.com"
            allow-clear
          />
        </a-form-item>
        <a-form-item label="网关 Facility">
          <a-input
            v-model="bindForm.gateway_facility_ref"
            placeholder="可选，期望指向的网关设施 Id"
            allow-clear
          />
        </a-form-item>
        <a-form-item label="期望解析值">
          <a-input
            v-model="bindForm.expected_value"
            placeholder="可选，IP 或 CNAME"
            allow-clear
          />
        </a-form-item>
        <a-form-item label="备注">
          <a-input v-model="bindForm.note" placeholder="可选" allow-clear />
        </a-form-item>
      </a-form>
      <p v-if="bindBlockReason" class="submit-block-hint">{{ bindBlockReason }}</p>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconDelete,
  IconLeft,
  IconLink,
  IconList,
  IconPlus,
  IconRefresh,
  IconSync,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DomainSyncModal from '@/components/DomainSyncModal.vue'
import PermAction from '@/components/PermAction.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  domainProviderLabel,
  domainRecordPhaseColor,
  domainRecordPhaseLabel,
  domainRecordPhaseOptions,
  domainRecordTypeOptions,
  domainSyncStatusColor,
  domainSyncStatusLabel,
  ensureDomainCatalog,
  formatDomainTime,
} from '@/utils/domain'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'DomainZoneList' })
const { activeTab } = useTabAnchor(['overview', 'records', 'bindings'], {
  defaultTab: 'overview',
})

const loading = ref(false)
const detail = ref(null)
const syncModalVisible = ref(false)

const records = ref([])
const recordsLoading = ref(false)
const recordsLoaded = ref(false)
const recordKeywords = ref('')
const filterRecordType = ref(undefined)
const filterRecordPhase = ref(undefined)
const recordPage = ref(1)
const recordPageSize = 50
const recordTotal = ref(0)
const recordTypeOptions = ref([])
const recordPhaseOptions = ref([])

const bindings = ref([])
const bindingsLoading = ref(false)
const bindingsLoaded = ref(false)
const bindingTotal = ref(0)

const bindModalVisible = ref(false)
const bindSubmitting = ref(false)
const bindForm = reactive({
  hostname: '',
  gateway_facility_ref: '',
  expected_value: '',
  note: '',
})

const bindBlockReason = computed(() => {
  if (!String(bindForm.hostname || '').trim()) return '请填写完整主机名'
  return ''
})

const driftCount = computed(() => records.value.filter((r) => r.drift).length)

const recordColumns = [
  { title: '主机记录', slotName: 'name', width: 160, ellipsis: true },
  { title: '类型', dataIndex: 'type', width: 80 },
  { title: '值', dataIndex: 'value', ellipsis: true },
  { title: 'TTL', dataIndex: 'ttl', width: 80 },
  { title: '线路', dataIndex: 'line', width: 90 },
  { title: '相位', slotName: 'phase', width: 140 },
  { title: '状态', slotName: 'enabled', width: 80 },
]

const bindingColumns = [
  { title: '主机名', slotName: 'hostname', ellipsis: true },
  { title: '期望值', dataIndex: 'expected_value', ellipsis: true, width: 160 },
  { title: '网关', dataIndex: 'gateway_facility_ref', ellipsis: true, width: 160 },
  { title: '空间', dataIndex: 'namespace', width: 120 },
  { title: '备注', dataIndex: 'note', ellipsis: true, width: 140 },
  { title: '操作', slotName: 'actions', width: 100, align: 'center' },
]

const loadDetail = async () => {
  loading.value = true
  try {
    detail.value = await API.cmdb.DomainZoneDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const loadRecords = async () => {
  if (!detail.value?.id) return
  recordsLoading.value = true
  try {
    const params = {
      zone_id: detail.value.id,
      page_size: recordPageSize,
      page_number: recordPage.value,
    }
    if (recordKeywords.value) params.keywords = recordKeywords.value
    if (filterRecordType.value) params.type = filterRecordType.value
    if (filterRecordPhase.value) params.phase = filterRecordPhase.value
    const resp = await API.cmdb.DomainRecordList(params)
    records.value = resp?.items || []
    recordTotal.value = resp?.total || 0
    recordsLoaded.value = true
  } catch {
    records.value = []
    recordTotal.value = 0
  } finally {
    recordsLoading.value = false
  }
}

const searchRecords = () => {
  recordPage.value = 1
  loadRecords()
}

const onRecordPageChange = (page) => {
  recordPage.value = page
  loadRecords()
}

const loadBindings = async () => {
  if (!detail.value?.id) return
  bindingsLoading.value = true
  try {
    const resp = await API.cmdb.DomainBindingList({
      zone_id: detail.value.id,
      page_size: 200,
      page_number: 1,
    })
    bindings.value = resp?.items || []
    bindingTotal.value = resp?.total || bindings.value.length
    bindingsLoaded.value = true
  } catch {
    bindings.value = []
    bindingTotal.value = 0
  } finally {
    bindingsLoading.value = false
  }
}

const openSync = () => {
  syncModalVisible.value = true
}

const goScheduleList = () => {
  router.push({ name: 'CronScheduleList' })
}

const goCreateSchedule = () => {
  router.push({ name: 'CronScheduleCreate' })
}

const onSyncSuccess = async (resp) => {
  await loadDetail()
  if (activeTab.value === 'records') await loadRecords()
  if (resp?.task_id) {
    Message.info(`Task: ${resp.task_id}`)
  }
}

const openBindModal = () => {
  bindForm.hostname = ''
  bindForm.gateway_facility_ref = ''
  bindForm.expected_value = ''
  bindForm.note = ''
  bindModalVisible.value = true
}

const submitBind = async () => {
  if (bindBlockReason.value) {
    Message.warning(bindBlockReason.value)
    return false
  }
  bindSubmitting.value = true
  try {
    await API.cmdb.BindHostname({
      hostname: bindForm.hostname.trim(),
      gateway_facility_ref: bindForm.gateway_facility_ref?.trim() || '',
      expected_value: bindForm.expected_value?.trim() || '',
      note: bindForm.note?.trim() || '',
    })
    Message.success('已绑定')
    bindModalVisible.value = false
    await loadBindings()
  } catch (e) {
    Message.error(e?.message || '绑定失败')
    return false
  } finally {
    bindSubmitting.value = false
  }
}

const confirmUnbind = (record) => {
  Modal.warning({
    title: '解除 Host 绑定',
    content: `确认解除「${record.hostname}」的绑定意图？不影响云侧记录。`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.cmdb.UnbindHostname(record.id)
        Message.success('已解除')
        await loadBindings()
      } catch (e) {
        Message.error(e?.message || '解除失败')
      }
    },
  })
}

watch(activeTab, (tab) => {
  if (tab === 'records' && !recordsLoaded.value) loadRecords()
  if (tab === 'bindings' && !bindingsLoaded.value) loadBindings()
})

onMounted(async () => {
  await ensureDomainCatalog()
  recordTypeOptions.value = domainRecordTypeOptions()
  recordPhaseOptions.value = domainRecordPhaseOptions()
  await loadDetail()
  await loadBindings()
  if (activeTab.value === 'records') await loadRecords()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.tab-toolbar {
  margin-bottom: 12px;
}

.submit-block-hint {
  margin: 8px 0 0;
  color: rgb(var(--orange-6));
  font-size: 13px;
}

.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.domain-sync-hub {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px 24px;
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.domain-sync-hub-main {
  flex: 1 1 280px;
  min-width: 0;
}

.domain-sync-hub-desc {
  margin: 0 0 12px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}

.domain-sync-hub-desc code {
  font-size: 12px;
}

.domain-sync-hub-facts {
  margin: 0;
  display: grid;
  gap: 8px;
}

.domain-sync-hub-fact {
  display: grid;
  grid-template-columns: 72px 1fr;
  gap: 8px;
  align-items: baseline;
}

.domain-sync-hub-fact dt {
  margin: 0;
  color: var(--color-text-3);
  font-size: 12px;
}

.domain-sync-hub-fact dd {
  margin: 0;
  font-size: 13px;
  word-break: break-all;
}

.domain-sync-hub-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
</style>
