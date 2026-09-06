<template>
  <div ref="containerRef" class="terminal-log" />
</template>

<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

const props = defineProps({
  content: { type: String, default: '' },
  active: { type: Boolean, default: true },
  /** 有搜索词时禁用增量写入，避免高亮错位 */
  highlightMode: { type: Boolean, default: false },
  /** 实时追加时自动滚到底 */
  followTail: { type: Boolean, default: false },
})

const containerRef = ref(null)

let term = null
let fitAddon = null
let resizeObserver = null
let writtenContent = ''

const fit = () => {
  if (!term || !fitAddon || !containerRef.value) return
  try {
    fitAddon.fit()
  } catch {
    /* ignore */
  }
}

const writeContent = (text, force = false) => {
  if (!term) return
  const next = text || ''
  if (!force && next === writtenContent) return

  const canAppend =
    !force &&
    !props.highlightMode &&
    writtenContent &&
    next.startsWith(writtenContent)

  if (canAppend) {
    const delta = next.slice(writtenContent.length)
    if (delta) {
      term.write(delta)
      if (props.followTail) term.scrollToBottom()
    }
    writtenContent = next
    return
  }

  term.reset()
  if (next) {
    term.write(next)
  } else {
    term.write('\x1b[90m暂无日志\x1b[0m')
  }
  writtenContent = next
  if (props.followTail) term.scrollToBottom()
}

const scrollToBottom = () => {
  term?.scrollToBottom()
}

/** 滚动到指定行（0-based，相对当前 buffer） */
const scrollToMatchLine = (lineNo) => {
  if (!term || lineNo == null || lineNo < 0) return
  try {
    const buffer = term.buffer.active
    const target = Math.min(lineNo, Math.max(0, buffer.length - 1))
    term.scrollToLine(target)
  } catch {
    /* xterm 版本差异 */
  }
}

defineExpose({ scrollToBottom, scrollToMatchLine, fit })

onMounted(() => {
  term = new Terminal({
    convertEol: true,
    disableStdin: true,
    cursorBlink: false,
    fontSize: 12,
    lineHeight: 1.35,
    fontFamily:
      'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace',
    theme: {
      background: '#0f172a',
      foreground: '#e2e8f0',
      cursor: '#0f172a',
      selectionBackground: '#334155',
    },
    scrollback: 10000,
  })
  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.open(containerRef.value)
  writeContent(props.content, true)

  nextTick(() => {
    if (props.active) fit()
  })

  resizeObserver = new ResizeObserver(() => {
    if (props.active) fit()
  })
  resizeObserver.observe(containerRef.value)
})

watch(
  () => props.content,
  (value) => writeContent(value),
)

watch(
  () => props.highlightMode,
  () => writeContent(props.content, true),
)

watch(
  () => props.active,
  async (visible) => {
    if (!visible) return
    await nextTick()
    fit()
    writeContent(props.content, true)
    if (props.followTail) scrollToBottom()
  },
)

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  term?.dispose()
  term = null
  fitAddon = null
})
</script>

<style scoped>
.terminal-log {
  width: 100%;
  height: 480px;
  max-height: 70vh;
  min-height: 280px;
  padding: 10px 12px;
  border-radius: 8px;
  overflow: hidden;
  background: #0f172a;
  box-sizing: border-box;
}

.terminal-log :deep(.xterm) {
  height: 100%;
}

.terminal-log :deep(.xterm-viewport) {
  overflow-y: auto !important;
}
</style>
