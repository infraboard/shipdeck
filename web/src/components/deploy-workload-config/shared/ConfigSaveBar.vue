<template>
  <div class="dwc-save-bar">
    <div class="dwc-save-bar-meta is-muted">
      <template v-if="validatedAt">
        上次校验 {{ validatedAt }}
        <span v-if="validationToken"> · 可保存</span>
      </template>
      <template v-else>修改后请先校验配置</template>
    </div>
    <a-space>
      <a-button :loading="validating" @click="emit('validate')">校验配置</a-button>
      <PermAction
        code="mdeploy.deploy:write"
        :disabled="saveDisabled"
        :block-reason="saveDisabledReason"
      >
        <template #default="{ disabled }">
          <a-button type="primary" :loading="saving" :disabled="disabled" @click="emit('save')">
            保存
          </a-button>
        </template>
      </PermAction>
    </a-space>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import PermAction from '@/components/PermAction.vue'

const props = defineProps({
  validating: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  validationToken: { type: String, default: '' },
  validatedAt: { type: String, default: '' },
  dirty: { type: Boolean, default: false },
})

const emit = defineEmits(['validate', 'save'])

const saveDisabled = computed(() => !props.validationToken || props.dirty)

const saveDisabledReason = computed(() => {
  if (!props.validationToken) return '请先校验配置并通过后再保存'
  if (props.dirty) return '配置已变更，请重新校验'
  return ''
})
</script>

<style scoped>
.dwc-save-bar {
  position: sticky;
  bottom: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-top: 24px;
  padding: 12px 16px;
  background: var(--color-bg-1);
  border-top: 1px solid var(--color-border-2);
  box-shadow: 0 -4px 12px rgba(0, 0, 0, 0.04);
}

.dwc-save-bar-meta {
  font-size: 12px;
}
</style>
