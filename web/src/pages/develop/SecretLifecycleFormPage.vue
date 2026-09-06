<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ secretName || '生命周期与责任人' }}</h1>
            <a-tag color="arcoblue" size="medium">生命周期</a-tag>
          </div>
          <p class="detail-hero-desc">
            配置负责人、维护人、凭证到期与通知；临期提醒会区分「已自动轮转 / 需手动处理」。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.secret:manage">
            <template #default="{ disabled }">
              <a-tooltip
                v-if="disabled || submitBlockReason"
                :content="disabled ? '无权限' : submitBlockReason"
              >
                <span>
                  <a-button type="primary" disabled :loading="submitting">保存</a-button>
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
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="lifecycle-form">
            <div class="detail-blocks">
              <section class="detail-block">
                <h3 class="detail-block-title">责任人</h3>
                <p class="block-lead">负责人主责合规；维护人接收临期与轮转结果通知。</p>
                <div class="form-grid">
                  <a-form-item
                    label="负责人"
                    field="owner_user"
                    :rules="[{ required: true, message: '请填写负责人' }]"
                  >
                    <a-input
                      v-model="form.owner_user"
                      allow-clear
                      placeholder="用户名，默认创建人"
                    />
                  </a-form-item>
                  <a-form-item label="维护人" class="is-full">
                    <a-input-tag
                      v-model="form.maintainer_users"
                      allow-clear
                      placeholder="输入用户名后回车添加"
                    />
                  </a-form-item>
                </div>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">凭证到期</h3>
                <p class="block-lead">
                  可填绝对到期，或相对有效期（自最近轮转/创建起算）；取较早者作为有效到期。
                  L4 须配置到期或已绑定自动轮转。
                </p>
                <div class="form-grid">
                  <a-form-item label="绝对到期">
                    <a-date-picker
                      v-model="form.expires_at"
                      show-time
                      style="width: 100%"
                      placeholder="可选"
                    />
                  </a-form-item>
                  <a-form-item label="相对有效天数">
                    <a-input-number
                      v-model="form.max_age_days"
                      :min="1"
                      :max="3650"
                      placeholder="可选，如 90"
                      style="width: 100%"
                    />
                  </a-form-item>
                  <a-form-item label="过期宽限（天）">
                    <a-input-number
                      v-model="form.grace_days"
                      :min="0"
                      :max="365"
                      style="width: 100%"
                    />
                  </a-form-item>
                </div>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">通知策略</h3>
                <div class="form-grid">
                  <a-form-item label="启用生命周期通知">
                    <a-switch v-model="form.notify_enabled" />
                  </a-form-item>
                  <a-form-item label="逾期继续提醒">
                    <a-switch v-model="form.overdue_enabled" />
                  </a-form-item>
                  <a-form-item label="临期天数" class="is-full">
                    <a-select
                      v-model="form.remind_before_days"
                      multiple
                      allow-clear
                      placeholder="选择提前提醒窗口"
                    >
                      <a-option
                        v-for="d in remindDayOptions"
                        :key="d"
                        :value="d"
                      >
                        提前 {{ d }} 天
                      </a-option>
                    </a-select>
                  </a-form-item>
                  <a-form-item label="通知通道" class="is-full">
                    <a-checkbox-group v-model="form.channels">
                      <a-checkbox
                        v-for="opt in SECRET_NOTIFY_CHANNEL_OPTIONS"
                        :key="opt.value"
                        :value="opt.value"
                      >
                        {{ opt.label }}
                      </a-checkbox>
                    </a-checkbox-group>
                  </a-form-item>
                  <a-form-item label="Webhook URL" class="is-full">
                    <a-input
                      v-model="form.webhook_url"
                      allow-clear
                      placeholder="空则回落空间/平台默认 Webhook"
                    />
                  </a-form-item>
                  <a-form-item label="轮转成功通知">
                    <a-switch v-model="form.notify_on_rotation_success" />
                  </a-form-item>
                  <a-form-item label="轮转失败通知">
                    <a-switch v-model="form.notify_on_rotation_failure" disabled />
                    <template #extra>
                      <span class="option-muted">失败/空转强制通知，不可关闭</span>
                    </template>
                  </a-form-item>
                  <a-form-item label="自动轮转预告">
                    <a-switch v-model="form.notify_rotation_upcoming" />
                    <template #extra>
                      <span class="option-muted">距下次执行进入提前量时通知</span>
                    </template>
                  </a-form-item>
                  <a-form-item label="预告提前小时">
                    <a-input-number
                      v-model="form.upcoming_lead_hours"
                      :min="1"
                      :max="168"
                      style="width: 100%"
                    />
                  </a-form-item>
                  <a-form-item label="待补值滞留天数">
                    <a-input-number
                      v-model="form.pending_stale_days"
                      :min="0"
                      :max="365"
                      style="width: 100%"
                    />
                    <template #extra>
                      <span class="option-muted">pending 超过该天数未补值则告警；0 关闭</span>
                    </template>
                  </a-form-item>
                  <a-form-item label="逾期重提醒间隔(天)">
                    <a-input-number
                      v-model="form.overdue_interval_days"
                      :min="1"
                      :max="30"
                      style="width: 100%"
                    />
                  </a-form-item>
                  <a-form-item label="通知引用方" class="is-full">
                    <a-switch v-model="form.notify_ref_consumers" />
                    <template #extra>
                      <span class="option-muted">
                        开启后，本密钥临期/逾期时向引用本密钥的其他空间责任人发摘要（默认关）
                      </span>
                    </template>
                  </a-form-item>
                  <a-form-item label="逾期升级阈值">
                    <a-input-number
                      v-model="form.escalate_after_overdue_count"
                      :min="0"
                      :max="30"
                      style="width: 100%"
                    />
                    <template #extra>
                      <span class="option-muted">连续 overdue 达到 N 次后通知空间负责人；0 关闭</span>
                    </template>
                  </a-form-item>
                </div>
              </section>

              <section class="detail-block">
                <h3 class="detail-block-title">提醒预览</h3>
                <div class="info-banner">
                  <div class="info-banner-title">{{ previewTitle }}</div>
                  <p class="info-banner-text">{{ previewText }}</p>
                  <p v-if="previewNote" class="info-banner-note">{{ previewNote }}</p>
                  <div v-if="previewMeta" class="info-banner-meta">{{ previewMeta }}</div>
                </div>
                <a-space style="margin-top: 12px">
                  <a-button
                    :loading="previewLoading"
                    @click="refreshPreview"
                  >
                    按当前表单刷新预览
                  </a-button>
                  <PermAction code="flow.secret:manage">
                    <template #default="{ disabled }">
                      <a-tooltip
                        v-if="disabled"
                        content="无权限"
                      >
                        <span>
                          <a-button disabled :loading="testLoading">测试通知</a-button>
                        </span>
                      </a-tooltip>
                      <a-tooltip
                        v-else
                        content="按已保存策略向站内/Webhook 发一条测试消息"
                      >
                        <a-button :loading="testLoading" @click="handleTestNotify">
                          测试通知
                        </a-button>
                      </a-tooltip>
                    </template>
                  </PermAction>
                </a-space>
              </section>
            </div>
          </a-form>
        </div>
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
import { useSecretDomain } from '@/composables/useSecretDomain'
import {
  SECRET_NOTIFY_CHANNEL_OPTIONS,
  ensureSecretCatalog,
  secretNotifyEventLabel,
} from '@/utils/secret'

