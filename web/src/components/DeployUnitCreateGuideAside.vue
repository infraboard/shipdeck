<template>
  <aside class="wizard-aside">
    <div class="preview-card page-panel">
      <div class="preview-head">
        <div class="preview-title">{{ title }}</div>
        <p v-if="description" class="preview-desc">{{ description }}</p>
      </div>

      <slot name="preview" />

      <ul v-if="steps?.length" class="preview-steps">
        <li v-for="(step, index) in steps" :key="index">
          <span class="step-no">{{ index + 1 }}</span>
          <span>{{ step }}</span>
        </li>
      </ul>

      <div v-if="scenarios?.length" class="preview-scenarios">
        <div class="preview-scenarios-title">适用场景</div>
        <div class="preview-scenarios-tags">
          <a-tag v-for="item in scenarios" :key="item" size="small" color="arcoblue">
            {{ item }}
          </a-tag>
        </div>
      </div>
    </div>
  </aside>
</template>

<script setup>
defineProps({
  title: { type: String, default: '创建指引' },
  description: { type: String, default: '' },
  steps: { type: Array, default: () => [] },
  scenarios: { type: Array, default: () => [] },
})
</script>

<style scoped>
.wizard-aside {
  position: sticky;
  top: 16px;
}

.preview-card {
  padding: 24px;
}

.preview-head {
  margin-bottom: 16px;
}

.preview-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.preview-desc {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.preview-steps {
  margin: 16px 0 0;
  padding: 0;
  list-style: none;
}

.preview-steps li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 8px 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
  border-top: 1px dashed var(--color-border-2);
}

.preview-steps li:first-child {
  border-top: none;
  padding-top: 0;
}

.step-no {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.08);
  border: 1px solid rgba(var(--primary-6), 0.2);
}

.preview-scenarios {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--color-border-2);
}

.preview-scenarios-title {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.preview-scenarios-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

@media (max-width: 1100px) {
  .wizard-aside {
    position: static;
  }
}
</style>
