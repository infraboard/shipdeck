<script setup>
/**
 * SAST 问题抽屉：先看「规则修复建议」，再按 file:line 明细修；
 * 对齐镜像扫描——不能只给 high/medium 计数。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import client from '@/api/client'
import API from '@/api'
import AI_API from '@/api/ai'
import { resolveSourceLink, pickBrowseRef, buildSourceBrowseUrl, pickBrowsableRepoUrl } from '@/utils/repoBrowse'
import SourceLocLink from '@/components/SourceLocLink.vue'
import HintWithSourceLocs from '@/components/HintWithSourceLocs.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  evidenceId: { type: String, default: '' },
  /** 应用仓库地址；报告内未带 repo_url 时回退 */
  repoUrl: { type: String, default: '' },
  gitSha: { type: String, default: '' },
  gitRef: { type: String, default: '' },
  repoBranch: { type: String, default: '' },
  // servicePath 已在 resolveSourceLink / 报告路径中拼好；抽屉 props 仍传入以便覆盖率等场景
  servicePath: { type: String, default: '' },
})
const emit = defineEmits(['update:visible'])

const loading = ref(false)
const rawError = ref('')
const data = ref(null)
const query = ref('')
const sevFilter = ref('gate') // gate=CRITICAL+HIGH | all | …
const copyingAi = ref(false)

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const ruleFixes = computed(() => data.value?.rule_fixes || [])
const findings = computed(() => data.value?.findings || [])

const browseRepoUrl = computed(() => pickBrowsableRepoUrl(data.value?.repo_url, props.repoUrl))
const browseGitSha = computed(() => data.value?.git_sha || props.gitSha || '')
const browseGitRef = computed(() => data.value?.git_ref || props.gitRef || '')
const browseServicePath = computed(
  () => data.value?.repo_subpath || props.servicePath || '',
)
const browseRef = computed(() =>
  pickBrowseRef({
    gitSha: browseGitSha.value,
    gitRef: browseGitRef.value,
    repoBranch: props.repoBranch,
  }),
)
const repoTreeUrl = computed(() => {
  if (!browseRepoUrl.value || !browseRef.value) return ''
  return buildSourceBrowseUrl({
    repoUrl: browseRepoUrl.value,
    ref: browseRef.value,
    path: '',
    servicePath: browseServicePath.value,
  })
})
const browseDisabledReason = computed(() => {
  if (!browseRepoUrl.value) return '应用未配置仓库地址（repo_url）'
  if (!browseRef.value) return '制品缺少 git_sha / git_ref，无法定位提交'
  return ''
})

const sevCounts = computed(() => ({
  critical: data.value?.critical ?? 0,
  high: data.value?.high ?? 0,
  medium: data.value?.medium ?? 0,
  low: data.value?.low ?? 0,
}))

function sevMatch(sev, filter) {
  const s = String(sev || '').toUpperCase()
  if (filter === 'all') return true
  if (filter === 'gate') return s === 'CRITICAL' || s === 'HIGH'
  return s === filter
}

const filteredFixes = computed(() => {
  const q = query.value.trim().toLowerCase()
  return ruleFixes.value.filter((p) => {
    if (!sevMatch(p.severity_max, sevFilter.value)) return false
    if (!q) return true
    const blob = `${p.rule_id} ${p.fix_hint} ${p.title} ${(p.sample_files || []).join(' ')}`.toLowerCase()
    return blob.includes(q)
  })
})

