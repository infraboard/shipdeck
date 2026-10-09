<template>
  <article
    class="unit-card"
    :class="{
      'is-active-slot': activeSlot,
      'is-snapshot': unit._snapshotOnly,
    }"
  >
    <div class="unit-card-body">
      <div class="unit-card-top">
        <div class="unit-card-title">
          <router-link
            v-if="!unit._snapshotOnly"
            class="primary-link unit-card-name"
            :to="{ name: 'DeployUnitDetail', params: { id: unit.id } }"
          >
            {{ unit.name }}
          </router-link>
          <span v-else class="unit-card-name">{{ unit.name || shortId(unit.id) }}</span>
          <a-button
            v-if="unit.name"
            size="mini"
            type="text"
            title="复制单元名称"
            @click="copyUnitName"
          >
            <template #icon><icon-copy /></template>
          </a-button>
        </div>
        <div class="unit-card-chips">
          <span v-if="unit._snapshotOnly" class="unit-chip is-muted">快照</span>
          <span v-if="receivingTraffic" class="unit-chip is-live">{{ trafficChipLabel }}</span>
          <span v-for="chip in roleChips" :key="chip.key" class="unit-chip" :class="chip.className">
            {{ chip.label }}
          </span>
          <router-link
            v-if="grayAdmitLink"
            class="unit-chip is-link"
            :class="grayAdmitChipClass"
            :to="grayAdmitLink"
            title="查看这条灰度白名单"
          >
            {{ grayAdmitChipText }}
            <IconLink class="unit-chip-link-icon" :size="12" aria-hidden="true" />
          </router-link>
          <span v-else-if="grayAdmitChipText" class="unit-chip" :class="grayAdmitChipClass">{{
            grayAdmitChipText
          }}</span>
        </div>
        <div class="unit-card-meta">
          <span>{{ unit.platform }}/{{ unit.kind }}</span>
          <template v-if="unit.lane_id">
            <span class="unit-meta-dot">·</span>
            <span class="unit-meta-lane">{{ unit.lane_id }}</span>
          </template>
        </div>
      </div>

      <div class="unit-card-metrics has-traffic">
        <div class="unit-metric">
          <span class="unit-metric-num">{{ readyText }}</span>
          <span class="unit-metric-label">就绪</span>
        </div>
        <div class="unit-metric">
          <a-tag size="small" :color="deployUnitPhaseColor(unit.phase || 'pending')">
            {{ deployUnitPhaseLabel(unit.phase || 'pending') }}
          </a-tag>
          <span class="unit-metric-label">运行态</span>
        </div>
        <div class="unit-metric">
          <a-tag size="small" :color="deployUnitStatusColor(unit.status)">
            {{ deployUnitStatusLabel(unit.status) }}
          </a-tag>
          <span class="unit-metric-label">管理态</span>
        </div>
        <div class="unit-metric">
          <span
            class="unit-metric-num tabular-nums"
            :class="{
              'is-traffic-live': trafficKnown && trafficValue > 0,
              'is-muted': !trafficKnown || trafficValue === 0,
            }"
            :title="trafficMetricHint"
          >
            {{ trafficMetricText }}
          </span>
          <span class="unit-metric-label">{{ trafficMetricLabel }}</span>
        </div>
      </div>

      <div v-if="!unit._snapshotOnly" class="unit-card-version">
        <div class="unit-version-row">
          <span class="unit-version-label">目标</span>
          <div class="unit-version-body">
            <router-link
              v-if="target.id"
              class="primary-link unit-version-value"
              :to="artifactDetailRoute(target.id)"
              :title="target.id"
            >
              {{ target.label }}
            </router-link>
            <span v-else class="unit-version-value is-muted">—</span>
            <div v-if="target.meta || target.id" class="unit-version-meta" :title="target.id || ''">
              {{ target.meta || shortId(target.id) }}
            </div>
          </div>
        </div>
        <div class="unit-version-row">
          <span class="unit-version-label">线上</span>
          <div class="unit-version-body">
            <router-link
              v-if="live.id"
              class="primary-link unit-version-value"
              :to="artifactDetailRoute(live.id)"
              :title="live.id"
            >
              {{ live.label }}
            </router-link>
            <span v-else class="unit-version-value is-muted">
              {{ live.loading ? '读取中…' : '未读到' }}
            </span>
            <div v-if="live.meta" class="unit-version-meta" :title="live.id">
              {{ live.meta }}
            </div>
          </div>
        </div>
        <div class="unit-version-row">
          <span class="unit-version-label">对照</span>
          <a-tag v-if="compare === 'deployed'" size="small" color="green">已部署</a-tag>
          <a-tag v-else-if="compare === 'behind'" size="small" color="orangered">未部署</a-tag>
          <span v-else class="is-muted">—</span>
        </div>
      </div>

      <div v-if="!unit._snapshotOnly && (unit.access || kind === 'pre')" class="unit-card-access">
        <div class="unit-access-row">
          <span class="unit-access-label">入口</span>
          <div class="unit-access-body">
            <DeployUnitGatewayAccess
              :unit="unit"
              :shared-entry="kind !== 'pre'"
              :slot-probe="kind === 'pre' && !unit?.access?.url"
              :allow-slot-probe="kind === 'pre'"
              :traffic-percent="trafficPercent"
              :gray-admit="grayAdmit"
              :scope-hint="accessScopeHint"
              :env-type="envType"
            />
          </div>
        </div>
      </div>

      <div v-if="unit._snapshotOnly" class="unit-card-deploy-line">
        <span class="unit-deploy-text is-muted">
          快照时间 · {{ snapshotAt || '—' }}
          <template v-if="unit.traffic_binding?.backend_ref">
            · {{ unit.traffic_binding.backend_ref }}
          </template>
        </span>
      </div>
      <div v-else class="unit-card-deploy-line">
        <template v-if="latestDeploy">
          <span class="unit-deploy-text">
            最近部署
            <strong>{{ deployStatusLabel(latestDeploy.status) }}</strong>
            · {{ deployStrategyLabel(latestDeploy.strategy) }}
          </span>
          <p v-if="deployAttentionMessage(latestDeploy)" class="unit-deploy-attention">
            {{ deployAttentionMessage(latestDeploy) }}
          </p>
        </template>
        <span v-else class="unit-deploy-text is-muted">最近部署 · 尚未发起</span>
      </div>
    </div>

    <div v-if="$slots.footer" class="unit-card-foot" :class="footerClass">
      <slot name="footer" />
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'
import { IconLink } from '@arco-design/web-vue/es/icon'
import DeployUnitGatewayAccess from '@/components/DeployUnitGatewayAccess.vue'
import {
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabelForSession,
  deployUnitStatusColor,
  deployUnitStatusLabel,
} from '@/utils/deployUnit'
import { deployAttentionMessage, deployStatusLabel, deployStrategyLabel } from '@/utils/serviceDeploy'
import { IconCopy } from '@arco-design/web-vue/es/icon'
import { Message } from '@arco-design/web-vue'

