<template>
  <div
    class="yaml-code-editor"
    :class="{ 'is-fullscreen': fullscreen, 'is-invalid': !!errorText, 'is-disabled': disabled }"
  >
    <div class="editor-shell" :class="{ 'is-invalid': !!errorText }">
      <div v-if="showToolbar" class="editor-toolbar">
        <div class="toolbar-left">
          <span class="toolbar-format-badge">{{ docLabel || 'YAML' }}</span>
          <span v-if="lineCount > 0" class="toolbar-meta">{{ lineCount }} 行</span>
        </div>
        <div class="toolbar-right">
          <a-tooltip content="复制全部内容">
            <a-button
              size="small"
              type="text"
              class="toolbar-btn"
              :disabled="disabled"
              @click="copyContent"
            >
              <template #icon><icon-copy /></template>
            </a-button>
          </a-tooltip>
          <span class="toolbar-divider" />
          <a-tooltip :content="fullscreen ? '退出全屏' : '全屏编辑'">
            <a-button
              size="small"
              type="text"
              class="toolbar-btn"
              :disabled="disabled"
              @click="toggleFullscreen"
            >
              <template #icon>
                <icon-fullscreen-exit v-if="fullscreen" />
                <icon-fullscreen v-else />
              </template>
            </a-button>
          </a-tooltip>
        </div>
      </div>

      <div class="editor-body">
        <div ref="hostRef" class="yaml-code-editor-host" :style="hostStyle" />
      </div>

      <div v-if="errorText" class="editor-error-bar">
        <icon-exclamation-circle-fill />
        <span>{{ errorText }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import {
  IconCopy,
  IconExclamationCircleFill,
  IconFullscreen,
  IconFullscreenExit,
} from '@arco-design/web-vue/es/icon'
import {
  drawSelection,
  dropCursor,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
} from '@codemirror/view'
import { EditorState } from '@codemirror/state'
import { bracketMatching, indentOnInput } from '@codemirror/language'
import { oneDark } from '@codemirror/theme-one-dark'
import { yaml } from '@codemirror/lang-yaml'
import { linter } from '@codemirror/lint'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { loadAll } from 'js-yaml'

const props = defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  minHeight: { type: Number, default: 280 },
  placeholder: { type: String, default: '' },
  docLabel: { type: String, default: '' },
  showToolbar: { type: Boolean, default: true },
  format: {
    type: String,
    default: 'yaml',
    validator: (v) => ['yaml', 'yaml_gotmpl'].includes(v),
  },
})

const emit = defineEmits(['update:modelValue', 'validate'])

const hostRef = ref(null)
const errorText = ref('')
const fullscreen = ref(false)
const lineCount = ref(0)
let view = null

const hostStyle = computed(() => ({
  minHeight: fullscreen.value ? '100%' : `${props.minHeight}px`,
}))

const updateLineCount = (text) => {
  const raw = String(text || '')
  lineCount.value = raw ? raw.split(/\r?\n/).length : 0
}

const toLintableYaml = (text) => {
  let out = String(text || '')
  out = out.replace(
    /^\s*\{\{[- ]*(?:if|else|else if|end|range|with|define|block|template|break|continue)\b[\s\S]*?\}\}\s*$/gm,
    '# gotmpl-ctrl',
  )
  out = out.replace(/\{\{[\s\S]*?\}\}/g, '__TPL__')
  return out
}

const parseYamlForLint = (text) => {
  const raw = props.format === 'yaml_gotmpl' ? toLintableYaml(text) : String(text || '')
  return loadAll(raw)
}

