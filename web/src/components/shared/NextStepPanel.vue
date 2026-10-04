<template>
  <section v-if="title" class="next-step-panel page-panel">
    <a-alert :type="type || 'info'" show-icon>
      <template #title>{{ title }}</template>
      <div class="next-step-content">
        <p v-if="description" class="next-step-desc">{{ description }}</p>
        <p v-if="hint" class="next-step-hint muted">{{ hint }}</p>
        <slot />
        <ol
          v-if="steps?.length"
          class="next-step-steps"
          :aria-label="stepsAriaLabel"
        >
          <li
            v-for="(step, idx) in steps"
            :key="`${idx}-${step}`"
            class="next-step-step"
            :class="{
              'is-current': idx === currentStep,
              'is-done': idx < currentStep,
            }"
          >
            <span class="next-step-step-idx">{{ idx + 1 }}</span>
            <span class="next-step-step-label">{{ step }}</span>
          </li>
        </ol>
        <div
          v-if="$slots.actions || primaryLabel"
          class="next-step-actions"
        >
          <slot name="actions">
            <a-button
              v-if="primaryLabel"
              type="primary"
              size="small"
              :loading="loading"
              :disabled="primaryDisabled"
              @click="$emit('primary')"
            >
              {{ primaryLabel }}
            </a-button>
            <a-button
              v-if="secondaryLabel"
              type="outline"
              size="small"
              @click="$emit('secondary')"
            >
              {{ secondaryLabel }}
            </a-button>
            <a-button
              v-if="tertiaryLabel"
              type="outline"
              size="small"
              status="danger"
              :loading="loading"
              @click="$emit('tertiary')"
            >
              {{ tertiaryLabel }}
            </a-button>
            <a-button
              v-if="quaternaryLabel"
              type="text"
              size="small"
              :loading="loading"
              @click="$emit('quaternary')"
            >
              {{ quaternaryLabel }}
            </a-button>
            <span v-if="primaryBlockReason" class="next-step-block">
              {{ primaryBlockReason }}
            </span>
          </slot>
        </div>
      </div>
    </a-alert>
  </section>
</template>

<script setup>
defineProps({
  type: { type: String, default: 'info' },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  hint: { type: String, default: '' },
  steps: { type: Array, default: () => [] },
  currentStep: { type: Number, default: 0 },
  stepsAriaLabel: { type: String, default: '下一步路径' },
  primaryLabel: { type: String, default: '' },
  secondaryLabel: { type: String, default: '' },
  tertiaryLabel: { type: String, default: '' },
  quaternaryLabel: { type: String, default: '' },
  primaryDisabled: { type: Boolean, default: false },
  primaryBlockReason: { type: String, default: '' },
  loading: { type: Boolean, default: false },
})

defineEmits(['primary', 'secondary', 'tertiary', 'quaternary'])
</script>

<style scoped>
.next-step-panel {
  padding: 16px 20px;
  margin: 0 0 16px;
}

.next-step-content {
  margin-top: 4px;
}

.next-step-desc {
  margin: 0 0 10px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.next-step-hint {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.4;
}

.next-step-panel :deep(.next-step-autosync) {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.4;
}

.next-step-steps {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  margin: 0 0 14px;
  padding: 0;
  list-style: none;
}

.next-step-step {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.next-step-step.is-done {
  color: var(--color-text-2);
}

.next-step-step.is-current {
  color: rgb(var(--primary-6));
  font-weight: 600;
}

.next-step-step-idx {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border: 1px solid currentColor;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  opacity: 0.85;
}

.next-step-step.is-done .next-step-step-idx {
  background: var(--color-fill-2);
  border-color: transparent;
}

.next-step-step.is-current .next-step-step-idx {
  background: rgb(var(--primary-6));
  border-color: transparent;
  color: #fff;
}

.next-step-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.next-step-block {
  font-size: 12px;
  color: rgb(var(--warning-6));
}

.muted {
  color: var(--color-text-3);
}
</style>
