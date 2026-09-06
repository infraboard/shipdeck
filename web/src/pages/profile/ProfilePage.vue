<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">个人中心</h1>
          <a-tag v-if="overview?.is_admin || profile?.is_admin" color="orangered" size="medium">
            管理员
          </a-tag>
          <a-tag v-else-if="profile?.activate" color="green" size="medium">已激活</a-tag>
          <a-tag v-if="profile?.enabled_api" color="arcoblue" size="medium">接口调用</a-tag>
        </div>
        <p class="detail-hero-desc">
          账户资料与完整角色画像（全局角色 + 各空间角色），不受当前工作空间切换影响。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button @click="goMyAuthz">我的权限</a-button>
          <a-button type="primary" @click="goMyRequests">我的申请</a-button>
        </a-space>
      </div>
    </section>

    <div class="list-body">
      <a-spin :loading="loading" class="profile-spin">
        <div v-if="profile" class="profile-grid">
          <section class="list-panel page-panel profile-card">
            <div class="card-header">
              <a-avatar :size="56" class="profile-avatar">
                <icon-user />
              </a-avatar>
              <div class="header-info">
                <div class="name-row">
                  <h2>{{ profile.user_name }}</h2>
                </div>
                <p class="sub-text">{{ profile.nick_name || profile.description || '暂无简介' }}</p>
              </div>
            </div>

            <div class="info-grid">
              <div class="info-item">
                <div class="info-label">用户名</div>
                <div class="info-value">{{ profile.user_name }}</div>
              </div>
              <div class="info-item">
                <div class="info-label">昵称</div>
                <div class="info-value" :class="{ 'is-muted': !profile.nick_name }">
                  {{ profile.nick_name || '-' }}
                </div>
              </div>
              <div class="info-item">
                <div class="info-label">邮箱</div>
                <div class="info-value" :class="{ 'is-muted': !profile.email }">
                  {{ profile.email || '-' }}
                </div>
              </div>
              <div class="info-item">
                <div class="info-label">手机</div>
                <div class="info-value" :class="{ 'is-muted': !profile.mobile }">
                  {{ profile.mobile || '-' }}
                </div>
              </div>
              <div class="info-item is-full">
                <div class="info-label">描述</div>
                <div class="info-value" :class="{ 'is-muted': !profile.description }">
                  {{ profile.description || '-' }}
                </div>
              </div>
              <div class="info-item">
                <div class="info-label">注册时间</div>
                <div class="info-value">{{ formatTime(profile.created_at) }}</div>
              </div>
            </div>
          </section>

          <div class="profile-split">
            <section class="list-panel page-panel profile-card">
              <div class="section-head">
                <div>
                  <h3 class="section-title">我的角色</h3>
                  <p class="section-desc">
                    全局 {{ overview?.global_role_count || 0 }} · 空间
                    {{ overview?.namespace_count || 0 }} 个 /
                    {{ overview?.namespace_role_binding_count || 0 }} 条绑定
                  </p>
                </div>
                <a-button type="text" size="small" @click="goMyAuthz">详情</a-button>
              </div>

              <div class="role-block">
                <div class="role-block-label">全局角色</div>
                <div v-if="globalRoles.length" class="role-grid">
                  <div v-for="role in globalRoles" :key="`g-${role.role_id || role.name}`" class="role-tile">
                    <span class="role-name">{{ role.display_name || role.name }}</span>
                    <a-tag size="small" color="purple">全局</a-tag>
                  </div>
                </div>
                <a-empty v-else description="暂无全局角色" />
              </div>

              <div class="role-block">
                <div class="role-block-label">空间角色</div>
                <div v-if="namespaceGroups.length" class="ns-role-list">
                  <div v-for="ns in namespaceGroups" :key="ns.code" class="ns-role-group">
                    <div class="ns-role-head">
                      <span class="ns-role-title">{{ ns.name || ns.code }}</span>
                      <code class="ns-role-code">{{ ns.code }}</code>
                    </div>
                    <div class="role-grid">
                      <div
                        v-for="role in ns.roles || []"
                        :key="`${ns.code}-${role.role_id || role.name}`"
                        class="role-tile"
                      >
                        <span class="role-name">{{ role.display_name || role.name }}</span>
                      </div>
                    </div>
                  </div>
                </div>
                <a-empty v-else description="暂无空间角色绑定" />
              </div>

              <div class="authz-shortcuts">
                <a-button type="primary" @click="goMyAuthz">查看我的权限</a-button>
                <a-button @click="goAccessToken">访问令牌</a-button>
              </div>
            </section>

            <section class="list-panel page-panel profile-card">
              <div class="section-head">
                <div>
                  <h3 class="section-title">修改密码</h3>
                  <p class="section-desc">需验证当前密码；新密码不少于 6 位。</p>
                </div>
              </div>
              <a-form :model="passwordForm" layout="vertical" class="password-form">
                <a-form-item label="当前密码" field="old_password" hide-asterisk>
                  <a-input-password
                    v-model="passwordForm.old_password"
                    placeholder="请输入当前密码"
                    allow-clear
                  />
                </a-form-item>
                <a-form-item label="新密码" field="new_password" hide-asterisk>
                  <a-input-password
                    v-model="passwordForm.new_password"
                    placeholder="请输入新密码（至少6位）"
                    allow-clear
                  />
                </a-form-item>
                <a-form-item label="确认新密码" field="confirm_password" hide-asterisk>
                  <a-input-password
                    v-model="passwordForm.confirm_password"
                    placeholder="请再次输入新密码"
                    allow-clear
                  />
                </a-form-item>
                <a-form-item>
                  <a-tooltip :content="passwordBlockReason" :disabled="!passwordBlockReason">
                    <span>
                      <a-button
                        type="primary"
                        :loading="submitting"
                        :disabled="!!passwordBlockReason"
                        @click="handleChangePassword"
                      >
                        保存新密码
                      </a-button>
                    </span>
                  </a-tooltip>
                </a-form-item>
              </a-form>
            </section>
          </div>
        </div>
        <a-empty v-else-if="!loading" description="未能加载个人信息" />
      </a-spin>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconUser } from '@arco-design/web-vue/es/icon'
