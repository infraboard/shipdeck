<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">发版策略</h1>
            <a-tag v-if="nsTag" color="purple" size="medium">{{ nsTag }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            配置路径建议、晋升模板、变更约束、SoD、准入 Provider 与通知。保存后立即影响新建发版与「套用建议路径」。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="mcenter.namespace:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" :disabled="true">保存</a-button>
                  </span>
                </a-tooltip>
                <a-button
                  v-else
                  type="primary"
                  :loading="submitting"
                  @click="handleSubmit"
                >
                  保存
                </a-button>
              </template>
            </PermAction>
          </div>
        </div>
      </section>

      <div class="detail-body policy-layout">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="policy-form">
            <div class="form-section-head">
              <h3 class="form-section-title">路径建议</h3>
              <p class="form-section-desc">
                影响新建发版默认档与「套用建议路径」。空类型序回落内置站序。
              </p>
            </div>
            <a-form-item field="default_path_profile" class="path-profile-field" hide-label>
              <div class="path-profile-grid">
                <button
                  v-for="opt in pathProfileCards"
                  :key="opt.value"
                  type="button"
                  class="path-profile-card"
                  :class="{ 'is-active': activePathProfile === opt.value }"
                  @click="form.default_path_profile = opt.value"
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
                </button>
              </div>
            </a-form-item>
            <div class="form-grid-2">
              <a-form-item
                label="标准档类型序"
                field="standard_path_types"
                tooltip="每行一个环境 type；空=内置。"
              >
                <a-textarea
                  v-model="form.standard_path_types"
                  placeholder="留空用内置。例如：&#10;dev&#10;test&#10;staging&#10;prod"
                  :auto-size="{ minRows: 3, maxRows: 8 }"
                  allow-clear
                />
              </a-form-item>
              <a-form-item
                label="热修档类型序"
                field="hotfix_path_types"
                tooltip="每行一个 type；空=内置 test→prod。仍最多建议 2 站。"
              >
                <a-textarea
                  v-model="form.hotfix_path_types"
                  placeholder="留空用内置。例如：&#10;test&#10;prod"
                  :auto-size="{ minRows: 3, maxRows: 6 }"
                  allow-clear
                />
              </a-form-item>
            </div>

            <div class="form-section-head">
              <h3 class="form-section-title">制品与变更</h3>
              <p class="form-section-desc">
                晋升模板用于发版详情「触发晋升」预填；变更引用正则配置后启动发版强制必填。
              </p>
            </div>
            <a-form-item
              label="默认制品晋升模板"
              field="default_promote_template_id"
              tooltip="应用发版「触发晋升」时预填并作为未选手选模板时的回落"
            >
              <a-select
                v-model="form.default_promote_template_id"
                placeholder="可选：选择 Pipeline 模板（推 registry + RegisterArtifact）"
                allow-clear
                allow-search
                :loading="templatesLoading"
              >
                <a-option
                  v-for="tpl in templateOptions"
                  :key="tpl.id"
                  :value="tpl.id"
                  :label="tpl.name || tpl.id"
                />
              </a-select>
            </a-form-item>
            <a-form-item
              label="允许的变更引用正则"
              field="allowed_change_ref_patterns"
              tooltip="发版单 change_ref 须匹配其中任一模式；配置后启动发版要求必填。空=不约束。"
            >
              <a-textarea
                v-model="form.allowed_change_ref_patterns"
                placeholder="每行一条 Go 正则，例如：&#10;^refs/tags/v.*$&#10;^[0-9a-f]{7,40}$"
                :auto-size="{ minRows: 2, maxRows: 6 }"
                allow-clear
              />
              <div class="form-hint">仅换行分隔，勿用逗号；非法正则会在发版 Create/Start 时报错。</div>
            </a-form-item>

            <div class="form-section-head">
              <h3 class="form-section-title">治理</h3>
              <p class="form-section-desc">SoD 与自动合批仅在勾选后生效；未勾选不改变现有发版行为。</p>
            </div>
            <a-form-item field="require_critical_sod_disjoint" hide-label>
              <div class="governance-switch">
                <div class="governance-switch-main">
                  <span class="governance-switch-label">核心服务 SoD：审批 / 执行角色互斥</span>
                  <span class="governance-switch-desc">
                    默认关。开启前请先在各生产/预发环境把审批与执行角色拆开。
                  </span>
                </div>
                <a-switch v-model="form.require_critical_sod_disjoint" />
              </div>
            </a-form-item>
            <a-form-item field="allow_auto_batch_remediation" hide-label>
              <div class="governance-switch">
                <div class="governance-switch-main">
                  <span class="governance-switch-label">允许 auto_batch 补救</span>
                  <span class="governance-switch-desc">
                    默认关。开启后可对低/中危成员一键按基线批量回滚（有 Diff 换版，无 Diff 只恢复切流）。
                  </span>
                </div>
                <a-switch v-model="form.allow_auto_batch_remediation" />
              </div>
            </a-form-item>

            <div class="form-section-head">
              <h3 class="form-section-title">准入与通知</h3>
              <p class="form-section-desc">
                Provider 密钥留空表示保持已存值；Webhook URL 非空即启用异步推送。
              </p>
            </div>
            <a-form-item
              label="发版准入 Provider"
              field="approval_provider"
              tooltip="builtin=站内待办；webhook=外部 OA 回调（站内不可决裁）。"
            >
              <a-select
                v-model="form.approval_provider"
                :options="approvalProviderSelectOptions"
                placeholder="内置审批"
              />
            </a-form-item>
            <a-form-item
              v-if="form.approval_provider === 'webhook'"
              label="Webhook 密钥"
              field="approval_webhook_secret"
              :required="!form.has_approval_webhook_secret"
            >
              <a-input-password
                v-model="form.approval_webhook_secret"
                :placeholder="
                  form.has_approval_webhook_secret
                    ? '已配置密钥，留空保留；输入则覆盖'
                    : '共享密钥'
                "
                allow-clear
              />
            </a-form-item>
            <a-form-item
              v-if="form.approval_provider === 'webhook'"
              label="外部审批入口 URL"
              field="approval_webhook_hint_url"
            >
              <a-input
                v-model="form.approval_webhook_hint_url"
                placeholder="https://oa.example.com/..."
                allow-clear
              />
            </a-form-item>
            <a-form-item label="发版通知 Webhook" field="notify_webhook_url">
              <a-input
                v-model="form.notify_webhook_url"
                placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..."
                allow-clear
              />
            </a-form-item>
          </a-form>
        </div>

        <aside class="policy-aside page-panel">
          <div class="aside-block">
            <h4 class="aside-title">生效预览</h4>
            <p class="aside-text">当前默认档建议路径：</p>
            <div class="aside-path-flow">
              <template v-for="(s, idx) in previewStations" :key="`${s}-${idx}`">
                <span class="aside-path-node">{{ s }}</span>
                <span v-if="idx < previewStations.length - 1" class="aside-path-arrow">→</span>
              </template>
            </div>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">配置清单</h4>
            <div class="aside-checks">
              <div
                v-for="item in asideChecks"
                :key="item.key"
                class="aside-check"
                :class="{ ok: item.ok }"
              >
                {{ item.label }}
              </div>
            </div>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">边界</h4>
            <p class="aside-text">
              不替代单元 <code>deploy_config</code>；服务 language / Dockerfile 仍在应用服务页。
            </p>
          </div>
        </aside>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  APPLICATION_RELEASE_APPROVAL_PROVIDER_OPTIONS,
  ensureApplicationReleaseCatalog,
} from '@/utils/applicationRelease'

