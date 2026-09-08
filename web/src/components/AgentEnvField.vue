<template>
  <div class="agent-env-field" :class="[`layout-${layout}`, { 'is-disabled': disabled }]">
    <a-tooltip v-if="disabled" :content="disabledReason || '不可修改'">
      <span class="disabled-env-wrap">
        <button type="button" class="env-picker-card" disabled>
          <div class="env-picker-top">
            <span class="env-picker-kicker">环境标签</span>
          </div>
          <div class="env-picker-value-row">
            <a-tag v-if="modelValue" color="arcoblue" size="medium" class="env-tag">
              {{ modelValue }}
            </a-tag>
            <span v-else class="env-picker-placeholder">{{ placeholder }}</span>
          </div>
          <span class="env-picker-hint">{{ disabledReason || '不可修改' }}</span>
        </button>
      </span>
    </a-tooltip>
    <template v-else>
      <button
        type="button"
        class="env-picker-card"
        @click.stop="openModal"
      >
        <div class="env-picker-top">
          <span class="env-picker-kicker">环境标签</span>
          <icon-right class="env-picker-arrow" />
        </div>
        <div class="env-picker-value-row">
          <a-tag v-if="modelValue" color="arcoblue" size="medium" class="env-tag">
            {{ modelValue }}
          </a-tag>
          <span v-else class="env-picker-placeholder">{{ placeholder }}</span>
        </div>
        <span class="env-picker-hint">点击查看标签下 Agent 并选择</span>
      </button>

      <div class="env-actions">
        <a-button type="primary" long @click.stop="openModal">
          选择环境
        </a-button>
        <a-button
          :loading="loading"
          title="刷新 Agent 环境列表"
          @click.stop="handleRefresh"
        >
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
      </div>

      <AgentEnvPickerModal
        v-model:visible="modalVisible"
        :model-value="modelValue"
        @update:model-value="onPick"
        @confirm="onConfirm"
      />
    </template>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconRefresh, IconRight } from '@arco-design/web-vue/es/icon'
import AgentEnvPickerModal from '@/components/AgentEnvPickerModal.vue'
import { envHasOnlineAgent, fetchAgentList } from '@/utils/agentEnv'

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '未选择环境标签' },
  /** compact：侧栏窄布局（默认）；inline：宽表单横向排列 */
  layout: { type: String, default: 'compact' },
  disabled: { type: Boolean, default: false },
  disabledReason: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue'])

const modalVisible = ref(false)
const loading = ref(false)

const openModal = () => {
  if (props.disabled) return
  modalVisible.value = true
}

const onPick = (value) => {
  emit('update:modelValue', value || '')
}

const onConfirm = () => {
  Message.success('已选择 Agent 环境')
}

const handleRefresh = async () => {
  try {
    loading.value = true
    const items = await fetchAgentList()
    const current = String(props.modelValue || '').trim()
    if (current && !envHasOnlineAgent(items, current)) {
      emit('update:modelValue', '')
      Message.warning('当前环境标签下无在线 Agent，已清空选择')
    } else {
      Message.success('已刷新 Agent 环境')
    }
  } catch (error) {
    Message.error(error?.message || '刷新 Agent 失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.agent-env-field {
  width: 100%;
  min-width: 0;
}

.env-picker-card {
  display: block;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s;
}

.disabled-env-wrap {
  display: block;
  width: 100%;
}

.agent-env-field.is-disabled .env-picker-card {
  cursor: not-allowed;
  opacity: 0.85;
}

.env-picker-card:disabled {
  cursor: not-allowed;
}

.env-picker-card:hover,
.env-picker-card:focus-visible {
  border-color: rgb(var(--primary-6));
  background: #fff;
  outline: none;
}

.env-picker-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.env-picker-kicker {
  font-size: 12px;
  color: var(--color-text-3);
}

.env-picker-arrow {
  flex-shrink: 0;
  color: var(--color-text-3);
  font-size: 14px;
}

.env-picker-value-row {
  min-height: 24px;
  margin-bottom: 4px;
}

.env-tag {
  max-width: 100%;
}

.env-picker-placeholder {
  font-size: 14px;
  color: var(--color-text-3);
}

.env-picker-hint {
  display: block;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.env-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.env-actions :deep(.arco-btn-primary) {
  flex: 1;
  min-width: 0;
}

.env-actions :deep(.arco-btn:not(.arco-btn-primary)) {
  flex-shrink: 0;
}

.layout-inline {
  display: flex;
  align-items: stretch;
  gap: 8px;
}

.layout-inline .env-picker-card {
  flex: 1;
  min-width: 0;
}

.layout-inline .env-actions {
  margin-top: 0;
  flex-direction: column;
  width: auto;
  flex-shrink: 0;
}

.layout-inline .env-actions :deep(.arco-btn-primary) {
  flex: 0 0 auto;
  width: 96px;
}

.layout-inline .env-picker-hint {
  display: none;
}
</style>
