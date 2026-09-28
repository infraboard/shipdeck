<template>
  <div class="space-ai-plan-export">
    <a-drawer
      :visible="planVisible"
      :width="560"
      unmount-on-close
      :footer="false"
      class="apply-plan-drawer"
      @cancel="closePlan"
    >
      <template #title>
        <div class="plan-drawer-title">
          <span>预览安装计划</span>
          <a-tag size="small" color="orangered">不写磁盘</a-tag>
        </div>
      </template>
      <div class="plan-drawer-body">
        <p class="plan-drawer-lead">
          与 MCP <code>get_space_ai_apply_plan</code> 同一接口。控制台预览按 L0 Key 模拟升档提示；确认路径后到 IDE 按 path 写入。
          <template v-if="selectedPinHint">
            <br />
            当前客户端示例：全员 <code>{{ selectedPinHint.all }}</code>；工种
            <code>{{ selectedPinHint.role }}</code>；skill <code>{{ selectedPinHint.skill }}</code>
          </template>
        </p>
        <a-form :model="planForm" layout="vertical" class="plan-form">
          <a-form-item label="客户端" required>
            <a-select v-model="planForm.client" placeholder="选择客户端">
              <a-option
                v-for="opt in clientOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
          </a-form-item>
          <a-form-item label="套装" required>
            <a-select v-model="planForm.bundle" placeholder="选择套装" @change="onPlanBundleChange">
              <a-option
                v-for="opt in bundleOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
          </a-form-item>
          <a-form-item v-if="planNeedsAudience" label="作业角色" required>
            <a-select v-model="planForm.audience" placeholder="dev / test / ops">
              <a-option
                v-for="opt in jobAudienceOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
          </a-form-item>
          <a-form-item v-else-if="planForm.bundle === 'onboarding'" label="作业角色（可选）">
            <a-select
              v-model="planForm.audience"
              allow-clear
              placeholder="不指定则只装全员底线"
            >
              <a-option
                v-for="opt in jobAudienceOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
          </a-form-item>
          <div class="plan-generate-row">
            <p v-if="planBlockReason" class="submit-block-hint">{{ planBlockReason }}</p>
            <a-tooltip :content="planBlockReason || '生成预览'" :disabled="!planBlockReason">
              <span class="plan-generate-wrap">
                <a-button
                  type="primary"
                  long
                  :loading="planLoading"
                  :disabled="!!planBlockReason"
                  @click="generatePlan"
                >
                  生成预览
                </a-button>
              </span>
            </a-tooltip>
          </div>
        </a-form>

        <a-alert v-if="planError" type="error" class="plan-alert">{{ planError }}</a-alert>

        <template v-if="planResult">
          <div class="plan-meta">
            <a-tag size="small">激活 {{ planResult.active_audience || planResult.audience }}</a-tag>
            <a-tag v-if="planResult.revision" size="small">revision {{ planResult.revision }}</a-tag>
            <a-tag size="small">{{ (planResult.files || []).length }} 个文件</a-tag>
          </div>
          <p v-if="planResult.instruction" class="plan-instruction">{{ planResult.instruction }}</p>
          <ul v-if="planResult.warnings?.length" class="plan-warnings">
            <li v-for="(w, i) in planResult.warnings" :key="i">{{ w }}</li>
          </ul>
          <a-table
            :data="planResult.files || []"
            :pagination="false"
            row-key="path"
            :bordered="false"
            size="small"
          >
            <template #columns>
              <a-table-column title="mode" :width="100">
                <template #cell="{ record }">
                  <a-tag size="small" :color="modeColor(record.mode)">{{ modeLabel(record.mode) }}</a-tag>
                </template>
              </a-table-column>
              <a-table-column title="path" :min-width="200" ellipsis>
                <template #cell="{ record }">
                  <code class="plan-path">{{ record.path }}</code>
                </template>
              </a-table-column>
              <a-table-column title="说明" :min-width="120" ellipsis>
                <template #cell="{ record }">
                  {{ record.note || '—' }}
                </template>
              </a-table-column>
            </template>
          </a-table>
        </template>
      </div>
    </a-drawer>

    <a-drawer
      :visible="exportVisible"
      :width="560"
      unmount-on-close
      :footer="false"
      @cancel="closeExport"
    >
      <template #title>
        <div class="plan-drawer-title">
          <span>导出无密钥片段</span>
          <a-tag size="small" color="arcoblue">Team Repo</a-tag>
        </div>
      </template>
      <div class="plan-drawer-body">
        <p class="plan-drawer-lead">
          路径落在 <code>shipdeck/</code> 下，给 Team Repo / 其它 harness 手工落盘；不含 Key，也不覆盖 TeamAI skills。本机 Cursor 钉盘请用「预览安装计划」。
        </p>
        <a-form :model="exportForm" layout="vertical" class="plan-form">
          <a-form-item label="作业角色（可选）">
            <a-select
              v-model="exportForm.audience"
              allow-clear
              placeholder="不指定则导出全部工种"
            >
              <a-option
                v-for="opt in audienceOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
          </a-form-item>
          <a-form-item label="类型（可选）">
            <a-select
              v-model="exportForm.kind"
              allow-clear
              placeholder="不含 knowledge"
            >
              <a-option
                v-for="opt in exportKindOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
          </a-form-item>
          <div class="plan-generate-row">
            <p v-if="exportBlockReason" class="submit-block-hint">{{ exportBlockReason }}</p>
            <a-tooltip :content="exportBlockReason || '生成导出包'" :disabled="!exportBlockReason">
              <span class="plan-generate-wrap">
                <a-button
                  type="primary"
                  long
                  :loading="exportLoading"
                  :disabled="!!exportBlockReason"
                  @click="generateExport"
                >
                  生成导出包
                </a-button>
              </span>
            </a-tooltip>
          </div>
        </a-form>

        <a-alert v-if="exportError" type="error" class="plan-alert">{{ exportError }}</a-alert>

        <template v-if="exportResult">
          <div class="plan-meta">
            <a-tag size="small">{{ exportResult.format || 'team_repo_snippet' }}</a-tag>
            <a-tag v-if="exportResult.revision" size="small">revision {{ exportResult.revision }}</a-tag>
            <a-tag size="small">{{ (exportResult.files || []).length }} 个文件</a-tag>
          </div>
          <p v-if="exportResult.instruction" class="plan-instruction">{{ exportResult.instruction }}</p>
          <ul v-if="exportResult.warnings?.length" class="plan-warnings">
            <li v-for="(w, i) in exportResult.warnings" :key="i">{{ w }}</li>
          </ul>
          <a-space wrap class="export-actions">
            <a-button type="outline" size="small" @click="downloadExportJson">下载 JSON</a-button>
            <a-button type="text" size="small" @click="copyExportJson">复制 JSON</a-button>
          </a-space>
          <a-table
            :data="exportResult.files || []"
            :pagination="false"
            row-key="path"
            :bordered="false"
            size="small"
          >
            <template #columns>
              <a-table-column title="kind" :width="100">
                <template #cell="{ record }">
                  {{ kindLabel(record.kind) }}
                </template>
              </a-table-column>
              <a-table-column title="path" :min-width="200" ellipsis>
                <template #cell="{ record }">
                  <code class="plan-path">{{ record.path }}</code>
                </template>
              </a-table-column>
              <a-table-column title="说明" :min-width="120" ellipsis>
                <template #cell="{ record }">
                  {{ record.note || '—' }}
                </template>
              </a-table-column>
            </template>
          </a-table>
        </template>
      </div>
    </a-drawer>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import {
  ensureAiCatalog,
  AI_AUDIENCE_OPTIONS,
  AI_RESOURCE_KIND_OPTIONS,
  AI_AGENT_CLIENT_OPTIONS,
  AI_RESOURCE_BUNDLE_OPTIONS,
  pinLayoutForClient,
} from '@/utils/aiCatalog'

