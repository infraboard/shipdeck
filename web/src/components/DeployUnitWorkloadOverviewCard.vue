<template>
  <section class="du-workload-card page-panel">
    <div v-if="!loading || basic" class="du-workload-body">
      <div class="du-workload-hero">
        <div class="du-workload-hero-main">
          <div class="du-workload-line du-workload-l1">
            <h3 class="du-workload-card-title">运行面概览</h3>
            <template v-if="basic">
              <a-tag size="small" :color="healthColor(displayHealth)">
                {{ healthLabel(displayHealth) }}
              </a-tag>
              <a-tag size="small" :color="deployUnitPhaseColor(basic.phase || 'pending')">
                {{ deployUnitPhaseLabel(basic.phase || 'pending') }}
              </a-tag>
            </template>
          </div>

          <p v-if="basic" class="du-workload-line du-workload-l2 is-muted">
            <span>{{ basic.env_name || basic.environment_id || '-' }}</span>
            <span class="du-workload-dot">·</span>
            <span>{{ basic.platform }}/{{ basic.kind }}</span>
            <span v-if="line2Package" class="du-workload-dot">·</span>
            <span
              v-if="line2Package"
              class="du-workload-mono du-workload-package"
              :title="line2Package"
            >
              {{ line2Package }}
            </span>
          </p>

          <div
            v-if="basic"
            class="du-workload-line du-workload-l3"
            :class="statusLine ? `is-${statusLine.tone}` : 'is-muted'"
            role="status"
          >
            <span
              class="du-workload-status-text"
              :title="statusLine?.message || l3Fallback"
            >
              {{ statusLine?.message || l3Fallback }}
            </span>
          </div>

          <div v-if="unit" class="du-cd-handover">
            <a-tag
              v-if="showTrafficTag"
              size="small"
              :color="isServingTraffic ? 'green' : 'gray'"
            >
              {{ isServingTraffic ? '承接流量' : '未承接' }}
            </a-tag>
            <a
              v-if="peerUnitId && servingLine"
              class="du-cd-link"
              href="javascript:;"
              @click.prevent="goPeer"
            >
              {{ servingLine }}
            </a>
            <span v-else-if="servingLine" class="du-cd-reason">{{ servingLine }}</span>
            <a-tag size="small" :color="lastReleaseColor">{{ lastReleaseLabel }}</a-tag>
            <span v-if="lastReleaseReason" class="du-cd-reason" :title="lastReleaseReason">
              {{ lastReleaseReason }}
            </span>
            <span v-if="trafficWeightText" class="du-cd-reason" :title="trafficWeightText">
              {{ trafficWeightText }}
            </span>
            <a
              v-if="accessUrl"
              class="du-cd-url"
              :href="accessUrl"
              target="_blank"
              rel="noopener noreferrer"
            >
              {{ accessUrl }}
            </a>
            <span v-else-if="accessNotApplicable" class="is-muted">无公网入口</span>
            <a
              v-else-if="accessNeedsGateway"
              class="du-cd-url"
              href="javascript:;"
              @click.prevent="goAddGateway"
            >
              去添加网关
            </a>
            <a
              v-if="gatewayFacilityId"
              class="du-cd-link"
              href="javascript:;"
              @click.prevent="goGateway"
            >
              网关
            </a>
            <a
              v-if="lastReleaseReleaseId || lastReleaseDeployId || lastReleaseSessionId"
              class="du-cd-link"
              href="javascript:;"
              @click.prevent="goLastRelease"
            >
              看这次发布
            </a>
            <a-tooltip v-if="rollbackBlockReason" :content="rollbackBlockReason">
              <span class="du-cd-link is-disabled">回上一版</span>
            </a-tooltip>
            <a
              v-else-if="unit?.id"
              class="du-cd-link"
              href="javascript:;"
              @click.prevent="goRollbackPrevious"
            >
              回上一版
            </a>
            <a
              v-if="showUnhealthyLogs"
              class="du-cd-link"
              href="javascript:;"
              @click.prevent="$emit('open-unhealthy-logs')"
            >
              {{ notReadyInstanceId ? '打开未就绪实例日志' : '去运行实例看日志' }}
            </a>
          </div>
        </div>

        <div v-if="basic" class="du-workload-hero-aside">
          <WorkloadReadinessRing
            :ready="runtime?.ready_count ?? 0"
            :desired="runtime?.desired_count ?? 0"
            :health="displayHealth"
          />
          <PermAction
            v-if="showScale"
            code="mdeploy.instance_ops:execute"
            :disabled="!!scaleBlockReason"
            :block-reason="scaleBlockReason"
          >
            <template #default="{ disabled }">
              <a-button type="outline" :disabled="disabled" @click="$emit('scale')">
                调整副本
              </a-button>
            </template>
          </PermAction>
        </div>
      </div>

      <div v-if="basic" class="du-workload-facts">
        <div class="du-workload-facts-head">
          <span class="du-workload-facts-title">基本信息</span>
          <a-button
            v-if="hasDiagnostics"
            type="outline"
            size="mini"
            class="du-workload-diag-btn"
            @click="detailVisible = true"
          >
            查看问题与事件
            <span v-if="diagnosticCount" class="du-workload-badge">{{ diagnosticCount }}</span>
          </a-button>
        </div>
        <div class="du-workload-facts-grid">
          <WorkloadOverviewFact label="运行域" :value="basic.runtime_scope || '-'">
            <template #icon><icon-location /></template>
          </WorkloadOverviewFact>
          <WorkloadOverviewFact
            label="目标引用"
            :value="runtime?.runtime_ref || '-'"
            mono
          >
            <template #icon><icon-link /></template>
          </WorkloadOverviewFact>
          <WorkloadOverviewFact
            label="发布策略"
            :value="runtime?.publish_strategy || '-'"
          >
            <template #icon><icon-send /></template>
          </WorkloadOverviewFact>
          <WorkloadOverviewFact label="制品" :value="artifactText" mono>
            <template #icon><icon-archive /></template>
          </WorkloadOverviewFact>
          <WorkloadOverviewFact
            label="运行包"
            :value="packageText"
            :value-title="packageText"
            mono
            wide
          >
            <template #icon><icon-cloud /></template>
          </WorkloadOverviewFact>
          <WorkloadOverviewFact
            v-if="runtime?.summary"
            label="运行摘要"
            :value="runtime.summary"
            wide
          >
            <template #icon><icon-book /></template>
          </WorkloadOverviewFact>
        </div>
      </div>
    </div>

    <DeployUnitWorkloadOverviewSkeleton v-if="loading && !basic" />
    <div v-else-if="loading && basic" class="du-workload-refresh-mask" aria-hidden="true" />
    <a-empty v-else-if="!basic && !loading" class="du-workload-empty" description="暂无观测数据" />

    <a-modal
      v-model:visible="detailVisible"
      title="问题与运行事件"
      :width="720"
      :footer="false"
      unmount-on-close
      class="du-workload-detail-modal"
    >
      <template v-if="basic">
        <div class="du-workload-modal-summary">
          <a-tag size="small" :color="healthColor(displayHealth)">
            {{ healthLabel(displayHealth) }}
          </a-tag>
          <a-tag size="small" :color="deployUnitPhaseColor(basic.phase || 'pending')">
            {{ deployUnitPhaseLabel(basic.phase || 'pending') }}
          </a-tag>
          <span class="is-muted">
            就绪 {{ runtime?.ready_count ?? 0 }}/{{ runtime?.desired_count ?? 0 }}
          </span>
        </div>

        <a-alert
          v-if="primaryAlert"
          :type="primaryAlert.type"
          class="du-workload-modal-alert"
          :title="primaryAlert.title"
        >
          {{ primaryAlert.message }}
        </a-alert>

        <a-tabs v-if="issueList.length || conditions.length" type="rounded" size="small">
          <a-tab-pane
            v-if="issueList.length"
            :key="'issues'"
            :title="`问题与事件 (${issueList.length})`"
          >
            <ul class="du-workload-issue-list">
              <li
                v-for="(item, idx) in issueList"
                :key="`${item.category}-${idx}`"
                :class="`is-${item.level || 'warn'}`"
              >
                <span v-if="item.category" class="du-workload-issue-src">
                  {{ issueCategoryLabel(item.category) }}
                </span>
                {{ item.message }}
              </li>
            </ul>
          </a-tab-pane>
          <a-tab-pane
            v-if="conditions.length"
            :key="'conditions'"
            :title="`运行条件 (${conditions.length})`"
          >
            <a-table
              :columns="conditionColumns"
              :data="conditions"
              :pagination="false"
              size="small"
              row-key="type"
            >
              <template #type="{ record }">
                {{ conditionTypeLabel(record.type) }}
              </template>
              <template #status="{ record }">
                <a-tag size="small" :color="record.status === 'True' ? 'green' : 'orangered'">
                  {{ record.status }}
                </a-tag>
              </template>
            </a-table>
          </a-tab-pane>
        </a-tabs>

        <p v-else-if="basic.phase_message" class="du-workload-phase-msg is-muted">
          平台说明：{{ basic.phase_message }}
        </p>
        <a-empty v-else description="暂无问题或运行事件" />
      </template>
    </a-modal>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  IconArchive,
  IconBook,
  IconCloud,
  IconLink,
  IconLocation,
  IconSend,
} from '@arco-design/web-vue/es/icon'
import WorkloadOverviewFact from '@/components/deploy-workload-config/shared/WorkloadOverviewFact.vue'
import WorkloadReadinessRing from '@/components/deploy-workload-config/shared/WorkloadReadinessRing.vue'
import DeployUnitWorkloadOverviewSkeleton from '@/components/DeployUnitWorkloadOverviewSkeleton.vue'
import PermAction from '@/components/PermAction.vue'
import {
  deployUnitHealthColor,
  deployUnitHealthLabel,
  deployUnitLastReleaseColor,
  deployUnitLastReleaseLabel,
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitSlotRoleLabel,
  ensureDeployUnitCatalog,
} from '@/utils/deployUnit'

