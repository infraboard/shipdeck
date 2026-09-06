<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ secretName || '访问策略' }}</h1>
            <a-tag color="orangered" size="medium">访问策略</a-tag>
            <a-tag :color="secretSecurityLevelColor(securityLevel)" size="medium">
              {{ secretSecurityLevelLabel(securityLevel) }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            配置谁可以取本密钥明文；与密钥值、轮转配置分离。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.secret:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                保存访问策略
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-alert
            v-if="needsRotationReminder"
            type="warning"
            class="rotation-reminder"
            :show-icon="true"
            banner
          >
            L4 绝密建议配置自动轮转，当前为手动模式。不影响保存访问策略，请按需前往设置。
            <template #action>
              <a-button type="primary" size="mini" @click="goRotationEdit">去配置</a-button>
            </template>
          </a-alert>
          <a-form :model="form" layout="vertical" class="access-form">
            <div class="detail-blocks">
              <section class="detail-block">
                <h3 class="detail-block-title">访问模式</h3>
                <p class="block-lead">
                  {{
                    securityLevel === 'l1'
                      ? '当前为 L1，可在开放与白名单之间切换。'
                      : `当前为 ${secretSecurityLevelLabel(securityLevel)}，已强制使用白名单。`
                  }}
                </p>
                <div class="mode-grid" :class="{ 'is-locked': securityLevel !== 'l1' }">
                  <button
                    v-for="opt in SECRET_ACCESS_MODE_OPTIONS"
                    :key="opt.value"
                    type="button"
                    class="mode-card"
                    :class="{
                      'is-active': form.mode === opt.value,
                      'is-disabled': securityLevel !== 'l1' && opt.value === 'open',
                    }"
                    :disabled="securityLevel !== 'l1' && opt.value === 'open'"
                    @click="selectMode(opt.value)"
                  >
                    <div class="mode-card-top">
                      <span class="mode-card-title">{{ opt.label }}</span>
                      <span
                        v-if="form.mode === opt.value"
                        class="mode-card-check"
                        aria-hidden="true"
                      />
                    </div>
                    <p class="mode-card-desc">{{ opt.desc }}</p>
                  </button>
                </div>
              </section>

              <section v-if="form.mode === 'open'" class="detail-block">
                <h3 class="detail-block-title">开放访问说明</h3>
                <div class="open-banner">
                  <div class="open-banner-title">同空间资源均可取明文</div>
                  <p class="open-banner-text">
                    不限制 Job / 流水线等调用方。适合低敏感、仅作连通性或开发调试的密钥；上线前建议切到白名单并收紧规则。
                  </p>
                </div>
              </section>

              <section v-else class="detail-block">
                <h3 class="detail-block-title">白名单规则</h3>
                <p class="block-lead">
                  共 {{ form.rules.length }} 条。被授权资源可选「任意对象」或具体资源
                  <template v-if="securityLevel === 'l4'">（L4 不可选任意对象，须指定具体资源）</template>。
                  从列表选择，禁止手填以免写错。
                </p>

                <div v-if="form.rules.length" class="rule-list">
                  <div
                    v-for="(rule, idx) in form.rules"
                    :key="idx"
                    class="rule-card"
                  >
                    <div class="rule-card-head">
                      <div class="rule-card-identity">
                        <span class="rule-index">{{ idx + 1 }}</span>
                        <span class="rule-card-title">规则 {{ idx + 1 }}</span>
                        <a-tag size="small" color="arcoblue">
                          {{ resourceKindLabel(rule.resource_kind) }}
                        </a-tag>
                      </div>
                      <a-button
                        type="text"
                        status="danger"
                        size="mini"
                        @click="removeRule(idx)"
                      >
                        删除
                      </a-button>
                    </div>

                    <div class="rule-fields">
                      <a-form-item label="资源类型" class="rule-field">
                        <a-select
                          v-model="rule.resource_kind"
                          @change="onRuleKindChange(rule)"
                        >
                          <a-option
                            v-for="opt in SECRET_RESOURCE_KIND_OPTIONS"
                            :key="opt.value"
                            :value="opt.value"
                          >
                            {{ opt.label }}
                          </a-option>
                        </a-select>
                      </a-form-item>
                      <a-form-item
                        label="被授权资源"
                        class="rule-field is-full"
                        :tooltip="
                          securityLevel === 'l4'
                            ? 'L4 必须指定至少一个具体资源，不可选任意对象'
                            : '可选「任意对象」或具体资源；二者互斥'
                        "
                      >
                        <a-select
                          :model-value="authorizedModel(rule)"
                          multiple
                          allow-search
                          allow-clear
                          :loading="isKindLoading(rule.resource_kind)"
                          :placeholder="
                            securityLevel === 'l4'
                              ? '请选择具体被授权资源'
                              : '请选择任意对象或具体资源'
                          "
                          :fallback-option="false"
                          @update:model-value="(v) => setAuthorizedModel(rule, v)"
                        >
                          <a-option
                            :value="ANY_RESOURCE"
                            :disabled="securityLevel === 'l4'"
                          >
                            任意对象
                            <span class="option-muted">该类型下全部</span>
                          </a-option>
                          <a-option
                            v-for="opt in idOptionsForRule(rule)"
                            :key="`id:${opt.id}`"
                            :value="opt.id"
                          >
                            {{ opt.label }}
                            <span v-if="opt.sub" class="option-muted">{{ opt.sub }}</span>
                          </a-option>
                        </a-select>
                      </a-form-item>
                    </div>

                    <p class="rule-preview">
                      {{ rulePreview(rule) }}
                    </p>
                  </div>

                  <div class="rule-list-actions">
                    <a-button long class="rule-add-btn" @click="addRule">
                      <template #icon><icon-plus /></template>
                      添加规则
                    </a-button>
                  </div>
                </div>

                <div v-else class="rule-empty">
                  <div class="rule-empty-title">尚未添加规则</div>
                  <p class="rule-empty-text">
                    当前默认拒绝全部取密。添加规则后，仅匹配的资源可以取明文。
                  </p>
                  <a-button type="primary" @click="addRule">
                    <template #icon><icon-plus /></template>
                    添加第一条规则
                  </a-button>
                </div>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">等级约束</h3>
                <ul class="hint-list">
                  <li>
                    <span class="hint-level">L1</span>
                    可选开放或白名单；白名单规则可为空（等同暂不收紧）。
                  </li>
                  <li>
                    <span class="hint-level">L2 / L3</span>
                    必须白名单；规则可为空（默认全部拒绝），添加规则后仅匹配资源可取明文。
                  </li>
                  <li>
                    <span class="hint-level">L4</span>
                    必须白名单；有规则时每条须指定具体被授权资源（「任意对象」不可用）；无规则时默认拒绝。
                  </li>
                </ul>
              </section>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSecretDomain } from '@/composables/useSecretDomain'
