<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">新建服务账号</h1>
            <a-tag color="arcoblue" size="medium">Service Account</a-tag>
            <a-tag v-if="nsCode" color="purple" size="medium">{{ nsCode }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            非人身份，供 CI / 脚本调用本空间开放接口。创建后请立刻签发 API Key，并按最小权限勾选
            scopes。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
            <span class="disabled-btn-wrap">
              <a-button type="primary" :disabled="true">创建</a-button>
            </span>
          </a-tooltip>
          <a-button
            v-else
            type="primary"
            :loading="submitting"
            @click="handleSubmit"
          >
            创建
          </a-button>
        </div>
      </section>

      <div class="detail-body sa-form-layout">
        <div class="form-card page-panel">
          <a-alert type="info" show-icon class="sa-alert">
            标识名将生成机器用户名 <code>sa.&lt;空间&gt;.&lt;标识&gt;</code>。绑定角色决定 API Key
            可选 scopes 上限；通常绑定「空间成员」只读即可，需要触发流水线再选研发角色。
          </a-alert>

          <a-form :model="form" layout="vertical" class="sa-form">
            <h3 class="section-title">基本信息</h3>
            <div class="form-grid">
              <a-form-item label="标识名" required>
                <a-input
                  v-model="form.name"
                  placeholder="如 ci-deploy / sync-artifacts"
                  allow-clear
                  :max-length="48"
                />
                <template #extra>
                  小写字母、数字、连字符；创建后不可改。预览：
                  <code>{{ usernamePreview }}</code>
                </template>
              </a-form-item>
              <a-form-item label="显示名">
                <a-input
                  v-model="form.display_name"
                  placeholder="如 GitHub Actions 部署"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="描述" class="is-full">
                <a-textarea
                  v-model="form.description"
                  placeholder="用途说明，便于同事识别"
                  :max-length="200"
                  allow-clear
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                />
              </a-form-item>
            </div>

            <h3 class="section-title">绑定角色</h3>
            <p class="section-lead">
              决定该账号在本空间的能力上限；API Key 只能再缩小，不能放大。
            </p>
            <p v-if="submitBlockReason === '请至少绑定一个角色'" class="submit-block-hint">
              {{ submitBlockReason }}
            </p>
            <a-spin :loading="rolesLoading">
              <div v-if="roleOptions.length" class="role-grid">
                <button
                  v-for="r in roleOptions"
                  :key="r.id"
                  type="button"
                  class="role-card"
                  :class="{ 'is-active': form.role_ids.includes(r.id) }"
                  @click="toggleRole(r.id)"
                >
                  <div class="role-card-head">
                    <a-checkbox
                      :model-value="form.role_ids.includes(r.id)"
                      @click.stop
                      @change="() => toggleRole(r.id)"
                    />
                    <span class="role-card-title">{{ r.display_name || r.name }}</span>
                    <a-tag v-if="r.name === 'member'" size="small" color="arcoblue">推荐起步</a-tag>
                  </div>
                  <code class="role-card-code">{{ r.name }}</code>
                  <p class="role-card-desc">
                    {{ r.description || '空间角色，能力由角色矩阵决定。' }}
                  </p>
                </button>
              </div>
              <a-empty v-else description="暂无可用空间角色" />
            </a-spin>
          </a-form>
        </div>

        <aside class="form-card page-panel sa-side">
          <h3 class="section-title">创建后怎么做</h3>
          <ol class="usage-steps">
            <li>保存服务账号</li>
            <li>进入 API Key 页签发密钥并勾选 scopes</li>
            <li>把明文 Key 写入 CI Secret，勿提交仓库</li>
            <li>用 <code>Authorization: Bearer</code> 调用开放接口</li>
          </ol>
          <div class="usage-block">
            <div class="usage-label">本次将绑定</div>
            <div v-if="selectedRoles.length" class="usage-tags">
              <a-tag
                v-for="r in selectedRoles"
                :key="r.id"
                size="small"
                color="arcoblue"
              >
                {{ r.display_name || r.name }}
              </a-tag>
            </div>
            <p v-else class="is-muted">尚未选择角色</p>
          </div>
        </aside>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)

