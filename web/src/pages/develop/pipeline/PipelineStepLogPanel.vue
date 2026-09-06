<template>
  <div class="pipeline-step-log-panel" :class="{ embedded, 'is-fullscreen': fullscreenVisible }">
    <div class="log-toolbar">
      <a-input-search
        ref="searchInputRef"
        v-model="logSearchQuery"
        size="small"
        allow-clear
        placeholder="搜索日志 ⌘F"
        class="log-search-input"
        @search="onLogSearchEnter"
        @keydown="onLogSearchKeydown"
        @clear="resetLogSearch"
      />

      <div class="log-quick-filters">
        <button
          v-for="chip in quickFilters"
          :key="chip.key"
          type="button"
          class="quick-chip"
          :class="{ active: logSearchQuery === chip.query }"
          @click="applyQuickFilter(chip.query)"
        >
          {{ chip.label }}
        </button>
      </div>

      <template v-if="logSearchQuery.trim()">
        <span class="match-count">
          {{ logMatchTotal ? `${logMatchCurrent}/${logMatchTotal}` : '无匹配' }}
        </span>
        <a-button-group size="mini">
          <a-button :disabled="!logMatchTotal" @click="prevLogMatch">上一个</a-button>
          <a-button :disabled="!logMatchTotal" @click="nextLogMatch">下一个</a-button>
        </a-button-group>
        <a-checkbox v-model="logFilterOnly" class="filter-only-check">仅匹配</a-checkbox>
        <span class="toolbar-divider" />
      </template>

      <span class="toolbar-spacer" />

      <label class="follow-tail-wrap" :class="{ disabled: !!logSearchQuery.trim() }">
        <span>跟随</span>
        <a-switch v-model="followTail" size="small" :disabled="!!logSearchQuery.trim()" />
      </label>

      <span class="muted">{{ logs.length }} 条</span>
      <a-tag v-if="streaming" size="small" color="arcoblue">实时</a-tag>
      <template v-if="!embedded">
        <a-tag size="small">{{ task?.status || '-' }}</a-tag>
      </template>

      <a-space :size="4" class="log-toolbar-actions">
        <a-tooltip content="刷新">
          <a-button size="small" :loading="loading" @click="loadLogs">
            <template #icon><icon-refresh /></template>
          </a-button>
        </a-tooltip>
        <a-tooltip content="复制全部日志">
          <a-button size="small" :disabled="!logText" @click="copyLogs">
            <template #icon><icon-copy /></template>
          </a-button>
        </a-tooltip>
        <a-tooltip content="下载日志">
          <a-button size="small" :disabled="!logText" @click="downloadLogs">
            <template #icon><icon-download /></template>
          </a-button>
        </a-tooltip>
        <a-tooltip content="滚到最新">
          <a-button size="small" @click="scrollLogBottom">
            <template #icon><icon-to-bottom /></template>
          </a-button>
        </a-tooltip>
        <a-tooltip content="全屏查看">
          <a-button size="small" @click="fullscreenVisible = true">
            <template #icon><icon-fullscreen /></template>
          </a-button>
        </a-tooltip>
        <a-tooltip v-if="!embedded && task?.id" content="完整任务页">
          <a-button type="text" size="small" @click="goTaskDetail">任务页</a-button>
        </a-tooltip>
      </a-space>
    </div>

    <a-spin :loading="loading && !logs.length" class="log-spin">
      <TerminalLog
        ref="terminalRef"
        :content="displayLogText"
        :active="active && !fullscreenVisible"
        :highlight-mode="!!logSearchQuery.trim()"
        :follow-tail="followTail && !logSearchQuery.trim()"
      />
    </a-spin>

    <a-modal
      v-model:visible="fullscreenVisible"
      :footer="false"
      fullscreen
      unmount-on-close
      class="log-fullscreen-modal"
    >
      <template #title>
        运行日志 · {{ task?.ref_job_name || task?.name || '步骤' }}
        <a-tag v-if="streaming" size="small" color="arcoblue" style="margin-left: 8px">实时</a-tag>
      </template>
      <TerminalLog
        :content="displayLogText"
        :active="active && fullscreenVisible"
        :highlight-mode="!!logSearchQuery.trim()"
        :follow-tail="followTail && !logSearchQuery.trim()"
        class="terminal-fullscreen-modal-body"
      />
    </a-modal>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconCopy,
  IconDownload,
  IconFullscreen,
  IconRefresh,
  IconToBottom,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import TerminalLog from '@/components/TerminalLog.vue'
import { isRunningStatus, useTaskLogStream } from '@/composables/useTaskLogStream'
import {
  filterLogByQuery,
  findLogMatchLines,
  highlightLogContent,
  normalizeMatchIndex,
} from '@/utils/logSearch'

