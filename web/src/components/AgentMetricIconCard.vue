<template>
  <div class="metric-icon-card" :class="{ 'is-warn': warn, 'is-danger': danger }">
    <div class="metric-icon-card-head">
      <div class="metric-icon-badge" aria-hidden="true">
        <slot name="icon" />
      </div>
      <div class="metric-icon-meta">
        <div class="metric-icon-label">{{ label }}</div>
        <div class="metric-icon-value mono">{{ valueText }}</div>
      </div>
    </div>
    <div
      v-if="percent != null"
      class="metric-bar"
      role="progressbar"
      :aria-valuenow="clamped"
      aria-valuemin="0"
      aria-valuemax="100"
    >
      <div class="metric-bar-fill" :style="{ width: `${clamped}%`, background: barColor }" />
    </div>
    <div v-if="hint" class="metric-icon-hint is-muted">{{ hint }}</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  label: { type: String, required: true },
  valueText: { type: String, default: '-' },
  /** 0–100 */
  percent: { type: Number, default: null },
  hint: { type: String, default: '' },
})

const clamped = computed(() => {
  if (props.percent == null || Number.isNaN(Number(props.percent))) return 0
  return Math.max(0, Math.min(100, Number(props.percent)))
})

const warn = computed(() => clamped.value >= 70 && clamped.value < 90)
const danger = computed(() => clamped.value >= 90)

const barColor = computed(() => {
  if (danger.value) return 'rgb(var(--danger-6))'
  if (warn.value) return 'rgb(var(--warning-6))'
  return 'var(--brand-primary)'
})
</script>

<style scoped>
.metric-icon-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
  min-width: 0;
}

.metric-icon-card-head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.metric-icon-badge {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  background: var(--brand-primary-soft);
  color: var(--brand-primary);
  font-size: 18px;
}

.metric-icon-card.is-warn .metric-icon-badge {
  background: rgba(var(--warning-6), 0.1);
  color: rgb(var(--warning-6));
}

.metric-icon-card.is-danger .metric-icon-badge {
  background: rgba(var(--danger-6), 0.1);
  color: rgb(var(--danger-6));
}

.metric-icon-meta {
  min-width: 0;
  flex: 1;
}

.metric-icon-label {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.3;
}

.metric-icon-value {
  margin-top: 2px;
  font-size: 18px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.3;
  word-break: break-all;
}

.metric-bar {
  height: 6px;
  background: var(--color-fill-2);
  overflow: hidden;
}

.metric-bar-fill {
  height: 100%;
  max-width: 100%;
  transition: width 0.25s ease;
}

.metric-icon-hint {
  font-size: 12px;
  line-height: 1.4;
}

.mono {
  font-variant-numeric: tabular-nums;
  font-family: var(--font-mono, ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace);
}
</style>
