<script setup>
/**
 * 代码质量异味抽屉：先按 linter 聚合怎么修，再 file:line 验收。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import client from '@/api/client'
import API from '@/api'
import { pickBrowseRef, pickBrowsableRepoUrl } from '@/utils/repoBrowse'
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

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const issues = computed(() => data.value?.issues || [])
const linterFixes = computed(() => {
  const listed = data.value?.linter_fixes || []
  if (listed.length) return listed
  const by = new Map()
  for (const f of issues.value) {
    const key = f.linter || 'unknown'
    let g = by.get(key)
    if (!g) {
      g = { linter: key, count: 0, sample_files: [], fix_hint: '' }
      by.set(key, g)
    }
    g.count += 1
    if (f.file && g.sample_files.length < 5 && !g.sample_files.includes(f.file)) {
      g.sample_files.push(f.file)
    }
    if (!g.fix_hint && f.fix_hint) g.fix_hint = f.fix_hint
  }
  return [...by.values()].sort((a, b) => b.count - a.count || a.linter.localeCompare(b.linter))
})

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
const browseDisabledReason = computed(() => {
  if (!browseRepoUrl.value) return '应用未配置仓库地址（repo_url）'
  if (!browseRef.value) return '制品缺少 git_sha / git_ref，无法定位提交'
  return ''
})

const filteredFixes = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return linterFixes.value
  return linterFixes.value.filter((p) =>
    `${p.linter} ${p.fix_hint} ${(p.sample_files || []).join(' ')}`.toLowerCase().includes(q),
  )
})
const filteredIssues = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return issues.value
  return issues.value.filter((f) =>
    `${f.linter} ${f.file} ${f.text} ${f.fix_hint}`.toLowerCase().includes(q),
  )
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
  try {
    const text = await client.get(`/api/devops-server/v1/artifact/evidence/${id}/report`, {
      responseType: 'text',
      transformResponse: [(d) => d],
    })
    const body = typeof text === 'string' ? text : text?.data
    const parsed = parseReport(String(body || ''))
    if (!parsed) {
      rawError.value =
        '报告中未找到代码质量明细（需升级 go_code_quality 并注入 environment_id 后重新上报）'
      return
    }
    data.value = {
      tool: parsed.tool || '',
      repo_url: parsed.repo_url || '',
      repo_subpath: parsed.repo_subpath || '',
      git_sha: parsed.git_sha || '',
      git_ref: parsed.git_ref || '',
      score: Number(parsed.score ?? 0),
      rating: parsed.rating || '',
      gate_status: parsed.gate_status || '',
      smell_count: Number(parsed.smell_count ?? 0),
      hint: parsed.hint || '',
      linter_fixes: (parsed.linter_fixes || []).map((p) => ({
        linter: p.linter || '',
        count: Number(p.count ?? 0),
        sample_files: p.sample_files || [],
        fix_hint: p.fix_hint || '',
      })),
      issues: (parsed.issues || []).map((f) => ({
        linter: f.linter || '',
        severity: f.severity || '',
        file: f.file || '',
        line: Number(f.line ?? 0),
        text: f.text || '',
        fix_hint: f.fix_hint || '',
      })),
    }
  } catch (e) {
    rawError.value = e?.message || '加载代码质量报告失败'
    Message.error(rawError.value)
  } finally {
    loading.value = false
  }
}

function parseReport(text) {
  const script = text.match(/<script[^>]*id=["']code-quality-data["'][^>]*>([\s\S]*?)<\/script>/i)
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      return null
    }
  }
  return null
}

function emptyFixesText() {
  if (query.value.trim()) return '当前筛选下无规则建议'
  if (!issues.value.length && !(data.value?.smell_count > 0)) return '无异味'
  return '当前筛选下无规则建议'
}

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId), '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <a-drawer
    v-model:visible="drawerVisible"
    :width="820"
    unmount-on-close
    :footer="false"
    class="cq-drawer"
  >
    <template #title>代码质量 · 异味明细</template>
    <a-spin :loading="loading" style="width: 100%">
      <a-alert v-if="rawError" type="warning" :content="rawError" style="margin-bottom: 12px" />
      <template v-else-if="data">
        <p class="hint">{{ data.hint }}</p>
        <div class="kpi">
          <div class="kpi-card"><span>异味</span><b>{{ data.smell_count }}</b></div>
          <div class="kpi-card"><span>得分</span><b>{{ data.score }}</b></div>
          <div class="kpi-card"><span>等级</span><b>{{ data.rating || '—' }}</b></div>
          <div class="kpi-card"><span>门禁</span><b>{{ data.gate_status || '—' }}</b></div>
        </div>
        <div class="toolbar">
          <a-input v-model="query" allow-clear placeholder="筛选 linter / 文件 / 提示" style="width: 280px" />
          <a-button type="text" @click="openRaw">原始报告</a-button>
        </div>

        <h3 class="sec">规则修复建议</h3>
        <div v-if="!filteredFixes.length" class="cq-empty muted">{{ emptyFixesText() }}</div>
        <div v-for="(p, i) in filteredFixes" :key="'f'+i" class="fix-card">
          <div class="fix-title">
            <code>{{ p.linter }}</code>
            <span class="muted">×{{ p.count }}</span>
          </div>
          <p class="fix">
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
          </p>
          <div v-if="p.sample_files?.length" class="files">
            <SourceLocLink
              v-for="(fp, fi) in p.sample_files.slice(0, 5)"
              :key="fi"
              :path="fp"
              :repo-url="browseRepoUrl"
              :git-sha="browseGitSha"
              :git-ref="browseGitRef"
              :repo-branch="repoBranch"
              :service-path="browseServicePath"
              :disabled-reason="browseDisabledReason"
            />
          </div>
        </div>

        <h3 class="sec">问题清单</h3>
        <div v-if="!filteredIssues.length" class="cq-empty muted">当前筛选下无明细</div>
        <div v-else class="issue-list">
          <div v-for="(f, i) in filteredIssues.slice(0, 200)" :key="'i'+i" class="issue-row">
            <code class="lin">{{ f.linter }}</code>
            <div class="issue-main">
              <div class="issue-top">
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
              <p v-if="f.text && f.text !== f.fix_hint" class="issue-text">{{ f.text }}</p>
              <p class="fix">
                <HintWithSourceLocs
                  :text="f.fix_hint || f.text"
                  :known-path="f.file"
                  :known-line="f.line"
                  :repo-url="browseRepoUrl"
                  :git-sha="browseGitSha"
                  :git-ref="browseGitRef"
                  :repo-branch="repoBranch"
                  :service-path="browseServicePath"
                  :disabled-reason="browseDisabledReason"
                />
              </p>
            </div>
          </div>
        </div>
      </template>
    </a-spin>
  </a-drawer>
</template>

<style scoped>
.hint {
  margin: 0 0 12px;
  color: var(--color-text-2);
  font-size: 13px;
}
.kpi {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.kpi-card {
  background: #fff;
  border: 1px solid var(--color-border-2);
  padding: 10px 14px;
  min-width: 88px;
}
.kpi-card span {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
}
.kpi-card b {
  font-size: 20px;
  font-variant-numeric: tabular-nums;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  margin-bottom: 12px;
}
.sec {
  margin: 16px 0 8px;
  font-size: 14px;
  font-weight: 600;
}
.fix-card {
  background: #fff;
  border: 1px solid var(--color-border-2);
  padding: 10px 12px;
  margin-bottom: 8px;
}
.fix-title {
  display: flex;
  gap: 8px;
  align-items: baseline;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
}
.cq-empty {
  padding: 8px 0 12px;
}
.fix {
  margin: 6px 0 0;
  color: var(--color-text-1);
  font-size: 13px;
  line-height: 1.5;
  overflow-wrap: anywhere;
  word-break: break-word;
}
.files {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-top: 6px;
  min-width: 0;
}
.issue-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.issue-row {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  min-width: 0;
  background: #fff;
  border: 1px solid var(--color-border-2);
  padding: 10px 12px;
}
.lin {
  flex: 0 0 auto;
  max-width: 96px;
  font-size: 12px;
  line-height: 1.5;
  padding-top: 1px;
  overflow-wrap: anywhere;
}
.issue-main {
  flex: 1;
  min-width: 0;
}
.issue-top {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 8px;
  min-width: 0;
}
.issue-text {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.5;
  overflow-wrap: anywhere;
}
</style>
