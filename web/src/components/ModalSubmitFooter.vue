<template>
  <div class="modal-submit-footer">
    <div v-if="blockReason" class="modal-submit-hint">
      <icon-exclamation-circle-fill class="modal-submit-hint-icon" />
      <span>{{ blockReason }}</span>
    </div>
    <div class="modal-submit-actions">
      <a-button @click="emit('cancel')">{{ cancelText }}</a-button>
      <a-tooltip v-if="blockReason" :content="blockReason" position="top">
        <span class="disabled-btn-wrap">
          <a-button type="primary" :disabled="true" :loading="loading">
            {{ okText }}
          </a-button>
        </span>
      </a-tooltip>
      <a-button
        v-else
        type="primary"
        :disabled="disabled"
        :loading="loading"
        @click="emit('ok')"
      >
        {{ okText }}
      </a-button>
    </div>
  </div>
</template>

<script setup>
import { IconExclamationCircleFill } from '@arco-design/web-vue/es/icon'

defineProps({
  okText: { type: String, default: '确定' },
  cancelText: { type: String, default: '取消' },
  disabled: { type: Boolean, default: false },
  blockReason: { type: String, default: '' },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits(['ok', 'cancel'])
</script>

<style scoped>
.modal-submit-footer {
  display: flex;
  align-items: center;
  gap: 16px;
  width: 100%;
}

.modal-submit-hint {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  flex: 1;
  min-width: 0;
  font-size: 13px;
  line-height: 1.5;
  color: rgb(var(--orange-6));
}

.modal-submit-hint-icon {
  flex-shrink: 0;
  margin-top: 2px;
  font-size: 14px;
}

.modal-submit-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  margin-left: auto;
}

.disabled-btn-wrap {
  display: inline-flex;
}
</style>
