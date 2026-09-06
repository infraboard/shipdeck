<template>
  <section class="dwc-edit-shell">
    <slot />
  </section>
</template>

<script setup>
</script>

<style scoped>
.dwc-edit-shell {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.dwc-edit-shell :deep(.dwc-edit-toolbar) {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-2);
}

.dwc-edit-shell :deep(.dwc-edit-form-card) {
  padding: 20px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
}

.dwc-edit-shell :deep(.dwc-edit-form-head) {
  margin-bottom: 16px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.dwc-edit-shell :deep(.dwc-save-bar) {
  margin: 24px -20px -24px;
  padding: 12px 20px;
}

.dwc-edit-shell :deep(.k8s-visual-form .form-section-head:first-child),
.dwc-edit-shell :deep(.aws-visual-form .form-section-head:first-child),
.dwc-edit-shell :deep(.vm-visual-form .form-section-head:first-child) {
  margin-top: 0;
}
</style>
