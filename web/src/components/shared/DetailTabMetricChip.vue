<template>
  <div
    class="dt-metric-chip"
    :class="{ 'is-highlight': highlight, 'is-clickable': clickable }"
    :role="clickable ? 'button' : undefined"
    :tabindex="clickable ? 0 : undefined"
    :aria-label="clickable ? ariaLabel || label : undefined"
    @click="onActivate"
    @keydown.enter.prevent="onActivate"
    @keydown.space.prevent="onActivate"
  >
    <div v-if="$slots.icon" class="dt-metric-icon" aria-hidden="true">
      <slot name="icon" />
    </div>
    <div class="dt-metric-body">
      <div class="dt-metric-value" :class="{ 'is-mono': mono }">{{ value }}</div>
      <div class="dt-metric-label">{{ label }}</div>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  label: { type: String, required: true },
  value: { type: [String, Number], default: '-' },
  mono: { type: Boolean, default: false },
  highlight: { type: Boolean, default: false },
  clickable: { type: Boolean, default: false },
  ariaLabel: { type: String, default: '' },
})

const emit = defineEmits(['click'])

const onActivate = (e) => {
  if (!props.clickable) return
  emit('click', e)
}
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

.dt-metric-chip.is-clickable {
  cursor: pointer;
}

.dt-metric-chip.is-clickable:hover {
  border-color: rgba(var(--primary-6), 0.35);
}

.dt-metric-chip.is-clickable:focus-visible {
  outline: 2px solid rgba(var(--primary-6), 0.45);
  outline-offset: 1px;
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
