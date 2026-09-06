<template>
  <a-modal
    :visible="visible"
    :title="modalTitle"
    :footer="false"
    unmount-on-close
    width="780px"
    @cancel="emit('update:visible', false)"
  >
    <a-spin :loading="loading" style="width: 100%">
      <p v-if="summary" class="diff-summary">{{ summary }}</p>
      <div v-if="hunks.length" class="event-diff-list">
        <div v-for="(hunk, idx) in hunks" :key="idx" class="event-diff-card">
          <div class="event-diff-field">{{ hunk.field }}</div>
          <div class="event-diff-body">
            <div
              v-for="(line, lineIdx) in hunk.lines"
              :key="lineIdx"
              class="event-diff-line"
              :class="`is-${line.type}`"
            >
              <span class="event-diff-tag">{{ line.label }}</span>
              <pre class="event-diff-text">{{ line.text }}</pre>
            </div>
          </div>
        </div>
      </div>
      <a-empty v-else-if="!loading" :description="summary || '无差异'" />
    </a-spin>
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import { blockRevisionDiffToHunks } from '@/utils/configBlockRevisionDiff'
import { formatConfigBlockRevisionRange } from '@/utils/deployConfig'

const props = defineProps({
  visible: { type: Boolean, default: false },
  blockId: { type: String, default: '' },
  fromRevision: { type: Number, default: 0 },
  toRevision: { type: Number, default: 0 },
})

const emit = defineEmits(['update:visible'])

const loading = ref(false)
const hunks = ref([])
const summary = ref('')

const modalTitle = computed(() => {
  if (!props.fromRevision || !props.toRevision) return '版本对比'
  return `版本对比 ${formatConfigBlockRevisionRange(props.fromRevision, props.toRevision)}`
})

const loadDiff = async () => {
  if (!props.blockId || !props.fromRevision || !props.toRevision) return
  loading.value = true
  hunks.value = []
  summary.value = ''
  try {
    const diff = await API.mdeploy.DiffConfigBlockRevisions(props.blockId, {
      from: props.fromRevision,
      to: props.toRevision,
    })
    const result = blockRevisionDiffToHunks(diff)
    hunks.value = result.hunks
    summary.value = result.summary
  } catch (e) {
    Message.error(e?.message || '加载对比失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.visible, props.blockId, props.fromRevision, props.toRevision],
  ([vis]) => {
    if (vis) loadDiff()
  },
)
</script>

<style scoped>
.diff-summary {
  margin: 0 0 12px;
  color: var(--color-text-2);
  font-size: 13px;
}
.event-diff-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: min(60vh, 560px);
  overflow: auto;
}
.event-diff-card {
  border: 1px solid var(--color-border-2);
  background: #fff;
}
.event-diff-field {
  padding: 8px 12px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
  background: var(--color-fill-1);
  border-bottom: 1px solid var(--color-border-1);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
.event-diff-body {
  padding: 8px 0;
}
.event-diff-line {
  display: grid;
  grid-template-columns: 52px minmax(0, 1fr);
  gap: 8px;
  align-items: start;
  padding: 6px 12px;
  min-width: 0;
}
.event-diff-line.is-gap {
  display: block;
  padding: 4px 12px;
}
.event-diff-line.is-add {
  background: rgba(var(--success-6), 0.08);
}
.event-diff-line.is-del {
  background: rgba(var(--danger-6), 0.06);
}
.event-diff-line.is-ctx {
  background: var(--color-fill-1);
}
.event-diff-line.is-ctx .event-diff-text {
  color: var(--color-text-2);
}
.event-diff-line.is-gap {
  background: var(--color-fill-2);
}
.event-diff-line.is-gap .event-diff-text {
  color: var(--color-text-3);
  font-style: italic;
  text-align: center;
}
.event-diff-tag {
  flex-shrink: 0;
  width: 52px;
  color: var(--color-text-3);
}
.event-diff-text {
  margin: 0;
  flex: 1;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: var(--color-text-1);
}
</style>
