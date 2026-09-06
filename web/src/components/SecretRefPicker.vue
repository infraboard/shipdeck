<template>
  <div class="secret-ref-picker">
    <div class="secret-ref-row">
      <a-select
        :model-value="parsed.secretName"
        placeholder="选择 Secret"
        allow-search
        allow-clear
        :loading="loading"
        class="secret-select"
        @change="onSecretChange"
        @clear="onClear"
      >
        <a-option
          v-for="item in secrets"
          :key="item.secret_name"
          :value="item.secret_name"
        >
          {{ item.secret_name }}
          <span v-if="item.secret_desc" class="opt-muted">{{ item.secret_desc }}</span>
        </a-option>
      </a-select>
      <a-select
        :model-value="parsed.field"
        placeholder="选择字段"
        allow-search
        allow-clear
        :disabled="!parsed.secretName"
        class="field-select"
        @change="onFieldChange"
        @clear="onFieldClear"
      >
        <a-option
          v-for="opt in fieldOptions"
          :key="opt.value"
          :value="opt.value"
        >
          {{ opt.label }}
        </a-option>
      </a-select>
    </div>
    <div v-if="modelValue" class="secret-ref-preview">
      <code>{{ modelValue }}</code>
    </div>
    <div v-if="authHint" class="secret-ref-hint">
      <span>{{ authHint }}</span>
      <template v-if="canQuickAuth">
        <a-button
          type="text"
          size="mini"
          class="auth-action"
          :loading="authorizing"
          @click="quickAuthorize"
        >
          一键授权给当前{{ resourceKindLabel }}
        </a-button>
        <a-button type="text" size="mini" class="auth-action" @click="goAccessEdit">
          打开访问策略
        </a-button>
      </template>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import { secretRouteNames } from '@/composables/useSecretDomain'
import {
  accessPolicyToPayload,
  formatSecretRef,
  normalizeAccessPolicy,
  parseSecretRef,
  secretRefFieldOptions,
} from '@/utils/secret'

