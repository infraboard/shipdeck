<template>
  <div class="app-release-overview">
    <DetailTabOverviewShell
      title="发布就绪"
      subtitle="形态在部署单元；先看本表是否就绪，再发起发布。"
    >
      <template #actions>
        <a-space>
          <a-button size="medium" :loading="loading" @click="reload">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
          <a-dropdown v-if="showTestDirect" trigger="click" position="br">
            <a-button size="medium" class="actions-more-trigger" title="更多">
              <template #icon><icon-more-vertical /></template>
            </a-button>
            <template #content>
              <a-doption :disabled="!applicationId" @click="goCreateSession()">
                测试直发
              </a-doption>
            </template>
          </a-dropdown>
          <a-tooltip v-if="startDisabledReason" :content="startDisabledReason">
            <span class="disabled-btn-wrap">
              <a-button type="primary" size="medium" disabled>
                <template #icon><icon-plus /></template>
                发起发布
              </a-button>
            </span>
          </a-tooltip>
          <a-button v-else type="primary" size="medium" @click="goCreateRelease">
            <template #icon><icon-plus /></template>
            发起发布
          </a-button>
        </a-space>
      </template>
      <template #metrics>
        <DetailTabMetricChip label="就绪对数" :value="readyPairCount" highlight>
          <template #icon><icon-check-circle /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="缺单元" :value="missingUnitCount">
          <template #icon><icon-exclamation-circle /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="泳道不完整" :value="laneIncompleteCount">
          <template #icon><icon-swap /></template>
        </DetailTabMetricChip>
        <DetailTabStatusPanel label="阻塞">
          <span v-if="worstBlockerText">{{ worstBlockerText }}</span>
          <a-tag v-else size="small" color="green">可以发起发布</a-tag>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <section class="detail-block">
      <h3 class="detail-block-title">服务 × 环境</h3>
      <a-spin :loading="loading" class="release-spin">
        <a-empty v-if="!rows.length && !loading" :description="emptyDesc" />
        <a-table
          v-else
          :columns="columns"
          :data="rows"
          :pagination="false"
          row-key="row_key"
          :table-layout-fixed="true"
          size="small"
        >
          <template #env="{ record }">
            <div class="name-cell">
              <span class="primary-text">{{ record.env_display || record.env_name }}</span>
              <span class="muted-text">{{ record.env_type }} · {{ record.env_name }}</span>
            </div>
          </template>
          <template #service="{ record }">
            <div class="name-cell">
              <span class="primary-text">{{ record.service_display || record.service_name }}</span>
              <span v-if="record.service_display !== record.service_name" class="muted-text">
                {{ record.service_name }}
              </span>
            </div>
          </template>
          <template #shape="{ record }">
            <a
              v-if="!record.shape_label"
              class="primary-link"
              href="javascript:;"
              @click.prevent="goDeployUnitOrWizard(record)"
            >
              未配置
            </a>
            <span v-else>{{ record.shape_label }}</span>
            <span v-if="record.rollout_label" class="muted-text">{{ record.rollout_label }}</span>
          </template>
          <template #lane="{ record }">
            <a-tag v-if="record.lane_ok === true" size="small" color="green">成对</a-tag>
            <a
              v-else-if="record.lane_ok === false"
              class="primary-link"
              href="javascript:;"
              @click.prevent="goCompleteLaneFromHub(record)"
            >
              {{ record.shape === 'blue_green' ? '缺槽，去补蓝绿对端' : '缺槽，去补对端' }}
            </a>
            <span v-else class="is-muted">-</span>
          </template>
          <template #artifact="{ record }">
            <div v-if="record.artifact_id" class="name-cell">
              <a class="primary-link" href="javascript:;" @click.prevent="goArtifact(record)">
                {{ record.artifact_tag || shortDigest(record.artifact_digest) }}
              </a>
              <span class="muted-text">{{ shortDigest(record.artifact_digest) }}</span>
            </div>
            <span v-else class="is-muted">无可用制品</span>
          </template>
          <template #blocker="{ record }">
            <a-tag v-if="record.blocker_label" size="small" color="orangered">
              {{ record.blocker_label }}
            </a-tag>
            <a-tag v-else-if="record.warning_label" size="small" color="orange">
              {{ record.warning_label }}
            </a-tag>
            <a-tag v-else size="small" color="green">就绪</a-tag>
          </template>
          <template #actions="{ record }">
            <a-space :size="4">
              <a-tooltip v-if="record.unit_cta_reason" :content="record.unit_cta_reason">
                <span class="disabled-btn-wrap">
                  <a-button type="text" size="small" @click="goDeployUnitOrWizard(record)">
                    {{ hubUnitCtaLabel(record) }}
                  </a-button>
                </span>
              </a-tooltip>
              <a-button v-else type="text" size="small" @click="goDeployUnitOrWizard(record)">
                {{ hubUnitCtaLabel(record) }}
              </a-button>
              <a-button type="text" size="small" @click="goArtifactsFiltered(record)">
                制品
              </a-button>
            </a-space>
          </template>
        </a-table>
      </a-spin>
    </section>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  IconCheckCircle,
  IconExclamationCircle,
  IconMoreVertical,
  IconPlus,
  IconRefresh,
  IconSwap,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  applicationReleaseCdBlockerHint,
  applicationReleaseCdBlockerLabel,
  applicationReleaseOpenBlockReason,
  applicationReleaseOpenBlockers,
  ensureApplicationReleaseCatalog,
} from '@/utils/applicationRelease'
import { deployUnitReleaseShapeLabel, ensureDeployUnitCatalog } from '@/utils/deployUnit'
import { shortDigest } from '@/utils/artifact'

