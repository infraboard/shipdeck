<template>
  <div class="mount-path-input">
    <a-input
      class="mount-path-input__field"
      :model-value="modelValue"
      :placeholder="placeholder"
      allow-clear
      @update:model-value="onInput"
    />
    <div class="mount-path-input__actions">
      <a-dropdown trigger="click" position="br" @select="onSelectPreset">
        <a-button type="outline" title="常用挂载路径">常用</a-button>
        <template #content>
          <a-doption v-for="item in presets" :key="item.value" :value="item.value">
            <span class="preset-label">{{ item.label }}</span>
            <code class="preset-path">{{ item.value }}</code>
          </a-doption>
        </template>
      </a-dropdown>
      <a-button type="outline" title="从目录结构选择" @click="treeVisible = true">
        浏览
      </a-button>
    </div>
    <MountPathTreeModal
      v-model:visible="treeVisible"
      :format="format"
      :model-value="modelValue"
      @select="onSelectPreset"
    />
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import MountPathTreeModal from '@/components/MountPathTreeModal.vue'
import { getMountPathPresets } from '@/utils/mountPathPresets'

const props = defineProps({
  modelValue: { type: String, default: '' },
  format: { type: String, default: 'text' },
  placeholder: { type: String, default: '/etc/app/config.yaml' },
})

const emit = defineEmits(['update:modelValue', 'change'])

const presets = computed(() => getMountPathPresets(props.format))
const treeVisible = ref(false)

const onInput = (value) => {
  emit('update:modelValue', value)
  emit('change', value)
}

const onSelectPreset = (value) => {
  emit('update:modelValue', value)
  emit('change', value)
}
</script>

<style scoped>
.mount-path-input {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.mount-path-input__field {
  flex: 1;
  min-width: 0;
}

.mount-path-input__actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.preset-label {
  margin-right: 8px;
  color: var(--color-text-1);
}

.preset-path {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>