const props = defineProps({
  modelValue: { type: String, default: '' },
  /** Secret 列表（含 secret_name / metadata） */
  secrets: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  /** 期望产品域 delivery|ops；用于提示串域 */
  expectedDomain: { type: String, default: '' },
  /** 当前资源类型，用于提示是否已在白名单（可选） */
  resourceKind: { type: String, default: '' },
  /** 当前资源 Id（一键授权写入白名单） */
  resourceId: { type: String, default: '' },
  /** 当前资源编码名（一键授权写入白名单） */
  resourceName: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue', 'authorized'])

const router = useRouter()
const authorizing = ref(false)

const parsed = computed(() => {
  const hit = parseSecretRef(props.modelValue)
  if (hit) return hit
  return { secretName: '', field: '' }
})

const selectedSecret = computed(() =>
  (props.secrets || []).find((s) => s.secret_name === parsed.value.secretName) || null,
)

const resourceKindLabel = computed(() => {
  const k = String(props.resourceKind || '').toLowerCase()
  if (k === 'job') return 'Job'
  if (k === 'application') return '应用'
  if (k === 'deploy_unit') return '部署单元'
  if (k === 'pipeline') return '流水线'
  return k || '资源'
})

const needsAuth = computed(() => {
  const sec = selectedSecret.value
  if (!sec) return false
  const domain = String(sec.domain || 'delivery').toLowerCase()
  const expected = String(props.expectedDomain || '').toLowerCase()
  if (expected && domain && domain !== expected) return false
  const mode = String(sec.access_policy?.mode || '').toLowerCase()
  const rules = sec.access_policy?.rules || []
  const kind = String(props.resourceKind || '').toLowerCase()
  if (mode === 'allowlist' && rules.length === 0 && !sec.owner_service_account_id) return true
  if (mode === 'allowlist' && kind && rules.length) {
    const anyKind = rules.some((r) => String(r.resource_kind || '').toLowerCase() === kind)
    if (!anyKind && !sec.owner_service_account_id) return true
  }
  return false
})

const canQuickAuth = computed(
  () =>
    needsAuth.value &&
    !!selectedSecret.value?.id &&
    !!String(props.resourceKind || '').trim() &&
    (!!String(props.resourceId || '').trim() || !!String(props.resourceName || '').trim()),
)

const authHint = computed(() => {
  const sec = selectedSecret.value
  if (!sec) return ''
  const domain = String(sec.domain || 'delivery').toLowerCase()
  const expected = String(props.expectedDomain || '').toLowerCase()
  if (expected && domain && domain !== expected) {
    return `域不匹配：该 Secret 属于 ${domain}，当前场景期望 ${expected}，部署/运行时将被拒绝。`
  }
  const mode = String(sec.access_policy?.mode || '').toLowerCase()
  const rules = sec.access_policy?.rules || []
  if (mode === 'allowlist' && rules.length === 0 && !sec.owner_service_account_id) {
    return '访问白名单为空：请先授权当前资源，否则无法取明文。'
  }
  const kind = String(props.resourceKind || '').toLowerCase()
  if (mode === 'allowlist' && kind && rules.length) {
    const anyKind = rules.some((r) => String(r.resource_kind || '').toLowerCase() === kind)
    if (!anyKind && !sec.owner_service_account_id) {
      return `访问策略未包含 ${kind}：运行/部署时可能因未授权被拒绝。`
    }
  }
  return ''
})

const fieldOptions = computed(() => {
  const opts = secretRefFieldOptions(selectedSecret.value)
  const cur = parsed.value.field
  if (cur && !opts.some((o) => o.value === cur)) {
    opts.push({ value: cur, label: `${cur}（当前引用）` })
  }
  return opts
})

const emitRef = (secretName, field) => {
  emit('update:modelValue', formatSecretRef(secretName, field))
}

const onSecretChange = (name) => {
  const n = String(name || '').trim()
  if (!n) {
    emit('update:modelValue', '')
    return
  }
  const sec = (props.secrets || []).find((s) => s.secret_name === n)
  const fields = secretRefFieldOptions(sec)
  const keep = parsed.value.field
  const nextField = fields.some((o) => o.value === keep) ? keep : 'value'
  emitRef(n, nextField)
}

const onClear = () => {
  emit('update:modelValue', '')
}

const onFieldChange = (field) => {
  const f = String(field || '').trim()
  if (!parsed.value.secretName || !f) {
    if (!parsed.value.secretName) emit('update:modelValue', '')
    return
  }
  emitRef(parsed.value.secretName, f)
}

const onFieldClear = () => {
  if (!parsed.value.secretName) {
    emit('update:modelValue', '')
    return
  }
  emitRef(parsed.value.secretName, 'value')
}

const accessRouteName = () => {
  const domain = String(selectedSecret.value?.domain || props.expectedDomain || 'delivery').toLowerCase()
  return secretRouteNames(domain === 'ops' ? 'ops' : 'delivery').access
}

const goAccessEdit = () => {
  const sec = selectedSecret.value
  if (!sec?.id) return
  router.push({
    name: accessRouteName(),
    params: { id: sec.id },
    query: {
      resource_kind: props.resourceKind || undefined,
      resource_id: props.resourceId || undefined,
      resource_name: props.resourceName || undefined,
    },
  })
}

const quickAuthorize = async () => {
  const sec = selectedSecret.value
  const kind = String(props.resourceKind || '').trim().toLowerCase()
  const rid = String(props.resourceId || '').trim()
  const rname = String(props.resourceName || '').trim()
  if (!sec?.id || !kind || (!rid && !rname)) {
    Message.warning('缺少当前资源信息，请改用「打开访问策略」')
    return
  }
  try {
    authorizing.value = true
    const detail = await API.flow.SecretDetail(sec.id)
    const level = String(detail?.security_level || 'l1').toLowerCase()
    const pol = normalizeAccessPolicy(detail?.access_policy, level)
    pol.mode = 'allowlist'
    if (!Array.isArray(pol.rules)) pol.rules = []
    let rule = pol.rules.find((r) => String(r.resource_kind || '').toLowerCase() === kind)
    if (!rule) {
      rule = { resource_kind: kind, resource_ids: [], resource_names: [] }
      pol.rules.push(rule)
    }
    if (rid && !(rule.resource_ids || []).includes(rid)) {
      rule.resource_ids = [...(rule.resource_ids || []), rid]
    }
    if (rname && !(rule.resource_names || []).includes(rname)) {
      rule.resource_names = [...(rule.resource_names || []), rname]
    }
    await API.flow.UpdateSecretAccess(sec.id, {
      access_policy: accessPolicyToPayload(pol),
    })
    // 就地刷新列表项策略，避免整页重拉
    if (sec.access_policy) {
      sec.access_policy = { ...pol }
    }
    Message.success(`已授权给当前${resourceKindLabel.value}`)
    emit('authorized', { secretId: sec.id, resourceKind: kind })
  } catch (e) {
    Message.error(e?.message || '授权失败，请打开访问策略手动配置')
  } finally {
    authorizing.value = false
  }
}
</script>

<style scoped>
.secret-ref-picker {
  width: 100%;
}

.secret-ref-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.secret-select {
  flex: 1.2;
  min-width: 0;
}

.field-select {
  flex: 1;
  min-width: 0;
}

.opt-muted {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}

.secret-ref-preview {
  margin-top: 6px;
}

.secret-ref-preview code {
  font-size: 12px;
  color: var(--color-text-2);
  background: var(--color-fill-2);
  padding: 2px 6px;
}

.secret-ref-hint {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.5;
  color: rgb(var(--orange-6));
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
}

.auth-action {
  padding: 0 4px;
  height: auto;
  color: rgb(var(--primary-6));
}
</style>