const route = useRoute()
const { routes } = useSecretDomain()
const secretId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack(() => ({
  name: routes.value.detail,
  params: { id: secretId.value },
}))

const loading = ref(false)
const submitting = ref(false)
const secretName = ref('')
const securityLevel = ref('l1')
const rotationMode = ref('manual')
const remindDayOptions = [1, 3, 7, 14, 30, 60, 90]

const form = ref({
  owner_user: '',
  maintainer_users: [],
  expires_at: undefined,
  max_age_days: undefined,
  grace_days: 0,
  notify_enabled: true,
  overdue_enabled: false,
  remind_before_days: [30, 14, 7, 1],
  channels: ['in_app', 'webhook'],
  webhook_url: '',
  notify_on_rotation_success: true,
  notify_on_rotation_failure: true,
  notify_rotation_upcoming: true,
  upcoming_lead_hours: 24,
  pending_stale_days: 7,
  overdue_interval_days: 1,
  notify_ref_consumers: false,
  escalate_after_overdue_count: 3,
})

const previewLoading = ref(false)
const testLoading = ref(false)
const previewTitle = ref('提醒预览')
const previewText = ref('加载中…')
const previewNote = ref('')
const previewMeta = ref('')

const submitBlockReason = computed(() => {
  if (!String(form.value.owner_user || '').trim()) return '请填写负责人'
  return ''
})
const canSubmit = computed(() => !submitBlockReason.value)

