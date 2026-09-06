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
              <h1 class="detail-hero-title">{{ heroTitle }}</h1>
              <a-tag :color="detail.enabled ? 'green' : 'gray'" size="medium">
                {{ detail.enabled ? '已启用' : '已禁用' }}
              </a-tag>
              <a-tag
                :color="isNamespaceAuth ? 'orangered' : 'green'"
                size="medium"
              >
                {{ isNamespaceAuth ? '空间授权' : '全局授权' }}
              </a-tag>
              <a-tag v-if="detail.expired_at && isExpired(detail.expired_at)" color="red" size="medium">
                已过期
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ heroDesc }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="mcenter.policy:manage">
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
              <h3 class="detail-block-title">授权信息</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">用户</div>
                  <div class="detail-field-value">
                    {{ detail.user?.user_name || detail.user_id || '-' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">项目空间</div>
                  <div class="detail-field-value">
                    <code>{{ detail.namespace || '*' }}</code>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">状态</div>
                  <div class="detail-field-value">
                    <a-badge
                      :status="detail.enabled ? 'success' : 'default'"
                      :text="detail.enabled ? '已启用' : '已禁用'"
                    />
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">有效期</div>
                  <div class="detail-field-value">
                    <template v-if="!detail.expired_at">永久有效</template>
                    <template v-else>
                      {{ formatTime(detail.expired_at) }}
                      <a-tag
                        v-if="isExpired(detail.expired_at)"
                        size="small"
                        color="red"
                        style="margin-left: 8px"
                      >
                        已过期
                      </a-tag>
                    </template>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">来源</div>
                  <div class="detail-field-value">{{ sourceLabel }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">创建时间</div>
                  <div class="detail-field-value">{{ formatTime(detail.created_at) }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">ID</div>
                  <div class="detail-field-value">{{ detail.id }}</div>
                </div>
              </div>
            </section>

            <section class="detail-block">
              <div class="block-head">
                <h3 class="detail-block-title">绑定角色</h3>
                <a-tag size="small" color="purple">{{ boundRoles.length }}</a-tag>
              </div>
              <p class="block-lead">该授权实际生效的角色能力包。</p>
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
              <a-empty v-else description="未绑定角色" />
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="授权不存在" />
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
const { goBack } = useFootprintBack({ name: 'PolicyList' })
const loading = ref(false)
const detail = ref(null)

const boundRoles = computed(() => {
  if (detail.value?.roles?.length) return detail.value.roles
  if (detail.value?.role) return [detail.value.role]
  return []
})

const isNamespaceAuth = computed(() => {
  const ns = detail.value?.namespace
  if (ns && ns !== '*') return true
  return boundRoles.value.some((r) => r.scope === 'namespace')
})

const heroTitle = computed(() => {
  const user = detail.value?.user?.user_name
  const role = boundRoles.value[0]?.display_name || boundRoles.value[0]?.name
  if (user && role) {
    if (boundRoles.value.length > 1) return `${user} · ${role} 等`
    return `${user} · ${role}`
  }
  return '授权详情'
})

const heroDesc = computed(() => {
  const descs = boundRoles.value.map((r) => r.description).filter(Boolean)
  if (descs.length) return descs.join('；')
  return '用户与角色的授权绑定'
})

const sourceLabel = computed(() => {
  const s = detail.value?.source
  if (s === 'access_request') return '权限申请'
  if (s === 'system') return '系统绑定'
  if (s === 'manual') return '手动授权'
  return s || '手动授权'
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const isExpired = (time) => {
  if (!time) return false
  return new Date(time).getTime() <= Date.now()
}

const goEdit = () => {
  router.push({ name: 'PolicyEdit', params: { id: route.params.id } })
}

const goRole = (id) => {
  router.push({ name: 'RoleDetail', params: { id } })
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.mcenter.PolicyDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

onMounted(loadDetail)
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
