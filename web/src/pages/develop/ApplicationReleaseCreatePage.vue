<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="bootLoading || submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ pageTitle }}</h1>
            <a-tag :color="isEditMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ isEditMode ? '编辑草稿' : '应用发布' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ pageDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <PermAction
              code="mdeploy.release:write"
              :disabled="!!submitBlockReason"
              :block-reason="submitBlockReason"
            >
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                  {{ isEditMode ? '保存草稿' : '创建发版单' }}
                </a-button>
              </template>
            </PermAction>
          </div>
        </div>
      </section>

      <div class="detail-body">
        <div class="wizard-layout">
          <div class="form-card page-panel wizard-form">
            <a-alert type="info" class="wizard-tip" :show-icon="true">
              {{
                isEditMode
                  ? '草稿可改成员服务、环境路径与路径档。启动发版后不可再改路径/成员；绑定制品与执行仍在详情页完成。'
                  : '本页只登记「发谁、走哪条环境路」。标准 / 热修是同一套发版系统：热修只缩短环境站、须填原因，不豁免生产质量门。创建后进入详情：启动发版 → 绑定制品 → 去发布。'
              }}
            </a-alert>

            <a-form ref="formRef" :model="form" layout="vertical">
              <div class="form-section-head">
                <div class="form-section-title">1. 发什么</div>
                <p class="form-section-desc">
                  选定本次变更涉及的服务；可一次跨多个应用，类似全链路发布。
                </p>
              </div>
              <div class="form-grid">
                <a-form-item
                  label="名称"
                  field="name"
                  class="is-full"
                  tooltip="默认为「应用名 + 日期」，可改。"
                >
                  <a-input v-model="form.name" placeholder="可自动生成，允许修改" allow-clear />
                </a-form-item>

                <a-form-item
                  v-if="showAppFilter"
                  label="按应用筛选"
                  field="filter_application_id"
                  class="is-full"
                  tooltip="仅用于缩小服务列表，不限制发版范围。跨应用发版时可留空。"
                >
                  <a-select
                    v-model="form.filter_application_id"
                    placeholder="可选，缩小下方服务列表"
                    allow-clear
                    allow-search
                    :loading="appsLoading"
                  >
                    <a-option
                      v-for="app in appOptions"
                      :key="app.id"
                      :value="app.id"
                      :label="app.display_name || app.name"
                    />
                  </a-select>
                </a-form-item>
                <p v-else-if="fromAppTab" class="is-full app-filter-reveal">
                  已按当前应用预选服务。
                  <a-button type="text" size="small" @click="appFilterRevealed = true">
                    跨应用发版
                  </a-button>
                </p>

                <a-form-item
                  label="服务"
                  field="service_ids"
                  class="is-full"
                  tooltip="选项展示为「应用 / 服务」。创建后写入发版单成员，详情页按成员绑定制品。"
                  :rules="[{ required: true, message: '请选择至少一个服务' }]"
                >
                  <a-select
                    v-model="form.service_ids"
                    placeholder="多选：应用名 / 服务名"
                    multiple
                    allow-search
                    :loading="servicesLoading"
                  >
                    <a-option
                      v-for="svc in filteredServiceOptions"
                      :key="svc.id"
                      :value="svc.id"
                      :label="svcLabel(svc)"
                    />
                  </a-select>
                  <template v-if="selectedAppSummary" #extra>
                    已选涉及应用：{{ selectedAppSummary }}
                  </template>
                </a-form-item>
              </div>

              <div class="form-section-head">
                <div class="form-section-title">2. 怎么走</div>
                <p class="form-section-desc">
                  先选路径档表达意图，再按推进顺序自选环境。典型路径是建议而非强制模板——空间里有哪些可用环境，就按主轴顺序勾哪些；右侧有场景对照与规则说明。
                </p>
              </div>
              <div class="form-grid">
                <a-form-item
                  field="path_profile"
                  class="is-full path-profile-field"
                  :rules="[{ required: true, message: '请选择路径档' }]"
                >
                  <div class="path-profile-grid">
                    <button
                      v-for="opt in pathProfileCards"
                      :key="opt.value"
                      type="button"
                      class="path-profile-card"
                      :class="{ 'is-active': form.path_profile === opt.value }"
                      @click="form.path_profile = opt.value"
                    >
                      <div class="path-profile-card-head">
                        <span class="path-profile-card-label">{{ opt.label }}</span>
                        <a-tag v-if="opt.value === 'standard'" size="small" color="arcoblue">日常主轴</a-tag>
                        <a-tag v-else size="small" color="orangered">缩短路径</a-tag>
                      </div>
                      <p class="path-profile-card-hint">{{ opt.tagline }}</p>
                      <p class="path-profile-card-path">
                        <span class="path-profile-card-path-label">典型路径</span>
                        {{ opt.examplePath }}
                      </p>
                      <p class="path-profile-card-desc">{{ opt.oneLiner }}</p>
                    </button>
                  </div>
                </a-form-item>

                <a-form-item
                  label="环境路径"
                  field="environment_ids"
                  class="is-full"
                  tooltip="勾选顺序即推进顺序。不强制站数：标准建议尽量贴近完整主轴；热修建议缩短。仅展示可用中的环境。"
                  :rules="[{ required: true, message: '请选择至少一个环境' }]"
                >
                  <div class="env-path-field">
                    <a-select
                      v-model="form.environment_ids"
                      placeholder="按点击顺序加入路径（仅显示启用中的环境）"
                      multiple
                      allow-search
                      :loading="envsLoading"
                    >
                      <a-option
                        v-for="env in envOptions"
                        :key="env.id"
                        :value="env.id"
                        :label="envLabel(env)"
                      />
                    </a-select>
                    <a-button
                      class="env-path-suggest-btn"
                      :loading="suggestingPath"
                      @click="applySuggestedPath"
                    >
                      套用建议路径
                    </a-button>
                  </div>
                  <template #extra>
                    {{ envPathExtra }}
                  </template>
                </a-form-item>

                <div v-if="form.environment_ids.length" class="path-preview is-full">
                  <div class="path-preview-label">
                    本单实际推进顺序（{{ form.path_profile === 'hotfix' ? '热修 · 建议短路径' : '标准 · 建议完整主轴' }}）
                  </div>
                  <div class="path-preview-flow">
                    <template v-for="(id, idx) in form.environment_ids" :key="id">
                      <span class="path-node">
                        <span class="path-order">{{ idx + 1 }}</span>
                        {{ envNameById(id) }}
                      </span>
                      <span v-if="idx < form.environment_ids.length - 1" class="path-arrow">→</span>
                    </template>
                  </div>
                  <p v-if="pathGuideHint" class="path-preview-hint" :class="{ 'is-warn': hotfixPathTooLong }">
                    {{ pathGuideHint }}
                  </p>
                </div>

                <a-form-item
                  v-if="form.path_profile === 'hotfix'"
                  label="事故单号"
                  field="incident_ref"
                  class="is-full"
                  tooltip="热修审计必填意图：事故单号或备注原因二选一即可。用于事后追溯，不是第二套发布通道。"
                  :rules="[
                    {
                      validator: (value, cb) => {
                        if (String(value || '').trim() || String(form.remark || '').trim()) {
                          cb()
                          return
                        }
                        cb('热修需填写事故单号或备注原因')
                      },
                    },
                  ]"
                >
                  <a-input
                    v-model="form.incident_ref"
                    placeholder="如 INC-20260830 / 工单号"
                    allow-clear
                  />
                  <template #extra>
                    没有正式单号时，可在下方「备注」写清故障与止血原因。
                  </template>
                </a-form-item>
              </div>

              <div class="form-section-head">
                <div class="form-section-title">3. 补充信息（可选）</div>
                <p class="form-section-desc">备注随时可填。变更类型默认代码，仅纯配置发版时展开。</p>
              </div>
              <div class="form-grid">
                <a-form-item
                  label="备注"
                  field="remark"
                  class="is-full"
                  tooltip="热修时若未填事故单号，备注也可作为原因说明。"
                >
                  <a-textarea
                    v-model="form.remark"
                    placeholder="发布说明、风险点、值班联系人等"
                    :auto-size="{ minRows: 2, maxRows: 4 }"
                    allow-clear
                  />
                </a-form-item>
                <a-form-item class="is-full">
                  <a-button type="text" size="small" @click="showExtraFields = !showExtraFields">
                    {{ showExtraFields ? '收起更多' : '更多（变更类型 / 引用）' }}
                  </a-button>
                </a-form-item>
                <template v-if="showExtraFields || form.change_kind !== 'code'">
                <a-form-item
                  label="变更类型"
                  field="change_kind"
                  tooltip="审计与过滤用；纯配置启动前须带配置发布号。不改变审批与质量门。"
                >
                  <a-select v-model="form.change_kind" placeholder="选择变更类型">
                    <a-option
                      v-for="opt in changeKindOptions"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    >
                      {{ opt.label }}
                      <span v-if="opt.hint" class="option-muted"> · {{ opt.hint }}</span>
                    </a-option>
                  </a-select>
                </a-form-item>
                <a-form-item
                  v-if="form.change_kind === 'config_only' || form.change_kind === 'mixed'"
                  label="配置发布号"
                  field="config_release_no"
                  :rules="
                    form.change_kind === 'config_only'
                      ? [{ required: true, message: '纯配置发版须选择已发布配置' }]
                      : []
                  "
                  tooltip="从已发布配置中选择，禁止手填数字。"
                >
                  <a-select
                    v-model="form.config_release_no"
                    placeholder="选择已发布配置"
                    allow-search
                    :loading="configReleasesLoading"
                  >
                    <a-option
                      v-for="opt in configReleaseOptions"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    />
                  </a-select>
                </a-form-item>
                <a-form-item
                  label="变更引用"
                  field="change_ref"
                  class="is-full"
                  tooltip="把发版单和代码变更钉在一起。若空间配置了 allowed_change_ref_patterns，须匹配其一；启动时可能强制必填。"
                >
                  <a-input
                    v-model="form.change_ref"
                    placeholder="git tag / commit sha / MR 链接"
                    allow-clear
                  />
                </a-form-item>
                </template>
              </div>
            </a-form>
          </div>

          <aside class="wizard-aside">
            <div class="preview-card page-panel">
              <div class="preview-head">
                <div class="preview-title-row">
                  <div class="preview-title">{{ activePathGuide.label }}路径档</div>
                  <a-tag
                    size="small"
                    :color="form.path_profile === 'hotfix' ? 'orangered' : 'arcoblue'"
                  >
                    {{ activePathGuide.label }}
                  </a-tag>
                </div>
                <p class="preview-tagline">{{ activePathGuide.tagline }}</p>
              </div>

              <div class="guide-block guide-block-highlight">
                <div class="guide-block-title">典型路径（建议）</div>
                <p class="guide-path-example">{{ activePathGuide.examplePath }}</p>
                <p v-if="selectedPathPreview" class="guide-text">
                  本单当前：{{ selectedPathPreview }}
                </p>
                <p v-else class="guide-text guide-text-muted">
                  左侧勾选后，这里显示本单实际推进顺序。
                </p>
                <p v-if="pathGuideHint" class="guide-text" :class="{ 'guide-text-warn': hotfixPathTooLong }">
                  {{ pathGuideHint }}
                </p>
              </div>

              <div class="guide-block">
                <div class="guide-block-title">路径怎么选</div>
                <ul class="guide-list">
                  <li v-for="(item, i) in activePathGuide.pathRules" :key="`rule-${i}`">{{ item }}</li>
                </ul>
              </div>

              <div class="guide-block">
                <div class="guide-block-title">适用场景</div>
                <ul class="guide-list">
                  <li v-for="(item, i) in activePathGuide.when" :key="`when-${i}`">{{ item }}</li>
                </ul>
              </div>

              <div class="guide-block">
                <div class="guide-block-title">不建议选用</div>
                <ul class="guide-list is-muted">
                  <li v-for="(item, i) in activePathGuide.avoid" :key="`avoid-${i}`">{{ item }}</li>
                </ul>
              </div>

              <div class="guide-block">
                <div class="guide-block-title">{{ isEditMode ? '保存后会发生什么' : '选完后会发生什么' }}</div>
                <ol class="guide-steps">
                  <li v-for="(step, i) in afterGuideSteps" :key="`after-${i}`">
                    <span class="step-no">{{ i + 1 }}</span>
                    <span>{{ step }}</span>
                  </li>
                </ol>
              </div>

              <div class="guide-block">
                <div class="guide-block-title">填写清单</div>
                <div class="guide-checklist">
                  <div class="guide-check" :class="{ ok: !!form.name?.trim() }">名称</div>
                  <div class="guide-check" :class="{ ok: !!form.service_ids?.length }">服务</div>
                  <div class="guide-check" :class="{ ok: !!form.environment_ids?.length }">
                    环境路径
                  </div>
                  <div
                    class="guide-check"
                    :class="{
                      ok:
                        form.path_profile !== 'hotfix' ||
                        !!form.incident_ref?.trim() ||
                        !!form.remark?.trim(),
                    }"
                  >
                    {{ form.path_profile === 'hotfix' ? '热修原因' : '路径档' }}
                  </div>
                </div>
              </div>
            </div>
          </aside>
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
import { useFootprintBack } from '@/composables/useFootprintBack'
import token from '@/stores/token'
import {
  APPLICATION_RELEASE_CHANGE_KIND_OPTIONS,
  ensureApplicationReleaseCatalog,
} from '@/utils/applicationRelease'

