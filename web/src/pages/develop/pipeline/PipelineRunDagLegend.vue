<template>
  <div class="pipeline-run-dag-legend">
    <span class="legend-hint">同层并排=并行 · 上下=串行</span>
    <span v-for="item in items" :key="item.key" class="legend-item">
      <i class="legend-dot" :class="`is-${item.key}`" aria-hidden="true" />
      {{ item.label }}
    </span>
  </div>
</template>

<script setup>
const items = [
  { key: 'pending', label: '等待' },
  { key: 'queued', label: '排队' },
  { key: 'scheduling', label: '调度' },
  { key: 'running', label: '运行中' },
  { key: 'waiting', label: '等待中' },
  { key: 'audit', label: '待审核' },
  { key: 'success', label: '成功' },
  { key: 'failed', label: '失败' },
  { key: 'skipped', label: '跳过' },
]
</script>

<style scoped>
.pipeline-run-dag-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 8px 14px;
  flex-shrink: 0;
  padding: 6px 12px;
  background: #fff;
  border-top: 1px solid var(--color-border-2);
  font-size: 11px;
  line-height: 18px;
  color: var(--color-text-2);
  pointer-events: none;
}

.legend-hint {
  color: var(--color-text-3);
  margin-right: 4px;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.legend-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}

.legend-dot.is-pending {
  background: var(--color-fill-3);
}

.legend-dot.is-queued {
  background: var(--color-fill-4);
}

.legend-dot.is-scheduling {
  background: rgb(var(--arcoblue-5));
}

.legend-dot.is-running {
  background: rgb(var(--primary-6));
}

.legend-dot.is-waiting {
  background: #722ed1;
}

.legend-dot.is-audit {
  background: rgb(var(--orange-6));
}

.legend-dot.is-success {
  background: rgb(var(--green-6));
}

.legend-dot.is-failed {
  background: rgb(var(--danger-6));
}

.legend-dot.is-skipped {
  background: rgb(var(--orange-6));
}
</style>