const props = defineProps({
  namespaceCode: { type: String, default: '' },
})

const MODE_LABELS = {
  upsert: '写入',
  disable: '停用',
  create_only: '仅新建',
}
const MODE_COLORS = {
  upsert: 'arcoblue',
  disable: 'orangered',
  create_only: 'green',
}

const planVisible = ref(false)
const planLoading = ref(false)
const planError = ref('')
const planResult = ref(null)
const planForm = ref({
  client: 'cursor',
  bundle: 'role_dev',
  audience: '',
})

const exportVisible = ref(false)
const exportLoading = ref(false)
const exportError = ref('')
const exportResult = ref(null)
const exportForm = ref({
  audience: '',
  kind: '',
})

const nsCode = computed(() => String(props.namespaceCode || '').trim())
const audienceOptions = computed(() => AI_AUDIENCE_OPTIONS)
const kindOptions = computed(() =>
  (AI_RESOURCE_KIND_OPTIONS || []).filter((o) => o?.value && !o.disabled),
)
const exportKindOptions = computed(() =>
  kindOptions.value.filter((o) => o.value !== 'knowledge'),
)
const clientOptions = computed(() =>
  (AI_AGENT_CLIENT_OPTIONS || []).filter((o) => o?.value && !o.disabled),
)
const bundleOptions = computed(() =>
  (AI_RESOURCE_BUNDLE_OPTIONS || []).filter((o) => o?.value && !o.disabled),
)
const jobAudienceOptions = computed(() =>
  (AI_AUDIENCE_OPTIONS || []).filter((o) => o?.value && o.value !== 'all' && !o.disabled),
)
const selectedPinHint = computed(() => {
  const layout = pinLayoutForClient(planForm.value.client)
  if (!layout) return null
  return {
    all: layout.all_path || '',
    role: String(layout.role_path || '').replaceAll('{audience}', 'dev'),
    skill: String(layout.skill_path || '')
      .replaceAll('{audience}', 'dev')
      .replaceAll('{name}', 'default'),
  }
})