const PATH_PROFILE_GUIDES = {
  standard: {
    value: 'standard',
    label: '标准',
    tagline: '日常发版的完整主轴',
    examplePath: '开发 → 测试 → 集成 → 生产',
    oneLiner: '按空间日常节奏，逐环境绑定制品、验证后再推进。',
    when: [
      '常规版本迭代、计划内上线',
      '测试环境验证后，再到生产里走预发、灰度、正式',
      '多服务协同发版，希望路径可审计、可回滚',
    ],
    avoid: [
      '生产已故障、必须尽快止血（请改用热修并缩短路径）',
      '只想在某一个环境试一下（可只勾选该环境，但仍属标准档）',
    ],
    afterCreate: [
      '创建草稿 → 详情页点「启动发版」',
      '在焦点环境：绑定制品 →（如需）准入审批 → 去发布',
      '验证通过后点「通过并推进」，焦点进入下一环境，直到路径走完再关单',
    ],
  },
  hotfix: {
    value: 'hotfix',
    label: '热修',
    tagline: '线上紧急修复的缩短路径（同一套发版系统，不是逃逸门禁）',
    examplePath: '业务测试 → 生产　或　仅生产',
    oneLiner: '仍走发版单与质量门，只裁掉非必要环境站；须填事故原因。',
    when: [
      '生产已出事故 / 严重缺陷，需尽快修复上线',
      '修复范围小（通常少量服务），希望缩短等待站',
      '仍要保留基线、审批与事件审计（不是单元页破窗直发）',
    ],
    avoid: [
      '日常功能发版（请用标准档走完整主轴）',
      '想借热修跳过生产质量门（不允许；block 门仍生效）',
      '路径仍勾满开发→测试→集成→生产（请删减环境）',
    ],
    afterCreate: [
      '创建时校验：必须事故单号或备注原因',
      '启动后在短路径上同样：绑定 → 准入 → 去发布',
      '生产仍受制品质量门约束；失败按基线补救回滚',
    ],
  },
}

