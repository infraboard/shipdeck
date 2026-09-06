<template>
  <div
    v-if="visible"
    class="dwc-validate-result"
    :class="{ 'is-success-only': showSuccessOnly }"
  >
    <a-alert
      v-if="showSuccess"
      type="success"
      class="dwc-validate-item dwc-validate-success"
      title="校验通过"
    >
      配置已通过语法与 dry-run 检查，可以保存。
      <span v-if="validatedAt" class="dwc-validate-time">（{{ validatedAt }}）</span>
    </a-alert>
    <template v-else>
      <a-alert
        v-for="(err, idx) in errors"
        :key="`e-${idx}`"
        type="error"
        class="dwc-validate-item"
        :title="err.doc_kind ? `${err.doc_kind} 校验失败` : '校验失败'"
      >
        {{ err.message }}
      </a-alert>
      <a-alert
        v-for="(w, idx) in warnings"
        :key="`w-${idx}`"
        type="warning"
        class="dwc-validate-item"
      >
        {{ w }}
      </a-alert>
      <p v-if="dryRunLevel" class="dwc-validate-meta is-muted">
        校验级别：{{ dryRunLevelLabel }}
        <span v-if="clusterReachable"> · 已连接目标集群</span>
      </p>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  errors: { type: Array, default: () => [] },
  warnings: { type: Array, default: () => [] },
  dryRunLevel: { type: String, default: '' },
  clusterReachable: { type: Boolean, default: false },
  validationToken: { type: String, default: '' },
  validatedAt: { type: String, default: '' },
})

const showSuccess = computed(
  () =>
    props.validationToken &&
    !props.errors?.length &&
    !props.warnings?.length,
)

const visible = computed(
  () => showSuccess.value || props.errors?.length || props.warnings?.length,
)

const showSuccessOnly = computed(() => showSuccess.value)

const dryRunLevelLabel = computed(() => {
  const map = { server: '集群 dry-run', static: '静态校验', none: '未校验' }
  return map[props.dryRunLevel] || props.dryRunLevel || '-'
})
</script>

<style scoped>
.dwc-validate-result {
  margin-top: 16px;
  margin-bottom: 0;
  padding: 12px 16px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.dwc-validate-result.is-success-only {
  border-color: rgba(var(--green-6), 0.35);
  background: rgba(var(--green-1), 0.35);
}

.dwc-validate-item {
  margin-bottom: 8px;
}

.dwc-validate-item:last-child {
  margin-bottom: 0;
}

.dwc-validate-success {
  margin-bottom: 0;
}

.dwc-validate-time {
  font-size: 12px;
  color: var(--color-text-3);
}

.dwc-validate-meta {
  margin: 8px 0 0;
  font-size: 12px;
}
</style>
