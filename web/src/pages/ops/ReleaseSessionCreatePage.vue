<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">新建发布会话</h1>
            <a-tag color="purple" size="medium">人工发布工作台</a-tag>
          </div>
          <p class="detail-hero-desc">{{ RELEASE_SESSION_SCOPE }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction
            code="mdeploy.release:write"
            :disabled="!!createBlockReason"
            :block-reason="createBlockReason"
          >
            <template #default="{ disabled }">
              <a-button
                type="primary"
                :loading="submitting"
                :disabled="disabled"
                @click="handleSubmit"
              >
                创建会话
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="wizard-layout">
          <div class="form-card page-panel wizard-form">
            <a-form ref="formRef" :model="form" layout="vertical" class="deploy-unit-form">
              <a-alert type="info" class="wizard-tip" :show-icon="true">
                {{ RELEASE_SESSION_TOOLTIP }} 先选定服务与部署形态，再选择匹配的会话类型；右侧展示行业对标与选型说明。
              </a-alert>

              <div class="form-section-head">
                <div class="form-section-title">1. 作用域</div>
                <p class="form-section-desc">先确定「哪个服务、在哪个环境」发布；系统将根据已有部署单元推荐会话类型。</p>
              </div>
              <div class="form-grid">
                <a-form-item
                  label="环境"
                  field="environment_id"
                  class="is-full"
                  tooltip="与部署单元、Agent、发布策略同属一个环境。"
                  :rules="[{ required: true, message: '请选择环境' }]"
                >
                  <EnvSelectField v-model="form.environment_id" placeholder="选择环境" @change="onScopeChange" />
                </a-form-item>
                <a-form-item
                  label="应用"
                  field="app_id"
                  tooltip="选择应用后加载其下服务列表。"
                  :rules="[{ required: true, message: '请选择应用' }]"
                >
                  <a-select
                    v-model="form.app_id"
                    placeholder="选择应用"
                    allow-search
                    allow-clear
                    :loading="appsLoading"
                    @change="onAppChange"
                  >
                    <a-option
                      v-for="app in apps"
                      :key="app.id"
                      :value="app.id"
                      :label="app.display_name || app.name"
                    />
                  </a-select>
                </a-form-item>
                <a-form-item
                  label="服务"
                  field="service_id"
                  tooltip="发布会话针对单个服务在某环境下的发布协调。"
                  :rules="[{ required: true, message: '请选择服务' }]"
                >
                  <a-select
                    v-model="form.service_id"
                    placeholder="先选应用"
                    allow-search
                    allow-clear
                    :loading="servicesLoading"
                    :disabled="!form.app_id"
                    @change="onScopeChange"
                  >
                    <a-option
                      v-for="svc in services"
                      :key="svc.id"
                      :value="svc.id"
                      :label="svc.display_name || svc.name"
                    />
                  </a-select>
                </a-form-item>
              </div>

              <div class="form-section-head">
                <div class="form-section-title">2. 会话类型</div>
                <p class="form-section-desc">
                  根据发布诉求选型：右侧提供「按诉求快速选型」与五种类型对照；点选左侧卡片或右侧条目查看适用场景与典型流程。
                </p>
              </div>

              <a-alert v-if="!scopeReady" type="warning" class="scope-warn" :show-icon="true">
                请先选择环境与服务，再选定会话类型。
              </a-alert>
              <a-alert
                v-else-if="recommendedTypes.length"
                type="success"
                class="scope-warn"
                :show-icon="true"
              >
                根据当前服务下 {{ scopeUnits.length }} 个部署单元，推荐：
                <strong>{{ recommendedTypeLabels }}</strong>
              </a-alert>

              <a-alert
                v-if="activeWorkbenchSession && form.session_type === 'direct'"
                type="warning"
                class="scope-warn"
                :show-icon="true"
              >
                该服务在此环境下已有进行中的直发发布会话，无法重复创建。请进入已有会话继续发布，或先办结/标记失败后再新建。
                <a-button type="text" class="active-session-link" @click="goActiveWorkbenchSession">
                  进入已有会话
                </a-button>
              </a-alert>

              <a-form-item
                field="session_type"
                class="session-type-field"
                :rules="[{ required: true, message: '请选择会话类型' }]"
              >
                <div class="session-type-grid" :class="{ 'is-disabled': !scopeReady }">
                  <button
                    v-for="opt in creatableSessionTypes"
                    :key="opt.value"
                    type="button"
                    class="session-type-card"
                    :class="{
                      'is-active': form.session_type === opt.value,
                      'is-recommended': isRecommended(opt.value),
                      'is-disabled': !scopeReady,
                    }"
                    :disabled="!scopeReady"
                    @click="selectSessionType(opt.value)"
                  >
                    <div class="session-type-card-head">
                      <span class="session-type-card-label">{{ opt.label }}</span>
                      <a-tag v-if="isRecommended(opt.value)" size="small" color="purple">推荐</a-tag>
                    </div>
                    <p v-if="opt.hint" class="session-type-card-hint">{{ opt.hint }}</p>
                    <p v-if="sessionTypeDeployUnitSummary(opt.value)" class="session-type-card-units">
                      {{ sessionTypeDeployUnitSummary(opt.value) }}
                    </p>
                    <p v-if="opt.description" class="session-type-card-desc">{{ opt.description }}</p>
                  </button>
                </div>
              </a-form-item>

              <div v-if="scopeReady && form.session_type === 'direct'" class="form-section-head">
                <div class="form-section-title">3. 关联部署单元</div>
                <p class="form-section-desc">
                  直发会话将对以下部署单元执行扩缩/部署，含无泳道标准槽与预发验证槽；点击名称可查看单元详情。
                </p>
              </div>
              <div v-if="scopeReady && form.session_type === 'direct'" class="scope-units-panel">
                <a-empty v-if="!directScopeUnits.length" description="当前服务+环境下暂无可直发的部署单元（标准槽或预发槽）">
                  <a-button type="outline" @click="goCreateDeployUnits">按发布方式创建部署单元</a-button>
                </a-empty>
                <div v-else class="scope-units-list">
                  <div v-for="u in directScopeUnits" :key="u.id" class="scope-unit-row">
                    <router-link
                      class="primary-link scope-unit-name"
                      :to="{ name: 'DeployUnitDetail', params: { id: u.id } }"
                    >
                      {{ u.name }}
                    </router-link>
                    <a-tag size="small">{{ deployUnitSlotRoleLabel(u.slot_role) || u.slot_role || '-' }}</a-tag>
                    <a-tag size="small" color="arcoblue">{{ deployUnitReleaseShapeLabel(u.release_shape) }}</a-tag>
                    <span v-if="u.platform || u.kind" class="scope-unit-meta">
                      {{ u.platform }}/{{ u.kind }}
                    </span>
                  </div>
                </div>
              </div>

              <div v-if="scopeReady && needsLane" class="form-section-head">
                <div class="form-section-title">3. 泳道</div>
                <p class="form-section-desc">绑定泳道后，会话将协调该泳道内全部部署单元。</p>
              </div>
              <div v-if="scopeReady && needsLane" class="form-grid">
                <a-form-item
                  label="泳道 ID"
                  field="lane_id"
                  class="is-full"
                  tooltip="会话内可对泳道内各槽位分别 deploy.roll，切流/调权作用于整条泳道。"
                  :rules="[{ required: true, message: '请选择泳道' }]"
                >
                  <a-select
                    v-model="form.lane_id"
                    placeholder="选择泳道"
                    allow-search
                    allow-clear
                    :loading="lanesLoading"
                    @change="onLaneChange"
                  >
                    <a-option
                      v-for="lane in filteredLaneOptions"
                      :key="lane.lane_id"
                      :value="lane.lane_id"
                      :label="laneLabel(lane)"
                    />
                  </a-select>
                  <template #extra>
                  <template v-if="filteredLaneOptions.length === 0 && !lanesLoading">
                    当前类型下无匹配泳道；
                    <a class="primary-link" href="javascript:;" @click.prevent="goCreateDeployUnits">
                      按发布方式创建部署单元
                    </a>
                    （将自动创建该类型所需的全部槽位）。
                  </template>
                    <template v-else>
                      仅列出与所选会话类型匹配的泳道。
                    </template>
                  </template>
                </a-form-item>
              </div>

              <div v-if="scopeReady" class="form-section-head">
                <div class="form-section-title">{{ otherSectionTitle }}</div>
              </div>
              <div v-if="scopeReady" class="form-grid">
                <a-form-item label="备注" field="remark" class="is-full" tooltip="可选，便于团队识别本次发布目的。">
                  <a-textarea v-model="form.remark" :auto-size="{ minRows: 2, maxRows: 4 }" allow-clear />
                </a-form-item>
              </div>
            </a-form>
          </div>

          <ReleaseSessionTypeGuideAside
            :guide="activeGuide"
            :session-type="form.session_type"
            :recommended="isRecommended(form.session_type)"
            :recommended-types="recommendedTypes"
            :scope-ready="scopeReady"
            @pick="selectSessionType"
          >
            <template v-if="selectedLane || (form.session_type === 'direct' && directScopeUnits.length)" #after-guide>
              <div class="guide-block">
                <div class="guide-block-title">
                  {{
                    form.session_type === 'direct'
                      ? `关联部署单元（${directScopeUnits.length}）`
                      : `泳道内单元（${selectedLane.units.length}）`
                  }}
                </div>
                <div class="lane-units">
                  <div
                    v-for="u in form.session_type === 'direct' ? directScopeUnits : selectedLane.units"
                    :key="u.id"
                    class="lane-unit-row"
                  >
                    <router-link
                      class="primary-link lane-unit-name"
                      :to="{ name: 'DeployUnitDetail', params: { id: u.id } }"
                    >
                      {{ u.name }}
                    </router-link>
                    <a-tag size="small">{{ deployUnitSlotRoleLabel(u.slot_role) || u.slot_role || '-' }}</a-tag>
                    <a-tag size="small" color="arcoblue">{{ deployUnitReleaseShapeLabel(u.release_shape) }}</a-tag>
                  </div>
                </div>
              </div>
            </template>
          </ReleaseSessionTypeGuideAside>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import EnvSelectField from '@/components/EnvSelectField.vue'
