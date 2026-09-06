<template>
  <div
    class="config-file-editor-wrap"
    :class="{ 'is-fullscreen': fullscreen, 'is-disabled': disabled }"
  >
    <div class="editor-shell" :class="{ 'is-invalid': !!errorText }">
      <div class="editor-toolbar">
        <div class="toolbar-left">
          <span v-if="formatLabel" class="toolbar-format-badge">{{ formatLabel }}</span>
          <div class="toolbar-search">
            <icon-search class="search-leading-icon" />
            <input
              ref="searchInputRef"
              v-model="searchText"
              class="search-input"
              type="text"
              placeholder="搜索内容…"
              :disabled="disabled"
              @input="applySearchQuery"
              @keydown.enter.exact.prevent="findNextMatch"
              @keydown.enter.shift.exact.prevent="findPrevMatch"
            />
            <button
              type="button"
              class="search-nav-btn"
              title="上一个"
              :disabled="disabled || !searchText"
              @click="findPrevMatch"
            >
              <icon-up />
            </button>
            <button
              type="button"
              class="search-nav-btn"
              title="下一个"
              :disabled="disabled || !searchText"
              @click="findNextMatch"
            >
              <icon-down />
            </button>
          </div>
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
          <a-button
            size="small"
            type="outline"
            class="toolbar-secret-btn"
            :disabled="disabled"
            @click="secretDialogVisible = true"
          >
            <template #icon><icon-safe /></template>
            凭证引用
          </a-button>
          <span class="toolbar-divider" />
          <a-tooltip :content="fullscreen ? '退出全屏' : '全屏编辑'">
            <a-button
              size="small"
              type="text"
              class="toolbar-btn toolbar-btn-fullscreen"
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
        <div ref="hostRef" class="config-file-editor-host" :style="editorHostStyle" />
      </div>

      <div v-if="errorText" class="editor-error-bar">
        <icon-exclamation-circle-fill />
        <span>{{ errorText }}</span>
      </div>
    </div>

    <ConfigSecretRefDialog
      v-model:visible="secretDialogVisible"
      :insert-disabled="disabled"
      @insert="onSecretRefInsert"
    />
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import {
  IconCopy,
  IconDown,
  IconExclamationCircleFill,
  IconFullscreen,
  IconFullscreenExit,
  IconSafe,
  IconSearch,
  IconUp,
} from '@arco-design/web-vue/es/icon'
import {
  Decoration,
  drawSelection,
  dropCursor,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
  ViewPlugin,
} from '@codemirror/view'
import { EditorState, Prec, RangeSetBuilder, StateEffect, StateField } from '@codemirror/state'
import { oneDark } from '@codemirror/theme-one-dark'
import { yaml } from '@codemirror/lang-yaml'
import { json } from '@codemirror/lang-json'
import { xml } from '@codemirror/lang-xml'
import { bracketMatching, indentOnInput, StreamLanguage } from '@codemirror/language'
import { toml } from '@codemirror/legacy-modes/mode/toml'
import { properties } from '@codemirror/legacy-modes/mode/properties'
import { nginx } from '@codemirror/legacy-modes/mode/nginx'
import { linter } from '@codemirror/lint'
import { SearchQuery, getSearchQuery, search, setSearchQuery } from '@codemirror/search'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { loadAll } from 'js-yaml'
import { parse as parseToml } from 'smol-toml'
import ConfigSecretRefDialog from '@/components/ConfigSecretRefDialog.vue'
import { validateNginxConfig } from '@/utils/nginxConfigSyntax'