const props = defineProps({
  unit: { type: Object, required: true },
  sessionType: { type: String, default: '' },
  activeSlot: { type: Boolean, default: false },
  /**
   * 主流量占比 0..100；`null` = **读不到**（网关漂移/未接入）⇒ 显示「—」，
   * 不假装 0% 也不假装 100% ✓（口径见 `utils/unitTraffic.resolveUnitTrafficPercent`）。
   */
  trafficPercent: { type: Number, default: null },
  trafficMetricLabel: { type: String, default: '流量' },
  capacityRole: { type: String, default: '' },
  target: { type: Object, default: () => ({ id: '', label: '', meta: '' }) },
  live: { type: Object, default: () => ({ id: '', label: '', meta: '', loading: false }) },
  compare: { type: String, default: '' },
  latestDeploy: { type: Object, default: null },
  grayAdmit: { type: Object, default: null },
  grayAdmitLink: { type: Object, default: null },
  grayAdmitChipText: { type: String, default: '' },
  grayAdmitChipClass: { type: String, default: '' },
  snapshotAt: { type: String, default: '' },
  footerClass: { type: String, default: '' },
  envType: { type: String, default: '' },
})

const shortId = (id) => {
  const s = String(id || '').trim()
  return s ? s.slice(0, 8) : '—'
}

const artifactDetailRoute = (id) => {
  if (!id) return { name: 'AppArtifactList' }
  return { name: 'AppArtifactDetail', params: { id } }
}