const filteredFindings = computed(() => {
  const q = query.value.trim().toLowerCase()
  return findings.value.filter((f) => {
    if (!sevMatch(f.severity, sevFilter.value)) return false
    if (!q) return true
    const blob = `${f.rule_id} ${f.file} ${f.title} ${f.fix_hint} ${f.cwe}`.toLowerCase()
    return blob.includes(q)
  })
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
  query.value = ''
  sevFilter.value = 'gate'
  try {
    const text = await client.get(`/api/devops-server/v1/artifact/evidence/${id}/report`, {
      responseType: 'text',
      transformResponse: [(d) => d],
    })
    const body = typeof text === 'string' ? text : text?.data
    const parsed = parseSastReport(String(body || ''))
    if (!parsed) {
      rawError.value =
        '报告中未找到可解析的 SAST 明细（需升级 go_sast 插件并注入 environment_id 后重新扫描）'
      return
    }
    data.value = normalize(parsed)
    if (!sevCounts.value.critical && !sevCounts.value.high) {
      sevFilter.value = 'all'
    }
  } catch (e) {
    rawError.value = e?.message || '加载 SAST 报告失败'
    Message.error(rawError.value)
  } finally {
    loading.value = false
  }
}

function normalize(raw) {
  return {
    tool: raw.tool || raw.Tool || '',
    repo_url: raw.repo_url || raw.RepoURL || '',
    repo_subpath: raw.repo_subpath || raw.RepoSubPath || '',
    git_sha: raw.git_sha || raw.GitSHA || '',
    git_ref: raw.git_ref || raw.GitRef || '',
    critical: Number(raw.critical ?? raw.Critical ?? 0),
    high: Number(raw.high ?? raw.High ?? 0),
    medium: Number(raw.medium ?? raw.Medium ?? 0),
    low: Number(raw.low ?? raw.Low ?? 0),
    hint: raw.hint || raw.Hint || '',
    rule_fixes: (raw.rule_fixes || raw.RuleFixes || []).map((p) => ({
      rule_id: p.rule_id || p.RuleID || '',
      severity_max: String(p.severity_max || p.SeverityMax || '').toUpperCase(),
      count: Number(p.count ?? p.Count ?? 0),
      sample_files: p.sample_files || p.SampleFiles || [],
      fix_hint: p.fix_hint || p.FixHint || '',
      title: p.title || p.Title || '',
    })),
    findings: (raw.findings || raw.Findings || []).map((f) => ({
      severity: String(f.severity || f.Severity || '').toUpperCase(),
      confidence: f.confidence || f.Confidence || '',
      rule_id: f.rule_id || f.RuleID || '',
      title: f.title || f.Title || '',
      file: f.file || f.File || '',
      line: Number(f.line ?? f.Line ?? 0),
      column: Number(f.column ?? f.Column ?? 0),
      code: f.code || f.Code || '',
      cwe: f.cwe || f.CWE || '',
      cwe_url: f.cwe_url || f.CWEURL || '',
      fix_hint: f.fix_hint || f.FixHint || '',
    })),
  }
}

function parseSastReport(text) {
  const script = text.match(/<script[^>]*id=["']sast-findings-data["'][^>]*>([\s\S]*?)<\/script>/i)
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      /* fallthrough */
    }
  }
  try {
    const j = JSON.parse(text)
    if (j && (j.findings || j.Findings || j.rule_fixes)) return j
  } catch {
    /* fallthrough */
  }
  return null
}

function sevClass(sev) {
  const s = String(sev || '').toUpperCase()
  if (s === 'CRITICAL') return 'is-crit'
  if (s === 'HIGH') return 'is-high'
  if (s === 'MEDIUM') return 'is-med'
  return 'is-low'
}

function locLabel(f) {
  if (!f?.file) return '—'
  const link = resolveSourceLink({
    repoUrl: browseRepoUrl.value,
    gitSha: browseGitSha.value,
    gitRef: browseGitRef.value,
    repoBranch: props.repoBranch,
    path: f.file,
    line: f.line,
    servicePath: browseServicePath.value,
  })
  return link.relPath
    ? f.line > 0
      ? `${link.relPath}:${f.line}`
      : link.relPath
    : f.line > 0
      ? `${f.file}:${f.line}`
      : f.file
}

function sourceLinkFor(path, line) {
  return resolveSourceLink({
    repoUrl: browseRepoUrl.value,
    gitSha: browseGitSha.value,
    gitRef: browseGitRef.value,
    repoBranch: props.repoBranch,
    path,
    line,
    // 报告内路径若已含 demo-gateway/ 前缀，joinServicePath 不会重复拼
    servicePath: browseServicePath.value,
  })
}

function openSource(path, line) {
  const link = sourceLinkFor(path, line)
  if (!link.url) {
    Message.warning(browseDisabledReason.value || '无法生成仓库链接')
    return
  }
  window.open(link.url, '_blank', 'noopener,noreferrer')
}

function openRepoTree() {
  if (!repoTreeUrl.value) {
    Message.warning(browseDisabledReason.value || '无法打开仓库')
    return
  }
  window.open(repoTreeUrl.value, '_blank', 'noopener,noreferrer')
}

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId), '_blank', 'noopener,noreferrer')
}

function openCwe(url) {
  if (!url) return
  window.open(url, '_blank', 'noopener,noreferrer')
}