const route = useRoute()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'delivery' },
})

const loading = ref(false)
const submitting = ref(false)
const templatesLoading = ref(false)
const templateOptions = ref([])
const namespaceSnapshot = ref(null)

const form = ref({
  default_promote_template_id: undefined,
  allowed_change_ref_patterns: '',
  require_critical_sod_disjoint: false,
  allow_auto_batch_remediation: false,
  approval_provider: 'builtin',
  approval_webhook_secret: '',
  has_approval_webhook_secret: false,
  approval_webhook_hint_url: '',
  notify_webhook_url: '',
  default_path_profile: undefined,
  standard_path_types: '',
  hotfix_path_types: '',
})

const nsTag = computed(
  () =>
    namespaceSnapshot.value?.code ||
    namespaceSnapshot.value?.name?.trim() ||
    '',
)

const pathProfileCards = [
  {
    value: 'standard',
    label: '标准 standard',
    tagline: '完整主轴，日常发版默认',
    examplePath: 'dev → test → staging → pre → prod → dr',
  },
  {
    value: 'hotfix',
    label: '热修 hotfix',
    tagline: '缩短站数，不豁免质量门',
    examplePath: 'test → prod',
  },
]

const activePathProfile = computed(() =>
  String(form.value.default_path_profile || 'standard').trim().toLowerCase() || 'standard',
)