import API from '@/api'

const router = useRouter()
const loading = ref(false)
const submitting = ref(false)
const profile = ref(null)
const overview = ref(null)

const passwordForm = ref({
  old_password: '',
  new_password: '',
  confirm_password: '',
})

const globalRoles = computed(() => overview.value?.global_roles || [])
const namespaceGroups = computed(() => overview.value?.namespaces || [])

const passwordBlockReason = computed(() => {
  const { old_password, new_password, confirm_password } = passwordForm.value
  const started = !!(old_password || new_password || confirm_password)
  if (!started) return ''
  if (!old_password) return '请输入当前密码'
  if (!new_password) return '请输入新密码'
  if (new_password.length < 6) return '新密码至少 6 位'
  if (!confirm_password) return '请再次输入新密码'
  if (new_password !== confirm_password) return '两次输入的新密码不一致'
  if (old_password === new_password) return '新密码不能与原密码相同'
  return ''
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const loadProfile = async () => {
  try {
    loading.value = true
    const [me, ov] = await Promise.all([
      API.mcenter.UserProfile(),
      API.mcenter.AuthzMeOverview().catch(() => null),
    ])
    profile.value = me
    overview.value = ov
  } finally {
    loading.value = false
  }
}

const resetPasswordForm = () => {
  passwordForm.value = {
    old_password: '',
    new_password: '',
    confirm_password: '',
  }
}

const handleChangePassword = async () => {
  const { old_password, new_password, confirm_password } = passwordForm.value
  if (!old_password || !new_password || !confirm_password) {
    Message.error(passwordBlockReason.value || '请完整填写密码表单')
    return
  }
  if (passwordBlockReason.value) {
    Message.error(passwordBlockReason.value)
    return
  }
  try {
    submitting.value = true
    await API.mcenter.ChangePassword({
      old_password: passwordForm.value.old_password,
      new_password: passwordForm.value.new_password,
    })
    Message.success('密码修改成功')
    resetPasswordForm()
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadProfile()
})

const goMyAuthz = () => {
  router.push({ name: 'MyAuthzPage' })
}

const goMyRequests = () => {
  router.push({ name: 'AccessRequestList', query: { mine: 'true' } })
}

const goAccessToken = () => {
  router.push({ name: 'AccessTokenPage' })
}
</script>

<style scoped>
.profile-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.profile-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.profile-card {
  padding: 20px 24px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 18px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--color-border-2);
}

.profile-avatar {
  flex-shrink: 0;
  background: var(--color-primary-light-1);
  color: rgb(var(--primary-6));
  font-size: 24px;
}

.header-info {
  min-width: 0;
  flex: 1;
}

.name-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 4px;
}

.name-row h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.sub-text {
  margin: 0;
  color: var(--color-text-3);
  font-size: 13px;
}

.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px 20px;
}

.info-item.is-full {
  grid-column: 1 / -1;
}

.info-label {
  margin-bottom: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.info-value {
  font-size: 14px;
  color: var(--color-text-1);
  word-break: break-word;
}

.info-value.is-muted {
  color: var(--color-text-3);
}

.profile-split {
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  gap: 16px;
  align-items: start;
}

.section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}

.section-desc {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.role-block {
  margin-bottom: 16px;
}

.role-block-label {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
}

.role-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.role-tile {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.role-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}

.ns-role-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.ns-role-group {
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.ns-role-head {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.ns-role-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.ns-role-code {
  font-size: 12px;
  color: var(--color-text-3);
}

.authz-shortcuts {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}

.password-form :deep(.arco-form-item-label) {
  font-weight: 500;
}

@media (max-width: 960px) {
  .profile-split,
  .info-grid,
  .role-grid {
    grid-template-columns: 1fr;
  }
}
</style>
