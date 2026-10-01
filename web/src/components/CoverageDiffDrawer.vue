<script setup>
/**
 * 增量覆盖率抽屉：文件清单优先（对齐 Codecov / GitLab MR），
 * 大改动默认不展开源码；未覆盖文件置顶，按需点开看 IDE 色条 + 代码。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconLaunch } from '@arco-design/web-vue/es/icon'
import client from '@/api/client'
import API from '@/api'
import AI_API from '@/api/ai'
import { resolveSourceLink, pickBrowseRef, buildSourceBrowseUrl } from '@/utils/repoBrowse'

const props = defineProps({
  visible: { type: Boolean, default: false },
  reportName: { type: String, default: '' },
  evidenceId: { type: String, default: '' },
  repoUrl: { type: String, default: '' },
  gitSha: { type: String, default: '' },
  gitRef: { type: String, default: '' },
  repoBranch: { type: String, default: '' },
  servicePath: { type: String, default: '' },
})
const emit = defineEmits(['update:visible'])

const loading = ref(false)
let loadSeq = 0
const rawError = ref('')
const data = ref(null)
const expanded = ref({})
const fileQuery = ref('')
const fileFilter = ref('uncovered') // uncovered | all | covered
const copyingAi = ref(false)

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const shape = ref('diff')
const isFull = computed(() => shape.value === 'full')

const ratePct = computed(() => {
  const r = isFull.value
    ? (data.value?.line_rate ?? data.value?.LineRate)
    : (data.value?.diff_rate ?? data.value?.Rate)
  if (typeof r !== 'number') return null
  return Math.round(r * 1000) / 10
})

const files = computed(() => {
  const list = data.value?.files || data.value?.Files || []
  return list
    .map((f) => {
      const covered = f.covered_lines || f.CoveredLines || []
      const missed = f.uncovered_lines || f.UncoveredLines || []
      const lines = normalizeFileLines(f, covered, missed)
      return {
        path: f.path || f.Path || '',
        covered,
        missed,
        lines,
        missCount: missed.length,
        covCount: covered.length,
        total: covered.length + missed.length,
      }
    })
    .filter((f) => f.total > 0)
    .sort((a, b) => {
      if (b.missCount !== a.missCount) return b.missCount - a.missCount
      if (a.total !== b.total) return b.total - a.total
      return a.path.localeCompare(b.path)
    })
})

const fileStats = computed(() => {
  const all = files.value
  const withMiss = all.filter((f) => f.missCount > 0)
  const full = all.filter((f) => f.missCount === 0)
  return {
    total: all.length,
    withMiss: withMiss.length,
    full: full.length,
  }
})

const filteredFiles = computed(() => {
  const q = fileQuery.value.trim().toLowerCase()
  return files.value.filter((f) => {
    if (fileFilter.value === 'uncovered' && f.missCount === 0) return false
    if (fileFilter.value === 'covered' && f.missCount > 0) return false
    if (q && !f.path.toLowerCase().includes(q)) return false
    return true
  })
})

watch(
  () => [props.visible, props.evidenceId, props.reportName],
  async ([vis, id]) => {
    if (!vis || !id) return
    await load(id)
  },
)

async function load(id) {
  const seq = ++loadSeq
  loading.value = true
  rawError.value = ''
  data.value = null
  fileQuery.value = ''
  shape.value = props.reportName === 'full' ? 'full' : 'diff'
  try {
    const name = String(props.reportName || '').trim()
    const path = name
      ? `/api/devops-server/v1/artifact/evidence/${id}/report?name=${encodeURIComponent(name)}`
      : `/api/devops-server/v1/artifact/evidence/${id}/report`
    const text = await client.get(path, {
      responseType: 'text',
      transformResponse: [(d) => d],
    })
    if (seq !== loadSeq) return
    const body = typeof text === 'string' ? text : text?.data
    const parsed = parseCoverageReport(String(body || ''))
    if (!parsed) {
      rawError.value = '这份报告里没有覆盖率明细。'
      return
    }
    shape.value = parsed.shape
    data.value = normalizeResult(parsed.data)

    // 默认：不铺开全部源码。少量未覆盖文件时只展开前 1 个，便于扫一眼。
    const exp = {}
    fileFilter.value = fileStats.value.withMiss > 0 ? 'uncovered' : 'all'
    const autoOpen = files.value.filter((f) => f.missCount > 0).slice(0, 1)
    for (const f of autoOpen) {
      exp[f.path] = true
    }
    expanded.value = exp
  } catch (e) {
    if (seq !== loadSeq) return
    rawError.value = e?.message || '加载覆盖率报告失败'
    Message.error(rawError.value)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

function normalizeResult(raw) {
  if (!raw || typeof raw !== 'object') return raw
  return {
    line_rate: raw.line_rate ?? raw.LineRate ?? 0,
    instrumented: raw.instrumented ?? raw.Instrumented ?? 0,
    covered: raw.covered ?? raw.Covered ?? 0,
    uncovered: raw.uncovered ?? raw.Uncovered ?? 0,
    diff_rate: raw.diff_rate ?? raw.Rate ?? 0,
    diff_status: raw.diff_status ?? raw.Status ?? raw.diffStatus ?? '',
    diff_message: raw.diff_message ?? raw.Message ?? raw.diffMessage ?? '',
    instrumented_changed: raw.instrumented_changed ?? raw.Total ?? 0,
    covered_changed: raw.covered_changed ?? raw.Covered ?? 0,
    uncovered_changed: raw.uncovered_changed ?? raw.Uncovered ?? 0,
    base_ref: raw.base_ref ?? raw.BaseRef ?? '',
    compare_ref: raw.compare_ref ?? raw.CompareRef ?? '',
    method: raw.method ?? raw.Method ?? '',
    files: raw.files || raw.Files || [],
  }
}

const diffStatusMeta = computed(() => {
  const st = String(data.value?.diff_status || '').trim()
  if (!st || st === 'ok') return null
  const labels = {
    no_base: '未配置基线',
    git_error: 'Git diff 失败',
    no_overlap: '无可度量改动行',
  }
  return {
    status: st,
    label: labels[st] || st,
    message: data.value?.diff_message || '',
  }
})

function readCoverageScript(text, id) {
  const script = text.match(
    new RegExp(`<script[^>]*id=["']${id}["'][^>]*>([\\s\\S]*?)<\\/script>`, 'i'),
  )
  if (!script?.[1]) return null
  try {
    return JSON.parse(script[1].trim())
  } catch {
    return null
  }
}

function parseCoverageReport(text) {
  const full = readCoverageScript(text, 'full-coverage-data')
  const diff = readCoverageScript(text, 'diff-coverage-data')
  if (full && !diff) return { data: full, shape: 'full' }
  if (diff) return { data: diff, shape: 'diff' }
  try {
    const j = JSON.parse(text)
    if (j && (j.files || j.Files || j.line_rate != null || j.diff_rate != null)) {
      const shape = j.line_rate != null && j.diff_rate == null ? 'full' : 'diff'
      return { data: j, shape }
    }
  } catch {
    /* fallthrough */
  }
  const md = text.match(/## AI digest[\s\S]*?```json\s*([\s\S]*?)```/i)
  if (md?.[1]) {
    try {
      return { data: JSON.parse(md[1].trim()), shape: 'diff' }
    } catch {
      /* fallthrough */
    }
  }
  return null
}