const props = defineProps({
  task: { type: Object, default: null },
  active: { type: Boolean, default: true },
  embedded: { type: Boolean, default: false },
  initialSearch: { type: String, default: '' },
})

const emit = defineEmits(['stream-done'])

const router = useRouter()
const loading = ref(false)
const logs = ref([])
const logSearchQuery = ref('')
const logMatchIndex = ref(0)
const logFilterOnly = ref(false)
const followTail = ref(true)
const fullscreenVisible = ref(false)
const terminalRef = ref(null)
const searchInputRef = ref(null)

const quickFilters = [
  { key: 'error', label: 'ERROR', query: 'ERROR' },
  { key: 'fail', label: 'FAIL', query: 'FAIL' },
  { key: 'warn', label: 'WARN', query: 'WARN' },
  { key: 'success', label: 'SUCCESS', query: 'SUCCESS' },
  { key: 'progress', label: 'PROGRESS', query: 'PROGRESS' },
]

const taskId = computed(() => String(props.task?.id || ''))

const streamEnabled = computed(() => {
  if (!props.active || !taskId.value) return false
  if (isRunningStatus(props.task?.status)) return true
  const s = props.task?.status
  return s === '成功' || s === '失败' || s === '取消' || s === '忽略执行'
})

const { streaming } = useTaskLogStream(taskId, {
  enabled: streamEnabled,
  onSnapshot: (payload) => {
    logs.value = payload?.items || []
    loading.value = false
  },
  onAppend: (item) => {
    if (!item) return
    logs.value = [...logs.value, item]
  },
  onDone: () => {
    loading.value = false
    emit('stream-done')
  },
})

const logText = computed(() => logs.value.map((item) => item.content || '').join(''))

const filteredResult = computed(() => {
  if (!logFilterOnly.value || !logSearchQuery.value.trim()) {
    return { text: logText.value, matchLineMap: [] }
  }
  const result = filterLogByQuery(logText.value, logSearchQuery.value)
  if (!result.text) {
    return { text: '\x1b[90m无匹配日志\x1b[0m', matchLineMap: [] }
  }
  return result
})

const displayLogText = computed(() => {
  const base = filteredResult.value.text
  if (!logSearchQuery.value.trim()) return base
  return highlightLogContent(base, logSearchQuery.value, logMatchIndex.value)
})

const logMatchLines = computed(() => findLogMatchLines(logText.value, logSearchQuery.value))

const logMatchTotal = computed(() => logMatchLines.value.length)

const logMatchCurrent = computed(() => {
  if (!logMatchTotal.value) return 0
  return normalizeMatchIndex(logMatchIndex.value, logMatchTotal.value) + 1
})

const applyInitialSearch = (query = '') => {
  const q = String(query || '').trim()
  if (!q) return
  logSearchQuery.value = q
  logMatchIndex.value = 0
  followTail.value = false
}

const applyQuickFilter = (query) => {
  if (logSearchQuery.value === query) {
    resetLogSearch()
    return
  }
  logSearchQuery.value = query
  logMatchIndex.value = 0
  followTail.value = false
}

const scrollToCurrentMatch = async () => {
  if (!logSearchQuery.value.trim() || !logMatchTotal.value) return
  await nextTick()

  let lineNo
  if (logFilterOnly.value) {
    const map = filteredResult.value.matchLineMap
    lineNo = map[normalizeMatchIndex(logMatchIndex.value, map.length)]
  } else {
    lineNo = logMatchLines.value[normalizeMatchIndex(logMatchIndex.value, logMatchTotal.value)]
  }

  if (lineNo != null) {
    terminalRef.value?.scrollToMatchLine?.(lineNo)
  }
}

const nextLogMatch = () => {
  if (!logMatchTotal.value) return
  logMatchIndex.value = normalizeMatchIndex(logMatchIndex.value + 1, logMatchTotal.value)
  scrollToCurrentMatch()
}

const prevLogMatch = () => {
  if (!logMatchTotal.value) return
  logMatchIndex.value = normalizeMatchIndex(logMatchIndex.value - 1, logMatchTotal.value)
  scrollToCurrentMatch()
}

const onLogSearchEnter = () => {
  if (!logSearchQuery.value.trim()) return
  nextLogMatch()
}

const onLogSearchKeydown = (ev) => {
  if (ev.key === 'Enter' && ev.shiftKey) {
    ev.preventDefault()
    prevLogMatch()
  }
}

const resetLogSearch = () => {
  logSearchQuery.value = ''
  logMatchIndex.value = 0
  followTail.value = true
}