const props = defineProps({
  applicationId: { type: String, required: true },
  services: { type: Array, default: () => [] },
})

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const rows = ref([])
const visibleEnvs = ref([])

const columns = [
  { title: '环境', slotName: 'env', width: 168 },
  { title: '服务', slotName: 'service', width: 148 },
  { title: '形态 / 放量', slotName: 'shape', width: 140 },
  { title: '泳道', slotName: 'lane', width: 80, align: 'center' },
  { title: '最新制品', slotName: 'artifact' },
  { title: '阻塞', slotName: 'blocker', width: 120 },
  { title: '操作', slotName: 'actions', width: 168, align: 'center' },
]

/** `?env=` / `?service=` 允许 Id 或编码/名称，避免把 name 当 UUID 传给 cd-readiness。 */
const resolveEnvId = (raw) => {
  const v = String(raw || '').trim()
  if (!v) return ''
  const hit = visibleEnvs.value.find((e) => e.id === v || e.name === v)
  return hit?.id || ''
}

const resolveServiceId = (raw) => {
  const v = String(raw || '').trim()
  if (!v) return ''
  const hit = (props.services || []).find((s) => s.id === v || s.name === v)
  return hit?.id || ''
}

const emptyDesc = computed(() => {
  if (!(props.services || []).length) return '请先添加服务，再查看发布就绪情况'
  if (!visibleEnvs.value.length) return '暂无发版可见环境'
  const filterEnv = String(route.query.env || '').trim()
  if (filterEnv && !resolveEnvId(filterEnv)) return `找不到可见环境「${filterEnv}」`
  return '暂无就绪数据'
})

const missingUnitCount = computed(
  () => rows.value.filter((r) => (r.blockers || []).some((b) => b.code === 'missing_unit')).length,
)
const laneIncompleteCount = computed(
  () => rows.value.filter((r) => (r.blockers || []).some((b) => b.code === 'lane_incomplete')).length,
)
const readyPairCount = computed(
  () => rows.value.filter((r) => !applicationReleaseOpenBlockers(r).length).length,
)

const worstBlockerText = computed(() => {
  for (const r of rows.value) {
    const reason = applicationReleaseOpenBlockReason(r)
    if (reason) return reason
  }
  return ''
})

const isProdLikeEnv = (env) => {
  const t = String(env?.env_type || '').toLowerCase()
  return (
    !!env?.require_approval ||
    t === 'prod' ||
    t === 'production' ||
    t === 'pre' ||
    t === 'staging'
  )
}

