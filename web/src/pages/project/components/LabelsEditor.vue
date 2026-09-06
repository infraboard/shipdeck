<template>
  <div class="labels-editor">
    <div v-if="rows.length" class="labels-rows">
      <div v-for="(row, index) in rows" :key="row._id" class="label-row">
        <a-input
          v-model="row.key"
          class="label-key"
          :placeholder="keyPlaceholder"
          allow-clear
          @input="emitChange"
          @clear="emitChange"
        />
        <span class="label-eq">=</span>
        <a-input
          v-model="row.value"
          class="label-value"
          :placeholder="valuePlaceholder"
          allow-clear
          @input="emitChange"
          @clear="emitChange"
        />
        <a-button
          type="text"
          status="danger"
          class="label-remove"
          @click="removeRow(index)"
        >
          <template #icon><icon-delete /></template>
        </a-button>
      </div>
    </div>

    <div v-else class="labels-empty">{{ emptyText }}</div>

    <a-button type="outline" long @click="addRow">
      <template #icon><icon-plus /></template>
      {{ addButtonText }}
    </a-button>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { IconPlus, IconDelete } from '@arco-design/web-vue/es/icon'

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  keyPlaceholder: {
    type: String,
    default: 'Key，如 team',
  },
  valuePlaceholder: {
    type: String,
    default: 'Value，如 platform',
  },
  emptyText: {
    type: String,
    default: '暂无标签，点击下方按钮添加',
  },
  addButtonText: {
    type: String,
    default: '添加标签',
  },
  keyLabel: {
    type: String,
    default: '标签',
  },
})

const emit = defineEmits(['update:modelValue'])

let seq = 0
const nextId = () => {
  seq += 1
  return `label-${seq}`
}

const rows = ref([])
let syncingFromProps = false

const mapToRows = (labels) => {
  const entries = Object.entries(labels || {})
  if (!entries.length) {
    rows.value = []
    return
  }
  rows.value = entries.map(([key, value]) => ({
    _id: nextId(),
    key,
    value: value ?? '',
  }))
}

const rowsToMap = () => {
  const labels = {}
  rows.value.forEach((row) => {
    const key = String(row.key || '').trim()
    if (!key) return
    labels[key] = String(row.value ?? '').trim()
  })
  return labels
}

const emitChange = () => {
  if (syncingFromProps) return
  emit('update:modelValue', rowsToMap())
}

const addRow = () => {
  rows.value.push({ _id: nextId(), key: '', value: '' })
}

const removeRow = (index) => {
  rows.value.splice(index, 1)
  emitChange()
}

const validate = () => {
  for (const row of rows.value) {
    const key = String(row.key || '').trim()
    const value = String(row.value ?? '').trim()
    if (!key && value) {
      return `${props.keyLabel} Key 不能为空`
    }
    if (key && !/^[a-zA-Z_][\w.-]*$/.test(key)) {
      return `${props.keyLabel} Key「${key}」格式不正确`
    }
  }
  return ''
}

watch(
  () => props.modelValue,
  (val) => {
    const current = JSON.stringify(rowsToMap())
    const next = JSON.stringify(val || {})
    if (current === next) return
    syncingFromProps = true
    mapToRows(val)
    syncingFromProps = false
  },
  { immediate: true, deep: true },
)

defineExpose({ validate, rowsToMap })
</script>

<style scoped>
.labels-editor {
  width: 100%;
}

.labels-rows {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 12px;
}

.label-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.label-key {
  width: 200px;
  flex-shrink: 0;
}

.label-eq {
  flex-shrink: 0;
  color: var(--color-text-3);
  font-weight: 500;
}

.label-value {
  flex: 1;
  min-width: 0;
}

.label-remove {
  flex-shrink: 0;
}

.labels-empty {
  margin-bottom: 12px;
  padding: 12px 14px;
  font-size: 13px;
  color: var(--color-text-3);
  border: 1px dashed var(--color-border-2);
  background: var(--color-fill-1);
}

@media (max-width: 768px) {
  .label-row {
    flex-wrap: wrap;
  }

  .label-key {
    width: 100%;
  }

  .label-eq {
    display: none;
  }

  .label-value {
    width: calc(100% - 40px);
  }
}
</style>
