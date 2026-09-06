<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            配置封网或变更窗口：控制「何时允许部署」。封网时段一律禁止；若配置了变更窗口，则仅窗口内可发。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mdeploy.deploy:write">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建窗口' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div v-if="!editMode" class="form-card page-panel preset-card">
          <div class="form-section-title">常用场景（点击填充，可再改）</div>
          <p class="preset-lead">
            先选场景自动填好类型、作用域、时间与说明；保存前可按实际大促/变更日微调时间。
          </p>
          <div class="preset-grid">
            <button
              v-for="item in WINDOW_PRESETS"
              :key="item.id"
              type="button"
              class="preset-item"
              :class="{ 'is-active': selectedPreset === item.id }"
              @click="applyPreset(item)"
            >
              <div class="preset-item-head">
                <span class="preset-name">{{ item.title }}</span>
                <a-tag v-if="item.badge" size="small" :color="item.badgeColor || 'arcoblue'">
                  {{ item.badge }}
                </a-tag>
              </div>
              <p class="preset-desc">{{ item.description }}</p>
              <ul class="preset-points">
                <li v-for="(p, idx) in item.points" :key="idx">{{ p }}</li>
              </ul>
            </button>
          </div>
        </div>

        <div class="form-card page-panel">
          <a-form ref="formRef" :model="form" layout="vertical" class="window-form">
            <div class="form-section-title">窗口类型</div>
            <div class="form-grid">
              <a-form-item
                label="类型"
                field="kind"
                class="is-full"
                tooltip="deny=封网：命中时段禁止一切部署；allow=变更窗口：一旦存在 allow 窗，则仅窗内可发"
                :rules="[{ required: true, message: '请选择窗口类型' }]"
              >
                <a-radio-group v-model="form.kind" direction="vertical">
                  <a-radio value="deny">
                    <span class="radio-title">封网</span>
                    <span class="radio-desc">大促 / 故障排查 / 监管窗口：这段时间谁都别发（含 Blueprint）</span>
                  </a-radio>
                  <a-radio value="allow">
                    <span class="radio-title">变更窗口</span>
                    <span class="radio-desc">仅允许在指定时段发布；若未配置任何 allow 窗，则只受封网约束</span>
                  </a-radio>
                </a-radio-group>
              </a-form-item>
            </div>

            <div class="form-section-title">作用域</div>
            <div class="form-grid">
              <a-form-item
                label="作用域类型"
                field="scope_type"
                tooltip="匹配优先级：环境 > 环境类型 > 空间 > 全局"
                :rules="[{ required: true, message: '请选择作用域类型' }]"
              >
                <a-select v-model="form.scope_type" :disabled="editMode" placeholder="选择作用域">
                  <a-option value="environment">环境（单个 Environment）</a-option>
                  <a-option value="env_type">环境类型（如全部 prod）</a-option>
                  <a-option value="namespace">业务空间</a-option>
                  <a-option value="global">全局</a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                v-if="form.scope_type !== 'global'"
                label="作用域取值"
                field="scope_ref"
                :tooltip="scopeRefTooltip"
                :rules="[{ required: true, message: '请选择作用域取值' }]"
              >
                <a-select
                  v-model="form.scope_ref"
                  :placeholder="scopeRefPlaceholder"
                  :disabled="editMode"
                  :loading="scopeOptionsLoading"
                  allow-search
                  allow-clear
                >
                  <a-option
                    v-for="opt in scopeRefOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  >
                    <div class="scope-opt">
                      <span>{{ opt.label }}</span>
                      <span v-if="opt.hint" class="option-muted">{{ opt.hint }}</span>
                    </div>
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="启用" field="enabled" tooltip="关闭后本条不参与求值，相当于提前结束封网/窗口">
                <a-switch v-model="form.enabled" />
              </a-form-item>
              <a-form-item label="时区" field="timezone" tooltip="时间范围按此时区解读">
                <a-input v-model="form.timezone" placeholder="Asia/Shanghai" allow-clear />
              </a-form-item>
            </div>

            <div class="form-section-title">时间与说明</div>
            <div class="form-grid">
              <a-form-item
                label="时间范围"
                field="range"
                class="is-full"
                tooltip="绝对时间段；结束时间须晚于开始时间"
                :rules="[{ required: true, message: '请选择时间范围' }]"
              >
                <a-range-picker
                  v-model="form.range"
                  show-time
                  style="width: 100%"
                  format="YYYY-MM-DD HH:mm:ss"
                />
              </a-form-item>
              <a-form-item
                label="拦截说明"
                field="reason"
                class="is-full"
                tooltip="拦截时展示给用户的原因（必填）"
                :rules="[{ required: true, message: '请填写拦截说明' }]"
              >
                <a-input
                  v-model="form.reason"
                  placeholder="如：双十一封网，紧急请走破窗流程"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="备注" field="remark" class="is-full">
                <a-textarea
                  v-model="form.remark"
                  placeholder="可选：写清责任人、公告链接、解封条件等"
                  :auto-size="{ minRows: 3, maxRows: 6 }"
                  allow-clear
                />
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ENV_TYPE_OPTIONS,
  ensureEnvironmentCatalog,
  envDisplayTitle,
  envTypeLabel,
} from '@/utils/environment'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'DeployControl', query: { tab: 'windows' } })

