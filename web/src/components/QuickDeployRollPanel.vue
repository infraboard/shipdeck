<template>
  <div class="quick-deploy">
    <div v-if="units.length > 1" class="quick-deploy-field">
      <div class="quick-deploy-label">
        部署单元
        <span class="req">*</span>
      </div>
      <a-select
        :model-value="deployUnitId"
        placeholder="选择部署单元"
        allow-search
        @update:model-value="(v) => emit('update:deployUnitId', v)"
        @change="onUnitChange"
      >
        <a-option v-for="u in units" :key="u.id" :value="u.id" :label="unitOptionLabel(u)" />
      </a-select>
    </div>

    <div v-if="activeUnit" class="quick-deploy-unit">
      <router-link
        class="primary-link quick-deploy-unit-name"
        :to="{ name: 'DeployUnitDetail', params: { id: activeUnit.id } }"
      >
        {{ activeUnit.name }}
      </router-link>
      <div class="quick-deploy-unit-meta">
        {{ deployUnitSlotRoleLabel(activeUnit.slot_role) }}
        <span class="dot">·</span>
        {{ deployUnitReleaseShapeLabel(activeUnit.release_shape) }}
        <span class="dot">·</span>
        {{ activeUnit.platform }}/{{ activeUnit.kind }}
      </div>
    </div>

    <p class="quick-deploy-lead">
      {{ leadText }}
    </p>

    <div v-if="artifactLoadError" class="quick-deploy-notice is-warn">
      <div class="quick-deploy-notice-msg">{{ artifactLoadError }}</div>
      <a-button
        v-if="activeUnit?.environment_id"
        class="quick-deploy-notice-action"
        type="outline"
        size="small"
        @click="goRegisterVersion"
      >
        去登记可用版本
      </a-button>
    </div>

    <div class="quick-deploy-field">
      <div class="quick-deploy-label">
        上线版本
        <span class="req">*</span>
      </div>
      <a-select
        v-model="form.artifact_id"
        placeholder="请选择版本"
        allow-search
        allow-clear
        :loading="artifactsLoading"
        :disabled="!activeUnit"
        @change="onArtifactSelect"
      >
        <a-option
          v-for="a in artifactOptions"
          :key="a.id"
          :value="a.id"
          :label="artifactSelectLabel(a)"
        >
          <div class="version-option-title">
            {{ artifactSelectLabel(a) }}
            <a-tag
              v-if="qualityMap[a.id]"
              size="small"
              :color="qualityEvalColor(qualityMap[a.id].result)"
              style="margin-left: 6px"
            >
              {{ qualityEvalLabel(qualityMap[a.id].result) }}
            </a-tag>
          </div>
          <div class="version-option-meta">
            {{ a.uri || a.repository || shortDigest(a.digest) }}
          </div>
        </a-option>
        <template #empty>暂无可上线版本</template>
      </a-select>
      <div v-if="selectedArtifact" class="quick-deploy-artifact-foot">
        <div class="quick-deploy-extra">
          <span>{{ selectedArtifactMeta }}</span>
          <template v-if="qualityEval">
            <span class="dot">·</span>
            门禁
            <a-tag size="small" :color="qualityEvalColor(qualityEval.result)">
              {{ qualityEvalLabel(qualityEval.result) }}
            </a-tag>
          </template>
        </div>
        <div class="quick-deploy-artifact-links">
          <router-link
            v-if="artifactDetailTo"
            :to="artifactDetailTo"
            target="_blank"
            rel="noopener noreferrer"
            class="artifact-action-link"
          >
            <icon-launch />
            查看制品详情
          </router-link>
          <router-link
            v-if="artifactEvidenceTo && qualityEval && qualityEval.result !== 'pass' && qualityEval.result !== 'off'"
            :to="artifactEvidenceTo"
            target="_blank"
            rel="noopener noreferrer"
            class="artifact-action-link"
          >
            <icon-launch />
            查看质量证据
          </router-link>
        </div>
      </div>
      <div v-else-if="activeUnit" class="quick-deploy-extra">
        当前环境：{{ environmentLabel }}
        <span class="dot">·</span>
        目标架构：{{ activeUnit?.target?.cpu_arch || '未设置' }}
      </div>
    </div>

    <div class="quick-deploy-field quick-deploy-strategy">
      <div class="quick-deploy-label">部署策略</div>
      <a-select v-model="form.strategy" :disabled="!activeUnit">
        <a-option value="rolling" label="滚动" />
        <a-option value="recreate" label="重建" />
        <a-option value="sequential" label="分批" />
      </a-select>
    </div>

    <div
      v-if="qualityGateHint"
      class="quick-deploy-notice"
      :class="`is-${qualityGateHint.type}`"
    >
      <div class="quick-deploy-notice-title">{{ qualityGateHint.title }}</div>
      <div class="quick-deploy-notice-msg">{{ qualityGateHint.message }}</div>
      <router-link
        v-if="form.artifact_id && artifactEvidenceTo"
        :to="artifactEvidenceTo"
        target="_blank"
        rel="noopener noreferrer"
        class="quick-deploy-notice-action artifact-action-link"
      >
        <icon-launch />
        查看证据
      </router-link>
    </div>

    <div
      v-if="deployControlHint"
      class="quick-deploy-notice"
      :class="`is-${deployControlHint.type}`"
    >
      <div class="quick-deploy-notice-title">{{ deployControlHint.title }}</div>
      <div class="quick-deploy-notice-msg">{{ deployControlHint.message }}</div>
    </div>

    <div
      v-if="showBreakglassOption"
      class="quick-deploy-emergency"
      :class="{ 'is-required': needsBreakglass }"
    >
      <div class="quick-deploy-emergency-row">
        <div>
          <div class="quick-deploy-label">
            紧急上线
            <span v-if="needsBreakglass" class="req">*</span>
          </div>
          <div class="quick-deploy-extra">
            当前环境禁止从此页直接上线。开启并填写原因后可继续部署，操作会记入审计记录。
          </div>
        </div>
        <a-switch v-model="form.use_breakglass" />
      </div>
      <a-textarea
        v-if="form.use_breakglass"
        v-model="form.breakglass_reason"
        class="quick-deploy-reason"
        placeholder="请说明紧急上线原因"
        :auto-size="{ minRows: 2, maxRows: 4 }"
        allow-clear
      />
    </div>

    <div v-if="submitBlockReason" class="quick-deploy-submit-hint">
      {{ submitBlockReason }}
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconLaunch } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  artifactSelectLabel,
  loadQualityEvalMap,
  qualityEvalColor,
  qualityEvalLabel,
} from '@/utils/artifact'
import { deployUnitReleaseShapeLabel, deployUnitSlotRoleLabel } from '@/utils/deployUnit'