function normalizeFileLines(f, covered, missed) {
  const raw = f.lines || f.Lines || []
  if (Array.isArray(raw) && raw.length) {
    return raw.map((row) => ({
      line: Number(row.line || row.Line || 0),
      status: String(row.status || row.Status || 'context'),
      text: row.text ?? row.Text ?? '',
    }))
  }
  const rows = []
  for (const ln of covered) rows.push({ line: ln, status: 'covered', text: '' })
  for (const ln of missed) rows.push({ line: ln, status: 'missed', text: '' })
  rows.sort((a, b) => a.line - b.line)
  return rows
}

function filePct(f) {
  if (!f.total) return 0
  return Math.round((f.covCount / f.total) * 100)
}

/** 路径分层：目录 muted + 文件名，便于多文件扫一眼 */
function pathParts(path) {
  const p = String(path || '')
  const i = p.lastIndexOf('/')
  if (i < 0) return { dir: '', name: p }
  return { dir: p.slice(0, i + 1), name: p.slice(i + 1) }
}

/** 增量看的是 tip 侧改动行：优先 compare_ref（勿用 base_ref，新增文件在 base 上会 404）。 */
const browseRef = computed(() => resolveCoverageBrowseRef())

function resolveCoverageBrowseRef() {
  const compare = String(data.value?.compare_ref || '').trim()
  if (compare && !isSymbolicGitRef(compare)) {
    return compare
  }
  return pickBrowseRef({
    gitSha: props.gitSha,
    gitRef: props.gitRef,
    repoBranch: props.repoBranch,
  })
}

