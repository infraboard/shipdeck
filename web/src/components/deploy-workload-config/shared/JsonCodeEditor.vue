<template>
  <div class="json-code-editor" :class="{ 'is-invalid': !!errorText, 'is-disabled': disabled }">
    <div ref="hostRef" class="json-code-editor-host" />
    <div v-if="errorText" class="json-code-editor-error">{{ errorText }}</div>
  </div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { EditorView, basicSetup } from 'codemirror'
import { EditorState } from '@codemirror/state'
import { json } from '@codemirror/lang-json'
import { linter, lintGutter } from '@codemirror/lint'
import { keymap } from '@codemirror/view'
import { defaultKeymap, indentWithTab } from '@codemirror/commands'

const props = defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  minHeight: { type: Number, default: 480 },
  placeholder: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue', 'validate'])

const hostRef = ref(null)
const errorText = ref('')
let view = null

const validateJson = (text) => {
  const raw = String(text || '')
  if (!raw.trim()) {
    errorText.value = 'JSON 不能为空'
    emit('validate', { ok: false, error: errorText.value })
    return false
  }
  try {
    const doc = JSON.parse(raw)
    if (!doc || typeof doc !== 'object') {
      errorText.value = 'JSON 必须是对象'
      emit('validate', { ok: false, error: errorText.value })
      return false
    }
    errorText.value = ''
    emit('validate', { ok: true, doc })
    return true
  } catch (e) {
    errorText.value = e?.message || 'JSON 语法错误'
    emit('validate', { ok: false, error: errorText.value })
    return false
  }
}

const jsonLinter = linter((editorView) => {
  const text = editorView.state.doc.toString()
  if (!text.trim()) return []
  try {
    JSON.parse(text)
    return []
  } catch (e) {
    return [{
      from: 0,
      to: Math.min(1, editorView.state.doc.length),
      severity: 'error',
      message: e?.message || 'JSON 语法错误',
    }]
  }
})

const buildExtensions = () => [
  basicSetup,
  json(),
  lintGutter(),
  jsonLinter,
  keymap.of([...defaultKeymap, indentWithTab]),
  EditorView.editable.of(!props.disabled),
  EditorView.updateListener.of((update) => {
    if (!update.docChanged) return
    const next = update.state.doc.toString()
    emit('update:modelValue', next)
    validateJson(next)
  }),
  EditorView.theme({
    '&': {
      minHeight: `${props.minHeight}px`,
      fontSize: '13px',
      border: '1px solid var(--color-border-2)',
      background: '#fff',
    },
    '&.cm-focused': {
      outline: 'none',
      borderColor: 'rgb(var(--primary-6))',
    },
    '.cm-scroller': {
      fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
      lineHeight: '1.55',
    },
    '.cm-gutters': {
      background: 'var(--color-fill-1)',
      borderRight: '1px solid var(--color-border-2)',
      color: 'var(--color-text-3)',
    },
    '.cm-content': {
      paddingTop: '10px',
      paddingBottom: '10px',
      caretColor: 'rgb(var(--primary-6))',
    },
  }),
  EditorView.contentAttributes.of({
    'aria-label': 'JSON editor',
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
  validateJson(props.modelValue)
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
  },
)

watch(() => props.disabled, () => {
  if (!view || !hostRef.value) return
  const doc = view.state.doc.toString()
  view.destroy()
  view = new EditorView({
    parent: hostRef.value,
    state: EditorState.create({ doc, extensions: buildExtensions() }),
  })
  validateJson(doc)
})

onMounted(mountEditor)

onBeforeUnmount(() => {
  view?.destroy()
  view = null
})

defineExpose({
  validate: () => validateJson(view?.state.doc.toString() ?? props.modelValue),
  errorText,
})
</script>

<style scoped>
.json-code-editor {
  width: 100%;
}

.json-code-editor.is-invalid :deep(.cm-editor) {
  border-color: rgb(var(--danger-6));
}

.json-code-editor.is-disabled {
  opacity: 0.72;
  pointer-events: none;
}

.json-code-editor-error {
  margin-top: 8px;
  color: rgb(var(--danger-6));
  font-size: 12px;
  line-height: 1.5;
}
</style>