const props = defineProps({
  modelValue: { type: String, default: '' },
  format: {
    type: String,
    default: 'text',
    validator: (v) =>
      ['text', 'json', 'yaml', 'properties', 'toml', 'xml', 'nginx', 'other'].includes(v),
  },
  disabled: { type: Boolean, default: false },
  minHeight: { type: Number, default: 280 },
  minLines: { type: Number, default: 14 },
  maxLines: { type: Number, default: 32 },
  placeholder: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue', 'validate'])

const hostRef = ref(null)
const searchInputRef = ref(null)
const searchText = ref('')
const errorText = ref('')
const fullscreen = ref(false)
const secretDialogVisible = ref(false)
let view = null
let syncingFromParent = false
let applyingPadding = false

const LINE_HEIGHT_PX = 21
const EDITOR_CHROME_PX = 18

const countLines = (text) => {
  const raw = String(text ?? '')
  if (!raw) return 0
  return raw.split('\n').length
}

const splitRealContent = (full) => {
  const lines = String(full ?? '').split('\n')
  let lastNonEmpty = lines.length - 1
  while (lastNonEmpty >= 0 && lines[lastNonEmpty] === '') {
    lastNonEmpty -= 1
  }
  const realLineCount = Math.max(lastNonEmpty + 1, 0)
  const real = realLineCount > 0 ? lines.slice(0, realLineCount).join('\n') : ''
  const padNeeded = Math.max(0, props.minLines - Math.max(realLineCount, 1))
  return { real, padded: `${real}${'\n'.repeat(padNeeded)}`, padNeeded }
}

const computeEditorHeight = (lineCount, isFullscreen) => {
  if (isFullscreen) return 'calc(100vh - 120px)'
  const lines = Math.min(Math.max(lineCount || 1, props.minLines), props.maxLines)
  const px = Math.max(lines * LINE_HEIGHT_PX + EDITOR_CHROME_PX, props.minHeight)
  return `${px}px`
}

const editorHeight = ref(computeEditorHeight(props.minLines, false))

const editorHostStyle = computed(() => ({
  height: editorHeight.value,
}))

const syncEditorHeight = (text) => {
  const lines = Math.max(countLines(text), props.minLines)
  editorHeight.value = computeEditorHeight(lines, fullscreen.value)
}

const FORMAT_LABELS = {
  text: '文本',
  json: 'JSON',
  yaml: 'YAML',
  properties: 'Properties',
  toml: 'TOML',
  xml: 'XML',
  nginx: 'Nginx',
  other: '文本',
}

const formatLabel = computed(() => {
  const fmt = props.format === 'other' ? 'text' : props.format
  return FORMAT_LABELS[fmt] || ''
})

const stripSecretPlaceholders = (text, asJsonString = false) =>
  String(text || '').replace(
    /\$\{secret:[^}]+\}/g,
    asJsonString ? '"__SECRET__"' : '__SECRET__',
  )

const parseContent = (text) => {
  const raw = String(text || '')
  const fmt = props.format === 'other' ? 'text' : props.format

  if (!raw.trim()) {
    if (fmt === 'text') return
    throw new Error(`${FORMAT_LABELS[fmt] || '内容'}不能为空`)
  }

  switch (fmt) {
    case 'json':
      JSON.parse(stripSecretPlaceholders(raw, true))
      return
    case 'yaml': {
      const docs = loadAll(stripSecretPlaceholders(raw))
      if (!docs.length || docs.every((d) => d == null)) {
        throw new Error('YAML 解析结果为空')
      }
      return
    }
    case 'toml':
      parseToml(stripSecretPlaceholders(raw))
      return
    case 'xml': {
      const doc = new DOMParser().parseFromString(stripSecretPlaceholders(raw), 'application/xml')
      const parseError = doc.querySelector('parsererror')
      if (parseError) {
        throw new Error(parseError.textContent?.trim() || 'XML 语法错误')
      }
      return
    }
    case 'properties': {
      const lines = raw.split(/\r?\n/)
      for (let i = 0; i < lines.length; i += 1) {
        const line = lines[i].trim()
        if (!line || line.startsWith('#') || line.startsWith('!')) continue
        if (!/^[^=:#\s][^=:]*\s*[:=]\s*.+$/.test(line)) {
          throw new Error(`第 ${i + 1} 行不符合 key=value 格式`)
        }
      }
      return
    }
    case 'nginx':
      validateNginxConfig(stripSecretPlaceholders(raw))
      return
    default:
      return
  }
}

const validateContent = (text) => {
  try {
    parseContent(text)
    errorText.value = ''
    emit('validate', { ok: true })
    return true
  } catch (e) {
    errorText.value = e?.message || `${FORMAT_LABELS[props.format] || '内容'}语法错误`
    emit('validate', { ok: false, error: errorText.value })
    return false
  }
}

const locateLintRange = (editorView, err) => {
  const lineNo = Number(err?.mark?.line ?? err?.lineNumber ?? err?.line)
  if (Number.isFinite(lineNo) && lineNo >= 0) {
    const lineInfo = editorView.state.doc.line(
      Math.min(lineNo + 1, editorView.state.doc.lines),
    )
    const col = Math.max(0, Number(err?.mark?.column ?? err?.column) || 0)
    const from = Math.min(lineInfo.from + col, lineInfo.to)
    return { from, to: Math.min(from + 1, lineInfo.to) || from }
  }
  return { from: 0, to: 1 }
}

const contentLinter = linter((editorView) => {
  const text = editorView.state.doc.toString()
  const fmt = props.format === 'other' ? 'text' : props.format
  if (fmt === 'text') return []
  try {
    parseContent(text)
    return []
  } catch (e) {
    const { from, to } = locateLintRange(editorView, e)
    return [{
      from,
      to,
      severity: 'error',
      message: e?.message || `${FORMAT_LABELS[fmt] || '内容'}语法错误`,
    }]
  }
})

const languageExtension = () => {
  switch (props.format) {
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
    default:
      return []
  }
}

const lintExtensions = () => {
  const fmt = props.format === 'other' ? 'text' : props.format
  if (fmt === 'text') return []
  return [contentLinter]
}

const setActiveSearchMatch = StateEffect.define()

const activeSearchMatchField = StateField.define({
  create: () => null,
  update(value, tr) {
    for (const effect of tr.effects) {
      if (effect.is(setActiveSearchMatch)) return effect.value
    }
    if (tr.docChanged) return null
    return value
  },
})

const collectSearchMatches = (state, term) => {
  const q = new SearchQuery({
    search: term,
    caseSensitive: false,
    regexp: false,
    wholeWord: false,
  })
  if (!q.valid) return []
  return q.create().matchAll(state, 10000) || []
}

const editorBaseSetup = [
  lineNumbers(),
  highlightActiveLineGutter(),
  highlightActiveLine(),
  history(),
  drawSelection(),
  dropCursor(),
  EditorState.allowMultipleSelections.of(true),
  indentOnInput(),
  bracketMatching(),
  keymap.of([...defaultKeymap, ...historyKeymap]),
]

const searchMatchHighlighter = ViewPlugin.fromClass(class {
  constructor(view) {
    this.decorations = this.build(view)
  }

  update(update) {
    const queryChanged = !getSearchQuery(update.state).eq(getSearchQuery(update.startState))
    const activeChanged = update.state.field(activeSearchMatchField)
      !== update.startState.field(activeSearchMatchField)
    if (update.docChanged || update.viewportChanged || queryChanged || activeChanged) {
      this.decorations = this.build(update.view)
    }
  }

  build(view) {
    const spec = getSearchQuery(view.state)
    if (!spec.valid || !spec.search.trim()) return Decoration.none
    const query = spec.create()
    const active = view.state.field(activeSearchMatchField)
    const builder = new RangeSetBuilder()
    for (const part of view.visibleRanges) {
      query.highlight(view.state, part.from, part.to, (from, to) => {
        const selected = active && from === active.from && to === active.to
        builder.add(from, to, Decoration.mark({
          class: selected ? 'cm-searchMatch cm-searchMatch-selected' : 'cm-searchMatch',
        }))
      })
    }
    return builder.finish()
  }
}, {
  decorations: (v) => v.decorations,
})

const buildExtensions = () => [
  ...editorBaseSetup,
  search({ top: false }),
  activeSearchMatchField,
  searchMatchHighlighter,
  oneDark,
  languageExtension(),
  ...lintExtensions(),
  Prec.highest(
    keymap.of([
      {
        key: 'Mod-f',
        run: () => {
          searchInputRef.value?.focus()
          searchInputRef.value?.select?.()
          return true
        },
      },
    ]),
  ),
  keymap.of([...defaultKeymap, indentWithTab]),
  EditorView.editable.of(!props.disabled),
  EditorView.updateListener.of((update) => {
    if (!update.docChanged || applyingPadding) return
    const next = update.state.doc.toString()
    const { real, padded } = splitRealContent(next)
    syncEditorHeight(padded)
    if (!syncingFromParent) {
      emit('update:modelValue', real)
      validateContent(real)
    }
    if (padded !== next) {
      applyingPadding = true
      const sel = update.state.selection.main
      view.dispatch({
        changes: { from: 0, to: next.length, insert: padded },
        selection: { anchor: Math.min(sel.anchor, padded.length) },
      })
      applyingPadding = false
    }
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
      lineHeight: '1.55',
    },
    '.cm-gutters': {
      minHeight: '100%',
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
      padding: '6px 12px 6px 4px',
      caretColor: '#c9d1d9',
    },
    '.cm-line': {
      padding: '0 2px 0 0',
    },
    '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': {
      background: 'rgba(114, 46, 209, 0.28) !important',
    },
    '.cm-searchMatch': {
      background: 'rgba(250, 204, 21, 0.22)',
      outline: '1px solid rgba(250, 204, 21, 0.35)',
    },
    '.cm-searchMatch.cm-searchMatch-selected': {
      background: 'rgba(250, 204, 21, 0.38)',
    },
    '.cm-lintRange-error': {
      backgroundImage: 'none',
      textDecoration: 'underline wavy #f87171',
    },
    '.cm-panel.cm-search': {
      display: 'none',
    },
  }),
  EditorView.contentAttributes.of({
    'aria-label': `${FORMAT_LABELS[props.format] || '配置'} editor`,
    'data-placeholder': props.placeholder || '',
  }),
]

const getDocText = () => splitRealContent(view?.state.doc.toString() ?? props.modelValue ?? '').real

const applyDocFromParent = (val) => {
  if (!view) return
  const { padded } = splitRealContent(val || '')
  const cur = view.state.doc.toString()
  if (cur === padded) return
  syncingFromParent = true
  applyingPadding = true
  view.dispatch({
    changes: { from: 0, to: cur.length, insert: padded },
  })
  applyingPadding = false
  syncingFromParent = false
  syncEditorHeight(padded)
  validateContent(val || '')
}

const insertAtCursor = (text) => {
  if (!view || !text) return
  const { from, to } = view.state.selection.main
  view.dispatch({
    changes: { from, to, insert: text },
    selection: { anchor: from + text.length },
  })
  view.focus()
}

const mountEditor = () => {
  if (!hostRef.value) return
  const { padded } = splitRealContent(props.modelValue || '')
  syncEditorHeight(padded)
  view = new EditorView({
    parent: hostRef.value,
    state: EditorState.create({
      doc: padded,
      extensions: buildExtensions(),
    }),
  })
  validateContent(props.modelValue)
}

const remountEditor = () => {
  if (!view || !hostRef.value) return
  const { real, padded } = splitRealContent(view.state.doc.toString())
  view.destroy()
  syncEditorHeight(padded)
  view = new EditorView({
    parent: hostRef.value,
    state: EditorState.create({
      doc: padded,
      extensions: buildExtensions(),
    }),
  })
  validateContent(real)
}

const toggleFullscreen = () => {
  fullscreen.value = !fullscreen.value
  remountEditor()
  if (fullscreen.value) {
    document.body.style.overflow = 'hidden'
    view?.focus()
  } else {
    document.body.style.overflow = ''
  }
}

const syncSearchQuery = () => {
  if (!view) return
  const q = new SearchQuery({
    search: searchText.value,
    caseSensitive: false,
    regexp: false,
    wholeWord: false,
  })
  view.dispatch({ effects: setSearchQuery.of(q) })
}

const applySearchQuery = () => {
  if (!view) return
  const q = new SearchQuery({
    search: searchText.value,
    caseSensitive: false,
    regexp: false,
    wholeWord: false,
  })
  view.dispatch({
    effects: [
      setSearchQuery.of(q),
      setActiveSearchMatch.of(null),
    ],
  })
}

const clearSearch = () => {
  searchText.value = ''
  applySearchQuery()
}

const keepSearchFocus = () => {
  nextTick(() => searchInputRef.value?.focus())
}

const jumpSearchMatch = (direction) => {
  if (!view) return
  const term = searchText.value.trim()
  if (!term) {
    searchInputRef.value?.focus()
    return
  }
  const active = view.state.field(activeSearchMatchField)
  syncSearchQuery()
  const matches = collectSearchMatches(view.state, term)
  if (!matches.length) {
    keepSearchFocus()
    return
  }
  let idx = direction === 'next' ? 0 : matches.length - 1
  if (active) {
    const cur = matches.findIndex((m) => m.from === active.from && m.to === active.to)
    if (cur >= 0) {
      idx = direction === 'next'
        ? (cur + 1) % matches.length
        : (cur - 1 + matches.length) % matches.length
    }
  }
  const target = matches[idx]
  view.dispatch({
    effects: [
      setActiveSearchMatch.of(target),
      EditorView.scrollIntoView(target, { y: 'center' }),
    ],
  })
  keepSearchFocus()
}

const findNextMatch = () => jumpSearchMatch('next')

const findPrevMatch = () => jumpSearchMatch('prev')

const copyContent = async () => {
  const text = getDocText()
  if (!text) {
    Message.warning('内容为空')
    return
  }
  try {
    await navigator.clipboard.writeText(text)
    Message.success('已复制全部内容')
  } catch {
    Message.error('复制失败')
  }
}

const onSecretRefInsert = (text) => {
  if (!text) return
  insertAtCursor(text)
  Message.success('已插入引用')
}

watch(
  () => props.modelValue,
  (val) => {
    applyDocFromParent(val)
  },
)

watch(() => props.disabled, remountEditor)
watch(() => props.format, remountEditor)

onMounted(mountEditor)

onBeforeUnmount(() => {
  if (fullscreen.value) {
    document.body.style.overflow = ''
  }
  view?.destroy()
  view = null
})

defineExpose({
  validate: () => validateContent(getDocText()),
  errorText,
})
</script>

<style scoped>
.config-file-editor-wrap {
  width: 100%;
}

.config-file-editor-wrap.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: #14171c;
  padding: 16px 20px 20px;
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
}

