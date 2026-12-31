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
              · {{ profileSourceLabel(evalResult.profile_source) }}
              · on_fail={{ qualityOnFailLabel(evalResult.on_fail) || evalResult.on_fail }}
            </span>
          </div>
          <div class="gate-strip-stats">
            <span class="gate-stat is-pass">通过 {{ gateStats.passed }}</span>
            <span class="gate-stat is-warn">缺失 {{ gateStats.missing }}</span>
            <span class="gate-stat is-fail">未过 {{ gateStats.failed }}</span>
            <span v-if="gateStats.waived" class="gate-stat is-warn">已豁免 {{ gateStats.waived }}</span>
          </div>
          <a-button
            v-if="canManageWaivers && failedGateReasons.length"
            type="outline"
            size="small"
            @click="openWaiverDialog"
          >
            申请例外
          </a-button>
          <a-button
            v-if="canManageBaselines && findingBaselineEligibleKinds.length"
            type="outline"
            size="small"
            @click="openFindingBaselineDialog"
          >
            接受 finding 基线
          </a-button>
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
                            · {{ profileSourceLabel(evalResult.profile_source) }}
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
                        v-if="failedGateReasons.length"
                        class="reason-chips"
                        :class="`tone-${evalResult.result}`"
                      >
                        <a-tooltip
                          v-for="(r, idx) in failedGateReasons"
                          :key="idx"
                          :content="gateReasonTooltip(r)"
                        >
                          <span class="reason-chip">
                            <strong>{{ evidenceKindLabel(r.kind) }}</strong>
                            <span
                              v-for="(pair, pi) in gateComparePairs(r)"
                              :key="pi"
                              class="gate-pair"
                            >
                              <template v-if="pair.actual || pair.expected">
                                <span class="gate-actual">{{ pair.actual || '—' }}</span>
                                <span class="gate-arrow" aria-hidden="true">→</span>
                                <span class="gate-expect">{{ pair.expected || '—' }}</span>
                              </template>
                              <span v-else class="gate-expect">{{ pair.label }}</span>
                            </span>
                          </span>
                        </a-tooltip>
                      </div>

                      <div v-if="waivedGateReasons.length" class="reason-chips tone-warn">
                        <a-tooltip
                          v-for="(r, idx) in waivedGateReasons"
                          :key="`waived-${idx}`"
                          :content="waiverTooltip(r)"
                        >
                          <span class="reason-chip">
                            <strong>{{ evidenceKindLabel(r.kind) }}</strong>
                            <span class="gate-expect">已豁免</span>
                          </span>
                        </a-tooltip>
                      </div>

                      <section v-if="activeWaivers.length" class="waiver-list">
                        <div class="waiver-list-head">当前生效的质量门禁例外</div>
                        <div v-for="w in activeWaivers" :key="w.id" class="waiver-row">
                          <span class="waiver-kind">{{ evidenceKindLabel(w.kind) }}</span>
                          <span class="waiver-meta">
                            {{ w.owner }} · 至 {{ formatWaiverTime(w.expires_at) }}
                          </span>
                          <span class="waiver-reason">{{ w.reason }}</span>
                          <a-button
                            v-if="canManageWaivers"
                            size="mini"
                            type="text"
                            status="danger"
                            @click="revokeQualityWaiver(w)"
                          >
                            撤销
                          </a-button>
                        </div>
                      </section>

                      <section v-if="pendingWaivers.length" class="waiver-list">
                        <div class="waiver-list-head">待审批的质量门禁例外</div>
                        <div v-for="w in pendingWaivers" :key="w.id" class="waiver-row">
                          <span class="waiver-kind">{{ evidenceKindLabel(w.kind) }}</span>
                          <span class="waiver-meta">
                            {{ w.created_by }} 申请 · 至 {{ formatWaiverTime(w.expires_at) }}
                          </span>
                          <span class="waiver-reason">{{ w.reason }}</span>
                          <a-button
                            v-if="canManageWaivers && w.created_by !== (token?.user_name || '')"
                            size="mini"
                            type="text"
                            @click="approveQualityWaiver(w)"
                          >
                            批准
                          </a-button>
                          <span v-else class="gate-expect">等待另一管理员审批</span>
                        </div>
                      </section>

                      <section v-if="findingBaselineSummaries.length" class="waiver-list">
                        <div class="waiver-list-head">Finding baseline</div>
                        <div v-for="b in findingBaselineSummaries" :key="b.kind" class="waiver-row">
                          <span class="waiver-kind">{{ evidenceKindLabel(b.kind) }}</span>
                          <span class="waiver-meta">
                            {{ b.owner }} · 至 {{ formatWaiverTime(b.expires_at) }}
                          </span>
                          <template v-if="!b.warning">
                            <span class="waiver-meta">
                              已接受 {{ b.accepted }} · 新增 {{ b.new }}（严重 {{ b.new_critical }} / 高危 {{ b.new_high }}）
                            </span>
                            <span v-if="b.oldest_first_seen_at" class="waiver-meta">
                              最早发现 {{ formatWaiverTime(b.oldest_first_seen_at) }}
                            </span>
                          </template>
                          <span v-else class="waiver-reason">{{ b.warning }}</span>
                          <a-button
                            v-if="canManageBaselines && b.baseline_id"
                            size="mini"
                            type="text"
                            status="danger"
                            @click="revokeFindingBaseline(b)"
                          >
                            撤销
                          </a-button>
                        </div>
                      </section>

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
                              相对基线改动行：文件清单优先，点开再看源码色条（未覆盖文件置顶）
                            </p>
                            <div class="coverage-diff-callout-metrics">
                              <span v-if="coverageLinePct != null">全量行覆盖 {{ coverageLinePct }}%</span>
                              <span v-if="coverageBranchPct != null">分支 {{ coverageBranchPct }}%</span>
                            </div>
                          </div>
                        </div>
                        <div class="coverage-diff-callout-actions">
                          <template v-if="namedReports(coverageEvidence).length">
                            <a-button
                              v-for="(rep, i) in namedReports(coverageEvidence)"
                              :key="rep.name"
                              :type="i === 0 ? 'primary' : 'secondary'"
                              @click="openCoverageReport(coverageEvidence, rep)"
                            >
                              {{ reportButtonLabel(rep) }}
                            </a-button>
                          </template>
                          <a-button
                            v-else-if="coverageEvidence.has_report"
                            type="primary"
                            @click="openCoverageReport(coverageEvidence, { name: '', title: '报告' })"
                          >
                            查看报告
                          </a-button>
                          <a-tooltip v-else content="暂无报告：插件上传后会出现在这里">
                            <span class="coverage-diff-cta-wrap">
                              <a-button disabled>查看报告</a-button>
                            </span>
                          </a-tooltip>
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
                          v-for="kind in coreEvidenceKinds"
                          :key="kind"
                          class="evidence-matrix-row"
                          :class="evidenceCardClass(kind)"
                        >
                          <div class="col-kind">
                            <span class="kind-dot" />
                            <span class="kind-name">{{ evidenceKindLabel(kind) }}</span>
                          </div>
                          <div class="col-status">
                            <template v-if="latestByKind[kind]">
                              <a-tag
                                size="small"
                                :color="evidenceUploadTagColor(latestByKind[kind])"
                              >
                                {{ evidenceStatusLabel(latestByKind[kind].status) }}
                              </a-tag>
                              <a-tag
                                v-if="kind === 'signature' && latestByKind[kind].metrics"
                                size="small"
                                :color="signatureVerified(latestByKind[kind]) ? 'green' : 'orangered'"
                              >
                                {{ signatureVerified(latestByKind[kind]) ? '已验证' : '未验证' }}
                              </a-tag>
                            </template>
                            <a-tag v-else size="small" color="gray">未上报</a-tag>
                          </div>
                          <div class="col-body">
                            <template v-if="latestByKind[kind]">
                              <p class="row-summary">{{ latestByKind[kind].summary || '已上报，无摘要' }}</p>
                              <div
                                v-if="Object.keys(latestByKind[kind].metrics || {}).length"
                                class="evidence-metrics"
                              >
                                <template v-for="(val, key) in latestByKind[kind].metrics" :key="key">
                                  <span
                                    v-if="formatMetricLabel(kind, key, val)"
                                    class="metric-chip"
                                    :class="metricChipClass(kind, key, val)"
                                  >
                                    {{ formatMetricLabel(kind, key, val) }}
                                  </span>
                                </template>
                              </div>
                              <div class="row-tool muted">{{ latestByKind[kind].tool || '-' }}</div>
                              <template v-if="kind === 'coverage'">
                                <template v-if="namedReports(latestByKind[kind]).length">
                                  <a-button
                                    v-for="rep in namedReports(latestByKind[kind])"
                                    :key="rep.name"
                                    type="text"
                                    size="mini"
                                    class="report-link"
                                    @click="openCoverageReport(latestByKind[kind], rep)"
                                  >
                                    {{ reportButtonLabel(rep) }}
                                  </a-button>
                                </template>
                                <a-button
                                  v-else-if="latestByKind[kind].has_report"
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  @click="openCoverageReport(latestByKind[kind], { name: '', title: '报告' })"
                                >
                                  查看报告
                                </a-button>
                              </template>
                              <a-tooltip
                                v-else-if="kind === 'image_scan'"
                                :content="
                                  latestByKind[kind].has_report
                                    ? '按包看升级建议与 CVE 明细'
                                    : '暂无明细报告：需 image_scan 注入 environment_id 并重新扫描'
                                "
                              >
                                <a-button
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  :disabled="!latestByKind[kind].has_report"
                                  @click="openImageScanFrom(latestByKind[kind])"
                                >
                                  查看漏洞明细
                                </a-button>
                              </a-tooltip>
                              <a-tooltip
                                v-else-if="kind === 'sast'"
                                :content="
                                  latestByKind[kind].has_report
                                    ? '按规则看修复建议与 file:line 明细'
                                    : '暂无明细报告：需 go_sast 注入 environment_id 并重新扫描'
                                "
                              >
                                <a-button
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  :disabled="!latestByKind[kind].has_report"
                                  @click="openSastFrom(latestByKind[kind])"
                                >
                                  查看 SAST 明细
                                </a-button>
                              </a-tooltip>
                              <a-tooltip
                                v-else-if="kind === 'sca'"
                                :content="
                                  latestByKind[kind].has_report
                                    ? '按模块看升级建议与 OSV 明细'
                                    : '暂无明细报告：需 go_sca 注入 environment_id 并重新扫描'
                                "
                              >
                                <a-button
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  :disabled="!latestByKind[kind].has_report"
                                  @click="openScaFrom(latestByKind[kind])"
                                >
                                  查看 SCA 明细
                                </a-button>
                              </a-tooltip>
                              <a-tooltip
                                v-else-if="kind === 'unit_test'"
                                :content="
                                  latestByKind[kind].has_report
                                    ? '查看失败用例与本地复现/修复提示'
                                    : '暂无明细：需 go_unit_test 注入 environment_id 后重新上报'
                                "
                              >
                                <a-button
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  :disabled="!latestByKind[kind].has_report"
                                  @click="openUnitTestFrom(latestByKind[kind])"
                                >
                                  查看用例明细
                                </a-button>
                              </a-tooltip>
                              <a-tooltip
                                v-else-if="kind === 'code_quality'"
                                :content="
                                  latestByKind[kind].has_report
                                    ? '按 linter 看异味与 file:line 修复建议'
                                    : '暂无明细：需 go_code_quality 注入 environment_id 后重新上报'
                                "
                              >
                                <a-button
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  :disabled="!latestByKind[kind].has_report"
                                  @click="openCodeQualityFrom(latestByKind[kind])"
                                >
                                  查看质量明细
                                </a-button>
                              </a-tooltip>
                              <a-tooltip
                                v-else-if="kind === 'sbom'"
                                :content="
                                  latestByKind[kind].has_report
                                    ? '浏览组件清单，配合 SCA/镜像扫描核对版本'
                                    : '暂无明细：需 sbom 注入 environment_id 后重新上报'
                                "
                              >
                                <a-button
                                  type="text"
                                  size="mini"
                                  class="report-link"
                                  :disabled="!latestByKind[kind].has_report"
                                  @click="openSbomFrom(latestByKind[kind])"
                                >
                                  查看 SBOM
                                </a-button>
                              </a-tooltip>
                              <a-button
                                v-else-if="latestByKind[kind].has_report"
                                type="text"
                                size="mini"
                                class="report-link"
                                @click="openEvidenceReport(latestByKind[kind])"
                              >
                                {{
                                  kind === 'signature' && !signatureVerified(latestByKind[kind])
                                    ? '查看校验日志'
                                    : '查看报告'
                                }}
                              </a-button>
                              <a-button
                                v-for="rep in extraReports(latestByKind[kind])"
                                :key="rep.name"
                                type="text"
                                size="mini"
                                class="report-link"
                                @click="openNamedReport(latestByKind[kind], rep)"
                              >
                                {{ reportButtonLabel(rep) }}
                              </a-button>
                            </template>
                            <span v-else class="row-empty">尚未上报证据，流水线或插件上报后将展示在此</span>
                          </div>
                          <div class="col-gate">
                            <template v-if="kindResultMap[kind]">
                              <a-tooltip
                                :content="
                                  kindResultMap[kind].passed
                                    ? '已满足门禁阈值'
                                    : gateReasonTooltip(kindResultMap[kind])
                                "
                              >
                                <span
                                  class="gate-pill"
                                  :class="kindResultMap[kind].passed ? 'is-pass' : 'is-fail'"
                                >
                                  {{ kindResultMap[kind].passed ? '通过' : '未过' }}
                                </span>
                              </a-tooltip>
                              <div
                                v-if="!kindResultMap[kind].passed"
                                class="gate-compare"
                              >
                                <div
                                  v-for="(pair, pi) in gateComparePairs(kindResultMap[kind])"
                                  :key="pi"
                                  class="gate-pair"
                                >
                                  <template v-if="pair.actual || pair.expected">
                                    <span class="gate-actual">{{ pair.actual || '—' }}</span>
                                    <span class="gate-arrow" aria-hidden="true">→</span>
                                    <span class="gate-expect">{{ pair.expected || '—' }}</span>
                                  </template>
                                  <span v-else class="gate-expect">{{ pair.label }}</span>
                                </div>
                              </div>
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
                        <div
                          v-for="ev in verifyEvidenceRows"
                          :key="ev.id"
                          class="evidence-matrix-row is-neutral"
                        >
                          <div class="col-kind">
                            <span class="kind-dot" />
                            <span class="kind-name">{{ verifyMiscKindLabel(ev.metrics?.misc_kind) }}</span>
                          </div>
                          <div class="col-status">
                            <a-tag size="small" :color="evidenceUploadTagColor(ev)">
                              {{ evidenceStatusLabel(ev.status) }}
                            </a-tag>
                          </div>
                          <div class="col-body">
                            <p class="row-summary">{{ verifyEvidenceReport(ev).headline }}</p>
                            <div class="evidence-metrics">
                              <span v-if="verifyEvidenceReport(ev).targetUrl" class="metric-chip">
                                入口 {{ verifyEvidenceReport(ev).targetUrl }}
                              </span>
                              <span v-if="verifyEvidenceReport(ev).phase" class="metric-chip">
                                阶段 {{ applicationReleasePhaseLabel(verifyEvidenceReport(ev).phase) }}
                              </span>
                              <span v-if="verifyEvidenceReport(ev).environmentType" class="metric-chip">
                                {{ verifyEvidenceReport(ev).environmentType }}环境
                              </span>
                            </div>
                            <div class="row-tool muted">{{ ev.tool || '-' }}</div>
                            <a-button
                              type="text"
                              size="mini"
                              class="report-link"
                              @click="openVerifyReport(ev)"
                            >
                              查看报告
                            </a-button>
                          </div>
                          <div class="col-gate">
                            <span class="muted">-</span>
                          </div>
                          <div class="col-time muted">{{ formatTime(ev.recorded_at) }}</div>
                        </div>
                      </section>
                    </div>
                  </a-spin>
                </div>
              </a-tab-pane>
              <a-tab-pane key="sbom" title="SBOM 组件">
                <div class="page-panel">
                  <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px">
                    <span class="muted">
                      来自 SBOM components Job 插件 · 显示 {{ sbomComponents.length }} / {{ sbomTotal }} 个组件
                    </span>
                    <a-button size="small" :loading="sbomLoading" @click="loadSBOM">刷新</a-button>
                  </div>
                  <a-spin :loading="sbomLoading">
                    <a-empty v-if="!sbomComponents.length" description="暂无 SBOM 组件索引，请先运行 shipdeck-sbom-components Job" />
                    <div v-else class="waiver-list">
                      <div
                        v-for="c in sbomComponents"
                        :key="c.purl || `${c.name}:${c.version || ''}`"
                        class="waiver-row"
                      >
                        <span class="waiver-kind">{{ c.name }}</span>
                        <span class="waiver-meta">{{ c.version || '-' }} · {{ c.type || '-' }}</span>
                        <span class="waiver-reason">{{ c.purl || c.supplier || '' }}</span>
                      </div>
                    </div>
                  </a-spin>
                </div>
              </a-tab-pane>
              <a-tab-pane key="exposure" title="运行暴露面">
                <AppArtifactRuntimeExposurePanel
                  :report="exposureReport"
                  :loading="exposureLoading"
                  :include-instances="exposureIncludeInstances"
                  @refresh="loadExposure()"
                  @toggle-instances="toggleExposureInstances"
                />
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="制品不存在或无权访问" />
    </a-spin>

    <CoverageDiffDrawer
      v-model:visible="coverageDiffVisible"
      :report-name="coverageReportName"
      :evidence-id="coverageDiffEvidenceId"
      :repo-url="repoCtx.repoUrl"
      :git-sha="repoCtx.gitSha"
      :git-ref="repoCtx.gitRef"
      :repo-branch="repoCtx.repoBranch"
      :service-path="repoCtx.servicePath"
    />
    <ImageScanDrawer
      v-model:visible="imageScanVisible"
      :evidence-id="imageScanEvidenceId"
    />
    <SastFindingsDrawer
      v-model:visible="sastVisible"
      :evidence-id="sastEvidenceId"
      :repo-url="repoCtx.repoUrl"
      :git-sha="repoCtx.gitSha"
      :git-ref="repoCtx.gitRef"
      :repo-branch="repoCtx.repoBranch"
      :service-path="repoCtx.servicePath"
    />
    <ScaFindingsDrawer
      v-model:visible="scaVisible"
      :evidence-id="scaEvidenceId"
      :repo-url="repoCtx.repoUrl"
      :git-sha="repoCtx.gitSha"
      :git-ref="repoCtx.gitRef"
      :repo-branch="repoCtx.repoBranch"
      :service-path="repoCtx.servicePath"
    />
    <UnitTestDrawer
      v-model:visible="unitTestVisible"
      :evidence-id="unitTestEvidenceId"
      :repo-url="repoCtx.repoUrl"
      :git-sha="repoCtx.gitSha"
      :git-ref="repoCtx.gitRef"
      :repo-branch="repoCtx.repoBranch"
      :service-path="repoCtx.servicePath"
    />
    <CodeQualityDrawer
      v-model:visible="codeQualityVisible"
      :evidence-id="codeQualityEvidenceId"
      :repo-url="repoCtx.repoUrl"
      :git-sha="repoCtx.gitSha"
      :git-ref="repoCtx.gitRef"
      :repo-branch="repoCtx.repoBranch"
      :service-path="repoCtx.servicePath"
    />
    <SbomDrawer v-model:visible="sbomVisible" :evidence-id="sbomEvidenceId" />
    <a-drawer
      v-model:visible="verifyReportVisible"
      :width="720"
      :footer="false"
      :title="verifyReport?.title || '验证报告'"
      unmount-on-close
    >
      <template v-if="verifyReport">
        <div class="track-report-toolbar">
          <span class="is-muted">用例结果和下面的执行日志来自这次套件命令。</span>
          <a-button size="small" @click="askVerifyReport">
            <template #icon><icon-bulb /></template>
            让助手分析
          </a-button>
        </div>
        <VerifyReportBody :report="verifyReport" />
        <dl class="verify-report-facts">
          <div v-if="verifyReport.targetUrl">
            <dt>入口</dt>
            <dd>
              <a :href="verifyReport.targetUrl" target="_blank" rel="noopener noreferrer">
                {{ verifyReport.targetUrl }}
              </a>
            </dd>
          </div>
          <div v-if="verifyReport.phase">
            <dt>阶段</dt>
            <dd>{{ applicationReleasePhaseLabel(verifyReport.phase) }}</dd>
          </div>
          <div v-if="verifyReport.environmentType">
            <dt>环境</dt>
            <dd>{{ verifyReport.environmentType }}</dd>
          </div>
          <div v-if="verifyReport.gitSha">
            <dt>提交</dt>
            <dd><code>{{ verifyReport.gitSha }}</code></dd>
          </div>
          <div v-if="verifyReport.tool">
            <dt>工具</dt>
            <dd>{{ verifyReport.tool }}</dd>
          </div>
          <div v-if="verifyReport.recordedAt">
            <dt>记录时间</dt>
            <dd>{{ formatTime(verifyReport.recordedAt) }}</dd>
          </div>
        </dl>
      </template>
    </a-drawer>

    <a-modal
      v-model:visible="waiverDialogVisible"
      title="申请质量门禁例外"
      :ok-loading="waiverSubmitting"
      :on-before-ok="submitQualityWaiver"
    >
      <a-form layout="vertical">
        <p class="waiver-dialog-hint">
          例外只放宽当前服务在本环境下的指定检查项，不修改证据，也不改变门禁阈值；到期自动失效。
        </p>
        <a-form-item label="检查项" required>
          <a-select v-model="waiverForm.kind" placeholder="选择要豁免的检查项">
            <a-option
              v-for="kind in waiverKindOptions"
              :key="kind"
              :value="kind"
              :label="evidenceKindLabel(kind)"
            />
          </a-select>
        </a-form-item>
        <a-form-item label="负责人" required>
          <a-input v-model="waiverForm.owner" placeholder="谁对这个例外负责" />
        </a-form-item>
        <a-form-item label="到期时间" required>
          <a-date-picker
            v-model="waiverForm.expiresAt"
            show-time
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            placeholder="最长 90 天"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item label="原因" required>
          <a-textarea
            v-model="waiverForm.reason"
            placeholder="例如：存量高危漏洞在修复中，计划两周内升级依赖"
            :auto-size="{ minRows: 3, maxRows: 6 }"
          />
        </a-form-item>
        <a-form-item label="工单 / 审批链接">
          <a-input v-model="waiverForm.ticket" placeholder="可选，例如 SEC-123" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal
      v-model:visible="findingBaselineDialogVisible"
      title="接受存量 Finding 为基线"
      :ok-loading="findingBaselineSubmitting"
      :on-before-ok="submitFindingBaseline"
    >
      <a-form layout="vertical">
        <p class="waiver-dialog-hint">
          把当前制品该检查项已有的 finding 指纹接受为存量；只有超出 baseline 的新增 / 严重级变化才会按门禁阈值考核。到期后 baseline 自动失效。
        </p>
        <a-form-item label="检查项" required>
          <a-select v-model="findingBaselineForm.kind" placeholder="选择要接受的检查项">
            <a-option
              v-for="kind in findingBaselineEligibleKinds"
              :key="kind"
              :value="kind"
              :label="evidenceKindLabel(kind)"
            />
          </a-select>
        </a-form-item>
        <a-form-item label="负责人" required>
          <a-input v-model="findingBaselineForm.owner" placeholder="谁对这个 baseline 负责" />
        </a-form-item>
        <a-form-item label="到期时间" required>
          <a-date-picker
            v-model="findingBaselineForm.expiresAt"
            show-time
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            placeholder="最长 90 天"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item label="原因" required>
          <a-textarea
            v-model="findingBaselineForm.reason"
            placeholder="例如：历史存量，计划在两周内修复"
            :auto-size="{ minRows: 3, maxRows: 6 }"
          />
        </a-form-item>
        <a-form-item label="工单 / 审批链接">
          <a-input v-model="findingBaselineForm.ticket" placeholder="可选，例如 SEC-123" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, defineComponent, h, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconBulb, IconCopy, IconLeft, IconRefresh, IconStorage } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import VerifyReportBody from '@/components/VerifyReportBody.vue'
