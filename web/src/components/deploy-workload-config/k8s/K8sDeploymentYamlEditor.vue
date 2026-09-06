<template>
  <div class="k8s-yaml-editor">
    <div v-if="targetHint" class="k8s-yaml-meta">
      <icon-info-circle class="k8s-yaml-meta-icon" />
      <span>{{ targetHint }}</span>
    </div>

    <div class="k8s-yaml-panel">
      <a-tabs v-model:active-key="activeDoc" type="line" size="medium" class="k8s-yaml-tabs">
        <a-tab-pane key="workload" :title="workloadTabTitle">
          <YamlCodeEditor
            v-model="workloadYaml"
            :min-height="editorHeight"
            doc-label="Workload"
            format="yaml"
            @validate="onWorkloadValidate"
          />
        </a-tab-pane>
        <a-tab-pane key="service" title="访问">
          <YamlCodeEditor
            v-model="serviceYaml"
            :min-height="editorHeight"
            doc-label="Service"
            format="yaml"
            @validate="onServiceValidate"
          />
        </a-tab-pane>
        <a-tab-pane v-if="showIngress" key="ingress" title="域名入口">
          <YamlCodeEditor
            v-model="ingressYaml"
            :min-height="editorHeight"
            doc-label="Ingress"
            format="yaml"
            @validate="onIngressValidate"
          />
        </a-tab-pane>
      </a-tabs>
    </div>
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { IconInfoCircle } from '@arco-design/web-vue/es/icon'
import { k8sWorkloadDocKind } from '@/utils/deployWorkloadConfig'

const YamlCodeEditor = defineAsyncComponent(() => import('@/components/YamlCodeEditor.vue'))

const props = defineProps({
  workload: { type: String, default: '' },
  service: { type: String, default: '' },
  ingress: { type: String, default: '' },
  workloadKind: { type: String, default: 'deployment' },
  showIngress: { type: Boolean, default: false },
  targetHint: { type: String, default: '' },
  deployment: { type: String, default: '' },
})

const emit = defineEmits(['update:workload', 'update:service', 'update:ingress', 'update:deployment'])

const activeDoc = ref('workload')
const editorHeight = 520

const initialWorkload = props.workload || props.deployment

const workloadYaml = ref(initialWorkload)
const serviceYaml = ref(props.service)
const ingressYaml = ref(props.ingress)

const workloadTabTitle = computed(() => `工作负载 (${k8sWorkloadDocKind(props.workloadKind)})`)

watch(
  () => props.workload || props.deployment,
  (v) => {
    if (v !== workloadYaml.value) workloadYaml.value = v
  },
)
watch(
  () => props.service,
  (v) => {
    if (v !== serviceYaml.value) serviceYaml.value = v
  },
)
watch(
  () => props.ingress,
  (v) => {
    if (v !== ingressYaml.value) ingressYaml.value = v
  },
)

watch(workloadYaml, (v) => {
  emit('update:workload', v)
  emit('update:deployment', v)
})
watch(serviceYaml, (v) => emit('update:service', v))
watch(ingressYaml, (v) => emit('update:ingress', v))

const workloadOk = ref(true)
const serviceOk = ref(true)
const ingressOk = ref(true)

const onWorkloadValidate = ({ ok }) => {
  workloadOk.value = ok
}
const onServiceValidate = ({ ok }) => {
  serviceOk.value = ok
}
const onIngressValidate = ({ ok }) => {
  ingressOk.value = ok
}

const yamlValid = computed(() => {
  if (!props.showIngress) return workloadOk.value && serviceOk.value
  return workloadOk.value && serviceOk.value && ingressOk.value
})

defineExpose({ yamlValid })
</script>

<style scoped>
.k8s-yaml-editor {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.k8s-yaml-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.k8s-yaml-meta-icon {
  flex-shrink: 0;
  font-size: 14px;
  color: var(--color-text-3);
}

.k8s-yaml-panel {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.k8s-yaml-tabs :deep(.arco-tabs-nav) {
  margin: 0;
  padding: 0 16px;
  background: var(--color-fill-1);
  border-bottom: 1px solid var(--color-border-2);
}

.k8s-yaml-tabs :deep(.arco-tabs-nav-tab) {
  margin-bottom: 0;
}

.k8s-yaml-tabs :deep(.arco-tabs-content) {
  padding: 0;
}

.k8s-yaml-tabs :deep(.arco-tabs-pane) {
  padding: 0;
}

.k8s-yaml-tabs :deep(.yaml-code-editor .editor-shell) {
  border: none;
  border-radius: 0;
}

.k8s-yaml-tabs :deep(.yaml-code-editor .editor-shell:focus-within) {
  box-shadow: none;
}
</style>
