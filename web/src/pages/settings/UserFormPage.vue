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
          <PermAction code="mcenter.user:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button
                type="primary"
                :disabled="disabled"
                :loading="submitting"
                @click="handleSubmit"
              >
                {{ editMode ? '保存更改' : '创建用户' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <div class="form-section-title">账号信息</div>
          <p class="form-section-lead">创建后会自动绑定全局角色（普通用户 → user，管理员 → admin）。</p>
          <a-form :model="form" layout="vertical" class="user-form">
            <div class="form-grid">
              <a-form-item
                label="用户名"
                field="user_name"
                :rules="[{ required: true, message: '请输入用户名' }]"
              >
                <a-input
                  v-model="form.user_name"
                  placeholder="例如：zhangsan，创建后不可修改"
                  allow-clear
                  :disabled="editMode"
                />
              </a-form-item>

              <a-form-item label="昵称" field="nick_name">
                <a-input v-model="form.nick_name" placeholder="可选" allow-clear />
              </a-form-item>

              <a-form-item
                v-if="!editMode"
                label="密码"
                field="password"
                :rules="[{ required: true, message: '请输入密码' }]"
              >
                <a-input-password v-model="form.password" placeholder="至少 6 位" allow-clear />
              </a-form-item>

              <a-form-item
                v-if="!editMode"
                label="确认密码"
                field="confirm_password"
                :rules="[{ required: true, message: '请再次输入密码' }]"
              >
                <a-input-password
                  v-model="form.confirm_password"
                  placeholder="请再次输入密码"
                  allow-clear
                />
              </a-form-item>

              <a-form-item label="邮箱" field="email">
                <a-input v-model="form.email" placeholder="可选" allow-clear />
              </a-form-item>

              <a-form-item label="手机" field="mobile">
                <a-input v-model="form.mobile" placeholder="可选" allow-clear />
              </a-form-item>

              <a-form-item class="is-full" label="描述" field="description">
                <a-textarea
                  v-model="form.description"
                  placeholder="简要描述该用户"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>
            </div>

            <div class="form-section-title">权限与能力</div>
            <div class="option-cards">
              <button
                type="button"
                class="option-card"
                :class="{ 'is-active': form.is_admin }"
                @click="form.is_admin = !form.is_admin"
              >
                <div class="option-card-head">
                  <span class="option-card-title">系统管理员</span>
                  <a-switch :model-value="form.is_admin" @click.stop @change="(v) => (form.is_admin = v)" />
                </div>
                <p class="option-card-desc">拥有平台全局管理权限，创建时绑定 admin 角色。</p>
              </button>
              <button
                type="button"
                class="option-card"
                :class="{ 'is-active': form.enabled_api }"
                @click="form.enabled_api = !form.enabled_api"
              >
                <div class="option-card-head">
                  <span class="option-card-title">接口调用</span>
                  <a-switch
                    :model-value="form.enabled_api"
                    @click.stop
                    @change="(v) => (form.enabled_api = v)"
                  />
                </div>
                <p class="option-card-desc">开启后用户可在个人中心创建 PAT 访问令牌。</p>
              </button>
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
const { goBack } = useFootprintBack({ name: 'UserList' })
const loading = ref(false)
const submitting = ref(false)
const userId = computed(() => route.params.id)
const editMode = computed(() => !!userId.value)

const form = ref({
  user_name: '',
  password: '',
  confirm_password: '',
  nick_name: '',
  email: '',
  mobile: '',
  description: '',
  is_admin: false,
  enabled_api: true,
})

const heroTitle = computed(() => {
  if (editMode.value) return form.value.user_name.trim() || '编辑用户'
  return '新建用户'
})

const heroDesc = computed(() => {
  if (editMode.value) return '更新用户基本信息与接口调用能力；用户名创建后不可修改'
  return '创建本地账号：可设置管理员与接口调用（PAT）'
})

const submitBlockReason = computed(() => {
  if (!editMode.value && !form.value.user_name.trim()) return '请填写用户名'
  if (!editMode.value) {
    if (!form.value.password) return '请填写密码'
    if (form.value.password.length < 6) return '密码至少 6 位'
    if (!form.value.confirm_password) return '请再次输入密码'
    if (form.value.password !== form.value.confirm_password) return '两次输入的密码不一致'
  }
  return ''
})

const loadDetail = async () => {
  if (!editMode.value) return
  try {
    loading.value = true
    const data = await API.mcenter.UserDetail(userId.value)
    form.value = {
      user_name: data.user_name || '',
      password: '',
      confirm_password: '',
      nick_name: data.nick_name || '',
      email: data.email || '',
      mobile: data.mobile || '',
      description: data.description || '',
      is_admin: !!data.is_admin,
      enabled_api: !!data.enabled_api,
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

  try {
    submitting.value = true
    if (editMode.value) {
      await API.mcenter.UpdateUser({
        id: Number(userId.value),
        nick_name: form.value.nick_name.trim(),
        email: form.value.email.trim(),
        mobile: form.value.mobile.trim(),
        description: form.value.description.trim(),
        is_admin: form.value.is_admin,
        enabled_api: form.value.enabled_api,
      })
      Message.success('用户已更新')
    } else {
      await API.mcenter.CreateUser({
        user_name: form.value.user_name.trim(),
        password: form.value.password,
        nick_name: form.value.nick_name.trim(),
        email: form.value.email.trim(),
        mobile: form.value.mobile.trim(),
        description: form.value.description.trim(),
        is_admin: form.value.is_admin,
        enabled_api: form.value.enabled_api,
      })
      Message.success('用户创建成功')
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(() => loadDetail())
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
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

.user-form :deep(.arco-form-item-label) {
  font-weight: 500;
}

.option-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.option-card {
  text-align: left;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}

.option-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.option-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 6px;
}

.option-card-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.option-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .form-grid,
  .option-cards {
    grid-template-columns: 1fr;
  }
}
</style>