const props = defineProps({
  observe: { type: Object, default: null },
  unit: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  trafficWeightText: { type: String, default: '' },
  showScale: { type: Boolean, default: false },
  scaleBlockReason: { type: String, default: '' },
  rollbackBlockReason: { type: String, default: '' },
  notReadyInstanceId: { type: String, default: '' },
})

defineEmits(['scale', 'open-unhealthy-logs'])

const router = useRouter()
const detailVisible = ref(false)

const basic = computed(() => props.observe?.basic || null)
const runtime = computed(() => props.observe?.runtime || null)
const conditions = computed(() => props.observe?.conditions || [])
const issueList = computed(() => props.observe?.issues || [])

const lastRelease = computed(() => props.unit?.last_release || null)
const access = computed(() => props.unit?.access || null)

const lastReleaseLabel = computed(() =>
  deployUnitLastReleaseLabel(lastRelease.value?.outcome),
)

const lastReleaseColor = computed(() =>
  deployUnitLastReleaseColor(lastRelease.value?.outcome),
)

const lastReleaseReason = computed(() => String(lastRelease.value?.reason || '').trim())
const lastReleaseSessionId = computed(() => lastRelease.value?.release_session_id || '')
const lastReleaseDeployId = computed(() => lastRelease.value?.service_deploy_id || '')
const lastReleaseReleaseId = computed(() => lastRelease.value?.application_release_id || '')
const accessUrl = computed(() => access.value?.url || '')
const accessNotApplicable = computed(() => access.value?.blocker === 'not_applicable')
const accessNeedsGateway = computed(
  () =>
    access.value?.blocker === 'gateway_missing' || access.value?.blocker === 'exposure_off',
)

