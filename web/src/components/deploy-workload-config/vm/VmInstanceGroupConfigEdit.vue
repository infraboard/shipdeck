<template>
  <WorkloadConfigEditShell class="vm-ig-edit">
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
      <VmInstanceGroupVisualForm v-if="mode === 'visual'" v-model="visualModel" class="vm-visual-form" />
      <VmInstanceGroupYamlEditor
        v-else
        ref="yamlEditorRef"
        v-model:instance-group="yamlInstanceGroup"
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
import VmInstanceGroupVisualForm from './VmInstanceGroupVisualForm.vue'
import VmInstanceGroupYamlEditor from './VmInstanceGroupYamlEditor.vue'

const props = defineProps({
  mode: { type: String, default: 'visual' },
  visualModel: { type: Object, required: true },
  yamlInstanceGroup: { type: String, default: '' },
  targetHint: { type: String, default: '' },
  validating: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  validationToken: { type: String, default: '' },
  validatedAt: { type: String, default: '' },
  dirty: { type: Boolean, default: false },
  validateResult: { type: Object, default: () => ({}) },
  showSpecFill: { type: Boolean, default: false },
  specFilling: { type: Boolean, default: false },
})

const emit = defineEmits([
  'update:mode',
  'update:visualModel',
  'update:yamlInstanceGroup',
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
const yamlInstanceGroup = computed({
  get: () => props.yamlInstanceGroup,
  set: (v) => emit('update:yamlInstanceGroup', v),
})

const yamlEditorRef = ref(null)
defineExpose({ yamlEditorRef })
</script>