import CoverageDiffDrawer from '@/components/CoverageDiffDrawer.vue'
import ImageScanDrawer from '@/components/ImageScanDrawer.vue'
import SastFindingsDrawer from '@/components/SastFindingsDrawer.vue'
import ScaFindingsDrawer from '@/components/ScaFindingsDrawer.vue'
import UnitTestDrawer from '@/components/UnitTestDrawer.vue'
import CodeQualityDrawer from '@/components/CodeQualityDrawer.vue'
import SbomDrawer from '@/components/SbomDrawer.vue'
import AppArtifactRuntimeExposurePanel from '@/pages/develop/AppArtifactRuntimeExposurePanel.vue'
import { useAssistant } from '@/composables/useAssistant'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import { hasPerm } from '@/utils/perm'
import {
  ARTIFACT_EVIDENCE_KIND_OPTIONS,
  artifactStatusColor,
  artifactStatusLabel,
  artifactTypeLabel,
  ensureArtifactCatalog,
  evidenceKindLabel,
  evidenceStatusLabel,
  verifyEvidenceReport,
  verifyMiscKindLabel,
  qualityEvalColor,
  qualityEvalLabel,
  qualityOnFailLabel,
  shortDigest,
} from '@/utils/artifact'
import { criticalityLabel, ensureApplicationCatalog } from '@/utils/application'
import { applicationReleasePhaseLabel } from '@/utils/applicationRelease'

