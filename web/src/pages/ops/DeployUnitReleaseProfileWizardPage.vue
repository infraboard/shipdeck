<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ pageTitle }}</h1>
            <a-tag color="arcoblue" size="medium">新建</a-tag>
            <a-tag v-if="createPlatformLabel" color="cyan" size="medium">{{ createPlatformLabel }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            <template v-if="preReleaseSlotMode">
              只补这个服务的<strong>预发槽</strong>。预发不会打到正式槽上；建完请回到发版单刷新后再「去发布」。
            </template>
            <template v-else-if="siblingCompleteMode">
              补齐泳道对端：只创建缺少的
              <strong>{{ siblingSlotRole }}</strong>
              槽位（泳道
              <span class="mono">{{ siblingLaneId }}</span>
              ）。
            </template>
            <template v-else>
              选择发布会话类型后，一次创建该方式所需的全部部署单元；可选同时创建预发槽，后续用<strong>直发</strong>会话对准预发单元完成预发验证。
            </template>
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-tooltip v-if="createBlockReason" :content="createBlockReason">
            <span>
              <a-button type="primary" disabled>
                创建 {{ previewUnits.length }} 个单元
              </a-button>
            </span>
          </a-tooltip>
          <a-button
            v-else
            type="primary"
            :loading="submitting"
            @click="handleSubmit"
          >
            创建 {{ previewUnits.length }} 个单元
          </a-button>
        </div>
      </section>

      <div class="detail-body">
        <div class="wizard-layout">
          <div class="form-card page-panel wizard-form">
            <a-alert
              v-if="preReleaseSlotMode"
              type="warning"
              class="wizard-tip"
              show-icon
            >
              只创建预发槽。不会改已有的正式槽。勾选已预填，确认投放目标后创建即可。
            </a-alert>
            <a-alert
              v-else-if="siblingCompleteMode"
              type="warning"
              class="wizard-tip"
              show-icon
            >
              半泳道补齐模式：已锁定会话类型与泳道，仅创建缺少的
              <strong>{{ siblingSlotRole }}</strong>
              ；已有槽位不会重复创建。
            </a-alert>
            <a-form ref="formRef" :model="form" layout="vertical" class="deploy-unit-form">
              <div class="form-section-head">
                <div class="form-section-title">1. 发布会话类型</div>
                <p class="form-section-desc">
                  {{
                    siblingCompleteMode
                      ? '已从详情/列表带入，无需更改。'
                      : '选正式发布方式：直发 / 蓝绿分批 / 金丝雀 / 灰度滚动 / 逐台；「灰度白名单验证」是发布阶段（临时验证槽，不接主流量），单独选。各方式分型，不互相改写。'
                  }}
                </p>
              </div>
              <a-form-item field="session_type" :rules="[{ required: true, message: '请选择发布方式' }]">
                <div class="session-type-grid">
                  <button
                    v-for="opt in profileOptions"
                    :key="opt.sessionType"
                    type="button"
                    class="session-type-card"
                    :class="{ 'is-active': form.session_type === opt.sessionType }"
                    :disabled="siblingCompleteMode && opt.sessionType !== form.session_type"
                    @click="selectSessionType(opt.sessionType)"
                  >
                    <div class="session-type-card-head">
                      <span class="session-type-card-label">{{ opt.label }}</span>
                    </div>
                    <p v-if="opt.hint" class="session-type-card-hint">{{ opt.hint }}</p>
                    <p v-if="opt.deploySummary" class="session-type-card-units">{{ opt.deploySummary }}</p>
                  </button>
                </div>
              </a-form-item>

              <div class="form-section-head">
                <div class="form-section-title">2. 归属范围</div>
              </div>
              <div class="form-grid">
                <a-form-item
                  label="环境"
                  field="environment_id"
                  class="is-full"
                  :rules="[{ required: true, message: '请选择环境' }]"
                >
                  <EnvSelectField
                    ref="envSelectRef"
                    v-model="form.environment_id"
                    placeholder="选择环境"
                    :disabled="siblingCompleteMode"
                    @change="onEnvChange"
                  />
                </a-form-item>
                <a-form-item label="应用" field="app_id" :rules="[{ required: true, message: '请选择应用' }]">
                  <a-select
                    v-model="form.app_id"
                    placeholder="选择应用"
                    allow-search
                    :loading="appsLoading"
                    :disabled="siblingCompleteMode"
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
                <a-form-item label="服务" field="service_id" :rules="[{ required: true, message: '请选择服务' }]">
                  <a-select
                    v-model="form.service_id"
                    placeholder="先选应用"
                    allow-search
                    :disabled="siblingCompleteMode || !form.app_id"
                    :loading="servicesLoading"
                    @change="onServiceChange"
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

              <div v-if="form.session_type" class="form-section-head">
                <div class="form-section-title">3. 泳道与命名</div>
              </div>
              <div v-if="form.session_type" class="form-grid">
                <a-form-item
                  v-if="needsServingLane"
                  label="生产泳道 ID"
                  field="serving_lane_id"
                  class="is-full"
                  :rules="[{ required: true, message: '请填写泳道 ID' }]"
                >
                  <a-input
                    v-model="form.serving_lane_id"
                    placeholder="如 order-api-prod-lane"
                    allow-clear
                    :disabled="siblingCompleteMode"
                  >
                    <template #suffix>
                      <a-button
                        type="text"
                        size="mini"
                        :disabled="siblingCompleteMode || !canSuggest"
                        @click="applyServingLane"
                      >
                        自动生成
                      </a-button>
                    </template>
                  </a-input>
                </a-form-item>
                <a-form-item
                  label="名称前缀"
                  field="name_prefix"
                  class="is-full"
                  :rules="[{ required: true, message: '请填写名称前缀' }]"
                >
                  <a-input v-model="form.name_prefix" placeholder="如 order-api" allow-clear />
                </a-form-item>
                <a-form-item v-if="form.include_pre_release" label="预发泳道 ID" field="validate_lane_id" class="is-full">
                  <a-input v-model="form.validate_lane_id" placeholder="如 order-api-prod-validate" allow-clear>
                    <template #suffix>
                      <a-button type="text" size="mini" :disabled="!canSuggest" @click="applyValidateLane">
                        自动生成
                      </a-button>
                    </template>
                  </a-input>
                </a-form-item>
                <TrafficBindingFields
                  v-if="needsServingLane"
                  :model="form"
                  :environment-id="form.environment_id"
                  :app-id="form.app_id"
                  :show-backend-ref="false"
                  class="is-full"
                />
                <template v-if="sharedSlotNodeFields.length">
                  <a-form-item
                    v-for="slot in sharedSlotNodeFields"
                    :key="slot.role"
                    :label="slot.label"
                    :field="`slot_backend_refs.${slot.role}`"
                    class="is-full"
                    :tooltip="slot.tooltip"
                    :rules="[{ required: true, message: `请填写${slot.label}` }]"
                  >
                    <a-input
                      v-model="form.slot_backend_refs[slot.role]"
                      :placeholder="slot.placeholder"
                      allow-clear
                    />
                    <template #extra>{{ slot.extra }}</template>
                  </a-form-item>
                </template>
                <a-form-item label="工作负载形态" field="kind">
                  <a-select v-model="form.kind" :disabled="profileMeta?.lockPlatform">
                    <a-option v-for="opt in kindOptions" :key="opt.value" :value="opt.value" :label="opt.label" />
                  </a-select>
                </a-form-item>
              </div>

              <div v-if="form.session_type" class="form-section-head">
                <div class="form-section-title">4. 预发槽（可选）</div>
                <p class="form-section-desc">
                  勾选后将额外创建预发验证单元。预发全量验证请使用<strong>直发</strong>发布会话对准该单元。
                </p>
              </div>
              <a-form-item v-if="form.session_type">
                <a-checkbox v-model="form.include_pre_release">同时创建预发槽（pre_release）</a-checkbox>
              </a-form-item>
            </a-form>

            <div v-if="previewUnits.length" class="form-section-head unit-config-head">
              <div class="form-section-title">5. 部署单元配置（{{ previewUnits.length }}）</div>
              <p class="form-section-desc">
                每个 Tab 对应一个单元，填写投放目标、规格与暴露方式；共享的环境/服务
                <template v-if="sharedSlotNodeFields.length">与 APISIX 槽位节点</template>
                已在上方选定。
              </p>
              <div v-if="previewUnits.length > 1" class="unit-config-actions">
                <a-button type="text" size="small" @click="copyFirstUnitToOthers">将第一个单元配置复制到其余</a-button>
              </div>
            </div>

            <a-tabs
              v-if="previewUnits.length"
              v-model:active-key="activeUnitTab"
              type="line"
              class="unit-config-tabs"
              :lazy-load="false"
            >
              <a-tab-pane v-for="unit in previewUnits" :key="unit.key" :title="unitTabTitle(unit)">
                <DeployUnitConfigFields
                  v-if="unitForms[unit.key]"
                  :ref="(el) => setUnitFieldRef(unit.key, el)"
                  :model="unitForms[unit.key]"
                  :context="unitFieldContext"
                  :role-label="unit.roleLabel"
                  :kind-locked="!!profileMeta?.lockPlatform"
                  :show-backend-ref="!usesSharedSlotNodes(unit)"
                  embedded
                  @name-edit="onUnitNameEdit(unit.key)"
                />
              </a-tab-pane>
            </a-tabs>
          </div>

          <ReleaseSessionTypeGuideAside
            :guide="activeGuide"
            :session-type="form.session_type"
            :scope-ready="!!form.session_type"
          />
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DeployUnitConfigFields from '@/components/DeployUnitConfigFields.vue'
import EnvSelectField from '@/components/EnvSelectField.vue'
import ReleaseSessionTypeGuideAside from '@/components/ReleaseSessionTypeGuideAside.vue'
import TrafficBindingFields from '@/components/TrafficBindingFields.vue'
import {
  buildDeployUnitCreatePayload,
  createUnitFormFromProfileSpec,
  defaultReplicasForEnv,
  validateDeployUnitCreatePayload,
} from '@/composables/useDeployUnitFormCore'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { envBlocksDeploy } from '@/utils/environment'
import {
  DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS,
  ensureDeployUnitCatalog,
  sanitizeK8sName,
} from '@/utils/deployUnit'
import {
  buildReleaseProfileUnitSpecs,
  defaultKindForPlatform,
  releaseProfileOptionsForPlatform,
  RELEASE_PROFILE_PLATFORM_LABELS,
  suggestServingLaneId,
  suggestValidateLaneId,
} from '@/utils/deployUnitReleaseProfile'
import { ensureReleaseSessionCatalog, getSessionTypeGuide, sessionTypeNeedsLane } from '@/utils/releaseSession'

const KIND_BY_PLATFORM = {
  k8s: [
    { value: 'deployment', label: 'Deployment' },
    { value: 'statefulset', label: 'StatefulSet' },
  ],
  vm: [
    { value: 'process', label: '进程' },
    { value: 'instance_group', label: '实例组' },
    { value: 'single_host', label: '单主机' },
  ],
}

const router = useRouter()
const route = useRoute()
const { goBack } = useFootprintBack({ name: 'DeployUnitCreate' })
const formRef = ref(null)
const envSelectRef = ref(null)
const submitting = ref(false)
const appsLoading = ref(false)
const servicesLoading = ref(false)
const apps = ref([])
const services = ref([])
const selectedEnv = ref(null)
const selectedService = ref(null)
const laneTouched = ref(false)
const validateLaneTouched = ref(false)
const prefixTouched = ref(false)
const unitForms = reactive({})
const unitNameTouched = reactive({})
const unitFieldRefs = {}
const activeUnitTab = ref('')

const createPlatform = computed(() => String(route.meta.createPlatform || route.query.platform || '').trim())

const createPlatformLabel = computed(() => RELEASE_PROFILE_PLATFORM_LABELS[createPlatform.value] || '')

const platformLocked = computed(() => Boolean(createPlatform.value))

const pageTitle = computed(() => {
  if (siblingCompleteMode.value) return preReleaseSlotMode.value ? '补齐预发槽' : '补齐泳道对端单元'
  if (createPlatform.value === 'k8s') return '新建 K8s 部署单元'
  if (createPlatform.value === 'vm') return '新建虚拟机部署单元'
  return '创建部署单元'
})

const siblingLaneId = computed(() => String(route.query.lane_id || '').trim())
const siblingSlotRole = computed(() => String(route.query.slot_role || '').trim())
const preReleaseSlotMode = computed(
  () => siblingSlotRole.value === 'pre_release' || String(route.query.release_shape || '') === 'pre_release',
)
/** 详情/列表「补齐对端」：只创建缺少的一个槽位 */
const siblingCompleteMode = computed(
  () => Boolean((siblingLaneId.value && siblingSlotRole.value) || preReleaseSlotMode.value),
)

const createBlockReason = computed(() => {
  if (!form.session_type) return '请先选择发布会话类型'
  if (!previewUnits.value.length) return '请完善名称前缀与泳道，使待创建单元数大于 0'
  return ''
})

const profileOptions = computed(() => {
  if (createPlatform.value) {
    return releaseProfileOptionsForPlatform(createPlatform.value)
  }
  return releaseProfileOptionsForPlatform('k8s')
})

const form = reactive({
  session_type: '',
  environment_id: undefined,
  env_name: '',
  app_id: undefined,
  service_id: undefined,
  serving_lane_id: '',
  validate_lane_id: '',
  name_prefix: '',
  platform: 'k8s',
  kind: 'deployment',
  traffic_provider: '',
  gateway_facility_ref: '',
  /** @type {Record<string, string>} 共享槽位节点，按 slot_role 键入 */
  slot_backend_refs: {},
  include_pre_release: false,
})

const profileMeta = computed(() =>
  profileOptions.value.find((o) => o.sessionType === form.session_type),
)

const needsServingLane = computed(
  () => form.session_type && sessionTypeNeedsLane(form.session_type),
)

const isApisix = computed(() => String(form.traffic_provider || 'apisix') === 'apisix')

/** 顶部一次填写、下发到各承接槽的节点字段 */
const sharedSlotNodeFields = computed(() => {
  if (!needsServingLane.value || !isApisix.value) return []
  const extra = 'host:port，多个用逗号分隔；将写入对应槽位的 traffic_binding.backend_ref'
  let fields = []
  switch (form.session_type) {
    case 'blue_green':
      fields = [
        {
          role: 'blue',
          label: '蓝槽节点',
          placeholder: '如 10.0.1.11:8080',
          tooltip: '蓝槽 APISIX upstream 节点',
          extra,
        },
        {
          role: 'green',
          label: '绿槽节点',
          placeholder: '如 10.0.1.12:8080',
          tooltip: '绿槽 APISIX upstream 节点',
          extra,
        },
      ]
      break
    case 'slot_rollout':
      fields = [
        {
          role: 'slot_a',
          label: 'slot_a 节点',
          placeholder: '如 10.0.1.21:8080',
          tooltip: '对等槽 A 的 APISIX upstream 节点',
          extra,
        },
        {
          role: 'slot_b',
          label: 'slot_b 节点',
          placeholder: '如 10.0.1.22:8080',
          tooltip: '对等槽 B 的 APISIX upstream 节点',
          extra,
        },
      ]
      break
    case 'canary':
      fields = [
        {
          role: 'stable',
          label: 'stable 节点（主版本池）',
          placeholder: '如 10.0.1.21:8080',
          tooltip: '主版本池 stable 的 APISIX upstream 节点',
          extra,
        },
        {
          role: 'canary',
          label: 'canary 节点（金丝雀验证槽）',
          placeholder: '如 10.0.1.22:8080',
          tooltip: '金丝雀验证槽 canary 的 APISIX upstream 节点',
          extra,
        },
      ]
      break
    case 'gray':
      fields = [
        {
          role: 'gray',
          label: '灰度验证槽节点',
          placeholder: '如 10.0.1.31:8080',
          tooltip: '持久灰度档案 APISIX upstream 节点',
          extra,
        },
      ]
      break
    case 'sequential':
      fields = [
        {
          role: 'stable',
          label: '节点',
          placeholder: '如 10.0.1.11:8080',
          tooltip: '本单元 APISIX upstream 节点',
          extra,
        },
      ]
      break
    default:
      fields = []
  }
  if (siblingCompleteMode.value && siblingSlotRole.value) {
    return fields.filter((f) => f.role === siblingSlotRole.value)
  }
  return fields
})

const ensureSlotBackendRefKeys = () => {
  for (const slot of sharedSlotNodeFields.value) {
    if (!(slot.role in form.slot_backend_refs)) {
      form.slot_backend_refs[slot.role] = ''
    }
  }
}

const sharedBackendRefForRole = (slotRole) => {
  const role = String(slotRole || '').trim()
  if (!role) return ''
  return String(form.slot_backend_refs[role] || '').trim()
}

const usesSharedSlotNodes = (unit) => {
  if (!sharedSlotNodeFields.value.length) return false
  if (unit?.isPreRelease) return false
  return sharedSlotNodeFields.value.some((s) => s.role === unit?.slot_role)
}

const applySharedBackendRefsToUnits = () => {
  if (!sharedSlotNodeFields.value.length) return
  for (const spec of previewUnits.value) {
    if (!usesSharedSlotNodes(spec)) continue
    const uf = unitForms[spec.key]
    if (!uf) continue
    uf.backend_ref = sharedBackendRefForRole(spec.slot_role)
  }
}

const activeGuide = computed(() =>
  form.session_type ? getSessionTypeGuide(form.session_type) : null,
)

const kindOptions = computed(() => KIND_BY_PLATFORM[form.platform] || [])

const unitFieldContext = computed(() => ({
  environmentId: form.environment_id,
  appId: form.app_id,
  serviceId: form.service_id,
  envName: form.env_name,
  serviceMeta: {
    language: String(selectedService.value?.language || '').trim(),
    tech_stack: String(selectedService.value?.tech_stack || '').trim(),
  },
  createTypeId: createPlatform.value,
}))

const sharedUnitDefaults = () => ({
  platform: form.platform,
  kind: form.kind,
  traffic_provider: form.traffic_provider,
  gateway_facility_ref: form.gateway_facility_ref,
  defaultReplicas: defaultReplicasForEnv(selectedEnv.value),
})

const syncUnitForms = () => {
  ensureSlotBackendRefKeys()
  const units = previewUnits.value
  const keys = new Set(units.map((u) => u.key))
  for (const key of Object.keys(unitForms)) {
    if (!keys.has(key)) delete unitForms[key]
  }
  const shared = sharedUnitDefaults()
  for (const spec of units) {
    if (!unitForms[spec.key]) {
      unitForms[spec.key] = createUnitFormFromProfileSpec(spec, shared)
      unitNameTouched[spec.key] = false
    } else {
      const uf = unitForms[spec.key]
      uf.capacity_class = spec.capacity_class
      uf.release_shape = spec.release_shape
      uf.slot_role = spec.slot_role
      uf.intended_session_type = spec.intended_session_type || ''
      uf.lane_id = spec.lane_id || ''
      uf.traffic_provider = spec.traffic_binding?.provider || form.traffic_provider || ''
      uf.traffic_binding_is_active = !!spec.traffic_binding?.is_active
      uf.gateway_facility_ref = spec.traffic_binding?.gateway_facility_ref || form.gateway_facility_ref || ''
      uf.platform = shared.platform
      uf.kind = shared.kind
      if (!unitNameTouched[spec.key]) uf.name = spec.name
    }
  }
  applySharedBackendRefsToUnits()
  const tabKeys = units.map((u) => u.key)
  const qUnit = String(route.query.unit || '')
  if (qUnit && tabKeys.includes(qUnit)) activeUnitTab.value = qUnit
  else if (!tabKeys.includes(activeUnitTab.value)) activeUnitTab.value = tabKeys[0] || ''
}

const unitTabTitle = (unit) => {
  const name = unitForms[unit.key]?.name || unit.name
  return name.length > 18 ? `${name.slice(0, 16)}…` : name
}

const setUnitFieldRef = (key, el) => {
  if (el) unitFieldRefs[key] = el
  else delete unitFieldRefs[key]
}

const onUnitNameEdit = (key) => {
  unitNameTouched[key] = true
}

const ensureAllUnitsReady = async () => {
  await Promise.all(
    previewUnits.value.map(async (spec) => {
      await unitFieldRefs[spec.key]?.ensureReady?.()
    }),
  )
}

const copyFirstUnitToOthers = () => {
  const units = previewUnits.value
  if (units.length < 2) return
  const firstKey = units[0].key
  const source = unitForms[firstKey]
  if (!source) return
  const cloneFields = ['description', 'spec_profile', 'deploy_spec_id', 'target', 'workload_spec', 'exposure']
  for (let i = 1; i < units.length; i += 1) {
    const key = units[i].key
    const target = unitForms[key]
    if (!target) continue
    for (const field of cloneFields) {
      if (field === 'target' || field === 'workload_spec' || field === 'exposure') {
        target[field] = JSON.parse(JSON.stringify(source[field]))
      } else {
        target[field] = source[field]
      }
    }
    if (source.platform === 'k8s' && source.workload_spec.manifest_yaml) {
      target.workload_spec.manifest_yaml = source.workload_spec.manifest_yaml
    }
    unitFieldRefs[key]?.bootstrap?.()
  }
  Message.success('已复制第一个单元的配置')
}

const previewUnits = computed(() => {
  if (!form.session_type) return []
  const prefix = sanitizeK8sName(form.name_prefix)
  if (!prefix) return []
  let specs = buildReleaseProfileUnitSpecs({
    sessionType: form.session_type,
    namePrefix: prefix,
    servingLane: form.serving_lane_id.trim(),
    validateLane: form.validate_lane_id.trim(),
    includePreRelease: form.include_pre_release || preReleaseSlotMode.value,
    trafficProvider: form.traffic_provider,
    gatewayFacilityRef: form.gateway_facility_ref,
  })
  if (siblingCompleteMode.value && siblingSlotRole.value) {
    specs = specs.filter((s) => s.slot_role === siblingSlotRole.value)
  }
  return specs
})

watch(previewUnits, () => syncUnitForms(), { immediate: true })

watch(
  () => [form.platform, form.kind, form.traffic_provider, form.gateway_facility_ref],
  () => {
    for (const uf of Object.values(unitForms)) {
      uf.platform = form.platform
      uf.kind = form.kind
      uf.traffic_provider = form.traffic_provider
      uf.gateway_facility_ref = form.gateway_facility_ref
    }
    syncUnitForms()
  },
)

watch(
  () => form.slot_backend_refs,
  () => applySharedBackendRefsToUnits(),
  { deep: true },
)

watch(sharedSlotNodeFields, () => {
  ensureSlotBackendRefKeys()
  applySharedBackendRefsToUnits()
})

watch(activeUnitTab, (tab) => {
  const units = previewUnits.value
  if (!tab || !units.length) return
  const first = units[0]?.key
  const query = { ...route.query }
  if (!tab || tab === first) delete query.unit
  else query.unit = tab
  router.replace({ query })
})

const canSuggest = computed(() => Boolean(selectedService.value && selectedEnv.value))

const selectSessionType = (type) => {
  if (siblingCompleteMode.value && form.session_type && type !== form.session_type) return
  form.session_type = type
  const meta = profileOptions.value.find((o) => o.sessionType === type)
  if (meta) {
    form.platform = platformLocked.value ? createPlatform.value : meta.platformDefault
    form.kind = defaultKindForPlatform(form.platform, type)
  }
  if (!laneTouched.value && canSuggest.value) {
    form.serving_lane_id = suggestServingLaneId(selectedService.value, selectedEnv.value)
  }
  if (!validateLaneTouched.value && canSuggest.value) {
    form.validate_lane_id = suggestValidateLaneId(selectedService.value, selectedEnv.value)
  }
}

const basePayload = () => ({
  app_id: form.app_id,
  service_id: form.service_id,
  environment_id: form.environment_id,
  env_name: form.env_name,
})

const scrollToWizardField = async (field) => {
  await nextTick()
  if (field) formRef.value?.scrollToField?.(field)
  else {
    const root = formRef.value?.$el
    const errorItem = root?.querySelector?.('.arco-form-item-status-error')
    errorItem?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  }
}

const scrollToUnitError = async (unitKey, field) => {
  activeUnitTab.value = unitKey
  await nextTick()
  const fieldRef = unitFieldRefs[unitKey]
  if (field) await fieldRef?.scrollToField?.(field)
  else await fieldRef?.scrollToFirstError?.()
  document.querySelector('.unit-config-tabs')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const mapValidateErrToField = (message) => {
  const msg = String(message || '')
  if (msg.includes('名称')) return 'name'
  if (msg.includes('YAML')) return 'workload_spec.manifest_yaml'
  if (msg.includes('公共设施')) return 'target.facility_ref'
  if (msg.includes('调度池')) return 'target.facility_pool'
  if (msg.includes('架构')) return 'target.cpu_arch'
  if (msg.includes('规格类型')) return 'spec_profile'
  return 'name'
}

const validateAllUnits = async () => {
  for (const spec of previewUnits.value) {
    const fieldRef = unitFieldRefs[spec.key]
    if (!fieldRef?.validate) continue
    try {
      await fieldRef.validate()
    } catch {
      const unitForm = unitForms[spec.key]
      Message.warning(`${unitForm?.name || spec.roleLabel}：请完善单元配置`)
      await scrollToUnitError(spec.key)
      return false
    }
  }
  return true
}

const handleSubmit = async () => {
  try {
    await formRef.value?.validate?.()
  } catch {
    Message.warning('请完善上方表单必填项（会话类型、环境、应用、服务、名称前缀等）')
    await scrollToWizardField()
    return
  }
  if (!form.session_type) {
    Message.warning('请选择发布方式')
    return
  }
  const specs = previewUnits.value
  if (!specs.length) {
    Message.warning('请完善命名与泳道')
    return
  }
  if (needsServingLane.value && !form.serving_lane_id.trim()) {
    Message.warning('请填写生产泳道 ID')
    return
  }
  if (form.include_pre_release && !form.validate_lane_id.trim()) {
    Message.warning('请填写预发泳道 ID')
    return
  }
  if (sharedSlotNodeFields.value.length) {
    const missing = sharedSlotNodeFields.value.find(
      (s) => !String(form.slot_backend_refs[s.role] || '').trim(),
    )
    if (missing) {
      Message.warning(`请填写${missing.label}（host:port）`)
      await scrollToWizardField(`slot_backend_refs.${missing.role}`)
      return
    }
  }
  if (envBlocksDeploy(selectedEnv.value)) {
    Message.warning('当前环境不可用于新建部署')
    return
  }

  await ensureAllUnitsReady()

  const unitsOk = await validateAllUnits()
  if (!unitsOk) return

  const scope = basePayload()
  const payloads = []
  for (const spec of specs) {
    const unitForm = unitForms[spec.key]
    if (!unitForm) {
      Message.warning('请完善各单元配置')
      return
    }
    const fieldRef = unitFieldRefs[spec.key]
    const placementMode = fieldRef?.placementMode?.value ?? fieldRef?.placementMode ?? 'pool'
    const appliedSpecResources = fieldRef?.appliedSpecResources?.value ?? fieldRef?.appliedSpecResources ?? null
    const payload = buildDeployUnitCreatePayload(unitForm, {
      ...scope,
      placementMode,
      appliedSpecResources,
    })
    const validateErr = validateDeployUnitCreatePayload(payload, {
      placementMode,
      platform: unitForm.platform,
    })
    if (validateErr) {
      Message.warning(`${unitForm.name || spec.roleLabel}：${validateErr}`)
      await scrollToUnitError(spec.key, mapValidateErrToField(validateErr))
      return
    }
    payloads.push(payload)
  }

  submitting.value = true
  const created = []
  try {
    for (const payload of payloads) {
      const du = await API.mdeploy.CreateDeployUnit(payload)
      created.push(du)
    }
    Message.success(`已创建 ${created.length} 个部署单元`)
    const first = created[0]
    const peerIds = created.slice(1).map((u) => u.id)
    router.push({
      name: 'DeployUnitDetail',
      params: { id: first.id },
      query: peerIds.length ? { peers: peerIds.join(',') } : undefined,
    })
  } catch (e) {
    if (created.length) {
      Message.error(`部分创建成功（${created.length}/${specs.length}），请检查列表后补建：${e?.message || ''}`)
    } else {
      Message.error(e?.message || '创建失败')
    }
  } finally {
    submitting.value = false
  }
}

const applyServingLane = () => {
  const lane = suggestServingLaneId(selectedService.value, selectedEnv.value)
  if (lane) {
    form.serving_lane_id = lane
    laneTouched.value = true
  }
}

const applyValidateLane = () => {
  const lane = suggestValidateLaneId(selectedService.value, selectedEnv.value)
  if (lane) {
    form.validate_lane_id = lane
    validateLaneTouched.value = true
  }
}

const onEnvChange = (env) => {
  selectedEnv.value = env || null
  form.env_name = env?.name || ''
  if (!laneTouched.value) form.serving_lane_id = suggestServingLaneId(selectedService.value, selectedEnv.value)
  if (!validateLaneTouched.value) {
    form.validate_lane_id = suggestValidateLaneId(selectedService.value, selectedEnv.value)
  }
  if (!prefixTouched.value && selectedService.value) {
    form.name_prefix = sanitizeK8sName(selectedService.value.name || selectedService.value.display_name)
  }
  syncUnitForms()
}

const onAppChange = async (appId) => {
  form.service_id = undefined
  selectedService.value = null
  services.value = []
  if (!appId) return
  await loadServices(appId)
}

const loadServices = async (appId) => {
  if (!appId) {
    services.value = []
    return
  }
  servicesLoading.value = true
  try {
    const resp = await API.flow.AppServiceList(appId, { page_size: 200, page_number: 1 })
    services.value = resp?.items || []
  } finally {
    servicesLoading.value = false
  }
}

const onServiceChange = (serviceId) => {
  selectedService.value = services.value.find((s) => s.id === serviceId) || null
  if (!prefixTouched.value && selectedService.value) {
    form.name_prefix = sanitizeK8sName(selectedService.value.name || selectedService.value.display_name)
  }
  if (!laneTouched.value) form.serving_lane_id = suggestServingLaneId(selectedService.value, selectedEnv.value)
  if (!validateLaneTouched.value) {
    form.validate_lane_id = suggestValidateLaneId(selectedService.value, selectedEnv.value)
  }
  syncUnitForms()
}

watch(
  () => form.name_prefix,
  () => {
    prefixTouched.value = true
  },
)

onMounted(async () => {
  await Promise.all([ensureDeployUnitCatalog(), ensureReleaseSessionCatalog(true)])
  if (DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS.length) {
    form.traffic_provider = DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS[0].value
  }
  if (createPlatform.value) {
    form.platform = createPlatform.value
    form.kind = defaultKindForPlatform(createPlatform.value, 'direct')
  }
  const preset = String(route.query.session_type || '').trim()
  if (preReleaseSlotMode.value) {
    form.include_pre_release = true
  }
  // 补齐对端：即使该平台选项列表里尚未含该类型，也强制选中（与已有单元一致）
  if (preset) {
    if (profileOptions.value.some((o) => o.sessionType === preset) || siblingCompleteMode.value) {
      selectSessionType(preset)
    }
  } else if (preReleaseSlotMode.value) {
    selectSessionType('direct')
  }
  appsLoading.value = true
  try {
    const resp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    apps.value = resp?.items || []
  } finally {
    appsLoading.value = false
  }
  await applySiblingCompletePrefill()
  await applyHubScopePrefill()
})

/** Hub「去补单元」：即使不是补齐对端，也带入应用/服务/环境。 */
const applyHubScopePrefill = async () => {
  if (siblingCompleteMode.value) return
  const q = route.query || {}
  const appId = String(q.app_id || '').trim()
  const serviceId = String(q.service_id || '').trim()
  const envId = String(q.environment_id || '').trim()
  if (!appId && !envId) return

  if (appId) {
    form.app_id = appId
    await loadServices(appId)
    if (serviceId) {
      form.service_id = serviceId
      onServiceChange(serviceId)
    }
  }
  if (envId) {
    form.environment_id = envId
    let env = envSelectRef.value?.selectedEnv || null
    if (!env || env.id !== envId) {
      try {
        env = await API.cmdb.EnvironmentDetail(envId)
      } catch {
        env = { id: envId, name: '' }
      }
    }
    onEnvChange(env)
    await nextTick()
    await envSelectRef.value?.reload?.()
    const hydrated = envSelectRef.value?.selectedEnv
    if (hydrated?.id === envId) onEnvChange(hydrated)
  }
}

/** 从详情/列表补齐入口带入归属与泳道 */
const applySiblingCompletePrefill = async () => {
  if (!siblingCompleteMode.value) return
  const q = route.query || {}
  const appId = String(q.app_id || '').trim()
  const serviceId = String(q.service_id || '').trim()
  const envId = String(q.environment_id || '').trim()

  if (preReleaseSlotMode.value) {
    form.include_pre_release = true
  }
  form.serving_lane_id = siblingLaneId.value
  laneTouched.value = true

  if (appId) {
    form.app_id = appId
    await loadServices(appId)
    if (serviceId) {
      form.service_id = serviceId
      onServiceChange(serviceId)
    }
  }
  form.serving_lane_id = siblingLaneId.value
  laneTouched.value = true

  if (envId) {
    form.environment_id = envId
    let env = envSelectRef.value?.selectedEnv || null
    if (!env || env.id !== envId) {
      try {
        env = await API.cmdb.EnvironmentDetail(envId)
      } catch {
        env = { id: envId, name: '' }
      }
    }
    onEnvChange(env)
    // EnvSelect 异步拉列表：稍后再同步 selectedEnv / 公告
    await nextTick()
    await envSelectRef.value?.reload?.()
    const hydrated = envSelectRef.value?.selectedEnv
    if (hydrated?.id === envId) {
      onEnvChange(hydrated)
    }
  }

  // 从同泳道已有单元抄流量绑定与 VM 架构，减少手填
  if (siblingLaneId.value) {
  try {
    const peers = await API.mdeploy.DeployUnitList({
      lane_id: siblingLaneId.value,
      page_size: 20,
      page_number: 1,
    })
    const peer = (peers?.items || []).find((u) => u?.traffic_binding) || (peers?.items || [])[0]
    const tb = peer?.traffic_binding
    if (tb?.provider) form.traffic_provider = tb.provider
    if (tb?.gateway_facility_ref) form.gateway_facility_ref = tb.gateway_facility_ref
    const peerName = String(peer?.name || '')
    const prefixGuess = peerName.replace(/-(blue|green|stable|slot_[a-z0-9]+)$/i, '')
    if (prefixGuess && !prefixTouched.value) {
      form.name_prefix = sanitizeK8sName(prefixGuess)
      prefixTouched.value = true
    }
    // 同步到预览单元表单（含 vm 必填架构）
    await nextTick()
    const arch = String(peer?.target?.cpu_arch || peer?.target?.extras?.cpu_arch || '').trim()
    for (const spec of previewUnits.value) {
      const uf = unitForms[spec.key]
      if (!uf) continue
      if (arch && !uf.target.cpu_arch) uf.target.cpu_arch = arch
      if (tb?.gateway_facility_ref) uf.gateway_facility_ref = tb.gateway_facility_ref
      if (tb?.provider) uf.traffic_provider = tb.provider
    }
  } catch {
    /* ignore */
  }
  }

  if (selectedService.value) {
    if (!prefixTouched.value) {
      form.name_prefix = sanitizeK8sName(
        selectedService.value.name || selectedService.value.display_name || 'unit',
      )
      prefixTouched.value = true
    }
  } else if (serviceId && !form.name_prefix) {
    form.name_prefix = 'unit'
    prefixTouched.value = true
  }

  if (preReleaseSlotMode.value) {
    form.include_pre_release = true
    applyValidateLane()
  }

  form.serving_lane_id = siblingLaneId.value
  laneTouched.value = Boolean(siblingLaneId.value)
  syncUnitForms()
}
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.wizard-tip {
  margin-bottom: 16px;
}

.wizard-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 360px;
  gap: 20px;
  align-items: start;
}

.wizard-form {
  min-width: 0;
}

.form-section-head {
  margin: 24px 0 12px;
}

.form-section-head:first-child {
  margin-top: 0;
}

.form-section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid .is-full {
  grid-column: 1 / -1;
}

.session-type-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  width: 100%;
}

.session-type-card {
  display: block;
  width: 100%;
  padding: 14px 16px;
  text-align: left;
  cursor: pointer;
  background: var(--color-bg-2);
  border: 1px solid var(--color-border-2);
  transition: border-color 0.15s, background 0.15s;
}

.session-type-card:hover {
  border-color: rgb(var(--purple-3));
}

.session-type-card.is-active {
  border-color: rgb(var(--purple-6));
  background: rgba(var(--purple-1), 0.35);
}

.session-type-card-head {
  display: flex;
  align-items: center;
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
  color: rgb(var(--purple-6));
}

.unit-config-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 8px 16px;
}

.unit-config-head .form-section-desc {
  flex: 1 1 100%;
}

.unit-config-actions {
  margin-left: auto;
}

.unit-config-tabs {
  margin-top: 4px;
}

.unit-config-tabs :deep(.arco-tabs-content) {
  padding-top: 8px;
}

@media (max-width: 1100px) {
  .wizard-layout {
    grid-template-columns: 1fr;
  }

  .session-type-grid {
    grid-template-columns: 1fr;
  }
}
</style>
