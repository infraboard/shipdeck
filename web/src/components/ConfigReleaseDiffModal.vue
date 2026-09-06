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
              <span class="event-diff-text">{{ line.text }}</span>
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
import { diffEffectiveConfigs } from '@/utils/configReleaseDiff'

const props = defineProps({
  visible: { type: Boolean, default: false },
  deployUnitId: { type: String, default: '' },
  /** 两条发布记录，按任意顺序传入，内部按 release_no 排序 */
  releases: { type: Array, default: () => [] },
})

const emit = defineEmits(['update:visible'])

const loading = ref(false)
const hunks = ref([])
const summary = ref('')

const ordered = computed(() => {
  const list = [...(props.releases || [])].filter(Boolean)
  list.sort((a, b) => Number(a.release_no || 0) - Number(b.release_no || 0))
  return list
})

const modalTitle = computed(() => {
  if (ordered.value.length < 2) return '配置版本对比'
  return `配置对比 #${ordered.value[0].release_no} → #${ordered.value[1].release_no}`
})

const loadDiff = async () => {
  if (!props.deployUnitId || ordered.value.length < 2) return
  const [fromRel, toRel] = ordered.value
  loading.value = true
  hunks.value = []
  summary.value = ''
  try {
    const [fromEff, toEff] = await Promise.all([
      API.mdeploy.PreviewEffectiveConfig({
        deploy_unit_id: props.deployUnitId,
        release_no: fromRel.release_no,
        mask_secret: true,
      }),
      API.mdeploy.PreviewEffectiveConfig({
        deploy_unit_id: props.deployUnitId,
        release_no: toRel.release_no,
        mask_secret: true,
      }),
    ])
    const result = diffEffectiveConfigs(fromEff, toEff)
    hunks.value = result.hunks
    summary.value = result.summary
  } catch (e) {
    Message.error(e?.message || '加载对比失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => [
    props.visible,
    props.deployUnitId,
    ordered.value[0]?.release_no,
    ordered.value[1]?.release_no,
  ],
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
  overflow: hidden;
}
.event-diff-field {
  padding: 6px 12px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  background: var(--color-fill-1);
  border-bottom: 1px solid var(--color-border-2);
}
.event-diff-body {
  display: flex;
  flex-direction: column;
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
.event-diff-tag {
  margin-top: 1px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
  user-select: none;
}
.event-diff-text {
  min-width: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--color-text-1);
}
.event-diff-line.is-del {
  background: #ffece8;
}
.event-diff-line.is-del .event-diff-tag {
  color: var(--color-danger-6);
}
.event-diff-line.is-del .event-diff-text {
  color: var(--color-danger-6);
  text-decoration: line-through;
  text-decoration-color: color-mix(in srgb, var(--color-danger-6) 40%, transparent);
}
.event-diff-line.is-add {
  background: #e8ffea;
}
.event-diff-line.is-add .event-diff-tag {
  color: var(--color-success-6);
}
.event-diff-line.is-add .event-diff-text {
  color: var(--color-success-6);
}
.event-diff-line.is-ctx {
  background: var(--color-fill-1);
}
.event-diff-line.is-ctx .event-diff-text {
  color: var(--color-text-2);
}
.event-diff-line.is-gap {
  background: var(--color-fill-2);
  justify-content: center;
}
.event-diff-line.is-gap .event-diff-text {
  color: var(--color-text-3);
  font-style: italic;
  text-align: center;
}
</style>