const showTrafficTag = computed(
  () => Boolean(props.unit?.traffic_binding) || Boolean(props.unit?.lane_id),
)
const isServingTraffic = computed(() => Boolean(props.unit?.traffic_binding?.is_active))
const peerSibling = computed(() => {
  const self = String(props.unit?.id || '')
  const list = (props.unit?.lane_integrity?.siblings || []).filter((s) => s?.id && s.id !== self)
  if (list.length === 1) return list[0]
  return null
})
const peerUnitId = computed(() => {
  if (peerSibling.value?.id) return peerSibling.value.id
  const self = String(props.unit?.id || '')
  const ids = (props.unit?.lane_integrity?.sibling_ids || []).filter((id) => id && id !== self)
  return ids.length === 1 ? ids[0] : ''
})
const servingLine = computed(() => {
  if (!showTrafficTag.value) return ''
  const peer = peerSibling.value
  const peerName = String(peer?.name || '').trim()
  const peerRole = deployUnitSlotRoleLabel(peer?.slot_role)
  const peerLabel = peerName
    ? peerRole && peerRole !== '-'
      ? `${peerName}（${peerRole}）`
      : peerName
    : ''
  if (isServingTraffic.value) {
    return peerLabel ? `本槽承接 · 对端 ${peerLabel}` : '本槽承接流量'
  }
  if (peer?.is_active && peerLabel) return `当前由 ${peerLabel} 承接`
  return peerLabel ? `本槽未承接 · 对端 ${peerLabel}` : '本槽未承接'
})
const trafficWeightText = computed(() => String(props.trafficWeightText || '').trim())
const gatewayFacilityId = computed(
  () =>
    String(
      props.unit?.traffic_binding?.gateway_facility_ref ||
        props.unit?.access?.gateway_facility_id ||
        '',
    ).trim(),
)
const showUnhealthyLogs = computed(() => {
  const h = displayHealth.value
  if (h === 'degraded' || h === 'failed') return true
  const rt = runtime.value
  if (rt && Number(rt.desired_count) > 0 && Number(rt.ready_count) < Number(rt.desired_count)) {
    return true
  }
  const u = props.unit
  if (u && Number(u.desired_replicas) > 0 && Number(u.ready_replicas) < Number(u.desired_replicas)) {
    return true
  }
  return issueList.value.some((i) => i?.level === 'error')
})