function formatBriefing(out) {
  const lines = [
    '# SAST 修复清单',
    '',
    `- evidence_id: \`${props.evidenceId}\``,
    `- tool: \`${out?.tool || data.value?.tool || 'gosec'}\``,
    `- critical=${out?.critical ?? sevCounts.value.critical} high=${out?.high ?? sevCounts.value.high} medium=${out?.medium ?? sevCounts.value.medium} low=${out?.low ?? sevCounts.value.low}`,
    '',
    '请按 rule_fixes 优先修高频规则，再按 findings 的 file:line 验收。',
    '禁止编造未列出的规则或行号。改完后重跑 go_sast，在制品页「查看 SAST 明细」验收。',
    '',
    '## 规则修复建议',
    '',
  ]
  const fixes = out?.rule_fixes?.length ? out.rule_fixes : filteredFixes.value
  if (!fixes.length) lines.push('（无）')
  for (const p of fixes) {
    lines.push(`- **${p.rule_id || '?'}** [${p.severity_max}] ×${p.count || 0}`)
    if (p.fix_hint) lines.push(`  - ${p.fix_hint}`)
    const files = p.sample_files || []
    if (files.length) lines.push(`  - files: ${files.slice(0, 5).join(', ')}`)
  }
  lines.push('', '## 问题明细（Top）', '')
  const list = out?.findings?.length ? out.findings : filteredFindings.value.slice(0, 40)
  for (const f of list) {
    lines.push(`- ${f.severity} \`${f.rule_id}\` · ${locLabel(f)}`)
    if (f.fix_hint) lines.push(`  - ${f.fix_hint}`)
  }
  return lines.join('\n').trim() + '\n'
}