import token from '@/stores/token'
import {
  SECRET_ACCESS_MODE_OPTIONS,
  SECRET_RESOURCE_KIND_OPTIONS,
  accessPolicyToPayload,
  defaultAccessPolicy,
  ensureSecretCatalog,
  normalizeAccessPolicy,
  resourceKindLabel,
  secretNeedsRotationReminder,
  secretSecurityLevelColor,
  secretSecurityLevelLabel,
} from '@/utils/secret'

const route = useRoute()
const router = useRouter()
const { routes } = useSecretDomain()
const secretId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({
  name: routes.value.detail,
  params: { id: String(route.params.id || '') },
  query: { tab: 'access' },
})

const loading = ref(false)
const submitting = ref(false)
const secretName = ref('')
const securityLevel = ref('l1')
const rotationPolicy = ref(null)
const needsRotationReminder = computed(() =>
  secretNeedsRotationReminder(securityLevel.value, rotationPolicy.value),
)

const form = ref(defaultAccessPolicy('l1'))

const goRotationEdit = () => {
  router.push({ name: routes.value.rotation, params: { id: secretId.value } })
}

/** @type {import('vue').Ref<Record<string, Array<{id:string,name:string,label:string,sub:string}>>>} */
const optionsByKind = ref({})
/** @type {import('vue').Ref<Record<string, boolean>>} */
const loadingByKind = ref({})

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 12 ? `${s.slice(0, 8)}…` : s
}

const resourceLabel = (item, kind) => {
  if (!item) return ''
  if (kind === 'environment' || kind === 'application') {
    return item.display_name || item.name || item.id || ''
  }
  if (kind === 'facility') {
    return item.name || item.id || ''
  }
  if (kind === 'service_account') {
    return item.display_name || item.user_name || item.name || item.id || ''
  }
  if (kind === 'deploy_unit') {
    return item.display_name || item.name || item.id || ''
  }
  // job / pipeline
  return item.display_name || item.name || item.id || ''
}

