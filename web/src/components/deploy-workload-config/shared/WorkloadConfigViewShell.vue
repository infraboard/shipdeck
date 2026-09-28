<template>
  <section class="dwc-view-shell">
    <header class="dwc-view-header">
      <div class="dwc-view-header-main">
        <h3 class="dwc-view-title">{{ title }}</h3>
        <p v-if="subtitle" class="dwc-view-subtitle is-muted">{{ subtitle }}</p>
      </div>
      <a-button type="primary" @click="emit('edit')">
        <template #icon><icon-edit /></template>
        编辑部署配置
      </a-button>
    </header>

    <div v-if="$slots.metrics" class="dwc-view-metrics">
      <slot name="metrics" />
    </div>

    <div v-if="$slots.details || detailRows.length" class="dwc-view-details">
      <div class="dwc-view-details-title">投放与细节</div>
      <slot name="details">
        <div
          v-for="row in detailRows"
          :key="row.label"
          class="dwc-view-detail-row"
        >
          <span class="dwc-view-detail-label">{{ row.label }}</span>
          <span class="dwc-view-detail-value" :class="{ 'is-mono': row.mono }" :title="row.value">
            {{ row.value || '-' }}
          </span>
        </div>
      </slot>
    </div>

    <footer v-if="updatedAt" class="dwc-view-footer">
      <icon-clock-circle class="dwc-view-footer-icon" />
      <span class="is-muted">期望配置上次更新 {{ formatTime(updatedAt) }}</span>
    </footer>
  </section>
</template>

<script setup>
import { IconClockCircle, IconEdit } from '@arco-design/web-vue/es/icon'

defineProps({
  title: { type: String, default: '期望运行规格' },
  subtitle: { type: String, default: '声明服务如何运行；保存后不会自动进容器，请去发版（测试直发也可用快速部署）' },
  updatedAt: { type: String, default: '' },
  detailRows: { type: Array, default: () => [] },
})

const emit = defineEmits(['edit'])

const formatTime = (t) => {
  if (!t) return ''
  try {
    return new Date(t).toLocaleString()
  } catch {
    return String(t)
  }
}
</script>

<style scoped>
.dwc-view-shell {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 0;
  margin: 0;
}

.dwc-view-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.dwc-view-header-main {
  flex: 1;
  min-width: 0;
}

.dwc-view-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.dwc-view-subtitle {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
}

.dwc-view-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.dwc-view-details {
  padding: 14px 16px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
}

.dwc-view-details-title {
  margin-bottom: 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.dwc-view-detail-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  padding: 8px 0;
  border-bottom: 1px solid var(--color-border-2);
}

.dwc-view-detail-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.dwc-view-detail-row:first-of-type {
  padding-top: 0;
}

.dwc-view-detail-label {
  flex-shrink: 0;
  font-size: 13px;
  color: var(--color-text-3);
}

.dwc-view-detail-value {
  font-size: 13px;
  color: var(--color-text-1);
  text-align: right;
  word-break: break-all;
}

.dwc-view-detail-value.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.dwc-view-footer {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.dwc-view-footer-icon {
  font-size: 14px;
  color: var(--color-text-4);
}

@media (max-width: 960px) {
  .dwc-view-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .dwc-view-header {
    flex-direction: column;
    align-items: stretch;
  }

  .dwc-view-metrics {
    grid-template-columns: 1fr;
  }
}
</style>
