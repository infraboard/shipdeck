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
              <h1 class="detail-hero-title">{{ resourceDisplayName(detail) }}</h1>
              <span class="hero-status-with-tip">
                <a-tag :color="resourcePhaseTagColor(detail.phase)" size="medium">
                  {{ resourcePhaseLabel(detail.phase) }}
                </a-tag>
                <a-popover
                  trigger="click"
                  position="bl"
                  :content-style="{ padding: '12px 14px', maxWidth: '440px' }"
                >
                  <span
                    class="status-tip-trigger"
                    role="button"
                    tabindex="0"
                    aria-label="查看运行态说明"
                  >
                    <icon-question-circle class="status-tip-icon" />
                  </span>
                  <template #content>
                    <div class="status-guide-pop">
                      <div class="status-guide-pop-head">
                        <div class="status-guide-pop-title">运行态说明</div>
                        <p v-if="phaseTooltip" class="status-guide-pop-path">{{ phaseTooltip }}</p>
                        <p v-if="detail.message" class="status-guide-pop-path is-last">
                          当前云侧说明：{{ detail.message }}
                        </p>
                      </div>
                      <div class="status-guide-pop-list">
                        <div
                          v-for="opt in phaseOptions"
                          :key="opt.value"
                          class="status-guide-pop-item"
                          :class="{ 'is-current': detail.phase === opt.value }"
                        >
                          <div class="status-guide-pop-label">
                            <a-tag
                              :color="resourcePhaseTagColor(opt.value)"
                              size="small"
                            >
                              {{ opt.label }}
                            </a-tag>
                            <span v-if="opt.hint" class="status-guide-pop-hint">{{ opt.hint }}</span>
                            <a-tag
                              v-if="detail.phase === opt.value"
                              size="small"
                              color="arcoblue"
                              class="status-guide-pop-current"
                            >
                              当前
                            </a-tag>
                          </div>
                          <div class="status-guide-pop-detail">
                            {{ opt.detail || '暂无说明' }}
                          </div>
                        </div>
                      </div>
                    </div>
                  </template>
                </a-popover>
              </span>
              <a-tag v-if="detail.vendor" color="arcoblue" size="medium">
                {{ resourceVendorLabel(detail.vendor) }}
              </a-tag>
              <a-tag v-if="envName" color="cyan" size="medium">
                {{ envName }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ heroDesc }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="cmdb.resource:manage">
              <template #default="{ disabled }">
                <a-button type="outline" :disabled="disabled" @click="openAssign">
                  <template #icon><icon-apps /></template>
                  {{ isResourceAssigned(detail) ? '改分配' : '分配' }}
                </a-button>
              </template>
            </PermAction>
            <PermAction v-if="isResourceAssigned(detail)" code="cmdb.resource:manage">
              <template #default="{ disabled }">
                <a-button type="outline" :disabled="disabled" @click="confirmUnassign">
                  <template #icon><icon-undo /></template>
                  取消分配
                </a-button>
              </template>
            </PermAction>
            <PermAction v-if="canSyncResource(detail)" code="cmdb.resource:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="openSyncModal">
                  <template #icon><icon-sync /></template>
                  同步
                </a-button>
              </template>
            </PermAction>
            <PermAction code="cmdb.resource:manage">
              <template #default="{ disabled }">
                <a-button status="danger" :disabled="disabled" @click="confirmDelete">
                  <template #icon><icon-delete /></template>
                  删除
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
                      <h3 class="detail-block-title">标识</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">资源 ID</div>
                          <div class="detail-field-value">{{ detail.id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">云侧实例 ID</div>
                          <div class="detail-field-value">
                            <code>{{ detail.external_id || '-' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属环境</div>
                          <div class="detail-field-value">
                            <template v-if="detail.environment_id">
                              <router-link
                                v-if="envName"
                                class="env-link"
                                :to="{ name: 'EnvDetail', params: { id: detail.environment_id } }"
                              >
                                {{ envName }}
                              </router-link>
                              <code v-else>{{ detail.environment_id }}</code>
                            </template>
                            <span v-else class="is-muted">未分配</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">来源</div>
                          <div class="detail-field-value">{{ resourceSourceLabel(detail.source) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">同步来源 Job</div>
                          <div class="detail-field-value">
                            <code v-if="lastSyncJob">{{ lastSyncJob }}</code>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">同步 Task</div>
                          <div class="detail-field-value">
                            <template v-if="lastSyncTaskId">
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="gotoSyncTab"
                              >
                                {{ lastSyncTaskId }}
                              </a>
                            </template>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近同步</div>
                          <div class="detail-field-value">
                            {{ formatResourceTime(detail.sync_at) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">同步身份</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.sync_by }">
                            {{ detail.sync_by || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">规格与计费</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">厂商</div>
                          <div class="detail-field-value">{{ resourceVendorLabel(detail.vendor) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">类型</div>
                          <div class="detail-field-value">{{ resourceTypeLabel(detail.type) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">品类</div>
                          <div class="detail-field-value">{{ resourceCategoryLabel(detail.category) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">地域 / 可用区</div>
                          <div class="detail-field-value">
                            <template v-if="detail.region || detail.zone">
                              {{ detail.region || '-' }}
                              <span v-if="detail.zone" class="field-sep">/</span>
                              {{ detail.zone || '' }}
                            </template>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">计费模式</div>
                          <div class="detail-field-value">{{ resourceChargeLabel(detail.charge_type) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">续费标记</div>
                          <div class="detail-field-value">{{ resourceRenewLabel(detail.renew_flag) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">云侧创建</div>
                          <div class="detail-field-value">{{ formatResourceTime(detail.created_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">到期时间</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.expire_at }">
                            {{ formatResourceTime(detail.expire_at) }}
                          </div>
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
                      <h3 class="detail-block-title">运行与分配</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">运行态</div>
                          <div class="detail-field-value">
                            <a-tag :color="resourcePhaseTagColor(detail.phase)" size="small">
                              {{ resourcePhaseLabel(detail.phase) }}
                            </a-tag>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">管控状态</div>
                          <div class="detail-field-value">{{ resourceRestrictLabel(detail.restrict_state) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">分配模式</div>
                          <div class="detail-field-value">{{ resourceAllocLabel(detail.alloc_mode) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">已分配空间</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.namespace }">
                            <code v-if="detail.namespace">{{ detail.namespace }}</code>
                            <template v-else>未分配</template>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">平台入库</div>
                          <div class="detail-field-value">{{ formatResourceTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近更新</div>
                          <div class="detail-field-value">{{ formatResourceTime(detail.update_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">状态说明</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.message }">
                            {{ detail.message || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="network" title="网络地址">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">地址列表</h3>
                      <div v-if="detail.addresses?.length" class="addr-cards">
                        <div
                          v-for="(a, idx) in detail.addresses"
                          :key="`${a.address}-${idx}`"
                          class="addr-card"
                        >
                          <div class="addr-card-ip">
                            <code>{{ a.address }}</code>
                            <a-tag v-if="a.primary" size="small" color="green">主</a-tag>
                          </div>
                          <div class="addr-card-meta">
                            <span>{{ resourceAddressScopeLabel(a.scope) }}</span>
                            <span class="field-sep">·</span>
                            <span>{{ resourceAddressFamilyLabel(a.family) }}</span>
                            <template v-if="a.isp">
                              <span class="field-sep">·</span>
                              <span>{{ a.isp }}</span>
                            </template>
                          </div>
                        </div>
                      </div>
                      <div v-else class="detail-field-value is-muted">暂无地址</div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="attrs" title="动态属性">
                <div class="detail-tab-panel">
                  <a-spin :loading="attrsLoading" class="tab-spin">
                    <div v-if="attrGroups.length" class="detail-blocks">
                      <section
                        v-for="group in attrGroups"
                        :key="group.key"
                        class="detail-block"
                      >
                        <h3 class="detail-block-title">{{ group.title }}</h3>
                        <div class="detail-fields">
                          <div
                            v-for="f in group.fields"
                            :key="f.key"
                            class="detail-field"
                            :class="{ 'is-full': f.full }"
                          >
                            <div class="detail-field-label">{{ f.label }}</div>
                            <div class="detail-field-value" :class="{ 'is-muted': f.muted }">
                              <a-tag v-if="f.tag" :color="f.tag" size="small">{{ f.text }}</a-tag>
                              <template v-else>{{ f.text }}</template>
                            </div>
                          </div>
                        </div>
                      </section>
                    </div>
                    <a-empty
                      v-else-if="!attrsLoading && attrsLoaded"
                      description="暂无动态属性"
                    />
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="sync" title="同步任务">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <div class="sync-task-head">
                        <div>
                          <h3 class="detail-block-title">同步记录</h3>
                          <p class="sync-task-sub">
                            按 Task 标签
                            <code>resource_id</code>
                            查询本实例全部同步任务，共 {{ syncTaskTotal }} 条
                          </p>
                        </div>
                        <div class="sync-task-head-actions">
                          <a-button
                            v-if="canSyncResource(detail)"
                            type="outline"
                            size="small"
                            @click="openSyncModal"
                          >
                            再次同步
                          </a-button>
                          <a-button
                            type="text"
                            :loading="refreshing"
                            @click="refreshPage"
                          >
                            <template #icon><icon-refresh /></template>
                            刷新
                          </a-button>
                        </div>
                      </div>

                      <a-spin :loading="syncTaskLoading" class="tab-spin">
                        <div v-if="!syncTaskLoading && !syncTasks.length" class="detail-field-value is-muted">
                          暂无带
                          <code>resource_id</code>
                          标签的同步 Task。提交「同步」后会出现在此列表。
                        </div>
                        <a-table
                          v-else
                          :columns="syncTaskColumns"
                          :data="syncTasks"
                          :pagination="false"
                          row-key="id"
                          :bordered="false"
                        >
                          <template #job="{ record }">
                            <code>{{ record.ref_job_name || record.label?.job || '-' }}</code>
                          </template>
                          <template #status="{ record }">
                            <a-badge
                              :status="syncTaskBadge(record.status)"
                              :text="record.status || '-'"
                            />
                            <a-tag
                              v-if="record.id === lastSyncTaskId"
                              size="small"
                              color="arcoblue"
                              style="margin-left: 6px"
                            >
                              最近
                            </a-tag>
                          </template>
                          <template #mode="{ record }">
                            <code>{{ record.label?.sync_mode || record.label?.['sync.mode'] || '-' }}</code>
                          </template>
                          <template #time="{ record }">
                            {{ formatResourceTime(record.create_at) }}
                          </template>
                          <template #actions="{ record }">
                            <a-button type="text" size="small" @click="goSyncTask(record.id)">
                              查看
                            </a-button>
                          </template>
                        </a-table>
                      </a-spin>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="labels" title="标签">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">资源标签</h3>
                      <div v-if="labelEntries.length" class="detail-fields">
                        <div
                          v-for="[k, v] in labelEntries"
                          :key="k"
                          class="detail-field"
                        >
                          <div class="detail-field-label">{{ k }}</div>
                          <div class="detail-field-value">{{ v }}</div>
                        </div>
                      </div>
                      <div v-else class="detail-field-value is-muted">暂无标签</div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="资源不存在或无权访问" />
    </a-spin>

    <a-modal
      v-model:visible="assignVisible"
      :title="detail && isResourceAssigned(detail) ? '改分配到空间' : '分配到空间'"
      :ok-loading="assignSubmitting"
      unmount-on-close
      @ok="submitAssign"
      @cancel="closeAssign"
    >
      <p class="assign-hint">
        将资源
        <strong>{{ resourceDisplayName(detail) }}</strong>
        手动分配到目标空间（alloc_mode=manual）。
      </p>
      <a-form :model="assignForm" layout="vertical">
        <a-form-item label="目标空间" required>
          <a-select
            v-model="assignForm.namespace"
            placeholder="选择空间"
            allow-search
            :loading="nsLoading"
          >
            <a-option
              v-for="ns in nsOptions"
              :key="ns.code"
              :value="ns.code"
              :label="ns.name || ns.code"
            >
              {{ ns.name || ns.code }}
              <span v-if="ns.name && ns.name !== ns.code" class="ns-code">（{{ ns.code }}）</span>
            </a-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <ResourceSyncModal
      v-model:visible="syncModalVisible"
      :resource="detail"
      :prefer-env-name="envName"
      @success="onSyncSubmitted"
    />
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconApps,
  IconDelete,
  IconLeft,
  IconQuestionCircle,
  IconRefresh,
  IconSync,
  IconUndo,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ResourceSyncModal from '@/components/ResourceSyncModal.vue'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  canSyncResource,
  ensureResourceCatalog,
  formatResourceTime,
  groupResourceAttrs,
  isResourceAssigned,
  resourceAddressFamilyLabel,
  resourceAddressScopeLabel,
  resourceAllocLabel,
  resourceCategoryLabel,
  resourceChargeLabel,
  resourceDisplayName,
  resourcePhaseLabel,
  resourcePhaseOptions,
  resourcePhaseTagColor,
  resourcePhaseTooltip,
  resourcePrimaryIP,
  resourceRenewLabel,
  resourceRestrictLabel,
  resourceSourceLabel,
  resourceTypeLabel,
  resourceVendorLabel,
} from '@/utils/resource'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ResourceSearch' })
const { activeTab } = useTabAnchor(['basic', 'network', 'attrs', 'sync', 'labels'])

const loading = ref(false)
const syncModalVisible = ref(false)
const detail = ref(null)
const envName = ref('')
const phaseOptions = ref([])
const phaseTooltip = ref('')

const attrs = ref({})
const attrsLoading = ref(false)
const attrsLoaded = ref(false)

const syncTasks = ref([])
const syncTaskTotal = ref(0)
const syncTaskLoading = ref(false)
const refreshing = ref(false)
let syncTaskTimer = null

const syncTaskColumns = [
  { title: 'Job', slotName: 'job', width: 200 },
  { title: '状态', slotName: 'status', width: 160 },
  { title: '模式', slotName: 'mode', width: 120 },
  { title: '创建时间', slotName: 'time', width: 170 },
  { title: '操作', slotName: 'actions', width: 80 },
]

const assignVisible = ref(false)
const assignSubmitting = ref(false)
const assignForm = reactive({ namespace: undefined })
const nsOptions = ref([])
const nsLoading = ref(false)

const labelEntries = computed(() => Object.entries(detail.value?.labels || {}))
const attrGroups = computed(() => groupResourceAttrs(attrs.value || {}))

const lastSyncTaskId = computed(() =>
  String(
    detail.value?.last_sync_task_id ||
      detail.value?.labels?.['sync.task_id'] ||
      '',
  ).trim(),
)
const lastSyncJob = computed(() =>
  String(
    detail.value?.last_sync_job ||
      detail.value?.labels?.['sync.job'] ||
      detail.value?.sync_by ||
      '',
  ).trim(),
)

const heroDesc = computed(() => {
  const d = detail.value
  if (!d) return ''
  const parts = []
  if (d.external_id) parts.push(d.external_id)
  const ip = resourcePrimaryIP(d)
  if (ip) parts.push(ip)
  if (d.region) parts.push(d.region)
  if (d.description) parts.push(d.description)
  return parts.join(' · ') || '云资源详情'
})

const resetAttrsCache = () => {
  attrs.value = {}
  attrsLoaded.value = false
}

const loadEnvName = async (envId) => {
  envName.value = ''
  if (!envId) return
  try {
    const env = await API.cmdb.EnvironmentDetail(envId)
    envName.value = env?.name || env?.code || ''
  } catch {
    envName.value = ''
  }
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.cmdb.ResourceDetail(route.params.id)
    await loadEnvName(detail.value?.environment_id)
  } catch {
    detail.value = null
    envName.value = ''
  } finally {
    loading.value = false
  }
}

const loadAttrs = async (force = false) => {
  const id = route.params.id
  if (!id) return
  if (attrsLoaded.value && !force) return
  if (attrsLoading.value) return
  try {
    attrsLoading.value = true
    const resp = await API.cmdb.ResourceAttrs(id)
    attrs.value = resp?.attrs || {}
    attrsLoaded.value = true
  } catch (e) {
    Message.error(e?.message || '加载动态属性失败')
    attrs.value = {}
    attrsLoaded.value = true
  } finally {
    attrsLoading.value = false
  }
}

const openSyncModal = () => {
  if (!detail.value?.id) return
  syncModalVisible.value = true
}

const gotoSyncTab = () => {
  activeTab.value = 'sync'
}

/** 刷新资源详情 + 同步任务列表（phase / sync_at / Task 进度） */
const refreshPage = async () => {
  if (refreshing.value) return
  try {
    refreshing.value = true
    await loadDetail()
    if (attrsLoaded.value || activeTab.value === 'attrs') {
      await loadAttrs(true)
    }
    await loadSyncTasks()
    Message.success('已刷新')
  } catch (e) {
    Message.error(e?.message || '刷新失败')
  } finally {
    refreshing.value = false
  }
}

const syncTaskBadge = (status) => {
  const s = String(status || '').toLowerCase()
  if (['success', 'succeeded', 'ok'].includes(s)) return 'success'
  if (['failed', 'error', 'canceled', 'cancelled'].includes(s)) return 'danger'
  if (['running', 'pending', 'scheduled', 'queuing'].includes(s)) return 'processing'
  return 'normal'
}

const stopSyncTaskPoll = () => {
  if (syncTaskTimer) {
    clearInterval(syncTaskTimer)
    syncTaskTimer = null
  }
}

const loadSyncTasks = async () => {
  const id = route.params.id
  if (!id) {
    syncTasks.value = []
    syncTaskTotal.value = 0
    stopSyncTaskPoll()
    return
  }
  try {
    syncTaskLoading.value = true
    const resp = await API.cmdb.ResourceSyncTaskList(id, {
      page_number: 1,
      page_size: 50,
    })
    syncTasks.value = resp?.items || []
    syncTaskTotal.value = Number(resp?.total || 0)
  } catch {
    syncTasks.value = []
    syncTaskTotal.value = 0
  } finally {
    syncTaskLoading.value = false
  }
  const running = syncTasks.value.some((t) =>
    ['running', 'pending', 'scheduled', 'queuing'].includes(
      String(t?.status || '').toLowerCase(),
    ),
  )
  if (running && !syncTaskTimer) {
    syncTaskTimer = setInterval(() => {
      loadSyncTasks()
    }, 5000)
  }
  if (!running) stopSyncTaskPoll()
}

const onSyncSubmitted = async () => {
  await loadDetail()
  if (attrsLoaded.value || activeTab.value === 'attrs') {
    await loadAttrs(true)
  } else {
    resetAttrsCache()
  }
  activeTab.value = 'sync'
  await loadSyncTasks()
}

const goSyncTask = (taskId) => {
  if (!taskId) return
  router.push({ name: 'TaskDetail', params: { id: taskId } })
}

const loadNamespaces = async () => {
  try {
    nsLoading.value = true
    const resp = await API.mcenter.MyNamespaceList()
    nsOptions.value = resp?.items || []
  } catch {
    nsOptions.value = []
  } finally {
    nsLoading.value = false
  }
}

const openAssign = async () => {
  assignForm.namespace = detail.value?.namespace || undefined
  assignVisible.value = true
  await loadNamespaces()
}

const closeAssign = () => {
  assignVisible.value = false
  assignForm.namespace = undefined
}

const submitAssign = async () => {
  const ns = String(assignForm.namespace || '').trim()
  if (!ns) {
    Message.warning('请选择目标空间')
    return Promise.reject()
  }
  try {
    assignSubmitting.value = true
    await API.cmdb.AssignResource(detail.value.id, { namespace: ns, usage: 'shared' })
    Message.success('分配成功')
    closeAssign()
    await loadDetail()
  } catch (e) {
    Message.error(e?.message || '分配失败')
    return Promise.reject()
  } finally {
    assignSubmitting.value = false
  }
}

const confirmUnassign = () => {
  Modal.warning({
    title: '取消分配',
    content: `确认取消资源「${resourceDisplayName(detail.value)}」的空间分配（回环境池）？`,
    hideCancel: false,
    onOk: async () => {
      await API.cmdb.UnassignResource(detail.value.id)
      Message.success('已取消分配')
      await loadDetail()
    },
  })
}

const confirmDelete = () => {
  Modal.warning({
    title: '删除资源',
    content: `确认软删资源「${resourceDisplayName(detail.value)}」？`,
    hideCancel: false,
    onOk: async () => {
      await API.cmdb.DeleteResource(detail.value.id)
      Message.success('已删除')
      router.push({ name: 'ResourceSearch' })
    },
  })
}

watch(activeTab, (tab) => {
  if (tab === 'attrs') loadAttrs()
  if (tab === 'sync') loadSyncTasks()
})

watch(
  () => route.params.id,
  async (id) => {
    if (!id) return
    resetAttrsCache()
    stopSyncTaskPoll()
    syncTasks.value = []
    syncTaskTotal.value = 0
    await loadDetail()
    if (activeTab.value === 'attrs') await loadAttrs(true)
    if (activeTab.value === 'sync') await loadSyncTasks()
  },
)

watch(lastSyncTaskId, (id, prev) => {
  if (id && id !== prev && activeTab.value === 'sync') {
    loadSyncTasks()
  }
})

onMounted(async () => {
  await ensureResourceCatalog()
  phaseOptions.value = resourcePhaseOptions()
  phaseTooltip.value = resourcePhaseTooltip()
  await loadDetail()
  if (activeTab.value === 'attrs') await loadAttrs()
  if (activeTab.value === 'sync') await loadSyncTasks()
})

onBeforeUnmount(() => {
  stopSyncTaskPoll()
})
</script>

<style scoped>
.detail-spin,
.tab-spin {
  display: block;
  width: 100%;
  min-height: 200px;
}

.detail-spin {
  min-height: 320px;
}

.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
  font-weight: 500;
  word-break: break-all;
}

.primary-link:hover {
  text-decoration: underline;
}

.sync-task-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.sync-task-head .detail-block-title {
  margin: 0 0 4px;
}

.sync-task-sub {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.sync-task-head-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.sync-task-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}

.hero-status-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.status-tip-trigger {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  line-height: 1;
  outline: none;
}

.status-tip-icon {
  color: var(--color-text-3);
  font-size: 15px;
  transition: color 0.15s ease;
}

.status-tip-trigger:hover .status-tip-icon,
.status-tip-trigger:focus-visible .status-tip-icon {
  color: rgb(var(--primary-6));
}

.env-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}

.env-link:hover {
  text-decoration: underline;
}

.field-sep {
  margin: 0 4px;
  color: var(--color-text-3);
}

.addr-cards {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.addr-card {
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.addr-card-ip {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 4px;
}

.addr-card-ip code {
  font-size: 14px;
}

.addr-card-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

.assign-hint {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
}

.ns-code {
  margin-left: 4px;
  color: var(--color-text-3);
  font-size: 12px;
}
</style>

<!-- popover 内容 teleport 到 body，需非 scoped -->
<style>
.status-guide-pop {
  display: flex;
  flex-direction: column;
  max-height: min(520px, 72vh);
}

.status-guide-pop-head {
  flex-shrink: 0;
  padding-bottom: 8px;
  margin-bottom: 2px;
  border-bottom: 1px solid var(--color-border-2);
}

.status-guide-pop-title {
  margin-bottom: 4px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-guide-pop-path {
  margin: 0 0 6px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.status-guide-pop-path.is-last {
  margin-bottom: 0;
}

.status-guide-pop-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding-right: 4px;
  margin-right: -4px;
}

.status-guide-pop-item {
  padding: 8px 0;
  border-top: 1px solid var(--color-border-2);
}

.status-guide-pop-item:first-child {
  border-top: none;
  padding-top: 8px;
}

.status-guide-pop-item.is-current .status-guide-pop-label {
  color: rgb(var(--primary-6));
}

.status-guide-pop-label {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-guide-pop-hint {
  font-weight: 400;
  font-size: 12px;
  color: var(--color-text-3);
}

.status-guide-pop-current {
  margin: 0;
}

.status-guide-pop-detail {
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
  word-break: break-word;
}

.status-guide-pop-item.is-current .status-guide-pop-detail {
  color: var(--color-text-1);
}
</style>