const kind = computed(() => {
  const shape = String(props.unit?.release_shape || '').toLowerCase()
  const slot = String(props.unit?.slot_role || '').toLowerCase()
  if (shape === 'pre_release' || slot === 'pre_release') return 'pre'
  if (shape === 'gray' || slot === 'gray' || props.unit?._ephemeral) return 'gray'
  return 'serving'
})

// 权重读不到（`null`）⇒ 显示「—」：不假装 0%（谎称没流量）、
// 也不假装 100%（实测「0/0 已停止」的正式槽被报成「接流 100%」✗）。
const trafficKnown = computed(() => {
  if (kind.value === 'pre' || kind.value === 'gray') return true
  const w = Number(props.trafficPercent)
  return props.trafficPercent != null && Number.isFinite(w)
})

const trafficValue = computed(() => {
  const w = Number(props.trafficPercent)
  return Number.isFinite(w) ? Math.min(100, Math.max(0, Math.round(w))) : 0
})

const receivingTraffic = computed(() => trafficKnown.value && trafficValue.value > 0)

const trafficChipLabel = computed(() => {
  const w = Number(trafficValue.value)
  if (Number.isFinite(w) && w > 0) return `接流 ${w}%`
  return '接流中'
})

const trafficMetricText = computed(() => {
  if (kind.value === 'pre' || kind.value === 'gray') return '不接流'
  if (!trafficKnown.value) return '—'
  return `${trafficValue.value}%`
})

// 「—」必须能自解释（不给原因的数字等于猜 ✗）。
const trafficMetricHint = computed(() => {
  if (!trafficKnown.value) {
    return '网关权重读不到（数据面漂移或网关未接入），且该槽当前没在服务，无法确认接流比例'
  }
  return ''
})

const roleChips = computed(() => {
  const chips = []
  if (props.unit?._ephemeral) chips.push({ key: 'eph', label: '临时灰度', className: 'is-purple' })
  else if (kind.value === 'gray') chips.push({ key: 'gray', label: '灰度白名单验证槽', className: 'is-purple' })
  if (kind.value === 'pre') chips.push({ key: 'pre', label: '预发槽', className: 'is-purple' })
  if (props.capacityRole === 'primary') chips.push({ key: 'bg-p', label: '主版本侧', className: 'is-warn' })
  if (props.capacityRole === 'opposite') chips.push({ key: 'bg-o', label: '对侧', className: 'is-purple' })
  if (kind.value === 'gray') {
    chips.push({ key: 'no-pub', label: '不接主流量' })
  } else if (kind.value === 'pre') {
    chips.push({ key: 'no-pub', label: '不接主流量' })
  } else {
    chips.push({
      key: 'slot',
      label: deployUnitSlotRoleLabelForSession(props.unit?.slot_role, props.sessionType),
    })
    chips.push({
      key: 'shape',
      label: deployUnitReleaseShapeLabel(props.unit?.release_shape),
      className: 'is-muted',
    })
  }
  return chips
})

const readyText = computed(() => {
  const ready = props.unit?.ready_replicas
  const desired = props.unit?.desired_replicas
  if (ready == null && desired == null) return '-'
  if (desired == null) return String(ready ?? 0)
  return `${ready ?? 0}/${desired}`
})

const accessScopeHint = computed(() => {
  if (kind.value === 'pre') {
    return '预发不接主流量。入口是独立 Host（pre. + 正式域名）。点「预发测试」经本环境网关打预发槽；「打 Pod」是集群内兜底。发版单若有预发验证轨，到环境卡底部去跑。'
  }
  if (kind.value === 'gray' && !props.grayAdmit) {
    return '灰度白名单验证不切主流量。点「灰度白名单测试」须带白名单头；未带头时入口仍落到当前接流的正式槽。'
  }
  return ''
})

// 复制单元名称：验收/排障常需把槽名带到命令行、工单或聊天里 ✓
async function copyUnitName() {
  const name = String(props.unit?.name || '')
  if (!name) return
  try {
    await navigator.clipboard.writeText(name)
    Message.success('已复制单元名称')
  } catch (e) {
    Message.error('复制失败：' + (e?.message || '浏览器未授权剪贴板'))
  }
}
</script>

