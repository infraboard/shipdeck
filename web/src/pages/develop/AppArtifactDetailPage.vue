<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ artifactTitle }}</h1>
              <a-tag :color="artifactStatusColor(detail.status)" size="medium">
                {{ artifactStatusLabel(detail.status) }}
              </a-tag>
              <a-tag v-if="detail.pinned" color="orangered" size="medium">钉住</a-tag>
              <a-tag v-if="detail.deployable === false" color="red" size="medium">不可部署</a-tag>
              <a-tag
                v-if="evalResult"
                :color="qualityEvalColor(evalResult.result)"
                size="medium"
              >
                门禁 {{ qualityEvalLabel(evalResult.result) }}
              </a-tag>
            </div>
            <p class="detail-hero-meta">
              <span>{{ artifactTypeLabel(detail.type) || detail.type }}</span>
              <span class="meta-sep">·</span>
              <span>{{ detail.variant || 'release' }}</span>
              <span class="meta-sep">·</span>
              <span>{{ detail.platform || '-' }}</span>
              <span class="meta-sep">·</span>
              <router-link
                v-if="detail.environment_id"
                class="primary-link"
                :to="{ name: 'EnvDetail', params: { id: detail.environment_id } }"
              >
                {{ detail.environment_name || detail.env_name || detail.environment_id }}
              </router-link>
              <span v-else>{{ detail.environment_name || detail.env_name || '-' }}</span>
            </p>
            <p class="detail-hero-desc mono-line" :title="coordFull">
              {{ coordShort }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button @click="askAssistant">
              <template #icon><icon-bulb /></template>
              问助手
            </a-button>
            <a-button @click="goEnvArtifacts">
              <template #icon><icon-storage /></template>
              环境制品
            </a-button>
            <a-button type="primary" :loading="evalLoading" @click="refreshEval">
              <template #icon><icon-refresh /></template>
              重算门禁
            </a-button>
          </div>
        </section>

        <section v-if="evalResult && activeTab !== 'evidence'" class="gate-strip page-panel">
          <div class="gate-strip-main">
            <span class="gate-strip-label">质量门禁</span>
            <a-tag :color="qualityEvalColor(evalResult.result)" size="small">
              {{ qualityEvalLabel(evalResult.result) }}
            </a-tag>
            <span class="gate-strip-profile">
              {{ criticalityLabel(evalResult.criticality) || evalResult.criticality || '-' }}
              · {{ evalResult.profile_name || '默认策略' }}
              · on_fail={{ qualityOnFailLabel(evalResult.on_fail) || evalResult.on_fail }}
            </span>
          </div>
          <div class="gate-strip-stats">
            <span class="gate-stat is-pass">通过 {{ gateStats.passed }}</span>
            <span class="gate-stat is-warn">缺失 {{ gateStats.missing }}</span>
            <span class="gate-stat is-fail">未过 {{ gateStats.failed }}</span>
          </div>
          <a-button type="text" size="small" @click="activeTab = 'evidence'">查看证据</a-button>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">制品标识</h3>
                      <p class="detail-block-desc">镜像坐标与摘要，部署时以 Digest 为准。</p>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">制品 ID</div>
                          <div class="detail-field-value">
                            <CopyCode :text="detail.id" />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Tag</div>
                          <div class="detail-field-value">
                            <code v-if="detail.tag">{{ detail.tag }}</code>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">Digest</div>
                          <div class="detail-field-value">
                            <CopyCode v-if="detail.digest" :text="detail.digest" />
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">URI / 仓库</div>
                          <div class="detail-field-value">
                            <CopyCode
                              v-if="detail.uri || detail.repository"
                              :text="detail.uri || detail.repository"
                            />
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">归属坐标</h3>
                      <p class="detail-block-desc">该版本登记在哪个应用、服务与环境。</p>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">应用</div>
                          <div class="detail-field-value">
                            <router-link
                              v-if="detail.application_id"
                              class="primary-link"
                              :to="{ name: 'AppDetail', params: { id: detail.application_id } }"
                            >
                              {{ detail.application_name || detail.application_id }}
                            </router-link>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">服务</div>
                          <div class="detail-field-value">
                            <router-link
                              v-if="detail.application_id && detail.service_id"
                              class="primary-link"
                              :to="{
                                name: 'AppServiceDetail',
                                params: { id: detail.application_id, serviceId: detail.service_id },
                              }"
                            >
                              {{ detail.service_name || detail.service_id }}
                            </router-link>
                            <span v-else-if="detail.service_id">{{ detail.service_name || detail.service_id }}</span>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">环境</div>
                          <div class="detail-field-value">
                            <router-link
                              v-if="detail.environment_id"
                              class="primary-link"
                              :to="{ name: 'EnvDetail', params: { id: detail.environment_id } }"
                            >
                              {{ detail.environment_name || detail.env_name || detail.environment_id }}
                            </router-link>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">类型 / 变体</div>
                          <div class="detail-field-value">
                            {{ artifactTypeLabel(detail.type) || detail.type || '-' }}
                            · {{ detail.variant || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">目标架构</div>
                          <div class="detail-field-value">{{ detail.platform || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">可部署</div>
                          <div class="detail-field-value">
                            <a-tag
                              v-if="detail.deployable != null"
                              size="small"
                              :color="detail.deployable ? 'green' : 'red'"
                            >
                              {{ detail.deployable ? '是' : '否' }}
                            </a-tag>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">构建溯源</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">Build ID</div>
                          <div class="detail-field-value">
                            <code v-if="detail.build_id">{{ detail.build_id }}</code>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Git 提交</div>
                          <div class="detail-field-value">
                            <CopyCode v-if="detail.git_sha" :text="detail.git_sha" :display="shortDigest(detail.git_sha)" />
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Git 分支 / Tag</div>
                          <div class="detail-field-value">{{ detail.git_ref || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">流水线运行</div>
                          <div class="detail-field-value">
                            <a
                              v-if="detail.pipeline_task_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goPipelineRun"
                            >
                              {{ shortDigest(detail.pipeline_task_id) }}
                            </a>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">登记时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">备注</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.remark }">
                            {{ detail.remark || '暂无备注' }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="evidence" title="质量证据">
                <div class="detail-tab-panel evidence-tab">
                  <a-spin :loading="evidenceLoading" class="evidence-spin">
                    <div class="evidence-board">
                      <div v-if="evalResult" class="evidence-kpi-row">
                        <div class="evidence-kpi is-result" :class="`tone-${evalResult.result}`">
                          <span class="kpi-label">门禁结论</span>
                          <span class="kpi-value">{{ qualityEvalLabel(evalResult.result) }}</span>
                          <span class="kpi-sub">
                            {{ criticalityLabel(evalResult.criticality) || evalResult.criticality || '-' }}
                            · {{ evalResult.profile_name || '默认门禁' }}
                          </span>
                        </div>
                        <div class="evidence-kpi tone-pass">
                          <span class="kpi-label">已通过</span>
                          <span class="kpi-value">{{ gateStats.passed }}</span>
                          <span class="kpi-sub">项检查有证据且满足</span>
                        </div>
                        <div class="evidence-kpi tone-warn">
                          <span class="kpi-label">缺失</span>
                          <span class="kpi-value">{{ gateStats.missing }}</span>
                          <span class="kpi-sub">尚未上报证据</span>
                        </div>
                        <div class="evidence-kpi tone-fail">
                          <span class="kpi-label">未通过</span>
                          <span class="kpi-value">{{ gateStats.failed }}</span>
                          <span class="kpi-sub">有证据但不满足</span>
                        </div>
                      </div>

                      <div
                        v-if="evalResult?.reasons?.length"
                        class="reason-chips"
                        :class="`tone-${evalResult.result}`"
                      >
                        <span
                          v-for="(r, idx) in evalResult.reasons"
                          :key="idx"
                          class="reason-chip"
                        >
                          <strong>{{ evidenceKindLabel(r.kind) }}</strong>
                          {{ r.message }}
                          <span v-if="r.actual" class="muted">
                            {{ r.actual }} / {{ r.expected }}
                          </span>
                        </span>
                      </div>

                      <section v-if="coverageEvidence" class="coverage-diff-callout">
                        <div class="coverage-diff-callout-main">
                          <div
                            class="coverage-diff-callout-rate"
                            :class="coverageDiffTone"
                          >
                            {{ coverageDiffPctLabel }}
                          </div>
                          <div>
                            <div class="coverage-diff-callout-title">增量覆盖率（Patch Coverage）</div>
                            <p class="coverage-diff-callout-desc">
                              相对基线改动行：绿 = 已测到，红 = 未测到（与 IDE / MR 标注同一认知）
                            </p>
                            <div class="coverage-diff-callout-metrics">
                              <span v-if="coverageLinePct != null">全量行覆盖 {{ coverageLinePct }}%</span>
                              <span v-if="coverageBranchPct != null">分支 {{ coverageBranchPct }}%</span>
                            </div>
                          </div>
                        </div>
                        <div class="coverage-diff-callout-actions">
                          <a-tooltip
                            :content="
                              coverageEvidence.has_report
                                ? '按文件查看绿/红行对照'
                                : '暂无增量报告：流水线需配置 base_ref 并重新上报'
                            "
                          >
                            <span class="coverage-diff-cta-wrap">
                              <a-button
                                type="primary"
                                :disabled="!coverageEvidence.has_report"
                                @click="openCoverageDiff"
                              >
                                查看增量覆盖
                              </a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-if="coverageEvidence.has_report"
                            type="text"
                            @click="openEvidenceReport(coverageEvidence)"
                          >
                            原始报告
                          </a-button>
                        </div>
                      </section>

                      <section class="evidence-matrix">
                        <div class="evidence-matrix-head">
                          <span>检查项</span>
                          <span>上报状态</span>
                          <span>摘要 / 指标</span>
                          <span>门禁</span>
                          <span>更新时间</span>
                        </div>
                        <div
                          v-for="kind in evidenceKindOrder"
                          :key="kind"
                          class="evidence-matrix-row"
                          :class="evidenceCardClass(kind)"
                        >
                          <div class="col-kind">
                            <span class="kind-dot" />
                            <span class="kind-name">{{ evidenceKindLabel(kind) }}</span>
                          </div>
                          <div class="col-status">
                            <a-tag
                              v-if="latestByKind[kind]"
                              size="small"
                              :color="latestByKind[kind].status === 'succeeded' ? 'green' : 'orangered'"
                            >
                              {{ evidenceStatusLabel(latestByKind[kind].status) }}
                            </a-tag>
                            <a-tag v-else size="small" color="gray">未上报</a-tag>
                          </div>
                          <div class="col-body">
                            <template v-if="latestByKind[kind]">
                              <p class="row-summary">{{ latestByKind[kind].summary || '已上报，无摘要' }}</p>
                              <div
                                v-if="Object.keys(latestByKind[kind].metrics || {}).length"
                                class="evidence-metrics"
                              >
                                <span
                                  v-for="(val, key) in latestByKind[kind].metrics"
                                  :key="key"
                                  class="metric-chip"
                                  :class="metricChipClass(kind, key, val)"
                                >
                                  {{ formatMetricLabel(kind, key, val) }}
                                </span>
                              </div>
                              <div class="row-tool muted">{{ latestByKind[kind].tool || '-' }}</div>
                              <a-button
                                v-if="kind === 'coverage' && latestByKind[kind].has_report"
                                type="text"
                                size="mini"
                                class="report-link"
                                @click="openCoverageDiffFrom(latestByKind[kind])"
                              >
                                查看增量覆盖
                              </a-button>
                              <a-button
                                v-else-if="latestByKind[kind].has_report"
                                type="text"
                                size="mini"
                                class="report-link"
                                @click="openEvidenceReport(latestByKind[kind])"
                              >
                                查看报告
                              </a-button>
                            </template>
                            <span v-else class="row-empty">尚未上报证据，流水线或插件上报后将展示在此</span>
                          </div>
                          <div class="col-gate">
                            <template v-if="kindResultMap[kind]">
                              <span
                                class="gate-pill"
                                :class="kindResultMap[kind].passed ? 'is-pass' : 'is-fail'"
                              >
                                {{ kindResultMap[kind].passed ? '通过' : '未过' }}
                              </span>
                              <span v-if="!kindResultMap[kind].passed" class="gate-msg">
                                {{ kindResultMap[kind].message }}
                              </span>
                            </template>
                            <span v-else class="muted">-</span>
                          </div>
                          <div class="col-time muted">
                            {{
                              latestByKind[kind]
                                ? formatTime(latestByKind[kind].recorded_at)
                                : '-'
                            }}
                          </div>
                        </div>
                      </section>
                    </div>
                  </a-spin>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="制品不存在或无权访问" />
    </a-spin>

    <CoverageDiffDrawer
      v-model:visible="coverageDiffVisible"
      :evidence-id="coverageDiffEvidenceId"
    />
  </div>
</template>

<script setup>
import { computed, defineComponent, h, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconBulb, IconCopy, IconLeft, IconRefresh, IconStorage } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import CoverageDiffDrawer from '@/components/CoverageDiffDrawer.vue'
import { useAssistant } from '@/composables/useAssistant'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import {
  ARTIFACT_EVIDENCE_KIND_OPTIONS,
  artifactStatusColor,
  artifactStatusLabel,
  artifactTypeLabel,
  ensureArtifactCatalog,
  evidenceKindLabel,
  evidenceStatusLabel,
  qualityEvalColor,
  qualityEvalLabel,
  qualityOnFailLabel,
  shortDigest,
} from '@/utils/artifact'
import { criticalityLabel, ensureApplicationCatalog } from '@/utils/application'

const CopyCode = defineComponent({
  name: 'CopyCode',
  props: {
    text: { type: String, required: true },
    display: { type: String, default: '' },
  },
  setup(props) {
    const copy = async () => {
      try {
        await navigator.clipboard.writeText(String(props.text || ''))
        Message.success('已复制')
      } catch {
        Message.error('复制失败')
      }
    }
    return () =>
      h('span', { class: 'copy-code' }, [
        h('code', { class: 'copy-code-text', title: props.text }, props.display || props.text),
        h(
          'button',
          {
            type: 'button',
            class: 'copy-code-btn',
            onClick: copy,
          },
          [h(IconCopy)],
        ),
      ])
  },
})

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'AppArtifactList' })
const assistant = useAssistant()

const askAssistant = () => {
  const art = detail.value
  if (!art?.id) {
    Message.warning('制品未加载')
    return
  }
  assistant.open({
    namespace: art.namespace || token.value?.namespace_name || 'default',
    surface: 'artifact_quality',
    resource_kind: 'artifact',
    resource_id: art.id,
    hints: {
      artifact_id: art.id,
      digest: art.digest || '',
    },
    preset_prompt: '解释这门禁结论，缺哪类证据，下一步怎么修',
  })
}

const goPipelineRun = () => {
  const id = detail.value?.pipeline_task_id
  if (!id) return
  router.push({ name: 'PipelineTaskDetail', params: { id } })
}
const { activeTab } = useTabAnchor(['basic', 'evidence'])

const loading = ref(false)
const evidenceLoading = ref(false)
const evalLoading = ref(false)
const detail = ref(null)
const evidenceBundle = ref(null)
const evalResult = ref(null)
const coverageDiffVisible = ref(false)
const coverageDiffEvidenceId = ref('')

const evidenceKindOrder = computed(() => {
  const fromCat = ARTIFACT_EVIDENCE_KIND_OPTIONS.map((o) => o.value).filter(Boolean)
  if (fromCat.length) return fromCat
  return [
    'unit_test',
    'coverage',
    'code_quality',
    'sast',
    'sca',
    'image_scan',
    'sbom',
    'signature',
    'misc',
  ]
})

const latestByKind = computed(() => evidenceBundle.value?.latest || {})

const coverageEvidence = computed(() => latestByKind.value.coverage || null)

function rateToPct(v) {
  if (typeof v !== 'number' || Number.isNaN(v)) return null
  return Math.round(v * 1000) / 10
}

const coverageDiffPct = computed(() => rateToPct(coverageEvidence.value?.metrics?.diff_rate))
const coverageLinePct = computed(() => rateToPct(coverageEvidence.value?.metrics?.line_rate))
const coverageBranchPct = computed(() => rateToPct(coverageEvidence.value?.metrics?.branch_rate))

const coverageDiffPctLabel = computed(() => {
  if (coverageDiffPct.value == null) return '—'
  return `${coverageDiffPct.value}%`
})

const coverageDiffTone = computed(() => {
  const p = coverageDiffPct.value
  if (p == null) return ''
  return p >= 80 ? 'is-ok' : 'is-bad'
})

const kindResultMap = computed(() => {
  const map = {}
  for (const r of evalResult.value?.kind_results || []) {
    map[r.kind] = r
  }
  return map
})

const artifactTitle = computed(() => {
  const d = detail.value
  if (!d) return '制品'
  const name = d.name || d.repository?.split('/').pop() || '制品'
  if (d.tag) return `${name}:${d.tag}`
  return name
})

const coordFull = computed(() => {
  const d = detail.value
  if (!d) return ''
  if (d.uri) return d.uri
  if (d.repository && d.digest) return `${d.repository}@${d.digest}`
  return `${d.repository || ''}:${d.tag || ''}`.replace(/^:/, '') || shortDigest(d.digest)
})

const coordShort = computed(() => {
  const full = coordFull.value
  if (!full) return '-'
  if (full.length <= 88) return full
  return `${full.slice(0, 44)}…${full.slice(-40)}`
})

const gateStats = computed(() => {
  let passed = 0
  let failed = 0
  let missing = 0
  for (const kind of evidenceKindOrder.value) {
    const kr = kindResultMap.value[kind]
    const hasEvidence = !!latestByKind.value[kind]
    if (!hasEvidence) {
      missing += 1
      continue
    }
    if (kr?.passed === false) failed += 1
    else if (kr?.passed === true) passed += 1
    else if (hasEvidence) passed += 1
  }
  return { passed, failed, missing }
})

function evidenceCardClass(kind) {
  const kr = kindResultMap.value[kind]
  const has = !!latestByKind.value[kind]
  if (!has) return 'is-missing'
  if (kr?.passed === false) return 'is-fail'
  if (kr?.passed === true) return 'is-pass'
  return 'is-neutral'
}

function formatTime(v) {
  if (!v) return '-'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return String(v)
  return d.toLocaleString('zh-CN')
}

function formatMetric(v) {
  if (typeof v === 'number') {
    return Number.isInteger(v) ? String(v) : v.toFixed(4)
  }
  return String(v)
}

function formatMetricLabel(kind, key, val) {
  if (kind === 'coverage' && typeof val === 'number') {
    const pct = rateToPct(val)
    const names = {
      line_rate: '全量行覆盖',
      branch_rate: '分支覆盖',
      diff_rate: '增量覆盖',
    }
    if (names[key] && pct != null) return `${names[key]} ${pct}%`
  }
  return `${key}=${formatMetric(val)}`
}

function metricChipClass(kind, key, val) {
  if (kind !== 'coverage' || typeof val !== 'number') return ''
  if (key === 'diff_rate' || key === 'line_rate') {
    return val >= 0.8 ? 'is-ok' : 'is-warn'
  }
  return ''
}

function openCoverageDiff() {
  openCoverageDiffFrom(coverageEvidence.value)
}

function openCoverageDiffFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无增量报告：请在流水线配置 base_ref 后重新上报 coverage')
    return
  }
  coverageDiffEvidenceId.value = ev.id
  coverageDiffVisible.value = true
}

function openEvidenceReport(ev) {
  if (!ev?.id) return
  if (ev.report_uri && String(ev.report_uri).startsWith('/api/')) {
    window.open(ev.report_uri, '_blank', 'noopener,noreferrer')
    return
  }
  window.open(API.flow.ArtifactEvidenceReportPath(ev.id), '_blank', 'noopener,noreferrer')
}

async function loadDetail() {
  const id = String(route.params.id || '')
  if (!id) return
  loading.value = true
  try {
    await Promise.all([ensureArtifactCatalog(), ensureApplicationCatalog()])
    detail.value = await API.flow.ArtifactDetail(id)
  } catch (e) {
    detail.value = null
    Message.error(e?.message || '加载制品失败')
  } finally {
    loading.value = false
  }
}

async function loadEvidence() {
  const id = String(route.params.id || '')
  if (!id) return
  evidenceLoading.value = true
  try {
    evidenceBundle.value = await API.flow.ArtifactEvidenceList(id, { history: false })
    evalResult.value = await API.flow.ArtifactQualityEval(id)
  } catch (e) {
    Message.error(e?.message || '加载证据失败')
  } finally {
    evidenceLoading.value = false
  }
}

async function refreshEval() {
  const id = String(route.params.id || '')
  if (!id) return
  evalLoading.value = true
  try {
    evalResult.value = await API.flow.ArtifactQualityEvalRun(id, {})
    if (activeTab.value === 'evidence') {
      await loadEvidence()
    }
    Message.success('已重算门禁')
  } catch (e) {
    Message.error(e?.message || '重算失败')
  } finally {
    evalLoading.value = false
  }
}

function goEnvArtifacts() {
  const envId = detail.value?.environment_id
  if (!envId) {
    Message.warning('缺少环境 Id')
    return
  }
  router.push({
    name: 'EnvDetail',
    params: { id: envId },
    query: { tab: 'artifacts' },
  })
}

watch(activeTab, (tab) => {
  if (tab === 'evidence') loadEvidence()
})

onMounted(async () => {
  await loadDetail()
  if (activeTab.value === 'evidence') {
    await loadEvidence()
  } else {
    try {
      const id = String(route.params.id || '')
      if (id) evalResult.value = await API.flow.ArtifactQualityEval(id)
    } catch {
      /* ignore */
    }
  }
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.detail-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.detail-hero-meta {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.detail-hero-meta .meta-sep {
  margin: 0 6px;
  color: var(--color-text-4);
}

.mono-line {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  word-break: break-all;
}

.detail-block-desc {
  margin: -4px 0 14px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.gate-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 20px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.gate-strip-main {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  min-width: 0;
}

.gate-strip-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.gate-strip-profile {
  font-size: 12px;
  color: var(--color-text-3);
}

.gate-strip-stats {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.gate-stat {
  font-size: 12px;
  font-weight: 500;
}

.gate-stat.is-pass {
  color: rgb(var(--green-6));
}

.gate-stat.is-warn {
  color: rgb(var(--orange-6));
}

.gate-stat.is-fail {
  color: rgb(var(--red-6));
}

:deep(.copy-code) {
  display: inline-flex;
  align-items: flex-start;
  gap: 4px;
  max-width: 100%;
}

:deep(.copy-code-text) {
  flex: 1;
  min-width: 0;
  word-break: break-all;
  font-size: 12px;
  line-height: 1.5;
}

:deep(.copy-code-btn) {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border: none;
  background: transparent;
  color: var(--color-text-3);
  cursor: pointer;
}

:deep(.copy-code-btn:hover) {
  color: rgb(var(--primary-6));
}

.evidence-tab,
.evidence-spin {
  display: block;
  width: 100%;
}

.evidence-spin :deep(.arco-spin),
.evidence-spin :deep(.arco-spin-children) {
  display: block;
  width: 100%;
}

.evidence-board {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
}

.evidence-kpi-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  width: 100%;
}

.evidence-kpi {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.evidence-kpi.is-result.tone-pass {
  border-color: rgba(var(--green-6), 0.35);
  background: rgba(var(--green-1), 0.35);
}

.evidence-kpi.is-result.tone-warn {
  border-color: rgba(var(--orange-6), 0.35);
  background: rgba(var(--orange-1), 0.35);
}

.evidence-kpi.is-result.tone-fail {
  border-color: rgba(var(--red-6), 0.35);
  background: rgba(var(--red-1), 0.35);
}

.evidence-kpi.tone-pass .kpi-value {
  color: rgb(var(--green-6));
}

.evidence-kpi.tone-warn .kpi-value {
  color: rgb(var(--orange-6));
}

.evidence-kpi.tone-fail .kpi-value {
  color: rgb(var(--red-6));
}

.kpi-label {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
}

.kpi-value {
  display: block;
  margin-top: 4px;
  font-size: 22px;
  font-weight: 650;
  line-height: 1.2;
  color: var(--color-text-1);
}

.kpi-sub {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.reason-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.reason-chips.tone-warn {
  border-color: rgba(var(--orange-6), 0.3);
}

.reason-chips.tone-fail {
  border-color: rgba(var(--red-6), 0.3);
}

.reason-chip {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  max-width: 100%;
  padding: 6px 10px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-2);
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.reason-chip strong {
  color: var(--color-text-1);
}

.evidence-matrix {
  width: 100%;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.evidence-matrix-head,
.evidence-matrix-row {
  display: grid;
  grid-template-columns: 140px 100px minmax(0, 1fr) 120px 148px;
  gap: 12px;
  align-items: start;
  padding: 12px 16px;
}

.evidence-matrix-head {
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  background: var(--color-fill-1);
  border-bottom: 1px solid var(--color-border-2);
}

.evidence-matrix-row {
  font-size: 13px;
  border-bottom: 1px solid var(--color-border-2);
}

.evidence-matrix-row:last-child {
  border-bottom: none;
}

.evidence-matrix-row.is-missing {
  background: rgba(var(--orange-1), 0.2);
}

.evidence-matrix-row.is-fail {
  background: rgba(var(--red-1), 0.15);
}

.col-kind {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.kind-dot {
  flex-shrink: 0;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--color-border-3);
}

.evidence-matrix-row.is-pass .kind-dot {
  background: rgb(var(--green-6));
}

.evidence-matrix-row.is-fail .kind-dot {
  background: rgb(var(--red-6));
}

.evidence-matrix-row.is-missing .kind-dot {
  background: rgb(var(--orange-6));
}

.kind-name {
  font-weight: 600;
  color: var(--color-text-1);
}

.row-summary {
  margin: 0 0 6px;
  line-height: 1.5;
  color: var(--color-text-2);
  word-break: break-word;
}

.row-tool {
  margin-top: 6px;
  font-size: 12px;
}

.report-link {
  margin-top: 4px;
  padding: 0;
  height: auto;
  color: rgb(var(--primary-6));
}

.row-empty {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.col-gate {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.gate-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: fit-content;
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 600;
  border: 1px solid transparent;
}

.gate-pill.is-pass {
  color: rgb(var(--green-6));
  background: rgba(var(--green-1), 0.8);
  border-color: rgba(var(--green-6), 0.25);
}

.gate-pill.is-fail {
  color: rgb(var(--red-6));
  background: rgba(var(--red-1), 0.8);
  border-color: rgba(var(--red-6), 0.25);
}

.gate-msg {
  font-size: 12px;
  line-height: 1.45;
  color: rgb(var(--red-6));
  word-break: break-word;
}

.col-time {
  font-size: 12px;
  line-height: 1.45;
}

.evidence-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
}
.metric-chip {
  font-size: 12px;
  padding: 1px 6px;
  border: 1px solid var(--color-border-2);
  background: #f7f8fa;
  font-variant-numeric: tabular-nums;
}
.metric-chip.is-ok {
  color: #00b42a;
  border-color: #b7f0c0;
  background: #e8ffea;
}
.metric-chip.is-warn {
  color: #f53f3f;
  border-color: #fdcdc5;
  background: #ffece8;
}

.coverage-diff-callout {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  padding: 14px 16px;
  margin-bottom: 16px;
  border: 1px solid var(--color-border-2, #e5e6eb);
  background: #fff;
}
.coverage-diff-callout-main {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  min-width: 0;
}
.coverage-diff-callout-rate {
  font-size: 28px;
  font-weight: 600;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
}
.coverage-diff-callout-rate.is-ok {
  color: #00b42a;
}
.coverage-diff-callout-rate.is-bad {
  color: #f53f3f;
}
.coverage-diff-callout-title {
  font-size: 14px;
  font-weight: 600;
}
.coverage-diff-callout-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.coverage-diff-callout-metrics {
  margin-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 12px;
  color: var(--color-text-2);
  font-variant-numeric: tabular-nums;
}
.coverage-diff-callout-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.coverage-diff-cta-wrap {
  display: inline-block;
}
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 4px;
}

.metric-chip {
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--color-text-2);
  background: var(--color-fill-2);
  padding: 2px 8px;
}

.muted {
  color: var(--color-text-3);
}

@media (max-width: 1200px) {
  .evidence-kpi-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .evidence-matrix-head {
    display: none;
  }

  .evidence-matrix-row {
    grid-template-columns: 1fr 1fr;
    gap: 8px 12px;
  }

  .col-kind {
    grid-column: 1 / -1;
  }

  .col-body {
    grid-column: 1 / -1;
  }
}

@media (max-width: 768px) {
  .gate-strip {
    flex-direction: column;
    align-items: flex-start;
  }

  .evidence-kpi-row {
    grid-template-columns: 1fr;
  }

  .evidence-matrix-row {
    grid-template-columns: 1fr;
  }
}
</style>
