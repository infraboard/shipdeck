<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">纳管 Zone</h1>
            <a-tag color="arcoblue" size="medium">新建</a-tag>
          </div>
          <p class="detail-hero-desc">
            登记平台级根域名并绑定 DNS Facility；可选创建后立即提交同步 Job。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction
            code="cmdb.domain:manage"
            :disabled="!!submitBlockReason"
            :block-reason="submitBlockReason"
          >
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                创建
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">Zone</div>
            <div class="form-grid">
              <a-form-item label="根域名 (apex)" required class="is-full">
                <a-input
                  v-model="form.apex"
                  placeholder="如 example.com"
                  allow-clear
                />
              </a-form-item>
              <a-form-item label="DNS Facility" required class="is-full">
                <div class="facility-row">
                  <a-select
                    v-model="form.facility_ref"
                    placeholder="选择 kind=dns 的公共设施"
                    allow-clear
                    allow-search
                    :loading="facilityLoading"
                  >
                    <a-option
                      v-for="item in facilityOptions"
                      :key="item.id"
                      :value="item.id"
                      :label="facilityLabel(item)"
                    >
                      {{ facilityLabel(item) }}
                    </a-option>
                  </a-select>
                  <a-button :loading="facilityLoading" @click="loadFacilities">刷新</a-button>
                </div>
                <template #extra>
                  在环境「公共设施」中登记 DNS 接入点（含凭证），再在此绑定。
                </template>
              </a-form-item>
              <a-form-item label="提供商">
                <a-select v-model="form.provider" placeholder="选择提供商">
                  <a-option
                    v-for="opt in providerOptions"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item label="备注" class="is-full">
                <a-textarea
                  v-model="form.note"
                  placeholder="可选说明"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>
            </div>

            <div class="form-section-title">创建后同步</div>
            <div class="form-grid">
              <a-form-item label="立即提交同步 Job" class="is-full">
                <a-switch v-model="form.sync_after" />
                <template #extra>
                  开启后须选择 Agent 环境；由插件拉云侧解析并回写镜像。
                </template>
              </a-form-item>
              <a-form-item
                v-if="form.sync_after"
                label="Agent 环境 (env_name)"
                required
                class="is-full"
              >
                <AgentEnvField v-model="form.agent_env_name" />
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import AgentEnvField from '@/components/AgentEnvField.vue'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { domainProviderOptions, ensureDomainCatalog } from '@/utils/domain'

const router = useRouter()
const { goBack } = useFootprintBack({ name: 'DomainZoneList' })

const loading = ref(false)
const submitting = ref(false)
const facilityLoading = ref(false)
const facilityOptions = ref([])
const providerOptions = ref([])

const form = reactive({
  apex: '',
  facility_ref: '',
  provider: 'tencent',
  note: '',
  sync_after: false,
  agent_env_name: '',
})

const facilityLabel = (item) => {
  const name = item.name || item.id
  const env = item.environment_id ? ` · ${item.environment_id.slice(0, 8)}` : ''
  return `${name}${env}`
}

const submitBlockReason = computed(() => {
  if (!String(form.apex || '').trim()) return '请填写根域名'
  if (!String(form.facility_ref || '').trim()) return '请选择 DNS Facility'
  if (form.sync_after && !String(form.agent_env_name || '').trim()) {
    return '开启立即同步时须选择 Agent 环境'
  }
  return ''
})

const loadFacilities = async () => {
  facilityLoading.value = true
  try {
    const resp = await API.cmdb.FacilityList({
      kind: 'dns',
      page_size: 200,
      page_number: 1,
    })
    facilityOptions.value = resp?.items || []
  } catch {
    facilityOptions.value = []
  } finally {
    facilityLoading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  submitting.value = true
  try {
    const payload = {
      apex: form.apex.trim(),
      facility_ref: form.facility_ref,
      provider: form.provider || 'tencent',
      note: form.note?.trim() || '',
      sync_after: !!form.sync_after,
    }
    if (payload.sync_after) {
      payload.agent_env_name = form.agent_env_name
    }
    const zone = await API.cmdb.CreateDomainZone(payload)
    Message.success(payload.sync_after ? '已纳管并提交同步' : '已纳管 Zone')
    router.replace({ name: 'DomainZoneDetail', params: { id: zone.id } })
  } catch (e) {
    Message.error(e?.message || '创建失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  loading.value = true
  try {
    await ensureDomainCatalog()
    providerOptions.value = domainProviderOptions()
    await loadFacilities()
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.submit-block-hint {
  margin: 0 0 12px;
  color: rgb(var(--orange-6));
  font-size: 13px;
}

.facility-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.facility-row .arco-select {
  flex: 1;
}
</style>