function isSymbolicGitRef(ref) {
  const r = String(ref || '').trim()
  if (!r) return true
  return /^HEAD([~^:@].*)?$/i.test(r)
}

function sourceLinkFor(path, line) {
  const ref = browseRef.value
  return resolveSourceLink({
    repoUrl: props.repoUrl,
    gitSha: ref,
    gitRef: ref,
    repoBranch: props.repoBranch,
    path,
    line,
    servicePath: props.servicePath,
  })
}

function openSource(path, line, ev) {
  ev?.stopPropagation?.()
  const link = sourceLinkFor(path, line)
  if (!link.url) {
    Message.warning(
      !props.repoUrl
        ? '应用未配置仓库地址（repo_url）'
        : !browseRef.value
          ? '制品缺少 git_sha / git_ref'
          : '无法生成仓库链接',
    )
    return
  }
  window.open(link.url, '_blank', 'noopener,noreferrer')
}

function openRepoTree() {
  if (!props.repoUrl || !browseRef.value) {
    Message.warning(!props.repoUrl ? '应用未配置仓库地址' : '制品缺少 git_sha / git_ref')
    return
  }
  const url = buildSourceBrowseUrl({
    repoUrl: props.repoUrl,
    ref: browseRef.value,
    path: '',
    servicePath: props.servicePath,
  })
  if (!url) {
    Message.warning('无法打开仓库')
    return
  }
  window.open(url, '_blank', 'noopener,noreferrer')
}

function lineClass(status) {
  if (status === 'covered' || status === 'missed' || status === 'gap') return status
  return 'context'
}

function toggleFile(path) {
  expanded.value = {
    ...expanded.value,
    [path]: !expanded.value[path],
  }
}

const EXPAND_MISS_CAP = 10

function expandMissedOnly() {
  const missed = files.value.filter((f) => f.missCount > 0)
  const next = {}
  for (const f of missed.slice(0, EXPAND_MISS_CAP)) {
    next[f.path] = true
  }
  expanded.value = next
  if (missed.length > EXPAND_MISS_CAP) {
    Message.info(`未覆盖文件较多，已展开前 ${EXPAND_MISS_CAP} 个（按未覆盖行数）`)
  }
}

function collapseAll() {
  expanded.value = {}
}

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId, false, props.reportName), '_blank', 'noopener,noreferrer')
}

function formatUncoveredBriefing(out) {
  const rate =
    typeof out?.diff_rate === 'number'
      ? `${Math.round(out.diff_rate * 1000) / 10}%`
      : ratePct.value != null
        ? `${ratePct.value}%`
        : '—'
  const base = out?.base_ref || data.value?.base_ref || ''
  const compare = out?.compare_ref || data.value?.compare_ref || 'HEAD'
  const filesList = Array.isArray(out?.files) ? out.files : []
  const lines = [
    '# 增量覆盖补测清单',
    '',
    `- evidence_id: \`${props.evidenceId}\``,
    `- diff_rate: ${rate}`,
    base ? `- base → compare: \`${base}\` → \`${compare}\`` : '',
    out?.uncovered_changed != null ? `- uncovered_changed: ${out.uncovered_changed}` : '',
    out?.hint ? `- hint: ${out.hint}` : '',
    '',
    '请按文件补单测，优先未覆盖行多的文件；改完后重跑 CI，在制品页「查看增量覆盖」确认红行变绿。',
    '禁止编造未列出的行号。',
    '',
  ].filter(Boolean)

  if (!filesList.length) {
    lines.push('（当前无未覆盖行）')
    return lines.join('\n')
  }

  for (const f of filesList) {
    const path = f.path || f.Path || ''
    const miss = f.uncovered_lines || f.UncoveredLines || []
    const count = f.uncovered_count ?? f.UncoveredCount ?? miss.length
    lines.push(`## ${path}（未覆盖 ${count}）`)
    if (miss.length) {
      lines.push(`- lines: ${miss.join(', ')}`)
    }
    const samples = f.sample_texts || f.SampleTexts || []
    for (const s of samples.slice(0, 8)) {
      const ln = s.line ?? s.Line
      const text = String(s.text ?? s.Text ?? '').trim()
      if (ln != null && text) lines.push(`  - L${ln}: \`${text}\``)
    }
    lines.push('')
  }
  if (out?.truncated) {
    lines.push('> 清单已截断；完整列表可用 MCP `list_uncovered_lines` 提高 limit/max_files。')
  }
  return lines.join('\n').trim() + '\n'
}

