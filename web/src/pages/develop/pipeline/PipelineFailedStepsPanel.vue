<template>
  <a-alert type="error" show-icon class="failed-steps-panel">
    <template #title>
      <div class="panel-title-row">
        <span>失败步骤（{{ tasks.length }}）</span>
        <a-button
          v-if="!allExpanded"
          type="text"
          size="mini"
          :loading="loadingAny"
          @click="expandAll"
        >
          展开全部日志
        </a-button>
        <a-button v-else type="text" size="mini" @click="collapseAll">收起</a-button>
      </div>
    </template>

    <div class="failed-step-list">
      <article v-for="task in tasks" :key="task.id" class="failed-step-card">
        <header class="failed-step-head">
          <div class="failed-step-meta">
            <strong>{{ dagNodeName(task) }}</strong>
            <span class="muted">{{ task.ref_job_name }}</span>
            <span v-if="task.message" class="failed-msg">{{ task.message }}</span>
          </div>
          <a-space :size="4">
            <a-button type="text" size="mini" @click="$emit('ask', task)">
              问助手
            </a-button>
            <a-button type="text" size="mini" @click="$emit('focus', task, { logSearch: 'ERROR' })">
              查看完整日志
            </a-button>
            <a-button
              type="text"
              size="mini"
              :loading="loadingMap[task.id]"
              @click="toggleExpand(task)"
            >
              {{ expandedMap[task.id] ? '收起' : '日志摘要' }}
            </a-button>
          </a-space>
        </header>
        <pre v-if="expandedMap[task.id]" class="log-tail">{{ tailMap[task.id] || '暂无日志' }}</pre>
      </article>
    </div>
  </a-alert>
</template>

<script setup>
import { computed, reactive, watch } from 'vue'
import API from '@/api'
import { dagNodeName } from '@/utils/pipelineCheckpoint'

const props = defineProps({
  tasks: { type: Array, default: () => [] },
  tailLines: { type: Number, default: 12 },
})

defineEmits(['focus', 'ask'])

const expandedMap = reactive({})
const tailMap = reactive({})
const loadingMap = reactive({})

const allExpanded = computed(
  () =>
    props.tasks.length > 0 && props.tasks.every((task) => expandedMap[task.id]),
)

const loadingAny = computed(() => Object.values(loadingMap).some(Boolean))

const extractTail = (items = []) => {
  const text = (items || []).map((item) => item.content || '').join('')
  const lines = text.split('\n').filter((line, idx, arr) => line || idx < arr.length - 1)
  if (lines.length <= props.tailLines) return text.trim() || '暂无日志'
  return lines.slice(-props.tailLines).join('\n').trim()
}

const loadTail = async (task) => {
  if (!task?.id || loadingMap[task.id]) return
  if (tailMap[task.id]) return
  try {
    loadingMap[task.id] = true
    const resp = await API.flow.TaskLogList(task.id, {
      page_size: 200,
      page_number: 1,
    })
    tailMap[task.id] = extractTail(resp?.items || [])
  } catch {
    tailMap[task.id] = '日志加载失败'
  } finally {
    loadingMap[task.id] = false
  }
}

const toggleExpand = async (task) => {
  if (!task?.id) return
  if (expandedMap[task.id]) {
    expandedMap[task.id] = false
    return
  }
  expandedMap[task.id] = true
  await loadTail(task)
}

const expandAll = async () => {
  await Promise.all(
    (props.tasks || []).map(async (task) => {
      expandedMap[task.id] = true
      await loadTail(task)
    }),
  )
}

const collapseAll = () => {
  Object.keys(expandedMap).forEach((key) => {
    expandedMap[key] = false
  })
}

watch(
  () => (props.tasks || []).map((task) => task.id).join(','),
  () => {
    Object.keys(expandedMap).forEach((key) => delete expandedMap[key])
    Object.keys(tailMap).forEach((key) => delete tailMap[key])
    Object.keys(loadingMap).forEach((key) => delete loadingMap[key])
  },
)
</script>

<style scoped>
.failed-steps-panel {
  margin-bottom: 16px;
}

.panel-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
}

.failed-step-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 4px;
}

.failed-step-card {
  border: 1px solid rgb(var(--danger-3));
  background: rgb(var(--danger-1));
  padding: 10px 12px;
}

.failed-step-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.failed-step-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.muted {
  color: var(--color-text-3);
  font-size: 12px;
}

.failed-msg {
  color: rgb(var(--danger-6));
  font-size: 12px;
}

.log-tail {
  margin: 10px 0 0;
  padding: 10px 12px;
  background: #1d2129;
  color: #e5e6eb;
  font-size: 12px;
  line-height: 1.55;
  max-height: 220px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
</style>
