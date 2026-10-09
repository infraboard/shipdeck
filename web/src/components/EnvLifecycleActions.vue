<template>
  <div v-if="actions.length" class="env-lifecycle-actions">
    <PermAction code="cmdb.env:manage">
      <template #default="{ disabled }">
        <a-dropdown
          v-model:popup-visible="menuVisible"
          trigger="click"
          position="br"
          :disabled="disabled || transitioning"
          :popup-max-height="false"
          content-class="env-lifecycle-popup"
        >
          <a-button type="primary" :disabled="disabled" :loading="transitioning">
            状态流转
            <icon-down />
          </a-button>
          <template #content>
            <div class="lifecycle-panel" @click.stop>
              <div class="lifecycle-panel-head">
                <div class="lifecycle-panel-head-text">
                  <span class="lifecycle-panel-kicker">生命周期</span>
                  <span class="lifecycle-panel-title">选择下一动作</span>
                </div>
                <a-tag size="small" :color="envStatusTagColor(env?.status)">
                  {{ envStatusLabel(env?.status) }}
                </a-tag>
              </div>
              <p v-if="isSetupStatus" class="lifecycle-panel-note">
                筹备中为起始状态，完成后进入可用；若不再使用可选放弃筹备。
              </p>

              <div v-if="forwardActions.length" class="lifecycle-section">
                <div class="lifecycle-section-label">流转</div>
                <button
                  v-for="action in forwardActions"
                  :key="`fwd-${action.to}`"
                  type="button"
                  class="lifecycle-item"
                  @click="onActionClick(action)"
                >
                  <div class="lifecycle-item-body">
                    <span class="lifecycle-item-title">{{ action.label }}</span>
                    <span class="lifecycle-item-desc">{{ action.description }}</span>
                  </div>
                  <span class="lifecycle-item-target">
                    {{ envStatusLabel(action.to) }}
                    <icon-right class="lifecycle-item-arrow" />
                  </span>
                </button>
              </div>

              <div v-if="rollbackActions.length" class="lifecycle-section">
                <div class="lifecycle-section-label">回退</div>
                <button
                  v-for="action in rollbackActions"
                  :key="`rb-${action.to}`"
                  type="button"
                  class="lifecycle-item is-rollback"
                  @click="onActionClick(action)"
                >
                  <div class="lifecycle-item-body">
                    <span class="lifecycle-item-title">
                      <icon-undo class="lifecycle-item-icon" />
                      {{ action.label }}
                    </span>
                    <span class="lifecycle-item-desc">{{ action.description }}</span>
                  </div>
                  <span class="lifecycle-item-target">
                    {{ envStatusLabel(action.to) }}
                    <icon-right class="lifecycle-item-arrow" />
                  </span>
                </button>
              </div>

              <div v-if="otherActions.length" class="lifecycle-section">
                <div class="lifecycle-section-label">其他</div>
                <button
                  v-for="action in otherActions"
                  :key="`other-${action.to}`"
                  type="button"
                  class="lifecycle-item is-danger"
                  @click="onActionClick(action)"
                >
                  <div class="lifecycle-item-body">
                    <span class="lifecycle-item-title">{{ action.label }}</span>
                    <span class="lifecycle-item-desc">{{ action.description }}</span>
                  </div>
                  <span class="lifecycle-item-target">
                    {{ envStatusLabel(action.to) }}
                    <icon-right class="lifecycle-item-arrow" />
                  </span>
                </button>
              </div>
            </div>
          </template>
        </a-dropdown>
      </template>
    </PermAction>

    <a-modal
      v-model:visible="sunsettingVisible"
      title="进入即将关闭"
      :width="560"
      :footer="false"
      unmount-on-close
      @cancel="closeSunsetting"
    >
      <a-alert type="warning" show-icon class="lifecycle-modal-alert">
        须填写关闭公告与建议迁移环境。资源在此阶段尚未释放；确认关闭后进入「已关闭」。
      </a-alert>
      <a-form :model="sunsettingForm" layout="vertical">
        <a-form-item
          label="关闭公告 (Markdown)"
          required
          :validate-status="sunsettingBlockReason.includes('关闭公告') ? 'error' : undefined"
        >
          <a-textarea
            v-model="sunsettingForm.deprecation_notice"
            placeholder="关闭原因、影响范围、迁移截止等"
            :auto-size="{ minRows: 4, maxRows: 8 }"
            allow-clear
          />
        </a-form-item>
        <a-form-item label="建议迁移环境" required>
          <a-select
            v-model="sunsettingForm.migrate_to"
            placeholder="选择目标环境"
            allow-clear
            allow-search
            :loading="migrateLoading"
          >
            <a-option
              v-for="item in migrateOptions"
              :key="item.id"
              :value="item.id"
              :label="item.display_name || item.name"
            >
              {{ item.display_name || item.name }}
              <span class="option-muted">{{ item.name }}</span>
            </a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="计划关闭时间">
          <a-date-picker
            v-model="sunsettingForm.sunset_at"
            show-time
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%"
            allow-clear
          />
        </a-form-item>
        <a-form-item label="部署策略">
          <a-select v-model="sunsettingForm.deprecation_policy" placeholder="选择策略">
            <a-option
              v-for="opt in ENV_DEPRECATION_POLICY_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        :ok-text="pendingAction?.label || '确认'"
        :block-reason="sunsettingBlockReason"
        :loading="transitioning"
        @cancel="closeSunsetting"
        @ok="submitSunsetting"
      />
    </a-modal>

    <a-modal
      v-model:visible="archiveVisible"
      title="确认归档"
      :width="480"
      :footer="false"
      unmount-on-close
      @cancel="closeArchive"
    >
      <a-alert type="error" show-icon class="lifecycle-modal-alert">
        归档为只读终点，不可回退状态。请确认资源已释放或平台不再托管。
      </a-alert>
      <a-form :model="archiveForm" layout="vertical">
        <a-form-item label="资源释放状态" required>
          <a-select v-model="archiveForm.resource_release_status" placeholder="选择释放状态">
            <a-option
              v-for="opt in archiveReleaseOptions"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
        </a-form-item>
        <a-form-item label="释放备注 / 工单">
          <a-input
            v-model="archiveForm.resource_release_note"
            placeholder="可选，便于审计追溯"
            allow-clear
          />
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        ok-text="确认归档"
        :block-reason="archiveBlockReason"
        :loading="transitioning"
        @cancel="closeArchive"
        @ok="submitArchive"
      />
    </a-modal>
  </div>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import { IconDown, IconRight, IconUndo } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import PermAction from '@/components/PermAction.vue'
