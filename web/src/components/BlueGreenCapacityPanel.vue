<template>
  <div class="bg-capacity">
    <div v-if="activeUnit" class="bg-capacity-unit">
      <router-link
        class="primary-link bg-capacity-unit-name"
        :to="{ name: 'DeployUnitDetail', params: { id: activeUnit.id } }"
      >
        {{ activeUnit.name }}
      </router-link>
      <div class="bg-capacity-unit-meta">
        {{ deployUnitSlotRoleLabel(activeUnit.slot_role) }}
        <span class="dot">·</span>
        {{ deployUnitReleaseShapeLabel(activeUnit.release_shape) }}
        <span class="dot">·</span>
        {{ activeUnit.platform }}/{{ activeUnit.kind }}
      </div>
    </div>

    <p class="bg-capacity-lead">{{ leadText }}</p>

    <div class="bg-capacity-field">
      <div class="bg-capacity-label">
        {{ capacityTitle }}
        <span class="req">*</span>
      </div>
      <div class="bg-capacity-preview">
        <span class="cap-now">{{ currentDesired }}</span>
        <span class="cap-arrow">→</span>
        <span class="cap-target">{{ resolvedTargetReplicas ?? '—' }}</span>
        <span class="cap-meta">期望副本 · Ready {{ currentReady }}</span>
      </div>
      <div v-if="capacityEnvelopeText" class="bg-capacity-envelope">
        {{ capacityEnvelopeText }}
      </div>
      <a-radio-group v-model="capacity.kind" type="button" size="small" class="bg-capacity-kinds">
        <a-radio value="delta">{{ isShrinkPrimary ? '本批减少' : '本批增加' }}</a-radio>
        <a-radio value="absolute">设为目标副本</a-radio>
        <a-radio v-if="isShrinkPrimary && canShrinkToZero" value="zero">一次性缩到 0</a-radio>
      </a-radio-group>
      <div v-if="capacity.kind === 'delta'" class="bg-capacity-row">
        <span class="bg-capacity-row-label">{{ isShrinkPrimary ? '减少数量' : '增加数量' }}</span>
        <a-input-number
          v-model="capacity.delta"
          :min="1"
          :max="deltaMax"
          :precision="0"
          mode="button"
          style="width: 140px"
        />
        <a-space :size="6">
          <a-button :disabled="deltaMax < 1" @click="capacity.delta = 1">1</a-button>
          <a-button v-if="deltaMax >= 2" @click="capacity.delta = Math.min(2, deltaMax)">2</a-button>
          <a-button
            v-if="isShrinkPrimary && shrinkDeltaMax > 0"
            @click="applyShrinkMax"
          >
            {{ canShrinkToZero ? '全部' : `最多 -${shrinkDeltaMax}` }}
          </a-button>
          <a-button
            v-if="isExpandOpposite && expandHeadroom > 0"
            @click="capacity.delta = expandHeadroom"
          >
            到上限
          </a-button>
        </a-space>
      </div>
      <div v-else-if="capacity.kind === 'absolute'" class="bg-capacity-row">
        <span class="bg-capacity-row-label">目标副本</span>
        <a-input-number
          v-model="capacity.target"
          :min="absoluteMin"
          :max="absoluteMax"
          :precision="0"
          mode="button"
          style="width: 140px"
        />
      </div>
      <div v-if="capacity.kind === 'zero'" class="bg-capacity-hint">
        将把主侧直接缩到 0；对侧容量已覆盖基线 B，确认稳定接流后再执行。
      </div>
      <div v-else-if="capacityHint" class="bg-capacity-hint">{{ capacityHint }}</div>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, watch } from 'vue'
import { deployUnitReleaseShapeLabel, deployUnitSlotRoleLabel } from '@/utils/deployUnit'

const props = defineProps({
  deployUnitId: { type: String, default: '' },
  units: { type: Array, default: () => [] },
  /** expand_opposite | shrink_primary */
  capacityMode: { type: String, required: true },
  capacityBaseline: { type: Number, default: 0 },
  capacityCeiling: { type: Number, default: 0 },
  capacityPeerHeadroom: { type: Number, default: 0 },
})

const emit = defineEmits(['submit-ready-change'])

const capacity = reactive({
  kind: 'delta',
  delta: 1,
  target: 1,
})

const isShrinkPrimary = computed(() => props.capacityMode === 'shrink_primary')
const isExpandOpposite = computed(() => props.capacityMode === 'expand_opposite')

const capacityTitle = computed(() => {
  if (isShrinkPrimary.value) return '本批缩主侧'
  if (isExpandOpposite.value) return '本批扩对侧'
  return '目标副本'
})

