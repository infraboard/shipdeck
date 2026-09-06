<template>
  <div class="dwc-metric" :class="{ 'is-highlight': highlight }">
    <div v-if="$slots.icon" class="dwc-metric-icon">
      <slot name="icon" />
    </div>
    <div class="dwc-metric-body">
      <div class="dwc-metric-value" :class="{ 'is-mono': mono }" :title="String(value)">
        {{ value }}
      </div>
      <div class="dwc-metric-label">{{ label }}</div>
      <div v-if="hint" class="dwc-metric-hint is-muted">{{ hint }}</div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  label: { type: String, required: true },
  value: { type: [String, Number], default: '-' },
  hint: { type: String, default: '' },
  mono: { type: Boolean, default: false },
  highlight: { type: Boolean, default: false },
})
</script>

<style scoped>
.dwc-metric {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 14px 16px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
  min-width: 0;
}

.dwc-metric-icon {
  display: flex;
  align-items: center;
  flex-shrink: 0;
  font-size: 16px;
  color: var(--color-text-3);
  margin-top: 2px;
}

.dwc-metric-body {
  flex: 1;
  min-width: 0;
}

.dwc-metric.is-highlight {
  border-color: var(--color-border-2);
  background: var(--color-bg-1);
}

.dwc-metric.is-highlight .dwc-metric-value {
  color: var(--color-text-1);
}

.dwc-metric-value {
  font-size: 18px;
  font-weight: 600;
  line-height: 1.35;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dwc-metric-value.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 14px;
  font-weight: 500;
}

.dwc-metric-label {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.dwc-metric-hint {
  margin-top: 2px;
  font-size: 11px;
  line-height: 1.4;
}
</style>