import {
  ENV_DEPRECATION_POLICY_OPTIONS,
  ENV_RESOURCE_RELEASE_OPTIONS,
  envDisplayTitle,
  envStatusLabel,
  envStatusTagColor,
  envStatusTransitionActions,
  normalizeEnvStatus,
} from '@/utils/environment'

const props = defineProps({
  env: { type: Object, default: null },
})

const emit = defineEmits(['updated'])

const transitioning = ref(false)
const pendingTo = ref('')
const pendingAction = ref(null)
const menuVisible = ref(false)

const sunsettingVisible = ref(false)
const archiveVisible = ref(false)
const migrateLoading = ref(false)
const migrateOptions = ref([])

const sunsettingForm = reactive({
  deprecation_notice: '',
  migrate_to: undefined,
  sunset_at: undefined,
  deprecation_policy: 'warn',
})

const archiveForm = reactive({
  resource_release_status: 'released',
  resource_release_note: '',
})

const actions = computed(() =>
  props.env ? envStatusTransitionActions(props.env.status) : [],
)

/** 正向流转（含开始退役等） */
const forwardActions = computed(() =>
  actions.value.filter((a) => !a.rollback && !a.danger),
)

/** 状态机允许的回退边 */
const rollbackActions = computed(() => actions.value.filter((a) => a.rollback))

/** 放弃筹备 / 确认关闭 / 归档等 */
const otherActions = computed(() =>
  actions.value.filter((a) => !a.rollback && a.danger),
)

const isSetupStatus = computed(
  () => normalizeEnvStatus(props.env?.status) === 'setup',
)

const archiveReleaseOptions = computed(() =>
  (ENV_RESOURCE_RELEASE_OPTIONS || []).filter(
    (o) => o.value === 'released' || o.value === 'external',
  ),
)

const sunsettingBlockReason = computed(() => {
  if (!String(sunsettingForm.deprecation_notice || '').trim()) {
    return '请填写关闭公告'
  }
  if (!sunsettingForm.migrate_to) return '请选择建议迁移环境'
  return ''
})