const route = useRoute()
const router = useRouter()

const isEditMode = computed(() => route.name === 'ApplicationReleaseEdit')
const editReleaseId = computed(() => (isEditMode.value ? String(route.params.id || '') : ''))

const { goBack } = useFootprintBack(
  isEditMode.value && editReleaseId.value
    ? { name: 'ApplicationReleaseDetail', params: { id: editReleaseId.value } }
    : { name: 'ApplicationReleaseList' },
)

const pageTitle = computed(() => (isEditMode.value ? '编辑发版草稿' : '新建发版单'))
const pageDesc = computed(() =>
  isEditMode.value
    ? '可调整成员服务、环境路径与路径档。保存后返回详情；启动发版后路径与成员将锁定。'
    : '选定服务与环境路径后创建草稿，成功后进入详情启动发版。标准走完整主轴建议，热修走缩短路径并填原因。',
)

const formRef = ref(null)
const bootLoading = ref(true)
const submitting = ref(false)
const appsLoading = ref(false)
const servicesLoading = ref(false)
const envsLoading = ref(false)
const suggestingPath = ref(false)
const showExtraFields = ref(false)
const appFilterRevealed = ref(false)

const fromAppTab = computed(() =>
  !isEditMode.value && Boolean(String(route.query.application_id || '').trim()),
)
const showAppFilter = computed(() => isEditMode.value || !fromAppTab.value || appFilterRevealed.value)
const configReleasesLoading = ref(false)
const configReleaseOptions = ref([])