const copyAiDisabledReason = computed(() => {
  if (!props.evidenceId) return '缺少 evidence_id'
  if (loading.value) return '报告加载中…'
  if (rawError.value) return '报告未解析成功'
  if (!findings.value.length && !ruleFixes.value.length) return '当前无 SAST 明细可导出'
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
    try {
      const out = await AI_API.SastFindings({
        evidence_id: props.evidenceId,
        severities:
          sevFilter.value === 'gate'
            ? 'CRITICAL,HIGH'
            : sevFilter.value === 'all'
              ? ''
              : sevFilter.value,
        limit: 80,
        max_rule_fixes: 40,
      })
      if (out?.has_report === false) {
        text = formatBriefing(data.value)
      } else {
        text = formatBriefing(out)
      }
    } catch {
      text = formatBriefing(data.value)
    }
    await navigator.clipboard.writeText(text)
    Message.success('已复制修复清单，可粘贴给 AI / Cursor')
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
    :width="960"
    unmount-on-close
    :footer="false"
    class="sast-drawer"
    @cancel="close"
  >
    <template #title>
      <div class="sast-title">
        <span>SAST 问题明细</span>
        <span class="sast-title-sub">先按规则修，再按 file:line 验收</span>
      </div>
    </template>

    <a-spin :loading="loading" class="sast-spin">
      <a-alert v-if="rawError" type="warning" :content="rawError" class="sast-alert" />

      <template v-else-if="data">
        <div class="sast-hero">
          <div class="sast-cards">
            <div class="sast-card is-crit">
              <span>严重</span>
              <b>{{ sevCounts.critical }}</b>
            </div>
            <div class="sast-card is-high">
              <span>高危</span>
              <b>{{ sevCounts.high }}</b>
            </div>
            <div class="sast-card">
              <span>中危</span>
              <b>{{ sevCounts.medium }}</b>
            </div>
            <div class="sast-card">
              <span>低危</span>
              <b>{{ sevCounts.low }}</b>
            </div>
          </div>
          <div class="sast-hero-meta">
            <div class="sast-hero-label">扫描工具</div>
            <code class="sast-tool">{{ data.tool || '—' }}</code>
            <div class="sast-repo-row">
              <a-tooltip v-if="browseDisabledReason" :content="browseDisabledReason">
                <a-button type="text" size="mini" disabled>在仓库打开</a-button>
              </a-tooltip>
              <a-button
                v-else
                type="text"
                size="mini"
                aria-label="在代码仓库打开该提交"
                @click="openRepoTree"
              >
                在仓库打开 @ {{ browseRef.slice(0, 7) }}
              </a-button>
            </div>
            <p v-if="data.hint" class="sast-hint">{{ data.hint }}</p>
          </div>
        </div>

        <div class="sast-toolbar">
          <a-input-search
            v-model="query"
            allow-clear
            placeholder="搜规则 / 文件 / 修复建议"
            style="max-width: 280px"
          />
          <a-radio-group v-model="sevFilter" type="button" size="medium">
            <a-radio value="gate">门禁相关 {{ sevCounts.critical + sevCounts.high }}</a-radio>
            <a-radio value="all">全部</a-radio>
            <a-radio value="HIGH">高危 {{ sevCounts.high }}</a-radio>
            <a-radio value="MEDIUM">中危 {{ sevCounts.medium }}</a-radio>
          </a-radio-group>
          <div class="sast-toolbar-actions">
            <a-tooltip v-if="copyAiDisabledReason" :content="copyAiDisabledReason">
              <a-button type="text" disabled>复制修复清单</a-button>
            </a-tooltip>
            <a-button
              v-else
              type="text"
              :loading="copyingAi"
              aria-label="复制 AI 修复清单到剪贴板"
              @click="copyAiBriefing"
            >
              复制修复清单
            </a-button>
          </div>
        </div>

        <h3 class="sast-h">规则修复建议（先修这些）</h3>
        <div v-if="!filteredFixes.length" class="sast-empty muted">当前筛选下无规则建议</div>
        <div v-else class="sast-fix-list">
          <div v-for="(p, idx) in filteredFixes" :key="`${p.rule_id}-${idx}`" class="sast-fix-row">
            <span class="sev" :class="sevClass(p.severity_max)">{{ p.severity_max || '?' }}</span>
            <div class="sast-fix-main">
              <div class="sast-fix-top">
                <code>{{ p.rule_id || '—' }}</code>
                <span class="muted">×{{ p.count || 0 }}</span>
                <span v-if="p.sample_files?.length" class="muted files">
                  <template v-for="(sf, si) in p.sample_files.slice(0, 3)" :key="`${sf}-${si}`">
                    <SourceLocLink
                      :path="sf"
                      :repo-url="browseRepoUrl"
                      :git-sha="browseGitSha"
                      :git-ref="browseGitRef"
                      :repo-branch="repoBranch"
                      :service-path="browseServicePath"
                      :disabled-reason="browseDisabledReason"
                    />
                    <template v-if="si < Math.min(2, p.sample_files.length - 1)">, </template>
                  </template>
                  <template v-if="p.sample_files.length > 3"> …</template>
                </span>
              </div>
              <div class="sast-fix-hint">
                <HintWithSourceLocs
                  :text="p.fix_hint"
                  :known-path="p.sample_files?.[0] || ''"
                  :repo-url="browseRepoUrl"
                  :git-sha="browseGitSha"
                  :git-ref="browseGitRef"
                  :repo-branch="repoBranch"
                  :service-path="browseServicePath"
                  :disabled-reason="browseDisabledReason"
                />
              </div>
            </div>
          </div>
        </div>

        <h3 class="sast-h">问题清单</h3>
        <div v-if="!filteredFindings.length" class="sast-empty muted">当前筛选下无问题</div>
        <div v-else class="sast-find-list">
          <div
            v-for="(f, idx) in filteredFindings"
            :key="`${f.rule_id}-${f.file}-${f.line}-${idx}`"
            class="sast-find-row"
          >
            <span class="sev" :class="sevClass(f.severity)">{{ f.severity }}</span>
            <div class="sast-find-main">
              <div class="sast-find-top">
                <code>{{ f.rule_id }}</code>
                <SourceLocLink
                  :path="f.file"
                  :line="f.line"
                  :repo-url="browseRepoUrl"
                  :git-sha="browseGitSha"
                  :git-ref="browseGitRef"
                  :repo-branch="repoBranch"
                  :service-path="browseServicePath"
                  :disabled-reason="browseDisabledReason"
                />
                <button
                  v-if="f.cwe_url"
                  type="button"
                  class="cwe-link"
                  @click="openCwe(f.cwe_url)"
                >
                  CWE-{{ f.cwe }}
                </button>
                <span v-else-if="f.cwe" class="muted">CWE-{{ f.cwe }}</span>
              </div>
              <div v-if="f.title" class="sast-find-title">{{ f.title }}</div>
              <div class="sast-fix-hint">
                <HintWithSourceLocs
                  :text="f.fix_hint"
                  :known-path="f.file"
                  :known-line="f.line"
                  :repo-url="browseRepoUrl"
                  :git-sha="browseGitSha"
                  :git-ref="browseGitRef"
                  :repo-branch="repoBranch"
                  :service-path="browseServicePath"
                  :disabled-reason="browseDisabledReason"
                />
              </div>
              <pre v-if="f.code" class="sast-code">{{ f.code }}</pre>
            </div>
          </div>
        </div>

        <div class="sast-actions">
          <a-tooltip v-if="copyAiDisabledReason" :content="copyAiDisabledReason">
            <a-button type="outline" disabled>复制修复清单</a-button>
          </a-tooltip>
          <a-button
            v-else
            type="outline"
            :loading="copyingAi"
            aria-label="复制 AI 修复清单到剪贴板"
            @click="copyAiBriefing"
          >
            复制修复清单
          </a-button>
          <a-button type="outline" @click="openRaw">在新标签打开完整报告</a-button>
        </div>
      </template>
    </a-spin>
  </a-drawer>
</template>

<style scoped>
.sast-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.sast-title-sub {
  font-size: 12px;
  font-weight: 400;
  color: var(--color-text-3);
}
.sast-spin {
  display: block;
  min-height: 160px;
  width: 100%;
}
.sast-alert {
  margin-bottom: 12px;
}
.sast-hero {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  flex-wrap: wrap;
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  margin-bottom: 12px;
}
.sast-cards {
  display: flex;
  gap: 8px;
}
.sast-card {
  min-width: 64px;
  padding: 8px 10px;
  border: 1px solid var(--color-border-2);
  background: #fafafa;
}
.sast-card span {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
}
.sast-card b {
  font-size: 22px;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}
.sast-card.is-crit b {
  color: #f53f3f;
}
.sast-card.is-high b {
  color: #ff7d00;
}
.sast-hero-meta {
  flex: 1;
  min-width: 200px;
}
.sast-hero-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}
.sast-tool {
  font-size: 13px;
}
.sast-repo-row {
  margin-top: 6px;
}
.sast-hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.sast-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 12px;
  margin-bottom: 12px;
  position: sticky;
  top: 0;
  z-index: 2;
  padding: 8px 0;
  background: var(--color-bg-2, #f7f8fa);
  border-bottom: 1px solid var(--color-border-2);
}
.sast-toolbar-actions {
  margin-left: auto;
}
.sast-h {
  margin: 16px 0 8px;
  font-size: 14px;
  font-weight: 600;
}
.sast-fix-list,
.sast-find-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sast-fix-row,
.sast-find-row {
  display: flex;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}
.sev {
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 700;
  min-width: 64px;
  text-align: center;
  padding: 2px 0;
  align-self: flex-start;
}
.sev.is-crit {
  color: #f53f3f;
  background: #ffece8;
}
.sev.is-high {
  color: #ff7d00;
  background: #fff7e8;
}
.sev.is-med {
  color: #d25f00;
  background: #fffce8;
}
.sev.is-low {
  color: #86909c;
  background: #f2f3f5;
}
.sast-fix-main,
.sast-find-main {
  flex: 1;
  min-width: 0;
}
.sast-fix-top,
.sast-find-top {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px 12px;
  font-size: 13px;
}
.loc {
  color: var(--color-text-2);
}
.src-link {
  border: 0;
  background: none;
  padding: 0;
  color: #722ed1;
  cursor: pointer;
  font: inherit;
  font-family: ui-monospace, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  text-align: left;
}
.src-link:hover {
  text-decoration: underline;
}
.src-link:focus-visible {
  outline: 2px solid rgba(114, 46, 209, 0.45);
  outline-offset: 2px;
}
.sast-fix-hint {
  margin-top: 4px;
  font-size: 13px;
  color: var(--color-text-1);
}
.sast-find-title {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-2);
}
.sast-code {
  margin: 6px 0 0;
  padding: 8px 10px;
  background: #f7f8fa;
  border: 1px solid var(--color-border-2);
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 96px;
  overflow: auto;
}
.cwe-link {
  border: 0;
  background: none;
  padding: 0;
  color: #722ed1;
  cursor: pointer;
  font: inherit;
  font-size: 12px;
}
.cwe-link:hover {
  text-decoration: underline;
}
.sast-empty {
  padding: 12px 0;
}
.muted {
  color: var(--color-text-3);
}
.sast-actions {
  margin-top: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
