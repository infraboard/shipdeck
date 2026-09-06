<template>
  <WorkloadConfigEditShell class="k8s-dc-edit">
    <div class="dwc-edit-toolbar">
      <ConfigModeSwitch :model-value="mode" @update:model-value="emit('mode-change', $event)" />
      <a-button
        v-if="showSpecFill"
        type="outline"
        size="small"
        :loading="specFilling"
        @click="emit('fill-from-spec')"
      >
        从规格填充
      </a-button>
    </div>

    <div class="dwc-edit-form-card">
      <div class="dwc-edit-form-head">期望运行规格</div>
      <K8sDeploymentVisualForm v-if="mode === 'visual'" v-model="visualModel" class="k8s-visual-form" />
      <K8sDeploymentYamlEditor
        v-else
        ref="yamlEditorRef"
        v-model:workload="yamlWorkload"
        v-model:service="yamlService"
        v-model:ingress="yamlIngress"
        :workload-kind="workloadKind"
        :show-ingress="showIngress"
        :target-hint="targetHint"
      />
    </div>

    <ConfigValidateResult
      :errors="validateResult.errors"
      :warnings="validateResult.warnings"
      :dry-run-level="validateResult.dry_run_level"
      :cluster-reachable="validateResult.cluster_reachable"
      :validation-token="validationToken"
      :validated-at="validatedAt"
    />

    <ConfigSaveBar
      :validating="validating"
      :saving="saving"
      :validation-token="validationToken"
      :validated-at="validatedAt"
      :dirty="dirty"
      @validate="emit('validate')"
      @save="emit('save')"
    />
  </WorkloadConfigEditShell>
</template>

<script setup>
import { computed, ref } from 'vue'
import WorkloadConfigEditShell from '../shared/WorkloadConfigEditShell.vue'
import ConfigModeSwitch from '../shared/ConfigModeSwitch.vue'
import ConfigSaveBar from '../shared/ConfigSaveBar.vue'
import ConfigValidateResult from '../shared/ConfigValidateResult.vue'
import K8sDeploymentVisualForm from './K8sDeploymentVisualForm.vue'
import K8sDeploymentYamlEditor from './K8sDeploymentYamlEditor.vue'

const props = defineProps({
  mode: { type: String, default: 'visual' },
  visualModel: { type: Object, required: true },
  yamlWorkload: { type: String, default: '' },
  yamlService: { type: String, default: '' },
  yamlIngress: { type: String, default: '' },
  workloadKind: { type: String, default: 'deployment' },
  showIngress: { type: Boolean, default: false },
  targetHint: { type: String, default: '' },
  validating: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  validationToken: { type: String, default: '' },
  validatedAt: { type: String, default: '' },
  dirty: { type: Boolean, default: false },
  validateResult: { type: Object, default: () => ({}) },
  showSpecFill: { type: Boolean, default: false },
  specFilling: { type: Boolean, default: false },
  // 兼容旧 prop
  yamlDeployment: { type: String, default: '' },
})

const emit = defineEmits([
  'update:mode',
  'update:visualModel',
  'update:yamlWorkload',
  'update:yamlService',
  'update:yamlIngress',
  'update:yamlDeployment',
  'validate',
  'save',
  'mode-change',
  'fill-from-spec',
])

const mode = computed(() => props.mode)

const visualModel = computed({
  get: () => props.visualModel,
  set: (v) => emit('update:visualModel', v),
})

const yamlWorkload = computed({
  get: () => props.yamlWorkload || props.yamlDeployment,
  set: (v) => {
    emit('update:yamlWorkload', v)
    emit('update:yamlDeployment', v)
  },
})

const yamlService = computed({
  get: () => props.yamlService,
  set: (v) => emit('update:yamlService', v),
})

const yamlIngress = computed({
  get: () => props.yamlIngress,
  set: (v) => emit('update:yamlIngress', v),
})

const workloadKind = computed(() => props.workloadKind)
const showIngress = computed(() => props.showIngress)

const yamlEditorRef = ref(null)
defineExpose({ yamlEditorRef })
</script>