const formRef = ref(null)
const loading = ref(false)
const submitting = ref(false)
const scopeOptionsLoading = ref(false)
const environments = ref([])
const namespaces = ref([])
const selectedPreset = ref('')
const applyingPreset = ref(false)

const editMode = computed(() => !!route.params.id)
const heroTitle = computed(() => (editMode.value ? '编辑变更窗口' : '新建变更窗口'))

const atLocal = (d) => {
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

const rangeDaysFromNow = (startHour, endDays, endHour) => {
  const start = new Date()
  start.setHours(startHour, 0, 0, 0)
  if (start.getTime() < Date.now()) {
    start.setDate(start.getDate() + 1)
  }
  const end = new Date(start)
  end.setDate(end.getDate() + endDays)
  end.setHours(endHour, 0, 0, 0)
  return [start, end]
}

const WINDOW_PRESETS = [
  {
    id: 'prod_freeze',
    title: '生产计划封网',
    badge: '推荐',
    badgeColor: 'red',
    description: '生产环境在指定时段禁止一切发布，适用于重大活动、监管窗口或集中变更前静默期。',
    points: ['类型：封网', '作用域：环境类型 = prod', '默认从次日 0 点起 3 天', '说明与时间可按实际调整'],
    build: () => ({
      kind: 'deny',
      scope_type: 'env_type',
      scope_ref: 'prod',
      enabled: true,
      timezone: 'Asia/Shanghai',
      range: rangeDaysFromNow(0, 3, 6),
      reason: '生产计划封网，非紧急变更请延后；紧急请走破窗并留痕',
      remark: '预设：生产计划封网 — 请按实际封网起止调整时间',
    }),
  },
  {
    id: 'holiday_freeze',
    title: '长假封网',
    badge: '封网',
    badgeColor: 'orangered',
    description: '春节/国庆等长假期间生产禁发，覆盖值班薄弱时段。',
    points: ['类型：封网', '作用域：环境类型 = prod', '默认 7 天', '可复制给 dr'],
    build: () => ({
      kind: 'deny',
      scope_type: 'env_type',
      scope_ref: 'prod',
      enabled: true,
      timezone: 'Asia/Shanghai',
      range: rangeDaysFromNow(0, 7, 10),
      reason: '长假封网，请节后变更窗口再发布',
      remark: '预设：长假封网 — 按假期日历调整起止时间',
    }),
  },
  {
    id: 'weekday_change',
    title: '工作日变更窗',
    badge: '变更窗',
    badgeColor: 'arcoblue',
    description: '生产仅允许在工作日指定时段发布（示例：次日 14:00–18:00）。',
    points: ['类型：变更窗口', '作用域：环境类型 = prod', '默认半天窗口', '可按制度改时间'],
    build: () => {
      const start = new Date()
      start.setDate(start.getDate() + 1)
      start.setHours(14, 0, 0, 0)
      const end = new Date(start)
      end.setHours(18, 0, 0, 0)
      return {
        kind: 'allow',
        scope_type: 'env_type',
        scope_ref: 'prod',
        enabled: true,
        timezone: 'Asia/Shanghai',
        range: [start, end],
        reason: '当前不在变更窗口内，请于工作日 14:00–18:00 发布',
        remark: '预设：工作日变更窗 — 本期仅示范单日，后续可按周期扩展',
      }
    },
  },
  {
    id: 'incident_freeze',
    title: '故障排查封网',
    badge: '紧急',
    badgeColor: 'red',
    description: '线上故障排查期间临时禁发，避免变更叠加。',
    points: ['类型：封网', '作用域：环境类型 = prod', '默认 6 小时', '解封后关闭启用即可'],
    build: () => {
      const start = new Date()
      const end = new Date(start.getTime() + 6 * 3600 * 1000)
      return {
        kind: 'deny',
        scope_type: 'env_type',
        scope_ref: 'prod',
        enabled: true,
        timezone: 'Asia/Shanghai',
        range: [start, end],
        reason: '故障排查封网，暂停一切生产发布',
        remark: `预设：故障排查封网 — 创建于 ${atLocal(start)}`,
      }
    },
  },
  {
    id: 'dr_freeze',
    title: '灾备同步封网',
    badge: 'DR',
    badgeColor: 'purple',
    description: '生产封网时同步约束灾备，避免 DR 单独变更。',
    points: ['类型：封网', '作用域：环境类型 = dr', '默认 3 天', '与生产封网配套'],
    build: () => ({
      kind: 'deny',
      scope_type: 'env_type',
      scope_ref: 'dr',
      enabled: true,
      timezone: 'Asia/Shanghai',
      range: rangeDaysFromNow(0, 3, 6),
      reason: '灾备封网（与生产同步），请勿单独变更 DR',
      remark: '预设：灾备同步封网',
    }),
  },
  {
    id: 'global_emergency',
    title: '全局紧急封网',
    badge: '全局',
    badgeColor: 'red',
    description: '平台级紧急措施：所有环境在短时间内禁止部署。',
    points: ['类型：封网', '作用域：全局', '默认 4 小时', '慎用，影响面最大'],
    build: () => {
      const start = new Date()
      const end = new Date(start.getTime() + 4 * 3600 * 1000)
      return {
        kind: 'deny',
        scope_type: 'global',
        scope_ref: '',
        enabled: true,
        timezone: 'Asia/Shanghai',
        range: [start, end],
        reason: '平台紧急封网，全环境暂停部署',
        remark: '预设：全局紧急封网 — 影响所有空间与环境',
      }
    },
  },
]

const form = reactive({
  kind: 'deny',
  scope_type: 'env_type',
  scope_ref: 'prod',
  enabled: true,
  timezone: 'Asia/Shanghai',
  range: [],
  reason: '',
  remark: '',
})

const scopeRefPlaceholder = computed(() => {
  if (form.scope_type === 'env_type') return '选择环境类型'
  if (form.scope_type === 'environment') return '选择环境'
  if (form.scope_type === 'namespace') return '选择业务空间'
  return ''
})

const scopeRefTooltip = computed(() => {
  if (form.scope_type === 'env_type') return '如全部 prod / pre'
  if (form.scope_type === 'environment') return '单环境加严；列表为当前可见环境'
  if (form.scope_type === 'namespace') return '业务空间编码'
  return ''
})

const scopeRefOptions = computed(() => {
  let options = []
  if (form.scope_type === 'env_type') {
    options = (ENV_TYPE_OPTIONS || []).map((opt) => ({
      value: opt.value,
      label: opt.label || opt.value,
      hint: opt.value,
    }))
  } else if (form.scope_type === 'environment') {
    options = environments.value.map((env) => ({
      value: env.id,
      label: envDisplayTitle(env),
      hint: `${env.name || '-'} · ${envTypeLabel(env.type)} · ${env.namespace || '-'}`,
    }))
  } else if (form.scope_type === 'namespace') {
    options = namespaces.value.map((ns) => {
      const code = ns.code || ns.name || ''
      return { value: code, label: ns.name || code, hint: code }
    })
  }
  const current = String(form.scope_ref || '').trim()
  if (current && !options.some((o) => o.value === current)) {
    options = [{ value: current, label: current, hint: '当前已保存取值' }, ...options]
  }
  return options
})

const applyPreset = (item, { silent = false } = {}) => {
  if (!item?.build || editMode.value) return
  applyingPreset.value = true
  selectedPreset.value = item.id
  const values = item.build()
  Object.assign(form, values)
  if (
    form.scope_type === 'env_type' &&
    form.scope_ref &&
    ENV_TYPE_OPTIONS.length > 0 &&
    !ENV_TYPE_OPTIONS.some((o) => o.value === form.scope_ref)
  ) {
    form.scope_ref = ''
  }
  applyingPreset.value = false
  if (!silent) Message.success(`已应用「${item.title}」，请确认时间后创建`)
}

const loadScopeOptions = async () => {
  scopeOptionsLoading.value = true
  try {
    await ensureEnvironmentCatalog()
    const [envResp, nsResp] = await Promise.all([
      API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 }),
      API.mcenter.NamespaceList({ page_size: 200, page_number: 1, enabled: true }),
    ])
    environments.value = envResp?.items || []
    namespaces.value = nsResp?.items || []
  } catch (e) {
    Message.error(e?.message || '加载作用域选项失败')
  } finally {
    scopeOptionsLoading.value = false
  }
}