import ReleaseSessionTypeGuideAside from '@/components/ReleaseSessionTypeGuideAside.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabel,
  ensureDeployUnitCatalog,
} from '@/utils/deployUnit'
import {
  RELEASE_SESSION_SCOPE,
  RELEASE_SESSION_TOOLTIP,
  RELEASE_SESSION_TYPE_OPTIONS,
  ensureReleaseSessionCatalog,
  filterDirectAssociatedUnits,
  findActiveWorkbenchReleaseSession,
  getSessionTypeGuide,
  isSessionTypeRecommended,
  laneHasSlotPair,
  laneMultiSlotMode,
  recommendSessionTypes,
  releaseSessionTypeLabel,
  sessionTypeDeployUnitSummary,
  sessionTypeNeedsLane,
} from '@/utils/releaseSession'
import { releaseSessionDetailRoute } from '@/utils/releaseSessionRoutes'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ReleaseSessionList' })
const formRef = ref(null)
const submitting = ref(false)
const appsLoading = ref(false)
const servicesLoading = ref(false)
const lanesLoading = ref(false)
const apps = ref([])
const services = ref([])
const scopeUnits = ref([])
const laneOptions = ref([])
const activeWorkbenchSession = ref(null)
const checkingActiveSession = ref(false)

const form = reactive({
  session_type: '',
  app_id: undefined,
  service_id: undefined,
  environment_id: undefined,
  lane_id: '',
  remark: '',
})