/** 生产/门禁环境不展示「测试直发」；开发/测试仍放在更多里。 */
const showTestDirect = computed(() => {
  const filterEnv = resolveEnvId(route.query.env)
  const list = filterEnv
    ? visibleEnvs.value.filter((e) => e.id === filterEnv)
    : visibleEnvs.value
  if (!list.length) return true
  return !list.every(isProdLikeEnv)
})

const startDisabledReason = computed(() => {
  if (!(props.services || []).length) return '请先添加服务'
  if (!props.applicationId) return '缺少应用 ID'
  if (!visibleEnvs.value.length) return '暂无发版可见环境'
  const filterEnv = resolveEnvId(route.query.env)
  const scoped = filterEnv ? rows.value.filter((r) => r.env_id === filterEnv) : rows.value
  if (scoped.length && scoped.every((r) => (r.blockers || []).some((b) => b.code === 'missing_unit'))) {
    return '所选环境全部缺少部署单元，请先去补单元'
  }
  return ''
})

const svcMeta = (id) => {
  const svc = (props.services || []).find((s) => s.id === id)
  return {
    service_name: svc?.name || id,
    service_display: svc?.display_name || svc?.name || id,
  }
}

const envMeta = (id) => {
  const env = visibleEnvs.value.find((e) => e.id === id)
  return {
    env_name: env?.name || id,
    env_display: env?.display_name || env?.name || id,
    env_type: env?.env_type || '-',
  }
}

const rolloutLabel = (types) => {
  const t = (types || [])[0]
  if (t === 'canary') return '金丝雀'
  if (t === 'gray') return '灰度'
  if (t === 'blue_green') return '蓝绿'
  if (t === 'direct') return '直发'
  if (t === 'sequential') return '逐台'
  return ''
}

const reload = async () => {
  loading.value = true
  rows.value = []
  try {
    await Promise.all([ensureApplicationReleaseCatalog(), ensureDeployUnitCatalog()])
    const services = (props.services || []).filter((s) => s?.id)
    if (!services.length) return

    const envResp = await API.mdeploy.ApplicationReleaseVisibleEnvironments()
    visibleEnvs.value = envResp?.items || []
    if (!visibleEnvs.value.length) return

    const filterEnv = resolveEnvId(route.query.env)
    const filterSvc = resolveServiceId(route.query.service)
    const readyResp = await API.mdeploy.ApplicationReleaseCDReadiness({
      application_id: props.applicationId,
      environment_id: filterEnv || undefined,
      service_id: filterSvc || undefined,
    })
    const items = readyResp?.items || []
    rows.value = items.map((it) => {
      const unit = (it.units || [])[0]
      const openBlocks = applicationReleaseOpenBlockers(it)
      const firstBlock = openBlocks[0]
      const warn = (it.warnings || [])[0]
      const em = envMeta(it.environment_id)
      const sm = svcMeta(it.service_id)
      const art = it.latest_artifact || {}
      return {
        ...it,
        row_key: `${it.environment_id}:${it.service_id}`,
        env_id: it.environment_id,
        ...em,
        service_id: it.service_id,
        ...sm,
        deploy_unit_id: unit?.id || '',
        deploy_unit_name: unit?.name || '',
        shape: unit?.shape || '',
        shape_label: unit?.shape ? deployUnitReleaseShapeLabel(unit.shape) : '',
        rollout_label: rolloutLabel(it.allowed_session_types),
        lane_ok: unit && unit.shape && unit.shape !== 'single' ? !!unit.integrity : null,
        lane_incomplete: openBlocks.some((b) => b.code === 'lane_incomplete'),
        missing_unit: openBlocks.some((b) => b.code === 'missing_unit'),
        lane_id: unit?.lane || '',
        missing_slot: inferMissingSlot(it.units, unit?.shape),
        session_type: (it.allowed_session_types || [])[0] || sessionTypeFromShape(unit?.shape),
        artifact_id: art.id || '',
        artifact_tag: art.tag || '',
        artifact_digest: art.digest || '',
        blocker_label: firstBlock ? applicationReleaseCdBlockerLabel(firstBlock.code) : '',
        warning_label: warn ? applicationReleaseCdBlockerLabel(warn.code) : '',
        unit_cta_reason: firstBlock ? applicationReleaseCdBlockerHint(firstBlock.code) : '',
      }
    })
  } finally {
    loading.value = false
  }
}