const validateYaml = (text) => {
  const raw = String(text || '')
  updateLineCount(raw)
  if (!raw.trim()) {
    errorText.value = 'YAML 不能为空'
    emit('validate', { ok: false, error: errorText.value })
    return false
  }
  try {
    const docs = parseYamlForLint(raw)
    if (!docs.length || docs.every((d) => d == null)) {
      errorText.value = 'YAML 解析结果为空'
      emit('validate', { ok: false, error: errorText.value })
      return false
    }
    errorText.value = ''
    emit('validate', { ok: true, docs })
    return true
  } catch (e) {
    errorText.value =
      props.format === 'yaml_gotmpl'
        ? `模版骨架 YAML 结构有误（已忽略 Go template 语法）：${e?.message || '语法错误'}`
        : e?.message || 'YAML 语法错误'
    emit('validate', { ok: false, error: errorText.value })
    return false
  }
}

const yamlLinter = linter((editorView) => {
  const text = editorView.state.doc.toString()
  if (!text.trim()) return []
  try {
    parseYamlForLint(text)
    return []
  } catch (e) {
    const msg =
      props.format === 'yaml_gotmpl'
        ? `模版骨架结构错误：${e?.message || 'YAML 语法错误'}`
        : e?.message || 'YAML 语法错误'
    const line = Math.max(0, Number(e?.mark?.line) || 0)
    const col = Math.max(0, Number(e?.mark?.column) || 0)
    const lineInfo = editorView.state.doc.line(Math.min(line + 1, editorView.state.doc.lines))
    const from = Math.min(lineInfo.from + col, lineInfo.to)
    return [{
      from,
      to: Math.min(from + 1, lineInfo.to) || from,
      severity: 'error',
      message: msg,
    }]
  }
})

const editorBaseSetup = [
  lineNumbers(),
  highlightActiveLineGutter(),
  highlightActiveLine(),
  history(),
  drawSelection(),
  dropCursor(),
  indentOnInput(),
  bracketMatching(),
  keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]),
]

const buildExtensions = () => [
  ...editorBaseSetup,
  oneDark,
  yaml(),
  yamlLinter,
  EditorView.editable.of(!props.disabled),
  EditorView.updateListener.of((update) => {
    if (!update.docChanged) return
    const next = update.state.doc.toString()
    emit('update:modelValue', next)
    validateYaml(next)
  }),
  EditorView.theme({
    '&': {
      height: '100%',
      fontSize: '13px',
      border: 'none',
      borderRadius: '0',
      background: '#1e2228',
    },
    '&.cm-focused': {
      outline: 'none',
    },
    '.cm-scroller': {
      height: '100%',
      overflow: 'auto',
      fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
      lineHeight: '1.6',
      fontVariantLigatures: 'none',
    },
    '.cm-gutters': {
      minHeight: '100%',
      background: '#181b20',
      borderRight: '1px solid #2f3540',
      color: '#6b7280',
    },
    '.cm-lineNumbers .cm-gutterElement': {
      padding: '0 8px 0 10px',
      minWidth: '2.4em',
      textAlign: 'right',
    },
    '.cm-foldGutter, .cm-lintGutter': {
      display: 'none',
    },
    '.cm-activeLineGutter': {
      background: 'transparent',
      color: '#c9d1d9',
      fontWeight: '500',
    },
    '.cm-activeLine': {
      background: 'rgba(255, 255, 255, 0.04)',
    },
    '.cm-content': {
      minHeight: '100%',
      padding: '8px 12px 8px 4px',
      caretColor: '#c9d1d9',
    },
    '.cm-line': {
      padding: '0 2px 0 0',
    },
    '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': {
      background: 'rgba(114, 46, 209, 0.28) !important',
    },
    '.cm-lintRange-error': {
      backgroundImage: 'none',
      borderBottom: '1px wavy rgba(248, 113, 113, 0.85)',
    },
  }),
  EditorView.contentAttributes.of({
    'aria-label': 'YAML editor',
    'data-placeholder': props.placeholder || '',
  }),
]

const mountEditor = () => {
  if (!hostRef.value) return
  view = new EditorView({
    parent: hostRef.value,
    state: EditorState.create({
      doc: props.modelValue || '',
      extensions: buildExtensions(),
    }),
  })
  validateYaml(props.modelValue)
}