const props = defineProps({
  deployUnitId: { type: String, default: '' },
  units: { type: Array, default: () => [] },
  environmentName: { type: String, default: '' },
  sessionArtifactTag: { type: String, default: '' },
  leadText: {
    type: String,
    default:
      '在发布会话内快速部署：选好版本后将执行 rollout 并记入本会话子部署记录。',
  },
})

const emit = defineEmits([
  'update:deployUnitId',
  'register-version',
  'submit-ready-change',
])

const artifactsLoading = ref(false)
const artifactOptions = ref([])
const artifactLoadError = ref('')
const qualityEval = ref(null)
const qualityEvalLoading = ref(false)
const qualityMap = ref({})
const deployControlHint = ref(null)
const showBreakglassOption = ref(false)

const form = reactive({
  artifact_id: '',
  artifact_tag: '',
  artifact_ref: '',
  strategy: 'rolling',
  use_breakglass: false,
  breakglass_reason: '',
})

const activeUnit = computed(
  () => props.units.find((u) => u.id === props.deployUnitId) || props.units[0] || null,
)

const environmentLabel = computed(
  () => props.environmentName || activeUnit.value?.env_name || activeUnit.value?.environment_id || '-',
)

const selectedArtifact = computed(
  () => artifactOptions.value.find((x) => x.id === form.artifact_id) || null,
)

const selectedArtifactMeta = computed(() => {
  const a = selectedArtifact.value
  if (!a) return ''
  const parts = [
    a.name || a.repository?.split('/').pop() || '制品',
    a.tag || (a.digest ? shortDigest(a.digest) : ''),
  ].filter(Boolean)
  return parts.join(' · ')
})