.config-file-editor-wrap.is-disabled {
  opacity: 0.65;
  pointer-events: none;
}

.editor-shell {
  border: 1px solid #343a46;
  background: #1e2228;
  overflow: hidden;
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease;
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

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
  margin-left: auto;
}

.toolbar-search {
  flex: 1;
  min-width: 120px;
  display: flex;
  align-items: center;
  gap: 4px;
  height: 30px;
  padding: 0 8px 0 10px;
  border: 1px solid #3a4150;
  background: #1a1e25;
  transition: border-color 0.2s ease;
}

.toolbar-search:focus-within {
  border-color: rgba(114, 46, 209, 0.55);
}

.search-leading-icon {
  flex-shrink: 0;
  font-size: 14px;
  color: #8b93a1;
}

.search-input {
  flex: 1;
  min-width: 0;
  border: none;
  outline: none;
  background: transparent;
  color: #e5e7eb;
  font-size: 12px;
  line-height: 1.5;
}

.search-input::placeholder {
  color: #6b7280;
}

.search-input:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.search-nav-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  color: #9ca3af;
  cursor: pointer;
}

.search-nav-btn:hover:not(:disabled) {
  color: #e5e7eb;
  background: rgba(255, 255, 255, 0.06);
}

.search-nav-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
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

.toolbar-btn-fullscreen {
  margin-left: 2px;
}

.toolbar-divider {
  width: 1px;
  height: 14px;
  margin: 0 6px;
  background: #3a4150;
}

.toolbar-secret-btn {
  height: 28px;
  padding: 0 10px;
  font-size: 12px;
  color: #d1d5db;
  border-color: #3a4150;
  background: #1a1e25;
}

.toolbar-secret-btn:hover {
  color: #f3f4f6;
  border-color: rgba(114, 46, 209, 0.45);
  background: rgba(114, 46, 209, 0.1);
}

.editor-body {
  background: #1e2228;
}

.is-fullscreen .editor-shell {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.is-fullscreen .editor-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.is-fullscreen .config-file-editor-host {
  flex: 1;
  min-height: 0;
}

.config-file-editor-host {
  width: 100%;
}

.config-file-editor-host :deep(.cm-editor) {
  height: 100%;
}

.config-file-editor-host :deep(.cm-scroller) {
  font-variant-ligatures: none;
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

.editor-error-bar :deep(.arco-icon) {
  flex-shrink: 0;
  margin-top: 2px;
  font-size: 13px;
}
</style>