const mapItems = (items, kind) => {
  return (items || [])
    .map((item) => {
      const id = String(item?.id || '').trim()
      if (!id) return null
      const label = String(resourceLabel(item, kind) || id).trim()
      // name 存资源编码（Job/Pipeline 用 name；环境/应用用 name），用于白名单按名匹配
      const code = String(item?.name || '').trim()
      const name = code || label
      let sub = shortId(id)
      if (kind === 'facility' && item._envLabel) {
        sub = item._envLabel
      } else if (code && label && code !== label) {
        sub = code
      }
      return { id, name, label, sub }
    })
    .filter(Boolean)
}

const fetchFacilitiesAcrossEnvs = async () => {
  const envsResp = await API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 })
  const envs = envsResp?.items || []
  const batches = await Promise.all(
    envs.map(async (env) => {
      try {
        const resp = await API.cmdb.FacilityList({
          environment_id: env.id,
          page_size: 200,
          page_number: 1,
        })
        const envLabel = env.display_name || env.name || env.id
        return (resp?.items || []).map((f) => ({ ...f, _envLabel: envLabel }))
      } catch {
        return []
      }
    }),
  )
  return batches.flat()
}

const fetchKindOptions = async (kind) => {
  const k = String(kind || '').toLowerCase()
  if (!k) return []
  const params = { page_size: 200, page_number: 1 }
  let items = []
  switch (k) {
    case 'job': {
      const resp = await API.flow.JobList(params)
      items = resp?.items || []
      break
    }
    case 'pipeline': {
      // 流水线模板以 purpose=pipeline 的 Job 为准
      const resp = await API.flow.JobList({ ...params, purpose: 'pipeline' })
      items = resp?.items || []
      break
    }
    case 'application': {
      const resp = await API.flow.ApplicationList(params)
      items = resp?.items || []
      break
    }
    case 'environment': {
      const resp = await API.cmdb.EnvironmentList(params)
      items = resp?.items || []
      break
    }
    case 'facility':
      items = await fetchFacilitiesAcrossEnvs()
      break
    case 'service_account': {
      const nsCode = token.value?.namespace_name || ''
      const mine = await API.mcenter.MyNamespaceList()
      const nsItems = mine?.items || mine || []
      const ns = (Array.isArray(nsItems) ? nsItems : []).find(
        (n) => n.code === nsCode || n.name === nsCode,
      )
      if (!ns?.id) {
        items = []
        break
      }
      const resp = await API.mcenter.ServiceAccountList(ns.id, params)
      items = resp?.items || []
      break
    }
    case 'deploy_unit': {
      const resp = await API.mdeploy.DeployUnitList(params)
      items = resp?.items || []
      break
    }
    default:
      return []
  }
  return mapItems(items, k)
}

const ensureKindOptions = async (kind) => {
  const k = String(kind || '').toLowerCase()
  if (!k) return
  if (optionsByKind.value[k] || loadingByKind.value[k]) return
  loadingByKind.value = { ...loadingByKind.value, [k]: true }
  try {
    const items = await fetchKindOptions(k)
    optionsByKind.value = { ...optionsByKind.value, [k]: items }
  } catch {
    optionsByKind.value = { ...optionsByKind.value, [k]: [] }
  } finally {
    loadingByKind.value = { ...loadingByKind.value, [k]: false }
  }
}

const isKindLoading = (kind) => !!loadingByKind.value[String(kind || '').toLowerCase()]

/** 哨兵值：表示该类型下任意对象；落库时 resource_ids / names 为空 */
const ANY_RESOURCE = '__any__'

const authorizedModel = (rule) => {
  const ids = rule?.resource_ids || []
  if (!ids.length) {
    // L4 不允许任意对象，空选择保持空以便校验提示
    return securityLevel.value === 'l4' ? [] : [ANY_RESOURCE]
  }
  return ids
}

const setAuthorizedModel = (rule, values) => {
  const next = Array.isArray(values) ? values.filter(Boolean) : []
  const wasAny = !(rule.resource_ids || []).length
  const hasAny = next.includes(ANY_RESOURCE)
  const specifics = next.filter((v) => v !== ANY_RESOURCE)

  if (!next.length) {
    // 清空：非 L4 回落任意对象；L4 保持空待选
    rule.resource_ids = []
    rule.resource_names = []
    return
  }

  if (hasAny && specifics.length) {
    if (wasAny || securityLevel.value === 'l4') {
      // 原先是任意 / 或 L4：保留具体资源
      rule.resource_ids = specifics
    } else {
      // 原先是具体资源，又点了任意 → 切到任意
      rule.resource_ids = []
    }
  } else if (hasAny) {
    if (securityLevel.value === 'l4') {
      rule.resource_ids = specifics
    } else {
      rule.resource_ids = []
    }
  } else {
    rule.resource_ids = specifics
  }
  syncAuthorizedNames(rule)
}