const profileSourceLabel = (src) => {
  const v = String(src || '').toLowerCase()
  if (v === 'space') return '空间加严'
  if (v === 'system') return '系统基线'
  return '系统基线'
}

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

const askVerifyReport = () => {
  const art = detail.value
  const report = verifyReport.value
  if (!art?.id || !report?.id) {
    Message.warning('报告未加载')
    return
  }
  assistant.open({
    namespace: art.namespace || token.value?.namespace_name || 'default',
    surface: 'verify_report',
    resource_kind: 'artifact',
    resource_id: art.id,
    hints: {
      evidence_ids: report.id,
      track_key: report.kind || '',
      track_label: report.title || '验证报告',
    },
    preset_prompt: '看这份验证报告：哪些检查没过，执行日志里的原因是什么，要改哪里才能让报告通过',
  })
}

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
const { activeTab } = useTabAnchor(['basic', 'evidence', 'sbom', 'exposure'])

const loading = ref(false)
const evidenceLoading = ref(false)
const evalLoading = ref(false)
const detail = ref(null)
const evidenceBundle = ref(null)
const evalResult = ref(null)
const activeWaivers = ref([])
const pendingWaivers = ref([])
const sbomComponents = ref([])
const sbomTotal = ref(0)
const sbomLoading = ref(false)
const exposureReport = ref(null)
const exposureLoading = ref(false)
const exposureIncludeInstances = ref(false)
const waiverDialogVisible = ref(false)
const waiverSubmitting = ref(false)
const waiverForm = reactive({
  kind: '',
  owner: '',
  expiresAt: '',
  reason: '',
  ticket: '',
})
const canManageWaivers = computed(() => hasPerm('mcenter.namespace:manage'))
const findingBaselineDialogVisible = ref(false)
const findingBaselineSubmitting = ref(false)
const findingBaselineForm = reactive({
  kind: '',
  owner: '',
  expiresAt: '',
  reason: '',
  ticket: '',
})
const canManageBaselines = computed(() => hasPerm('mcenter.namespace:manage'))
const coverageDiffVisible = ref(false)
const coverageReportName = ref('')
const unitTestVisible = ref(false)
const unitTestEvidenceId = ref('')
const codeQualityVisible = ref(false)
const codeQualityEvidenceId = ref('')
const sbomVisible = ref(false)
const sbomEvidenceId = ref('')
const coverageDiffEvidenceId = ref('')
const imageScanVisible = ref(false)
const imageScanEvidenceId = ref('')
const sastVisible = ref(false)
const sastEvidenceId = ref('')
const scaVisible = ref(false)
const scaEvidenceId = ref('')
/** 应用仓库上下文：供报告抽屉「在仓库打开」深链 */
const repoCtx = ref({
  repoUrl: '',
  repoBranch: '',
  gitSha: '',
  gitRef: '',
  servicePath: '',
})

