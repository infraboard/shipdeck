<template>
  <div class="du-workload-skeleton" aria-hidden="true">
    <a-skeleton :animation="true">
      <a-space direction="vertical" :size="14" fill>
        <a-skeleton-line :rows="1" :line-height="22" :widths="['32%']" />
        <a-skeleton-line :rows="1" :line-height="16" :widths="['55%']" />
        <a-skeleton-line :rows="1" :line-height="36" :widths="['100%']" />
        <div class="du-workload-skeleton-grid">
          <a-skeleton-shape v-for="i in 4" :key="i" shape="square" class="du-workload-skeleton-cell" />
        </div>
        <div class="du-workload-skeleton-aside">
          <a-skeleton-shape shape="circle" class="du-workload-skeleton-ring" />
        </div>
      </a-space>
    </a-skeleton>
  </div>
</template>

<script setup>
</script>

<style scoped>
.du-workload-skeleton {
  min-height: 200px;
  padding: 4px 0;
}

.du-workload-skeleton-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.du-workload-skeleton-cell {
  width: 100% !important;
  height: 64px !important;
}

.du-workload-skeleton-aside {
  display: flex;
  justify-content: flex-end;
}

.du-workload-skeleton-ring {
  width: 72px !important;
  height: 72px !important;
}

@media (max-width: 768px) {
  .du-workload-skeleton-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
