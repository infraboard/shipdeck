<template>
  <div class="env-lifecycle-guide">
    <div class="guide-header">
      <span class="guide-title">各阶段说明</span>
      <a-button type="text" size="mini" class="guide-toggle" @click="expanded = !expanded">
        {{ expanded ? '收起全部' : '展开全部阶段' }}
        <icon-up v-if="expanded" />
        <icon-down v-else />
      </a-button>
    </div>
    <div
      v-for="opt in visibleOptions"
      :key="opt.value"
      class="guide-item"
      :class="{ 'is-current': normalizeEnvStatus(currentStatus) === opt.value }"
    >
      <span class="guide-label">{{ opt.label }}</span>
      <span class="guide-detail">{{ opt.detail }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { IconDown, IconUp } from '@arco-design/web-vue/es/icon'
import { ENV_STATUS_OPTIONS, normalizeEnvStatus } from '@/utils/environment'

const props = defineProps({
  /** 当前生命周期状态 */
  currentStatus: { type: String, default: 'active' },
})

const expanded = ref(false)

const visibleOptions = computed(() => {
  if (expanded.value) return ENV_STATUS_OPTIONS
  const cur = normalizeEnvStatus(props.currentStatus)
  const found = ENV_STATUS_OPTIONS.find((o) => o.value === cur)
  return found ? [found] : ENV_STATUS_OPTIONS.slice(0, 1)
})
</script>

<style scoped>
.env-lifecycle-guide {
  display: block;
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-2);
  line-height: 1.55;
}

.guide-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.guide-title {
  font-weight: 600;
  color: var(--color-text-1);
}

.guide-toggle {
  flex-shrink: 0;
  padding: 0 4px;
  color: var(--color-text-3);
}

.guide-item {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr);
  gap: 8px;
  padding: 6px 0;
  border-top: 1px solid var(--color-border-2);
}

.guide-item:first-of-type {
  border-top: none;
  padding-top: 0;
}

.guide-item.is-current .guide-label {
  color: rgb(var(--primary-6));
}

.guide-label {
  font-weight: 600;
  color: var(--color-text-1);
  white-space: nowrap;
}

.guide-detail {
  min-width: 0;
  color: var(--color-text-3);
  word-break: break-word;
}

.guide-item.is-current .guide-detail {
  color: var(--color-text-2);
}
</style>