const scopeReady = computed(() => !!form.service_id && !!form.environment_id)
const createBlockReason = computed(() => {
  if (checkingActiveSession.value) return '正在检查是否已有进行中的会话'
  if (form.session_type === 'direct' && activeWorkbenchSession.value) {
    return '该服务在此环境下已有进行中的直发会话，请先办结或进入现有工作台'
  }
  return ''
})
const needsLane = computed(() => sessionTypeNeedsLane(form.session_type))
const creatableSessionTypes = computed(() =>
  RELEASE_SESSION_TYPE_OPTIONS.filter((opt) => !opt.disabled),
)
const recommendedTypes = computed(() => recommendSessionTypes(scopeUnits.value))
const recommendedTypeLabels = computed(() =>
  recommendedTypes.value.map((t) => releaseSessionTypeLabel(t)).join('、'),
)
const activeGuide = computed(() =>
  form.session_type ? getSessionTypeGuide(form.session_type) : null,
)

const laneMatchesSessionType = (lane, sessionType) => {
  const units = lane?.units || []
  const shapes = new Set(units.map((u) => String(u.release_shape || '').trim()).filter(Boolean))
  const mode = laneMultiSlotMode(units)
  switch (sessionType) {
    case 'blue_green':
      return shapes.has('blue_green')
    case 'canary':
      return shapes.has('multi_slot') && mode === 'canary'
    case 'slot_rollout':
      return shapes.has('multi_slot') && mode === 'slot_rollout'
    case 'gray':
      return shapes.has('multi_slot') && laneHasSlotPair(units)
    case 'sequential':
      return units.some((u) => {
        const platform = String(u.platform || '').toLowerCase()
        const kind = String(u.kind || '').toLowerCase()
        return platform === 'vm' || kind.includes('vm') || kind.includes('instance')
      })
    default:
      return true
  }
}

const filteredLaneOptions = computed(() => {
  if (!form.session_type || form.session_type === 'direct') return []
  return laneOptions.value.filter((lane) => laneMatchesSessionType(lane, form.session_type))
})

