<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ secretName || '跨空间共享' }}</h1>
            <a-tag color="purple" size="medium">共享授权</a-tag>
            <a-tag color="cyan" size="medium">{{ secretKindLabel(secretKind) }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            显式授权其它业务空间创建对本 Secret 的一级引用指针；未授权则无法创建引用。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.secret:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                保存共享授权
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">授权模式</div>
            <div class="mode-grid">
              <button
                v-for="opt in SECRET_SHARE_MODE_OPTIONS"
                :key="opt.value"
                type="button"
                class="mode-card"
                :class="{ 'is-active': form.mode === opt.value }"
                @click="form.mode = opt.value"
              >
                <div class="mode-card-top">
                  <span class="mode-card-title">{{ opt.label }}</span>
                </div>
                <p class="mode-card-desc">{{ opt.desc }}</p>
              </button>
            </div>

            <template v-if="form.mode === 'allowlist'">
              <div class="form-section-title">授权空间</div>
              <p class="block-lead">
                仅下列空间可在本空间创建「跨空间引用」类型 Secret，指向本密钥（一级指针，不可再引用）。
              </p>
              <a-form-item label="可用空间" field="allowed_namespaces" required>
                <a-select
                  v-model="form.allowed_namespaces"
                  multiple
                  allow-search
                  allow-clear
                  :loading="nsLoading"
                  placeholder="选择可引用本密钥的空间"
                >
                  <a-option
                    v-for="ns in namespaceOptions"
                    :key="ns.code"
                    :value="ns.code"
                    :label="ns.name || ns.code"
                  >
                    <div class="ns-opt">
                      <span>{{ ns.name || ns.code }}</span>
                      <span class="option-muted">{{ ns.code }}</span>
                    </div>
                  </a-option>
                </a-select>
              </a-form-item>
            </template>
            <a-alert
              v-else
              type="info"
              show-icon
              style="margin-top: 12px"
            >
              当前不共享：其它空间无法创建指向本 Secret 的引用。
            </a-alert>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSecretDomain } from '@/composables/useSecretDomain'
import {
  SECRET_SHARE_MODE_OPTIONS,
  ensureSecretCatalog,
  isSecretReference,
  secretKindLabel,
} from '@/utils/secret'

const route = useRoute()
const secretId = computed(() => String(route.params.id || ''))
const { routes } = useSecretDomain()
const { goBack } = useFootprintBack({
  name: routes.value.detail,
  params: { id: secretId.value },
})

const loading = ref(false)
const submitting = ref(false)
const nsLoading = ref(false)
const secretName = ref('')
const secretKind = ref('general')
const namespaceOptions = ref([])

const form = reactive({
  mode: 'none',
  allowed_namespaces: [],
})

const loadNamespaces = async () => {
  nsLoading.value = true
  try {
    const res = await API.mcenter.NamespaceList({ page_size: 200, page_number: 1, enabled: true })
    namespaceOptions.value = (res?.items || []).map((ns) => ({
      code: ns.code || ns.name,
      name: ns.name || ns.code,
    }))
  } catch (e) {
    Message.error(e?.message || '加载空间列表失败')
  } finally {
    nsLoading.value = false
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    const data = await API.flow.SecretDetail(secretId.value)
    if (isSecretReference(data)) {
      Message.warning('引用类型 Secret 不能配置共享；请到目标 Secret 授权')
      goBack()
      return
    }
    secretName.value = data.secret_name || ''
    secretKind.value = data.secret_kind || 'general'
    form.mode = data.share_policy?.mode || 'none'
    form.allowed_namespaces = [...(data.share_policy?.allowed_namespaces || [])]
  } catch (e) {
    Message.error(e?.message || '加载失败')
    goBack()
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (form.mode === 'allowlist' && !form.allowed_namespaces.length) {
    Message.warning('请至少选择一个授权空间')
    return
  }
  submitting.value = true
  try {
    await API.flow.UpdateSecretShare(secretId.value, {
      share_policy: {
        mode: form.mode,
        allowed_namespaces: form.mode === 'allowlist' ? [...form.allowed_namespaces] : [],
      },
    })
    Message.success('共享授权已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureSecretCatalog()
  await Promise.all([loadNamespaces(), loadDetail()])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.form-section-title {
  margin: 0 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}
.form-section-title:not(:first-child) {
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--color-border-2);
}
.block-lead {
  margin: -4px 0 12px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}
.mode-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 8px;
}
.mode-card {
  display: block;
  width: 100%;
  margin: 0;
  padding: 14px;
  text-align: left;
  cursor: pointer;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  border-radius: 0;
}
.mode-card.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
}
.mode-card-title {
  font-weight: 600;
  color: var(--color-text-1);
}
.mode-card-desc {
  margin: 6px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.45;
}
.ns-opt {
  display: flex;
  gap: 8px;
  align-items: baseline;
}
.option-muted {
  color: var(--color-text-3);
  font-size: 12px;
}
@media (max-width: 768px) {
  .mode-grid {
    grid-template-columns: 1fr;
  }
}
</style>
