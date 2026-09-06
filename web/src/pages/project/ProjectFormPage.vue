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
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mcenter.namespace:manage">
            <template #default="{ disabled, reason }">
              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                <span class="disabled-btn-wrap">
                  <a-button type="primary" :disabled="true">
                    {{ editMode ? '保存更改' : '创建空间' }}
                  </a-button>
                </span>
              </a-tooltip>
              <a-button
                v-else
                type="primary"
                :loading="submitting"
                @click="handleSubmit"
              >
                {{ editMode ? '保存更改' : '创建空间' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-alert
            v-if="editMode"
            type="info"
            show-icon
            class="form-guide"
          >
            构建 / 发版策略已迁到空间详情「交付配置」，本页只改基础信息。
            <a-link @click="goDelivery">前往交付配置</a-link>
          </a-alert>
          <a-form :model="form" layout="vertical">
            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item
                  label="空间编码"
                  field="code"
                  :rules="[{ required: true, message: '请输入空间编码' }]"
                >
                  <a-input
                    v-model="form.code"
                    placeholder="小写字母开头，如：mobile_app"
                    allow-clear
                    :disabled="editMode"
                  />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item
                  label="名称"
                  field="name"
                  :rules="[{ required: true, message: '请输入名称' }]"
                >
                  <a-input
                    v-model="form.name"
                    placeholder="例如：移动端研发空间"
                    allow-clear
                  />
                </a-form-item>
              </a-col>
            </a-row>

            <a-form-item label="描述" field="description">
              <a-textarea
                v-model="form.description"
                placeholder="简要描述该空间用途与资源边界"
                :auto-size="{ minRows: 3, maxRows: 5 }"
                allow-clear
              />
            </a-form-item>

            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="图标" field="icon">
                  <a-input v-model="form.icon" placeholder="可选：图标标识或 URL" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="负责人" field="owner_user_id">
                  <a-select
                    v-model="form.owner_user_id"
                    placeholder="选择负责人"
                    allow-search
                    allow-clear
                    :loading="usersLoading"
                  >
                    <a-option
                      v-for="user in users"
                      :key="user.id"
                      :value="user.id"
                      :label="user.nick_name || user.user_name"
                    >
                      {{ user.nick_name || user.user_name }}
                      <span class="option-muted">({{ user.user_name }})</span>
                    </a-option>
                  </a-select>
                  <div class="form-hint">
                    负责人是空间唯一归属（可转让）。多人代管成员与审批请在空间详情「项目成员」中绑定「空间管理员」。
                  </div>
                </a-form-item>
              </a-col>
            </a-row>

            <a-form-item label="标签" field="labels">
              <LabelsEditor ref="labelsEditorRef" v-model="form.labels" />
            </a-form-item>

            <a-form-item label="启用状态" field="enabled">
              <a-switch v-model="form.enabled" />
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import token from '@/stores/token'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { stripAppreleaseExtras } from '@/utils/applicationRelease'
import LabelsEditor from './components/LabelsEditor.vue'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ProjectList' })

const loading = ref(false)
const submitting = ref(false)
const usersLoading = ref(false)
const users = ref([])
const labelsEditorRef = ref(null)
const namespaceId = computed(() => route.params.id)
const editMode = computed(() => !!namespaceId.value)

const form = ref({
  code: '',
  name: '',
  description: '',
  labels: {},
  extras: {},
  icon: '',
  owner_user_id: undefined,
  enabled: true,
  create_by: '',
})

const heroTitle = computed(() =>
  editMode.value ? form.value.name || '编辑空间' : '新建空间',
)
const heroDesc = computed(() =>
  editMode.value
    ? '维护空间基础信息。构建 / 发版策略请到空间详情「交付配置」。'
    : '创建项目空间，用于隔离研发与运维资源。',
)

const goDelivery = () => {
  router.push({
    name: 'ProjectDetail',
    params: { id: namespaceId.value },
    query: { tab: 'delivery' },
  })
}

const loadUsers = async () => {
  try {
    usersLoading.value = true
    const resp = await API.mcenter.UserList({ page_size: 1000, page_number: 1 })
    users.value = resp?.items || []
  } catch {
    users.value = []
  } finally {
    usersLoading.value = false
  }
}

const fillForm = (data) => {
  form.value = {
    code: data.code || '',
    name: data.name || '',
    description: data.description || '',
    labels: { ...(data.labels || {}) },
    extras: { ...(data.extras || {}) },
    icon: data.icon || '',
    owner_user_id: data.owner_user_id || undefined,
    enabled: data.enabled !== false,
    create_by: data.create_by || '',
  }
}

const loadDetail = async () => {
  if (!editMode.value) {
    form.value.owner_user_id = token.user_id || undefined
    return
  }
  try {
    loading.value = true
    const data = await API.mcenter.NamespaceDetail(namespaceId.value)
    fillForm(data)
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  const code = form.value.code.trim()
  const name = form.value.name.trim()

  if (!code) {
    Message.error('请输入空间编码')
    return
  }
  if (!/^[a-z][a-z0-9_]{1,62}$/.test(code)) {
    Message.error('编码需小写字母开头，仅含 a-z、0-9、下划线')
    return
  }
  if (!name) {
    Message.error('请输入名称')
    return
  }
  if (!form.value.owner_user_id) {
    Message.error('请选择负责人')
    return
  }

  const labelError = labelsEditorRef.value?.validate?.()
  if (labelError) {
    Message.error(labelError)
    return
  }

  const payload = {
    code,
    name,
    description: form.value.description.trim(),
    labels: form.value.labels || {},
    icon: form.value.icon.trim(),
    owner_user_id: form.value.owner_user_id,
    enabled: form.value.enabled,
    extras: stripAppreleaseExtras(form.value.extras || {}),
  }

  try {
    submitting.value = true
    if (editMode.value) {
      await API.mcenter.UpdateNamespace({
        id: Number(namespaceId.value),
        create_by: form.value.create_by,
        ...payload,
      })
      Message.success('项目空间更新成功')
    } else {
      await API.mcenter.CreateNamespace(payload)
      Message.success('项目空间创建成功')
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadUsers(), loadDetail()])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.form-guide {
  margin-bottom: 16px;
  font-size: 12px;
  line-height: 1.5;
}

.form-guide :deep(.arco-alert-body),
.form-guide :deep(.arco-alert-content) {
  font-size: 12px;
  line-height: 1.5;
}

.option-muted {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}

.form-hint {
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.disabled-btn-wrap {
  display: inline-block;
}
</style>
