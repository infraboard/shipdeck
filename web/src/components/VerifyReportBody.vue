<template>
  <div class="verify-report-body">
    <div class="verify-report-result">
      <a-tag :color="statusColor">{{ statusText }}</a-tag>
      <span v-if="report.summary" class="verify-report-summary">{{ report.summary }}</span>
    </div>
    <div v-if="report.hasReport" class="verify-report-file">
      <div class="verify-report-file-bar">
        <span>{{ report.reportName || '报告' }}</span>
        <a-tooltip :content="openBlock" :disabled="canOpen">
          <span class="verify-open-wrap">
            <a-button type="text" :disabled="!canOpen" @click="openReport">在新窗口打开</a-button>
          </span>
        </a-tooltip>
      </div>
      <a-spin v-if="loading" />
      <p v-else-if="error" class="verify-report-note">{{ error }}</p>
      <iframe
        v-else-if="view.kind === 'html'"
        class="verify-report-frame"
        sandbox="allow-scripts"
        :srcdoc="view.body"
        title="验证报告"
      />
      <MarkdownView v-else-if="view.kind === 'markdown'" :content="view.body" />
      <pre v-else-if="view.kind === 'text'" class="verify-report">{{ view.body }}</pre>
      <p v-else class="verify-report-note">这份报告不能嵌在页面里，请在新窗口打开。</p>
    </div>
    <p v-else class="verify-report-note">这次没有报告</p>
    <p class="verify-log-link">
      <router-link
        v-if="report.pipelineTaskId"
        :to="{ name: 'TaskDetail', params: { id: report.pipelineTaskId }, query: { tab: 'logs' } }"
      >
        查看插件日志
      </router-link>
      <span v-else>这次证据没有关联插件任务。重新运行后，命令和输出在插件运行日志里。</span>
    </p>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import client from '@/api/client'
import API from '@/api'
import MarkdownView from '@/components/MarkdownView.vue'

const props = defineProps({
  report: { type: Object, required: true },
})

const loading = ref(false)
const error = ref('')
const view = ref({ kind: '', body: '' })

const statusText = computed(() => {
  if (props.report.status === 'succeeded') return '成功'
  if (props.report.status === 'failed' || props.report.status === 'error') return '失败'
  if (props.report.status === 'skipped') return '跳过'
  return '没有结论'
})

const statusColor = computed(() => {
  if (props.report.status === 'succeeded') return 'green'
  if (props.report.status === 'failed' || props.report.status === 'error') return 'red'
  return 'gray'
})

const canOpen = computed(() => !!view.value.body)

const openBlock = computed(() => {
  if (loading.value) return '报告还在加载'
  if (error.value) return error.value
  return '这次没有可打开的报告内容'
})

function sniff(body, format) {
  const named = String(format || '').trim()
  if (named === 'html' || named === 'markdown' || named === 'text') return named
  const head = String(body || '').trimStart().slice(0, 32).toLowerCase()
  if (head.startsWith('<!doctype') || head.startsWith('<html') || head.startsWith('<head')) return 'html'
  return 'text'
}

async function load() {
  view.value = { kind: '', body: '' }
  error.value = ''
  if (!props.report?.hasReport || !props.report?.id) return
  loading.value = true
  try {
    const text = await client.get(API.flow.ArtifactEvidenceReportPath(props.report.id), {
      responseType: 'text',
      timeout: 30000,
      transformResponse: [(data) => data],
      skipErrorMessage: true,
    })
    const body = typeof text === 'string' ? text : String(text ?? '')
    if (!body.trim()) {
      error.value = '报告文件是空的'
      return
    }
    if (body.length > 400000) {
      view.value = { kind: 'file', body }
      return
    }
    view.value = { kind: sniff(body, props.report.reportFormat), body }
  } catch (err) {
    error.value = err?.message || '报告打不开'
  } finally {
    loading.value = false
  }
}

function openReport() {
  if (!view.value.body) return
  const type = view.value.kind === 'html'
    ? 'text/html'
    : view.value.kind === 'markdown'
      ? 'text/markdown'
      : 'text/plain'
  const url = URL.createObjectURL(new Blob([view.value.body], { type }))
  window.open(url, '_blank', 'noopener,noreferrer')
}

watch(() => props.report?.id, load, { immediate: true })
</script>

<style scoped>
.verify-report-result {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.verify-report-summary {
  min-width: 0;
  font-size: 13px;
  color: var(--color-text-2);
  overflow-wrap: anywhere;
}

.verify-open-wrap {
  display: inline-flex;
}

.verify-report-file-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
  font-size: 13px;
  color: var(--color-text-1);
}

.verify-report-frame {
  width: 100%;
  height: 420px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.verify-report-note {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.verify-log-link {
  margin: 12px 0 16px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.verify-log-link a {
  color: rgb(var(--link-6));
  text-decoration: none;
}

.verify-log-link a:hover {
  text-decoration: underline;
}

.verify-report {
  margin: 0 0 16px;
  padding: 12px;
  max-height: 420px;
  overflow: auto;
  white-space: pre-wrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-1);
  background: var(--color-fill-1);
}
</style>