const buildDraftLifecycle = () => ({
  expires_at: form.value.expires_at
    ? new Date(form.value.expires_at).toISOString()
    : null,
  max_age_days: form.value.max_age_days || null,
  grace_days: Number(form.value.grace_days || 0),
  notify: {
    enabled: !!form.value.notify_enabled,
    channels: form.value.channels || [],
    webhook_url: String(form.value.webhook_url || '').trim(),
    remind_before_days: form.value.remind_before_days || [],
    overdue_enabled: !!form.value.overdue_enabled,
    overdue_interval_days: Number(form.value.overdue_interval_days || 1),
    notify_on_rotation_success: !!form.value.notify_on_rotation_success,
    notify_on_rotation_failure: !!form.value.notify_on_rotation_failure,
    notify_rotation_upcoming: !!form.value.notify_rotation_upcoming,
    upcoming_lead_hours: Number(form.value.upcoming_lead_hours || 24),
    pending_stale_days: Number(form.value.pending_stale_days ?? 7),
    notify_ref_consumers: !!form.value.notify_ref_consumers,
    escalate_after_overdue_count: Number(form.value.escalate_after_overdue_count || 0),
    recipients: {
      include_owner: true,
      include_maintainers: true,
      include_create_by: false,
      extra_users: [],
    },
  },
})

const refreshPreview = async () => {
  if (!secretId.value) return
  try {
    previewLoading.value = true
    const data = await API.flow.PreviewSecretNotify(secretId.value, {
      lifecycle_policy: buildDraftLifecycle(),
      owner_user: String(form.value.owner_user || '').trim(),
      maintainer_users: (form.value.maintainer_users || [])
        .map((u) => String(u || '').trim())
        .filter(Boolean),
    })
    previewTitle.value = data?.title || secretNotifyEventLabel(data?.event_type) || '提醒预览'
    previewText.value = data?.body || '暂无预览'
    previewNote.value = data?.note || ''
    const ch = (data?.channels || []).join(' / ') || '—'
    const users = (data?.recipients || []).join('、') || '—'
    previewMeta.value = `事件 ${secretNotifyEventLabel(data?.event_type)} · 通道 ${ch} · 收件 ${users}`
  } catch (e) {
    previewText.value = e?.message || '预览失败'
    previewNote.value = ''
    previewMeta.value = ''
  } finally {
    previewLoading.value = false
  }
}

const handleTestNotify = async () => {
  if (!secretId.value) return
  try {
    testLoading.value = true
    const data = await API.flow.TestSecretNotify(secretId.value)
    const ch = data?.channel_status || {}
    const parts = Object.keys(ch).map((k) => `${k}=${ch[k]}`)
    const detail = parts.length ? `（${parts.join('，')}）` : ''
    if (data?.sent) {
      Message.success(`测试通知已投递${detail}`)
    } else {
      Message.warning(`测试通知未新投递（可能去重）${detail}`)
    }
  } catch (e) {
    Message.error(e?.message || '测试通知失败')
  } finally {
    testLoading.value = false
  }
}

