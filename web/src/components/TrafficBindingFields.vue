<template>
  <a-form-item
    v-if="showProvider"
    label="流量对接"
    field="traffic_provider"
    tooltip="切流执行面。APISIX 走环境网关；负载均衡需配置 Webhook；手动仅记账。"
  >
    <a-select
      v-model="model.traffic_provider"
      :disabled="disabledProvider"
      allow-clear
      placeholder="默认由后端推断"
    >
      <a-option
        v-for="item in DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS"
        :key="item.value"
        :value="item.value"
        :label="item.label"
      />
    </a-select>
    <template #extra>{{ providerExtra }}</template>
  </a-form-item>

  <template v-if="isApisix">
    <a-form-item
      label="网关"
      field="gateway_facility_ref"
      tooltip="钉死某套网关设施；留空则自动挑选环境内唯一公共 APISIX。"
    >
      <div class="gateway-select-row">
        <a-select
          v-model="model.gateway_facility_ref"
          allow-clear
          allow-search
          :loading="loading"
          placeholder="默认：环境内唯一公共网关"
        >
          <a-option
            v-for="g in options"
            :key="g.facility_id"
            :value="g.facility_id"
            :label="gatewaySelectLabel(g)"
            :disabled="!g.enabled"
          />
        </a-select>
        <a-button :disabled="!environmentId" @click="reload">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
      </div>
      <template #extra>
        未指定时自动挑选唯一公共网关；多套公共网关必须显式选择。空间独占网关仅当前工作空间可见，且必须显式选择。
      </template>
    </a-form-item>

    <a-form-item
      v-if="showBackendRef"
      label="节点"
      field="backend_ref"
      tooltip="本槽 APISIX upstream 节点，host:port；多个用逗号分隔。"
    >
      <a-input
        v-model="model.backend_ref"
        placeholder="如 10.0.1.11:8080 或 10.0.1.11:8080,10.0.1.12:8080"
        allow-clear
      />
      <template #extra>切流时必填。禁止填 http(s) URL；Webhook 走全局流量配置。</template>
    </a-form-item>

    <a-form-item
      v-if="showGatewayRef"
      label="APISIX 路由 ID"
      field="gateway_ref"
      tooltip="覆盖默认 lane_id 作为 Route/Upstream id。"
    >
      <a-input v-model="model.gateway_ref" placeholder="默认等于泳道 ID" allow-clear />
      <template #extra>仅字母数字 . _ -；留空则用泳道 ID。</template>
    </a-form-item>
  </template>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS } from '@/utils/deployUnit'
import { gatewaySelectLabel, gatewaysVisibleInNamespace } from '@/utils/gateway'
import token from '@/stores/token'

const props = defineProps({
  model: { type: Object, required: true },
  environmentId: { type: String, default: '' },
  appId: { type: String, default: '' },
  disabledProvider: { type: Boolean, default: false },
  showProvider: { type: Boolean, default: true },
  showGatewayRef: { type: Boolean, default: false },
  showBackendRef: { type: Boolean, default: true },
})

const loading = ref(false)
const allItems = ref([])
const currentNamespace = computed(() => token.value?.namespace_name || 'default')

const isApisix = computed(() => {
  const p = String(props.model?.traffic_provider || 'apisix')
  return p === 'apisix'
})

const providerExtra = computed(() => {
  const hit = (DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS || []).find(
    (o) => o.value === props.model?.traffic_provider,
  )
  const catalogLine = [hit?.hint, hit?.detail].filter(Boolean).join('；')
  return catalogLine || '真实切流在发布会话触发；APISIX 未登记网关时动作会失败。'
})

const options = computed(() =>
  gatewaysVisibleInNamespace(allItems.value, currentNamespace.value),
)

const reload = async () => {
  const envId = String(props.environmentId || '').trim()
  if (!envId) {
    allItems.value = []
    return
  }
  loading.value = true
  try {
    const resp = await API.mdeploy.GatewayList({
      environment_id: envId,
      page_size: 200,
      page_number: 1,
    })
    allItems.value = resp?.items || []
  } catch {
    allItems.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.environmentId, currentNamespace.value],
  () => {
    reload()
  },
  { immediate: true },
)
</script>

<style scoped>
.gateway-select-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.gateway-select-row :deep(.arco-select) {
  flex: 1;
  min-width: 0;
}
</style>