const approvalProviderSelectOptions = computed(() =>
  (APPLICATION_RELEASE_APPROVAL_PROVIDER_OPTIONS || []).map((o) => ({
    value: o.value,
    label: o.hint ? `${o.label}（${o.hint}）` : o.label,
  })),
)

const linesOf = (raw) =>
  String(raw || '')
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)

const previewStations = computed(() => {
  const profile = activePathProfile.value
  const custom =
    profile === 'hotfix' ? linesOf(form.value.hotfix_path_types) : linesOf(form.value.standard_path_types)
  if (custom.length) return custom
  return profile === 'hotfix'
    ? ['test', 'prod']
    : ['dev', 'test', 'staging', 'pre', 'prod', 'dr']
})

const asideChecks = computed(() => [
  { key: 'path', label: '已选路径档', ok: true },
  { key: 'promote', label: '晋升模板', ok: !!form.value.default_promote_template_id },
  { key: 'ref', label: '变更引用约束', ok: linesOf(form.value.allowed_change_ref_patterns).length > 0 },
  { key: 'sod', label: '核心 SoD', ok: !!form.value.require_critical_sod_disjoint },
  { key: 'notify', label: '出站通知', ok: !!String(form.value.notify_webhook_url || '').trim() },
  {
    key: 'webhook',
    label: 'Webhook 准入',
    ok: form.value.approval_provider === 'webhook',
  },
])

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value) return '空间信息加载中'
  if (form.value.approval_provider === 'webhook') {
    const typed = String(form.value.approval_webhook_secret || '').trim()
    if (!typed && !form.value.has_approval_webhook_secret) {
      return 'Webhook 模式请填写共享密钥'
    }
  }
  const notifyURL = String(form.value.notify_webhook_url || '').trim()
  if (notifyURL && !/^https?:\/\//i.test(notifyURL)) {
    return '发版通知 Webhook 须为 http(s) URL'
  }
  const hint = String(form.value.approval_webhook_hint_url || '').trim()
  if (hint && !/^https?:\/\//i.test(hint)) {
    return '外部审批入口须为 http(s) URL'
  }
  return ''
})

const patternsToText = (list) =>
  Array.isArray(list) ? list.filter(Boolean).join('\n') : ''

const textToPatterns = (raw) =>
  String(raw || '')
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)

const fillForm = (policy) => {
  const provider = String(policy?.approval_provider || 'builtin').trim().toLowerCase()
  const defProfile = String(policy?.default_path_profile || '').trim().toLowerCase()
  form.value = {
    default_promote_template_id:
      String(policy?.default_promote_template_id || '').trim() || undefined,
    allowed_change_ref_patterns: patternsToText(policy?.allowed_change_ref_patterns),
    require_critical_sod_disjoint: !!policy?.require_critical_sod_disjoint,
    allow_auto_batch_remediation: !!policy?.allow_auto_batch_remediation,
    approval_provider: provider === 'webhook' ? 'webhook' : 'builtin',
    approval_webhook_secret: '',
    has_approval_webhook_secret: !!policy?.has_approval_webhook_secret,
    approval_webhook_hint_url: String(policy?.approval_webhook_hint_url || ''),
    notify_webhook_url: String(policy?.notify_webhook_url || ''),
    default_path_profile: defProfile === 'hotfix' ? 'hotfix' : defProfile === 'standard' ? 'standard' : undefined,
    standard_path_types: patternsToText(policy?.standard_path_types),
    hotfix_path_types: patternsToText(policy?.hotfix_path_types),
  }
}

