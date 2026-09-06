<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
            <a-tag :color="form.auth_type === 'namespace' ? 'orangered' : 'green'" size="medium">
              {{ form.auth_type === 'namespace' ? '空间授权' : '全局授权' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mcenter.policy:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button
                type="primary"
                :disabled="disabled"
                :loading="submitting"
                @click="handleSubmit"
              >
                {{ editMode ? '保存更改' : '创建授权' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <div class="form-section-title">授权范围</div>
          <p class="form-section-lead">
            全局授权绑平台角色；空间授权需指定项目空间，并只能选空间角色。
          </p>
          <a-form :model="form" layout="vertical" class="policy-form">
            <div class="form-grid">
              <a-form-item
                class="is-full"
                label="授权类型"
                field="auth_type"
                :rules="[{ required: true, message: '请选择授权类型' }]"
              >
                <div class="scope-cards" :class="{ 'is-disabled': editMode }">
                  <button
                    v-for="opt in authTypeOptions"
                    :key="opt.value"
                    type="button"
                    class="scope-card"
                    :class="{ 'is-active': form.auth_type === opt.value }"
                    :disabled="editMode"
                    @click="setAuthType(opt.value)"
                  >
                    <div class="scope-card-head">
                      <span class="scope-card-title">{{ opt.title }}</span>
                      <a-tag v-if="form.auth_type === opt.value" size="small" color="purple">
                        当前
                      </a-tag>
                    </div>
                    <p class="scope-card-desc">{{ opt.desc }}</p>
                  </button>
                </div>
              </a-form-item>

              <a-form-item
                label="用户"
                field="user_id"
                :rules="[{ required: true, message: '请选择用户' }]"
              >
                <a-select
                  v-model="form.user_id"
                  placeholder="选择要授权的用户"
                  allow-search
                  :loading="optionsLoading"
                >
                  <a-option v-for="user in userOptions" :key="user.id" :value="user.id">
                    {{ user.user_name }}
                    <span v-if="user.is_admin" class="option-tag">管理员</span>
                  </a-option>
                </a-select>
              </a-form-item>

              <a-form-item
                v-if="showNamespaceField"
                label="项目空间"
                field="namespace"
                :rules="[{ required: true, message: '请选择项目空间' }]"
              >
                <a-select
                  v-model="form.namespace"
                  placeholder="请选择项目空间"
                  allow-search
                  :loading="optionsLoading"
                >
                  <a-option
                    v-for="ns in namespaceOptions"
                    :key="ns.code"
                    :value="ns.code"
                    :label="ns.name || ns.code"
                  >
                    {{ ns.name || ns.code }}
                    <span class="option-tag">{{ ns.code }}</span>
                  </a-option>
                </a-select>
              </a-form-item>

              <a-form-item
                class="is-full"
                label="角色"
                field="role_ids"
                :rules="[{ required: true, message: '请选择角色' }]"
              >
                <a-select
                  v-model="form.role_ids"
                  multiple
                  allow-clear
                  :placeholder="
                    form.auth_type === 'namespace'
                      ? '选择一个或多个空间角色'
                      : '选择一个或多个全局角色'
                  "
                  allow-search
                  :loading="optionsLoading"
                  @change="handleRoleChange"
                >
                  <a-option v-for="role in filteredRoles" :key="role.id" :value="role.id">
                    {{ role.display_name || role.name }}
                    <span class="option-tag">{{ role.description }}</span>
                  </a-option>
                </a-select>
                <div v-if="!filteredRoles.length && !optionsLoading" class="field-hint is-warn">
                  暂无可用的{{ form.auth_type === 'namespace' ? '空间' : '全局' }}角色，请先在角色管理中创建
                </div>
                <div v-if="selectedRoles.length" class="role-preview">
                  <div class="role-preview-title">已选角色</div>
                  <div class="role-preview-grid">
                    <div v-for="role in selectedRoles" :key="role.id" class="role-preview-card">
                      <div class="role-preview-name">{{ role.display_name || role.name }}</div>
                      <p class="role-preview-desc">{{ role.description || '暂无描述' }}</p>
                    </div>
                  </div>
                </div>
              </a-form-item>
            </div>

            <div class="form-section-title">有效期与状态</div>
            <div class="form-grid">
              <a-form-item label="有效期" field="has_expiry">
                <a-radio-group
                  v-model="form.has_expiry"
                  type="button"
                  @change="handleExpiryModeChange"
                >
                  <a-radio :value="false">永久有效</a-radio>
                  <a-radio :value="true">设置到期时间</a-radio>
                </a-radio-group>
                <div class="field-hint">临时授权可设置到期时间，到期后自动失效</div>
              </a-form-item>

              <a-form-item
                v-if="form.has_expiry"
                label="到期时间"
                field="expired_at"
                :rules="[{ required: true, message: '请选择到期时间' }]"
              >
                <a-date-picker
                  v-model="form.expired_at"
                  show-time
                  format="YYYY-MM-DD HH:mm:ss"
                  value-format="YYYY-MM-DD HH:mm:ss"
                  placeholder="选择到期时间"
                  style="width: 100%"
                />
              </a-form-item>

              <a-form-item label="启用状态" field="enabled">
                <div class="enabled-row">
                  <a-switch v-model="form.enabled" />
                  <span class="enabled-hint">
                    {{ form.enabled ? '启用后立即纳入鉴权' : '停用后该绑定不再生效' }}
                  </span>
                </div>
              </a-form-item>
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

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'PolicyList' })
const loading = ref(false)
const submitting = ref(false)
const optionsLoading = ref(false)
const policyId = computed(() => route.params.id)
const editMode = computed(() => !!policyId.value)

const userOptions = ref([])
const roleOptions = ref([])
const namespaceOptions = ref([])

const form = ref({
  auth_type: 'global',
  user_id: undefined,
  role_ids: [],
  namespace: undefined,
  has_expiry: false,
  expired_at: undefined,
  enabled: true,
})

const authTypeOptions = [
  {
    value: 'global',
    title: '全局授权',
    desc: '绑定全局角色，作用于全部空间（Namespace = *）。',
  },
  {
    value: 'namespace',
    title: '空间授权',
    desc: '绑定空间角色，并指定具体项目空间。',
  },
]

const filteredRoles = computed(() => {
  const scope = form.value.auth_type === 'namespace' ? 'namespace' : 'global'
  return roleOptions.value.filter((role) => {
    const roleScope = role.scope === 'namespace' ? 'namespace' : 'global'
    return roleScope === scope
  })
})

const selectedRoles = computed(() =>
  roleOptions.value.filter((item) => form.value.role_ids?.includes(item.id)),
)

const showNamespaceField = computed(() => form.value.auth_type === 'namespace')

const heroTitle = computed(() => (editMode.value ? '编辑授权' : '新建授权'))
const heroDesc = computed(() =>
  editMode.value
    ? '调整授权绑定与启用状态'
    : '先选授权类型，再指定用户与角色；空间授权还需选择项目空间',
)

const submitBlockReason = computed(() => {
  if (!form.value.user_id) return '请选择用户'
  if (!form.value.role_ids?.length) return '请至少选择一个角色'
  if (form.value.auth_type === 'namespace') {
    if (!form.value.namespace || form.value.namespace === '*') return '请选择项目空间'
  }
  if (form.value.has_expiry && !form.value.expired_at) return '请选择到期时间'
  return ''
})

const setAuthType = (value) => {
  if (editMode.value || form.value.auth_type === value) return
  form.value.auth_type = value
  handleAuthTypeChange()
}

const handleAuthTypeChange = () => {
  form.value.role_ids = []
  if (form.value.auth_type === 'global') {
    form.value.namespace = undefined
  } else if (!form.value.namespace || form.value.namespace === '*') {
    form.value.namespace = undefined
  }
}

const handleRoleChange = () => {
  if (form.value.auth_type === 'global') {
    form.value.namespace = undefined
  }
}

const handleExpiryModeChange = () => {
  if (!form.value.has_expiry) {
    form.value.expired_at = undefined
  }
}

const toApiExpiredAt = (value) => {
  if (!value) return null
  const date = new Date(value.replace(/-/g, '/'))
  if (Number.isNaN(date.getTime())) return null
  return date.toISOString()
}

const fromApiExpiredAt = (value) => {
  if (!value) return undefined
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return undefined
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

const loadOptions = async () => {
  try {
    optionsLoading.value = true
    const [users, roles, namespaces] = await Promise.all([
      API.mcenter.UserList({ page_size: 1000, page_number: 1 }),
      API.mcenter.RoleList({ page_size: 1000, page_number: 1 }),
      API.mcenter.NamespaceList({ page_size: 1000, page_number: 1 }),
    ])
    userOptions.value = users?.items || []
    roleOptions.value = roles?.items || []
    namespaceOptions.value = (namespaces?.items || []).filter((ns) => ns.code !== '*')
  } finally {
    optionsLoading.value = false
  }
}

const loadDetail = async () => {
  if (!editMode.value) return
  try {
    loading.value = true
    const data = await API.mcenter.PolicyDetail(policyId.value)
    const firstRole = data.roles?.[0]
    const roleScope = firstRole?.scope === 'namespace' ? 'namespace' : 'global'
    const ns = data.namespace || '*'
    form.value = {
      auth_type: roleScope === 'namespace' || (ns && ns !== '*') ? 'namespace' : 'global',
      user_id: data.user_id,
      role_ids: data.role_ids?.length
        ? [...data.role_ids]
        : data.roles?.map((r) => r.id) || [],
      namespace: ns === '*' ? undefined : ns,
      has_expiry: !!data.expired_at,
      expired_at: fromApiExpiredAt(data.expired_at),
      enabled: data.enabled !== false,
    }
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }

  const isNamespaceAuth = form.value.auth_type === 'namespace'
  if (isNamespaceAuth && selectedRoles.value.some((role) => role.scope !== 'namespace')) {
    Message.error('空间授权必须选择空间角色')
    return
  }
  if (!isNamespaceAuth && selectedRoles.value.some((role) => role.scope === 'namespace')) {
    Message.error('全局授权必须选择全局角色')
    return
  }

  try {
    submitting.value = true
    const payload = {
      user_id: form.value.user_id,
      role_ids: form.value.role_ids,
      namespace: isNamespaceAuth ? form.value.namespace : '*',
      expired_at: form.value.has_expiry ? toApiExpiredAt(form.value.expired_at) : null,
      enabled: form.value.enabled,
    }
    if (editMode.value) {
      await API.mcenter.UpdatePolicy({ id: Number(policyId.value), ...payload })
      Message.success('授权已更新')
    } else {
      await API.mcenter.CreatePolicy(payload)
      Message.success('授权创建成功')
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadOptions(), loadDetail()])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.detail-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-section-title {
  margin: 0 0 6px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-title:not(:first-child) {
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}

.form-section-lead {
  margin: 0 0 16px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.policy-form :deep(.arco-form-item-label) {
  font-weight: 500;
}

.scope-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.scope-cards.is-disabled {
  opacity: 0.85;
}

.scope-card {
  text-align: left;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}

.scope-card:hover:not(:disabled) {
  border-color: var(--color-primary-light-3);
}

.scope-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.scope-card:disabled {
  cursor: not-allowed;
}

.scope-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.scope-card-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.scope-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.field-hint {
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.field-hint.is-warn {
  color: rgb(var(--orange-6));
}

.option-tag {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.role-preview {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.role-preview-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-2);
}

.role-preview-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.role-preview-card {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.role-preview-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.role-preview-desc {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.enabled-row {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 32px;
}

.enabled-hint {
  font-size: 13px;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .form-grid,
  .scope-cards,
  .role-preview-grid {
    grid-template-columns: 1fr;
  }
}
</style>