const appOptions = ref([])
const serviceOptions = ref([])
const envOptions = ref([])

const form = reactive({
  name: '',
  filter_application_id: '',
  service_ids: [],
  environment_ids: [],
  path_profile: 'standard',
  change_kind: 'code',
  config_release_no: undefined,
  incident_ref: '',
  change_ref: '',
  remark: '',
})

const appNameById = computed(() => {
  const map = new Map()
  for (const app of appOptions.value) {
    map.set(app.id, app.display_name || app.name || app.id)
  }
  return map
})

const svcById = computed(() => {
  const map = new Map()
  for (const svc of serviceOptions.value) {
    map.set(svc.id, svc)
  }
  return map
})

const filteredServiceOptions = computed(() => {
  const filterApp = form.filter_application_id
  if (!filterApp) return serviceOptions.value
  const selected = new Set(form.service_ids || [])
  return serviceOptions.value.filter(
    (s) => s.application_id === filterApp || selected.has(s.id),
  )
})

const svcLabel = (svc) => {
  const appName = appNameById.value.get(svc.application_id) || shortId(svc.application_id)
  const name = svc.display_name || svc.name || shortId(svc.id)
  return `${appName} / ${name}`
}

const shortId = (id) => (id ? String(id).slice(0, 8) : '-')

