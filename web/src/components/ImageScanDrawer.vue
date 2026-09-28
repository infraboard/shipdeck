<script setup>
/**
 * 镜像扫描漏洞抽屉：先看「包升级建议」，再按 CVE 明细修；
 * 对齐「不能只给数字」——每条带当前版本 → 修复版本 / 无修复时的换基镜像提示。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import client from '@/api/client'
import API from '@/api'
import AI_API from '@/api/ai'

const props = defineProps({
  visible: { type: Boolean, default: false },
  evidenceId: { type: String, default: '' },
})
const emit = defineEmits(['update:visible'])

const loading = ref(false)
const rawError = ref('')
const data = ref(null)
const query = ref('')
const sevFilter = ref('gate') // gate=CRITICAL+HIGH | all | CRITICAL | HIGH | MEDIUM | LOW
const copyingAi = ref(false)

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const packageFixes = computed(() => data.value?.package_fixes || [])
const findings = computed(() => data.value?.findings || [])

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
  return packageFixes.value.filter((p) => {
    if (!sevMatch(p.severity_max, sevFilter.value)) return false
    if (!q) return true
    const blob = `${p.pkg_name} ${p.fix_hint} ${(p.vulnerability_ids || []).join(' ')}`.toLowerCase()
    return blob.includes(q)
  })
})

const filteredFindings = computed(() => {
  const q = query.value.trim().toLowerCase()
  return findings.value.filter((f) => {
    if (!sevMatch(f.severity, sevFilter.value)) return false
    if (!q) return true
    const blob = `${f.vulnerability_id} ${f.pkg_name} ${f.title} ${f.fix_hint}`.toLowerCase()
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
    const parsed = parseImageScanReport(String(body || ''))
    if (!parsed) {
      rawError.value =
        '报告中未找到可解析的漏洞明细（需升级 image_scan 插件并注入 environment_id 后重新扫描）'
      return
    }
    data.value = normalize(parsed)
    if (!sevCounts.value.critical && !sevCounts.value.high) {
      sevFilter.value = 'all'
    }
  } catch (e) {
    rawError.value = e?.message || '加载镜像扫描报告失败'
    Message.error(rawError.value)
  } finally {
    loading.value = false
  }
}

function normalize(raw) {
  return {
    target_image: raw.target_image || raw.TargetImage || '',
    critical: Number(raw.critical ?? raw.Critical ?? 0),
    high: Number(raw.high ?? raw.High ?? 0),
    medium: Number(raw.medium ?? raw.Medium ?? 0),
    low: Number(raw.low ?? raw.Low ?? 0),
    hint: raw.hint || raw.Hint || '',
    package_fixes: (raw.package_fixes || raw.PackageFixes || []).map((p) => ({
      pkg_name: p.pkg_name || p.PkgName || '',
      installed_version: p.installed_version || p.InstalledVersion || '',
      fixed_version: p.fixed_version || p.FixedVersion || '',
      severity_max: String(p.severity_max || p.SeverityMax || '').toUpperCase(),
      vuln_count: Number(p.vuln_count ?? p.VulnCount ?? 0),
      vulnerability_ids: p.vulnerability_ids || p.VulnerabilityIDs || [],
      fix_hint: p.fix_hint || p.FixHint || '',
    })),
    findings: (raw.findings || raw.Findings || []).map((f) => ({
      severity: String(f.severity || f.Severity || '').toUpperCase(),
      vulnerability_id: f.vulnerability_id || f.VulnerabilityID || '',
      title: f.title || f.Title || '',
      pkg_name: f.pkg_name || f.PkgName || '',
      installed_version: f.installed_version || f.InstalledVersion || '',
      fixed_version: f.fixed_version || f.FixedVersion || '',
      primary_url: f.primary_url || f.PrimaryURL || '',
      fix_hint: f.fix_hint || f.FixHint || '',
    })),
  }
}

function parseImageScanReport(text) {
  const script = text.match(/<script[^>]*id=["']image-scan-data["'][^>]*>([\s\S]*?)<\/script>/i)
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      /* fallthrough */
    }
  }
  try {
    const j = JSON.parse(text)
    if (j && (j.findings || j.Findings || j.package_fixes)) return j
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

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId), '_blank', 'noopener,noreferrer')
}

function openCve(url) {
  if (!url) return
  window.open(url, '_blank', 'noopener,noreferrer')
}

