<template>
  <a-form-item
    label="注册中心"
    field="registry_facility_ref"
    tooltip="应用自选 Nacos / Consul / Eureka；平台部署时注入连接与染色 tag。"
    class="is-full"
  >
    <div class="registry-select-row">
      <a-select
        v-model="model.registry_facility_ref"
        allow-clear
        allow-search
        :loading="loading"
        placeholder="可选；留空则应用自配注册中心"
      >
        <a-option
          v-for="r in items"
          :key="r.facility_id"
          :value="r.facility_id"
          :label="registrySelectLabel(r)"
          :disabled="!r.enabled"
        />
      </a-select>
      <a-button :disabled="!environmentId" @click="reload">
        <template #icon><icon-refresh /></template>
        刷新
      </a-button>
    </div>
    <template #extra>
      环境内可登记多套注册中心；平台不替应用选择框架，只注入 MDEPLOY_RELEASE_TAG 与连接 env。
    </template>
  </a-form-item>

  <a-form-item
    v-if="model.registry_facility_ref"
    label="注册服务名"
    field="registry_service_name"
    tooltip="写入 MDEPLOY_REGISTRY_SERVICE_NAME；路由仍由应用框架完成。"
  >
    <a-input
      v-model="model.registry_service_name"
      placeholder="如 order-api"
      allow-clear
    />
  </a-form-item>

  <a-form-item
    v-if="model.registry_facility_ref"
    label="Namespace 覆盖"
    field="registry_namespace_override"
    tooltip="覆盖设施 labels 中的 nacos_namespace 等；留空用设施默认。"
    class="is-full"
  >
    <a-input v-model="model.registry_namespace_override" placeholder="可选" allow-clear />
  </a-form-item>
</template>

<script setup>
import { ref, watch } from 'vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'

const props = defineProps({
  model: { type: Object, required: true },
  environmentId: { type: String, default: '' },
})

const loading = ref(false)
const items = ref([])

const registrySelectLabel = (r) => {
  if (!r) return ''
  const provider = r.provider || '-'
  return `${r.name}（${provider}）`
}

const reload = async () => {
  const envId = String(props.environmentId || '').trim()
  if (!envId) {
    items.value = []
    return
  }
  loading.value = true
  try {
    const resp = await API.mdeploy.DiscoveryRegistries(envId)
    items.value = resp?.items || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => props.environmentId,
  () => {
    reload()
  },
  { immediate: true },
)
</script>

<style scoped>
.registry-select-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.registry-select-row :deep(.arco-select) {
  flex: 1;
  min-width: 0;
}
</style>