const artifactDetailTo = computed(() => {
  const id = form.artifact_id
  if (!id) return null
  return { name: 'AppArtifactDetail', params: { id } }
})

const artifactEvidenceTo = computed(() => {
  const id = form.artifact_id
  if (!id) return null
  return { name: 'AppArtifactDetail', params: { id }, query: { tab: 'evidence' } }
})

const qualityGateHint = computed(() => {
  const e = qualityEval.value
  if (!e || e.result === 'pass' || e.result === 'off') return null
  const reasons = (e.reasons || [])
    .map((r) => `${r.kind}: ${r.message}`)
    .slice(0, 3)
    .join('；')
  if (e.blocked) {
    return {
      type: 'error',
      title: '质量门禁已阻断',
      message: reasons || '当前版本未通过质量阈值，无法发起部署。',
    }
  }
  if (e.result === 'warn') {
    return {
      type: 'warn',
      title: '质量门禁告警',
      message: reasons || '当前版本未完全满足阈值，本环境为 warn 模式，仍可部署。',
    }
  }
  if (e.result === 'fail') {
    return {
      type: 'warn',
      title: '质量门禁未通过',
      message: reasons || '当前版本未通过质量阈值；本环境未阻断提交，仍可部署。',
    }
  }
  return null
})

const canSubmit = computed(() => !submitBlockReason.value)

const needsBreakglass = computed(
  () => showBreakglassOption.value && !form.use_breakglass,
)

const submitBlockReason = computed(() => {
  if (!props.deployUnitId?.trim()) return '请选择部署单元'
  if (!form.artifact_id?.trim()) return '请选择上线版本'
  if (qualityEval.value?.blocked) return '质量门禁已阻断，请更换版本或先处理质量证据'
  if (showBreakglassOption.value && !form.use_breakglass) {
    return '当前环境禁止直发，请开启「紧急上线」后再部署'
  }
  if (form.use_breakglass && !form.breakglass_reason?.trim()) {
    return '请填写紧急上线原因'
  }
  if (deployControlHint.value?.type === 'error') {
    return deployControlHint.value.message || '当前环境策略不允许部署'
  }
  return ''
})

function getSubmitBlockReason() {
  return submitBlockReason.value
}

function panelCanSubmit() {
  return canSubmit.value
}

watch(
  submitBlockReason,
  (reason) => {
    emit('submit-ready-change', { ready: !reason, reason: reason || '' })
  },
  { immediate: true },
)

function shortDigest(d) {
  if (!d) return '-'
  const x = String(d).replace(/^sha256:/, '')
  return x.length > 12 ? `${x.slice(0, 12)}…` : x
}

function unitOptionLabel(u) {
  if (!u) return ''
  return `${u.name} · ${deployUnitSlotRoleLabel(u.slot_role)} · ${deployUnitReleaseShapeLabel(u.release_shape)}`
}

function friendlyControlReason(reason) {
  const raw = String(reason || '').trim()
  if (!raw) return ''
  return raw
    .replace(/Blueprint|blueprint|蓝图/gi, '正式发布流程')
    .replace(/breakglass/gi, '紧急上线')
    .replace(/直发/g, '直接上线')
    .replace(/部署单元页/g, '本页')
}

function resetControlHint() {
  deployControlHint.value = null
  showBreakglassOption.value = false
}