const goAddGateway = () => {
  const envId = props.unit?.environment_id
  router.push({
    name: 'GatewayCreate',
    query: envId ? { environment_id: envId } : {},
  })
}

const goGateway = () => {
  if (!gatewayFacilityId.value) return
  router.push({
    name: 'GatewayDetail',
    params: { id: gatewayFacilityId.value },
    query: { tab: 'metrics' },
  })
}

const goPeer = () => {
  if (!peerUnitId.value) return
  router.push({ name: 'DeployUnitDetail', params: { id: peerUnitId.value } })
}

const goLastRelease = () => {
  if (lastReleaseReleaseId.value) {
    router.push({ name: 'ApplicationReleaseDetail', params: { id: lastReleaseReleaseId.value } })
    return
  }
  if (lastReleaseSessionId.value) {
    router.push({ name: 'ReleaseSessionDetail', params: { id: lastReleaseSessionId.value } })
    return
  }
  if (lastReleaseDeployId.value) {
    router.push({ name: 'ServiceDeployDetail', params: { id: lastReleaseDeployId.value } })
  }
}

const goRollbackPrevious = () => {
  const id = String(props.unit?.id || '').trim()
  if (!id) return
  router.push({ name: 'DeployUnitRollback', params: { id }, query: { focus: 'previous' } })
}

onMounted(() => {
  ensureDeployUnitCatalog()
})

const diagnosticCount = computed(() => issueList.value.length + conditions.value.length)
const hasDiagnostics = computed(() => diagnosticCount.value > 0)

const packageText = computed(() => {
  const pkg = runtime.value?.package_ref
  if (pkg) return pkg
  return line2Package.value || '-'
})