const archiveBlockReason = computed(() => {
  const st = archiveForm.resource_release_status
  if (st !== 'released' && st !== 'external') {
    return '归档前请将资源释放状态设为「已释放」或「平台不托管」'
  }
  return ''
})

const toApiSunsetAt = (value) => {
  if (!value) return null
  const date = new Date(String(value).replace(/-/g, '/'))
  if (Number.isNaN(date.getTime())) return null
  return date.toISOString()
}

const fromApiSunsetAt = (value) => {
  if (!value) return undefined
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return undefined
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

/** PUT 会整包覆盖 UpdateEnvironmentSpec，必须带上当前字段 */
const buildUpdatePayload = (overrides = {}) => {
  const e = props.env || {}
  return {
    display_name: e.display_name || '',
    purpose: e.purpose || 'general',
    description: e.description || '',
    deprecation_notice: e.deprecation_notice || '',
    migrate_to: e.migrate_to || '',
    sunset_at: e.sunset_at || null,
    deprecation_policy: e.deprecation_policy || 'warn',
    resource_release_status: e.resource_release_status || 'none',
    resource_release_note: e.resource_release_note || '',
    visibility: e.visibility || 'private',
    visible_namespaces: [...(e.visible_namespaces || [])],
    provider: e.provider || 'idc',
    resource_regions: [...(e.resource_regions || [])],
    region: e.region || '',
    zone: e.zone || '',
    account_id: e.account_id || '',
    cloud_account_secret_id: e.cloud_account_secret_id || '',
    vpc_id: e.vpc_id || '',
    console_url: e.console_url || '',
    owners: [...(e.owners || [])],
    owner_team: e.owner_team || '',
    sort_order: Number(e.sort_order) || 0,
    is_production: !!e.is_production,
    // 网关归属的**唯一来源**（见 CLUSTER_AGENT_ARCHITECTURE §10.0）：漏掉它 ⇒
    // 任何一次生命周期流转都会把它悄悄改回 false ✗（本白名单是**整包覆盖**，见下方注释）。
    is_platform_env: !!e.is_platform_env,
    require_approval: !!e.require_approval,
    approver_roles: [...(e.approver_roles || [])],
    executor_roles: [...(e.executor_roles || [])],
    forbid_self_approve: e.forbid_self_approve !== false,
    allow_debug: e.allow_debug !== false,
    labels: e.labels && typeof e.labels === 'object' ? { ...e.labels } : {},
    extension: e.extension && typeof e.extension === 'object' ? { ...e.extension } : {},
    ...overrides,
  }
}

const loadMigrateOptions = async () => {
  migrateLoading.value = true
  try {
    const resp = await API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 })
    const selfId = props.env?.id
    migrateOptions.value = (resp?.items || []).filter(
      (item) => item.id !== selfId && item.status !== 'archived',
    )
  } catch {
    migrateOptions.value = []
  } finally {
    migrateLoading.value = false
  }
}

const applyTransition = async (to, extra = {}) => {
  if (!props.env?.id) return false
  transitioning.value = true
  pendingTo.value = to
  try {
    const updated = await API.cmdb.UpdateEnvironment(
      props.env.id,
      buildUpdatePayload({ status: to, ...extra }),
    )
    Message.success(`已切换为「${envStatusLabel(to)}」`)
    emit('updated', updated)
    return true
  } catch (e) {
    Message.error(e?.message || '状态切换失败')
    return false
  } finally {
    transitioning.value = false
    pendingTo.value = ''
  }
}

const onActionClick = async (action) => {
  menuVisible.value = false
  pendingAction.value = action
  if (action.needs === 'sunsetting') {
    sunsettingForm.deprecation_notice = props.env?.deprecation_notice || ''
    sunsettingForm.migrate_to = props.env?.migrate_to || undefined
    sunsettingForm.sunset_at = fromApiSunsetAt(props.env?.sunset_at)
    sunsettingForm.deprecation_policy = props.env?.deprecation_policy || 'warn'
    sunsettingVisible.value = true
    await loadMigrateOptions()
    return
  }
  if (action.needs === 'archive') {
    const cur = props.env?.resource_release_status
    archiveForm.resource_release_status =
      cur === 'released' || cur === 'external' ? cur : 'released'
    archiveForm.resource_release_note = props.env?.resource_release_note || ''
    archiveVisible.value = true
    return
  }

  const title = envDisplayTitle(props.env)
  const fromLabel = envStatusLabel(props.env?.status)
  Modal.confirm({
    title: action.label,
    content: `确认将环境「${title}」从「${fromLabel}」切换为「${envStatusLabel(action.to)}」？\n${action.description}`,
    okText: action.label,
    okButtonProps: action.danger ? { status: 'danger' } : undefined,
    onOk: () => applyTransition(action.to),
  })
}

