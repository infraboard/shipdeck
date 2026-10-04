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
      {{ effectiveLeadText }}
    </p>

    <div v-if="capacityMode" class="quick-deploy-field quick-deploy-capacity">
      <div class="quick-deploy-label">
        {{ capacityTitle }}
        <span class="req">*</span>
      </div>
      <div class="quick-deploy-capacity-preview">
        <span class="cap-now">{{ currentDesired }}</span>
        <span class="cap-arrow">→</span>
        <span class="cap-target">{{ resolvedTargetReplicas ?? '—' }}</span>
        <span class="cap-meta">期望副本 · Ready {{ currentReady }}</span>
      </div>
      <div v-if="capacityEnvelopeText" class="quick-deploy-capacity-envelope">
        {{ capacityEnvelopeText }}
      </div>
      <a-radio-group v-model="capacity.kind" type="button" size="small" class="quick-deploy-capacity-kinds">
        <a-radio value="delta">{{ capacityMode === 'shrink_primary' ? '本批减少' : '本批增加' }}</a-radio>
        <a-radio value="absolute">设为目标副本</a-radio>
        <a-radio
          v-if="capacityMode === 'shrink_primary' && canShrinkToZero"
          value="zero"
        >
          一次性缩到 0
        </a-radio>
      </a-radio-group>
      <div v-if="capacity.kind === 'delta'" class="quick-deploy-capacity-row">
        <span class="quick-deploy-capacity-label">{{ capacityMode === 'shrink_primary' ? '减少数量' : '增加数量' }}</span>
        <a-input-number
          v-model="capacity.delta"
          :min="1"
          :max="deltaMax"
          :precision="0"
          mode="button"
          style="width: 140px"
        />
        <a-space :size="6">
          <a-button size="mini" :disabled="deltaMax < 1" @click="capacity.delta = 1">1</a-button>
          <a-button v-if="deltaMax >= 2" size="mini" @click="capacity.delta = Math.min(2, deltaMax)">2</a-button>
          <a-button
            v-if="capacityMode === 'shrink_primary' && shrinkDeltaMax > 0"
            size="mini"
            @click="applyShrinkMax"
          >
            {{ canShrinkToZero ? '全部' : `最多 -${shrinkDeltaMax}` }}
          </a-button>
          <a-button
            v-if="capacityMode === 'expand_opposite' && expandHeadroom > 0"
            size="mini"
            @click="capacity.delta = expandHeadroom"
          >
            到上限
          </a-button>
        </a-space>
      </div>
      <div v-else-if="capacity.kind === 'absolute'" class="quick-deploy-capacity-row">
        <span class="quick-deploy-capacity-label">目标副本</span>
        <a-input-number
          v-model="capacity.target"
          :min="absoluteMin"
          :max="absoluteMax"
          :precision="0"
          mode="button"
          style="width: 140px"
        />
      </div>
      <div v-if="capacity.kind === 'zero'" class="quick-deploy-extra" style="margin-top: 8px">
        将把主侧直接缩到 0；对侧容量已覆盖基线 B，确认稳定接流后再执行。
      </div>
      <div v-else-if="capacityHint" class="quick-deploy-extra" style="margin-top: 8px">{{ capacityHint }}</div>
    </div>

    <div v-if="artifactLoadError && !artifactLocked && !isShrinkPrimary" class="quick-deploy-notice is-warn">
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

    <div v-if="!isShrinkPrimary" class="quick-deploy-field">
      <div class="quick-deploy-label">
        上线版本
        <span class="req">*</span>
        <a-tag v-if="artifactLocked" size="small" color="arcoblue" style="margin-left: 8px">本场固定</a-tag>
      </div>

      <template v-if="artifactLocked">
        <div class="quick-deploy-locked" :class="{ 'is-loading': artifactsLoading && !selectedArtifact }">
          <div class="quick-deploy-locked-title">
            {{ selectedArtifact ? artifactSelectLabel(selectedArtifact) : (lockedArtifactFallback || '本场目标制品') }}
          </div>
          <div v-if="selectedArtifactMeta || lockedArtifactMeta" class="quick-deploy-locked-meta">
            {{ selectedArtifactMeta || lockedArtifactMeta }}
          </div>
          <div class="quick-deploy-locked-hint">
            本场制品由发布会话 / 应用发版单决定，部署时不可更换，以免与发版单不一致。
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
          <div v-if="qualityEval" class="quick-deploy-extra">
            门禁
            <a-tag size="small" :color="qualityEvalColor(qualityEval.result)">
              {{ qualityEvalLabel(qualityEval.result) }}
            </a-tag>
            <span class="dot">·</span>
            当前环境：{{ environmentLabel }}
          </div>
        </div>
        <div v-if="artifactLoadError" class="quick-deploy-notice is-warn" style="margin-top: 10px">
          <div class="quick-deploy-notice-msg">{{ artifactLoadError }}</div>
        </div>
      </template>

      <template v-else>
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
      </template>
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
  /** 发布会话已钉死的制品 Id：自动填充且不可更换 */
  sessionArtifactId: { type: String, default: '' },
  /** 蓝绿本批：expand_opposite | shrink_primary | '' */
  capacityMode: { type: String, default: '' },
  /** 开场基线 B（总量下界 / 对侧上界） */
  capacityBaseline: { type: Number, default: 0 },
  /** 对侧扩容硬顶；优先等于 capacityBaseline */
  capacityCeiling: { type: Number, default: 0 },
  /** 缩主侧时对侧容量 headroom（desired/ready 较大者），用于合计 ≥ B */
  capacityPeerHeadroom: { type: Number, default: 0 },
  leadText: {
    type: String,
    default:
      '在发布会话内快速部署：选好版本后将执行 rollout 并记入本会话子部署记录。',
  },
  /** 发布会话/发版单传入 application_release，生产禁止直发时仍可部署预发槽 */
  deploySource: { type: String, default: 'direct' },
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
const lockedArtifactFallback = ref('')
const lockedArtifactMeta = ref('')