const goArtifact = (record) => {
  router.push({ name: 'AppArtifactDetail', params: { id: record.artifact_id } })
}

const goArtifactsFiltered = (record) => {
  router.push({
    name: 'AppArtifactList',
    query: {
      application_id: props.applicationId,
      service_id: record.service_id,
      environment_id: record.env_id,
    },
  })
}

const sessionTypeFromShape = (shape) => {
  if (shape === 'blue_green') return 'blue_green'
  if (shape === 'gray') return 'gray'
  if (shape === 'multi_slot') return 'slot_rollout'
  return ''
}

const inferMissingSlot = (units, shape) => {
  const have = new Set(
    (units || []).map((u) => String(u.slot || '').toLowerCase()).filter(Boolean),
  )
  let need = []
  if (shape === 'blue_green') {
    need = ['blue', 'green']
  } else if (shape === 'gray') {
    need = ['stable', 'gray']
  } else if (shape === 'multi_slot') {
    // 按已有角色判定泳道语义：金丝雀 stable+canary（不对等）；灰度滚动 slot_a+slot_b（对等）。
    need = have.has('stable') || have.has('canary') ? ['stable', 'canary'] : ['slot_a', 'slot_b']
  }
  return need.find((s) => !have.has(s)) || ''
}

const hubUnitCtaLabel = (record) => {
  if (record?.lane_incomplete) return '去补对端'
  if (record?.deploy_unit_id) return '部署单元'
  return '去补单元'
}

const goCompleteLaneFromHub = (record) => {
  const sessionType = record.session_type || sessionTypeFromShape(record.shape)
  const laneId = record.lane_id || ''
  const slot = record.missing_slot || ''
  if (!laneId || !slot) {
    if (record.deploy_unit_id) {
      router.push({ name: 'DeployUnitDetail', params: { id: record.deploy_unit_id } })
      return
    }
    goCreateUnit(record)
    return
  }
  router.push({
    name: 'DeployUnitCreateK8s',
    query: {
      session_type: sessionType || 'blue_green',
      lane_id: laneId,
      slot_role: slot,
      service_id: record.service_id || '',
      environment_id: record.env_id || '',
      app_id: props.applicationId || '',
      release_shape: record.shape || '',
    },
  })
}

const goCreateUnit = (record) => {
  router.push({
    name: 'DeployUnitCreate',
    query: {
      app_id: props.applicationId,
      service_id: record.service_id,
      environment_id: record.env_id,
    },
  })
}

const goDeployUnitOrWizard = (record) => {
  if (record.lane_incomplete) {
    goCompleteLaneFromHub(record)
    return
  }
  if (record.deploy_unit_id) {
    router.push({ name: 'DeployUnitDetail', params: { id: record.deploy_unit_id } })
    return
  }
  goCreateUnit(record)
}

const goCreateSession = (record) => {
  const q = {}
  if (record?.service_id) q.service_id = record.service_id
  if (record?.env_id) q.environment_id = record.env_id
  if (props.applicationId) q.app_id = props.applicationId
  router.push({ name: 'ReleaseSessionCreate', query: q })
}

const goCreateRelease = () => {
  router.push({
    name: 'ApplicationReleaseCreate',
    query: props.applicationId ? { application_id: props.applicationId } : undefined,
  })
}

watch(
  () => [
    props.applicationId,
    (props.services || []).map((s) => s.id).join(','),
    route.query.env,
    route.query.service,
  ],
  () => {
    reload()
  },
  { immediate: true },
)
</script>

<style scoped>
.app-release-overview {
  display: flex;
  flex-direction: column;
}
.release-spin {
  width: 100%;
}
.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.primary-text {
  color: var(--color-text-1);
}
.muted-text,
.is-muted {
  font-size: 12px;
  color: var(--color-text-3);
}
.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}
.primary-link:hover {
  text-decoration: underline;
}
.disabled-btn-wrap {
  display: inline-flex;
}
</style>