const leadText = computed(() => {
  if (isShrinkPrimary.value) {
    return '只改主侧期望副本，保留旧版本镜像。Ready 变化后平台按就绪占比自动改网关权重。'
  }
  return '只改对侧期望副本，不换镜像。Ready 后平台按就绪占比自动改网关权重。'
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
  if (resolvedTargetReplicas.value == null) return ''
  if (isShrinkPrimary.value && capacity.kind === 'zero') {
    return canShrinkToZero.value
      ? '一次性将主侧缩到 0；对侧容量已覆盖基线。'
      : `对侧容量不足以覆盖基线，主侧最多缩到 ${shrinkFloor.value}。`
  }
  if (isExpandOpposite.value) {
    const ceil = effectiveCeiling.value
    const capped = ceil > 0 && resolvedTargetReplicas.value >= ceil
    return capped
      ? `将把对侧期望副本设为 ${resolvedTargetReplicas.value}（已达基线上限），不换镜像。`
      : `将把对侧期望副本设为 ${resolvedTargetReplicas.value}，不换镜像。`
  }
  if (isShrinkPrimary.value) {
    const floorNote =
      shrinkFloor.value > 0 && resolvedTargetReplicas.value <= shrinkFloor.value
        ? `（已达合计下界，对侧需先 +N 到 ${Number(props.capacityBaseline) || 'B'} 后才能继续缩）`
        : ''
    return `将把主侧期望副本设为 ${resolvedTargetReplicas.value}（不换镜像）${floorNote}`
  }
  return ''
})

function applyShrinkMax() {
  if (canShrinkToZero.value) {
    capacity.kind = 'zero'
    return
  }
  capacity.kind = 'delta'
  capacity.delta = Math.max(1, shrinkDeltaMax.value)
}

function resetCapacityDefaults() {
  capacity.kind = 'delta'
  capacity.delta = 1
  if (isShrinkPrimary.value) {
    const maxN = shrinkDeltaMax.value
    capacity.delta = maxN > 0 ? Math.min(1, maxN) : 1
    capacity.target = Math.max(shrinkFloor.value, currentDesired.value - capacity.delta)
  } else if (isExpandOpposite.value) {
    const room = expandHeadroom.value
    capacity.delta = room > 0 ? Math.min(1, room) : 1
    capacity.target =
      effectiveCeiling.value > 0
        ? Math.min(currentDesired.value + 1, effectiveCeiling.value)
        : currentDesired.value + 1
  } else {
    capacity.target = currentDesired.value + 1
  }
}

watch(
  () => [props.capacityMode, props.deployUnitId, currentDesired.value],
  () => resetCapacityDefaults(),
  { immediate: true },
)

watch(
  () => [shrinkFloor.value, canShrinkToZero.value, capacity.kind],
  () => {
    if (capacity.kind === 'zero' && !canShrinkToZero.value) {
      capacity.kind = 'delta'
      capacity.delta = Math.max(1, shrinkDeltaMax.value || 1)
    }
    if (
      isShrinkPrimary.value &&
      capacity.kind === 'delta' &&
      capacity.delta > shrinkDeltaMax.value &&
      shrinkDeltaMax.value > 0
    ) {
      capacity.delta = shrinkDeltaMax.value
    }
  },
)

function getSubmitBlockReason() {
  if (!props.capacityMode) return '容量模式无效'
  if (resolvedTargetReplicas.value == null) return '请设置本批目标副本'
  if (isShrinkPrimary.value && shrinkDeltaMax.value <= 0 && capacity.kind !== 'zero') {
    return `对侧容量不足以继续缩主侧（对侧 ${peerHeadroom.value} / 基线 ${Number(props.capacityBaseline) || '—'}）。请先对侧 +N`
  }
  if (isExpandOpposite.value && expandHeadroom.value <= 0) {
    return `对侧已达基线上限 B=${effectiveCeiling.value || Number(props.capacityBaseline) || '—'}，无法继续扩容`
  }
  if (resolvedTargetReplicas.value === currentDesired.value && capacity.kind !== 'zero') {
    return '目标副本与当前期望相同，无需调整'
  }
  return ''
}

function getPayload() {
  return {
    target_replicas: resolvedTargetReplicas.value,
  }
}

watch(
  () => getSubmitBlockReason(),
  (reason) => {
    emit('submit-ready-change', { ready: !reason, reason })
  },
  { immediate: true },
)

defineExpose({
  getSubmitBlockReason,
  getPayload,
  canSubmit: computed(() => !getSubmitBlockReason()),
})
</script>

<style scoped>
.bg-capacity-lead {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}

.bg-capacity-unit {
  margin-bottom: 14px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.bg-capacity-unit-name {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  word-break: break-all;
}

.bg-capacity-unit-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.bg-capacity-unit-meta .dot {
  margin: 0 6px;
}

.bg-capacity-label {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.bg-capacity-label .req {
  margin-left: 2px;
  color: rgb(var(--danger-6));
}

.bg-capacity-preview {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 10px;
  font-variant-numeric: tabular-nums;
}

.bg-capacity-envelope {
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

.bg-capacity-kinds {
  display: flex;
  flex-wrap: wrap;
  gap: 0;
  margin-bottom: 10px;
}

.bg-capacity-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.bg-capacity-row-label {
  font-size: 13px;
  color: var(--color-text-2);
  min-width: 64px;
}

.bg-capacity-hint {
  margin-top: 8px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}
</style>
