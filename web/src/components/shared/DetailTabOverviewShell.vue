<template>
  <section class="dt-tab-overview">
    <header class="dt-tab-header">
      <div class="dt-tab-header-main">
        <h3 class="dt-tab-title">{{ title }}</h3>
        <p v-if="subtitle" class="dt-tab-subtitle is-muted">{{ subtitle }}</p>
      </div>
      <div v-if="$slots.actions" class="dt-tab-actions">
        <slot name="actions" />
      </div>
    </header>

    <div v-if="$slots.metrics" class="dt-tab-metrics">
      <slot name="metrics" />
    </div>
  </section>
</template>

<script setup>
defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
})
</script>

<style scoped>
.dt-tab-overview {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 16px;
}

.dt-tab-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.dt-tab-header-main {
  flex: 1;
  min-width: 0;
}

.dt-tab-actions {
  display: flex;
  flex-shrink: 0;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.dt-tab-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.dt-tab-subtitle {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
}

.dt-tab-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  align-items: stretch;
}

@media (max-width: 960px) {
  .dt-tab-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .dt-tab-header {
    flex-direction: column;
    align-items: stretch;
  }

  .dt-tab-metrics {
    grid-template-columns: 1fr;
  }
}
</style>