const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: route.params.id },
  query: { tab: 'credentials' },
})

const loading = ref(false)
const submitting = ref(false)
const rolesLoading = ref(false)
const nsCode = ref('')
const roleOptions = ref([])
const defaultRoleId = ref(0)
const form = ref({
  name: '',
  display_name: '',
  description: '',
  role_ids: [],
})

const usernamePreview = computed(() => {
  const name = form.value.name?.trim() || '<标识>'
  const code = nsCode.value || '<空间>'
  return `sa.${code}.${name}`
})

const selectedRoles = computed(() => {
  const set = new Set(form.value.role_ids || [])
  return (roleOptions.value || []).filter((r) => set.has(r.id))
})

const submitBlockReason = computed(() => {
  if (!form.value.name?.trim()) return '请填写标识名'
  if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?$/.test(form.value.name.trim())) {
    return '标识名仅允许小写字母、数字与中间连字符'
  }
  if (!form.value.role_ids?.length) return '请至少绑定一个角色'
  return ''
})

const toggleRole = (id) => {
  const set = new Set(form.value.role_ids || [])
  if (set.has(id)) set.delete(id)
  else set.add(id)
  form.value.role_ids = [...set]
}

const load = async () => {
  try {
    loading.value = true
    rolesLoading.value = true
    const [ns, opts] = await Promise.all([
      API.mcenter.NamespaceDetail(nsId.value),
      API.mcenter.NamespaceMemberOptions(nsId.value),
    ])
    nsCode.value = ns?.code || ''
    roleOptions.value = opts?.roles || []
    defaultRoleId.value = opts?.default_role_id || 0
    if (defaultRoleId.value) {
      form.value.role_ids = [defaultRoleId.value]
    }
  } catch {
    roleOptions.value = []
  } finally {
    rolesLoading.value = false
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
    const created = await API.mcenter.CreateServiceAccount(nsId.value, {
      name: form.value.name.trim(),
      display_name: form.value.display_name?.trim() || undefined,
      description: form.value.description?.trim() || '',
      role_ids: form.value.role_ids,
    })
    Message.success('服务账号已创建，请继续签发 API Key')
    const saId = created?.id
    if (saId) {
      router.replace({
        name: 'ServiceAccountApiKeyList',
        params: { id: nsId.value, saId },
      })
      return
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.disabled-btn-wrap {
  display: inline-block;
}

.sa-form-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 16px;
  align-items: start;
}

.sa-alert {
  margin-bottom: 16px;
}

.section-title {
  margin: 0 0 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.section-lead {
  margin: 0 0 12px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.sa-form .section-title {
  margin-top: 20px;
}

.sa-form .section-title:first-of-type {
  margin-top: 0;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid .is-full {
  grid-column: 1 / -1;
}

.submit-block-hint {
  margin: 0 0 10px;
  font-size: 12px;
  color: rgb(var(--warning-6));
}

.role-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}

.role-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-height: 110px;
}

.role-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.role-card-head {
  display: flex;
  align-items: center;
  gap: 8px;
}

.role-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.role-card-code {
  font-size: 11px;
  color: var(--color-text-3);
}

.role-card-desc {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-2);
  line-height: 1.45;
  flex: 1;
}

.sa-side {
  position: sticky;
  top: 16px;
}

.usage-steps {
  margin: 0 0 16px;
  padding-left: 18px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.65;
}

.usage-block {
  margin-top: 8px;
}

.usage-label {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.usage-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.is-muted {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

@media (max-width: 1100px) {
  .sa-form-layout {
    grid-template-columns: 1fr;
  }

  .sa-side {
    position: static;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
