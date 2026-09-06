<template>
  <div class="dt-metric-chip" :class="{ 'is-highlight': highlight }">
    <div v-if="$slots.icon" class="dt-metric-icon">
      <slot name="icon" />
    </div>
    <div class="dt-metric-body">
      <div class="dt-metric-value" :class="{ 'is-mono': mono }">{{ value }}</div>
      <div class="dt-metric-label">{{ label }}</div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  label: { type: String, required: true },
  value: { type: [String, Number], default: '-' },
  mono: { type: Boolean, default: false },
  highlight: { type: Boolean, default: false },
})
</script>

<style scoped>
.dt-metric-chip {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 12px 14px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
  min-width: 0;
}

.dt-metric-chip.is-highlight {
  border-color: var(--color-border-2);
  background: var(--color-bg-1);
}

.dt-metric-icon {
  display: flex;
  align-items: center;
  flex-shrink: 0;
  font-size: 15px;
  color: var(--color-text-3);
  margin-top: 2px;
}

.dt-metric-body {
  flex: 1;
  min-width: 0;
}

.dt-metric-value {
  font-size: 16px;
  font-weight: 600;
  line-height: 1.35;
  color: var(--color-text-1);
}

.dt-metric-value.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 14px;
  font-weight: 600;
}

.dt-metric-label {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
}
</style>
