<template>
  <div class="vm-yaml-editor">
    <p v-if="targetHint" class="vm-yaml-hint">{{ targetHint }}</p>
    <YamlCodeEditor
      v-model="instanceGroupYaml"
      :min-height="520"
      doc-label="Instance Group"
      format="yaml"
      @validate="onValidate"
    />
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, ref, watch } from 'vue'

const YamlCodeEditor = defineAsyncComponent(() => import('@/components/YamlCodeEditor.vue'))

const props = defineProps({
  instanceGroup: { type: String, default: '' },
  targetHint: { type: String, default: '' },
})

const emit = defineEmits(['update:instanceGroup'])

const instanceGroupYaml = ref(props.instanceGroup)

watch(
  () => props.instanceGroup,
  (v) => {
    if (v !== instanceGroupYaml.value) instanceGroupYaml.value = v
  },
)

watch(instanceGroupYaml, (v) => emit('update:instanceGroup', v))

const yamlOk = ref(true)
const onValidate = ({ ok }) => {
  yamlOk.value = ok
}

const yamlValid = computed(() => yamlOk.value)
defineExpose({ yamlValid })
</script>

<style scoped>
.vm-yaml-hint {
  margin: 0 0 12px;
  padding: 8px 12px;
  font-size: 12px;
  color: var(--color-text-2);
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}
</style>