const envLabel = (env) => {
  const title = env.display_name || env.name
  return env.name && env.display_name && env.display_name !== env.name
    ? `${env.display_name}（${env.name}）`
    : title
}

const envNameById = (id) => {
  const env = envOptions.value.find((e) => e.id === id)
  return env ? env.display_name || env.name : shortId(id)
}

const selectedAppSummary = computed(() => {
  const names = []
  const seen = new Set()
  for (const sid of form.service_ids || []) {
    const svc = svcById.value.get(sid)
    const appId = svc?.application_id
    if (!appId || seen.has(appId)) continue
    seen.add(appId)
    names.push(appNameById.value.get(appId) || shortId(appId))
  }
  return names.join('、')
})

const pathProfileCards = computed(() => [
  PATH_PROFILE_GUIDES.standard,
  PATH_PROFILE_GUIDES.hotfix,
])

const changeKindOptions = computed(() => {
  if (APPLICATION_RELEASE_CHANGE_KIND_OPTIONS.length) {
    return APPLICATION_RELEASE_CHANGE_KIND_OPTIONS
  }
  return [
    { value: 'code', label: '代码变更', hint: '默认' },
    { value: 'config_only', label: '纯配置', hint: '须配置发布号' },
    { value: 'mixed', label: '代码+配置' },
  ]
})

const activePathGuide = computed(
  () => PATH_PROFILE_GUIDES[form.path_profile] || PATH_PROFILE_GUIDES.standard,
)

const afterGuideSteps = computed(() => {
  if (isEditMode.value) {
    return [
      '保存草稿 → 返回详情确认成员与路径',
      '点「启动发版」后不可再改路径/成员',
      '之后在焦点环境：绑定制品 →（如需）准入 → 去发布',
    ]
  }
  return activePathGuide.value.afterCreate || []
})

const selectedPathPreview = computed(() => {
  if (!form.environment_ids?.length) return ''
  return form.environment_ids.map((id) => envNameById(id)).join(' → ')
})

const hotfixPathTooLong = computed(
  () => form.path_profile === 'hotfix' && (form.environment_ids?.length || 0) > 2,
)

const envPathExtra = computed(() => {
  if (form.path_profile === 'hotfix') {
    return '热修建议：点「套用建议路径」得测试→生产或仅生产；也可手改。站数不做硬限制；生产质量门不豁免。'
  }
  return '标准建议：点「套用建议路径」按类型主轴勾选空间已有站；也可手改。不强制凑齐 4 站。'
})

const pathGuideHint = computed(() => {
  const n = form.environment_ids?.length || 0
  if (!n) return ''
  if (form.path_profile === 'hotfix') {
    if (n > 2) {
      return `已选 ${n} 站，对热修偏长。建议删减为测试→生产或仅生产（仍可创建，属软引导）。`
    }
    if (n === 1) return '短路径：单站热修常见于「仅生产」止血；请确认事故原因已填。'
    return isEditMode.value
      ? '短路径长度合适。确认顺序正确后即可保存。'
      : '短路径长度合适。确认顺序正确后即可创建。'
  }
  if (n === 1) {
    return '仅 1 站也可作为标准档（例如只发到测试）。若目标含生产，建议补齐前置验证站。'
  }
  return '按勾选顺序推进。空间缺某些类型环境时，跳过缺失站即可。'
})

const submitBlockReason = computed(() => {
  if (!form.service_ids?.length) return '请至少选择一个服务'
  if (!form.environment_ids?.length) return '请至少选择一个环境'
  if (form.path_profile === 'hotfix' && !form.incident_ref?.trim() && !form.remark?.trim()) {
    return '热修需填写事故单号或备注原因'
  }
  if (form.change_kind === 'config_only' && !form.config_release_no) {
    return '纯配置发版须选择已发布配置'
  }
  return ''
})

const buildMembersPayload = () => {
  const cfgNo =
    form.change_kind === 'config_only' || form.change_kind === 'mixed'
      ? form.config_release_no
      : undefined
  return form.service_ids.map((service_id) => {
    const svc = svcById.value.get(service_id)
    const row = {
      service_id,
      application_id: svc?.application_id || undefined,
    }
    if (cfgNo != null && cfgNo !== '') {
      row.config_release_no = Number(cfgNo)
    }
    return row
  })
}

const loadApps = async () => {
  appsLoading.value = true
  try {
    const resp = await API.flow.ApplicationList({ page_number: 1, page_size: 500 })
    appOptions.value = resp?.items || []
  } catch (e) {
    Message.error(e?.message || '加载应用失败')
  } finally {
    appsLoading.value = false
  }
}