const form = reactive({
  artifact_id: '',
  artifact_tag: '',
  artifact_ref: '',
  strategy: 'rolling',
  use_breakglass: false,
  breakglass_reason: '',
})

const capacity = reactive({
  kind: 'delta',
  delta: 1,
  target: 1,
})

const artifactLocked = computed(() => Boolean(String(props.sessionArtifactId || '').trim()))
const isShrinkPrimary = computed(() => props.capacityMode === 'shrink_primary')
const isExpandOpposite = computed(() => props.capacityMode === 'expand_opposite')

const capacityTitle = computed(() => {
  if (isShrinkPrimary.value) return '本批缩主侧'
  if (isExpandOpposite.value) return '本批扩对侧'
  return '目标副本'
})

const effectiveLeadText = computed(() => {
  if (isShrinkPrimary.value) {
    return '缩主侧只改副本、保留旧版本镜像。Ready 变化后平台按就绪占比自动改网关权重。'
  }
  if (isExpandOpposite.value) {
    return '对侧部署本场版本并 +N。Ready 后平台按就绪占比自动改网关权重，无需手填切流%。'
  }
  if (artifactLocked.value) {
    return '本场制品已由发布会话固定（与应用发版单一致）。确认策略后即可开始部署，版本不可更换。'
  }
  return props.leadText
})

const activeUnit = computed(
  () => props.units.find((u) => u.id === props.deployUnitId) || props.units[0] || null,
)

const currentDesired = computed(() => {
  const u = activeUnit.value
  const d = Number(u?.desired_replicas)
  if (Number.isFinite(d) && d >= 0) return d
  const r = Number(u?.ready_replicas)
  return Number.isFinite(r) && r >= 0 ? r : 0
})

const currentReady = computed(() => {
  const r = Number(activeUnit.value?.ready_replicas)
  return Number.isFinite(r) && r >= 0 ? r : 0
})

const effectiveCeiling = computed(() => {
  const c = Number(props.capacityCeiling)
  if (Number.isFinite(c) && c > 0) return Math.round(c)
  const b = Number(props.capacityBaseline)
  if (Number.isFinite(b) && b > 0) return Math.round(b)
  return 0
})

const expandHeadroom = computed(() => {
  if (!isExpandOpposite.value) return 0
  const ceil = effectiveCeiling.value
  if (ceil <= 0) return 0
  return Math.max(0, ceil - currentDesired.value)
})

const peerHeadroom = computed(() => {
  const n = Number(props.capacityPeerHeadroom)
  return Number.isFinite(n) && n > 0 ? Math.round(n) : 0
})

/** 缩主侧后主侧至少保留：max(0, B - 对侧容量)，保证合计 ≥ B */
const shrinkFloor = computed(() => {
  if (!isShrinkPrimary.value) return 0
  const baseline = Number(props.capacityBaseline)
  const b = Number.isFinite(baseline) && baseline > 0 ? Math.round(baseline) : 0
  if (b <= 0) return 0
  return Math.max(0, b - peerHeadroom.value)
})

