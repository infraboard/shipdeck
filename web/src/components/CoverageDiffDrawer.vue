<script setup>
/**
 * 增量覆盖率抽屉：IDE / MR 常见「绿已覆盖 · 红未覆盖」行级对照。
 * 数据来自证据全文报告内嵌 #diff-coverage-data（自研兜底报告）。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import client from '@/api/client'
import API from '@/api'

const props = defineProps({
  visible: { type: Boolean, default: false },
  evidenceId: { type: String, default: '' },
})
const emit = defineEmits(['update:visible'])

const loading = ref(false)
const rawError = ref('')
const data = ref(null)
const expanded = ref({})

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const ratePct = computed(() => {
  const r = data.value?.diff_rate ?? data.value?.Rate
  if (typeof r !== 'number') return null
  return Math.round(r * 1000) / 10
})

const files = computed(() => {
  const list = data.value?.files || data.value?.Files || []
  return list
    .map((f) => ({
      path: f.path || f.Path || '',
      covered: f.covered_lines || f.CoveredLines || [],
      missed: f.uncovered_lines || f.UncoveredLines || [],
    }))
    .filter((f) => f.covered.length || f.missed.length)
})

watch(
  () => [props.visible, props.evidenceId],
  async ([vis, id]) => {
    if (!vis || !id) return
    await load(id)
  },
)

async function load(id) {
  loading.value = true
  rawError.value = ''
  data.value = null
  try {
    const text = await client.get(`/api/devops-server/v1/artifact/evidence/${id}/report`, {
      responseType: 'text',
      transformResponse: [(d) => d],
    })
    const body = typeof text === 'string' ? text : text?.data
    const parsed = parseDiffCoverageReport(String(body || ''))
    if (!parsed) {
      rawError.value = '报告中未找到可解析的增量覆盖数据（请确认流水线已配置 base_ref 并上报 HTML 报告）'
      return
    }
    data.value = normalizeResult(parsed)
    const exp = {}
    for (const f of files.value) {
      exp[f.path] = true
    }
    expanded.value = exp
  } catch (e) {
    rawError.value = e?.message || '加载增量覆盖报告失败'
    Message.error(rawError.value)
  } finally {
    loading.value = false
  }
}

function normalizeResult(raw) {
  if (!raw || typeof raw !== 'object') return raw
  return {
    diff_rate: raw.diff_rate ?? raw.Rate ?? 0,
    instrumented_changed: raw.instrumented_changed ?? raw.Total ?? 0,
    covered_changed: raw.covered_changed ?? raw.Covered ?? 0,
    uncovered_changed: raw.uncovered_changed ?? raw.Uncovered ?? 0,
    base_ref: raw.base_ref ?? raw.BaseRef ?? '',
    compare_ref: raw.compare_ref ?? raw.CompareRef ?? '',
    method: raw.method ?? raw.Method ?? '',
    files: raw.files || raw.Files || [],
  }
}

function parseDiffCoverageReport(text) {
  const script = text.match(
    /<script[^>]*id=["']diff-coverage-data["'][^>]*>([\s\S]*?)<\/script>/i,
  )
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      /* fallthrough */
    }
  }
  try {
    const j = JSON.parse(text)
    if (j && (j.files || j.Files || j.diff_rate != null)) return j
  } catch {
    /* fallthrough */
  }
  const md = text.match(/## AI digest[\s\S]*?```json\s*([\s\S]*?)```/i)
  if (md?.[1]) {
    try {
      return JSON.parse(md[1].trim())
    } catch {
      /* fallthrough */
    }
  }
  return null
}

function fileRows(f) {
  const rows = []
  for (const ln of f.covered) rows.push({ line: ln, covered: true })
  for (const ln of f.missed) rows.push({ line: ln, covered: false })
  rows.sort((a, b) => a.line - b.line)
  return rows
}

function filePct(f) {
  const t = f.covered.length + f.missed.length
  if (!t) return 0
  return Math.round((f.covered.length / t) * 100)
}

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId), '_blank', 'noopener,noreferrer')
}

function close() {
  drawerVisible.value = false
}
</script>