const selectedLane = computed(
  () => filteredLaneOptions.value.find((l) => l.lane_id === form.lane_id) || null,
)

const directScopeUnits = computed(() => {
  if (form.session_type !== 'direct') return []
  return filterDirectAssociatedUnits(scopeUnits.value)
})

const otherSectionTitle = computed(() => {
  if (needsLane.value) return '4. 其他'
  if (form.session_type === 'direct') return '4. 其他'
  return '3. 其他'
})

const isRecommended = (sessionType) =>
  scopeReady.value && isSessionTypeRecommended(sessionType, scopeUnits.value)

const laneLabel = (lane) => {
  const n = lane?.units?.length || 0
  const shapes = [...new Set((lane.units || []).map((u) => deployUnitReleaseShapeLabel(u.release_shape)))]
  return `${lane.lane_id}（${n} 单元 · ${shapes.join('/') || '-'}）`
}

const selectSessionType = (type) => {
  if (!scopeReady.value) return
  form.session_type = type
  onSessionTypeChange()
}

const loadActiveWorkbenchSession = async () => {
  activeWorkbenchSession.value = null
  if (!scopeReady.value || form.session_type !== 'direct') return
  checkingActiveSession.value = true
  try {
    activeWorkbenchSession.value = await findActiveWorkbenchReleaseSession({
      serviceId: form.service_id,
      environmentId: form.environment_id,
      sessionType: 'direct',
    })
  } finally {
    checkingActiveSession.value = false
  }
}

const goActiveWorkbenchSession = () => {
  const id = activeWorkbenchSession.value?.id
  if (!id) return
  router.replace(releaseSessionDetailRoute(id))
}

watch(
  () => [form.service_id, form.environment_id, form.session_type],
  () => {
    loadActiveWorkbenchSession()
  },
)

const loadScopeUnits = async () => {
  form.lane_id = ''
  laneOptions.value = []
  scopeUnits.value = []
  if (!form.service_id || !form.environment_id) return

  lanesLoading.value = true
  try {
    const resp = await API.mdeploy.DeployUnitList({
      service_id: form.service_id,
      environment_id: form.environment_id,
      page_size: 200,
    })
    const items = resp?.items || []
    scopeUnits.value = items

    const map = new Map()
    for (const u of items) {
      const lid = String(u.lane_id || '').trim()
      if (!lid) continue
      if (!map.has(lid)) map.set(lid, { lane_id: lid, units: [] })
      map.get(lid).units.push(u)
    }
    laneOptions.value = [...map.values()].sort((a, b) => a.lane_id.localeCompare(b.lane_id))

    applyRecommendedSessionType()
    pickDefaultLane()
    await loadActiveWorkbenchSession()
  } finally {
    lanesLoading.value = false
  }
}

const applyRecommendedSessionType = () => {
  const rec = recommendSessionTypes(scopeUnits.value)
  if (rec.length === 1) {
    form.session_type = rec[0]
    return
  }
  if (rec.length > 0 && form.session_type && !rec.includes(form.session_type)) {
    form.session_type = rec[0]
    return
  }
  if (!form.session_type && rec.length > 0) {
    form.session_type = rec[0]
  }
}

const pickDefaultLane = () => {
  const lanes = filteredLaneOptions.value
  if (lanes.length === 1) {
    form.lane_id = lanes[0].lane_id
  } else if (form.lane_id && !lanes.some((l) => l.lane_id === form.lane_id)) {
    form.lane_id = ''
  }
}

const onSessionTypeChange = () => {
  if (!needsLane.value) {
    form.lane_id = ''
    return
  }
  pickDefaultLane()
}

const onAppChange = async (appId) => {
  form.service_id = undefined
  form.session_type = ''
  form.lane_id = ''
  services.value = []
  scopeUnits.value = []
  laneOptions.value = []
  if (!appId) return
  servicesLoading.value = true
  try {
    const resp = await API.flow.AppServiceList(appId, { page_size: 200, page_number: 1 })
    services.value = resp?.items || []
  } finally {
    servicesLoading.value = false
  }
}

const onScopeChange = () => {
  form.session_type = ''
  form.lane_id = ''
  loadScopeUnits()
}

const onLaneChange = () => {}

const goCreateDeployUnits = () => {
  const sessionType = form.session_type
  const routeName = sessionType === 'sequential' ? 'DeployUnitCreateVm' : 'DeployUnitCreateK8s'
  router.push({
    name: routeName,
    query: sessionType ? { session_type: sessionType } : {},
  })
}