const canShrinkToZero = computed(() => isShrinkPrimary.value && shrinkFloor.value <= 0)

const shrinkDeltaMax = computed(() => {
  if (!isShrinkPrimary.value) return 0
  return Math.max(0, currentDesired.value - shrinkFloor.value)
})

const deltaMax = computed(() => {
  if (isShrinkPrimary.value) return Math.max(1, shrinkDeltaMax.value || 1)
  if (isExpandOpposite.value) {
    const room = expandHeadroom.value
    return room > 0 ? room : 1
  }
  return 999
})

const absoluteMin = computed(() => (isShrinkPrimary.value ? shrinkFloor.value : 0))

const absoluteMax = computed(() => {
  if (isExpandOpposite.value && effectiveCeiling.value > 0) return effectiveCeiling.value
  if (isShrinkPrimary.value) return currentDesired.value
  return 999
})

const capacityEnvelopeText = computed(() => {
  const b = Number(props.capacityBaseline)
  const baseline = Number.isFinite(b) && b > 0 ? Math.round(b) : effectiveCeiling.value
  if (!baseline) return ''
  if (isExpandOpposite.value) {
    return `容量信封：开场基线 B=${baseline}；对侧最多扩到 ${baseline}（本批还可 +${expandHeadroom.value}）`
  }
  if (isShrinkPrimary.value) {
    if (canShrinkToZero.value) {
      return `容量信封：开场基线 B=${baseline}；对侧已有 ${peerHeadroom.value}，可覆盖基线，主侧可缩到 0`
    }
    return `容量信封：开场基线 B=${baseline}；对侧仅 ${peerHeadroom.value}，主侧至少保留 ${shrinkFloor.value}（本批最多 -${shrinkDeltaMax.value}），合计不低于 B`
  }
  return ''
})

const resolvedTargetReplicas = computed(() => {
  if (!props.capacityMode) return null
  if (capacity.kind === 'zero') {
    return canShrinkToZero.value ? 0 : shrinkFloor.value
  }
  if (capacity.kind === 'absolute') {
    const t = Number(capacity.target)
    if (!Number.isFinite(t) || t < 0) return null
    let next = Math.round(t)
    if (isExpandOpposite.value && effectiveCeiling.value > 0) {
      next = Math.min(next, effectiveCeiling.value)
    }
    if (isShrinkPrimary.value) {
      next = Math.max(next, shrinkFloor.value)
      next = Math.min(next, currentDesired.value)
    }
    return next
  }
  const n = Math.max(1, Math.round(Number(capacity.delta) || 1))
  if (isShrinkPrimary.value) {
    const capped = Math.min(n, Math.max(1, shrinkDeltaMax.value || 1))
    return Math.max(shrinkFloor.value, currentDesired.value - capped)
  }
  let next = currentDesired.value + n
  if (effectiveCeiling.value > 0) next = Math.min(next, effectiveCeiling.value)
  return next
})

const capacityHint = computed(() => {
  if (!props.capacityMode || resolvedTargetReplicas.value == null) return ''
  if (isShrinkPrimary.value && capacity.kind === 'zero') {
    return canShrinkToZero.value
      ? '一次性将主侧缩到 0；对侧容量已覆盖基线。'
      : `对侧容量不足以覆盖基线，主侧最多缩到 ${shrinkFloor.value}。`
  }
  if (isExpandOpposite.value) {
    const ceil = effectiveCeiling.value
    const capped = ceil > 0 && resolvedTargetReplicas.value >= ceil
    return capped
      ? `将把对侧期望副本设为 ${resolvedTargetReplicas.value}（已达基线上限），并部署本场制品。`
      : `将把对侧期望副本设为 ${resolvedTargetReplicas.value}，并部署本场制品。`
  }
  if (isShrinkPrimary.value) {
    const floorNote =
      shrinkFloor.value > 0 && resolvedTargetReplicas.value <= shrinkFloor.value
        ? `（已达合计下界，对侧需先 +N 到 ${Number(props.capacityBaseline) || 'B'} 后才能继续缩）`
        : ''
    return `将把主侧期望副本设为 ${resolvedTargetReplicas.value}（不换本场制品）${floorNote}`
  }
  return `将把主侧期望副本设为 ${resolvedTargetReplicas.value}（不换本场制品）。`
})

