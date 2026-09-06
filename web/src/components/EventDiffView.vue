<template>
  <div v-if="record?.is_diff" class="event-diff">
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
    <div v-else-if="record.detail" class="event-diff-summary">{{ record.detail }}</div>
  </div>
  <div v-else class="event-diff-empty">无字段差异明细</div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  record: { type: Object, default: null },
})

const EMPTY = '（空）'

function cleanFieldName(name) {
  const raw = String(name || '').trim()
  if (!raw || raw === '变更内容') return ''
  return raw.replace(/^(应用|服务)\./, '')
}

function toLines(value) {
  if (value == null || value === '') return [EMPTY]
  const text = String(value)
  return text === '' ? [EMPTY] : text.split('\n')
}

function buildHunk(field, before, after) {
  const lines = []
  for (const text of toLines(before)) {
    lines.push({ type: 'del', label: '变更前', text })
  }
  for (const text of toLines(after)) {
    lines.push({ type: 'add', label: '变更后', text })
  }
  return { field: field || '变更', lines }
}

/** 新格式：@@ 字段 @@\n- old\n+ new */
function parseUnifiedDiff(text) {
  const raw = String(text || '').trim()
  if (!raw.includes('@@ ')) return []

  const hunks = []
  const parts = raw.split(/(?=^@@ )/m).filter((p) => p.trim())
  for (const part of parts) {
    const header = part.match(/^@@\s+(.+?)\s+@@\s*\n?/)
    if (!header) continue
    const field = cleanFieldName(header[1]) || header[1].trim()
    const body = part.slice(header[0].length)
    const lines = []
    for (const row of body.split('\n')) {
      if (row.startsWith('- ') || row === '-') {
        lines.push({ type: 'del', label: '变更前', text: row.slice(2) || EMPTY })
      } else if (row.startsWith('+ ') || row === '+') {
        lines.push({ type: 'add', label: '变更后', text: row.slice(2) || EMPTY })
      } else if (row.trim() === '') {
        continue
      } else {
        lines.push({ type: 'ctx', label: '', text: row })
      }
    }
    if (lines.length) hunks.push({ field, lines })
  }
  return hunks
}

/** 旧格式：── 字段 ──\n值 （before/after 分两侧） */
function parseMergedSide(text) {
  const raw = String(text || '')
  if (!raw.includes('──')) return []
  const headers = [...raw.matchAll(/──\s*(.+?)\s*──(?:\n|$)/g)]
  if (!headers.length) return []
  return headers.map((header, i) => {
    const start = header.index + header[0].length
    const end = i + 1 < headers.length ? headers[i + 1].index : raw.length
    return {
      field: cleanFieldName(header[1]) || header[1].trim(),
      value: raw.slice(start, end).replace(/^\n+|\n+$/g, ''),
    }
  })
}

function parseLegacyMerged(before, after) {
  const beforeItems = parseMergedSide(before)
  const afterItems = parseMergedSide(after)
  if (!beforeItems.length || !afterItems.length) return []

  const afterMap = new Map(afterItems.map((i) => [i.field, i.value]))
  const fields = []
  const seen = new Set()
  for (const item of beforeItems) {
    fields.push(item.field)
    seen.add(item.field)
  }
  for (const item of afterItems) {
    if (!seen.has(item.field)) fields.push(item.field)
  }

  const beforeMap = new Map(beforeItems.map((i) => [i.field, i.value]))
  return fields.map((field) => buildHunk(field, beforeMap.get(field) ?? '', afterMap.get(field) ?? ''))
}

const hunks = computed(() => {
  const record = props.record
  if (!record?.is_diff) return []

  const before = record.before ?? ''
  const after = record.after ?? ''
  const fieldName = cleanFieldName(record.diff_field_name)

  const fromAfter = parseUnifiedDiff(after)
  if (fromAfter.length) return fromAfter
  const fromBefore = parseUnifiedDiff(before)
  if (fromBefore.length) return fromBefore

  const legacy = parseLegacyMerged(before, after)
  if (legacy.length) return legacy

  return [buildHunk(fieldName || '变更', before, after)]
})
</script>

<style scoped>
.event-diff {
  padding: 2px 0;
}

.event-diff-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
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

.event-diff-tag {
  flex: 0 0 auto;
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

.event-diff-line.is-ctx .event-diff-text {
  color: var(--color-text-2);
}

.event-diff-summary {
  font-size: 12px;
  color: var(--color-text-3);
  white-space: pre-wrap;
  word-break: break-word;
}

.event-diff-empty {
  padding: 4px 0;
  font-size: 13px;
  color: var(--color-text-3);
}
</style>
