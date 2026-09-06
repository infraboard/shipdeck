<template>
  <div
    v-if="hasContent"
    class="markdown-view"
    :class="attrs.class"
    v-html="html"
  />
  <span v-else-if="emptyText" class="markdown-view is-empty">{{ emptyText }}</span>
</template>

<script setup>
import { computed, useAttrs } from 'vue'
import { marked } from 'marked'

defineOptions({ inheritAttrs: false })

const props = defineProps({
  content: { type: String, default: '' },
  emptyText: { type: String, default: '' },
  /** 行内软换行转为 <br> */
  breaks: { type: Boolean, default: true },
})

const attrs = useAttrs()

const hasContent = computed(() => String(props.content || '').trim().length > 0)

const html = computed(() => {
  const raw = String(props.content || '').trim()
  if (!raw) return ''
  try {
    return marked.parse(raw, {
      async: false,
      breaks: props.breaks,
      gfm: true,
    })
  } catch {
    return escapeHtml(raw).replace(/\n/g, '<br>')
  }
})

function escapeHtml(text) {
  return String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}
</script>

<style scoped>
.markdown-view {
  line-height: 1.65;
  word-break: break-word;
  color: inherit;
}

.markdown-view.is-empty {
  color: var(--color-text-3);
}

.markdown-view :deep(p) {
  margin: 0 0 0.6em;
}

.markdown-view :deep(p:last-child) {
  margin-bottom: 0;
}

.markdown-view :deep(ul),
.markdown-view :deep(ol) {
  margin: 0.4em 0;
  padding-left: 1.4em;
}

.markdown-view :deep(li) {
  margin: 0.15em 0;
}

.markdown-view :deep(h1),
.markdown-view :deep(h2),
.markdown-view :deep(h3),
.markdown-view :deep(h4) {
  margin: 0.6em 0 0.35em;
  font-weight: 600;
  line-height: 1.35;
}

.markdown-view :deep(h1) { font-size: 1.25em; }
.markdown-view :deep(h2) { font-size: 1.15em; }
.markdown-view :deep(h3),
.markdown-view :deep(h4) { font-size: 1.05em; }

.markdown-view :deep(code) {
  padding: 0.1em 0.35em;
  border-radius: 2px;
  background: var(--color-fill-2);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.92em;
}

.markdown-view :deep(pre) {
  margin: 0.5em 0;
  padding: 10px 12px;
  overflow: auto;
  border-radius: 2px;
  background: var(--color-fill-2);
}

.markdown-view :deep(pre code) {
  padding: 0;
  background: transparent;
}

.markdown-view :deep(a) {
  color: rgb(var(--primary-6));
}

.markdown-view :deep(blockquote) {
  margin: 0.5em 0;
  padding: 0.2em 0 0.2em 0.8em;
  border-left: 3px solid var(--color-border-3);
  color: var(--color-text-2);
}

.markdown-view :deep(hr) {
  margin: 0.8em 0;
  border: none;
  border-top: 1px solid var(--color-border-2);
}

.markdown-view :deep(strong) {
  font-weight: 600;
}
</style>