async function loadRepoCtx() {
  const art = detail.value
  if (!art) {
    repoCtx.value = { repoUrl: '', repoBranch: '', gitSha: '', gitRef: '', servicePath: '' }
    return
  }
  const next = {
    repoUrl: '',
    repoBranch: '',
    gitSha: art.git_sha || '',
    gitRef: art.git_ref || '',
    servicePath: '',
  }
  const appId = art.application_id
  if (appId) {
    try {
      const app = await API.flow.ApplicationDetail(appId)
      next.repoUrl = app?.repo_url || ''
      next.repoBranch = app?.repo_branch || ''
    } catch {
      /* 无仓库权限时抽屉仍可看报告，只是不能跳转 */
    }
    if (art.service_id) {
      try {
        const svc = await API.flow.AppServiceDetail(appId, art.service_id)
        next.servicePath = String(svc?.path || '')
      .replace(/^\/+|\/+$/g, '')
      .replace(/^\.\//, '')
      } catch {
        /* ignore */
      }
    }
  }
  repoCtx.value = next
}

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

const coreEvidenceKinds = computed(() => evidenceKindOrder.value.filter((kind) => kind !== 'misc'))

const verifyEvidenceRows = computed(() => {
  const order = ['functional', 'api', 'e2e', 'integration', 'loadtest', 'dast']
  const trackKinds = new Set(order)
  const latest = new Map()
  for (const ev of evidenceBundle.value?.items || []) {
    if (ev?.kind !== 'misc') continue
    const key = ev.metrics?.misc_kind
    if (!key || trackKinds.has(key)) continue
    const prev = latest.get(key)
    if (!prev || String(ev.recorded_at || '') > String(prev.recorded_at || '')) latest.set(key, ev)
  }
  const rows = []
  for (const key of order) {
    if (latest.has(key)) rows.push(latest.get(key))
  }
  for (const [key, ev] of latest) {
    if (!order.includes(key)) rows.push(ev)
  }
  return rows
})

const verifyReportVisible = ref(false)
const verifyReport = ref(null)

function openVerifyReport(ev) {
  if (!ev) return
  verifyReport.value = verifyEvidenceReport(ev)
  verifyReportVisible.value = true
}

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

const failedGateReasons = computed(() =>
  (evalResult.value?.reasons || []).filter((r) => r && r.passed === false && !r.waived),
)
const waivedGateReasons = computed(() =>
  (evalResult.value?.reasons || []).filter((r) => r && r.waived === true),
)
const findingBaselineSummaries = computed(() => evalResult.value?.finding_baselines || [])
const findingBaselineEligibleKinds = computed(() => {
  const existing = new Set(findingBaselineSummaries.value.map((b) => b.kind))
  const out = []
  for (const r of failedGateReasons.value) {
    if (!r?.kind || !['sast', 'sca', 'image_scan'].includes(r.kind) || existing.has(r.kind) || out.includes(r.kind)) continue
    out.push(r.kind)
  }
  return out
})
const waiverKindOptions = computed(() => {
  const seen = new Set()
  const out = []
  for (const r of failedGateReasons.value) {
    if (!r?.kind || seen.has(r.kind)) continue
    seen.add(r.kind)
    out.push(r.kind)
  }
  return out
})

function formatWaiverTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

function waiverTooltip(r) {
  if (!r) return ''
  const owner = r.waiver_owner ? `负责人：${r.waiver_owner}` : '已豁免'
  const expires = r.waiver_expires_at ? `至 ${formatWaiverTime(r.waiver_expires_at)}` : ''
  const reason = r.waiver_reason ? `\n${r.waiver_reason}` : ''
  return `${owner}${expires ? ` · ${expires}` : ''}${reason}`
}

function defaultWaiverExpiry() {
  const d = new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

async function loadQualityWaivers() {
  const art = detail.value
  if (!art?.service_id || !art?.environment_id) {
    activeWaivers.value = []
    pendingWaivers.value = []
    return
  }
  try {
    const resp = await API.flow.ArtifactQualityWaivers({
      service_id: art.service_id,
      environment_id: art.environment_id,
    })
    const items = resp?.items || []
    activeWaivers.value = items.filter((w) => w.status === 'active')
    pendingWaivers.value = items.filter((w) => w.status === 'pending')
  } catch {
    activeWaivers.value = []
    pendingWaivers.value = []
  }
}

async function loadSBOM() {
  const art = detail.value
  if (!art?.id) {
    sbomComponents.value = []
    sbomTotal.value = 0
    return
  }
  sbomLoading.value = true
  try {
    const resp = await API.flow.ArtifactSBOMComponents({ artifact_id: art.id, limit: 200 })
    sbomComponents.value = resp?.items || []
    sbomTotal.value = resp?.total || 0
  } catch (e) {
    Message.error(e?.message || '加载 SBOM 组件失败')
  } finally {
    sbomLoading.value = false
  }
}

async function loadExposure(withInstances = exposureIncludeInstances.value) {
  const art = detail.value
  if (!art?.id) {
    exposureReport.value = null
    return
  }
  exposureLoading.value = true
  try {
    const resp = await API.flow.ArtifactRuntimeExposures(art.id, {
      include_instances: !!withInstances,
      include_inactive: false,
      page_size: 100,
    })
    exposureReport.value = resp?.items?.[0] || null
  } catch (e) {
    exposureReport.value = null
    Message.error(e?.message || '加载运行时暴露面失败')
  } finally {
    exposureLoading.value = false
  }
}

async function toggleExposureInstances() {
  const next = !exposureIncludeInstances.value
  exposureIncludeInstances.value = next
  if (next) await loadExposure(true)
}

function openWaiverDialog() {
  if (!canManageWaivers.value) return
  const failed = failedGateReasons.value
  if (!failed.length) {
    Message.info('当前没有可豁免的门禁失败项')
    return
  }
  waiverForm.kind = failed[0].kind
  waiverForm.owner = waiverForm.owner || token.value?.user_name || ''
  waiverForm.expiresAt = defaultWaiverExpiry()
  waiverForm.reason = ''
  waiverForm.ticket = ''
  waiverDialogVisible.value = true
}

async function submitQualityWaiver() {
  const art = detail.value
  if (!art) return false
  if (!waiverForm.kind) {
    Message.warning('请选择要豁免的检查项')
    return false
  }
  if (!String(waiverForm.owner || '').trim()) {
    Message.warning('请填写例外负责人')
    return false
  }
  if (!waiverForm.expiresAt) {
    Message.warning('请选择到期时间')
    return false
  }
  if (!String(waiverForm.reason || '').trim()) {
    Message.warning('请填写豁免原因')
    return false
  }
  const expires = new Date(String(waiverForm.expiresAt).replace(' ', 'T'))
  if (Number.isNaN(expires.getTime())) {
    Message.warning('到期时间格式不正确')
    return false
  }
  waiverSubmitting.value = true
  try {
    await API.flow.ArtifactQualityWaiverCreate({
      service_id: art.service_id,
      environment_id: art.environment_id,
      artifact_id: art.id,
      kind: waiverForm.kind,
      owner: String(waiverForm.owner).trim(),
      reason: String(waiverForm.reason).trim(),
      ticket: String(waiverForm.ticket || '').trim(),
      expires_at: expires.toISOString(),
    })
    Message.success('已提交质量门禁例外申请，等待另一名空间管理员批准')
    waiverDialogVisible.value = false
    await Promise.all([refreshEval(), loadQualityWaivers()])
    return true
  } catch (e) {
    Message.error(e?.message || '申请质量门禁例外失败')
    return false
  } finally {
    waiverSubmitting.value = false
  }
}

function approveQualityWaiver(w) {
  if (!w?.id) return
  Modal.warning({
    title: '批准质量门禁例外',
    content: `批准后，${evidenceKindLabel(w.kind)} 的已豁免项将立刻参与门禁判断；有效期至 ${formatWaiverTime(w.expires_at)}。`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.flow.ArtifactQualityWaiverApprove(w.id)
        Message.success('已批准质量门禁例外')
        await Promise.all([refreshEval(), loadQualityWaivers()])
      } catch (e) {
        Message.error(e?.message || '批准质量门禁例外失败')
      }
    },
  })
}