const idOptionsForRule = (rule) => {
  const kind = String(rule?.resource_kind || '').toLowerCase()
  const base = optionsByKind.value[kind] || []
  const known = new Set(base.map((o) => o.id))
  const orphans = (rule?.resource_ids || [])
    .filter((id) => id && !known.has(id))
    .map((id) => ({
      id,
      name: id,
      label: '未找到资源',
      sub: shortId(id),
    }))
  return [...orphans, ...base]
}

/** 由所选资源同步名称，保存时写入资源编码（非展示名），以便 RunTask 按 RefJobName 匹配 */
const syncAuthorizedNames = (rule) => {
  if (!rule) return
  const opts = idOptionsForRule(rule)
  const names = []
  for (const id of rule.resource_ids || []) {
    const hit = opts.find((o) => o.id === id)
    if (!hit) continue
    // 优先编码 name；勿用展示名落库（否则与 job/tencent_lighthouse_sync 对不上）
    if (hit.name && hit.name !== id) names.push(hit.name)
    else if (hit.label && hit.label !== '未找到资源' && hit.label !== id) names.push(hit.label)
  }
  rule.resource_names = [...new Set(names)]
}

/** 历史仅有名称时，在选项加载后反查为 ID */
const reconcileRuleSelection = (rule) => {
  if (!rule) return
  const kind = String(rule.resource_kind || '').toLowerCase()
  const opts = optionsByKind.value[kind] || []
  if (!(rule.resource_ids || []).length && (rule.resource_names || []).length) {
    const ids = []
    for (const name of rule.resource_names) {
      const hit = opts.find((o) => o.name === name || o.label === name)
      if (hit) ids.push(hit.id)
    }
    rule.resource_ids = ids
  }
  syncAuthorizedNames(rule)
}

const preloadRuleKinds = async (rules) => {
  const kinds = [...new Set((rules || []).map((r) => String(r.resource_kind || '').toLowerCase()))]
  await Promise.all(kinds.map((k) => ensureKindOptions(k)))
  for (const rule of rules || []) reconcileRuleSelection(rule)
}

const selectMode = (mode) => {
  if (securityLevel.value !== 'l1' && mode === 'open') return
  form.value.mode = mode
  if (mode === 'allowlist' && !Array.isArray(form.value.rules)) {
    form.value.rules = []
  }
}

const addRule = () => {
  form.value.rules.push({
    resource_kind: 'job',
    resource_ids: [],
    resource_names: [],
  })
  ensureKindOptions('job')
}

const removeRule = (idx) => {
  form.value.rules.splice(idx, 1)
}

const onRuleKindChange = (rule) => {
  rule.resource_ids = []
  rule.resource_names = []
  ensureKindOptions(rule.resource_kind)
}

const rulePreview = (rule) => {
  const kind = resourceKindLabel(rule.resource_kind)
  const ids = rule.resource_ids || []
  if (!ids.length) {
    if (securityLevel.value === 'l4') return `预览：${kind} · 尚未选择被授权资源`
    return `预览：任意 ${kind}`
  }
  const labels = ids.map((id) => {
    const hit = idOptionsForRule(rule).find((o) => o.id === id)
    return hit?.label && hit.label !== '未找到资源' ? hit.label : shortId(id)
  })
  return `预览：${kind} · 授权 ${labels.join(' / ')}`
}

watch(securityLevel, (level) => {
  if (level !== 'l1') {
    form.value.mode = 'allowlist'
    if (!Array.isArray(form.value.rules)) {
      form.value.rules = []
    }
  }
})

watch(
  () => form.value.mode,
  (mode) => {
    if (mode === 'allowlist') preloadRuleKinds(form.value.rules)
  },
)

const loadDetail = async () => {
  if (!secretId.value) return
  try {
    loading.value = true
    const data = await API.flow.SecretDetail(secretId.value)
    secretName.value = data?.secret_name || ''
    securityLevel.value = String(data?.security_level || 'l1').toLowerCase()
    rotationPolicy.value = data?.rotation_policy || null
    form.value = normalizeAccessPolicy(data?.access_policy, securityLevel.value)
    applyPrefillFromQuery()
    if (form.value.mode === 'allowlist') {
      await preloadRuleKinds(form.value.rules)
    }
  } finally {
    loading.value = false
  }
}