const artifactText = computed(() => {
  const ref = basic.value?.artifact_ref
  const tag = basic.value?.artifact_tag
  if (!ref && !tag) return '-'
  return `${ref || '-'}:${tag || '-'}`
})

const line2Package = computed(() => {
  const pkg = runtime.value?.package_ref
  if (pkg) return pkg
  const ref = basic.value?.artifact_ref
  const tag = basic.value?.artifact_tag
  if (!ref && !tag) return ''
  if (ref && tag) return `${ref}:${tag}`
  return ref || tag || ''
})

const displayHealth = computed(() => {
  const phase = basic.value?.phase
  const rt = runtime.value
  if (phase === 'pending' && (!rt || !rt.present)) return 'absent'
  return rt?.health || 'unknown'
})

const healthLabel = (health) => deployUnitHealthLabel(health)

const healthColor = (health) => deployUnitHealthColor(health)

const issueCategoryLabel = (cat) => {
  const map = {
    rollout: '发布',
    scheduling: '调度',
    capacity: '容量',
    runtime: '运行时',
    config: '配置',
    network: '网络',
    unknown: '其他',
  }
  return map[cat] || cat || '其他'
}

const conditionTypeLabel = (type) => {
  const map = {
    available: '可用性',
    progressing: '发布进度',
    replica_failure: '副本异常',
  }
  return map[type] || type
}

const primaryAlert = computed(() => {
  const rt = runtime.value
  const b = basic.value
  if (!rt) return null

  const err = issueList.value.find((i) => i.level === 'error')
  if (err) {
    return { type: 'error', title: '运行面异常', message: err.message }
  }
  if (!rt.present && b?.phase !== 'released' && b?.phase !== 'pending') {
    return {
      type: 'warning',
      title: '目标工作负载不存在',
      message: rt.summary || '目标侧未找到对应工作负载，请检查部署记录或同步状态',
    }
  }
  if (rt.rollout_failed) {
    return {
      type: 'error',
      title: '发布失败',
      message: rt.summary || b?.phase_message || '工作负载发布未完成',
    }
  }
  const summary = (rt.summary || '').trim()
  if (summary && !rt.rollout_complete && rt.health === 'progressing') {
    return { type: 'info', title: '发布进行中', message: summary }
  }
  if (rt.health === 'degraded') {
    return { type: 'warning', title: '运行降级', message: summary || '部分副本未就绪' }
  }
  if (b?.phase_message && !summary) {
    return { type: 'info', title: '运行说明', message: b.phase_message }
  }
  if (summary) {
    return { type: 'success', title: '运行摘要', message: summary }
  }
  return null
})

const statusLine = computed(() => {
  const alert = primaryAlert.value
  if (alert) {
    const toneMap = { error: 'error', warning: 'warn', info: 'info', success: 'ok' }
    return {
      tone: toneMap[alert.type] || 'info',
      message: alert.message,
    }
  }
  const rt = runtime.value
  if (rt?.summary) {
    return { tone: rt.health === 'healthy' ? 'ok' : 'info', message: rt.summary }
  }
  if (basic.value?.phase_message) {
    return { tone: 'info', message: basic.value.phase_message }
  }
  return null
})

const l3Fallback = computed(() => {
  const phase = basic.value?.phase
  if (phase === 'pending' || phase === 'released') {
    return '尚未部署到运行环境'
  }
  if (runtime.value?.health === 'healthy' && !statusLine.value) {
    return '运行正常'
  }
  return '暂无状态摘要'
})

const conditionColumns = [
  { title: '条件', slotName: 'type', width: 120 },
  { title: '状态', slotName: 'status', width: 88 },
  { title: '原因', dataIndex: 'reason', width: 160, ellipsis: true },
  { title: '说明', dataIndex: 'message', ellipsis: true, tooltip: true },
]
</script>