const loadTemplates = async () => {
  templatesLoading.value = true
  try {
    const resp = await API.flow.PipelineTemplateList({ page_number: 1, page_size: 200 })
    templateOptions.value = resp?.items || []
  } catch {
    templateOptions.value = []
  } finally {
    templatesLoading.value = false
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    const policy = await API.mdeploy.SpaceReleasePolicyDescribe({ namespace: ns.code })
    fillForm(policy || {})
  } catch {
    namespaceSnapshot.value = null
    Message.error('加载发版策略失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const ns = namespaceSnapshot.value
  if (!ns?.code) return

  const payload = {
    namespace: ns.code,
    default_promote_template_id: String(form.value.default_promote_template_id || '').trim(),
    allowed_change_ref_patterns: textToPatterns(form.value.allowed_change_ref_patterns),
    require_critical_sod_disjoint: !!form.value.require_critical_sod_disjoint,
    allow_auto_batch_remediation: !!form.value.allow_auto_batch_remediation,
    approval_provider: form.value.approval_provider === 'webhook' ? 'webhook' : 'builtin',
    approval_webhook_hint_url: String(form.value.approval_webhook_hint_url || '').trim(),
    notify_webhook_url: String(form.value.notify_webhook_url || '').trim(),
    default_path_profile: String(form.value.default_path_profile || '').trim(),
    standard_path_types: textToPatterns(form.value.standard_path_types),
    hotfix_path_types: textToPatterns(form.value.hotfix_path_types),
  }
  const typedSecret = String(form.value.approval_webhook_secret || '').trim()
  if (payload.approval_provider === 'webhook') {
    if (typedSecret) {
      payload.approval_webhook_secret = typedSecret
    } else if (!form.value.has_approval_webhook_secret) {
      payload.approval_webhook_secret = ''
    }
    // else omit → keep existing
  } else {
    payload.approval_webhook_secret = ''
  }

  try {
    submitting.value = true
    await API.mdeploy.SpaceReleasePolicyUpsert(payload)
    Message.success('发版策略已保存')
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([
    ensureApplicationReleaseCatalog(),
    loadDetail(),
    loadTemplates(),
  ])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.policy-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 16px;
  align-items: start;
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
  color: var(--color-text-1);
}

.form-section-desc {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.form-grid-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.path-profile-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  width: 100%;
}

.path-profile-card {
  text-align: left;
  padding: 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}

.path-profile-card:hover {
  border-color: rgba(var(--primary-6), 0.45);
}

.path-profile-card.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
}

.path-profile-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.path-profile-card-label {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.path-profile-card-hint {
  margin: 0 0 8px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}

.path-profile-card-path {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-2);
  line-height: 1.45;
}

.path-profile-card-path-label {
  display: block;
  margin-bottom: 2px;
  font-size: 11px;
  color: var(--color-text-4);
}

.form-hint {
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.hero-submit-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.submit-block-hint {
  margin: 0;
  font-size: 12px;
  color: rgb(var(--warning-6));
  line-height: 1.4;
  max-width: 240px;
  text-align: right;
}

.governance-switch {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.governance-switch-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.governance-switch-label {
  font-size: 14px;
  color: var(--color-text-1);
}

.governance-switch-desc {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.policy-aside {
  position: sticky;
  top: 16px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.aside-block + .aside-block {
  padding-top: 14px;
  border-top: 1px solid var(--color-border-2);
}

.aside-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.aside-text {
  margin: 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.aside-text code {
  font-size: 11px;
}

.aside-path-flow {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.aside-path-node {
  padding: 2px 8px;
  font-size: 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.aside-path-arrow {
  color: var(--color-text-4);
  font-size: 12px;
}

.aside-checks {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.aside-check {
  padding: 6px 8px;
  font-size: 12px;
  color: var(--color-text-3);
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.aside-check.ok {
  color: rgb(var(--success-6));
  border-color: rgba(var(--success-6), 0.35);
  background: rgba(var(--success-6), 0.06);
}

.disabled-btn-wrap {
  display: inline-block;
}

@media (max-width: 960px) {
  .policy-layout,
  .form-grid-2,
  .path-profile-grid {
    grid-template-columns: 1fr;
  }

  .policy-aside {
    position: static;
  }
}
</style>