/** 从 SecretRefPicker「打开访问策略」带入的资源预填 */
const applyPrefillFromQuery = () => {
  const kind = String(route.query.resource_kind || '').trim().toLowerCase()
  const rid = String(route.query.resource_id || '').trim()
  const rname = String(route.query.resource_name || '').trim()
  if (!kind || (!rid && !rname)) return
  if (securityLevel.value !== 'l1') {
    form.value.mode = 'allowlist'
  }
  if (form.value.mode !== 'allowlist') return
  if (!Array.isArray(form.value.rules)) form.value.rules = []
  let rule = form.value.rules.find((r) => String(r.resource_kind || '').toLowerCase() === kind)
  if (!rule) {
    rule = { resource_kind: kind, resource_ids: [], resource_names: [] }
    form.value.rules.push(rule)
  }
  if (rid && !(rule.resource_ids || []).includes(rid)) {
    rule.resource_ids = [...(rule.resource_ids || []), rid]
  }
  if (rname && !(rule.resource_names || []).includes(rname)) {
    rule.resource_names = [...(rule.resource_names || []), rname]
  }
  ensureKindOptions(kind)
}

const validate = () => {
  const level = securityLevel.value
  if (level !== 'l1' && form.value.mode !== 'allowlist') {
    return 'L2 及以上访问模式须为白名单'
  }
  if (level === 'l4') {
    for (const r of form.value.rules || []) {
      if (!(r.resource_ids || []).length) {
        return 'L4 每条访问规则必须指定被授权资源'
      }
    }
  }
  return ''
}

const handleSubmit = async () => {
  const err = validate()
  if (err) {
    Message.error(err)
    return
  }
  const level = securityLevel.value
  if (level !== 'l1' && !(form.value.rules || []).length) {
    Message.warning('当前无白名单规则：默认拒绝全部取密，确认保存后请再添加规则')
  }
  try {
    submitting.value = true
    for (const rule of form.value.rules || []) syncAuthorizedNames(rule)
    await API.flow.UpdateSecretAccess(secretId.value, {
      access_policy: accessPolicyToPayload(form.value),
    })
    Message.success('访问策略已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureSecretCatalog()
  await loadDetail()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.rotation-reminder {
  margin-bottom: 16px;
}

.access-form {
  width: 100%;
}

.block-lead {
  margin: -4px 0 14px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.mode-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.mode-card {
  display: block;
  width: 100%;
  text-align: left;
  padding: 14px 16px;
  margin: 0;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  background: var(--color-bg-2);
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
  font: inherit;
  color: inherit;
}

.mode-card:hover:not(:disabled) {
  border-color: rgb(var(--primary-5));
}

.mode-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.mode-card.is-disabled,
.mode-card:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.mode-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.mode-card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.mode-card-check {
  width: 8px;
  height: 8px;
  background: rgb(var(--primary-6));
}

.mode-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.open-banner {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.open-banner-title {
  margin-bottom: 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.open-banner-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.rule-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.rule-list-actions {
  display: flex;
  padding-top: 2px;
}

.rule-add-btn {
  width: 100%;
  border-style: dashed;
}

.rule-card {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.rule-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--color-border-1);
  background: var(--color-fill-1);
}

.rule-card-identity {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.rule-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
  background: var(--color-fill-3);
}

.rule-card-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}

.rule-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
  padding: 12px 14px 0;
}

.rule-field.is-full {
  grid-column: 1 / -1;
}

.rule-fields :deep(.arco-form-item) {
  margin-bottom: 12px;
}

.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.rule-preview {
  margin: 0;
  padding: 0 14px 12px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.rule-empty {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  padding: 28px 20px;
  border: 1px dashed var(--color-border-2);
  background: var(--color-fill-1);
}

.rule-empty-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.rule-empty-text {
  margin: 0 0 4px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.hint-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hint-list li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.hint-level {
  flex: 0 0 auto;
  min-width: 52px;
  padding: 1px 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-1);
  background: var(--color-fill-2);
  text-align: center;
}

@media (max-width: 768px) {
  .mode-grid,
  .rule-fields {
    grid-template-columns: 1fr;
  }
}
</style>