function briefingFromLocalFiles() {
  const missed = files.value.filter((f) => f.missCount > 0)
  return formatUncoveredBriefing({
    diff_rate: data.value?.diff_rate,
    base_ref: data.value?.base_ref,
    compare_ref: data.value?.compare_ref,
    uncovered_changed: data.value?.uncovered_changed,
    hint: isFull.value
      ? '按 uncovered_count 降序补测；打开制品页「查看全量覆盖」验收红行变绿'
      : '按 uncovered_count 降序补测；打开制品页「查看增量覆盖」验收红行变绿',
    files: missed.map((f) => ({
      path: f.path,
      uncovered_lines: f.missed,
      uncovered_count: f.missCount,
      sample_texts: f.lines
        .filter((r) => r.status === 'missed' && r.text)
        .slice(0, 8)
        .map((r) => ({ line: r.line, text: r.text })),
    })),
  })
}

const copyAiDisabledReason = computed(() => {
  if (!props.evidenceId) return '缺少 evidence_id'
  if (loading.value) return '报告加载中…'
  if (rawError.value) return '报告未解析成功'
  if (!fileStats.value.withMiss) return '当前无未覆盖行可导出'
  return ''
})

async function copyAiBriefing() {
  if (copyAiDisabledReason.value) {
    Message.warning(copyAiDisabledReason.value)
    return
  }
  copyingAi.value = true
  try {
    let text = ''
    if (isFull.value) {
      text = briefingFromLocalFiles()
    } else {
      try {
        const out = await AI_API.UncoveredLines({
          evidence_id: props.evidenceId,
          limit: 120,
          max_files: 40,
        })
        if (out?.has_report === false || !Array.isArray(out?.files) || !out.files.length) {
          text = briefingFromLocalFiles()
        } else {
          text = formatUncoveredBriefing(out)
        }
      } catch {
        text = briefingFromLocalFiles()
      }
    }
    await navigator.clipboard.writeText(text)
    Message.success('已复制补测清单，可粘贴给 AI / Cursor')
  } catch (e) {
    Message.error(e?.message || '复制失败')
  } finally {
    copyingAi.value = false
  }
}

function close() {
  drawerVisible.value = false
}
</script>