const remountEditor = () => {
  if (!view || !hostRef.value) return
  const doc = view.state.doc.toString()
  view.destroy()
  view = new EditorView({
    parent: hostRef.value,
    state: EditorState.create({
      doc,
      extensions: buildExtensions(),
    }),
  })
  validateYaml(doc)
}

watch(
  () => props.modelValue,
  (val) => {
    if (!view) return
    const cur = view.state.doc.toString()
    if (cur === val) return
    view.dispatch({
      changes: { from: 0, to: cur.length, insert: val || '' },
    })
    validateYaml(val)
  },
)

watch(() => props.disabled, remountEditor)
watch(() => props.format, remountEditor)

const copyContent = async () => {
  const text = view?.state.doc.toString() ?? props.modelValue
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    Message.success('已复制到剪贴板')
  } catch {
    Message.error('复制失败')
  }
}

const toggleFullscreen = () => {
  fullscreen.value = !fullscreen.value
}

const onFullscreenKey = (e) => {
  if (e.key === 'Escape' && fullscreen.value) {
    fullscreen.value = false
  }
}

onMounted(() => {
  mountEditor()
  window.addEventListener('keydown', onFullscreenKey)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onFullscreenKey)
  view?.destroy()
  view = null
})

defineExpose({
  validate: () => validateYaml(view?.state.doc.toString() ?? props.modelValue),
  errorText,
  insertAtCursor: (text) => {
    if (!view || props.disabled) return false
    const snippet = String(text || '')
    if (!snippet) return false
    const { from, to } = view.state.selection.main
    view.dispatch({
      changes: { from, to, insert: snippet },
      selection: { anchor: from + snippet.length },
    })
    view.focus()
    return true
  },
})
</script>

<style scoped>
.yaml-code-editor {
  width: 100%;
}

.yaml-code-editor.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 1000;
  padding: 16px;
  background: rgba(15, 17, 21, 0.72);
  backdrop-filter: blur(2px);
}

.yaml-code-editor.is-fullscreen .editor-shell {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.yaml-code-editor.is-fullscreen .editor-body {
  flex: 1;
  min-height: 0;
}

.yaml-code-editor.is-fullscreen .yaml-code-editor-host {
  height: 100%;
}

.yaml-code-editor.is-disabled {
  opacity: 0.72;
  pointer-events: none;
}

.editor-shell {
  overflow: hidden;
  border: 1px solid #2f3540;
  background: #1e2228;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.editor-shell:focus-within {
  border-color: rgba(114, 46, 209, 0.55);
  box-shadow: 0 0 0 2px rgba(114, 46, 209, 0.12);
}

.editor-shell.is-invalid {
  border-color: rgba(245, 63, 63, 0.55);
}

.editor-shell.is-invalid:focus-within {
  box-shadow: 0 0 0 2px rgba(245, 63, 63, 0.12);
}

.editor-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  padding: 6px 10px;
  border-bottom: 1px solid #2f3540;
  background: #252a33;
}

.toolbar-left {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
}

.toolbar-format-badge {
  flex-shrink: 0;
  padding: 3px 8px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1.4;
  letter-spacing: 0.02em;
  color: #9ca3af;
  background: #1a1e25;
  border: 1px solid #3a4150;
}

.toolbar-meta {
  font-size: 12px;
  color: #8b93a1;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
}

.toolbar-btn {
  width: 28px;
  height: 28px;
  padding: 0;
  color: #9ca3af;
}

.toolbar-btn:hover {
  color: #f3f4f6;
  background: rgba(255, 255, 255, 0.06);
}

.toolbar-divider {
  width: 1px;
  height: 14px;
  margin: 0 4px;
  background: #3a4150;
}

.editor-body {
  background: #1e2228;
}

.yaml-code-editor-host {
  width: 100%;
}

.yaml-code-editor-host :deep(.cm-editor) {
  height: 100%;
}

.editor-error-bar {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.5;
  color: #fca5a5;
  background: rgba(239, 68, 68, 0.1);
  border-top: 1px solid rgba(239, 68, 68, 0.2);
}
</style>