const loadAllServices = async () => {
  servicesLoading.value = true
  try {
    const apps = appOptions.value
    if (!apps.length) {
      serviceOptions.value = []
      return
    }
    const batches = await Promise.all(
      apps.map(async (app) => {
        try {
          const resp = await API.flow.AppServiceList(app.id, {
            page_number: 1,
            page_size: 200,
          })
          return (resp?.items || []).map((s) => ({
            ...s,
            application_id: s.application_id || app.id,
          }))
        } catch {
          return []
        }
      }),
    )
    serviceOptions.value = batches.flat()
  } catch (e) {
    Message.error(e?.message || '加载服务失败')
  } finally {
    servicesLoading.value = false
  }
}

const loadEnvs = async () => {
  envsLoading.value = true
  try {
    const resp = await API.mdeploy.ApplicationReleaseVisibleEnvironments()
    envOptions.value = (resp?.items || [])
      .filter((e) => e?.id)
      .map((e) => ({
        id: e.id,
        name: e.name,
        display_name: e.display_name || e.name,
        type: e.env_type,
      }))
  } catch (e) {
    Message.error(e?.message || '加载环境失败')
  } finally {
    envsLoading.value = false
  }
}

const defaultReleaseName = (app) => {
  const d = new Date()
  const ds = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  const title = app?.display_name || app?.name || '发版'
  return `${title} ${ds}`
}

const applySuggestedPath = async (opts = {}) => {
  suggestingPath.value = true
  try {
    const resp = await API.mdeploy.ApplicationReleaseSuggestPath({
      path_profile: form.path_profile || 'standard',
    })
    const items = resp?.items || []
    if (!items.length) {
      if (!opts.silent) Message.warning(resp?.hint || '暂无建议路径，请手工勾选环境')
      return
    }
    const ids = items.map((it) => it.environment_id).filter(Boolean)
    ensureEnvOptionsForIds(ids)
    form.environment_ids = ids
    if (!opts.silent) Message.success(resp?.hint || `已套用 ${ids.length} 站建议路径（可继续改）`)
  } catch (e) {
    if (!opts.silent) Message.error(e?.message || '获取建议路径失败')
  } finally {
    suggestingPath.value = false
  }
}

const loadConfigReleases = async () => {
  if (form.change_kind !== 'config_only' && form.change_kind !== 'mixed') {
    configReleaseOptions.value = []
    return
  }
  const sid = form.service_ids?.[0]
  if (!sid) {
    configReleaseOptions.value = []
    return
  }
  configReleasesLoading.value = true
  try {
    const unitResp = await API.mdeploy.DeployUnitList({
      service_id: sid,
      page_number: 1,
      page_size: 20,
    })
    const units = unitResp?.items || []
    const seen = new Set()
    const opts = []
    for (const u of units) {
      if (!u?.id) continue
      const resp = await API.mdeploy.ConfigReleaseList({
        deploy_unit_id: u.id,
        page_size: 50,
        page_number: 1,
      })
      for (const rel of resp?.items || []) {
        const no = rel.release_no
        if (!no || seen.has(no)) continue
        seen.add(no)
        opts.push({ value: no, label: `#${no}` })
      }
    }
    configReleaseOptions.value = opts
  } catch {
    configReleaseOptions.value = []
  } finally {
    configReleasesLoading.value = false
  }
}

/** 草稿里已选但当前不在 active 列表的环境，补进选项以免 Select 丢展示 */
const ensureEnvOptionsForIds = (ids) => {
  const have = new Set(envOptions.value.map((e) => e.id))
  for (const id of ids || []) {
    if (!id || have.has(id)) continue
    envOptions.value.push({ id, name: shortId(id), display_name: shortId(id) })
    have.add(id)
  }
}

const applyDraftToForm = (rel) => {
  form.name = rel?.name || ''
  form.path_profile = rel?.path_profile || 'standard'
  form.change_kind = rel?.change_kind || 'code'
  form.incident_ref = rel?.incident_ref || ''
  form.change_ref = rel?.change_ref || ''
  form.remark = rel?.remark || ''
  form.service_ids = (rel?.members || []).map((m) => m.service_id).filter(Boolean)
  const cfgFromMember = (rel?.members || []).find((m) => m.config_release_no != null)
  form.config_release_no = cfgFromMember?.config_release_no ?? undefined
  const stages = [...(rel?.stages || [])].sort((a, b) => (a.order || 0) - (b.order || 0))
  form.environment_ids = stages.map((s) => s.environment_id).filter(Boolean)
  ensureEnvOptionsForIds(form.environment_ids)
  const apps = new Set(
    (rel?.members || []).map((m) => m.application_id).filter(Boolean),
  )
  if (apps.size === 1) {
    form.filter_application_id = [...apps][0]
  }
}

