<template>
  <div
    class="dt-status-panel"
    :class="{ 'is-clickable': clickable }"
    :role="clickable ? 'button' : undefined"
    :tabindex="clickable ? 0 : undefined"
    :aria-label="clickable ? ariaLabel || label : undefined"
    @click="onActivate"
    @keydown.enter.prevent="onActivate"
    @keydown.space.prevent="onActivate"
  >
    <span v-if="label" class="dt-status-label">{{ label }}</span>
    <div class="dt-status-body">
      <slot />
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  label: { type: String, default: '' },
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

.dt-status-panel.is-clickable {
  cursor: pointer;
}

.dt-status-panel.is-clickable:hover {
  border-color: rgba(var(--primary-6), 0.35);
}

.dt-status-panel.is-clickable:focus-visible {
  outline: 2px solid rgba(var(--primary-6), 0.45);
  outline-offset: 1px;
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