function revokeQualityWaiver(w) {
  if (!w?.id) return
  Modal.warning({
    title: '撤销质量门禁例外',
    content: `撤销后，${evidenceKindLabel(w.kind)} 的门禁判断将立即恢复。`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.flow.ArtifactQualityWaiverRevoke(w.id)
        Message.success('已撤销质量门禁例外')
        await Promise.all([refreshEval(), loadQualityWaivers()])
      } catch (e) {
        Message.error(e?.message || '撤销质量门禁例外失败')
      }
    },
  })
}

function openFindingBaselineDialog() {
  if (!canManageBaselines.value) return
  const kinds = findingBaselineEligibleKinds.value
  if (!kinds.length) {
    Message.info('当前没有可接受为基线的 finding 失败项')
    return
  }
  findingBaselineForm.kind = kinds[0]
  findingBaselineForm.owner = findingBaselineForm.owner || token.value?.user_name || ''
  findingBaselineForm.expiresAt = defaultWaiverExpiry()
  findingBaselineForm.reason = ''
  findingBaselineForm.ticket = ''
  findingBaselineDialogVisible.value = true
}

async function submitFindingBaseline() {
  const art = detail.value
  if (!art) return false
  if (!findingBaselineForm.kind) {
    Message.warning('请选择要接受的检查项')
    return false
  }
  if (!String(findingBaselineForm.owner || '').trim()) {
    Message.warning('请填写基线负责人')
    return false
  }
  if (!findingBaselineForm.expiresAt) {
    Message.warning('请选择到期时间')
    return false
  }
  if (!String(findingBaselineForm.reason || '').trim()) {
    Message.warning('请填写基线原因')
    return false
  }
  const expires = new Date(String(findingBaselineForm.expiresAt).replace(' ', 'T'))
  if (Number.isNaN(expires.getTime())) {
    Message.warning('到期时间格式不正确')
    return false
  }
  findingBaselineSubmitting.value = true
  try {
    await API.flow.ArtifactFindingBaselineCreate({
      service_id: art.service_id,
      environment_id: art.environment_id,
      kind: findingBaselineForm.kind,
      source_artifact_id: art.id,
      owner: String(findingBaselineForm.owner).trim(),
      reason: String(findingBaselineForm.reason).trim(),
      ticket: String(findingBaselineForm.ticket || '').trim(),
      expires_at: expires.toISOString(),
    })
    Message.success('已接受当前 finding 为基线')
    findingBaselineDialogVisible.value = false
    await refreshEval()
    return true
  } catch (e) {
    Message.error(e?.message || '接受 finding 基线失败')
    return false
  } finally {
    findingBaselineSubmitting.value = false
  }
}