const toDateValue = (raw) => {
  if (!raw) return undefined
  const d = new Date(raw)
  return Number.isNaN(d.getTime()) ? undefined : d
}

const loadDetail = async () => {
  try {
    loading.value = true
    await ensureSecretCatalog()
    const data = await API.flow.SecretDetail(secretId.value)
    secretName.value = data?.secret_name || ''
    securityLevel.value = String(data?.security_level || 'l1').toLowerCase()
    rotationMode.value = String(data?.rotation_policy?.mode || 'manual').toLowerCase()
    const lc = data?.lifecycle_policy || {}
    const notify = lc.notify || {}
    form.value = {
      owner_user: data?.owner_user || data?.create_by || '',
      maintainer_users: Array.isArray(data?.maintainer_users) ? [...data.maintainer_users] : [],
      expires_at: toDateValue(lc.expires_at),
      max_age_days: lc.max_age_days || undefined,
      grace_days: Number(lc.grace_days || 0),
      notify_enabled: notify.enabled !== false,
      overdue_enabled: !!notify.overdue_enabled,
      overdue_interval_days: Number(notify.overdue_interval_days || 1),
      remind_before_days: Array.isArray(notify.remind_before_days) && notify.remind_before_days.length
        ? [...notify.remind_before_days]
        : [30, 14, 7, 1],
      channels: Array.isArray(notify.channels) && notify.channels.length
        ? [...notify.channels]
        : ['in_app', 'webhook'],
      webhook_url: notify.webhook_url || '',
      notify_on_rotation_success: notify.notify_on_rotation_success !== false,
      notify_on_rotation_failure: notify.notify_on_rotation_failure !== false,
      notify_rotation_upcoming: notify.notify_rotation_upcoming !== false,
      upcoming_lead_hours: Number(notify.upcoming_lead_hours || 24),
      pending_stale_days:
        notify.pending_stale_days === 0 || notify.pending_stale_days
          ? Number(notify.pending_stale_days)
          : 7,
      notify_ref_consumers: !!notify.notify_ref_consumers,
      escalate_after_overdue_count: Number(
        notify.escalate_after_overdue_count ?? 3,
      ),
    }
    await refreshPreview()
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (!canSubmit.value) {
    Message.warning('请填写负责人')
    return
  }
  const level = securityLevel.value
  const hasExpiry = Boolean(form.value.expires_at) || Number(form.value.max_age_days || 0) > 0
  const hasAuto = rotationMode.value === 'automatic'
  if (level === 'l4' && !hasExpiry && !hasAuto) {
    Message.error('L4 必须配置到期（绝对/相对）或绑定自动轮转')
    return
  }
  try {
    submitting.value = true
    await API.flow.UpdateSecretOwners(secretId.value, {
      owner_user: String(form.value.owner_user || '').trim(),
      maintainer_users: (form.value.maintainer_users || [])
        .map((u) => String(u || '').trim())
        .filter(Boolean),
    })
    await API.flow.UpdateSecretLifecycle(secretId.value, {
      lifecycle_policy: buildDraftLifecycle(),
    })
    Message.success('生命周期与责任人已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(loadDetail)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.lifecycle-form {
  width: 100%;
}

.block-lead {
  margin: 0 0 16px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 24px;
}

.form-grid .is-full {
  grid-column: 1 / -1;
}

.option-muted {
  color: var(--color-text-3);
  font-size: 12px;
}

.info-banner {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.info-banner-title {
  font-weight: 600;
  margin-bottom: 6px;
}

.info-banner-text {
  margin: 0;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.55;
  white-space: pre-line;
}

.info-banner-note {
  margin: 8px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}

.info-banner-meta {
  margin-top: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