watch(
  () => form.scope_type,
  (type, prev) => {
    if (editMode.value || applyingPreset.value || type === prev) return
    selectedPreset.value = ''
    if (type === 'global') {
      form.scope_ref = ''
      return
    }
    if (type === 'env_type') {
      form.scope_ref = ENV_TYPE_OPTIONS.some((o) => o.value === 'prod') ? 'prod' : ''
      return
    }
    form.scope_ref = ''
  },
)

watch(
  () => [form.kind, form.reason],
  () => {
    if (editMode.value || applyingPreset.value) return
    if (selectedPreset.value) selectedPreset.value = ''
  },
)

const parseTime = (v) => {
  if (!v) return null
  if (v instanceof Date) return v
  if (typeof v?.toDate === 'function') return v.toDate()
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? null : d
}

const toISO = (v) => {
  const d = parseTime(v)
  return d ? d.toISOString() : ''
}

const loadDetail = async () => {
  if (!editMode.value) return
  loading.value = true
  try {
    const ins = await API.mdeploy.DeployWindowDetail(route.params.id)
    Object.assign(form, {
      kind: ins.kind || 'deny',
      scope_type: ins.scope_type || 'env_type',
      scope_ref: ins.scope_ref || '',
      enabled: !!ins.enabled,
      timezone: ins.timezone || 'Asia/Shanghai',
      range: [parseTime(ins.start_at), parseTime(ins.end_at)].filter(Boolean),
      reason: ins.reason || '',
      remark: ins.remark || '',
    })
  } catch (e) {
    Message.error(e?.message || '加载窗口失败')
    goBack()
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (form.scope_type !== 'global' && !String(form.scope_ref || '').trim()) {
    Message.warning('请选择作用域取值')
    return
  }
  if (!form.range?.length || form.range.length < 2) {
    Message.warning('请选择时间范围')
    return
  }
  if (!String(form.reason || '').trim()) {
    Message.warning('请填写拦截说明')
    return
  }
  const errors = await formRef.value?.validate?.()
  if (errors) return

  submitting.value = true
  try {
    const payload = {
      kind: form.kind,
      scope_type: form.scope_type,
      scope_ref: form.scope_type === 'global' ? '' : String(form.scope_ref || '').trim(),
      enabled: form.enabled,
      timezone: form.timezone || 'Asia/Shanghai',
      start_at: toISO(form.range[0]),
      end_at: toISO(form.range[1]),
      reason: String(form.reason || '').trim(),
      remark: form.remark || '',
    }
    if (editMode.value) {
      await API.mdeploy.UpdateDeployWindow(route.params.id, payload)
      Message.success('窗口已保存')
    } else {
      await API.mdeploy.CreateDeployWindow(payload)
      Message.success('窗口已创建')
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await loadScopeOptions()
  await loadDetail()
  if (!editMode.value) {
    const def = WINDOW_PRESETS.find((p) => p.id === 'prod_freeze')
    if (def) applyPreset(def, { silent: true })
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.preset-card {
  margin-bottom: 16px;
}

.preset-lead {
  margin: -4px 0 14px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.preset-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.preset-item {
  display: block;
  width: 100%;
  margin: 0;
  padding: 14px 14px 12px;
  text-align: left;
  cursor: pointer;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.preset-item:hover {
  border-color: rgb(var(--primary-6));
  background: var(--color-fill-2);
}

.preset-item.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
}

.preset-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.preset-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.preset-desc {
  margin: 0 0 8px;
  color: var(--color-text-2);
  font-size: 12px;
  line-height: 1.45;
}

.preset-points {
  margin: 0;
  padding-left: 16px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}

.form-section-title {
  margin: 8px 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-title:first-child {
  margin-top: 0;
}

.form-section-title:not(:first-child) {
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.radio-title {
  font-weight: 500;
}

.radio-desc {
  display: block;
  margin-top: 2px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.4;
}

.window-form :deep(.arco-radio) {
  align-items: flex-start;
  margin-bottom: 10px;
}

.scope-opt {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
}

.option-muted {
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 1100px) {
  .preset-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .preset-grid,
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