function revokeFindingBaseline(b) {
  if (!b?.baseline_id) return
  Modal.warning({
    title: '撤销 Finding baseline',
    content: `撤销后，${evidenceKindLabel(b.kind)} 将恢复按全量 finding 计数评估。`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.flow.ArtifactFindingBaselineRevoke(b.baseline_id)
        Message.success('已撤销 Finding baseline')
        await refreshEval()
      } catch (e) {
        Message.error(e?.message || '撤销 Finding baseline 失败')
      }
    },
  })
}

function gateComparePairs(r) {
  if (!r || r.passed) return []
  const actuals = String(r.actual || '')
    .split(/[，,]/)
    .map((s) => s.trim())
    .filter(Boolean)
  const expecteds = String(r.expected || '')
    .split(/[，,]/)
    .map((s) => s.trim())
    .filter(Boolean)
  const n = Math.max(actuals.length, expecteds.length)
  if (n === 0) {
    return [{ label: shortGateMessage(r.message) || '未达标' }]
  }
  const pairs = []
  for (let i = 0; i < n; i += 1) {
    pairs.push({
      actual: actuals[i] || '',
      expected: expecteds[i] || '',
    })
  }
  return pairs
}

function shortGateMessage(msg) {
  if (!msg) return ''
  // 兼容旧版「标题（当前…）」长句：只取标题
  const cut = String(msg).split('（')[0].trim()
  return cut || String(msg)
}