const planNeedsAudience = computed(() => {
  const b = planForm.value.bundle
  return !!b && !b.startsWith('role_') && b !== 'onboarding'
})
const planBlockReason = computed(() => {
  if (!nsCode.value) return '空间未就绪'
  if (!planForm.value.client) return '请选择客户端'
  if (!planForm.value.bundle) return '请选择套装'
  if (planNeedsAudience.value && !planForm.value.audience) return '请选择作业角色'
  return ''
})
const exportBlockReason = computed(() => {
  if (!nsCode.value) return '空间未就绪'
  return ''
})

const kindLabel = (v) => kindOptions.value.find((o) => o.value === v)?.label || v || '—'
const modeLabel = (v) => MODE_LABELS[v] || v || '—'
const modeColor = (v) => MODE_COLORS[v] || undefined

const onPlanBundleChange = () => {
  planResult.value = null
  planError.value = ''
  if (planForm.value.bundle?.startsWith('role_') && planForm.value.bundle !== 'role_custom') {
    planForm.value.audience = ''
  }
}

const openPlan = () => {
  planVisible.value = true
  planError.value = ''
  if (!planForm.value.client && clientOptions.value.length) {
    planForm.value.client = clientOptions.value[0].value
  }
  if (!planForm.value.bundle && bundleOptions.value.length) {
    planForm.value.bundle = bundleOptions.value[0].value
  }
}

const closePlan = () => {
  planVisible.value = false
}

const generatePlan = async () => {
  if (planBlockReason.value) return
  planLoading.value = true
  planError.value = ''
  planResult.value = null
  try {
    const resp = await API.ai.ApplyAIResourcePlan({
      namespace: nsCode.value,
      client: planForm.value.client,
      bundle: planForm.value.bundle,
      audience: planForm.value.audience || undefined,
    })
    planResult.value = resp || null
  } catch (e) {
    planError.value = e?.message || '生成失败'
  } finally {
    planLoading.value = false
  }
}

const openExport = () => {
  exportVisible.value = true
  exportError.value = ''
}

const closeExport = () => {
  exportVisible.value = false
}

const generateExport = async () => {
  if (exportBlockReason.value) return
  exportLoading.value = true
  exportError.value = ''
  exportResult.value = null
  try {
    const resp = await API.ai.ExportAIResources({
      namespace: nsCode.value,
      audience: exportForm.value.audience || undefined,
      kind: exportForm.value.kind || undefined,
    })
    exportResult.value = resp || null
  } catch (e) {
    exportError.value = e?.message || '导出失败'
  } finally {
    exportLoading.value = false
  }
}

const exportJsonText = () => JSON.stringify(exportResult.value || {}, null, 2)

const downloadExportJson = () => {
  if (!exportResult.value) return
  const code = nsCode.value || 'space'
  const blob = new Blob([exportJsonText()], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `shipdeck-ai-export-${code}.json`
  a.click()
  URL.revokeObjectURL(url)
}

const copyExportJson = async () => {
  if (!exportResult.value) return
  try {
    await navigator.clipboard.writeText(exportJsonText())
    Message.success('已复制导出 JSON')
  } catch {
    Message.error('复制失败')
  }
}

watch(nsCode, () => {
  planResult.value = null
  exportResult.value = null
})

onMounted(() => {
  ensureAiCatalog().catch(() => {})
})

defineExpose({ openPlan, openExport })
</script>

<style scoped>
.plan-drawer-title {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.plan-drawer-lead {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}
.plan-drawer-lead code {
  font-size: 12px;
}
.plan-form {
  margin-bottom: 8px;
}
.plan-generate-row {
  margin-bottom: 16px;
}
.submit-block-hint {
  margin: 0 0 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
.plan-generate-wrap {
  display: block;
  width: 100%;
}
.plan-alert {
  margin-bottom: 12px;
}
.plan-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 8px;
}
.plan-instruction {
  margin: 0 0 12px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}
.plan-warnings {
  margin: 0 0 12px;
  padding-left: 18px;
  color: rgb(var(--warning-6));
  font-size: 13px;
}
.plan-path {
  font-size: 12px;
}
.export-actions {
  margin-bottom: 12px;
}
</style>