<style scoped>
.du-workload-card {
  position: relative;
  width: 100%;
  box-sizing: border-box;
  margin-bottom: 0;
  padding: 16px 20px;
}

.du-workload-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  width: 100%;
}

.du-workload-hero {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border-2);
}

.du-workload-hero-main {
  flex: 1;
  min-width: 0;
}

.du-workload-hero-aside {
  display: flex;
  flex-shrink: 0;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.du-workload-facts {
  width: 100%;
}

.du-workload-facts-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px 12px;
  width: 100%;
}

.du-workload-facts-grid :deep(.dwc-overview-fact.is-wide) {
  grid-column: 1 / -1;
}

.du-workload-facts-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.du-workload-facts-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.du-workload-diag-btn {
  flex-shrink: 0;
}

.du-workload-line {
  margin: 0;
}

.du-workload-l1 {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.du-workload-l2 {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.du-workload-l3 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  padding: 0;
  font-size: 12px;
  line-height: 1.45;
  min-height: 20px;
}

.du-workload-l3.is-error .du-workload-status-text {
  color: rgb(var(--red-6));
}

.du-workload-l3.is-warn .du-workload-status-text {
  color: rgb(var(--orange-7));
}

.du-cd-handover {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  font-size: 12px;
}

.du-cd-reason {
  color: var(--color-text-2);
  max-width: 360px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.du-cd-url,
.du-cd-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}

.du-cd-url:hover,
.du-cd-link:hover {
  text-decoration: underline;
}

.du-cd-link.is-disabled {
  color: var(--color-text-3);
  cursor: not-allowed;
  text-decoration: none;
}

.du-cd-link.is-disabled:hover {
  text-decoration: none;
}

.du-workload-card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.du-workload-replica {
  font-size: 12px;
  color: var(--color-text-3);
}

.du-workload-replica strong {
  color: var(--color-text-1);
  font-weight: 600;
}

.du-workload-dot {
  margin: 0 4px;
  opacity: 0.5;
}

.du-workload-package {
  max-width: min(480px, 100%);
  display: inline-block;
  vertical-align: bottom;
  overflow: hidden;
  text-overflow: ellipsis;
}

.du-workload-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.du-workload-status-text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-2);
}

.du-workload-detail-link {
  flex-shrink: 0;
  padding: 0 4px;
  height: auto;
}

.du-workload-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 16px;
  height: 16px;
  margin-left: 4px;
  padding: 0 4px;
  border-radius: 8px;
  font-size: 11px;
  line-height: 1;
  color: #fff;
  background: rgb(var(--red-6));
}

.du-workload-loading,
.du-workload-empty {
  margin-top: 8px;
}

.du-workload-refresh-mask {
  position: absolute;
  inset: 0;
  background: rgba(255, 255, 255, 0.45);
  pointer-events: none;
}

.du-workload-modal-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.du-workload-modal-alert {
  margin-bottom: 12px;
}

.du-workload-modal-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 16px;
  margin-bottom: 16px;
}

.du-workload-modal-field.is-wide {
  grid-column: 1 / -1;
}

.du-workload-label {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 2px;
}

.du-workload-value {
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
}

.du-workload-issue-list {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.du-workload-issue-list li {
  margin-bottom: 6px;
}

.du-workload-issue-list li.is-error {
  color: rgb(var(--red-6));
}

.du-workload-issue-src {
  display: inline-block;
  margin-right: 6px;
  padding: 0 6px;
  border-radius: 2px;
  background: var(--color-fill-2);
  color: var(--color-text-3);
  font-size: 11px;
}

.du-workload-phase-msg,
.du-workload-modal-foot {
  margin: 12px 0 0;
  font-size: 12px;
  line-height: 1.5;
}

@media (max-width: 768px) {
  .du-workload-hero {
    flex-direction: column;
  }

  .du-workload-hero-aside {
    width: 100%;
    justify-content: flex-end;
  }

  .du-workload-l2 {
    white-space: normal;
  }

  .du-workload-facts-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 480px) {
  .du-workload-facts-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
