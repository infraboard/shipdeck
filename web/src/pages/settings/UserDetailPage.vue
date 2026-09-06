<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ detail.user_name }}</h1>
              <a-tag v-if="detail.is_admin" color="orangered" size="medium">管理员</a-tag>
              <a-tag v-if="detail.enabled_api" color="arcoblue" size="medium">接口调用</a-tag>
              <a-tag :color="detail.activate ? 'green' : 'gray'" size="medium">
                {{ detail.activate ? '已激活' : '未激活' }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">{{ detail.description || '暂无描述' }}</p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="mcenter.user:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-blocks">
            <section class="detail-block">
              <h3 class="detail-block-title">基本信息</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">用户名</div>
                  <div class="detail-field-value">{{ detail.user_name }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">昵称</div>
                  <div class="detail-field-value" :class="{ 'is-muted': !detail.nick_name }">
                    {{ detail.nick_name || '-' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">邮箱</div>
                  <div class="detail-field-value" :class="{ 'is-muted': !detail.email }">
                    {{ detail.email || '-' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">手机</div>
                  <div class="detail-field-value" :class="{ 'is-muted': !detail.mobile }">
                    {{ detail.mobile || '-' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">类型</div>
                  <div class="detail-field-value">
                    {{ detail.is_admin ? '管理员' : '普通用户' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">接口调用</div>
                  <div class="detail-field-value">
                    <a-badge
                      :status="detail.enabled_api ? 'success' : 'default'"
                      :text="detail.enabled_api ? '已开启' : '未开启'"
                    />
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">创建时间</div>
                  <div class="detail-field-value">{{ formatTime(detail.created_at) }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">ID</div>
                  <div class="detail-field-value">{{ detail.id }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">描述</div>
                  <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                    {{ detail.description || '-' }}
                  </div>
                </div>
              </div>
            </section>

            <section class="detail-block">
              <div class="block-head">
                <h3 class="detail-block-title">平台角色</h3>
                <a-tag size="small" color="purple">{{ boundRoles.length }}</a-tag>
              </div>
              <p class="block-lead">
                创建用户时系统默认绑定全局角色；空间内角色请在对应项目的「项目成员」查看。
              </p>
              <div v-if="boundRoles.length" class="role-grid">
                <div v-for="role in boundRoles" :key="role.id || role.name" class="role-card">
                  <div class="role-card-head">
                    <span class="role-name">{{ role.display_name || role.name }}</span>
                    <a-tag size="small" :color="role.scope === 'namespace' ? 'orangered' : 'green'">
                      {{ role.scope === 'namespace' ? '空间' : '全局' }}
                    </a-tag>
                  </div>
                  <p class="role-desc">{{ role.description || '暂无描述' }}</p>
                  <a-button
                    v-if="role.id"
                    type="text"
                    class="role-link"
                    @click="goRole(role.id)"
                  >
                    查看角色定义
                  </a-button>
                </div>
              </div>
              <a-empty v-else description="尚未绑定平台角色" />
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="用户不存在" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconLeft, IconEdit } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'UserList' })
const loading = ref(false)
const detail = ref(null)

const boundRoles = computed(() => detail.value?.roles || [])

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const goEdit = () => {
  router.push({ name: 'UserEdit', params: { id: route.params.id } })
}

const goRole = (id) => {
  router.push({ name: 'RoleDetail', params: { id } })
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.mcenter.UserDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

onMounted(() => loadDetail())
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.block-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.block-head .detail-block-title {
  margin: 0;
}

.block-lead {
  margin: 0 0 14px;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.role-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.role-card {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.role-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.role-name {
  font-weight: 600;
  color: var(--color-text-1);
}

.role-desc {
  margin: 8px 0 0;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.role-link {
  margin-top: 8px;
  padding-left: 0;
}

@media (max-width: 768px) {
  .role-grid {
    grid-template-columns: 1fr;
  }
}
</style>