async function loadDeployArtifacts() {
  artifactOptions.value = []
  artifactLoadError.value = ''
  qualityEval.value = null
  const unit = activeUnit.value
  const envId = unit?.environment_id
  const serviceId = unit?.service_id
  if (!envId || !serviceId) {
    artifactLoadError.value = '部署单元信息不完整，无法加载可上线版本。'
    return
  }
  const arch = String(unit?.target?.cpu_arch || '').trim()
  if (unit?.platform === 'vm' && !arch) {
    artifactLoadError.value = '虚拟机部署未设置目标架构，请先完善部署单元。'
    return
  }
  artifactsLoading.value = true
  try {
    const params = {
      environment_id: envId,
      service_id: serviceId,
      status: 'available',
      deployable: true,
      variant: 'release',
      page_size: 50,
      page_number: 1,
    }
    if (arch && arch !== 'multi') params.platform = arch
    const data = await API.flow.ArtifactList(params)
    let items = data?.items || []
    if (arch && arch !== 'multi') {
      const multi = await API.flow.ArtifactList({ ...params, platform: 'multi' })
      const seen = new Set(items.map((x) => x.id))
      for (const m of multi?.items || []) {
        if (!seen.has(m.id)) items.push(m)
      }
    }
    artifactOptions.value = items
    qualityMap.value = await loadQualityEvalMap(
      items.map((x) => x.id),
      envId,
    )
    if (!items.length) {
      artifactLoadError.value = '当前环境还没有可上线的版本。请先到环境里登记可用版本，再回来部署。'
    }
    const preferTag = props.sessionArtifactTag || unit?.workload_spec?.artifact_tag
    const preferId = unit?.workload_spec?.artifact_id
    if (preferId && items.some((x) => x.id === preferId)) {
      onArtifactSelect(preferId)
    } else if (preferTag) {
      const hit = items.find((x) => x.tag === preferTag)
      if (hit) onArtifactSelect(hit.id)
    }
  } catch (e) {
    artifactLoadError.value = e?.message || '加载可上线版本失败，请稍后重试'
    qualityMap.value = {}
  } finally {
    artifactsLoading.value = false
  }
}

async function loadQualityEval(artifactId) {
  qualityEval.value = null
  const id = String(artifactId || '').trim()
  if (!id) return
  qualityEvalLoading.value = true
  try {
    qualityEval.value = await API.flow.ArtifactQualityEval(id, {
      environment_id: activeUnit.value?.environment_id,
    })
  } catch {
    qualityEval.value = null
  } finally {
    qualityEvalLoading.value = false
  }
}

function onArtifactSelect(id) {
  const a = artifactOptions.value.find((x) => x.id === id)
  if (!a) {
    qualityEval.value = null
    form.artifact_id = ''
    form.artifact_tag = ''
    form.artifact_ref = ''
    return
  }
  form.artifact_id = a.id
  form.artifact_tag = a.tag || a.digest || ''
  form.artifact_ref = a.repository || a.uri || ''
  loadQualityEval(a.id)
}

async function evaluateDeployControl(source = 'direct') {
  const unit = activeUnit.value
  if (!unit?.id) return null
  try {
    return await API.mdeploy.EvaluateDeployControl({
      deploy_unit_id: unit.id,
      environment_id: unit.environment_id,
      strategy: form.strategy,
      source,
      breakglass_reason: form.breakglass_reason?.trim() || undefined,
    })
  } catch (e) {
    Message.error(e?.message || '部署管控预检失败')
    return null
  }
}

async function runDeployControlPrecheck() {
  resetControlHint()
  const result = await evaluateDeployControl('direct')
  if (!result) return
  if (result.allowed) {
    deployControlHint.value = null
    return
  }
  if (result.code === 'DIRECT_DEPLOY_DENIED') {
    showBreakglassOption.value = !!result.policy?.breakglass_enabled
    deployControlHint.value = {
      type: 'warning',
      title: '当前环境限制直接上线',
      message:
        friendlyControlReason(result.reason) ||
        '请走正式发布流程。如需紧急处理，可开启下方「紧急上线」。',
    }
    return
  }
  deployControlHint.value = {
    type: 'error',
    title: '暂时无法部署',
    message: friendlyControlReason(result.reason) || '当前环境策略不允许部署，请联系管理员。',
  }
}

async function init() {
  form.artifact_id = ''
  form.artifact_tag = props.sessionArtifactTag || activeUnit.value?.workload_spec?.artifact_tag || ''
  form.artifact_ref = activeUnit.value?.workload_spec?.artifact_ref || ''
  form.strategy = 'rolling'
  form.use_breakglass = false
  form.breakglass_reason = ''
  resetControlHint()
  await loadDeployArtifacts()
  await runDeployControlPrecheck()
}

async function onUnitChange() {
  form.artifact_id = ''
  form.artifact_tag = ''
  form.artifact_ref = ''
  resetControlHint()
  await loadDeployArtifacts()
  await runDeployControlPrecheck()
}

function goRegisterVersion() {
  const envId = activeUnit.value?.environment_id
  if (!envId) {
    Message.warning('当前部署单元未关联环境')
    return
  }
  emit('register-version', {
    envId,
    serviceId: activeUnit.value?.service_id,
  })
}