const handleSubmit = async () => {
  if (submitting.value) return
  const err = await formRef.value?.validate?.()
  if (err) return
  if (!form.service_id || !form.environment_id) {
    Message.warning('请完善作用域')
    return
  }
  if (!form.session_type) {
    Message.warning('请选择会话类型')
    return
  }
  if (needsLane.value && !form.lane_id) {
    Message.warning('请选择泳道')
    return
  }
  if (form.session_type === 'direct' && activeWorkbenchSession.value?.id) {
    Message.warning('已有进行中的发布会话')
    await router.replace(releaseSessionDetailRoute(activeWorkbenchSession.value.id))
    return
  }
  submitting.value = true
  try {
    const created = await API.mdeploy.CreateReleaseSession({
      session_type: form.session_type,
      service_id: form.service_id,
      environment_id: form.environment_id,
      lane_id: needsLane.value ? form.lane_id : undefined,
      remark: form.remark || undefined,
    })
    const id = created?.id
    if (!id) {
      Message.error('创建成功但未返回会话 ID')
      return
    }
    await router.replace(releaseSessionDetailRoute(id))
    Message.success('发布会话已创建')
  } catch (e) {
    const msg = String(e?.message || '')
    if (/already has an active|active direct release session/i.test(msg)) {
      await loadActiveWorkbenchSession()
      if (activeWorkbenchSession.value?.id) {
        Message.warning('已有进行中的发布会话，正在跳转…')
        await router.replace(releaseSessionDetailRoute(activeWorkbenchSession.value.id))
        return
      }
    }
    Message.error(msg || '创建失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([ensureReleaseSessionCatalog(true), ensureDeployUnitCatalog()])
  appsLoading.value = true
  try {
    const resp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    apps.value = resp?.items || []
  } finally {
    appsLoading.value = false
  }

  // 深链预填：来自应用「发布」Tab 等
  const q = route.query || {}
  const appId = String(q.application_id || q.app_id || '').trim()
  const envId = String(q.environment_id || '').trim()
  const serviceId = String(q.service_id || '').trim()
  if (envId) form.environment_id = envId
  if (appId) {
    form.app_id = appId
    await onAppChange(appId)
    if (serviceId && services.value.some((s) => s.id === serviceId)) {
      form.service_id = serviceId
    }
  }
  if (form.service_id && form.environment_id) {
    await loadScopeUnits()
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.active-session-link {
  margin-left: 8px;
  padding: 0;
  height: auto;
}

.wizard-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 380px;
  gap: 20px;
  align-items: start;
  width: 100%;
}

.wizard-form {
  min-width: 0;
}

.wizard-tip {
  margin-bottom: 20px;
  font-size: 13px;
  line-height: 1.6;
}

.scope-warn {
  margin-bottom: 16px;
  font-size: 13px;
}

.form-section-head {
  margin: 24px 0 12px;
}
.form-section-head:first-child {
  margin-top: 0;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.form-section-desc {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.session-type-field :deep(.arco-form-item-label-col) {
  display: none;
}

.session-type-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  width: 100%;
}

.session-type-grid.is-disabled {
  opacity: 0.55;
}

.session-type-card {
  display: block;
  width: 100%;
  padding: 14px 16px;
  text-align: left;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.session-type-card:hover:not(:disabled) {
  border-color: rgb(var(--primary-6));
}

.session-type-card.is-active {
  border-color: rgb(var(--primary-6));
  box-shadow: 0 0 0 1px rgb(var(--primary-6));
  background: var(--color-fill-1);
}

.session-type-card.is-recommended:not(.is-active) {
  border-color: rgb(var(--purple-6));
}

.session-type-card:disabled {
  cursor: not-allowed;
}

.session-type-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.session-type-card-label {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.session-type-card-hint {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.session-type-card-units {
  margin: 6px 0 0;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.5;
  color: rgb(var(--purple-6));
}

.session-type-card-desc {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.lane-units {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.scope-units-panel {
  margin-bottom: 8px;
}

.scope-units-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.scope-unit-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.scope-unit-name {
  flex: 1;
  min-width: 0;
  font-size: 14px;
  font-weight: 600;
  word-break: break-all;
}

.scope-unit-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

.lane-unit-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.lane-unit-name {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  font-weight: 600;
  word-break: break-all;
  text-decoration: none;
}

.guide-block {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px dashed var(--color-border-2);
}

.guide-block-title {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

@media (max-width: 1100px) {
  .wizard-layout {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 900px) {
  .form-grid,
  .session-type-grid {
    grid-template-columns: 1fr;
  }
}
</style>