function formatBriefing(out) {
  const lines = [
    '# 镜像扫描修复清单',
    '',
    `- evidence_id: \`${props.evidenceId}\``,
    `- target_image: \`${out?.target_image || data.value?.target_image || ''}\``,
    `- critical=${out?.critical ?? sevCounts.value.critical} high=${out?.high ?? sevCounts.value.high} medium=${out?.medium ?? sevCounts.value.medium} low=${out?.low ?? sevCounts.value.low}`,
    '',
    '请按 package_fixes 优先升级包并重建镜像；无 FixedVersion 时换更安全基础镜像或去掉该包。',
    '禁止编造未列出的 CVE。改完后重跑 image_scan，在制品页「查看漏洞明细」验收。',
    '',
    '## 包升级建议',
    '',
  ]
  const fixes = out?.package_fixes?.length ? out.package_fixes : filteredFixes.value
  if (!fixes.length) lines.push('（无）')
  for (const p of fixes) {
    lines.push(
      `- **${p.pkg_name || '?'}** [${p.severity_max}] ${p.installed_version || '—'} → ${p.fixed_version || '（无修复版本）'} · ${p.vuln_count || 0} 个漏洞`,
    )
    if (p.fix_hint) lines.push(`  - ${p.fix_hint}`)
    const ids = p.vulnerability_ids || []
    if (ids.length) lines.push(`  - CVEs: ${ids.slice(0, 8).join(', ')}`)
  }
  lines.push('', '## 漏洞明细（Top）', '')
  const list = out?.findings?.length ? out.findings : filteredFindings.value.slice(0, 40)
  for (const f of list) {
    lines.push(
      `- ${f.severity} \`${f.vulnerability_id}\` · ${f.pkg_name} ${f.installed_version || ''} → ${f.fixed_version || '无修复'}`,
    )
    if (f.fix_hint) lines.push(`  - ${f.fix_hint}`)
  }
  return lines.join('\n').trim() + '\n'
}