<template>
  <a-drawer
    v-model:visible="drawerVisible"
    :width="720"
    unmount-on-close
    :footer="false"
    class="cov-diff-drawer"
    @cancel="close"
  >
    <template #title>
      <div class="cov-diff-title">
        <span>增量覆盖率</span>
        <span class="cov-diff-title-sub">Patch Coverage · 绿已覆盖 / 红未覆盖</span>
      </div>
    </template>

    <a-spin :loading="loading" class="cov-diff-spin">
      <a-alert v-if="rawError" type="warning" :content="rawError" class="cov-diff-alert" />

      <template v-else-if="data">
        <div class="cov-diff-hero">
          <div
            class="cov-diff-rate"
            :class="{
              'is-ok': ratePct != null && ratePct >= 80,
              'is-bad': ratePct != null && ratePct < 80,
            }"
          >
            {{ ratePct != null ? `${ratePct}%` : '—' }}
          </div>
          <div class="cov-diff-hero-meta">
            <div class="cov-diff-hero-label">相对基线的改动行覆盖</div>
            <div class="cov-diff-hero-nums">
              {{ data.covered_changed || 0 }} / {{ data.instrumented_changed || 0 }} 可度量行已覆盖
              · 未覆盖 {{ data.uncovered_changed || 0 }}
            </div>
            <div v-if="data.base_ref" class="cov-diff-hero-refs">
              <code>{{ data.base_ref }}</code>
              →
              <code>{{ data.compare_ref || 'HEAD' }}</code>
            </div>
          </div>
        </div>

        <div class="cov-diff-legend" aria-hidden="true">
          <span class="is-covered">已覆盖</span>
          <span class="is-missed">未覆盖</span>
        </div>

        <div v-if="!files.length" class="cov-diff-empty muted">
          无可展示的改动行（可能均为注释/空行，或基线无代码 diff）
        </div>

        <div v-for="f in files" :key="f.path" class="cov-diff-file">
          <button type="button" class="cov-diff-file-head" @click="expanded[f.path] = !expanded[f.path]">
            <span class="cov-diff-file-path">{{ f.path }}</span>
            <span class="cov-diff-file-stat">
              {{ filePct(f) }}% · {{ f.covered.length }} 覆盖 / {{ f.missed.length }} 未覆盖
            </span>
          </button>
          <div v-show="expanded[f.path]" class="cov-diff-lines" role="list">
            <div
              v-for="row in fileRows(f)"
              :key="row.line"
              class="cov-diff-line"
              :class="row.covered ? 'is-covered' : 'is-missed'"
              role="listitem"
            >
              <span class="cov-diff-gutter" />
              <span class="cov-diff-nr">{{ row.line }}</span>
              <span class="cov-diff-label">{{ row.covered ? '已覆盖' : '未覆盖 · 建议补测' }}</span>
            </div>
          </div>
        </div>

        <div class="cov-diff-actions">
          <a-button type="outline" @click="openRaw">在新标签打开完整报告</a-button>
        </div>
      </template>
    </a-spin>
  </a-drawer>
</template>

<style scoped>
.cov-diff-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.cov-diff-title-sub {
  font-size: 12px;
  font-weight: 400;
  color: var(--color-text-3, #86909c);
}
.cov-diff-spin {
  display: block;
  min-height: 160px;
  width: 100%;
}
.cov-diff-alert {
  margin-bottom: 12px;
}
.cov-diff-hero {
  display: flex;
  gap: 20px;
  align-items: flex-start;
  padding: 16px;
  border: 1px solid var(--color-border-2, #e5e6eb);
  background: var(--color-bg-1, #fff);
  margin-bottom: 12px;
}
.cov-diff-rate {
  font-size: 36px;
  font-weight: 600;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
}
.cov-diff-rate.is-ok {
  color: rgb(var(--success-6, 0, 180, 42));
}
.cov-diff-rate.is-bad {
  color: rgb(var(--danger-6, 245, 63, 63));
}
.cov-diff-hero-label {
  font-weight: 600;
  font-size: 14px;
}
.cov-diff-hero-nums,
.cov-diff-hero-refs {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3, #86909c);
}
.cov-diff-hero-refs code {
  font-size: 12px;
}
.cov-diff-legend {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 12px;
}
.cov-diff-legend span::before {
  content: '';
  display: inline-block;
  width: 8px;
  height: 14px;
  margin-right: 6px;
  vertical-align: -2px;
}
.cov-diff-legend .is-covered::before {
  background: #00b42a;
}
.cov-diff-legend .is-missed::before {
  background: #f53f3f;
}
.cov-diff-file {
  border: 1px solid var(--color-border-2, #e5e6eb);
  margin-bottom: 10px;
  background: #fff;
}
.cov-diff-file-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  padding: 10px 12px;
  border: 0;
  background: #fafafa;
  cursor: pointer;
  text-align: left;
  font: inherit;
}
.cov-diff-file-head:hover {
  background: #f2f3f5;
}
.cov-diff-file-path {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  word-break: break-all;
}
.cov-diff-file-stat {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
}
.cov-diff-lines {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  border-top: 1px solid var(--color-border-2);
}
.cov-diff-line {
  display: grid;
  grid-template-columns: 10px 56px 1fr;
  min-height: 22px;
  align-items: stretch;
}
.cov-diff-line.is-covered {
  background: #e8ffea;
}
.cov-diff-line.is-missed {
  background: #ffece8;
}
.cov-diff-gutter {
  width: 10px;
}
.cov-diff-line.is-covered .cov-diff-gutter {
  background: #00b42a;
}
.cov-diff-line.is-missed .cov-diff-gutter {
  background: #f53f3f;
}
.cov-diff-nr {
  text-align: right;
  padding: 2px 10px 2px 4px;
  color: var(--color-text-3);
  border-right: 1px solid var(--color-border-2);
  font-variant-numeric: tabular-nums;
  user-select: none;
}
.cov-diff-label {
  padding: 2px 12px;
}
.cov-diff-actions {
  margin-top: 16px;
}
.cov-diff-empty {
  padding: 24px 0;
  text-align: center;
}
.muted {
  color: var(--color-text-3);
}
</style>