function getPayload() {
  const source = form.use_breakglass ? 'breakglass' : 'direct'
  return {
    artifact_id: form.artifact_id,
    artifact_tag: form.artifact_tag || undefined,
    artifact_ref: form.artifact_ref || undefined,
    strategy: form.strategy,
    deploy_source: source,
    breakglass_reason: source === 'breakglass' ? form.breakglass_reason?.trim() : undefined,
  }
}

async function validateBeforeSubmit() {
  if (!canSubmit.value) return false
  const source = form.use_breakglass ? 'breakglass' : 'direct'
  const precheck = await evaluateDeployControl(source)
  if (!precheck) return false
  if (!precheck.allowed) {
    if (precheck.code === 'DIRECT_DEPLOY_DENIED') {
      showBreakglassOption.value = !!precheck.policy?.breakglass_enabled
    }
    deployControlHint.value = {
      type: 'error',
      title: '暂时无法部署',
      message: friendlyControlReason(precheck.reason) || '当前环境策略不允许部署',
    }
    Message.error(friendlyControlReason(precheck.reason) || '部署被策略拦截')
    return false
  }
  return true
}

defineExpose({
  init,
  canSubmit,
  getSubmitBlockReason,
  panelCanSubmit,
  getPayload,
  validateBeforeSubmit,
})
</script>

<style scoped>
.quick-deploy-lead {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}

.quick-deploy-unit {
  margin-bottom: 14px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.quick-deploy-unit-name {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  word-break: break-all;
}

.quick-deploy-unit-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.quick-deploy-field {
  margin-bottom: 16px;
}

.quick-deploy-strategy {
  margin-bottom: 12px;
}

.quick-deploy-label {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.quick-deploy-label .req {
  margin-left: 2px;
  color: rgb(var(--danger-6));
}

.quick-deploy-extra {
  margin-top: 8px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}

.quick-deploy-artifact-foot {
  margin-top: 8px;
}

.quick-deploy-artifact-links {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 8px;
}

.artifact-action-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: rgb(var(--link-6));
  font-size: 13px;
  font-weight: 500;
  line-height: 1.4;
  text-decoration: none;
  transition: color 0.15s ease;
}

.artifact-action-link:hover {
  color: rgb(var(--link-5));
  text-decoration: underline;
}

.artifact-action-link :deep(svg) {
  font-size: 14px;
}

.quick-deploy-notice-action.artifact-action-link {
  margin-top: 10px;
}

.quick-deploy-extra .dot,
.quick-deploy-unit-meta .dot {
  margin: 0 6px;
}

.version-option-title {
  font-size: 13px;
  color: var(--color-text-1);
}

.version-option-meta {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  word-break: break-all;
}

.quick-deploy-notice {
  margin-bottom: 16px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.quick-deploy-notice.is-warn,
.quick-deploy-notice.is-warning {
  border-color: rgba(var(--warning-6), 0.35);
  background: rgba(var(--warning-1), 0.65);
}

.quick-deploy-notice.is-error {
  border-color: rgba(var(--danger-6), 0.28);
  background: rgba(var(--danger-1), 0.55);
}

.quick-deploy-notice-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.quick-deploy-notice-msg {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.quick-deploy-notice.is-warn .quick-deploy-notice-msg,
.quick-deploy-notice.is-warning .quick-deploy-notice-msg {
  margin-top: 0;
}

.quick-deploy-notice-action {
  margin-top: 10px;
}

.quick-deploy-emergency {
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.quick-deploy-emergency.is-required {
  border-color: rgba(var(--orange-6), 0.55);
  background: rgba(var(--orange-1), 0.35);
  box-shadow: 0 0 0 1px rgba(var(--orange-6), 0.12);
}

.quick-deploy-emergency-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.quick-deploy-reason {
  margin-top: 10px;
}

.quick-deploy-submit-hint {
  margin-top: 12px;
  padding: 8px 10px;
  font-size: 13px;
  line-height: 1.5;
  color: rgb(var(--orange-6));
  background: rgba(var(--orange-1), 0.45);
  border: 1px solid rgba(var(--orange-6), 0.28);
}
</style>