const loadDraft = async () => {
  const id = editReleaseId.value
  if (!id) throw new Error('缺少发版单 Id')
  const rel = await API.mdeploy.ApplicationReleaseDetail(id)
  if (rel?.status !== 'draft') {
    Message.warning('仅草稿可编辑成员与路径，已返回详情')
    await router.replace({ name: 'ApplicationReleaseDetail', params: { id } })
    return null
  }
  applyDraftToForm(rel)
  return rel
}

const handleSubmit = async () => {
  if (submitBlockReason.value) return
  const errors = await formRef.value?.validate?.()
  if (errors) return

  submitting.value = true
  try {
    if (!form.name?.trim()) {
      const app = appOptions.value.find((a) => a.id === form.filter_application_id)
      form.name = defaultReleaseName(app)
    }
    const members = buildMembersPayload()
    const primaryApp = members[0]?.application_id
    if (isEditMode.value) {
      await API.mdeploy.ApplicationReleaseUpdate(editReleaseId.value, {
        name: form.name.trim(),
        path_profile: form.path_profile || 'standard',
        change_kind: form.change_kind || 'code',
        incident_ref: form.incident_ref?.trim() || '',
        change_ref: form.change_ref?.trim() || '',
        remark: form.remark?.trim() || '',
        members,
        target_path: form.environment_ids.map((environment_id, idx) => ({
          environment_id,
          order: idx + 1,
        })),
      })
      Message.success('草稿已保存')
      await router.replace({
        name: 'ApplicationReleaseDetail',
        params: { id: editReleaseId.value },
      })
      return
    }
    const payload = {
      name: form.name.trim(),
      application_id: primaryApp || undefined,
      path_profile: form.path_profile || 'standard',
      change_kind: form.change_kind || 'code',
      incident_ref: form.incident_ref?.trim() || undefined,
      change_ref: form.change_ref?.trim() || undefined,
      remark: form.remark?.trim() || undefined,
      members,
      target_path: form.environment_ids.map((environment_id, idx) => ({
        environment_id,
        order: idx + 1,
      })),
    }
    const created = await API.mdeploy.ApplicationReleaseCreate(payload)
    const id = created?.id
    if (!id) throw new Error('发版单已创建，但未返回 Id')
    Message.success('发版单已创建，请启动发版')
    await router.replace({ name: 'ApplicationReleaseDetail', params: { id } })
  } catch (e) {
    Message.error(e?.message || (isEditMode.value ? '保存失败' : '创建失败'))
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  bootLoading.value = true
  try {
    await ensureApplicationReleaseCatalog()
    await Promise.all([loadApps(), loadEnvs()])
    await loadAllServices()
    if (isEditMode.value) {
      await loadDraft()
    } else {
      const qApp = String(route.query.application_id || '').trim()
      const qSvc = String(route.query.service_id || '').trim()
      if (qApp) {
        form.filter_application_id = qApp
        const ofApp = serviceOptions.value.filter((s) => s.application_id === qApp)
        const app = appOptions.value.find((a) => a.id === qApp)
        if (!form.name?.trim()) form.name = defaultReleaseName(app)
        if (qSvc && ofApp.some((s) => s.id === qSvc)) {
          form.service_ids = [qSvc]
        } else {
          form.service_ids = ofApp.map((s) => s.id).filter(Boolean)
        }
      } else if (qSvc) {
        form.service_ids = [qSvc]
        if (!form.name?.trim()) form.name = defaultReleaseName(null)
      } else if (!form.name?.trim()) {
        form.name = defaultReleaseName(null)
      }
      const ns = String(token.value?.namespace_name || '').trim()
      if (ns) {
        try {
          const policy = await API.mdeploy.SpaceReleasePolicyDescribe({ namespace: ns })
          const profile = String(policy?.default_path_profile || '').trim().toLowerCase()
          if (profile === 'hotfix' || profile === 'standard') {
            form.path_profile = profile
          }
        } catch {
          /* keep default standard */
        }
      }
      await applySuggestedPath({ silent: true })
    }
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    bootLoading.value = false
  }
})

watch(
  () => form.path_profile,
  (profile, prev) => {
    if (profile !== 'hotfix' || prev === 'hotfix') return
    if ((form.environment_ids?.length || 0) > 2) {
      Message.info('当前路径偏长，可点「套用建议路径」缩短为测试→生产（仍可手工改）')
    }
  },
)

