<script setup>
/**
 * SCA 依赖漏洞抽屉：先看「模块升级建议」，再按 OSV / 调用点修；
 * 支持跳转仓库源码（有 file:line 时）。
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
  repoUrl: { type: String, default: '' },
  gitSha: { type: String, default: '' },
  gitRef: { type: String, default: '' },
  repoBranch: { type: String, default: '' },
  servicePath: { type: String, default: '' },
})
const emit = defineEmits(['update:visible'])

const loading = ref(false)
const rawError = ref('')
const data = ref(null)
const query = ref('')
const sevFilter = ref('gate')
const copyingAi = ref(false)

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const moduleFixes = computed(() => data.value?.module_fixes || [])
const findings = computed(() => data.value?.findings || [])

const browseRepoUrl = computed(() => pickBrowsableRepoUrl(data.value?.repo_url, props.repoUrl))
const browseGitSha = computed(() => data.value?.git_sha || props.gitSha || '')
const browseGitRef = computed(() => data.value?.git_ref || props.gitRef || '')
const browseServicePath = computed(() => data.value?.repo_subpath || props.servicePath || '')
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
  return moduleFixes.value.filter((p) => {
    if (!sevMatch(p.severity_max, sevFilter.value)) return false
    if (!q) return true
    const blob = `${p.module} ${p.fix_hint} ${(p.osv_ids || []).join(' ')}`.toLowerCase()
    return blob.includes(q)
  })
})

const filteredFindings = computed(() => {
  const q = query.value.trim().toLowerCase()
  return findings.value.filter((f) => {
    if (!sevMatch(f.severity, sevFilter.value)) return false
    if (!q) return true
    const blob = `${f.osv_id} ${f.module} ${f.title} ${f.fix_hint} ${f.file} ${(f.cve_ids || []).join(' ')}`.toLowerCase()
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
    const parsed = parseScaReport(String(body || ''))
    if (!parsed) {
      rawError.value =
        '报告中未找到可解析的 SCA 明细（需升级 go_sca 插件并注入 environment_id 后重新扫描）'
      return
    }
    data.value = normalize(parsed)
    if (!sevCounts.value.critical && !sevCounts.value.high) {
      sevFilter.value = 'all'
    }
  } catch (e) {
    rawError.value = e?.message || '加载 SCA 报告失败'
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
    module_fixes: (raw.module_fixes || raw.ModuleFixes || []).map((p) => ({
      module: p.module || p.Module || '',
      installed_version: p.installed_version || p.InstalledVersion || '',
      fixed_version: p.fixed_version || p.FixedVersion || '',
      severity_max: String(p.severity_max || p.SeverityMax || '').toUpperCase(),
      vuln_count: Number(p.vuln_count ?? p.VulnCount ?? 0),
      osv_ids: p.osv_ids || p.OSVIDs || [],
      fix_hint: p.fix_hint || p.FixHint || '',
    })),
    findings: (raw.findings || raw.Findings || []).map((f) => ({
      severity: String(f.severity || f.Severity || '').toUpperCase(),
      osv_id: f.osv_id || f.OSVID || '',
      cve_ids: f.cve_ids || f.CVEIDs || [],
      title: f.title || f.Title || '',
      module: f.module || f.Module || '',
      installed_version: f.installed_version || f.InstalledVersion || '',
      fixed_version: f.fixed_version || f.FixedVersion || '',
      package: f.package || f.Package || '',
      file: f.file || f.File || '',
      line: Number(f.line ?? f.Line ?? 0),
      primary_url: f.primary_url || f.PrimaryURL || '',
      fix_hint: f.fix_hint || f.FixHint || '',
    })),
  }
}

function parseScaReport(text) {
  const script = text.match(/<script[^>]*id=["']sca-findings-data["'][^>]*>([\s\S]*?)<\/script>/i)
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      /* fallthrough */
    }
  }
  try {
    const j = JSON.parse(text)
    if (j && (j.findings || j.Findings || j.module_fixes)) return j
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

function sourceLinkFor(path, line) {
  return resolveSourceLink({
    repoUrl: browseRepoUrl.value,
    gitSha: browseGitSha.value,
    gitRef: browseGitRef.value,
    repoBranch: props.repoBranch,
    path,
    line,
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

function openUrl(url) {
  if (!url) return
  window.open(url, '_blank', 'noopener,noreferrer')
}

function locLabel(f) {
  if (!f?.file) return ''
  const link = sourceLinkFor(f.file, f.line)
  return f.line > 0 ? `${link.relPath || f.file}:${f.line}` : link.relPath || f.file
}

function formatBriefing(out) {
  const lines = [
    '# SCA 依赖修复清单',
    '',
    `- evidence_id: \`${props.evidenceId}\``,
    `- tool: \`${out?.tool || data.value?.tool || 'govulncheck'}\``,
    `- critical=${out?.critical ?? sevCounts.value.critical} high=${out?.high ?? sevCounts.value.high} medium=${out?.medium ?? sevCounts.value.medium} low=${out?.low ?? sevCounts.value.low}`,
    '',
    '请按 module_fixes 优先升级依赖；有 FixedVersion 先升，无则评估缓解或换包。',
    '禁止编造未列出的 OSV。改完后重跑 go_sca，在制品页「查看 SCA 明细」验收。',
    '',
    '## 模块升级建议',
    '',
  ]
  const fixes = out?.module_fixes?.length ? out.module_fixes : filteredFixes.value
  if (!fixes.length) lines.push('（无）')
  for (const p of fixes) {
    lines.push(
      `- **${p.module || '?'}** [${p.severity_max}] ${p.installed_version || '—'} → ${p.fixed_version || '（无修复版本）'} · ${p.vuln_count || 0} 个漏洞`,
    )
    if (p.fix_hint) lines.push(`  - ${p.fix_hint}`)
    const ids = p.osv_ids || []
    if (ids.length) lines.push(`  - OSVs: ${ids.slice(0, 8).join(', ')}`)
  }
  lines.push('', '## 漏洞明细（Top）', '')
  const list = out?.findings?.length ? out.findings : filteredFindings.value.slice(0, 40)
  for (const f of list) {
    lines.push(
      `- ${f.severity} \`${f.osv_id}\` · ${f.module} ${f.installed_version || ''} → ${f.fixed_version || '无修复'}`,
    )
    if (f.file) lines.push(`  - call site: ${locLabel(f)}`)
    if (f.fix_hint) lines.push(`  - ${f.fix_hint}`)
  }
  return lines.join('\n').trim() + '\n'
}

const copyAiDisabledReason = computed(() => {
  if (!props.evidenceId) return '缺少 evidence_id'
  if (loading.value) return '报告加载中…'
  if (rawError.value) return '报告未解析成功'
  if (!findings.value.length && !moduleFixes.value.length) return '当前无漏洞明细可导出'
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
      const out = await AI_API.ScaFindings({
        evidence_id: props.evidenceId,
        severities:
          sevFilter.value === 'gate'
            ? 'CRITICAL,HIGH'
            : sevFilter.value === 'all'
              ? ''
              : sevFilter.value,
        limit: 80,
        max_module_fixes: 40,
      })
      text = out?.has_report === false ? formatBriefing(data.value) : formatBriefing(out)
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
    class="sca-drawer"
    @cancel="close"
  >
    <template #title>
      <div class="sca-title">
        <span>SCA 依赖漏洞明细</span>
        <span class="sca-title-sub">先按模块升级，再按 OSV / 调用点验收</span>
      </div>
    </template>

    <a-spin :loading="loading" class="sca-spin">
      <a-alert v-if="rawError" type="warning" :content="rawError" class="sca-alert" />

      <template v-else-if="data">
        <div class="sca-hero">
          <div class="sca-cards">
            <div class="sca-card is-crit"><span>严重</span><b>{{ sevCounts.critical }}</b></div>
            <div class="sca-card is-high"><span>高危</span><b>{{ sevCounts.high }}</b></div>
            <div class="sca-card"><span>中危</span><b>{{ sevCounts.medium }}</b></div>
            <div class="sca-card"><span>低危</span><b>{{ sevCounts.low }}</b></div>
          </div>
          <div class="sca-hero-meta">
            <div class="sca-hero-label">扫描工具</div>
            <code class="sca-tool">{{ data.tool || '—' }}</code>
            <div class="sca-repo-row">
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
            <p v-if="data.hint" class="sca-hint">{{ data.hint }}</p>
          </div>
        </div>

        <div class="sca-toolbar">
          <a-input-search
            v-model="query"
            allow-clear
            placeholder="搜 OSV / 模块 / 修复建议"
            style="max-width: 280px"
          />
          <a-radio-group v-model="sevFilter" type="button" size="medium">
            <a-radio value="gate">门禁相关 {{ sevCounts.critical + sevCounts.high }}</a-radio>
            <a-radio value="all">全部</a-radio>
            <a-radio value="CRITICAL">严重 {{ sevCounts.critical }}</a-radio>
            <a-radio value="HIGH">高危 {{ sevCounts.high }}</a-radio>
          </a-radio-group>
          <div class="sca-toolbar-actions">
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

        <h3 class="sca-h">模块升级建议（先修这些）</h3>
        <div v-if="!filteredFixes.length" class="sca-empty muted">当前筛选下无模块建议</div>
        <div v-else class="sca-fix-list">
          <div v-for="(p, idx) in filteredFixes" :key="`${p.module}-${idx}`" class="sca-fix-row">
            <span class="sev" :class="sevClass(p.severity_max)">{{ p.severity_max || '?' }}</span>
            <div class="sca-fix-main">
              <div class="sca-fix-top">
                <code>{{ p.module || '—' }}</code>
                <span class="ver">
                  {{ p.installed_version || '—' }}
                  <span class="arrow">→</span>
                  <strong :class="{ 'is-miss': !p.fixed_version }">{{
                    p.fixed_version || '无修复版本'
                  }}</strong>
                </span>
                <span class="muted">{{ p.vuln_count || 0 }} 个漏洞</span>
              </div>
              <div class="sca-fix-hint">
                <HintWithSourceLocs
                  :text="p.fix_hint"
                  :repo-url="browseRepoUrl"
                  :git-sha="browseGitSha"
                  :git-ref="browseGitRef"
                  :repo-branch="repoBranch"
                  :service-path="browseServicePath"
                  :disabled-reason="browseDisabledReason"
                />
              </div>
              <div v-if="p.osv_ids?.length" class="muted sca-osvs">
                {{ p.osv_ids.slice(0, 6).join(' · ') }}
                <template v-if="p.osv_ids.length > 6"> …</template>
              </div>
            </div>
          </div>
        </div>

        <h3 class="sca-h">漏洞清单</h3>
        <div v-if="!filteredFindings.length" class="sca-empty muted">当前筛选下无漏洞</div>
        <div v-else class="sca-find-list">
          <div
            v-for="(f, idx) in filteredFindings"
            :key="`${f.osv_id}-${f.module}-${idx}`"
            class="sca-find-row"
          >
            <span class="sev" :class="sevClass(f.severity)">{{ f.severity }}</span>
            <div class="sca-find-main">
              <div class="sca-find-top">
                <button
                  v-if="f.primary_url"
                  type="button"
                  class="osv-link"
                  @click="openUrl(f.primary_url)"
                >
                  {{ f.osv_id }}
                </button>
                <code v-else>{{ f.osv_id }}</code>
                <span class="pkg"><code>{{ f.module }}</code></span>
                <span class="ver">
                  {{ f.installed_version || '—' }} →
                  <strong :class="{ 'is-miss': !f.fixed_version }">{{
                    f.fixed_version || '无修复'
                  }}</strong>
                </span>
              </div>
              <div v-if="f.title" class="sca-find-title">{{ f.title }}</div>
              <div v-if="f.file" class="sca-loc-row">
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
              </div>
              <div class="sca-fix-hint">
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
            </div>
          </div>
        </div>

        <div class="sca-actions">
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
.sca-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.sca-title-sub {
  font-size: 12px;
  font-weight: 400;
  color: var(--color-text-3);
}
.sca-spin {
  display: block;
  min-height: 160px;
  width: 100%;
}
.sca-alert {
  margin-bottom: 12px;
}
.sca-hero {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  flex-wrap: wrap;
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  margin-bottom: 12px;
}
.sca-cards {
  display: flex;
  gap: 8px;
}
.sca-card {
  min-width: 64px;
  padding: 8px 10px;
  border: 1px solid var(--color-border-2);
  background: #fafafa;
}
.sca-card span {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
}
.sca-card b {
  font-size: 22px;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}
.sca-card.is-crit b {
  color: #f53f3f;
}
.sca-card.is-high b {
  color: #ff7d00;
}
.sca-hero-meta {
  flex: 1;
  min-width: 200px;
}
.sca-hero-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}
.sca-tool {
  font-size: 13px;
}
.sca-repo-row {
  margin-top: 6px;
}
.sca-hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.sca-toolbar {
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
.sca-toolbar-actions {
  margin-left: auto;
}
.sca-h {
  margin: 16px 0 8px;
  font-size: 14px;
  font-weight: 600;
}
.sca-fix-list,
.sca-find-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sca-fix-row,
.sca-find-row {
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
.sca-fix-main,
.sca-find-main {
  flex: 1;
  min-width: 0;
}
.sca-fix-top,
.sca-find-top {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px 12px;
  font-size: 13px;
}
.ver {
  font-variant-numeric: tabular-nums;
  font-size: 12px;
  color: var(--color-text-2);
}
.arrow {
  margin: 0 4px;
  color: var(--color-text-3);
}
.is-miss {
  color: #f53f3f;
}
.sca-fix-hint {
  margin-top: 4px;
  font-size: 13px;
  color: var(--color-text-1);
}
.sca-find-title,
.sca-osvs {
  margin-top: 2px;
  font-size: 12px;
}
.sca-loc-row {
  margin-top: 4px;
}
.osv-link,
.src-link {
  border: 0;
  background: none;
  padding: 0;
  color: #722ed1;
  cursor: pointer;
  font: inherit;
  font-family: ui-monospace, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
}
.osv-link:hover,
.src-link:hover {
  text-decoration: underline;
}
.osv-link:focus-visible,
.src-link:focus-visible {
  outline: 2px solid rgba(114, 46, 209, 0.45);
  outline-offset: 2px;
}
.sca-empty {
  padding: 12px 0;
}
.muted {
  color: var(--color-text-3);
}
.sca-actions {
  margin-top: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
