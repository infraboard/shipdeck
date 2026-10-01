<template>
  <a-alert v-if="hold" :type="alertType" show-icon class="approval-hold">
    <div class="approval-hold-body">
      <div class="approval-hold-title">{{ hold.title }}</div>
      <p class="approval-hold-msg">{{ hold.message }}</p>
      <div class="approval-hold-actions">
        <a-button
          v-if="hold.phase === 'approved'"
          type="primary"
          :loading="executing"
          :disabled="abandoning"
          @click="$emit('execute')"
        >
          执行
        </a-button>
        <a-button
          v-if="hold.phase === 'approved'"
          :loading="abandoning"
          :disabled="executing"
          @click="$emit('abandon')"
        >
          放弃
        </a-button>
        <a-button v-else-if="hold.phase === 'pending'" type="primary" @click="$emit('open')">
          去执行审批
        </a-button>
        <a-button
          v-if="hold.phase === 'pending'"
          :loading="refreshing"
          @click="$emit('refresh')"
        >
          刷新结果
        </a-button>
        <a-button
          v-if="hold.phase === 'rejected' || hold.phase === 'expired' || hold.phase === 'abandoned'"
          type="primary"
          @click="$emit('dismiss')"
        >
          知道了
        </a-button>
      </div>
    </div>
  </a-alert>
</template>

<script setup>
import { computed } from 'vue'
import { holdAlertType } from '@/utils/executionApprovalHold'

const props = defineProps({
  hold: { type: Object, default: null },
  executing: { type: Boolean, default: false },
  abandoning: { type: Boolean, default: false },
  refreshing: { type: Boolean, default: false },
})

defineEmits(['execute', 'abandon', 'open', 'refresh', 'dismiss'])

const alertType = computed(() => holdAlertType(props.hold?.phase))
</script>

<style scoped>
.approval-hold {
  margin-bottom: 16px;
}
.approval-hold-title {
  font-weight: 500;
  color: var(--color-text-1);
}
.approval-hold-msg {
  margin: 4px 0 0;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}
.approval-hold-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}
</style>