function gateReasonTooltip(r) {
  if (!r) return ''
  const titles = String(r.message || '')
    .split('；')
    .map((s) => shortGateMessage(s))
    .filter(Boolean)
  const pairs = gateComparePairs(r)
  const lines = pairs.map((p) => {
    if (p.actual || p.expected) {
      return `${p.actual || '—'} → ${p.expected || '—'}`
    }
    return p.label || ''
  }).filter(Boolean)
  const head = titles.join('；')
  if (head && lines.length) return `${head}\n${lines.join('\n')}`
  return head || lines.join('\n') || '未通过门禁'
}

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
  let waived = 0
  for (const kind of evidenceKindOrder.value) {
    const kr = kindResultMap.value[kind]
    const hasEvidence = !!latestByKind.value[kind]
    if (!hasEvidence) {
      missing += 1
      continue
    }
    if (kr?.passed === false) {
      if (kr?.waived) waived += 1
      else failed += 1
    } else if (kr?.passed === true) passed += 1
    else if (hasEvidence) passed += 1
  }
  return { passed, failed, missing, waived }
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
  if (v && typeof v === 'object') return ''
  return String(v)
}

function formatMetricLabel(kind, key, val) {
  if (kind === 'signature' && key === 'verified') {
    return val === true || val === 'true' ? '校验结果=已通过' : '校验结果=未通过'
  }
  if (kind === 'coverage' && typeof val === 'number') {
    const pct = rateToPct(val)
    const names = {
      line_rate: '全量行覆盖',
      branch_rate: '分支覆盖',
      diff_rate: '增量覆盖',
    }
    if (names[key] && pct != null) return `${names[key]} ${pct}%`
  }
  const text = formatMetric(val)
  if (!text) return ''
  return `${key}=${text}`
}

function metricChipClass(kind, key, val) {
  if (kind === 'signature' && key === 'verified') {
    return val === true || val === 'true' ? 'is-ok' : 'is-warn'
  }
  if (kind !== 'coverage' || typeof val !== 'number') return ''
  if (key === 'diff_rate' || key === 'line_rate') {
    return val >= 0.8 ? 'is-ok' : 'is-warn'
  }
  return ''
}

function signatureVerified(ev) {
  const v = ev?.metrics?.verified
  return v === true || v === 'true'
}

