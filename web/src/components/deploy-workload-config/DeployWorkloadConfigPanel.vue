<template>
  <div class="dwc-panel">
    <component
      :is="panel.View"
      v-if="panel"
      :unit="unit"
      @edit="goEdit"
    />

    <section v-else class="dwc-unsupported detail-block">
      <a-empty description="该平台部署配置编辑器开发中" />
      <p class="is-muted dwc-unsupported-hint">
        当前为 {{ unit.platform }}/{{ unit.kind }}，暂支持 k8s、vm/instance_group、aws/lambda 与 aws/cfn_stack。
      </p>
      <pre v-if="showRaw" class="dwc-raw-json">{{ rawJson }}</pre>
      <a-button v-if="!showRaw" type="text" size="small" @click="showRaw = true">查看原始配置</a-button>
    </section>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { resolveWorkloadConfigPanel } from './index.js'

const props = defineProps({
  unit: { type: Object, required: true },
})

const router = useRouter()
const showRaw = ref(false)

const panel = computed(() =>
  resolveWorkloadConfigPanel(props.unit?.platform, props.unit?.kind),
)

const rawJson = computed(() =>
  JSON.stringify(
    {
      workload_spec: props.unit?.workload_spec,
      exposure: props.unit?.exposure,
      target: props.unit?.target,
    },
    null,
    2,
  ),
)

const goEdit = () => {
  router.push({
    name: 'DeployUnitWorkloadConfigEdit',
    params: { id: props.unit.id },
  })
}
</script>

<style scoped>
.dwc-panel {
  padding: 0;
  margin: 0;
}

.dwc-unsupported {
  text-align: center;
  padding: 32px 16px;
}

.dwc-unsupported-hint {
  margin: 8px 0 0;
  font-size: 12px;
}

.dwc-raw-json {
  margin-top: 16px;
  padding: 12px;
  text-align: left;
  font-size: 11px;
  background: var(--color-fill-2);
  overflow: auto;
  max-height: 240px;
}
</style>