const closeSunsetting = () => {
  sunsettingVisible.value = false
  pendingAction.value = null
}

const closeArchive = () => {
  archiveVisible.value = false
  pendingAction.value = null
}

const submitSunsetting = async () => {
  if (sunsettingBlockReason.value) return
  const to = pendingAction.value?.to || 'sunsetting'
  const ok = await applyTransition(to, {
    deprecation_notice: String(sunsettingForm.deprecation_notice || '').trim(),
    migrate_to: sunsettingForm.migrate_to || '',
    sunset_at: toApiSunsetAt(sunsettingForm.sunset_at),
    deprecation_policy: sunsettingForm.deprecation_policy || 'warn',
  })
  if (ok) closeSunsetting()
}

const submitArchive = async () => {
  if (archiveBlockReason.value) return
  const ok = await applyTransition('archived', {
    resource_release_status: archiveForm.resource_release_status,
    resource_release_note: String(archiveForm.resource_release_note || '').trim(),
  })
  if (ok) closeArchive()
}

watch(
  () => normalizeEnvStatus(props.env?.status),
  () => {
    closeSunsetting()
    closeArchive()
  },
)
</script>

<style scoped>
.env-lifecycle-actions {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.lifecycle-modal-alert {
  margin-bottom: 16px;
}

.lifecycle-modal-alert + :deep(.arco-form) {
  margin-bottom: 8px;
}

.env-lifecycle-actions :deep(.modal-submit-footer) {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.option-muted {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}
</style>

<!-- popup 挂到 body，需非 scoped -->
<style>
.env-lifecycle-popup.arco-dropdown,
.env-lifecycle-popup .arco-dropdown-list-wrapper,
.env-lifecycle-popup .arco-dropdown-list {
  padding: 0 !important;
  margin: 0 !important;
  max-height: none !important;
  overflow: visible !important;
  background: transparent !important;
  box-shadow: none !important;
  border: none !important;
}

.lifecycle-panel {
  width: 320px;
  padding: 12px;
  background: var(--color-bg-2, #fff);
  border: 1px solid var(--color-border-2);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
}

.lifecycle-panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--color-border-2);
}

.lifecycle-panel-head-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.lifecycle-panel-kicker {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.3;
}

.lifecycle-panel-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}

.lifecycle-panel-note {
  margin: 0 0 10px;
  padding: 8px 10px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
  background: var(--color-fill-1);
}

.lifecycle-section + .lifecycle-section {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-2);
}

.lifecycle-section-label {
  margin-bottom: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  letter-spacing: 0.02em;
}

.lifecycle-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  margin: 0;
  padding: 10px 10px;
  text-align: left;
  cursor: pointer;
  border: 1px solid transparent;
  background: transparent;
  color: inherit;
  transition: background 0.15s ease, border-color 0.15s ease;
}

.lifecycle-item + .lifecycle-item {
  margin-top: 4px;
}

.lifecycle-item:hover {
  background: rgba(var(--primary-6), 0.04);
  border-color: rgba(var(--primary-6), 0.22);
}

.lifecycle-item.is-danger:hover {
  background: rgba(var(--danger-6), 0.04);
  border-color: rgba(var(--danger-6), 0.22);
}

.lifecycle-item-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.lifecycle-item-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}

.lifecycle-item.is-danger .lifecycle-item-title {
  color: rgb(var(--danger-6));
}

.lifecycle-item-icon {
  font-size: 14px;
  color: var(--color-text-3);
}

.lifecycle-item-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.lifecycle-item-target {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px 6px;
  font-size: 12px;
  font-weight: 500;
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.08);
  white-space: nowrap;
}

.lifecycle-item.is-danger .lifecycle-item-target {
  color: rgb(var(--danger-6));
  background: rgba(var(--danger-6), 0.08);
}

.lifecycle-item.is-rollback .lifecycle-item-target {
  color: var(--color-text-2);
  background: var(--color-fill-2);
}

.lifecycle-item-arrow {
  font-size: 12px;
}
</style>