<style scoped>
.unit-card {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 440px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.unit-card:hover {
  border-color: var(--color-border-3);
}

.unit-card.is-active-slot {
  border-color: rgb(var(--primary-6));
}

.unit-card.is-snapshot {
  background: var(--color-fill-1);
  border-style: dashed;
}

.unit-card-body {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 12px;
  padding: 16px 16px 12px;
}

.unit-card-top {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* 名称与复制按钮必须同排 ✓（原先两者是 .unit-card-top 的并列子元素 ✗，
   而该容器是 column 布局 ⇒ 按钮被挤到下一行 ✗）。 */
.unit-card-title {
  display: flex;
  align-items: center;
  gap: 2px;
  min-width: 0;
}

.unit-card-title :deep(.arco-btn) {
  flex: none;
}

.unit-card-name {
  min-width: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.35;
  word-break: break-all;
}

.unit-card-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.unit-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-2);
  background: var(--color-fill-2);
}

.unit-chip.is-muted {
  color: var(--color-text-3);
  background: transparent;
  padding-left: 0;
  padding-right: 0;
}

.unit-chip.is-live {
  color: rgb(var(--success-6));
  background: var(--color-fill-2);
}

.unit-chip.is-purple {
  color: rgb(var(--primary-6));
  background: var(--color-fill-2);
}

.unit-chip.is-warn {
  color: rgb(var(--orange-7));
  background: var(--color-fill-2);
}

.unit-chip.is-pending {
  color: rgb(var(--orangered-6));
  background: var(--color-fill-2);
}

a.unit-chip.is-link {
  gap: 4px;
  text-decoration: none;
  cursor: pointer;
}

.unit-chip-link-icon {
  flex: none;
}

a.unit-chip.is-link:hover {
  text-decoration: underline;
}

.unit-card-meta {
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-3);
}

.unit-meta-dot {
  margin: 0 4px;
}

.unit-meta-lane {
  word-break: break-all;
}

.unit-card-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  padding: 10px 12px;
  background: var(--color-fill-1);
}

.unit-metric {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  min-width: 0;
}

.unit-metric-num {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-1);
}

.unit-metric-num.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.unit-metric-num.is-traffic-live {
  color: rgb(var(--green-6));
}

.unit-metric-num.is-muted {
  color: var(--color-text-3);
  font-weight: 500;
}

.unit-metric-label {
  font-size: 11px;
  line-height: 1.2;
  color: var(--color-text-3);
}

.unit-card-access,
.unit-card-version {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.unit-access-row,
.unit-version-row {
  display: grid;
  grid-template-columns: 36px minmax(0, 1fr);
  gap: 8px;
  align-items: start;
}

.unit-access-label,
.unit-version-label {
  font-size: 11px;
  line-height: 1.45;
  color: var(--color-text-3);
  padding-top: 2px;
}

.unit-access-body,
.unit-version-body {
  min-width: 0;
}

.unit-version-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.unit-version-value {
  font-size: 12px;
  font-weight: 500;
  line-height: 1.35;
  word-break: break-all;
}

.unit-version-meta {
  font-size: 11px;
  line-height: 1.4;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  word-break: break-all;
}

.unit-access-body :deep(.du-access-line) {
  flex-wrap: wrap;
  gap: 6px 8px;
}

.unit-access-body :deep(.du-access-url) {
  max-width: 100%;
}

.unit-access-body :deep(.du-access-note) {
  margin-top: 6px;
}

.unit-card-deploy-line {
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.unit-deploy-text strong {
  font-weight: 600;
  color: var(--color-text-1);
}

.unit-deploy-attention {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.45;
  color: rgb(var(--orange-6));
}

.unit-card-foot {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  box-sizing: border-box;
  min-height: 56px;
  margin-top: auto;
  padding: 12px 16px;
  border-top: 1px solid var(--color-border-2);
}

.unit-card-foot.is-gray-actions {
  flex-wrap: wrap;
}

.unit-card-foot.is-attention {
  border-top-color: rgba(var(--orange-6), 0.25);
  background: rgba(var(--orange-1), 0.35);
}

.unit-card-foot :deep(.arco-btn) {
  height: 32px;
}

.unit-card-foot :deep(.unit-detail-link) {
  margin-left: auto;
  padding-right: 0;
  color: var(--color-text-3);
}

.unit-card-foot :deep(.unit-detail-link:hover) {
  color: rgb(var(--primary-6));
}

.is-muted {
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .unit-card {
    max-width: none;
  }

  .unit-card-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