function applyShrinkMax() {
  if (canShrinkToZero.value) {
    capacity.kind = 'zero'
    return
  }
  capacity.kind = 'delta'
  capacity.delta = Math.max(1, shrinkDeltaMax.value)
}

watch(
  () => props.capacityMode,
  (mode) => {
    capacity.kind = 'delta'
    capacity.delta = 1
    if (mode === 'shrink_primary') {
      const maxN = shrinkDeltaMax.value
      capacity.delta = maxN > 0 ? Math.min(1, maxN) : 1
      capacity.target = Math.max(shrinkFloor.value, currentDesired.value - capacity.delta)
    } else if (mode === 'expand_opposite') {
      const room = expandHeadroom.value
      capacity.delta = room > 0 ? Math.min(1, room) : 1
      capacity.target = effectiveCeiling.value > 0
        ? Math.min(currentDesired.value + 1, effectiveCeiling.value)
        : currentDesired.value + 1
    } else {
      capacity.target = currentDesired.value + 1
    }
  },
)

watch(
  () => [shrinkFloor.value, canShrinkToZero.value, capacity.kind],
  () => {
    if (capacity.kind === 'zero' && !canShrinkToZero.value) {
      capacity.kind = 'delta'
      capacity.delta = Math.max(1, shrinkDeltaMax.value || 1)
    }
    if (isShrinkPrimary.value && capacity.kind === 'delta' && capacity.delta > shrinkDeltaMax.value && shrinkDeltaMax.value > 0) {
      capacity.delta = shrinkDeltaMax.value
    }
  },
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
  if (isShrinkPrimary.value) return null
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

const controlSource = computed(() => {
  if (form.use_breakglass) return 'breakglass'
  const src = String(props.deploySource || '').trim()
  return src || 'direct'
})

const submitBlockReason = computed(() => {
  if (!props.deployUnitId?.trim()) return '请选择部署单元'
  if (props.capacityMode) {
    if (resolvedTargetReplicas.value == null) return '请设置本批目标副本'
    if (isShrinkPrimary.value && shrinkDeltaMax.value <= 0) {
      return `对侧容量不足以继续缩主侧（对侧 ${peerHeadroom.value} / 基线 ${Number(props.capacityBaseline) || '—'}）。请先对侧 +N`
    }
    if (resolvedTargetReplicas.value === currentDesired.value) {
      if (isExpandOpposite.value && expandHeadroom.value <= 0) {
        return `对侧已达开场基线上限 ${effectiveCeiling.value || '—'}，请改缩主侧 -N`
      }
      return isShrinkPrimary.value ? '目标副本与当前相同，请调整 -N' : '目标副本与当前相同，请调整 +N'
    }
    if (isShrinkPrimary.value && resolvedTargetReplicas.value > currentDesired.value) {
      return '缩主侧不能提高副本'
    }
    if (isShrinkPrimary.value && resolvedTargetReplicas.value < shrinkFloor.value) {
      return `缩主侧后合计将低于基线：主侧至少保留 ${shrinkFloor.value}（对侧仅 ${peerHeadroom.value}）`
    }
    if (isExpandOpposite.value && effectiveCeiling.value > 0 && resolvedTargetReplicas.value > effectiveCeiling.value) {
      return `对侧不得超过开场基线 ${effectiveCeiling.value}`
    }
  }
  if (!isShrinkPrimary.value) {
    if (!form.artifact_id?.trim()) return '请选择上线版本'
    if (qualityEval.value?.blocked) return '质量门禁已阻断，请更换版本或先处理质量证据'
  }
  if (showBreakglassOption.value && !form.use_breakglass && controlSource.value === 'direct') {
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

async function ensureSessionArtifactInOptions(items) {
  const want = String(props.sessionArtifactId || '').trim()
  if (!want) return items
  lockedArtifactFallback.value = want.length > 10 ? `${want.slice(0, 8)}…` : want
  lockedArtifactMeta.value = ''
  const hit = items.find((x) => x.id === want)
  if (hit) {
    lockedArtifactFallback.value = artifactSelectLabel(hit)
    return items
  }
  try {
    const art = await API.flow.ArtifactDetail(want)
    if (art?.id) {
      lockedArtifactFallback.value = artifactSelectLabel(art)
      const parts = [art.git_ref, art.git_sha ? shortDigest(art.git_sha) : '', art.digest ? shortDigest(art.digest) : '']
        .filter(Boolean)
      lockedArtifactMeta.value = parts.join(' · ')
      return [art, ...items]
    }
  } catch (e) {
    artifactLoadError.value =
      e?.message || '本场固定制品加载失败。请核对发版单绑定，或稍后重试。'
  }
  return items
}

async function loadDeployArtifacts() {
  artifactOptions.value = []
  artifactLoadError.value = ''
  qualityEval.value = null
  lockedArtifactFallback.value = ''
  lockedArtifactMeta.value = ''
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
    items = await ensureSessionArtifactInOptions(items)
    artifactOptions.value = items
    qualityMap.value = await loadQualityEvalMap(
      items.map((x) => x.id),
      envId,
    )
    if (!items.length && !artifactLocked.value) {
      artifactLoadError.value = '当前环境还没有可上线的版本。请先到环境里登记可用版本，再回来部署。'
    }

    const preferId = String(props.sessionArtifactId || '').trim() || unit?.workload_spec?.artifact_id
    const preferTag = props.sessionArtifactTag || unit?.workload_spec?.artifact_tag
    if (preferId && items.some((x) => x.id === preferId)) {
      onArtifactSelect(preferId)
    } else if (!artifactLocked.value && preferTag) {
      const hit = items.find((x) => x.tag === preferTag)
      if (hit) onArtifactSelect(hit.id)
    } else if (artifactLocked.value && preferId) {
      // 强制写入会话制品，即使列表/详情加载失败也带上 Id，提交由后端再校验
      form.artifact_id = preferId
      form.artifact_tag = props.sessionArtifactTag || ''
      form.artifact_ref = ''
      await loadQualityEval(preferId)
    }
  } catch (e) {
    artifactLoadError.value = e?.message || '加载可上线版本失败，请稍后重试'
    qualityMap.value = {}
    if (artifactLocked.value) {
      const preferId = String(props.sessionArtifactId || '').trim()
      if (preferId) {
        form.artifact_id = preferId
        form.artifact_tag = props.sessionArtifactTag || ''
      }
    }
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
  const result = await evaluateDeployControl(controlSource.value)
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
  form.artifact_id = String(props.sessionArtifactId || '').trim()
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
  // 会话钉死制品时换单元也不改版本
  if (!artifactLocked.value) {
    form.artifact_id = ''
    form.artifact_tag = ''
    form.artifact_ref = ''
  }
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
  const source = controlSource.value
  const lockedId = String(props.sessionArtifactId || '').trim()
  const payload = {
    strategy: form.strategy,
    deploy_source: source,
    breakglass_reason: source === 'breakglass' ? form.breakglass_reason?.trim() : undefined,
  }
  if (!isShrinkPrimary.value) {
    payload.artifact_id = lockedId || form.artifact_id
    payload.artifact_tag = form.artifact_tag || undefined
    payload.artifact_ref = form.artifact_ref || undefined
  }
  if (props.capacityMode && resolvedTargetReplicas.value != null) {
    payload.target_replicas = resolvedTargetReplicas.value
  }
  return payload
}

async function validateBeforeSubmit() {
  if (!canSubmit.value) return false
  const source = controlSource.value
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

.quick-deploy-capacity-meta {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
}

.quick-deploy-capacity-preview {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 10px;
  font-variant-numeric: tabular-nums;
}

.quick-deploy-capacity-envelope {
  margin: -4px 0 10px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.cap-now,
.cap-target {
  font-size: 22px;
  font-weight: 650;
  color: var(--color-text-1);
  line-height: 1.2;
}

.cap-arrow {
  color: var(--color-text-3);
  font-size: 16px;
}

.cap-meta {
  margin-left: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.quick-deploy-capacity-kinds {
  display: flex;
  flex-wrap: wrap;
  gap: 0;
  margin-bottom: 10px;
}

.quick-deploy-capacity-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.quick-deploy-capacity-label {
  font-size: 13px;
  color: var(--color-text-2);
  min-width: 64px;
}

.quick-deploy-capacity-prefix {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-2);
  font-variant-numeric: tabular-nums;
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

.quick-deploy-locked {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.quick-deploy-locked.is-loading {
  color: var(--color-text-3);
}

.quick-deploy-locked-title {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--color-text-1);
  word-break: break-all;
}

.quick-deploy-locked-meta {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
  word-break: break-all;
}

.quick-deploy-locked-hint {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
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
