<template>
  <a-dropdown trigger="click" position="br" :popup-max-height="false">
    <a-button :title="title">
      <template #icon><icon-settings /></template>
      {{ label }}
    </a-button>
    <template #content>
      <div class="col-setting" @click.stop>
        <div class="col-setting-head">
          <span>显示列</span>
          <a-button type="text" size="small" @click="emit('reset')">重置</a-button>
        </div>
        <div class="col-setting-hint">导出将使用当前勾选列（与表格一致）</div>
        <a-checkbox
          v-for="opt in options"
          :key="opt.key"
          class="col-setting-item"
          :model-value="opt.checked"
          :disabled="opt.disabled"
          @change="(checked) => emit('toggle', opt.key, checked)"
        >
          {{ opt.title }}
        </a-checkbox>
      </div>
    </template>
  </a-dropdown>
</template>

<script setup>
import { IconSettings } from '@arco-design/web-vue/es/icon'

defineProps({
  options: { type: Array, default: () => [] },
  label: { type: String, default: '列设置' },
  title: { type: String, default: '配置表格显示列；导出跟随勾选' },
})

const emit = defineEmits(['toggle', 'reset'])
</script>

<style scoped>
.col-setting {
  min-width: 180px;
  padding: 8px 12px 10px;
}

.col-setting-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 4px;
  font-weight: 500;
  color: var(--color-text-1);
}

.col-setting-hint {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}

.col-setting-item {
  display: flex;
  width: 100%;
  margin: 0 0 6px;
}
</style>
