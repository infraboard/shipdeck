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
              <a-tag :color="jobStatusColor(detail.status)" size="medium">
                {{ jobStatusLabel(detail.status) }}
              </a-tag>
              <a-tag :color="jobCategoryTagColor(detail.category)" size="medium">
                {{ jobCategoryLabel(detail.category) }}
              </a-tag>
              <a-tag
                v-if="detail.subcategory"
                color="gray"
                size="medium"
              >
                {{ jobSubcategoryLabel(detail.category, detail.subcategory) }}
              </a-tag>
              <a-tag :color="jobPurposeTagColor(detail.purpose)" size="medium">
                {{ jobPurposeLabel(detail.purpose) }}
              </a-tag>
              <a-tag color="arcoblue" size="medium">
                {{ runnerTypeLabel(detail.runner_type) }}
              </a-tag>
              <a-tag :color="jobPublicTagColor(detail.is_public)" size="medium">
                {{ jobPublicLabel(detail.is_public) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || '暂无描述' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <FavoriteButton
              resource-kind="job"
              :resource-id="String(detail.id || route.params.id)"
              :title="detail.display_name || detail.name"
              route-name="JobDetail"
              :route-params="{ id: String(detail.id || route.params.id) }"
            />
            <a-button @click="handleExport">
              <template #icon><icon-export /></template>
              导出 JSON
            </a-button>
            <PermAction code="flow.job:manage">
              <template #default="{ disabled }">
                <a-button type="outline" :disabled="disabled" @click="goDebug">
                  <template #icon><icon-bug /></template>
                  调试运行
                </a-button>
              </template>
            </PermAction>
            <template v-if="isOwned">
              <PermAction v-if="canPublish" code="flow.job:manage">
                <template #default="{ disabled }">
                  <a-button
                    type="primary"
                    :disabled="disabled"
                    :loading="statusSubmitting"
                    @click="openStatusModal('published')"
                  >
                    发布
                  </a-button>
                </template>
              </PermAction>
              <PermAction v-if="canUnpublish" code="flow.job:manage">
                <template #default="{ disabled }">
                  <a-button :disabled="disabled" :loading="statusSubmitting" @click="confirmUnpublish">
                    撤回草案
                  </a-button>
                </template>
              </PermAction>
              <PermAction v-if="canDeprecate" code="flow.job:manage">
                <template #default="{ disabled }">
                  <a-button
                    status="warning"
                    :disabled="disabled"
                    :loading="statusSubmitting"
                    @click="openStatusModal('deprecated')"
                  >
                    废弃
                  </a-button>
                </template>
              </PermAction>
              <PermAction v-if="canRestore" code="flow.job:manage">
                <template #default="{ disabled }">
                  <a-button
                    type="primary"
                    :disabled="disabled"
                    :loading="statusSubmitting"
                    @click="openStatusModal('published')"
                  >
                    恢复发布
                  </a-button>
                </template>
              </PermAction>
              <PermAction v-if="canEdit" code="flow.job:manage">
                <template #default="{ disabled }">
                  <a-button type="primary" :disabled="disabled" @click="goEdit">
                    <template #icon><icon-edit /></template>
                    编辑
                  </a-button>
                </template>
              </PermAction>
              <PermAction v-if="canRemove" code="flow.job:manage">
                <template #default="{ disabled }">
                  <a-button status="danger" :disabled="disabled" @click="confirmDelete">
                    <template #icon><icon-delete /></template>
                    删除
                  </a-button>
                </template>
              </PermAction>
            </template>
          </div>
        </section>

        <a-modal
          v-model:visible="statusModalVisible"
          :title="statusModalTitle"
          :ok-loading="statusSubmitting"
          unmount-on-close
          @ok="submitStatusChange"
          @cancel="statusModalVisible = false"
        >
          <a-form :model="statusForm" layout="vertical">
            <a-form-item v-if="statusForm.status === 'published'" label="版本号" required>
              <a-input v-model="statusForm.version" placeholder="如 v1.0.0" allow-clear />
            </a-form-item>
            <a-form-item label="变更说明">
              <a-textarea
                v-model="statusForm.change_describe"
                placeholder="可选，说明本次发布或废弃原因"
                :auto-size="{ minRows: 2, maxRows: 5 }"
                allow-clear
              />
            </a-form-item>
          </a-form>
        </a-modal>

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
                          <div class="detail-field-label">展示名称</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.display_name }">
                            {{ detail.display_name || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">公开状态</div>
                          <div class="detail-field-value">
                            <a-tag size="small" :color="jobPublicTagColor(detail.is_public)">
                              {{ jobPublicLabel(detail.is_public) }}
                            </a-tag>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">能力分类</div>
                          <div class="detail-field-value">
                            <a-tag size="small" :color="jobCategoryTagColor(detail.category)">
                              {{ jobCategoryLabel(detail.category) }}
                            </a-tag>
                            <span v-if="detail.subcategory" class="muted-inline">
                              / {{ jobSubcategoryLabel(detail.category, detail.subcategory) }}
                            </span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">适用场景</div>
                          <div class="detail-field-value">
                            <a-tag size="small" :color="jobPurposeTagColor(detail.purpose)">
                              {{ jobPurposeLabel(detail.purpose) }}
                            </a-tag>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">执行器</div>
                          <div class="detail-field-value">
                            {{ runnerTypeLabel(detail.runner_type) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="jobStatusBadge(detail.status)"
                              :text="jobStatusLabel(detail.status)"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">版本</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.version }">
                            {{ detail.version || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.create_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近变更人</div>
                          <div class="detail-field-value">{{ detail.change_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近变更时间</div>
                          <div class="detail-field-value">{{ formatUnix(detail.change_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">变更说明</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.change_describe }">
                            {{ detail.change_describe || '-' }}
                          </div>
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
                            <a-space v-if="labelEntries.length" wrap>
                              <a-tag
                                v-for="[key, value] in labelEntries"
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
                        <div class="detail-field is-full">
                          <div class="detail-field-label">文档地址</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.document_url }">
                            <a
                              v-if="detail.document_url"
                              :href="detail.document_url"
                              target="_blank"
                              rel="noopener noreferrer"
                            >
                              {{ detail.document_url }}
                            </a>
                            <span v-else>-</span>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">说明文档</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div
                            class="detail-field-value readme"
                            :class="{ 'is-muted': !detail.readme }"
                          >
                            {{ detail.readme || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="definition">
                <template #title>
                  插件定义
                  <span v-if="runnerSpecCount" class="tab-count">{{ runnerSpecCount }}</span>
                </template>
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="插件定义"
                    subtitle="执行器运行时参数（原执行器参数），含默认值与高级隐藏项"
                  >
                    <template #metrics>
                      <DetailTabMetricChip
                        label="参数项"
                        :value="String(runnerSpecCount)"
                        highlight
                      />
                      <DetailTabMetricChip
                        label="可见"
                        :value="String(visibleRunnerSpecs.length)"
                      />
                      <DetailTabMetricChip
                        label="高级隐藏"
                        :value="String(hiddenRunnerSpecs.length)"
                      />
                      <DetailTabStatusPanel label="执行器">
                        {{ runnerTypeLabel(detail.runner_type) }}
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">参数列表</h3>
                      <div v-if="visibleRunnerSpecs.length" class="param-stack">
                        <div
                          v-for="item in visibleRunnerSpecs"
                          :key="item.name"
                          class="param-item"
                        >
                          <div class="param-item-head">
                            <code class="param-name">{{ item.name }}</code>
                            <div class="param-tags">
                              <a-tag v-if="item.required" size="small" color="red">必填</a-tag>
                            </div>
                          </div>
                          <div class="param-item-desc" v-if="item.name_desc || item.value_desc">
                            {{ item.name_desc || item.value_desc }}
                          </div>
                          <div class="param-item-value" :class="{ 'is-muted': !item.value }">
                            {{ item.value || '（空）' }}
                          </div>
                        </div>
                      </div>
                      <div v-else class="empty-hint is-muted">暂无插件定义参数</div>

                      <template v-if="hiddenRunnerSpecs.length">
                        <button
                          type="button"
                          class="advanced-toggle"
                          @click="showAdvancedRunner = !showAdvancedRunner"
                        >
                          {{ showAdvancedRunner ? '收起高级参数' : `显示高级参数（${hiddenRunnerSpecs.length}）` }}
                        </button>
                        <div v-if="showAdvancedRunner" class="param-stack is-advanced">
                          <div
                            v-for="item in hiddenRunnerSpecs"
                            :key="item.name"
                            class="param-item"
                          >
                            <div class="param-item-head">
                              <code class="param-name">{{ item.name }}</code>
                              <div class="param-tags">
                                <a-tag size="small" color="orangered">高级</a-tag>
                                <a-tag v-if="item.required" size="small" color="red">必填</a-tag>
                              </div>
                            </div>
                            <div class="param-item-desc" v-if="item.name_desc || item.value_desc">
                              {{ item.name_desc || item.value_desc }}
                            </div>
                            <div class="param-item-value" :class="{ 'is-muted': !item.value }">
                              {{ item.value || '（空）' }}
                            </div>
                          </div>
                        </div>
                      </template>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="inputs">
                <template #title>
                  输入参数
                  <span v-if="inputParamCount" class="tab-count">{{ inputParamCount }}</span>
                </template>
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="输入参数"
                    subtitle="流水线 / 调试运行时可填写或覆盖的入参定义"
                  >
                    <template #metrics>
                      <DetailTabMetricChip
                        label="入参"
                        :value="String(inputParamCount)"
                        highlight
                      />
                      <DetailTabMetricChip
                        label="必填"
                        :value="String(requiredInputCount)"
                      />
                      <DetailTabMetricChip
                        label="隐藏"
                        :value="String(hiddenInputCount)"
                      />
                      <DetailTabStatusPanel label="类型摘要">
                        {{ inputTypeSummary }}
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">入参列表</h3>
                      <div v-if="inputParamCount" class="param-stack">
                        <div
                          v-for="item in detail.input_params"
                          :key="item.name"
                          class="param-item"
                        >
                          <div class="param-item-head">
                            <code class="param-name">{{ item.name }}</code>
                            <div class="param-tags">
                              <a-tag size="small">{{ item.value_type || 'text' }}</a-tag>
                              <a-tag v-if="item.required" size="small" color="red">必填</a-tag>
                              <a-tag v-if="item.is_hidden" size="small" color="orangered">隐藏</a-tag>
                            </div>
                          </div>
                          <div class="param-item-desc" v-if="item.name_desc">
                            {{ item.name_desc }}
                          </div>
                          <div class="param-item-meta">
                            <span class="meta-label">默认值</span>
                            <span class="param-item-value" :class="{ 'is-muted': !item.value }">
                              {{ item.value || '（空）' }}
                            </span>
                          </div>
                        </div>
                      </div>
                      <div v-else class="empty-hint is-muted">暂无入参</div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="outputs">
                <template #title>
                  输出参数
                  <span v-if="outputParamCount" class="tab-count">{{ outputParamCount }}</span>
                </template>
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="输出描述"
                    subtitle="插件运行成功后可产出的结果字段，供下游步骤引用"
                  >
                    <template #metrics>
                      <DetailTabMetricChip
                        label="输出项"
                        :value="String(outputParamCount)"
                        highlight
                      />
                      <DetailTabMetricChip
                        label="有样例"
                        :value="String(outputWithExampleCount)"
                      />
                      <DetailTabMetricChip label="执行器" :value="runnerTypeLabel(detail.runner_type)" />
                      <DetailTabStatusPanel label="类型摘要">
                        {{ outputTypeSummary }}
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">输出列表</h3>
                      <div v-if="outputParamCount" class="param-stack">
                        <div
                          v-for="item in detail.output_result"
                          :key="item.name"
                          class="param-item"
                        >
                          <div class="param-item-head">
                            <code class="param-name">{{ item.name }}</code>
                            <div class="param-tags">
                              <a-tag size="small">{{ item.value_type || 'text' }}</a-tag>
                            </div>
                          </div>
                          <div class="param-item-desc" v-if="item.name_desc">
                            {{ item.name_desc }}
                          </div>
                          <div class="param-item-meta">
                            <span class="meta-label">值样例</span>
                            <span class="param-item-value" :class="{ 'is-muted': !item.value_example }">
                              {{ item.value_example || '（空）' }}
                            </span>
                          </div>
                        </div>
                      </div>
                      <div v-else class="empty-hint is-muted">暂无输出描述</div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :job-id="String(route.params.id || '')"
                    resource-kind="job"
                    :show-toolbar="true"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>

      <a-empty v-else-if="!loading" description="插件不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconBug, IconDelete, IconEdit, IconExport, IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import FavoriteButton from '@/components/FavoriteButton.vue'
import PermAction from '@/components/PermAction.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import {
  JOB_STATUS_DEPRECATED,
  JOB_STATUS_DRAFT,
  JOB_STATUS_PUBLISHED,
  canDeleteJob,
  canEditJobDefinition,
  ensureJobEnumCatalog,
  jobCategoryLabel,
  jobCategoryTagColor,
  jobNextStatuses,
  jobPublicLabel,
  jobPublicTagColor,
  jobPurposeLabel,
  jobPurposeTagColor,
  jobStatusBadge,
  jobStatusColor,
  jobStatusLabel,
  jobSubcategoryLabel,
  normalizeJobStatus,
} from '@/utils/job'
import { toJobExportPayload, downloadJobJson } from '@/utils/jobImportExport'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'JobList' })
const { activeTab } = useTabAnchor(['basic', 'definition', 'inputs', 'outputs', 'events'])
const loading = ref(false)
const detail = ref(null)
const showAdvancedRunner = ref(true)
const statusSubmitting = ref(false)
const statusModalVisible = ref(false)
const statusForm = ref({
  status: JOB_STATUS_PUBLISHED,
  version: '',
  change_describe: '',
})

const currentNamespace = computed(() => token.value?.namespace_name || 'default')
const isOwned = computed(() => {
  if (!detail.value) return false
  const owner = String(detail.value.namespace || 'default').trim() || 'default'
  return owner === currentNamespace.value
})
const nextStatuses = computed(() => jobNextStatuses(detail.value?.status))
const canEdit = computed(() => isOwned.value && canEditJobDefinition(detail.value?.status))
const canRemove = computed(() => isOwned.value)
const canPublish = computed(
  () =>
    isOwned.value &&
    normalizeJobStatus(detail.value?.status) === JOB_STATUS_DRAFT &&
    nextStatuses.value.includes(JOB_STATUS_PUBLISHED),
)
const canUnpublish = computed(
  () =>
    isOwned.value &&
    normalizeJobStatus(detail.value?.status) === JOB_STATUS_PUBLISHED &&
    nextStatuses.value.includes(JOB_STATUS_DRAFT),
)
const canDeprecate = computed(
  () =>
    isOwned.value &&
    normalizeJobStatus(detail.value?.status) === JOB_STATUS_PUBLISHED &&
    nextStatuses.value.includes(JOB_STATUS_DEPRECATED),
)
const canRestore = computed(
  () =>
    isOwned.value &&
    normalizeJobStatus(detail.value?.status) === JOB_STATUS_DEPRECATED &&
    nextStatuses.value.includes(JOB_STATUS_PUBLISHED),
)
const statusModalTitle = computed(() => {
  if (statusForm.value.status === JOB_STATUS_DEPRECATED) return '废弃插件'
  if (normalizeJobStatus(detail.value?.status) === JOB_STATUS_DEPRECATED) return '恢复发布'
  return '发布插件'
})

const visibleRunnerSpecs = computed(() =>
  (detail.value?.runner_spec || []).filter((item) => !item.is_hidden),
)
const hiddenRunnerSpecs = computed(() =>
  (detail.value?.runner_spec || []).filter((item) => item.is_hidden),
)
const runnerSpecCount = computed(
  () => (detail.value?.runner_spec || []).length,
)
const inputParamCount = computed(
  () => (detail.value?.input_params || []).length,
)
const requiredInputCount = computed(
  () => (detail.value?.input_params || []).filter((item) => item?.required).length,
)
const hiddenInputCount = computed(
  () => (detail.value?.input_params || []).filter((item) => item?.is_hidden).length,
)
const outputParamCount = computed(
  () => (detail.value?.output_result || []).length,
)
const outputWithExampleCount = computed(
  () =>
    (detail.value?.output_result || []).filter((item) =>
      String(item?.value_example || '').trim(),
    ).length,
)

const summarizeTypes = (items, typeKey = 'value_type') => {
  const counts = new Map()
  ;(items || []).forEach((item) => {
    const t = String(item?.[typeKey] || 'text').trim() || 'text'
    counts.set(t, (counts.get(t) || 0) + 1)
  })
  if (!counts.size) return '无'
  return [...counts.entries()]
    .map(([t, n]) => `${t}×${n}`)
    .join(' · ')
}

const inputTypeSummary = computed(() =>
  summarizeTypes(detail.value?.input_params),
)
const outputTypeSummary = computed(() =>
  summarizeTypes(detail.value?.output_result),
)

const labelEntries = computed(() => {
  const labels = detail.value?.labels
  if (!labels || typeof labels !== 'object') return []
  return Object.entries(labels).filter(([key]) => String(key || '').trim())
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const formatUnix = (sec) => {
  if (!sec) return '-'
  return new Date(Number(sec) * 1000).toLocaleString('zh-CN')
}

const runnerTypeLabel = (type) => {
  if (type === 'k8s_runner') return 'Kubernetes'
  if (type === 'docker_runner') return 'Docker'
  return type || '-'
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.flow.JobDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const openStatusModal = (status) => {
  statusForm.value = {
    status,
    version: detail.value?.version || 'v1.0.0',
    change_describe: '',
  }
  statusModalVisible.value = true
}

const submitStatusChange = async () => {
  if (!detail.value) return false
  if (statusForm.value.status === JOB_STATUS_PUBLISHED && !String(statusForm.value.version || '').trim()) {
    Message.error('请填写版本号')
    return false
  }
  try {
    statusSubmitting.value = true
    detail.value = await API.flow.ChangeJobStatus(detail.value.id, {
      id: detail.value.id,
      status: statusForm.value.status,
      version: String(statusForm.value.version || '').trim(),
      change_describe: String(statusForm.value.change_describe || '').trim(),
    })
    Message.success('状态已更新')
    statusModalVisible.value = false
  } finally {
    statusSubmitting.value = false
  }
}

const confirmUnpublish = () => {
  if (!detail.value) return
  Modal.warning({
    title: '撤回为草案',
    content: '撤回后可继续编辑定义；流水线将无法再引用该插件，确认撤回？',
    hideCancel: false,
    onOk: async () => {
      statusSubmitting.value = true
      try {
        detail.value = await API.flow.ChangeJobStatus(detail.value.id, {
          id: detail.value.id,
          status: JOB_STATUS_DRAFT,
          change_describe: '撤回为草案以便编辑',
        })
        Message.success('已撤回为草案')
      } finally {
        statusSubmitting.value = false
      }
    },
  })
}

const confirmDelete = () => {
  if (!detail.value) return
  if (!isOwned.value) {
    Message.warning('仅可删除本空间插件')
    return
  }
  const name = detail.value.display_name || detail.value.name
  const needUnpublish = !canDeleteJob(detail.value.status)
  Modal.warning({
    title: '确认删除',
    content: needUnpublish
      ? `插件「${name}」当前为已发布。删除前将先撤回为草案（流水线将无法再引用），且不可恢复。确定继续？`
      : `确定要删除插件「${name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      if (needUnpublish) {
        await API.flow.ChangeJobStatus(detail.value.id, {
          id: detail.value.id,
          status: JOB_STATUS_DRAFT,
          change_describe: '删除前撤回为草案',
        })
      }
      await API.flow.DeleteJob(detail.value.id)
      Message.success('插件已删除')
      router.replace({ name: 'JobList' })
    },
  })
}

const goEdit = () => {
  if (!detail.value) return
  if (!canEditJobDefinition(detail.value.status)) {
    Message.warning('仅草案可编辑，请先撤回为草案')
    return
  }
  router.push({ name: 'JobEdit', params: { id: detail.value.id } })
}

const goDebug = () => {
  if (!detail.value) return
  router.push({ name: 'JobDebug', params: { id: detail.value.id } })
}

const handleExport = () => {
  if (!detail.value) return
  try {
    const payload = toJobExportPayload(detail.value)
    downloadJobJson(payload, `${payload.name || 'job'}.json`)
    Message.success('已导出 JSON')
  } catch (err) {
    Message.error(err?.message || '导出失败')
  }
}

onMounted(async () => {
  await ensureJobEnumCatalog()
  await loadDetail()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.readme {
  white-space: pre-wrap;
  line-height: 1.6;
}

.empty-hint {
  font-size: 13px;
  padding: 4px 0;
}

.param-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.param-stack.is-advanced {
  margin-top: 10px;
}

.param-item {
  padding: 12px 14px;
  border-radius: 8px;
  background: var(--color-fill-1);
}

.param-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.param-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  background: transparent;
  padding: 0;
}

.param-tags {
  display: flex;
  align-items: center;
  gap: 6px;
}

.param-item-desc {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.param-item-value {
  margin-top: 8px;
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.param-item-meta {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-top: 8px;
}

.param-item-meta .param-item-value {
  margin-top: 0;
}

.meta-label {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.advanced-toggle {
  margin-top: 12px;
  padding: 0;
  border: none;
  background: transparent;
  color: rgb(var(--primary-6));
  font-size: 13px;
  cursor: pointer;
}

.advanced-toggle:hover {
  opacity: 0.85;
}

.is-muted {
  color: var(--color-text-3);
}

.muted-inline {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 13px;
}

.tab-count {
  margin-left: 6px;
  padding: 0 6px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-3);
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-2);
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>
