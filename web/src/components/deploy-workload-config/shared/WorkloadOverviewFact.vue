<template>
  <div class="dwc-overview-fact" :class="{ 'is-wide': wide, 'is-half': half }">
    <div v-if="$slots.icon" class="dwc-overview-fact-icon">
      <slot name="icon" />
    </div>
    <div class="dwc-overview-fact-body">
      <span class="dwc-overview-fact-label">{{ label }}</span>
      <span
        class="dwc-overview-fact-value"
        :class="{ 'is-mono': mono }"
        :title="valueTitle || String(value)"
      >
        {{ value || '-' }}
      </span>
    </div>
  </div>
</template>

<script setup>
defineProps({
  label: { type: String, required: true },
  value: { type: String, default: '' },
  valueTitle: { type: String, default: '' },
  mono: { type: Boolean, default: false },
  wide: { type: Boolean, default: false },
  half: { type: Boolean, default: false },
})
</script>

<style scoped>
.dwc-overview-fact {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 12px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  min-width: 0;
}

.dwc-overview-fact.is-wide {
  grid-column: 1 / -1;
}

.dwc-overview-fact.is-half {
  grid-column: span 2;
}

.dwc-overview-fact-icon {
  display: flex;
  align-items: center;
  flex-shrink: 0;
  font-size: 14px;
  color: var(--color-text-3);
  margin-top: 1px;
}

.dwc-overview-fact-body {
  flex: 1;
  min-width: 0;
}

.dwc-overview-fact-label {
  display: block;
  font-size: 11px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}

.dwc-overview-fact-value {
  display: block;
  font-size: 13px;
  color: var(--color-text-1);
  line-height: 1.45;
  word-break: break-all;
}

.dwc-overview-fact-value.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}
</style>
