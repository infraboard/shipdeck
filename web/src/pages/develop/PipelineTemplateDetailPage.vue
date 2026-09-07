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
              <a-tag :color="isEnabled ? 'green' : 'gray'" size="medium">
                {{ isEnabled ? '启用' : '停用' }}
              </a-tag>
              <a-tag color="arcoblue" size="medium">{{ taskCount }} 步骤</a-tag>
              <a-tag v-if="catalogLabel !== '-'" color="gray" size="medium">
                {{ catalogLabel }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || '暂无描述' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <FavoriteButton
              resource-kind="pipeline_template"
              :resource-id="String(detail.id || route.params.id)"
              :title="detail.name"
              route-name="PipelineTemplateDetail"
              :route-params="{ id: String(detail.id || route.params.id) }"
            />
            <a-button @click="goRuns">
              <template #icon><icon-history /></template>
              运行记录
            </a-button>
            <a-tooltip v-if="runBlockReason" :content="runBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="outline" disabled>
                  <template #icon><icon-play-arrow /></template>
                  运行
                </a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="flow.pipeline:run">
              <template #default="{ disabled }">
                <a-tooltip v-if="disabled" content="无运行权限">
                  <span class="disabled-btn-wrap">
                    <a-button type="outline" disabled>
                      <template #icon><icon-play-arrow /></template>
                      运行
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else type="outline" @click="goRun">
                  <template #icon><icon-play-arrow /></template>
                  运行
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.pipeline:manage">
              <template #default="{ disabled }">
                <a-tooltip v-if="disabled" content="无编排权限">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" disabled>
                      <template #icon><icon-edit /></template>
                      去编排
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else type="primary" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  去编排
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
                    title="模板概览"
                    subtitle="只读查看元数据与权限策略；修改请进入编排页"
                  >
                    <template #metrics>
                      <DetailTabMetricChip
                        label="步骤数"
                        :value="taskCount"
                        highlight
                      />
                      <DetailTabMetricChip
                        label="运行参数"
                        :value="paramCount"
                      />
                      <DetailTabMetricChip
                        label="状态"
                        :value="isEnabled ? '启用' : '停用'"
                      />
                      <DetailTabMetricChip
                        label="目录"
                        :value="catalogLabel"
                      />
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value"><code>{{ detail.id }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="isEnabled ? 'success' : 'default'"
                              :text="isEnabled ? '启用' : '停用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">目录</div>
                          <div class="detail-field-value">{{ catalogLabel }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.creator || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.update_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.description }"
                          >
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">权限与通知</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">可运行角色</div>
                          <div class="detail-field-value">
                            <template v-if="runRoles.length">
                              <a-space wrap :size="4">
                                <a-tag
                                  v-for="role in runRoles"
                                  :key="`run-${role}`"
                                  size="small"
                                  color="arcoblue"
                                >
                                  {{ role }}
                                </a-tag>
                              </a-space>
                            </template>
                            <span v-else class="is-muted">未限制（空间成员均可运行）</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">人审角色</div>
                          <div class="detail-field-value">
                            <template v-if="auditRoles.length">
                              <a-space wrap :size="4">
                                <a-tag
                                  v-for="role in auditRoles"
                                  :key="`audit-${role}`"
                                  size="small"
                                >
                                  {{ role }}
                                </a-tag>
                              </a-space>
                            </template>
                            <span v-else class="is-muted">未单独配置（回退可运行角色）</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">告警 Webhook</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.notify_webhook_url }"
                          >
                            <code v-if="detail.notify_webhook_url">{{ detail.notify_webhook_url }}</code>
                            <template v-else>未配置（回退平台默认）</template>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">运行策略</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">整单超时</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !timeoutLabel }"
                          >
                            {{ timeoutLabel || '不限制' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">并发组</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.concurrency_group }"
                          >
                            <code v-if="detail.concurrency_group">{{ detail.concurrency_group }}</code>
                            <template v-else>按本模板串行</template>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">共享目录后端</div>
                          <div class="detail-field-value">{{ workspaceBackendLabel }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">SharedDir 回收</div>
                          <div class="detail-field-value">{{ workspaceGcLabel }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">默认亲和</div>
                          <div class="detail-field-value">{{ workspaceAffinityLabel }}</div>
                        </div>
                        <div
                          v-if="detail.workspace_backend === 'object_storage'"
                          class="detail-field is-full"
                        >
                          <div class="detail-field-label">对象存储 URI</div>
                          <div class="detail-field-value">
                            <code>{{ detail.workspace_object_uri || '-' }}</code>
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="dag" title="编排 DAG">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="编排预览"
                    subtitle="只读画布，可平移缩放；编辑步骤请使用右上角「去编排」"
                  >
                    <template #metrics>
                      <DetailTabMetricChip label="步骤" :value="taskCount" highlight />
                      <DetailTabMetricChip label="依赖边" :value="dependEdgeCount" />
                      <DetailTabMetricChip label="Agent 环境" :value="envCount" />
                      <DetailTabMetricChip label="引用插件" :value="pluginCount" />
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <PipelineTemplateDagPreview
                      :tasks="detail.tasks || []"
                      :height="520"
                      interactive
                    />

                    <section class="detail-block">
                      <h3 class="detail-block-title">步骤列表</h3>
                      <a-table
                        v-if="stepRows.length"
                        :columns="stepColumns"
                        :data="stepRows"
                        :pagination="false"
                        row-key="node_name"
                        :scroll="{ x: 'max-content' }"
                      >
                        <template #display="{ record }">
                          <div class="name-cell">
                            <span>{{ record.display_name || record.node_name }}</span>
                            <span class="muted-text">{{ record.node_name }}</span>
                          </div>
                        </template>
                        <template #depends="{ record }">
                          <template v-if="record.depends_tasks?.length">
                            <a-space wrap :size="4">
                              <a-tag
                                v-for="dep in record.depends_tasks"
                                :key="dep"
                                size="small"
                              >
                                {{ dep }}
                              </a-tag>
                            </a-space>
                          </template>
                          <span v-else class="is-muted">无</span>
                        </template>
                        <template #failure="{ record }">
                          {{ failurePolicyLabel(record) }}
                        </template>
                      </a-table>
                      <a-empty v-else description="暂无编排步骤" />
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="params" title="运行参数">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="参数声明"
                    subtitle="运行时由发起人填写；此处只读展示模板声明"
                  >
                    <template #metrics>
                      <DetailTabMetricChip label="参数总数" :value="paramCount" highlight />
                      <DetailTabMetricChip label="必填" :value="requiredParamCount" />
                      <DetailTabMetricChip label="可选" :value="optionalParamCount" />
                      <DetailTabMetricChip
                        label="含密钥"
                        :value="secretParamCount"
                      />
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">参数列表</h3>
                      <a-table
                        v-if="paramRows.length"
                        :columns="paramColumns"
                        :data="paramRows"
                        :pagination="false"
                        row-key="name"
                      >
                        <template #required="{ record }">
                          <a-tag v-if="record.required" size="small" color="orangered">必填</a-tag>
                          <span v-else class="is-muted">可选</span>
                        </template>
                        <template #type="{ record }">
                          <code>{{ record.value_type || 'string' }}</code>
                        </template>
                        <template #default_value="{ record }">
                          <span :class="{ 'is-muted': !record.value && record.value !== 0 && record.value !== false }">
                            {{ formatParamDefault(record) }}
                          </span>
                        </template>
                      </a-table>
                      <a-empty v-else description="该模板未声明运行参数" />
                    </section>
                  </div>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="模板不存在或已删除">
        <a-button type="primary" @click="goBack">返回</a-button>
      </a-empty>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconLeft,
  IconEdit,
  IconPlayArrow,
  IconHistory,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import FavoriteButton from '@/components/FavoriteButton.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { formatDurationSeconds } from '@/utils/pipelineRun'
import { ensurePipelineTaskCatalog } from '@/utils/pipelineTask'
import PipelineTemplateDagPreview from './pipeline/PipelineTemplateDagPreview.vue'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'PipelineManage' })
const { activeTab } = useTabAnchor(['basic', 'dag', 'params'])

const loading = ref(true)
const detail = ref(null)
const workspaceMaps = reactive({
  backend: {},
  gc: {},
  affinity: {},
})

const isEnabled = computed(() => detail.value?.enabled !== false)
const taskCount = computed(() => (detail.value?.tasks || []).length)
const paramCount = computed(() => (detail.value?.params || []).length)
const runRoles = computed(() =>
  (detail.value?.run_roles || []).map((r) => String(r || '').trim()).filter(Boolean),
)
const auditRoles = computed(() =>
  (detail.value?.audit_roles || []).map((r) => String(r || '').trim()).filter(Boolean),
)
const timeoutLabel = computed(() => formatDurationSeconds(detail.value?.timeout_second))
const catalogLabel = computed(() => {
  const c = String(detail.value?.catalog || '').trim()
  if (!c || c === '*') return '-'
  return c
})

const workspaceBackendLabel = computed(() => {
  const raw = String(detail.value?.workspace_backend || 'local').trim() || 'local'
  return workspaceMaps.backend[raw] || (raw === 'object_storage' ? '对象存储' : '本机 SharedDir')
})
const workspaceGcLabel = computed(() => {
  const raw = String(detail.value?.workspace_gc || 'on_success').trim() || 'on_success'
  return (
    workspaceMaps.gc[raw] ||
    ({ on_success: '成功后回收', on_terminal: '终态后回收', retain: '保留不回收' }[raw] || raw)
  )
})
const workspaceAffinityLabel = computed(() => {
  const raw = String(detail.value?.workspace_affinity || 'none').trim() || 'none'
  return (
    workspaceMaps.affinity[raw] ||
    ({ none: '不亲和', pipeline: '流水线粘滞' }[raw] || raw)
  )
})

const stepRows = computed(() =>
  (detail.value?.tasks || []).map((task, index) => ({
    key: String(task?.node_name || task?.name || index),
    node_name: String(task?.node_name || task?.name || '').trim() || `step_${index + 1}`,
    display_name: String(task?.description || task?.ref_job_name || '').trim(),
    ref_job_name: String(task?.ref_job_name || '').trim() || '-',
    env_name: String(task?.agent_lable?.env_name || '').trim() || '-',
    depends_tasks: Array.isArray(task?.depends_tasks) ? task.depends_tasks : [],
    on_failure_policy: task?.on_failure_policy,
    ignore_error: !!task?.ignore_error,
  })),
)

const dependEdgeCount = computed(() =>
  stepRows.value.reduce((sum, row) => sum + (row.depends_tasks?.length || 0), 0),
)
const envCount = computed(() => {
  const set = new Set(
    stepRows.value.map((r) => r.env_name).filter((v) => v && v !== '-'),
  )
  return set.size
})
const pluginCount = computed(() => {
  const set = new Set(
    stepRows.value.map((r) => r.ref_job_name).filter((v) => v && v !== '-'),
  )
  return set.size
})

const paramRows = computed(() =>
  (detail.value?.params || []).map((p, index) => ({
    key: String(p?.name || index),
    name: String(p?.name || '').trim() || `param_${index + 1}`,
    name_desc: String(p?.name_desc || '').trim() || '-',
    value_type: String(p?.value_type || 'string').trim() || 'string',
    required: !!p?.required,
    value: p?.value,
  })),
)
const requiredParamCount = computed(() => paramRows.value.filter((p) => p.required).length)
const optionalParamCount = computed(() => paramRows.value.filter((p) => !p.required).length)
const secretParamCount = computed(() =>
  paramRows.value.filter((p) => p.value_type === 'secret').length,
)

const runBlockReason = computed(() => {
  if (!detail.value) return '模板未加载'
  if (!isEnabled.value) return '模板已停用，请先在编排页启用后再运行'
  if (!taskCount.value) return '模板尚无步骤，请先编排'
  return ''
})

const stepColumns = [
  { title: '步骤', slotName: 'display', minWidth: 160 },
  { title: '引用插件', dataIndex: 'ref_job_name', width: 160, ellipsis: true, tooltip: true },
  { title: 'Agent 环境', dataIndex: 'env_name', width: 140 },
  { title: '依赖', slotName: 'depends', minWidth: 160 },
  { title: '失败策略', slotName: 'failure', width: 100, align: 'center' },
]

const paramColumns = [
  { title: '参数名', dataIndex: 'name', width: 160 },
  { title: '说明', dataIndex: 'name_desc', ellipsis: true, tooltip: true },
  { title: '类型', slotName: 'type', width: 100, align: 'center' },
  { title: '必填', slotName: 'required', width: 88, align: 'center' },
  { title: '默认值', slotName: 'default_value', width: 160, ellipsis: true, tooltip: true },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const failurePolicyLabel = (record) => {
  const policy = String(record?.on_failure_policy || '').trim()
  if (policy === 'continue' || record?.ignore_error) return '继续'
  if (policy === 'block' || !policy) return '阻断'
  return policy
}

const formatParamDefault = (record) => {
  if (record.value_type === 'secret') return record.value ? '******' : '-'
  if (record.value === undefined || record.value === null || record.value === '') return '-'
  return String(record.value)
}

const loadDetail = async () => {
  const id = String(route.params.id || '').trim()
  if (!id) {
    detail.value = null
    loading.value = false
    return
  }
  try {
    loading.value = true
    detail.value = await API.flow.PipelineTemplateDetail(id)
  } catch (err) {
    detail.value = null
    Message.error(err?.message || '加载模板失败')
  } finally {
    loading.value = false
  }
}

const goEdit = () => {
  router.push({
    name: 'PipelineTemplateEdit',
    params: { id: String(detail.value?.id || route.params.id) },
  })
}

const goRun = () => {
  if (runBlockReason.value) {
    Message.warning(runBlockReason.value)
    return
  }
  router.push({
    name: 'PipelineRun',
    params: { templateId: String(detail.value?.id || route.params.id) },
  })
}

const goRuns = () => {
  router.push({
    name: 'PipelineTaskList',
    query: { template_id: String(detail.value?.id || route.params.id) },
  })
}

watch(() => route.params.id, loadDetail)
onMounted(async () => {
  try {
    const cat = await ensurePipelineTaskCatalog()
    workspaceMaps.backend = cat.workspaceBackendMap || {}
    workspaceMaps.gc = cat.workspaceGcMap || {}
    workspaceMaps.affinity = cat.workspaceAffinityMap || {}
  } catch {
    /* keep fallbacks in computed */
  }
  await loadDetail()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  min-height: 320px;
}

.disabled-btn-wrap {
  display: inline-flex;
}

.is-muted {
  color: var(--color-text-3);
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>