<template>
  <a-drawer
    v-model:visible="drawerVisible"
    :width="920"
    unmount-on-close
    :footer="false"
    class="cov-diff-drawer"
    @cancel="close"
  >
    <template #title>
      <div class="cov-diff-title">
        <span>{{ isFull ? '全量覆盖率' : '增量覆盖率' }}</span>
        <span class="cov-diff-title-sub">先看文件清单，再按需展开源码（绿覆盖 / 红未覆盖）</span>
      </div>
    </template>

    <a-spin :loading="loading" class="cov-diff-spin">
      <template v-if="rawError">
        <a-alert type="warning" :content="rawError" class="cov-diff-alert" />
        <div class="cov-diff-actions">
          <a-button type="outline" @click="openRaw">在新标签打开这份报告</a-button>
        </div>
      </template>

      <template v-else-if="data">
        <a-alert
          v-if="!isFull && diffStatusMeta"
          type="warning"
          show-icon
          class="cov-diff-alert"
          :title="`增量不可用：${diffStatusMeta.label}`"
          :content="diffStatusMeta.message || '勿将下方 0% 视为改动行已全部覆盖；请检查 clone depth=0 与 base_ref。'"
        />
        <div class="cov-diff-hero">
          <div
            class="cov-diff-rate"
            :class="{
              'is-ok': !diffStatusMeta && ratePct != null && ratePct >= 80,
              'is-bad': !diffStatusMeta && ratePct != null && ratePct < 80,
              'is-muted': !!diffStatusMeta,
            }"
          >
            {{ diffStatusMeta ? '—' : ratePct != null ? `${ratePct}%` : '—' }}
          </div>
          <div class="cov-diff-hero-meta">
            <div class="cov-diff-hero-label">{{ isFull ? '全部可度量行的覆盖' : '相对基线的改动行覆盖' }}</div>
            <div class="cov-diff-hero-nums">
              {{ isFull ? (data.covered || 0) : (data.covered_changed || 0) }} /
              {{ isFull ? (data.instrumented || 0) : (data.instrumented_changed || 0) }} 可度量行已覆盖
              · 未覆盖 {{ isFull ? (data.uncovered || 0) : (data.uncovered_changed || 0) }}
              · {{ fileStats.total }} 个文件
              <template v-if="fileStats.withMiss">
                （{{ fileStats.withMiss }} 个有未覆盖行）
              </template>
            </div>
            <div v-if="data.base_ref" class="cov-diff-hero-refs">
              <code>{{ data.base_ref }}</code>
              →
              <code>{{ data.compare_ref || 'HEAD' }}</code>
            </div>
            <div class="cov-diff-repo-row">
              <a-tooltip
                v-if="!props.repoUrl || !browseRef"
                :content="!props.repoUrl ? '应用未配置仓库地址' : '制品缺少 git_sha / git_ref'"
              >
                <a-button type="text" disabled>
                  <template #icon><IconLaunch /></template>
                  tip
                </a-button>
              </a-tooltip>
              <a-button
                v-else
                type="text"
                aria-label="在代码仓库打开对比 tip 提交"
                @click="openRepoTree"
              >
                <template #icon><IconLaunch /></template>
                tip @ {{ browseRef.slice(0, 7) }}
              </a-button>
            </div>
          </div>
        </div>

        <div class="cov-diff-toolbar">
          <a-input-search
            v-model="fileQuery"
            allow-clear
            placeholder="按路径过滤文件"
            style="max-width: 280px"
          />
          <a-radio-group v-model="fileFilter" type="button" size="medium">
            <a-radio value="uncovered">有未覆盖 {{ fileStats.withMiss }}</a-radio>
            <a-radio value="all">全部 {{ fileStats.total }}</a-radio>
            <a-radio value="covered">已全覆盖 {{ fileStats.full }}</a-radio>
          </a-radio-group>
          <div class="cov-diff-toolbar-actions">
            <a-button type="text" @click="expandMissedOnly">展开未覆盖</a-button>
            <a-button type="text" @click="collapseAll">全部收起</a-button>
            <a-tooltip v-if="copyAiDisabledReason" :content="copyAiDisabledReason">
              <a-button type="text" disabled>复制补测清单</a-button>
            </a-tooltip>
            <a-button
              v-else
              type="text"
              :loading="copyingAi"
              aria-label="复制 AI 补测清单到剪贴板"
              @click="copyAiBriefing"
            >
              复制补测清单
            </a-button>
          </div>
        </div>

        <div class="cov-diff-legend" aria-hidden="true">
          <span class="is-covered">已覆盖</span>
          <span class="is-missed">未覆盖</span>
          <span class="is-context">上下文</span>
        </div>

        <div v-if="!files.length" class="cov-diff-empty muted">
          无可展示的改动行（可能均为注释/空行，或基线无代码 diff）
        </div>
        <div v-else-if="!filteredFiles.length" class="cov-diff-empty muted">
          当前筛选下无文件
        </div>

        <div v-for="f in filteredFiles" :key="f.path" class="cov-diff-file">
          <button
            type="button"
            class="cov-diff-file-head"
            :class="{ 'has-miss': f.missCount > 0 }"
            :aria-expanded="!!expanded[f.path]"
            @click="toggleFile(f.path)"
          >
            <span class="cov-diff-file-caret" aria-hidden="true">{{ expanded[f.path] ? '▾' : '▸' }}</span>
            <span class="cov-diff-file-path" :title="f.path">
              <span v-if="pathParts(f.path).dir" class="dir">{{ pathParts(f.path).dir }}</span>
              <span class="name">{{ pathParts(f.path).name }}</span>
            </span>
            <a-tooltip content="在仓库打开此文件（对比 tip 提交）">
              <button
                v-if="sourceLinkFor(f.path).canBrowse"
                type="button"
                class="cov-diff-repo-btn"
                aria-label="在仓库打开此文件"
                @click="openSource(f.path, f.missed?.[0] || f.covered?.[0] || 0, $event)"
              >
                <IconLaunch :size="14" aria-hidden="true" />
              </button>
            </a-tooltip>
            <span class="cov-diff-file-bar" aria-hidden="true">
              <span class="cov-diff-file-bar-fill" :style="{ width: `${filePct(f)}%` }" />
            </span>
            <span class="cov-diff-file-stat">
              <span class="pct" :class="f.missCount ? 'is-bad' : 'is-ok'">{{ filePct(f) }}%</span>
              <span class="sep">·</span>
              <span class="num">{{ f.covCount }}</span>
              <span class="lbl">覆盖</span>
              <span class="sep">/</span>
              <span class="num" :class="{ 'is-miss': f.missCount }">{{ f.missCount }}</span>
              <span class="lbl" :class="{ 'is-miss': f.missCount }">未覆盖</span>
            </span>
          </button>
          <div v-if="expanded[f.path]" class="cov-diff-lines" role="list">
            <div
              v-for="(row, idx) in f.lines"
              :key="`${f.path}-${row.line}-${idx}`"
              class="cov-diff-line"
              :class="lineClass(row.status)"
              role="listitem"
            >
              <span class="cov-diff-gutter" />
              <span class="cov-diff-nr">{{ row.status === 'gap' || !row.line ? '…' : row.line }}</span>
              <code class="cov-diff-code">{{
                row.status === 'gap'
                  ? ''
                  : row.text || (row.status === 'missed' ? '（无源码，请重新跑覆盖率上报）' : '')
              }}</code>
              <a-tooltip content="在仓库打开此行">
                <button
                  v-if="row.line && sourceLinkFor(f.path, row.line).canBrowse"
                  type="button"
                  class="cov-diff-line-repo"
                  aria-label="在仓库打开此行"
                  @click="openSource(f.path, row.line)"
                >
                  <IconLaunch :size="12" aria-hidden="true" />
                </button>
              </a-tooltip>
            </div>
          </div>
        </div>

        <div class="cov-diff-actions">
          <a-tooltip v-if="copyAiDisabledReason" :content="copyAiDisabledReason">
            <a-button type="outline" disabled>复制补测清单</a-button>
          </a-tooltip>
          <a-button
            v-else
            type="outline"
            :loading="copyingAi"
            aria-label="复制 AI 补测清单到剪贴板"
            @click="copyAiBriefing"
          >
            复制补测清单
          </a-button>
          <a-button type="outline" @click="openRaw">在新标签打开这份报告</a-button>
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
.cov-diff-rate.is-muted {
  color: var(--color-text-3, #86909c);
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
.cov-diff-repo-row {
  margin-top: 6px;
}
.cov-diff-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 12px;
  margin-bottom: 10px;
  position: sticky;
  top: 0;
  z-index: 2;
  padding: 8px 0;
  background: var(--color-bg-2, #f7f8fa);
  border-bottom: 1px solid var(--color-border-2, #e5e6eb);
}
.cov-diff-toolbar-actions {
  margin-left: auto;
  display: flex;
  gap: 4px;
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
.cov-diff-legend .is-context::before {
  background: #c9cdd4;
}
.cov-diff-file {
  border: 1px solid var(--color-border-2, #e5e6eb);
  margin-bottom: 8px;
  background: #fff;
}
.cov-diff-file-head {
  display: flex;
  align-items: center;
  gap: 8px;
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
.cov-diff-file-head:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: -2px;
}
.cov-diff-file-head.has-miss {
  background: #fff7f5;
}
.cov-diff-file-caret {
  flex-shrink: 0;
  width: 12px;
  color: var(--color-text-3);
  font-size: 12px;
}
.cov-diff-file-path {
  flex: 1;
  min-width: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cov-diff-file-path .dir {
  color: var(--color-text-3, #86909c);
}
.cov-diff-file-path .name {
  color: var(--color-text-1);
  font-weight: 500;
}
.cov-diff-repo-btn {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  background: none;
  padding: 0;
  color: rgb(var(--primary-6, 114, 46, 209));
  cursor: pointer;
  opacity: 0.85;
}
.cov-diff-repo-btn:hover {
  opacity: 1;
  background: var(--color-fill-2, #f2f3f5);
}
.cov-diff-repo-btn:focus-visible {
  outline: 2px solid rgba(114, 46, 209, 0.45);
  outline-offset: 1px;
}
.cov-diff-file-bar {
  flex-shrink: 0;
  width: 56px;
  height: 6px;
  background: rgba(245, 63, 63, 0.2);
  overflow: hidden;
}
.cov-diff-file-bar-fill {
  display: block;
  height: 100%;
  background: #00b42a;
}
.cov-diff-file-stat {
  flex-shrink: 0;
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
  min-width: 148px;
  justify-content: flex-end;
}
.cov-diff-file-stat .pct {
  min-width: 2.75em;
  text-align: right;
}
.cov-diff-file-stat .pct.is-ok {
  color: #00b42a;
  font-weight: 600;
}
.cov-diff-file-stat .pct.is-bad {
  color: #f53f3f;
  font-weight: 600;
}
.cov-diff-file-stat .num {
  min-width: 1.5em;
  text-align: right;
}
.cov-diff-file-stat .is-miss {
  color: #f53f3f;
  font-weight: 600;
}
.cov-diff-file-stat .sep {
  color: var(--color-text-4);
}
.cov-diff-lines {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.55;
  border-top: 1px solid var(--color-border-2);
  overflow-x: auto;
}
.cov-diff-line {
  display: grid;
  grid-template-columns: 10px 52px minmax(0, 1fr) 28px;
  min-height: 22px;
  align-items: stretch;
}
.cov-diff-line.covered {
  background: #e8ffea;
}
.cov-diff-line.missed {
  background: #ffece8;
}
.cov-diff-line.context {
  background: #fff;
}
.cov-diff-line.gap {
  background: #fafafa;
}
.cov-diff-gutter {
  width: 10px;
}
.cov-diff-line.covered .cov-diff-gutter {
  background: #00b42a;
}
.cov-diff-line.missed .cov-diff-gutter {
  background: #f53f3f;
}
.cov-diff-line.context .cov-diff-gutter {
  background: transparent;
}
.cov-diff-nr {
  text-align: right;
  padding: 2px 10px 2px 4px;
  color: var(--color-text-3);
  border-right: 1px solid var(--color-border-2);
  font-variant-numeric: tabular-nums;
  user-select: none;
}
.cov-diff-code {
  display: block;
  margin: 0;
  padding: 2px 12px;
  white-space: pre;
  color: var(--color-text-1);
  font: inherit;
  background: transparent;
}
.cov-diff-line-repo {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  background: transparent;
  color: rgb(var(--primary-6, 114, 46, 209));
  cursor: pointer;
  padding: 0;
  opacity: 0.45;
}
.cov-diff-line:hover .cov-diff-line-repo {
  opacity: 1;
}
.cov-diff-line-repo:focus-visible {
  outline: 2px solid rgba(114, 46, 209, 0.45);
  outline-offset: 1px;
  opacity: 1;
}
.cov-diff-actions {
  margin-top: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.cov-diff-empty {
  padding: 24px 0;
  text-align: center;
}
.muted {
  color: var(--color-text-3);
}
</style>
