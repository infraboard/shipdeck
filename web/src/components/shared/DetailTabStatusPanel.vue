<template>
  <div class="dt-status-panel">
    <span v-if="label" class="dt-status-label">{{ label }}</span>
    <div class="dt-status-body">
      <slot />
    </div>
  </div>
</template>

<script setup>
defineProps({
  label: { type: String, default: '' },
})
</script>

<style scoped>
.dt-status-panel {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 12px 14px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
  min-width: 0;
}

.dt-status-label {
  font-size: 11px;
  color: var(--color-text-3);
}

.dt-status-body {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
</style>
