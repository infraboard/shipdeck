<template>
  <div class="config-file-viewer" :class="{ 'is-invalid': !!errorText }">
    <div ref="hostRef" class="viewer-host" :style="hostStyle" />
    <div v-if="errorText" class="viewer-error-bar">
      <icon-exclamation-circle-fill />
      <span>{{ errorText }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { IconExclamationCircleFill } from '@arco-design/web-vue/es/icon'
import { EditorView, lineNumbers } from '@codemirror/view'
import { EditorState } from '@codemirror/state'
import { oneDark } from '@codemirror/theme-one-dark'
import { yaml } from '@codemirror/lang-yaml'
import { json } from '@codemirror/lang-json'
import { xml } from '@codemirror/lang-xml'
import { StreamLanguage } from '@codemirror/language'
import { toml } from '@codemirror/legacy-modes/mode/toml'
import { properties } from '@codemirror/legacy-modes/mode/properties'
import { nginx } from '@codemirror/legacy-modes/mode/nginx'
import { lua } from '@codemirror/legacy-modes/mode/lua'
import { linter } from '@codemirror/lint'
import {
  CONFIG_FILE_FORMAT_LABELS,
  locateConfigLintRange,
  normalizeConfigFileFormat,
  parseConfigFileContent,
  validateConfigFileContent,
} from '@/utils/configFileSyntax'

const props = defineProps({
  content: { type: String, default: '' },
  format: {
    type: String,
    default: 'text',
    validator: (v) =>
      ['text', 'json', 'yaml', 'properties', 'toml', 'xml', 'nginx', 'lua', 'other'].includes(v),
  },
  maxHeight: { type: Number, default: 280 },
  minHeight: { type: Number, default: 120 },
})

const hostRef = ref(null)
const errorText = ref('')
let view = null

const hostStyle = computed(() => ({
  minHeight: `${props.minHeight}px`,
  maxHeight: `${props.maxHeight}px`,
}))

const languageExtension = (format) => {
  switch (normalizeConfigFileFormat(format)) {
    case 'json':
      return json()
    case 'yaml':
      return yaml()
    case 'xml':
      return xml()
    case 'toml':
      return StreamLanguage.define(toml)
    case 'properties':
      return StreamLanguage.define(properties)
    case 'nginx':
      return StreamLanguage.define(nginx)
    case 'lua':
      return StreamLanguage.define(lua)
    default:
      return []
  }
}

const buildLinter = (format) => {
  const fmt = normalizeConfigFileFormat(format)
  if (fmt === 'text') return []
  return [
    linter((editorView) => {
      const text = editorView.state.doc.toString()
      try {
        parseConfigFileContent(fmt, text)
        return []
      } catch (e) {
        const { from, to } = locateConfigLintRange(editorView, e)
        return [{
          from,
          to,
          severity: 'error',
          message: e?.message || `${CONFIG_FILE_FORMAT_LABELS[fmt] || '内容'}语法错误`,
        }]
      }
    }),
  ]
}

const editorTheme = EditorView.theme({
  '&': {
    height: '100%',
    fontSize: '12px',
    border: 'none',
    borderRadius: '0',
    background: '#1e2228',
  },
  '.cm-scroller': {
    overflow: 'auto',
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
    lineHeight: '1.55',
  },
  '.cm-gutters': {
    background: '#181b20',
    borderRight: '1px solid #2f3540',
    color: '#6b7280',
  },
  '.cm-lineNumbers .cm-gutterElement': {
    padding: '0 8px 0 10px',
    minWidth: '2.2em',
    textAlign: 'right',
  },
  '.cm-foldGutter, .cm-lintGutter': {
    display: 'none',
  },
  '.cm-content': {
    padding: '8px 12px 8px 4px',
  },
  '.cm-lintRange-error': {
    backgroundImage: 'none',
    textDecoration: 'underline wavy #f87171',
  },
})

const buildExtensions = (format) => [
  lineNumbers(),
  oneDark,
  languageExtension(format),
  ...buildLinter(format),
  EditorState.readOnly.of(true),
  EditorView.editable.of(false),
  editorTheme,
]

const syncValidation = (text) => {
  const result = validateConfigFileContent(props.format, text)
  errorText.value = result.ok ? '' : result.error
}

const applyDoc = (text) => {
  if (!view) return
  const next = String(text ?? '')
  const cur = view.state.doc.toString()
  if (cur === next) {
    syncValidation(next)
    return
  }
  view.dispatch({
    changes: { from: 0, to: cur.length, insert: next },
  })
  syncValidation(next)
}

const mountViewer = () => {
  if (!hostRef.value) return
  const doc = String(props.content ?? '')
  view = new EditorView({
    parent: hostRef.value,
    state: EditorState.create({
      doc,
      extensions: buildExtensions(props.format),
    }),
  })
  syncValidation(doc)
}

const destroyViewer = () => {
  view?.destroy()
  view = null
}

onMounted(mountViewer)

onBeforeUnmount(destroyViewer)

watch(
  () => props.format,
  () => {
    destroyViewer()
    nextTick(mountViewer)
  },
)

watch(
  () => props.content,
  (content) => {
    applyDoc(content)
  },
)
</script>

<style scoped>
.config-file-viewer {
  border-top: 1px solid var(--color-border-2);
  background: #1e2228;
}
.config-file-viewer.is-invalid {
  box-shadow: inset 0 -2px 0 rgb(var(--danger-6));
}
.viewer-host {
  overflow: auto;
}
.viewer-error-bar {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 12px;
  font-size: 12px;
  color: rgb(var(--danger-6));
  background: rgba(var(--danger-6), 0.06);
  border-top: 1px solid rgba(var(--danger-6), 0.2);
}
</style>
