<script setup>
/**
 * 单元测试抽屉：失败优先修复；全绿时展示通过用例名单。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import client from '@/api/client'
import API from '@/api'
import { pickBrowseRef, pickBrowsableRepoUrl } from '@/utils/repoBrowse'
import HintWithSourceLocs from '@/components/HintWithSourceLocs.vue'
import SourceLocLink from '@/components/SourceLocLink.vue'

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
const tab = ref('pass')

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const failures = computed(() => data.value?.failures || [])
const cases = computed(() => data.value?.cases || [])
const passCases = computed(() => cases.value.filter((c) => c.status === 'pass'))
const skipCases = computed(() => cases.value.filter((c) => c.status === 'skip'))
const failCases = computed(() => {
  if (cases.value.some((c) => c.status === 'fail')) {
    return cases.value.filter((c) => c.status === 'fail')
  }
  return failures.value.map((f) => ({
    package: f.package,
    test: f.test,
    status: 'fail',
    output: f.output,
    fix_hint: f.fix_hint,
  }))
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

const list = computed(() => {
  if (tab.value === 'fail') return failCases.value
  if (tab.value === 'skip') return skipCases.value
  if (tab.value === 'pass') return passCases.value
  return cases.value.length ? cases.value : failCases.value
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return list.value
  return list.value.filter((c) =>
    `${c.package} ${c.test} ${c.fix_hint || ''} ${c.output || ''}`.toLowerCase().includes(q),
  )
})

const emptyHint = computed(() => {
  if (tab.value === 'fail') return '无失败用例'
  if (tab.value === 'skip') return '无跳过用例'
  if (tab.value === 'pass') {
    if ((data.value?.passed || 0) > 0 && !passCases.value.length) {
      return '当前报告未包含通过用例名单（旧版插件）。请升级 go_unit_test 并重跑流水线后查看。'
    }
    return '无通过用例'
  }
  return '暂无用例明细'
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
        '报告中未找到单测明细（需升级 go_unit_test 并注入 environment_id 后重新上报）'
      return
    }
    data.value = {
      tool: parsed.tool || '',
      repo_url: parsed.repo_url || '',
      repo_subpath: parsed.repo_subpath || '',
      git_sha: parsed.git_sha || '',
      git_ref: parsed.git_ref || '',
      total: Number(parsed.total || 0),
      passed: Number(parsed.passed || 0),
      failed: Number(parsed.failed || 0),
      skipped: Number(parsed.skipped || 0),
      pass_rate: Number(parsed.pass_rate || 0),
      hint: parsed.hint || '',
      failures: (parsed.failures || []).map((f) => ({
        package: f.package || '',
        test: f.test || '',
        output: f.output || '',
        fix_hint: f.fix_hint || '',
      })),
      cases: (parsed.cases || []).map((c) => ({
        package: c.package || '',
        test: c.test || '',
        status: String(c.status || '').toLowerCase() || 'pass',
        file: c.file || '',
        line: Number(c.line || 0),
        elapsed_sec: Number(c.elapsed_sec || 0),
        output: c.output || '',
        fix_hint: c.fix_hint || '',
      })),
    }
    // 旧报告 failures 无 file 时，从 cases 回填
    if (data.value.cases.length) {
      const byTest = Object.fromEntries(data.value.cases.map((c) => [c.test, c]))
      data.value.failures = data.value.failures.map((f) => {
        const hit = byTest[f.test]
        if (!hit?.file) return f
        return { ...f, file: hit.file, line: hit.line }
      })
    }
    tab.value = data.value.failed > 0 ? 'fail' : 'pass'
  } catch (e) {
    rawError.value = e?.message || '加载单测报告失败'
    Message.error(rawError.value)
  } finally {
    loading.value = false
  }
}

function parseReport(text) {
  const script = text.match(/<script[^>]*id=["']unit-test-data["'][^>]*>([\s\S]*?)<\/script>/i)
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      return null
    }
  }
  return null
}

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId), '_blank', 'noopener,noreferrer')
}

function pct(v) {
  if (v == null || Number.isNaN(Number(v))) return '—'
  return `${Math.round(Number(v) * 1000) / 10}%`
}

function statusLabel(s) {
  if (s === 'fail') return '失败'
  if (s === 'skip') return '跳过'
  return '通过'
}

function caseSourcePath(c) {
  return String(c?.file || '').trim()
}

function caseSourceLine(c) {
  return Number(c?.line || 0)
}

function formatElapsed(sec) {
  const n = Number(sec)
  if (!n || n <= 0) return '—'
  if (n < 0.001) return '<1ms'
  if (n < 1) return `${Math.round(n * 1000)}ms`
  return `${n.toFixed(2)}s`
}

</script>

<template>
  <a-drawer
    v-model:visible="drawerVisible"
    :width="800"
    unmount-on-close
    :footer="false"
    class="unit-test-drawer"
  >
    <template #title>单元测试 · 用例明细</template>
    <a-spin :loading="loading" style="width: 100%">
      <a-alert v-if="rawError" type="warning" :content="rawError" style="margin-bottom: 12px" />
      <template v-else-if="data">
        <p class="hint">{{ data.hint }}</p>
        <div class="kpi">
          <div class="kpi-card"><span>总计</span><b>{{ data.total }}</b></div>
          <div class="kpi-card ok"><span>通过</span><b>{{ data.passed }}</b></div>
          <div class="kpi-card fail"><span>失败</span><b>{{ data.failed }}</b></div>
          <div class="kpi-card"><span>通过率</span><b>{{ pct(data.pass_rate) }}</b></div>
        </div>
        <div class="toolbar">
          <a-radio-group v-model="tab" type="button" size="small">
            <a-radio value="pass">通过 {{ data.passed }}</a-radio>
            <a-radio value="fail">失败 {{ data.failed }}</a-radio>
            <a-radio value="skip">跳过 {{ data.skipped }}</a-radio>
            <a-radio value="all">全部</a-radio>
          </a-radio-group>
          <div class="toolbar-right">
            <a-input
              v-model="query"
              allow-clear
              placeholder="筛选包 / 用例"
              style="width: 200px"
            />
            <a-button type="text" @click="openRaw">原始报告</a-button>
          </div>
        </div>
        <a-empty v-if="!filtered.length" :description="emptyHint" />
        <div v-for="(c, i) in filtered" :key="i" class="case-card" :class="`is-${c.status}`">
          <div class="case-title">
            <a-tag size="small" :color="c.status === 'fail' ? 'red' : c.status === 'skip' ? 'gray' : 'green'">
              {{ statusLabel(c.status) }}
            </a-tag>
            <code class="pkg">{{ c.package }}</code>
            <SourceLocLink
              class="name"
              :path="caseSourcePath(c)"
              :line="caseSourceLine(c)"
              :label="c.test"
              :repo-url="browseRepoUrl"
              :git-sha="browseGitSha"
              :git-ref="browseGitRef"
              :repo-branch="repoBranch"
              :service-path="browseServicePath"
              :disabled-reason="browseDisabledReason"
            />
            <span v-if="c.file" class="file muted">{{ c.file }}{{ c.line ? ':' + c.line : '' }}</span>
            <span v-if="c.elapsed_sec" class="elapsed muted">{{ formatElapsed(c.elapsed_sec) }}</span>
          </div>
          <p v-if="c.fix_hint" class="fix">
            <HintWithSourceLocs
              :text="c.fix_hint"
              :known-path="c.file"
              :known-line="c.line"
              :repo-url="browseRepoUrl"
              :git-sha="browseGitSha"
              :git-ref="browseGitRef"
              :repo-branch="repoBranch"
              :service-path="browseServicePath"
              :disabled-reason="browseDisabledReason"
            />
          </p>
          <pre v-if="c.output">{{ c.output }}</pre>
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
.kpi-card.ok b {
  color: #00b42a;
}
.kpi-card.fail b {
  color: #f53f3f;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
.case-card {
  background: #fff;
  border: 1px solid var(--color-border-2);
  padding: 12px;
  margin-bottom: 10px;
}
.case-card.is-fail {
  border-color: #fdcdc5;
}
.case-title {
  display: flex;
  gap: 8px;
  align-items: baseline;
  flex-wrap: wrap;
  margin-bottom: 6px;
  min-width: 0;
}
.pkg {
  color: var(--color-text-3);
  font-size: 12px;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}
.name {
  font-size: 13px;
  min-width: 0;
  font-weight: 600;
}
.file {
  font-size: 12px;
  font-family: ui-monospace, Menlo, Monaco, Consolas, monospace;
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.elapsed {
  margin-left: auto;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.muted {
  color: var(--color-text-3);
}
.fix {
  margin: 0 0 8px;
  color: #0e42d2;
  font-size: 13px;
}
pre {
  margin: 0;
  white-space: pre-wrap;
  background: #fafafa;
  border: 1px solid var(--color-border-2);
  padding: 8px;
  font-size: 12px;
  max-height: 160px;
  overflow: auto;
}
</style>