const copyAiDisabledReason = computed(() => {
  if (!props.evidenceId) return '缺少 evidence_id'
  if (loading.value) return '报告加载中…'
  if (rawError.value) return '报告未解析成功'
  if (!findings.value.length && !packageFixes.value.length) return '当前无漏洞明细可导出'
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
      const out = await AI_API.ImageFindings({
        evidence_id: props.evidenceId,
        severities: sevFilter.value === 'gate' ? 'CRITICAL,HIGH' : sevFilter.value === 'all' ? '' : sevFilter.value,
        limit: 80,
        max_package_fixes: 40,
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
    class="img-scan-drawer"
    @cancel="close"
  >
    <template #title>
      <div class="img-scan-title">
        <span>镜像漏洞明细</span>
        <span class="img-scan-title-sub">先看包升级建议，再按 CVE 修；每条带当前 → 修复版本</span>
      </div>
    </template>

    <a-spin :loading="loading" class="img-scan-spin">
      <a-alert v-if="rawError" type="warning" :content="rawError" class="img-scan-alert" />

      <template v-else-if="data">
        <div class="img-scan-hero">
          <div class="img-scan-cards">
            <div class="img-scan-card is-crit">
              <span>严重</span>
              <b>{{ sevCounts.critical }}</b>
            </div>
            <div class="img-scan-card is-high">
              <span>高危</span>
              <b>{{ sevCounts.high }}</b>
            </div>
            <div class="img-scan-card">
              <span>中危</span>
              <b>{{ sevCounts.medium }}</b>
            </div>
            <div class="img-scan-card">
              <span>低危</span>
              <b>{{ sevCounts.low }}</b>
            </div>
          </div>
          <div class="img-scan-hero-meta">
            <div class="img-scan-hero-label">扫描目标</div>
            <code class="img-scan-image">{{ data.target_image || '—' }}</code>
            <p v-if="data.hint" class="img-scan-hint">{{ data.hint }}</p>
          </div>
        </div>

        <div class="img-scan-toolbar">
          <a-input-search
            v-model="query"
            allow-clear
            placeholder="搜 CVE / 包名 / 修复建议"
            style="max-width: 280px"
          />
          <a-radio-group v-model="sevFilter" type="button" size="medium">
            <a-radio value="gate">门禁相关 {{ sevCounts.critical + sevCounts.high }}</a-radio>
            <a-radio value="all">全部</a-radio>
            <a-radio value="CRITICAL">严重 {{ sevCounts.critical }}</a-radio>
            <a-radio value="HIGH">高危 {{ sevCounts.high }}</a-radio>
          </a-radio-group>
          <div class="img-scan-toolbar-actions">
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

        <h3 class="img-scan-h">包升级建议（先修这些）</h3>
        <div v-if="!filteredFixes.length" class="img-scan-empty muted">当前筛选下无包建议</div>
        <div v-else class="img-scan-fix-list">
          <div v-for="(p, idx) in filteredFixes" :key="`${p.pkg_name}-${idx}`" class="img-scan-fix-row">
            <span class="sev" :class="sevClass(p.severity_max)">{{ p.severity_max || '?' }}</span>
            <div class="img-scan-fix-main">
              <div class="img-scan-fix-pkg">
                <code>{{ p.pkg_name || '—' }}</code>
                <span class="ver">
                  {{ p.installed_version || '—' }}
                  <span class="arrow">→</span>
                  <strong :class="{ 'is-miss': !p.fixed_version }">{{
                    p.fixed_version || '无修复版本'
                  }}</strong>
                </span>
                <span class="muted">{{ p.vuln_count || 0 }} 个漏洞</span>
              </div>
              <div class="img-scan-fix-hint">{{ p.fix_hint }}</div>
              <div v-if="p.vulnerability_ids?.length" class="img-scan-fix-cves muted">
                {{ p.vulnerability_ids.slice(0, 6).join(' · ') }}
                <template v-if="p.vulnerability_ids.length > 6"> …</template>
              </div>
            </div>
          </div>
        </div>

        <h3 class="img-scan-h">漏洞清单</h3>
        <div v-if="!filteredFindings.length" class="img-scan-empty muted">当前筛选下无漏洞</div>
        <div v-else class="img-scan-find-list">
          <div
            v-for="(f, idx) in filteredFindings"
            :key="`${f.vulnerability_id}-${idx}`"
            class="img-scan-find-row"
          >
            <span class="sev" :class="sevClass(f.severity)">{{ f.severity }}</span>
            <div class="img-scan-find-main">
              <div class="img-scan-find-top">
                <button
                  v-if="f.primary_url"
                  type="button"
                  class="cve-link"
                  @click="openCve(f.primary_url)"
                >
                  {{ f.vulnerability_id }}
                </button>
                <code v-else>{{ f.vulnerability_id }}</code>
                <span class="pkg"><code>{{ f.pkg_name }}</code></span>
                <span class="ver">
                  {{ f.installed_version || '—' }} →
                  <strong :class="{ 'is-miss': !f.fixed_version }">{{
                    f.fixed_version || '无修复'
                  }}</strong>
                </span>
              </div>
              <div v-if="f.title" class="img-scan-find-title">{{ f.title }}</div>
              <div class="img-scan-fix-hint">{{ f.fix_hint }}</div>
            </div>
          </div>
        </div>

        <div class="img-scan-actions">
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
.img-scan-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.img-scan-title-sub {
  font-size: 12px;
  font-weight: 400;
  color: var(--color-text-3);
}
.img-scan-spin {
  display: block;
  min-height: 160px;
  width: 100%;
}
.img-scan-alert {
  margin-bottom: 12px;
}
.img-scan-hero {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  flex-wrap: wrap;
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  margin-bottom: 12px;
}
.img-scan-cards {
  display: flex;
  gap: 8px;
}
.img-scan-card {
  min-width: 64px;
  padding: 8px 10px;
  border: 1px solid var(--color-border-2);
  background: #fafafa;
}
.img-scan-card span {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
}
.img-scan-card b {
  font-size: 22px;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}
.img-scan-card.is-crit b {
  color: #f53f3f;
}
.img-scan-card.is-high b {
  color: #ff7d00;
}
.img-scan-hero-meta {
  flex: 1;
  min-width: 200px;
}
.img-scan-hero-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 4px;
}
.img-scan-image {
  font-size: 13px;
  word-break: break-all;
}
.img-scan-hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.img-scan-toolbar {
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
.img-scan-toolbar-actions {
  margin-left: auto;
}
.img-scan-h {
  margin: 16px 0 8px;
  font-size: 14px;
  font-weight: 600;
}
.img-scan-fix-list,
.img-scan-find-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.img-scan-fix-row,
.img-scan-find-row {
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
.img-scan-fix-main,
.img-scan-find-main {
  flex: 1;
  min-width: 0;
}
.img-scan-fix-pkg,
.img-scan-find-top {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px 12px;
  font-size: 13px;
}
.img-scan-fix-pkg .ver,
.img-scan-find-top .ver {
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
.img-scan-fix-hint {
  margin-top: 4px;
  font-size: 13px;
  color: var(--color-text-1);
}
.img-scan-fix-cves,
.img-scan-find-title {
  margin-top: 2px;
  font-size: 12px;
}
.cve-link {
  border: 0;
  background: none;
  padding: 0;
  color: #722ed1;
  cursor: pointer;
  font: inherit;
  font-family: ui-monospace, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
}
.cve-link:hover {
  text-decoration: underline;
}
.img-scan-empty {
  padding: 12px 0;
}
.muted {
  color: var(--color-text-3);
}
.img-scan-actions {
  margin-top: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