watch(
  () => [form.change_kind, (form.service_ids || []).join(',')],
  () => {
    loadConfigReleases()
  },
)
</script>

<style scoped>
.app-filter-reveal {
  margin: 0 0 12px;
  color: var(--color-text-2);
  font-size: 13px;
}
.form-spin {
  width: 100%;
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
  padding: 20px 24px 24px;
}
.env-path-field {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 8px;
  width: 100%;
}
.env-path-field .arco-select {
  flex: 1 1 240px;
  min-width: 0;
}
.env-path-suggest-btn {
  flex: none;
}
.wizard-tip {
  margin-bottom: 20px;
  font-size: 13px;
  line-height: 1.6;
}
.wizard-aside {
  position: sticky;
  top: 16px;
}
.preview-card {
  padding: 24px;
}
.preview-head {
  margin-bottom: 16px;
}
.preview-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}
.preview-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.preview-tagline {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.guide-path-example {
  margin: 0 0 8px;
  padding: 8px 10px;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
  color: rgb(var(--primary-6));
  background: var(--color-bg-2);
  border: 1px solid rgba(var(--primary-6), 0.25);
}
.guide-list {
  margin: 0;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-2);
}
.guide-list.is-muted {
  color: var(--color-text-3);
}
.guide-text-muted {
  color: var(--color-text-3);
}
.path-profile-field :deep(.arco-form-item-label-col) {
  display: none;
}
.path-profile-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  width: 100%;
}
.path-profile-card {
  display: block;
  width: 100%;
  padding: 14px;
  text-align: left;
  cursor: pointer;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  color: inherit;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.path-profile-card:hover {
  border-color: rgba(var(--primary-6), 0.45);
}
.path-profile-card.is-active {
  border-color: rgb(var(--primary-6));
  box-shadow: inset 3px 0 0 rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
}
.path-profile-card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}
.path-profile-card-label {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}
.path-profile-card-hint {
  margin: 0 0 8px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.path-profile-card-path {
  margin: 0 0 8px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-1);
}
.path-profile-card-path-label {
  display: inline-block;
  margin-right: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}
.path-profile-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}
.path-preview-warn {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.45;
  color: rgb(var(--warning-6));
}
.path-preview-hint {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}
.path-preview-hint.is-warn {
  color: rgb(var(--warning-6));
}
.guide-text-warn {
  margin-top: 8px;
  color: rgb(var(--warning-6));
}
.guide-block {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--color-border-2);
}
.guide-block:first-of-type {
  margin-top: 0;
  padding-top: 0;
  border-top: none;
}
.guide-block-highlight {
  padding: 12px;
  border: 1px solid rgba(var(--primary-6), 0.22);
  background: rgba(var(--primary-6), 0.04);
  border-top: 1px solid rgba(var(--primary-6), 0.22);
}
.guide-block-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.guide-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}
.guide-steps {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.guide-steps li {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}
.step-no {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  margin-top: 1px;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  border: 1px solid rgba(var(--primary-6), 0.45);
}
.guide-checklist {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.guide-check {
  padding: 6px 8px;
  font-size: 12px;
  color: var(--color-text-3);
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}
.guide-check.ok {
  color: rgb(var(--success-6));
  border-color: rgba(var(--success-6), 0.35);
  background: rgba(var(--success-6), 0.06);
}
.form-section-head {
  margin: 24px 0 12px;
}
.form-section-head:first-of-type {
  margin-top: 0;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}
.form-section-desc {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}
.form-grid :deep(.is-full),
.path-preview.is-full {
  grid-column: 1 / -1;
}
.path-preview {
  margin: 0 0 16px;
  padding: 10px 12px;
  background: var(--color-fill-1);
}
.path-preview-label {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}
.path-preview-flow {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.path-node {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  font-size: 13px;
  color: var(--color-text-1);
  background: var(--color-bg-2);
  border: 1px solid var(--color-border-2);
}
.path-order {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  border: 1px solid rgba(var(--primary-6), 0.45);
}
.path-arrow {
  color: var(--color-text-4);
}
.hero-submit-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
}
.submit-block-hint {
  margin: 0;
  max-width: 260px;
  font-size: 12px;
  line-height: 1.4;
  color: rgb(var(--warning-6));
  text-align: right;
}
@media (max-width: 960px) {
  .wizard-layout {
    grid-template-columns: 1fr;
  }
  .wizard-aside {
    position: static;
  }
  .form-grid,
  .path-profile-grid {
    grid-template-columns: 1fr;
  }
}
</style>
