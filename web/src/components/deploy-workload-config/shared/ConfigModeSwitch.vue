<template>
  <a-radio-group
    :model-value="modelValue"
    type="button"
    class="dwc-mode-switch"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <a-radio value="visual">可视化</a-radio>
    <a-radio value="yaml">{{ manifestLabel }}</a-radio>
  </a-radio-group>
</template>

<script setup>
defineProps({
  modelValue: { type: String, default: 'visual' },
  manifestLabel: { type: String, default: 'YAML' },
})

const emit = defineEmits(['update:modelValue'])
</script>

<style scoped>
.dwc-mode-switch :deep(.arco-radio-button) {
  min-width: 72px;
  text-align: center;
}
</style>