function evidenceUploadTagColor(ev) {
  if (!ev) return 'gray'
  if (ev.status === 'succeeded') return 'arcoblue'
  if (ev.status === 'skipped') return 'gray'
  return 'orangered'
}

function namedReports(ev) {
  return (ev?.reports || []).filter((rep) => rep && rep.name)
}

function extraReports(ev) {
  if (!ev || ev.kind === 'coverage') return []
  return namedReports(ev).slice(1)
}

function reportButtonLabel(rep) {
  const title = String(rep?.title || '报告')
  return title.startsWith('查看') ? title : `查看${title}`
}

function openCoverageReport(ev, rep) {
  if (!ev?.id) return
  coverageReportName.value = rep?.name || ''
  coverageDiffEvidenceId.value = ev.id
  coverageDiffVisible.value = true
}

function openNamedReport(ev, rep) {
  if (!ev?.id || !rep?.name) return
  window.open(API.flow.ArtifactEvidenceReportPath(ev.id, false, rep.name), '_blank', 'noopener,noreferrer')
}

function openImageScanFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无漏洞明细：请为 image_scan 注入 environment_id 后重新扫描')
    return
  }
  imageScanEvidenceId.value = ev.id
  imageScanVisible.value = true
}

function openSastFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无 SAST 明细：请为 go_sast 注入 environment_id 后重新扫描')
    return
  }
  sastEvidenceId.value = ev.id
  sastVisible.value = true
}

function openScaFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无 SCA 明细：请为 go_sca 注入 environment_id 后重新扫描')
    return
  }
  scaEvidenceId.value = ev.id
  scaVisible.value = true
}

function openUnitTestFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无单测明细：请为 go_unit_test 注入 environment_id 后重新上报')
    return
  }
  unitTestEvidenceId.value = ev.id
  unitTestVisible.value = true
}

function openCodeQualityFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无质量明细：请为 go_code_quality 注入 environment_id 后重新上报')
    return
  }
  codeQualityEvidenceId.value = ev.id
  codeQualityVisible.value = true
}

function openSbomFrom(ev) {
  if (!ev?.id) return
  if (!ev.has_report) {
    Message.warning('暂无 SBOM 明细：请为 sbom 注入 environment_id 后重新上报')
    return
  }
  sbomEvidenceId.value = ev.id
  sbomVisible.value = true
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
    await loadRepoCtx()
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
    evidenceBundle.value = await API.flow.ArtifactEvidenceList(id, { history: true })
    evalResult.value = await API.flow.ArtifactQualityEval(id)
    await loadQualityWaivers()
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
    } else if (activeTab.value === 'sbom') {
      await loadSBOM()
    } else if (activeTab.value === 'exposure') {
      await loadExposure()
    } else {
      await loadQualityWaivers()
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
  if (tab === 'sbom') loadSBOM()
  if (tab === 'exposure') loadExposure()
})

async function bootstrap() {
  await loadDetail()
  // 门禁条的「通过/缺失/未过」依赖 evidenceBundle.latest；
  // 不能只在 evidence Tab 才加载，否则首屏基础信息会显示「缺失 9」。
  await loadEvidence()
  // 直接打开 ?tab=sbom 时 activeTab 初始就是 sbom，watch 不会触发，需在此主动加载。
  if (activeTab.value === 'sbom') await loadSBOM()
  // 直接 ?tab=exposure 深链不会触发 watch，需主动加载。
  if (activeTab.value === 'exposure') await loadExposure()
}

onMounted(bootstrap)

watch(
  () => [route.query.report, evidenceBundle.value],
  () => {
    const id = String(route.query.report || '')
    if (!id || activeTab.value !== 'evidence') return
    const ev = (evidenceBundle.value?.items || []).find((item) => item.id === id)
    if (ev) openVerifyReport(ev)
  },
)

watch(
  () => String(route.params.id || ''),
  async (id, prev) => {
    if (!id || id === prev) return
    evidenceBundle.value = null
    evalResult.value = null
    activeWaivers.value = []
    pendingWaivers.value = []
    sbomComponents.value = []
    sbomTotal.value = 0
    exposureReport.value = null
    exposureIncludeInstances.value = false
    detail.value = null
    await bootstrap()
  },
)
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
  cursor: default;
}

.reason-chip strong {
  color: var(--color-text-1);
}

.reason-chip .gate-pair {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  padding: 0 6px;
  border-left: 1px solid var(--color-border-2);
  font-variant-numeric: tabular-nums;
}

.reason-chip .gate-pair:first-of-type {
  border-left: none;
  padding-left: 0;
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

.track-report-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.verify-report-facts {
  margin: 0;
}

.verify-report-facts div {
  display: grid;
  grid-template-columns: 72px 1fr;
  gap: 8px;
  padding: 8px 0;
  border-top: 1px solid var(--color-border-2);
  font-size: 13px;
}

.verify-report-facts dt {
  color: var(--color-text-3);
}

.verify-report-facts dd {
  margin: 0;
  word-break: break-all;
}

.verify-report-facts a {
  color: rgb(var(--link-6));
  text-decoration: none;
}

.verify-report-facts a:hover {
  text-decoration: underline;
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
  cursor: default;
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

.gate-compare {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 2px;
}

.gate-pair {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px;
  font-size: 12px;
  line-height: 1.4;
  font-variant-numeric: tabular-nums;
}

.gate-actual {
  color: rgb(var(--red-6));
  font-weight: 600;
}

.gate-arrow {
  color: var(--color-text-4);
  font-weight: 400;
}

.gate-expect {
  color: var(--color-text-3);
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

.waiver-list {
  margin: 12px 0 16px;
  padding: 10px 14px;
  border: 1px solid #ffd8a8;
  background: #fff8ed;
}

.waiver-list-head {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.waiver-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 5px 0;
  font-size: 12px;
  border-top: 1px dashed #ffe0b2;
}

.waiver-row:first-of-type {
  border-top: 0;
}

.waiver-kind {
  font-weight: 600;
  color: var(--color-text-1);
}

.waiver-meta {
  color: var(--color-text-3);
}

.waiver-reason {
  flex: 1 1 240px;
  color: var(--color-text-2);
}

.waiver-dialog-hint {
  margin: 0 0 14px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-3);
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