const scrollLogBottom = () => {
  followTail.value = true
  terminalRef.value?.scrollToBottom?.()
}

const focusSearchInput = () => {
  const el = searchInputRef.value?.$el?.querySelector('input')
  el?.focus()
  el?.select()
}

const onGlobalKeydown = (ev) => {
  if (!props.active) return
  if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 'f') {
    ev.preventDefault()
    focusSearchInput()
  }
}

const loadLogs = async () => {
  if (!taskId.value) return
  try {
    loading.value = true
    const resp = await API.flow.TaskLogList(taskId.value, {
      page_size: 500,
      page_number: 1,
    })
    logs.value = resp?.items || []
  } finally {
    loading.value = false
  }
}

const goTaskDetail = () => {
  if (!props.task?.id) return
  router.push({ name: 'TaskDetail', params: { id: props.task.id }, query: { tab: 'logs' } })
}

const copyLogs = async () => {
  if (!logText.value) return
  try {
    await navigator.clipboard.writeText(logText.value)
    Message.success('已复制日志')
  } catch {
    Message.error('复制失败')
  }
}

const downloadLogs = () => {
  if (!logText.value || !taskId.value) return
  const blob = new Blob([logText.value], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `task-${taskId.value.slice(0, 8)}-logs.txt`
  anchor.click()
  URL.revokeObjectURL(url)
}

watch(logSearchQuery, (q) => {
  logMatchIndex.value = 0
  if (String(q || '').trim()) {
    followTail.value = false
  }
})

watch(logMatchIndex, () => {
  scrollToCurrentMatch()
})

watch(
  () => props.initialSearch,
  (q) => applyInitialSearch(q),
  { immediate: true },
)

watch(
  () => [taskId.value, props.active],
  async ([id, visible]) => {
    if (!id || !visible) {
      logs.value = []
      return
    }
    if (!props.initialSearch) {
      resetLogSearch()
    }
    followTail.value = !props.initialSearch
    if (!streamEnabled.value) {
      await loadLogs()
    }
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKeydown)
})

defineExpose({ focusSearch: focusSearchInput })
</script>

<style scoped>
.pipeline-step-log-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 280px;
  width: 100%;
}

.log-toolbar {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  min-height: 32px;
  overflow-x: auto;
}

.log-search-input {
  width: 200px;
  flex: 0 0 200px;
}

.log-quick-filters {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.quick-chip {
  margin: 0;
  padding: 0 8px;
  height: 24px;
  line-height: 22px;
  font-size: 11px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--color-text-2);
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-2);
  cursor: pointer;
}

.quick-chip:hover {
  color: rgb(var(--primary-6));
  border-color: rgb(var(--primary-3));
}

.quick-chip.active {
  color: #fff;
  background: rgb(var(--primary-6));
  border-color: rgb(var(--primary-6));
}

.match-count {
  font-size: 12px;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  flex-shrink: 0;
}

.filter-only-check {
  font-size: 12px;
  color: var(--color-text-2);
  white-space: nowrap;
  flex-shrink: 0;
}

.toolbar-divider {
  width: 1px;
  height: 16px;
  background: var(--color-border-2);
  flex-shrink: 0;
}

.toolbar-spacer {
  flex: 1;
  min-width: 8px;
}

.follow-tail-wrap {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--color-text-2);
  white-space: nowrap;
  flex-shrink: 0;
  cursor: pointer;
  margin: 0;
}

.follow-tail-wrap.disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.muted {
  color: var(--color-text-3);
  font-size: 12px;
  white-space: nowrap;
  flex-shrink: 0;
}

.log-toolbar-actions {
  flex-shrink: 0;
}

.log-spin {
  display: block;
  flex: 1;
  min-height: 280px;
  width: 100%;
}

.log-spin :deep(.terminal-log) {
  width: 100%;
  min-height: 280px;
  height: calc(100vh - 420px);
  max-height: 560px;
}

.pipeline-step-log-panel.embedded {
  min-height: 0;
}

.pipeline-step-log-panel.embedded .log-spin {
  min-height: 0;
}

.pipeline-step-log-panel.embedded .log-spin :deep(.terminal-log) {
  min-height: 280px;
  height: clamp(320px, 42vh, 560px);
  max-height: none;
  border-radius: 0;
}

.pipeline-step-log-panel.is-fullscreen .log-spin :deep(.terminal-log) {
  visibility: hidden;
  height: 0;
  min-height: 0;
  padding: 0;
}
</style>

<style>
.log-fullscreen-modal .terminal-fullscreen-modal-body.terminal-log {
  height: calc(100vh - 120px) !important;
  max-height: none !important;
  min-height: 400px !important;
}
</style>
