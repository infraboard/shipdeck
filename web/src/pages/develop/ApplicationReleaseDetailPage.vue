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
              <h1 class="detail-hero-title">{{ detail.name || '发版单' }}</h1>
              <a-tag size="medium" :color="applicationReleaseStatusColor(detail.status)">
                {{ applicationReleaseStatusLabel(detail.status) }}
              </a-tag>
              <a-tag v-if="detail.outcome" size="medium" color="purple">
                {{ applicationReleaseOutcomeLabel(detail.outcome) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc detail-hero-meta">
              <span class="meta-with-tip">
                {{ applicationReleasePathProfileLabel(detail.path_profile) }}
                <HelpTip :text="FIELD_TIPS.pathProfile" />
              </span>
              <span v-if="detail.change_kind && detail.change_kind !== 'code'" class="meta-sep">·</span>
              <span v-if="detail.change_kind && detail.change_kind !== 'code'" class="meta-with-tip">
                {{ applicationReleaseChangeKindLabel(detail.change_kind) }}
                <HelpTip :text="FIELD_TIPS.changeKind" />
              </span>
              <span v-if="detail.change_ref" class="meta-sep">·</span>
              <span v-if="detail.change_ref" class="mono">{{ detail.change_ref }}</span>
              <span v-if="detail.current_stage_key" class="meta-sep">·</span>
              <span v-if="detail.current_stage_key" class="meta-with-tip">
                当前 {{ envLabel(detail.current_stage_key) }}
                <HelpTip :text="FIELD_TIPS.focusEnv" />
              </span>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button :loading="loading" @click="loadDetail">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <PermAction
              v-if="detail.status === 'draft'"
              code="mdeploy.release:write"
            >
              <template #default="{ disabled }">
                <a-button :disabled="disabled" @click="goEditDraft">
                  编辑草稿
                </a-button>
              </template>
            </PermAction>
            <PermAction
              v-if="detail.status === 'draft'"
              code="mdeploy.release:write"
              :block-reason="startBlockReason"
            >
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" :loading="acting" @click="doStart">
                  启动发版
                </a-button>
              </template>
            </PermAction>
            <PermAction
              v-if="detail.status === 'in_progress'"
              code="mdeploy.release:write"
            >
              <template #default="{ disabled }">
                <a-button :disabled="disabled" :loading="acting" @click="openCloseModal">
                  关单
                </a-button>
              </template>
            </PermAction>
            <a-tooltip
              v-if="detail.status === 'in_progress'"
              content="跳转到需要审批才能发布的环境准入工单列表；也可在本页焦点环境直接「准入通过」。"
            >
              <a-button @click="$router.push({ name: 'ApplicationReleaseApprovalList' })">
                准入待办
              </a-button>
            </a-tooltip>
          </div>
        </section>

        <NextStepPanel
          v-if="nextStepGuide"
          :type="nextStepGuide.type"
          :title="nextStepGuide.title"
          :description="nextStepGuide.description"
          :hint="nextStepGuide.hint"
          :steps="nextStepGuide.steps"
          :current-step="nextStepGuide.currentStep"
          steps-aria-label="本环境发版路径"
        >
          <template #actions>
            <PermAction
              v-if="nextStepGuide.cta?.needsWrite"
              code="mdeploy.release:write"
              :block-reason="nextStepGuide.cta.blockReason || ''"
            >
              <template #default="{ disabled }">
                <a-button
                  type="primary"
                  size="small"
                  :disabled="disabled"
                  :loading="acting"
                  @click="runNextStepCta"
                >
                  {{ nextStepGuide.cta.label }}
                </a-button>
              </template>
            </PermAction>
            <a-tooltip
              v-else-if="nextStepGuide.cta?.blockReason"
              :content="nextStepGuide.cta.blockReason"
            >
              <span class="disabled-btn-wrap">
                <a-button type="primary" size="small" disabled>
                  {{ nextStepGuide.cta.label }}
                </a-button>
              </span>
            </a-tooltip>
            <a-button
              v-else-if="nextStepGuide.cta"
              type="primary"
              size="small"
              @click="runNextStepCta"
            >
              {{ nextStepGuide.cta.label }}
            </a-button>
            <a-button
              v-if="nextStepGuide.secondaryCta"
              type="outline"
              size="small"
              @click="runNextStepSecondary"
            >
              {{ nextStepGuide.secondaryCta.label }}
            </a-button>
            <span
              v-if="nextStepGuide.cta?.blockReason"
              class="next-step-inline-block"
            >
              {{ nextStepGuide.cta.blockReason }}
            </span>
          </template>
        </NextStepPanel>

        <div class="detail-body">
          <div class="detail-blocks">
            <section class="detail-block page-panel">
              <h3 class="detail-block-title">基础信息</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">
                    涉及应用
                    <HelpTip :text="FIELD_TIPS.application" />
                  </div>
                  <div class="detail-field-value">
                    <router-link
                      v-if="primaryApplicationId"
                      class="primary-link"
                      :to="{
                        name: 'AppDetail',
                        params: { id: primaryApplicationId },
                        query: { tab: 'release' },
                      }"
                    >
                      {{ appLabel }}
                    </router-link>
                    <span v-else>{{ appLabel }}</span>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">
                    成员服务
                    <HelpTip :text="FIELD_TIPS.members" />
                  </div>
                  <div class="detail-field-value">
                    <template v-if="detail.members?.length">
                      <template v-for="(m, i) in detail.members" :key="m.service_id">
                        <span v-if="i">、</span>
                        <router-link
                          v-if="serviceDetailTo(m)"
                          class="primary-link"
                          :to="serviceDetailTo(m)"
                        >
                          {{ memberDisplayName(m) }}
                        </router-link>
                        <span v-else>{{ memberDisplayName(m) }}</span>
                      </template>
                    </template>
                    <span v-else>-</span>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">创建人</div>
                  <div class="detail-field-value">{{ detail.create_by || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">
                    备注
                    <HelpTip :text="FIELD_TIPS.remark" />
                  </div>
                  <div class="detail-field-value" :class="{ 'is-muted': !detail.remark }">
                    {{ detail.remark || '-' }}
                  </div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">ID</div>
                  <div class="detail-field-value mono">{{ detail.id }}</div>
                </div>
              </div>
            </section>

            <section class="detail-block page-panel">
              <div class="detail-block-head">
                <div class="detail-block-title-row">
                  <h3 class="detail-block-title">环境阶段</h3>
                  <a-popover
                    trigger="click"
                    position="bl"
                    :content-style="{ padding: '16px 18px', maxWidth: '460px' }"
                  >
                    <span
                      class="section-help-trigger"
                      role="button"
                      tabindex="0"
                      aria-label="查看环境阶段操作说明"
                    >
                      <icon-question-circle class="section-help-icon" />
                    </span>
                    <template #content>
                      <div class="release-guide-pop">
                        <div class="release-guide-pop-kicker">服务怎么发版</div>
                        <div class="release-guide-pop-title">用发版单把服务发到各个环境</div>
                        <p class="release-guide-pop-desc">
                          发版单记录「这次要发哪些服务、按什么顺序走哪些环境」。
                          上方每个环节是一个环境；带「焦点」的是当前正在发的环境。
                          点环节可切换查看；真正操作在下方各服务那一行。
                        </p>

                        <div class="release-guide-concepts">
                          <div class="release-guide-concept">
                            <span class="release-guide-concept-key">选版本</span>
                            <span class="release-guide-concept-val">给每个服务指定要发布的构建版本</span>
                          </div>
                          <div class="release-guide-concept">
                            <span class="release-guide-concept-key">记现状</span>
                            <span class="release-guide-concept-val">发版前记下线上版本，出问题可回退</span>
                          </div>
                          <div class="release-guide-concept">
                            <span class="release-guide-concept-key">去发布</span>
                            <span class="release-guide-concept-val">打开发布流程，把新版本推到该环境</span>
                          </div>
                          <div class="release-guide-concept">
                            <span class="release-guide-concept-key">晋升制品</span>
                            <span class="release-guide-concept-val">把本单同源制品登记到下一环境（逻辑登记或推送），不等于推进</span>
                          </div>
                          <div class="release-guide-concept">
                            <span class="release-guide-concept-key">确认通过</span>
                            <span class="release-guide-concept-val">验证通过后：先晋升再「通过并推进」；推进只切焦点</span>
                          </div>
                        </div>

                        <template v-if="nextStepGuide">
                          <div class="release-guide-pop-divider" />
                          <div class="release-guide-now-label">你现在可以做</div>
                          <div class="release-guide-now-title">{{ nextStepGuide.title }}</div>
                          <p class="release-guide-pop-desc">{{ nextStepGuide.description }}</p>
                          <ol
                            v-if="nextStepGuide.steps?.length"
                            class="release-guide-pop-steps"
                          >
                            <li v-for="(s, i) in nextStepGuide.steps" :key="i">
                              {{ s }}{{ i === nextStepGuide.currentStep ? '（当前）' : '' }}
                            </li>
                          </ol>
                          <p v-if="nextStepGuide.hint" class="release-guide-pop-hint">
                            {{ nextStepGuide.hint }}
                          </p>
                        </template>
                      </div>
                    </template>
                  </a-popover>
                </div>
                <p class="detail-block-sub">{{ selectedStagePathHint }}</p>
              </div>

              <div v-if="stages.length" class="stage-path" role="tablist" aria-label="环境阶段">
                <template v-for="(s, idx) in stages" :key="s.stage_key">
                  <button
                    type="button"
                    role="tab"
                    class="stage-path-node"
                    :class="{
                      'is-selected': s.stage_key === selectedStageKey,
                      'is-focus': s.stage_key === detail.current_stage_key,
                      'is-done': s.status === 'passed' || s.status === 'skipped',
                    }"
                    :aria-selected="s.stage_key === selectedStageKey"
                    @click="selectStage(s.stage_key)"
                  >
                    <span class="stage-path-order">{{ s.order || idx + 1 }}</span>
                    <span class="stage-path-name">{{ envLabel(s.environment_id) }}</span>
                    <a-tag
                      v-if="s.stage_key === detail.current_stage_key"
                      size="small"
                      color="arcoblue"
                      class="stage-path-focus-tag"
                    >
                      焦点
                    </a-tag>
                    <a-tag
                      size="small"
                      :color="applicationReleaseStageStatusColor(s.status)"
                      class="stage-path-status-tag"
                    >
                      {{ applicationReleaseStageStatusLabel(s.status) }}
                    </a-tag>
                    <span class="stage-path-progress" :title="stageProgressTitle(s)">
                      <template v-if="stageIsRollingBack(s)">
                        {{ stageProgress(s).rolled_back }}/{{ stageProgress(s).total }}
                      </template>
                      <template v-else>
                        {{ stageProgress(s).completed }}/{{ stageProgress(s).total }}
                      </template>
                    </span>
                  </button>
                  <span v-if="idx < stages.length - 1" class="stage-path-arrow" aria-hidden="true">→</span>
                </template>
              </div>

              <div v-if="!stages.length" class="is-muted">暂无环境阶段</div>
              <div v-else-if="!selectedStage" class="is-muted">未找到选中阶段</div>
              <div v-else class="stage-card-list">
                <article
                  v-for="(record, idx) in [selectedStage]"
                  :key="record.stage_key"
                  class="stage-card"
                  :class="{
                    'is-focus': record.stage_key === detail.current_stage_key,
                    'is-inactive': !!stageInactiveReason(record),
                  }"
                >
                  <header class="stage-card-head">
                    <div class="stage-card-title">
                      <span class="stage-card-order">{{ record.order || stageOrderOf(record) || idx + 1 }}</span>
                      <div class="stage-card-title-text">
                        <div class="stage-card-name-row">
                          <h4 class="stage-card-name">{{ envLabel(record.environment_id) }}</h4>
                          <span class="stage-status-with-tip">
                            <a-tag
                              size="small"
                              :color="applicationReleaseStageStatusColor(record.status)"
                            >
                              {{ applicationReleaseStageStatusLabel(record.status) }}
                            </a-tag>
                            <a-popover
                              trigger="click"
                              position="bl"
                              :content-style="{ padding: '12px 14px', maxWidth: '440px' }"
                            >
                              <span
                                class="section-help-trigger"
                                role="button"
                                tabindex="0"
                                aria-label="查看阶段状态说明"
                              >
                                <icon-question-circle class="section-help-icon" />
                              </span>
                              <template #content>
                                <div class="status-guide-pop">
                                  <div class="status-guide-pop-title">阶段状态说明</div>
                                  <p class="status-guide-pop-path">
                                    流转：{{ APPLICATION_RELEASE_STAGE_LIFECYCLE_PATH }}
                                  </p>
                                  <div class="status-guide-pop-list">
                                    <div
                                      v-for="opt in APPLICATION_RELEASE_STAGE_STATUS_OPTIONS"
                                      :key="opt.value"
                                      class="status-guide-pop-item"
                                      :class="{ 'is-current': record.status === opt.value }"
                                    >
                                      <div class="status-guide-pop-label">
                                        <a-tag
                                          size="small"
                                          :color="applicationReleaseStageStatusColor(opt.value)"
                                        >
                                          {{ opt.label }}
                                        </a-tag>
                                        <a-tag
                                          v-if="record.status === opt.value"
                                          size="small"
                                          color="arcoblue"
                                          class="status-guide-pop-current"
                                        >
                                          当前
                                        </a-tag>
                                      </div>
                                      <div class="status-guide-pop-detail">
                                        {{ opt.hint || opt.detail || '—' }}
                                      </div>
                                    </div>
                                  </div>
                                </div>
                              </template>
                            </a-popover>
                          </span>
                          <span
                            v-if="record.stage_key === detail.current_stage_key"
                            class="meta-with-tip"
                          >
                            <a-tag size="small" color="arcoblue">焦点</a-tag>
                            <HelpTip :text="FIELD_TIPS.focusTag" />
                          </span>
                        </div>
                        <p v-if="stageInactiveReason(record)" class="stage-card-idle">
                          {{ stageInactiveReason(record) }}
                        </p>
                        <p v-else class="stage-card-scope">
                          {{ stageCardScopeText }}
                        </p>
                      </div>
                    </div>
                    <div
                      v-if="hasStageActions(record)"
                      class="stage-card-actions-wrap"
                    >
                      <div class="stage-card-actions">
                        <template v-for="act in stageActionPlan(record).primary" :key="act.op">
                          <a-tooltip
                            :content="act.tip || act.blockReason || ''"
                            :disabled="!(act.tip || act.blockReason)"
                          >
                            <PermAction
                              code="mdeploy.release:write"
                              :block-reason="act.blockReason"
                            >
                              <template #default="{ disabled }">
                                <a-button
                                  :type="act.type || 'secondary'"
                                  :status="act.status"
                                  :disabled="disabled"
                                  :loading="acting"
                                  @click="runStageOp(record, act.op)"
                                >
                                  {{ act.label }}
                                </a-button>
                              </template>
                            </PermAction>
                          </a-tooltip>
                        </template>
                        <a-dropdown
                          v-if="stageActionPlan(record).more.length"
                          trigger="click"
                          position="br"
                        >
                          <a-button type="text" class="stage-more-btn">
                            <template #icon><icon-more-vertical /></template>
                            更多
                          </a-button>
                          <template #content>
                            <template
                              v-for="act in stageActionPlan(record).more"
                              :key="act.op"
                            >
                              <PermAction
                                code="mdeploy.release:write"
                                :block-reason="act.blockReason"
                              >
                                <template #default="{ disabled }">
                                  <a-doption
                                    :disabled="disabled"
                                    :class="{ 'is-danger-opt': act.status === 'warning' }"
                                    :title="act.tip || act.blockReason || ''"
                                    @click="runStageOp(record, act.op)"
                                  >
                                    <span>{{ act.label }}</span>
                                    <span v-if="act.blockReason" class="more-block-hint">
                                      {{ act.blockReason }}
                                    </span>
                                  </a-doption>
                                </template>
                              </PermAction>
                            </template>
                          </template>
                        </a-dropdown>
                      </div>
                      <p v-if="stagePrimaryBlockHint(record)" class="stage-action-hint">
                        {{ stagePrimaryBlockHint(record) }}
                      </p>
                    </div>
                  </header>

                  <div class="stage-metrics">
                    <div class="stage-metric">
                      <div class="stage-metric-label">
                        准入
                        <HelpTip :text="FIELD_TIPS.admission" />
                      </div>
                      <div class="stage-metric-value">
                        <a-tag size="small" :color="admissionColor(record.admission)">
                          {{ applicationReleaseAdmissionLabel(record.admission) }}
                        </a-tag>
                        <span
                          v-if="admissionOf(record)?.ticket_id"
                          class="mono muted ticket-hint"
                        >
                          Ticket {{ shortId(admissionOf(record).ticket_id) }}
                          <template v-if="admissionOf(record).provider">
                            · {{ applicationReleaseApprovalProviderLabel(admissionOf(record).provider) }}
                          </template>
                        </span>
                      </div>
                    </div>
                    <div class="stage-metric">
                      <div class="stage-metric-label">
                        制品
                        <HelpTip :text="FIELD_TIPS.artifact" />
                      </div>
                      <div class="stage-metric-value">
                        <span
                          class="stage-metric-count"
                          :class="{ 'is-ok': stageProgress(record).bound === stageProgress(record).total && stageProgress(record).total > 0 }"
                        >
                          {{ stageProgress(record).bound }}/{{ stageProgress(record).total }}
                        </span>
                        <span class="muted">已绑定</span>
                      </div>
                    </div>
                    <div class="stage-metric">
                      <div class="stage-metric-label">
                        基线
                        <HelpTip :text="FIELD_TIPS.baseline" />
                      </div>
                      <div class="stage-metric-value">
                        <span
                          class="stage-metric-count"
                          :class="{
                            'is-ok':
                              stageProgress(record).baselined === stageProgress(record).total &&
                              stageProgress(record).total > 0,
                          }"
                        >
                          {{ stageProgress(record).baselined }}/{{ stageProgress(record).total }}
                        </span>
                        <span class="muted">已采集</span>
                      </div>
                    </div>
                    <div class="stage-metric">
                      <div class="stage-metric-label">
                        <template v-if="stageIsRollingBack(record)">回滚</template>
                        <template v-else>发布</template>
                        <HelpTip :text="stageIsRollingBack(record) ? FIELD_TIPS.remediation : FIELD_TIPS.execution" />
                      </div>
                      <div class="stage-metric-value">
                        <template v-if="stageIsRollingBack(record)">
                          <span
                            class="stage-metric-count"
                            :class="{
                              'is-ok':
                                stageProgress(record).rolled_back === stageProgress(record).total &&
                                stageProgress(record).total > 0 &&
                                !stageProgress(record).rollback_failed &&
                                !stageProgress(record).rolling,
                              'is-warn':
                                stageProgress(record).rolling > 0 ||
                                stageProgress(record).rollback_failed > 0,
                            }"
                          >
                            {{ stageProgress(record).rolled_back }}/{{ stageProgress(record).total }}
                          </span>
                          <span class="muted">已回滚</span>
                          <span v-if="stageProgress(record).rolling" class="muted">
                            · {{ stageProgress(record).rolling }} 进行中
                          </span>
                          <span v-if="stageProgress(record).rollback_failed" class="svc-sub is-danger">
                            · {{ stageProgress(record).rollback_failed }} 失败
                          </span>
                          <span v-if="stageProgress(record).rollback_pending" class="muted">
                            · {{ stageProgress(record).rollback_pending }} 待回滚
                          </span>
                        </template>
                        <template v-else>
                          <span
                            class="stage-metric-count"
                            :class="{
                              'is-ok':
                                stageProgress(record).completed === stageProgress(record).total &&
                                stageProgress(record).total > 0,
                            }"
                          >
                            {{ stageProgress(record).completed }}/{{ stageProgress(record).total }}
                          </span>
                          <span class="muted">已办结</span>
                          <span
                            v-if="stageIsRollingBack(record) && stageProgress(record).rolled_back"
                            class="muted"
                          >
                            · {{ stageProgress(record).rolled_back }} 已回滚
                          </span>
                          <span
                            v-if="stageProgress(record).opened !== stageProgress(record).completed"
                            class="muted"
                          >
                            · {{ stageProgress(record).opened }} 已开会话
                          </span>
                        </template>
                        <router-link
                          v-if="promoteTaskId(record)"
                          class="primary-link"
                          :to="{
                            name: 'PipelineTaskDetail',
                            params: { id: promoteTaskId(record) },
                          }"
                        >
                          晋升
                        </router-link>
                      </div>
                    </div>
                  </div>

                  <p
                    v-if="(record.required_phases || []).length > 1"
                    class="phase-flow-hint muted"
                  >
                    {{ stageWaveText(record) }}
                  </p>

                  <div class="stage-rollout" :class="{ 'is-phase-step': (record.required_phases || []).length > 1 }">
                    <div class="stage-rollout-label">
                      {{ (record.required_phases || []).length > 1 ? `这一步 · ${applicationReleasePhaseLabel(currentReleasePhase(record))}` : '发布方式' }}
                      <HelpTip :text="FIELD_TIPS.rollout" />
                    </div>
                    <div class="stage-rollout-value">
                      <span v-if="phaseOpenBlock(record)" class="phase-flow-block">
                        {{ phaseOpenBlock(record) }}
                      </span>
                      <template v-if="rolloutOf(record).kind === 'full_link' || rolloutOf(record).kind === 'mixed'">
                        <a-tag size="small" color="purple">全链路</a-tag>
                        <a-tag
                          v-if="rolloutOf(record).sessionType"
                          size="small"
                          color="arcoblue"
                        >
                          {{ releaseSessionTypeLabel(rolloutOf(record).sessionType) }}
                        </a-tag>
                        <span>白名单 {{ admitRuleText(executionOf(record)) }}</span>
                        <span class="muted">
                          {{ executionOf(record)?.entry_gateway_synced ? '入口已生效' : '入口未生效' }}
                        </span>
                        <span v-if="executionOf(record)?.traffic_text">{{ executionOf(record).traffic_text }}</span>
                        <span v-if="rolloutOf(record).kind === 'mixed'" class="muted">
                          另有 {{ rolloutOf(record).outside }} 个服务各自发布，类型见下表。
                        </span>
                        <router-link
                          v-if="(currentReleasePhase(record) !== 'pre' && currentReleasePhase(record) !== 'gray') && (activePhaseOf(record)?.execution_ref?.release_program_id || executionOf(record)?.release_program_id)"
                          class="primary-link"
                          :to="{
                            name: 'ReleaseProgramDetail',
                            params: { id: activePhaseOf(record)?.execution_ref?.release_program_id || executionOf(record).release_program_id },
                          }"
                        >
                          去全链路
                        </router-link>
                      </template>
                      <template v-else-if="rolloutOf(record).kind === 'separate'">
                        <span>各自发布</span>
                        <span class="muted">每个服务单独放量，类型见下表。</span>
                      </template>
                      <template v-else>
                        <span class="muted">{{ unsetRolloutText(record) }}</span>
                        <PermAction
                          v-if="showFullLinkChoice(record)"
                          code="mdeploy.release:write"
                          :block-reason="stageOpBlockReason(record, 'open_full_link')"
                        >
                          <template #default="{ disabled }">
                            <a-button
                              :type="fullLinkButtonType(record)"
                              :disabled="disabled"
                              :loading="acting"
                              @click="openExecModal(record, null, { preferFullLink: true })"
                            >
                              走全链路
                            </a-button>
                          </template>
                        </PermAction>
                      </template>
                    </div>
                  </div>

                  <div class="stage-services">
                    <div class="stage-services-head">
                      <div class="stage-services-titles">
                        <span class="stage-services-title">成员服务进度</span>
                        <span class="stage-services-hint muted">
                          {{ artifactHeadHint(record) }}
                        </span>
                      </div>
                      <div class="stage-services-head-actions">
                        <template v-if="canCompleteRemediationOnStage(record)">
                          <a-tag size="small" color="purple">
                            {{ applicationReleaseRemediationModeLabel(remediation.mode) }}
                          </a-tag>
                          <a-tag
                            size="small"
                            :color="remediation.status === 'completed' ? 'green' : 'orangered'"
                          >
                            {{ applicationReleaseRemediationStatusLabel(remediation.status) }}
                          </a-tag>
                          <PermAction code="mdeploy.release:write">
                            <template #default="{ disabled }">
                              <a-tooltip
                                :content="completeRemediationBlockReason(record) || '全部成员回滚办结后点此收口'"
                                :disabled="!completeRemediationBlockReason(record) && !disabled"
                              >
                                <span>
                                  <a-button
                                    type="outline"
                                    size="small"
                                    :disabled="disabled || !!completeRemediationBlockReason(record)"
                                    :loading="acting"
                                    @click="doCompleteRemediation"
                                  >
                                    完成补救
                                  </a-button>
                                </span>
                              </a-tooltip>
                            </template>
                          </PermAction>
                        </template>
                        <a-tooltip
                          v-if="showLatestArtifacts(record)"
                          content="把起点环境每个服务改成最新可用制品。已手选的会被盖掉，不会自动发布。后面的环境不再更换。"
                        >
                          <span class="latest-art-wrap">
                            <a-button
                              :loading="acting"
                              @click="fillLatestArtifacts(record)"
                            >
                              用最新制品
                            </a-button>
                          </span>
                        </a-tooltip>
                      </div>
                    </div>
                    <div v-if="!stageServiceRows(record).length" class="stage-services-empty is-muted">
                      本发版单暂无成员服务
                    </div>
                    <div v-else class="stage-service-table-wrap">
                      <table class="stage-service-table">
                        <thead>
                          <tr>
                            <th>服务</th>
                            <th>
                              发布类型
                              <HelpTip :text="FIELD_TIPS.memberSessionType" />
                            </th>
                            <th>
                              发布状态
                              <HelpTip :text="FIELD_TIPS.execution" />
                            </th>
                            <th>
                              制品
                              <HelpTip :text="FIELD_TIPS.artifact" />
                            </th>
                            <th>
                              部署单元
                              <HelpTip :text="FIELD_TIPS.servingUnit" />
                            </th>
                            <th>
                              基线
                              <HelpTip :text="FIELD_TIPS.baseline" />
                            </th>
                            <th>
                              门禁
                              <HelpTip :text="FIELD_TIPS.gate" />
                            </th>
                            <th class="col-ops">行操作</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr
                            v-for="row in visibleStageRows(record)"
                            :key="row.service_id"
                            :class="{ 'is-blocked': row.gate_blocked }"
                          >
                            <td class="col-service">
                              <div class="svc-name">
                                <router-link
                                  v-if="serviceDetailTo(row)"
                                  class="primary-link"
                                  :to="serviceDetailTo(row)"
                                >
                                  {{ row.display_name }}
                                </router-link>
                                <template v-else>{{ row.display_name }}</template>
                              </div>
                              <div v-if="row.role === 'entry'" class="svc-meta">
                                <a-tag size="small" color="purple">入口</a-tag>
                              </div>
                              <div class="svc-next muted">{{ row.next_hint }}</div>
                            </td>
                            <td class="col-release-type">
                              <template v-if="row.formal_session_type">
                                <a-tag size="small" color="arcoblue">
                                  {{ releaseSessionTypeLabel(row.formal_session_type) }}
                                </a-tag>
                                <div v-if="row.program_id" class="svc-sub">
                                  <a-tag size="small">全链路</a-tag>
                                </div>
                              </template>
                              <a-tag v-else-if="row.live_aligned" size="small" color="green">
                                免发
                              </a-tag>
                              <span v-else class="is-muted">未开</span>
                            </td>
                            <td class="col-release-status">
                              <template v-if="row.rem_observe && hasMemberRemediationFace(row)">
                                <a-tag
                                  size="small"
                                  :color="applicationReleaseMemberRemediationStatusColor(row.remediation_status)"
                                >
                                  {{ applicationReleaseMemberRemediationStatusLabel(row.remediation_status) }}
                                </a-tag>
                                <div v-if="row.progress_hint" class="muted svc-sub">
                                  {{ row.progress_hint }}
                                </div>
                                <div
                                  v-if="row.rem_version_diff === true"
                                  class="svc-sub is-danger"
                                >
                                  相对基线有 Diff
                                </div>
                                <div
                                  v-else-if="row.rem_version_diff === false"
                                  class="svc-sub muted"
                                >
                                  相对基线无 Diff
                                </div>
                                <div v-if="row.rem_session_id" class="svc-sub">
                                  <router-link
                                    class="primary-link"
                                    :to="releaseSessionDetailRoute(row.rem_session_id)"
                                  >
                                    本场会话 {{ shortId(row.rem_session_id) }}
                                  </router-link>
                                </div>
                                <div
                                  v-else-if="row.session_id && (row.remediation_status === 'failed' || row.remediation_status === 'rolling' || row.remediation_status === 'done' || row.remediation_status === 'verified')"
                                  class="svc-sub"
                                >
                                  <router-link
                                    class="primary-link"
                                    :to="releaseSessionDetailRoute(row.session_id)"
                                  >
                                    本场会话 {{ shortId(row.session_id) }}
                                  </router-link>
                                  <span class="muted">（路径 B 不可用时走单元回滚）</span>
                                </div>
                              </template>
                              <template v-else-if="row.session_status && !(!row.rem_observe && isSessionPostRollbackFace(row.session_status))">
                                <a-tag
                                  size="small"
                                  :color="releaseSessionStatusColor(row.session_status)"
                                >
                                  {{ releaseSessionStatusLabel(row.session_status) }}
                                </a-tag>
                                <div v-if="row.progress_hint" class="muted svc-sub">
                                  {{ row.progress_hint }}
                                </div>
                                <div v-if="row.session_id" class="svc-sub">
                                  <router-link
                                    class="primary-link"
                                    :to="releaseSessionDetailRoute(row.session_id)"
                                  >
                                    会话 {{ shortId(row.session_id) }}
                                  </router-link>
                                </div>
                              </template>
                              <template v-else-if="row.session_id && !isSessionPostRollbackFace(row.session_status)">
                                <a-tag size="small" color="gold">已开会话</a-tag>
                                <div class="svc-sub">
                                  <router-link
                                    class="primary-link"
                                    :to="releaseSessionDetailRoute(row.session_id)"
                                  >
                                    会话 {{ shortId(row.session_id) }}
                                  </router-link>
                                </div>
                              </template>
                              <template v-else-if="row.live_aligned">
                                <a-tag size="small" color="green">已对齐</a-tag>
                                <div class="muted svc-sub">集群已是本单制品</div>
                              </template>
                              <span v-else class="is-muted">未开</span>
                            </td>
                            <td class="col-artifact">
                              <template v-if="row.artifact_id">
                                <router-link
                                  class="primary-link mono"
                                  :to="{ name: 'AppArtifactDetail', params: { id: row.artifact_id } }"
                                >
                                  {{ shortId(row.artifact_id) }}
                                </router-link>
                                <a-tooltip
                                  :content="artifactSourceTitle(row)"
                                  :disabled="!artifactSourceTitle(row)"
                                >
                                  <div class="svc-sub artifact-source muted">
                                    <template v-if="row.git_ref || row.git_sha">
                                      <span v-if="row.git_ref" class="artifact-ref">{{ row.git_ref }}</span>
                                      <span v-if="row.git_ref && row.git_sha" aria-hidden="true">·</span>
                                      <span v-if="row.git_sha" class="mono">{{ shortCommit(row.git_sha) }}</span>
                                    </template>
                                    <span v-else>未记录分支和提交</span>
                                  </div>
                                </a-tooltip>
                                <div
                                  v-if="row.lineage_label || row.phase_deploys?.length || row.deploy_label"
                                  class="svc-sub svc-status-tags"
                                >
                                  <a-tag v-if="row.lineage_label" size="small" :color="row.lineage_color">
                                    {{ row.lineage_label }}
                                  </a-tag>
                                  <template v-if="!row.rem_observe && row.phase_deploys?.length">
                                    <a-tooltip
                                      v-for="p in row.phase_deploys"
                                      :key="p.phase"
                                      :content="phaseDeployTagHint(p.state)"
                                    >
                                      <a-tag size="small" :color="phaseDeployTagColor(p.state)">
                                        {{ applicationReleasePhaseLabel(p.phase) }}部署
                                      </a-tag>
                                    </a-tooltip>
                                  </template>
                                  <a-tag v-else-if="row.deploy_label" size="small" :color="row.deploy_color">
                                    {{ row.deploy_label }}
                                  </a-tag>
                                </div>
                              </template>
                              <span v-else class="is-muted">未绑定</span>
                            </td>
                            <td class="col-serving">
                              <template v-if="row.serving_units?.length">
                                <div
                                  v-for="u in row.serving_units"
                                  :key="u.deploy_unit_id"
                                  class="svc-sub serving-unit-row"
                                >
                                  <router-link
                                    class="primary-link"
                                    :to="{ name: 'DeployUnitDetail', params: { id: u.deploy_unit_id } }"
                                  >
                                    {{ u.name || shortId(u.deploy_unit_id) }}
                                  </router-link>
                                  <span v-if="u.slot_role" class="muted"> · {{ u.slot_role }}</span>
                                  <a-tag
                                    size="small"
                                    :color="u.is_active ? 'green' : 'gray'"
                                    class="serving-tag"
                                  >
                                    {{ u.is_active ? (u.weight_percent > 0 ? `接流 ${u.weight_percent}%` : '接流') : '旁路' }}
                                  </a-tag>
                                </div>
                              </template>
                              <span v-else class="is-muted">未登记</span>
                            </td>
                            <td>
                              <template v-if="row.baseline_ok">
                                <template v-if="row.baseline_artifact_id">
                                  <router-link
                                    class="mono"
                                    :to="{
                                      name: 'AppArtifactDetail',
                                      params: { id: row.baseline_artifact_id },
                                    }"
                                  >
                                    {{ shortId(row.baseline_artifact_id) }}
                                  </router-link>
                                  <a-tooltip
                                    :content="baselineArtifactTitle(row)"
                                    :disabled="!baselineArtifactTitle(row)"
                                  >
                                    <div class="svc-sub artifact-source muted">
                                      <template v-if="row.baseline_tag || row.baseline_digest">
                                        <span v-if="row.baseline_tag" class="artifact-ref">{{
                                          row.baseline_tag
                                        }}</span>
                                        <span
                                          v-if="row.baseline_tag && row.baseline_digest"
                                          aria-hidden="true"
                                        >·</span>
                                        <span v-if="row.baseline_digest" class="mono">{{
                                          shortDigestHex(row.baseline_digest)
                                        }}</span>
                                      </template>
                                      <span v-else>已记下制品，点 Id 查看详情</span>
                                    </div>
                                  </a-tooltip>
                                </template>
                                <div
                                  v-else-if="row.baseline_tag"
                                  class="mono muted"
                                >
                                  {{ row.baseline_tag }}
                                </div>
                                <div v-else class="muted">无制品记录（空基线）</div>
                                <div class="svc-sub svc-status-tags">
                                  <a-tag size="small" color="green">已采集</a-tag>
                                </div>
                              </template>
                              <span v-else class="is-muted">未采集</span>
                            </td>
                            <td>
                              <a-tag
                                v-if="row.gate_label"
                                size="small"
                                :color="row.gate_color"
                              >
                                {{ row.gate_label }}
                              </a-tag>
                              <a-tooltip
                                v-if="row.gate_quality_eval"
                                :content="gateEvalDetailText(row.gate_quality_eval)"
                              >
                                <div class="svc-sub gate-eval-meta">
                                  {{ row.gate_quality_eval.profile_name || row.gate_quality_eval.profile_id || '门禁策略' }}
                                  · {{ row.gate_quality_eval.criticality || '-' }}
                                  · {{ (row.gate_quality_eval.reasons || []).length }} 条原因
                                </div>
                              </a-tooltip>
                              <a-tooltip
                                v-if="row.gate_policy_monitor"
                                :content="gatePolicyMonitorText(row.gate_policy_monitor, row.gate_policy_enforced)"
                              >
                                <div class="svc-sub gate-eval-meta">
                                  策略{{ row.gate_policy_enforced ? '阻断' : '监控' }} {{ row.gate_policy_monitor.result || '-' }}
                                  <template v-if="row.gate_policy_monitor.rule_id">
                                    · {{ row.gate_policy_monitor.rule_id }}
                                  </template>
                                </div>
                              </a-tooltip>
                              <span v-if="!row.gate_label" class="is-muted">—</span>
                            </td>
                            <td class="col-ops">
                              <div
                                v-if="hasServiceRowOps(record, row)"
                                class="svc-row-ops"
                              >
                                <template
                                  v-for="act in serviceRowActionPlan(record, row).primary"
                                  :key="act.key"
                                >
                                  <PermAction
                                    :code="act.perm || 'mdeploy.release:write'"
                                    :block-reason="act.blockReason"
                                  >
                                    <template #default="{ disabled }">
                                      <a-button
                                        type="text"
                                        :disabled="
                                          disabled ||
                                          (!!actingRowKey &&
                                            act.loadingKey &&
                                            actingRowKey !== act.loadingKey)
                                        "
                                        :loading="
                                          !!act.loadingKey && actingRowKey === act.loadingKey
                                        "
                                        @click="act.run()"
                                      >
                                        {{ act.label }}
                                      </a-button>
                                    </template>
                                  </PermAction>
                                </template>
                                <a-dropdown
                                  v-if="serviceRowActionPlan(record, row).more.length"
                                  trigger="click"
                                  position="br"
                                >
                                  <a-button type="text" class="svc-more-btn">
                                    <template #icon><icon-more-vertical /></template>
                                    更多
                                  </a-button>
                                  <template #content>
                                    <template
                                      v-for="act in serviceRowActionPlan(record, row).more"
                                      :key="act.key"
                                    >
                                      <PermAction
                                        :code="act.perm || 'mdeploy.release:write'"
                                        :block-reason="act.blockReason"
                                      >
                                        <template #default="{ disabled }">
                                          <a-doption
                                            :disabled="disabled"
                                            @click="act.run()"
                                          >
                                            {{ act.label }}
                                          </a-doption>
                                        </template>
                                      </PermAction>
                                    </template>
                                  </template>
                                </a-dropdown>
                              </div>
                              <span v-else class="is-muted">—</span>
                            </td>
                          </tr>
                          <tr v-if="hiddenStageRowCount(record) > 0" class="stage-services-more">
                            <td colspan="8">
                              <a-button type="text" size="small" @click="showMoreStageRows(record)">
                                展开更多服务（已显示 {{ visibleStageRows(record).length }} / {{ stageServiceRows(record).length }}）
                              </a-button>
                            </td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div class="stage-tracks">
                    <div class="stage-tracks-head">
                      <div class="stage-tracks-titles">
                      <div class="stage-tracks-title-row">
                        <span class="stage-tracks-title">{{ stageTracksTitle(record) }}</span>
                        <a-popover
                          trigger="click"
                          position="bl"
                          :content-style="{ padding: '16px 18px', maxWidth: '460px' }"
                        >
                          <span
                            class="section-help-trigger"
                            role="button"
                            tabindex="0"
                            aria-label="查看验证轨说明"
                          >
                            <icon-question-circle class="section-help-icon" />
                          </span>
                          <template #content>
                            <div class="release-guide-pop">
                              <div class="release-guide-pop-kicker">跟会话阶段绑定</div>
                              <div class="release-guide-pop-title">验证轨是什么？</div>
                              <p class="release-guide-pop-desc">
                                上面的环境管版本往哪走（开发 → 测试 → 生产）。
                                进了某个环境后，发布会话还可能走 <strong>预发 → 灰度白名单验证 → 正式</strong>。
                                验证轨跟<strong>当前这一步</strong>绑定：上面是预发，下面就是该环境的预发验证轨；灰度白名单验证、正式同理。过关不算到下一步。
                              </p>

                              <div class="release-guide-pop-divider" />
                              <div class="release-guide-now-label">和发布的关系</div>
                              <p class="release-guide-pop-desc">
                                它<strong>不是</strong>多开一条环境，也不会替代「去发布」。
                                预发、灰度白名单验证的必选没过，会话不能进入下一步；正式的必选没过，不能进入下一环境。
                              </p>

                              <div class="release-guide-concepts" style="margin-top: 12px">
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">看哪一步</span>
                                  <span class="release-guide-concept-val">
                                    成员表走到哪一步，下面只列出那一步的检查
                                  </span>
                                </div>
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">何时用</span>
                                  <span class="release-guide-concept-val">
                                    这一步需要留下证据：端到端、接口、联调、压测、安全等
                                  </span>
                                </div>
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">何时不用</span>
                                  <span class="release-guide-concept-val">
                                    预发默认不预填，结束靠预发槽就绪；开发正式通常也不配
                                  </span>
                                </div>
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">怎么用</span>
                                  <span class="release-guide-concept-val">
                                    一行看结果、报告和运行日志。需要人工改结论时，在「更多」里选通过、跳过或失败
                                  </span>
                                </div>
                              </div>
                            </div>
                          </template>
                        </a-popover>
                      </div>
                      <span class="stage-tracks-hint muted">{{ stageTracksHint(record) }}</span>
                      </div>
                    <div class="stage-tracks-actions">
                      <PermAction
                        v-if="canConfigureTracks(record)"
                        code="mdeploy.release:write"
                      >
                        <template #default="{ disabled }">
                          <a-button
                            type="outline"
                            :disabled="disabled"
                            @click="openTracksModal(record)"
                          >
                            {{ displayTracksOf(record).length ? '配置验证轨' : '添加验证轨' }}
                          </a-button>
                        </template>
                      </PermAction>
                      <!-- 历次运行：库里的运行是**追加**记录（失败也留），详情只带「每主体最新一条 ✓」。
                           只在真的被折叠过时给入口，点开才取（惰性 ✓）。 -->
                      <a-button
                        v-if="stageTracksFolded(record)"
                        type="text"
                        @click="openTrackHistory(record)"
                      >
                        历次运行
                      </a-button>
                    </div>
                    </div>
                    <div v-if="displayTracksOf(record).length" class="stage-tracks-metrics" aria-label="验证轨概览">
                      <div class="stage-tracks-metric is-highlight">
                        <div class="stage-tracks-metric-value">{{ trackOverview(record).total }}</div>
                        <div class="stage-tracks-metric-label">共几项</div>
                      </div>
                      <div class="stage-tracks-metric">
                        <div class="stage-tracks-metric-value">{{ trackOverview(record).passed }}</div>
                        <div class="stage-tracks-metric-label">已通过</div>
                      </div>
                      <div class="stage-tracks-metric">
                        <div class="stage-tracks-metric-value">{{ trackOverview(record).blocking }}</div>
                        <div class="stage-tracks-metric-label">必选还差</div>
                      </div>
                      <div class="stage-tracks-metric stage-tracks-metric-status">
                        <div class="stage-tracks-metric-label">报告齐备</div>
                        <div class="stage-tracks-metric-status-body">
                          <a-tag size="small" :color="trackOverview(record).reportColor">
                            {{ trackOverview(record).reportText }}
                          </a-tag>
                          <span v-if="trackOverview(record).running" class="is-muted">{{ trackOverview(record).running }} 项进行中</span>
                        </div>
                      </div>
                    </div>
                    <div v-if="stageTracksLoading(record)" class="stage-tracks-empty is-muted">
                      正在读这一步的验证轨…
                    </div>
                    <div v-else-if="!stageTracksLoaded(record)" class="stage-tracks-empty is-muted">
                      这一步的验证轨还没读出来。
                      <a-button type="text" size="mini" @click="ensureStageTracks(record.stage_key)">
                        重试
                      </a-button>
                    </div>
                    <div v-else-if="!displayTracksOf(record).length" class="stage-tracks-empty is-muted">
                      {{ stageTracksEmpty(record) }}
                    </div>
                    <div v-else class="stage-track-table-wrap detail-block">
                      <table class="stage-track-table">
                        <thead>
                          <tr>
                            <th class="col-name">检查项</th>
                            <th class="col-req">要求</th>
                            <th class="col-status">结果</th>
                            <th class="col-when">最近一次</th>
                            <th class="col-report">检查报告</th>
                            <th class="col-process">运行日志</th>
                            <th class="col-ops">操作</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr v-for="t in displayTracksOf(record)" :key="`${trackPurpose(t)}-${t.track_key}`">
                            <td class="col-name">
                              <div class="track-name-cell">
                                <span>{{ t.label || applicationReleaseTrackKeyLabel(t.track_key) }}</span>
                              </div>
                            </td>
                            <td class="col-req">
                              <a-tag v-if="t.required" size="small" color="orangered">必选</a-tag>
                              <span v-else class="is-muted">可选</span>
                            </td>
                            <td class="col-status">
                              <a-tag
                                size="small"
                                :color="applicationReleaseTrackStatusColor(t.status)"
                              >
                                {{ applicationReleaseTrackStatusLabel(t.status) }}
                              </a-tag>
                            </td>
                            <td class="col-when">
                              <div v-if="trackWhenText(t)" class="track-when-main">{{ trackWhenText(t) }}</div>
                              <div v-if="trackFactText(t)" class="is-muted svc-sub track-fact">
                                <button
                                  v-if="runningTrackRuns(t).length > 1"
                                  type="button"
                                  class="track-running-link"
                                  @click="openTrackReport(record, t)"
                                >
                                  {{ trackFactText(t) }}
                                </button>
                                <template v-else>{{ trackFactText(t) }}</template>
                              </div>
                              <span v-if="!trackWhenText(t) && !trackFactText(t)" class="is-muted">—</span>
                            </td>
                            <td class="col-report">
                              <a-button
                                v-if="trackIsMultiRun(t)"
                                type="text"
                                @click="openTrackReport(record, t)"
                              >
                                {{ trackReportLinkLabel(t) }}
                              </a-button>
                              <a-button
                                v-else-if="soleTrackRun(t)?.rawRef"
                                type="text"
                                :loading="acting"
                                @click="openTrackReportFile(soleTrackRun(t))"
                              >
                                查看报告
                              </a-button>
                              <span v-else-if="soleTrackRun(t)?.status === 'running'" class="is-muted">完成后可见</span>
                              <a-tooltip
                                v-else-if="soleTrackRun(t) && soleTrackRun(t).status !== 'noted'"
                                :content="trackNoReportReason(soleTrackRun(t))"
                              >
                                <span class="is-muted track-no-report">{{ trackNoReportShort(soleTrackRun(t)) }}</span>
                              </a-tooltip>
                              <span v-else class="is-muted">—</span>
                            </td>
                            <td class="col-process">
                              <router-link
                                v-if="trackProcess(t).to"
                                class="track-log-link"
                                :to="trackProcess(t).to"
                              >
                                运行日志
                              </router-link>
                              <a-button
                                v-else-if="trackIsMultiRun(t)"
                                type="text"
                                @click="openTrackReport(record, t)"
                              >
                                各服务日志
                              </a-button>
                              <a-tooltip v-else-if="trackProcess(t).reason" :content="trackProcess(t).reason">
                                <span class="disabled-btn-wrap">
                                  <a-button type="text" disabled>运行日志</a-button>
                                </span>
                              </a-tooltip>
                              <span v-else class="is-muted">—</span>
                            </td>
                            <td class="col-ops">
                              <div class="svc-row-ops">
                                <template v-for="act in trackActionPlan(record, t).primary" :key="act.key">
                                  <a-tooltip v-if="act.disabled" :content="act.reason || '现在不能做'">
                                    <span class="disabled-btn-wrap">
                                      <a-button type="text" :status="act.danger ? 'danger' : undefined" disabled>
                                        {{ act.label }}
                                      </a-button>
                                    </span>
                                  </a-tooltip>
                                  <PermAction v-else code="mdeploy.release:write">
                                    <template #default="{ disabled, reason }">
                                      <a-tooltip v-if="disabled" :content="reason || '没有发版写权限'">
                                        <span class="disabled-btn-wrap">
                                          <a-button type="text" :status="act.danger ? 'danger' : undefined" disabled>
                                            {{ act.label }}
                                          </a-button>
                                        </span>
                                      </a-tooltip>
                                      <a-button
                                        v-else
                                        type="text"
                                        :status="act.danger ? 'danger' : undefined"
                                        :loading="acting"
                                        @click="act.run()"
                                      >
                                        {{ act.label }}
                                      </a-button>
                                    </template>
                                  </PermAction>
                                </template>
                                <a-dropdown
                                  v-if="trackActionPlan(record, t).more.length"
                                  trigger="click"
                                  position="br"
                                >
                                  <a-button type="text">
                                    <template #icon><icon-more-vertical /></template>
                                    更多
                                  </a-button>
                                  <template #content>
                                    <a-doption
                                      v-for="act in trackActionPlan(record, t).more"
                                      :key="act.key"
                                      :disabled="act.disabled"
                                      @click="!act.disabled && act.run()"
                                    >
                                      {{ act.label }}
                                    </a-doption>
                                  </template>
                                </a-dropdown>
                                <span
                                  v-if="!trackActionPlan(record, t).primary.length && !trackActionPlan(record, t).more.length"
                                  class="is-muted"
                                >—</span>
                              </div>
                            </td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </article>
              </div>
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="发版单不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="bindModal.visible"
      :title="bindModal.isReplace ? '更换绑定制品' : '绑定制品'"
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="closeBindModal"
    >
      <p class="tracks-modal-hint">
        为
        <strong>{{ bindModal.service_label }}</strong>
        只改这一行。默认停在最新可用制品，确认前可以改选。全体服务一次填好，用表头的「用最新制品」。
      </p>

      <div v-if="bindModal.loadError" class="bind-art-notice">
        <div class="bind-art-notice-msg">{{ bindModal.loadError }}</div>
        <a-button
          v-if="bindModal.environment_id"
          type="outline"
          @click="goRegisterFromBindModal"
        >
          去登记制品
        </a-button>
      </div>

      <a-form v-else layout="vertical">
        <a-form-item label="可用制品" required>
          <a-select
            v-model="bindModal.artifact_id"
            placeholder="请选择制品"
            allow-search
            allow-clear
            :loading="bindModal.loading"
          >
            <a-option
              v-for="(a, idx) in bindModal.options"
              :key="a.id"
              :value="a.id"
              :label="artifactSelectLabel(a)"
            >
              <div class="bind-art-option-title">
                {{ artifactSelectLabel(a) }}
                <a-tag v-if="idx === 0" size="small" color="arcoblue" class="bind-art-latest-tag">
                  最新
                </a-tag>
              </div>
              <div class="bind-art-option-meta">
                {{ a.uri || a.repository || shortDigestHex(a.digest) }}
              </div>
            </a-option>
            <template #empty>暂无可用制品</template>
          </a-select>
          <template #extra>
            <div class="bind-art-extra">
              <span v-if="bindSelectedArtifact">
                {{ artifactSelectLabel(bindSelectedArtifact) }}
                <span class="dot">·</span>
                {{ envLabel(bindModal.environment_id) }}
              </span>
              <span v-else class="is-muted">请选择要绑定的制品</span>
              <a-button
                v-if="bindModal.artifact_id"
                type="text"
                class="bind-art-detail-link"
                @click="goBindArtifactDetail"
              >
                查看制品详情
              </a-button>
            </div>
          </template>
        </a-form-item>
      </a-form>

      <ModalSubmitFooter
        :ok-text="bindModal.isReplace ? '确认更换' : '确认绑定'"
        :loading="acting"
        :block-reason="bindSubmitBlockReason"
        @cancel="closeBindModal"
        @ok="submitBindModal"
      />
    </a-modal>

    <a-modal
      v-model:visible="remediationModal.visible"
      title="回到发之前"
      :footer="false"
      unmount-on-close
      :width="480"
      @cancel="remediationModal.visible = false"
    >
      <p class="tracks-modal-hint">
        按本单发版前记下的版本，一次收回流量并换回制品。
      </p>
      <a-radio-group v-model="remediationModal.mode" direction="vertical">
        <a-radio value="auto_batch" :disabled="!!autoBatchBlockReason">
          一次回到基线（推荐）
          <span v-if="autoBatchBlockReason" class="is-muted">
            · {{ autoBatchBlockReason }}
          </span>
        </a-radio>
        <a-radio value="manual">人工逐服务</a-radio>
      </a-radio-group>
      <p class="tracks-modal-hint">
        人工逐服务用来兜底：服务有状态、回退有先后时，由人决定每个服务回到上一版的顺序。可以一起回的，用上面一项。
      </p>
      <p v-if="remediationModal.mode === 'auto_batch' && autoBatchRiskNote" class="tracks-modal-hint">
        {{ autoBatchRiskNote }}
      </p>
      <ModalSubmitFooter
        ok-text="开始回上一版"
        :loading="acting"
        :block-reason="remediationSubmitBlockReason"
        @cancel="remediationModal.visible = false"
        @ok="submitRemediationModal"
      />
    </a-modal>

    <a-modal
      v-model:visible="tracksModal.visible"
      :title="tracksModalTitle"
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="tracksModal.visible = false"
    >
      <p class="tracks-modal-hint">
        <template v-if="tracksModal.multi">
          预发、灰度白名单验证、正式各自一份检查，互不算过关。成员表走到哪一步，环境卡只展示那一步。正式必选挡住进入下一环境；预发、灰度白名单验证必选挡住进入下一会话阶段。
        </template>
        <template v-else>
          为当前这一步勾选质量检查。标成「必选」的项通过或跳过后，才能点「通过并推进」进入下一环境。
        </template>
      </p>
      <template v-if="tracksModal.multi">
        <div
          v-for="purpose in tracksModal.purposes"
          :key="purpose"
          class="tracks-purpose"
        >
          <div class="tracks-purpose-title">{{ applicationReleasePhaseLabel(purpose) }}</div>
          <div
            v-for="opt in trackKeyOptions"
            :key="`${purpose}-${opt.value}`"
            class="tracks-purpose-row"
          >
            <a-checkbox
              :model-value="trackRowOn(purpose, opt.value)"
              @change="(checked) => toggleTrackRow(purpose, opt.value, checked)"
            >
              {{ opt.label }}
            </a-checkbox>
            <a-checkbox
              :model-value="trackRowRequired(purpose, opt.value)"
              :disabled="!trackRowOn(purpose, opt.value)"
              @change="(checked) => setTrackRequired(purpose, opt.value, checked)"
            >
              必选
            </a-checkbox>
          </div>
        </div>
      </template>
      <template v-else>
      <a-checkbox-group v-model="tracksModal.selectedKeys" direction="vertical">
        <a-checkbox
          v-for="opt in trackKeyOptions"
          :key="opt.value"
          :value="opt.value"
        >
          {{ opt.label }}
          <span v-if="opt.hint" class="is-muted"> · {{ opt.hint }}</span>
        </a-checkbox>
      </a-checkbox-group>
      <a-form-item label="必选轨" style="margin-top: 16px">
        <a-select
          v-model="tracksModal.requiredKeys"
          multiple
          allow-clear
          placeholder="勾选后须完成才可推进"
          :options="tracksModal.selectedKeys.map((k) => ({
            value: k,
            label: applicationReleaseTrackKeyLabel(k),
          }))"
        />
      </a-form-item>
      </template>
      <ModalSubmitFooter
        ok-text="保存"
        :loading="acting"
        @cancel="tracksModal.visible = false"
        @ok="saveTracksModal"
      />
    </a-modal>

    <!-- 历次运行：只读回看。库里的运行是追加记录（含作废轮次 ✓），详情首屏只带每主体最新一条。 -->
    <a-modal
      v-model:visible="trackHistory.visible"
      :title="`${trackHistory.stageLabel} · 历次运行`"
      :footer="false"
      unmount-on-close
      :width="720"
      @cancel="trackHistory.visible = false"
    >
      <p class="tracks-modal-hint">
        这是<strong>追加记录</strong>，失败的也留着。带「已作废」的运行是换了制品后的上一轮，只供回看，不参与办结。
      </p>
      <a-spin :loading="trackHistory.loading" style="display: block">
        <div v-if="!trackHistory.loading && !trackHistoryGroups.length" class="stage-tracks-empty is-muted">
          还没有运行记录。
        </div>
        <div
          v-for="group in trackHistoryGroups"
          :key="group.key"
          class="track-history-group"
        >
          <div class="track-history-group-title">
            {{ group.label }}
            <span class="is-muted"> · {{ group.runs.length }} 次</span>
          </div>
          <table class="stage-track-table">
            <thead>
              <tr>
                <th class="col-name">服务</th>
                <th class="col-status">结果</th>
                <th class="col-when">时间</th>
                <th class="col-process">运行日志</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="run in group.runs" :key="run.id">
                <td class="col-name">
                  {{ run.service_label }}
                  <a-tag v-if="run.superseded" size="small" color="gray">已作废</a-tag>
                </td>
                <td class="col-status">
                  <a-tag size="small" :color="applicationReleaseTrackStatusColor(run.status)">
                    {{ applicationReleaseTrackStatusLabel(run.status) }}
                  </a-tag>
                </td>
                <td class="col-when">
                  <div v-if="run.finished_at">{{ formatTime(run.finished_at) }}</div>
                  <span v-else class="is-muted">—</span>
                  <div v-if="run.note" class="is-muted svc-sub">{{ run.note }}</div>
                </td>
                <td class="col-process">
                  <router-link
                    v-if="run.pipeline_task_id"
                    class="track-log-link"
                    :to="trackLogTo(run.pipeline_task_id)"
                  >
                    运行日志
                  </router-link>
                  <span v-else class="is-muted">—</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </a-spin>
    </a-modal>

    <a-modal
      v-model:visible="retreatModal.visible"
      title="阶段回退"
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="retreatModal.visible = false"
    >
      <p class="tracks-modal-hint">
        {{ FIELD_TIPS.retreat }}
      </p>
      <a-radio-group
        v-model="retreatModal.target_stage_key"
        direction="vertical"
        class="retreat-target-list"
      >
        <a-radio
          v-for="s in retreatTargetStages"
          :key="s.stage_key"
          :value="s.stage_key"
        >
          <span class="retreat-target-name">
            {{ envLabel(s.environment_id || s.stage_key) }}
          </span>
          <a-tag size="small" :color="applicationReleaseStageStatusColor(s.status)">
            {{ applicationReleaseStageStatusLabel(s.status) }}
          </a-tag>
          <a-tag
            v-if="s.stage_key === detail?.current_stage_key"
            size="small"
            color="arcoblue"
          >
            当前焦点
          </a-tag>
        </a-radio>
      </a-radio-group>
      <p v-if="retreatModalDownHint" class="retreat-down-hint">
        {{ retreatModalDownHint }}
      </p>
      <ModalSubmitFooter
        ok-text="确认回退"
        :loading="acting"
        :block-reason="
          !retreatModal.target_stage_key ? '请选择回退目标阶段' : ''
        "
        @cancel="retreatModal.visible = false"
        @ok="submitRetreatModal"
      />
    </a-modal>

    <a-modal
      v-model:visible="execModal.visible"
      title="去发布"
      :footer="false"
      unmount-on-close
    >
      <p class="tracks-modal-hint">{{ execConfirmSentence }}</p>
      <a-form :model="execModal" layout="vertical">
        <a-alert
          v-if="execModal.needs_force"
          type="warning"
          class="exec-force-alert"
          :show-icon="true"
        >
          {{
            execModal.execution_mode === 'full_link'
              ? '同泳道已有进行中的发布。强制重开会废弃旧执行面并新建；制品绑定与基线保留。建议勾选「同时取消旧会话」，避免旧会话继续占用。'
              : '该服务已有进行中的发布会话。强制重开会废弃旧会话并新建；制品绑定与基线保留。建议勾选「同时取消旧会话」，避免旧会话继续占用。'
          }}
        </a-alert>
        <a-form-item
          v-if="execModal.needs_force"
          field="force"
          :rules="[
            {
              validator: (value, cb) => {
                if (execModal.force) cb()
                else cb('请确认强制重开，或先打回 / 办结现有执行面')
              },
            },
          ]"
        >
          <a-checkbox v-model="execModal.force">
            {{
              execModal.execution_mode === 'full_link'
                ? '强制重开（废弃当前全链路）'
                : '强制重开（废弃当前发布会话）'
            }}
          </a-checkbox>
        </a-form-item>
        <a-form-item v-if="execModal.needs_force && execModal.force">
          <a-checkbox v-model="execModal.cancel_abandoned">
            同时取消旧发布会话（推荐）
          </a-checkbox>
        </a-form-item>
        <p v-if="execModal.lane_display" class="is-muted">{{ execModal.lane_display }}</p>
        <a-form-item
          v-if="execModal.need_session_pick"
          label="正式发布方式"
          field="session_type"
          :rules="[{ required: true, message: '请选择正式发布方式' }]"
        >
          <a-radio-group v-model="execModal.session_type" @change="onExecSessionTypeChange">
            <a-radio v-for="opt in execFormalTypeOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </a-radio>
          </a-radio-group>
          <template #extra>
            {{
              envTypeOf({ environment_id: execModalEnvId }) === 'prod'
                ? '生产环境须明确选择，系统不会猜测'
                : '档案未钉死正式方式时，非生产默认直发；可改选'
            }}
          </template>
        </a-form-item>
        <a-form-item
          v-if="execModal.execution_mode === 'full_link'"
          label="入口服务"
        >
          <a-select
            v-model="execModal.entry_service_id"
            placeholder="默认泳道入口"
            allow-clear
            allow-search
          >
            <a-option
              v-for="m in detail?.members || []"
              :key="m.service_id"
              :value="m.service_id"
              :label="serviceLabel(m.service_id)"
            />
          </a-select>
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        ok-text="确认发布"
        :disabled="!!execBlockReason"
        :block-reason="execBlockReason"
        :loading="acting"
        @cancel="execModal.visible = false"
        @ok="doOpenExecution"
      />
    </a-modal>

    <a-modal
      v-model:visible="promoteModal.visible"
      title="晋升制品"
      :footer="false"
      unmount-on-close
    >
      <p class="tracks-modal-hint">
        {{ FIELD_TIPS.promote }}
      </p>
      <a-form :model="promoteModal" layout="vertical">
        <a-form-item
          label="晋升方式"
          tooltip="共享同一 registry 时用逻辑登记（同 digest 记账）；隔离仓库才跑推送流水线。"
        >
          <a-radio-group v-model="promoteModal.mode" type="button">
            <a-radio value="logical">逻辑登记</a-radio>
            <a-radio value="physical">推送流水线</a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item
          v-if="promoteModal.mode === 'physical'"
          label="晋升流水线模板"
          required
          tooltip="跑流水线把镜像推到目标环境 registry，并登记为可用制品。不是本页「通过并推进」。"
        >
          <a-select
            v-model="promoteModal.template_id"
            placeholder="选择模板（推 registry + RegisterArtifact）"
            allow-search
            :loading="templatesLoading"
          >
            <a-option
              v-for="tpl in templateOptions"
              :key="tpl.id"
              :value="tpl.id"
              :label="tpl.name || tpl.id"
            />
          </a-select>
          <template #extra>
            <span v-if="promoteModal.from_namespace_default">
              已预填空间默认晋升模板，可改选。发版单只触发 RunPipeline，不在本模块复制镜像。
            </span>
            <span v-else>
              未配置空间默认时可在此手选；也可在「项目空间」编辑页设置默认制品晋升模板。
            </span>
          </template>
        </a-form-item>
        <a-form-item
          label="目标阶段"
          tooltip="制品要晋升到哪个环境。默认下一站；也可手选。"
        >
          <a-select
            v-model="promoteModal.target_stage_key"
            placeholder="默认下一环境"
            allow-clear
          >
            <a-option
              v-for="s in stages"
              :key="s.stage_key"
              :value="s.stage_key"
              :label="envLabel(s.environment_id)"
              :disabled="s.stage_key === promoteModal.stage_key"
            />
          </a-select>
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        :ok-text="promoteModal.mode === 'logical' ? '逻辑登记并绑定' : '触发晋升'"
        :disabled="
          promoteModal.mode === 'physical' &&
          !promoteModal.template_id &&
          !defaultPromoteTemplateId
        "
        :block-reason="
          promoteModal.mode === 'logical'
            ? ''
            : promoteModal.template_id || defaultPromoteTemplateId
              ? ''
              : '请选择晋升模板，或先在空间设置中配置默认制品晋升模板'
        "
        :loading="acting"
        @cancel="promoteModal.visible = false"
        @ok="doRequestPromote"
      />
    </a-modal>

    <a-modal
      v-model:visible="closeModal.visible"
      title="关单"
      :footer="false"
      unmount-on-close
    >
      <a-form layout="vertical">
        <a-form-item label="结果" required>
          <a-select v-model="closeModal.outcome" placeholder="选择关单结果">
            <a-option
              v-for="opt in APPLICATION_RELEASE_OUTCOME_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        ok-text="确认关单"
        :disabled="!closeModal.outcome"
        :block-reason="closeModal.outcome ? '' : '请选择关单结果'"
        :loading="acting"
        @cancel="closeModal.visible = false"
        @ok="doClose"
      />
    </a-modal>

    <a-drawer
      v-model:visible="trackReportVisible"
      :width="860"
      :footer="false"
      :title="trackReportTitle"
      unmount-on-close
    >
      <template v-if="trackReport">
        <div class="track-report-toolbar">
          <div class="track-report-toolbar-main">
            <p class="track-report-note">每个服务一行检查结果。点「查看报告」看明细；点「运行日志」看执行过程。</p>
            <div v-if="trackReportItems.length" class="track-report-summary">
              <a-tag size="small" color="green">通过 {{ trackReportStats.passed }}</a-tag>
              <a-tag size="small" color="red">未通过 {{ trackReportStats.failed }}</a-tag>
              <a-tag size="small" :color="trackReportStats.reportColor">有报告 {{ trackReportStats.withReport }}/{{ trackReportStats.runnable }}</a-tag>
            </div>
          </div>
          <a-button @click="askTrackReport">
            <template #icon><icon-bulb /></template>
            让助手分析
          </a-button>
        </div>
        <p v-if="!trackReportItems.length" class="track-report-note">还没有检查记录，点表格里的「开始检查」即可。</p>
        <div v-else class="stage-track-table-wrap detail-block">
          <table class="stage-track-table">
            <thead>
              <tr>
                <th class="col-name">服务</th>
                <th class="col-status">结果</th>
                <th class="col-when">时间</th>
                <th class="col-report">检查报告</th>
                <th class="col-ops">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in trackReportItems" :key="item.id">
                <td class="col-name">{{ item.service_label }}</td>
                <td class="col-status">
                  <a-tag size="small" :color="trackRunStatusColor(item.status, item.note)">
                    {{ trackRunStatusLabel(item.status, item.note) }}
                  </a-tag>
                </td>
                <td class="col-when">{{ runWhenText(item) }}</td>
                <td class="col-report">
                  <a-button
                    v-if="item.rawRef"
                    type="text"
                    :loading="acting"
                    @click="openTrackReportFile(item)"
                  >
                    查看报告
                  </a-button>
                  <span v-else-if="item.status === 'running'" class="is-muted">完成后可见</span>
                  <a-tooltip
                    v-else-if="item.status !== 'noted'"
                    :content="trackNoReportReason(item)"
                  >
                    <span class="is-muted track-no-report">{{ trackNoReportShort(item) }}</span>
                  </a-tooltip>
                  <span v-else class="is-muted">—</span>
                </td>
                <td class="col-ops">
                  <div class="svc-row-ops">
                    <router-link
                      v-if="item.pipelineTaskId"
                      class="track-log-link"
                      :to="trackLogTo(item.pipelineTaskId)"
                    >
                      运行日志
                    </router-link>
                    <PermAction v-if="item.status === 'running' && item.pipelineTaskId" code="mdeploy.release:write">
                      <template #default="{ disabled, reason }">
                        <a-tooltip v-if="disabled" :content="reason || '没有发版写权限'">
                          <span class="disabled-btn-wrap">
                            <a-button type="text" status="danger" disabled>取消</a-button>
                          </span>
                        </a-tooltip>
                        <a-button
                          v-else
                          type="text"
                          status="danger"
                          :loading="acting"
                          @click="cancelTrackRun(item)"
                        >
                          取消
                        </a-button>
                      </template>
                    </PermAction>
                    <a-tooltip
                      v-else-if="item.status === 'running'"
                      content="任务还没派出去，稍后再取消"
                    >
                      <span class="disabled-btn-wrap">
                        <a-button type="text" status="danger" disabled>取消</a-button>
                      </span>
                    </a-tooltip>
                    <PermAction v-else-if="item.subject && item.status !== 'noted'" code="mdeploy.release:write">
                      <template #default="{ disabled, reason }">
                        <a-tooltip v-if="disabled" :content="reason || '没有发版写权限'">
                          <span class="disabled-btn-wrap">
                            <a-button type="text" disabled>再检查一次</a-button>
                          </span>
                        </a-tooltip>
                        <a-button
                          v-else
                          type="text"
                          :loading="acting"
                          @click="rerunTrackSubject(item)"
                        >
                          再检查一次
                        </a-button>
                      </template>
                    </PermAction>
                    <span v-else class="is-muted">—</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </a-drawer>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconBulb, IconLeft, IconMoreVertical, IconQuestionCircle, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { permDenyReason } from '@/utils/perm'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import HelpTip from '@/components/HelpTip.vue'
import PermAction from '@/components/PermAction.vue'
import NextStepPanel from '@/components/shared/NextStepPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useAssistant } from '@/composables/useAssistant'
import token from '@/stores/token'
import { useAuthzStore } from '@/stores/authz'
import {
  APPLICATION_RELEASE_OUTCOME_OPTIONS,
  APPLICATION_RELEASE_STAGE_LIFECYCLE_PATH,
  APPLICATION_RELEASE_STAGE_STATUS_OPTIONS,
  APPLICATION_RELEASE_TRACK_KEY_OPTIONS,
  applicationReleaseAdmissionLabel,
  applicationReleaseApprovalProviderLabel,
  applicationReleaseChangeKindLabel,
  applicationReleaseOutcomeLabel,
  applicationReleasePathProfileLabel,
  applicationReleaseRemediationModeLabel,
  applicationReleaseRemediationStatusLabel,
  applicationReleaseMemberRemediationStatusColor,
  applicationReleaseMemberRemediationStatusLabel,
  applicationReleaseStageStatusColor,
  applicationReleaseStageStatusLabel,
  applicationReleaseStatusColor,
  applicationReleaseStatusLabel,
  applicationReleasePhaseLabel,
  applicationReleaseTrackKeyLabel,
  applicationReleaseTrackStatusColor,
  applicationReleaseTrackStatusLabel,
  APPRELEASE_REASON_NO_AVAILABLE_ARTIFACT,
  applicationReleaseOpenBlockReason,
  applicationReleaseCdScope,
  ensureApplicationReleaseCatalog,
  getApiExceptionPayload,
  phaseDeployTagColor,
  phaseDeployTagHint,
  resolvePhaseDeploys,
} from '@/utils/applicationRelease'
import { ensureReleaseProgramCatalog } from '@/utils/releaseProgram'
import {
  RELEASE_SESSION_TYPE_OPTIONS,
  ensureReleaseSessionCatalog,
  releaseSessionPhaseHintLabel,
  releaseSessionStatusColor,
  releaseSessionStatusLabel,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'
import { releaseSessionDetailRoute } from '@/utils/releaseSessionRoutes'
import { serviceDeployDetailRoute } from '@/utils/serviceDeploy'
import { artifactSelectLabel, shortDigestHex } from '@/utils/artifact'
import { decorateApplicationReleaseNextStep, resolveReleaseEnvJourney } from '@/utils/applicationReleaseJourney'

const route = useRoute()
const router = useRouter()
const authzStore = useAuthzStore()
const { goBack } = useFootprintBack({ name: 'ApplicationReleaseList' })
const assistant = useAssistant()

/** 用户可见术语说明：与按钮文案对齐，避免「选版本/记现状」与「绑定制品/记回滚点」两套说法。 */
const FIELD_TIPS = {
  pathProfile:
    '标准：按空间主轴走完整环境链。热修：缩短环境站、须填事故原因；不豁免生产质量门。',
  changeKind: '审计与过滤用：代码 / 纯配置 / 混合。纯配置启动前通常须填配置发布号。',
  focusEnv: '发版单当前正在推进的环境。请先在该环境做完绑定、基线与执行，再「通过并推进」。',
  focusTag: '「焦点」= 发版单当前正在发的环境；非焦点环境多为只读回顾或已完成。',
  application: '本单主要关联的应用；跨应用发版时成员服务可能来自多个应用。',
  members: '本次要一起发版的服务列表。启动后不可再改成员；发布与回上一版都在下方「成员服务进度」按行操作。',
  remark: '可选说明；热修未填事故单号时，备注也可作为原因审计依据。',
  admission:
    '部分环境要求审批通过后才能「去发布」。待审时可在本页点「准入通过」，或去右上角「准入待办」。',
  artifact: '制品 = 这次要发的构建版本。只在路径第一个环境、且该环境是待开始或就绪时选定，打回就绪后可以再选。用表头「用最新制品」或服务行「换制品」，只改绑定不发布。正在发布时不能中途换。后面的环境只能晋升同源 digest。「已到本环境」= 绑定与上一阶段同源。「预发部署 / 灰度白名单验证部署 / 正式部署」= 本环境 required_phases 对应槽是否已是本单制品；开发、测试默认只有正式。回上一版观察期才显示「已回基线 / 仍为本发版」。基线只用于回上一版。',
  servingUnit: '本环境正式槽部署单元。接流 = 当前承接主流量；旁路 = 同泳道另一侧。用来对账回滚后流量是否回到基线槽。',
  baseline: '基线 = 发版前线上版本快照。列上展示记下的制品 Id（可点进详情）、tag 与 digest。点「记回滚点」记下现状，出问题可按基线回退。',
  execution: '发布状态：会话办结，或绑定制品已在集群接流（已对齐/免发），都算本环境发完。已对齐时不必再发；配置变了可在更多里「强制再发」。回上一版观察期显示「已回滚」；办结后回到正向态，可再去发布。',
  rollout:
    '正式方式。预发、灰度白名单验证还没走完时不在这里选全链路。进入正式后，多个服务可以走全链路；各自发布仍在服务行。调权重和切流在发布会话。',
  memberSessionType: '发布类型只表示正式方式：直发、灰度滚动、金丝雀、蓝绿或逐台。方式在开会话时就按部署单元档案定下来，预发/灰度白名单验证阶段也照实显示。预发和灰度白名单验证本身是会话里的阶段，不写在这一列。全链路成员旁边再标「全链路」。',
  gate: '质量门禁是制品能不能进环境，不是发布有没有办结。',
  execMode:
    '单服务：只发某一个服务。全链路：多个服务在正式阶段共用泳道一起发（金丝雀或蓝绿）。',
  sessionType: '正式方式。进入正式后按部署单元档案写入。预发固定直发；灰度白名单验证是发布阶段（临时验证槽），不在这里选。',
  laneId: '全链路时各服务 DeployUnit 必须落在同一泳道。可从部署单元详情复制泳道 ID。',
  entryService: '全链路入口服务（流量先进来的那个）。不选则默认第一个已绑定服务。',
  promote:
    '把当前环境同源制品登记到下一环境。共享仓库用「逻辑登记」即可；隔离仓库再跑推送流水线。不等于「通过并推进」。',
  remediation: '按本单发版前记下的版本，先收回流量再换制品。发版单关了也可以。',
  verify: '标记本环境部署结果已人工确认。验证后通常还需观察，再点「通过并推进」。',
  pass: '本环境验收通过。若有下一环境，焦点进入下一站（须已有同源制品；必选验证轨与观察窗未完成时会禁用）。路径末站通过后关单。',
  retreat: '退回更早环境的焦点与验证。确认后会先把下游相对冻结基线有 Diff 的环境还原到基线，再改单据；还原失败则整次回退失败。同阶段只收回流量仍用「回上一版」。',
}

/** 阶段按钮旁悬停说明（与按钮文案对齐）。 */
const STAGE_ACTION_TIPS = {
  request_admission: '向审批人发起本环境准入申请。通过后才能去发布。',
  admit: '批准本环境可以开始发布。创建人通常不可自批。',
  reject: '驳回准入；需重新申请或调整后再发。',
  promote: '登记或推送同源制品到下一环境，让下一环境可部署本单版本。',
  open: '按部署单元档案去发布，不选手填会话类型。',
  open_full_link: '与同泳道服务一起发（仅形态一致时出现）。',
  verify: '确认本环境部署与检查已完成，进入验证态。',
  pass: '本环境通过。有下一环境时先确保同源制品已晋升再推进焦点；路径末站通过后关单。',
  remediation: '按发版前基线收回流量再换制品。',
  retreat_pick: '退焦点与验证；确认后会先还原下游相对基线的 Diff，再改单据。',
}

const loading = ref(false)
const acting = ref(false)
/** 成员行操作 loading 键，避免一点「重试回滚」整列一起转圈。如 rem_rollback:<service_id> */
const actingRowKey = ref('')
const detail = ref(null)
const executions = ref([])
const memberExecutions = ref([])
const admissions = ref([])
// 验证轨按需加载（惰性 ✓）：详情只带**焦点阶段**的验证轨，其余阶段切过去时才取。
// 判据都来自响应的 `tracks_stage_key` / `tracks_folded`（后端回显实际生效值 ✓），不在前端猜。
const loadedTrackStages = ref([])
const trackStageLoading = ref('')
const trackFoldedStages = ref({})
const trackHistory = ref({ visible: false, loading: false, stageKey: '', stageLabel: '', tracks: [] })
const remediation = ref(null)
const envNameMap = ref(new Map())
const envTypeMap = ref(new Map())
const serviceNameMap = ref(new Map())
const appNameMap = ref(new Map())
const appLabel = ref('-')
const templatesLoading = ref(false)
const templateOptions = ref([])

const execModal = reactive({
  visible: false,
  stage_key: '',
  execution_mode: 'single',
  service_id: '',
  entry_service_id: '',
  rollout_label: '',
  env_label: '',
  service_label: '',
  lane_display: '',
  needs_force: false,
  force: false,
  cancel_abandoned: true,
  abandoned_program_id: '',
  abandoned_session_id: '',
  release_phase: '',
  session_type: '',
  need_session_pick: false,
})

const EXEC_FORMAL_TYPE_VALUES = ['direct', 'slot_rollout', 'canary', 'blue_green', 'sequential']
const execFormalTypeOptions = computed(() =>
  EXEC_FORMAL_TYPE_VALUES.map((value) => ({
    value,
    label: releaseSessionTypeLabel(value),
  })),
)
const execModalEnvId = computed(
  () =>
    (detail.value?.stages || []).find((s) => s.stage_key === execModal.stage_key)?.environment_id ||
    '',
)
const onExecSessionTypeChange = () => {
  if (execModal.session_type) {
    execModal.rollout_label = releaseSessionTypeLabel(execModal.session_type)
  }
}

const tracksModal = reactive({
  visible: false,
  stage_key: '',
  selectedKeys: [],
  requiredKeys: [],
  multi: false,
  purposes: [],
  rows: [],
})

const remediationModal = reactive({
  visible: false,
  stage_key: '',
  mode: 'manual',
})

const retreatModal = reactive({
  visible: false,
  target_stage_key: '',
})

const bindModal = reactive({
  visible: false,
  loading: false,
  stage_key: '',
  environment_id: '',
  service_id: '',
  service_label: '',
  application_id: '',
  artifact_id: '',
  current_artifact_id: '',
  isReplace: false,
  options: [],
  loadError: '',
})

const bindSelectedArtifact = computed(() =>
  (bindModal.options || []).find((a) => a.id === bindModal.artifact_id) || null,
)

const bindSubmitBlockReason = computed(() => {
  if (bindModal.loading) return '正在加载可用制品'
  if (bindModal.loadError) return '当前无可用制品，请先登记'
  if (!bindModal.artifact_id) return '请选择要绑定的制品'
  return ''
})

const allowAutoBatchRemediation = ref(false)
const memberCriticalityMap = ref(new Map())

const trackKeyOptions = computed(() => APPLICATION_RELEASE_TRACK_KEY_OPTIONS)

const closeModal = reactive({
  visible: false,
  outcome: '',
})

const promoteModal = reactive({
  visible: false,
  stage_key: '',
  mode: 'logical',
  template_id: '',
  target_stage_key: '',
  from_namespace_default: false,
})

const defaultPromoteTemplateId = ref('')

const stages = computed(() => {
  const list = [...(detail.value?.stages || [])]
  list.sort((a, b) => (a.order || 0) - (b.order || 0))
  return list
})

/** 默认看焦点阶段；无焦点则看第一个。 */
const preferredStageKey = computed(() => {
  const cur = String(detail.value?.current_stage_key || '').trim()
  if (cur && stages.value.some((s) => s.stage_key === cur)) return cur
  return stages.value[0]?.stage_key || ''
})

const selectedStageKey = ref('')

const selectedStage = computed(
  () => stages.value.find((s) => s.stage_key === selectedStageKey.value) || null,
)

const stageOrderOf = (stage) => {
  const i = stages.value.findIndex((s) => s.stage_key === stage?.stage_key)
  return i >= 0 ? i + 1 : 0
}

const selectStage = (stageKey) => {
  const key = String(stageKey || '').trim()
  if (!key || !stages.value.some((s) => s.stage_key === key)) return
  selectedStageKey.value = key
}

const syncSelectedStageFromRoute = () => {
  const fromQuery = route.query.stage ? String(route.query.stage) : ''
  if (fromQuery && stages.value.some((s) => s.stage_key === fromQuery)) {
    if (selectedStageKey.value !== fromQuery) selectedStageKey.value = fromQuery
    return
  }
  const fallback = preferredStageKey.value
  if (fallback && selectedStageKey.value !== fallback) {
    selectedStageKey.value = fallback
  }
}

watch(
  () => [stages.value.map((s) => s.stage_key).join(','), preferredStageKey.value, route.query.stage],
  () => syncSelectedStageFromRoute(),
  { immediate: true },
)

watch(selectedStageKey, (key) => {
  if (!key) return
  const preferred = preferredStageKey.value
  const desired = key === preferred ? undefined : key
  const current = route.query.stage ? String(route.query.stage) : undefined
  if (desired === current) return
  const query = { ...route.query }
  if (desired) query.stage = desired
  else delete query.stage
  router.replace({ query })
})

/** 焦点阶段（显式选中的，否则看 URL，再否则空 — 交给后端回落 current_stage_key）。 */
const focusStageKey = () => String(selectedStageKey.value || route.query.stage || '').trim()

const stageTracksLoaded = (stage) =>
  loadedTrackStages.value.includes(String(stage?.stage_key || '').trim())

const stageTracksFolded = (stage) =>
  !!trackFoldedStages.value[String(stage?.stage_key || '').trim()]

const stageTracksLoading = (stage) =>
  !!trackStageLoading.value && trackStageLoading.value === String(stage?.stage_key || '').trim()

// ensureStageTracks 切焦点时才补这一阶段的验证轨（惰性 ✓）。
// 走**折叠**形状（默认，与详情同一套规则 ✓），不把完整运行历史白传 ✗。
const ensureStageTracks = async (stageKey) => {
  const key = String(stageKey || '').trim()
  const id = detail.value?.id
  if (!key || !id || loadedTrackStages.value.includes(key)) return
  trackStageLoading.value = key
  try {
    const res = await API.mdeploy.ApplicationReleaseStageTrackHistory(id, key)
    const stage = (detail.value?.stages || []).find((s) => s.stage_key === key)
    if (!stage) return
    stage.tracks = Array.isArray(res?.tracks) ? res.tracks : []
    // 老单的验证轨还挂在已废弃的 phases[].tracks 上，一并回填（新单为空 ✓），
    // 否则「先完成预发」这类判断会因为只补了 tracks 而失据 ✗。
    if (Array.isArray(res?.phases) && Array.isArray(stage.phases)) stage.phases = res.phases
    loadedTrackStages.value = [...loadedTrackStages.value.filter((k) => k !== key), key]
    trackFoldedStages.value = { ...trackFoldedStages.value, [key]: !!res?.folded }
  } catch (e) {
    Message.error(e?.message || '读取该阶段验证轨失败')
  } finally {
    if (trackStageLoading.value === key) trackStageLoading.value = ''
  }
}

watch(selectedStageKey, (key) => {
  if (!key) return
  void ensureStageTracks(key)
})

// 历次运行：**点击时才取**完整追加记录（含作废轮次 ✓ —— 详情只带每主体最新一条）。
const openTrackHistory = async (stage) => {
  const id = detail.value?.id
  const key = String(stage?.stage_key || '').trim()
  if (!id || !key) return
  trackHistory.value = {
    visible: true,
    loading: true,
    stageKey: key,
    stageLabel: envLabel(stage?.environment_id || key),
    tracks: [],
  }
  try {
    const res = await API.mdeploy.ApplicationReleaseStageTrackHistory(id, key, {
      include_history: true,
    })
    if (trackHistory.value.stageKey !== key) return
    trackHistory.value.tracks = Array.isArray(res?.tracks) ? res.tracks : []
  } catch (e) {
    Message.error(e?.message || '读取运行历史失败')
  } finally {
    if (trackHistory.value.stageKey === key) trackHistory.value.loading = false
  }
}

/** 历史弹窗的行：按轨分组，组内**新→旧**（追加记录的最后一条就是最近一次 ✓）。 */
const trackHistoryGroups = computed(() => {
  const tracks = trackHistory.value.tracks || []
  return tracks
    .map((track) => {
      const runs = [...(track.runs || [])].reverse()
      return {
        key: `${trackPurpose(track)}-${track.track_key}`,
        label: track.label || applicationReleaseTrackKeyLabel(track.track_key),
        purpose: trackPurpose(track),
        runs: runs.map((run, index) => ({
          id: run.pipeline_task_id || `${track.track_key}-${index}`,
          subject: run.subject || '',
          // 套件主体可能是**服务**，也可能是**应用**（平台级套件）⇒ 先认服务名，再认本单应用名，
          // 都认不出才回落短码（不要把一个已知的应用名显示成裸 id ✗）。
          service_label: trackSubjectLabel(run.subject),
          status: run.status || '',
          note: run.note || '',
          superseded: !!run.superseded,
          started_at: run.started_at || '',
          finished_at: run.finished_at || '',
          pipeline_task_id: run.pipeline_task_id || '',
        })),
      }
    })
    .filter((group) => group.runs.length)
})

const serviceDetailTo = (row) => {
  const serviceId = row?.service_id
  const applicationId =
    row?.application_id ||
    (detail.value?.members || []).find((m) => m.service_id === serviceId)?.application_id
  if (!applicationId || !serviceId) return null
  return {
    name: 'AppServiceDetail',
    params: { id: applicationId, serviceId },
  }
}

const memberDisplayName = (m) => {
  if (!m) return '-'
  const svc = serviceLabel(m.service_id)
  const appId = m.application_id
  if (!appId) return svc
  const app = appNameMap.value.get(appId) || shortId(appId)
  return `${app} / ${svc}`
}

/** 阶段内按服务建索引：避免每行再在成员/绑定/成员执行里 find（几十服务时 O(n²)）。 */
const stageMemberLookups = (stage) => {
  const bindingBySvc = new Map()
  for (const b of stage?.bindings || []) {
    if (b?.service_id && !bindingBySvc.has(b.service_id)) bindingBySvc.set(b.service_id, b)
  }
  const phaseMemberBySvc = new Map()
  for (const item of activePhaseOf(stage)?.members || []) {
    if (item?.service_id && !phaseMemberBySvc.has(item.service_id)) phaseMemberBySvc.set(item.service_id, item)
  }
  const phase = activePhaseOf(stage)?.phase
  const execBySvc = new Map()
  for (const e of memberExecutions.value || []) {
    if (e?.stage_key !== stage?.stage_key) continue
    if (phase && e?.release_phase !== phase) continue
    if (e?.service_id && !execBySvc.has(e.service_id)) execBySvc.set(e.service_id, e)
  }
  return { bindingBySvc, phaseMemberBySvc, execBySvc }
}

/** 阶段级汇总：准备齐了（绑定/基线）≠ 已发完（会话办结） */
const buildStageProgress = (stage) => {
  const members = detail.value?.members || []
  const total = members.length
  const bindings = stage?.bindings || []
  const boundIds = new Set(bindings.filter((b) => b?.artifact_id).map((b) => b.service_id))
  const baselineMembers = stage?.baseline?.members || []
  const baselinedIds = new Set(
    baselineMembers
      .filter((m) => m?.service_id && isBaselineMemberCaptured(m))
      .map((m) => m.service_id),
  )
  let opened = 0
  let completed = 0
  let rolledBack = 0
  let rolling = 0
  let rollbackFailed = 0
  let rollbackPending = 0
  const remObserve = stage?.status === 'rolling_back'
  const lookups = stageMemberLookups(stage)
  for (const m of members) {
    const exec = lookups.execBySvc.get(m.service_id)
    const b = lookups.bindingBySvc.get(m.service_id)
    const phaseMember = lookups.phaseMemberBySvc.get(m.service_id)
    const sid = String(
      phaseMember?.session_id || exec?.session_id || sessionIdForService(b, stage) || '',
    ).trim()
    const want = String(b?.artifact_id || '').trim()
    const live = String(b?.live_artifact_id || '').trim()
    const liveAligned = !!(want && live && want === live)
    const remSt = remObserve ? String(exec?.remediation_status || '').trim() : ''
    const sessSt = remObserve ? exec?.session_status : ''
    const artifactBehind = !!(want && live && want !== live)
    const currentRound = isCurrentRoundPublishFace({
      liveAligned,
      artifactBehind,
      sessionId: sid,
      sessionStatus: exec?.session_status || phaseMember?.status || '',
    })
    if (currentRound && sid) opened += 1
    else if (liveAligned) opened += 1
    if (remSt === 'done' || remSt === 'verified' || remSt === 'skipped') rolledBack += 1
    else if (remSt === 'rolling') rolling += 1
    else if (remSt === 'failed') rollbackFailed += 1
    else if (remSt === 'pending') rollbackPending += 1
    else if (sessSt === 'rolled_back') rolledBack += 1
    else if (sessSt === 'rolling_back') rolling += 1
    else if (sessSt === 'rollback_failed') rollbackFailed += 1
    else if (liveAligned || (currentRound && exec?.session_status === 'completed')) completed += 1
  }
  return {
    total,
    bound: boundIds.size,
    baselined: baselinedIds.size,
    opened,
    completed,
    rolled_back: rolledBack,
    rolling,
    rollback_failed: rollbackFailed,
    rollback_pending: rollbackPending,
    executing: opened,
  }
}

// 同一次渲染里 schema 会多次调用 stageProgress(s)，这里按 stage_key 只算一遍；
// 依赖的 detail/memberExecutions 等变化时 computed 自动重算。
const stageProgressByKey = computed(() => {
  const out = new Map()
  for (const st of stages.value || detail.value?.stages || []) {
    out.set(st.stage_key, buildStageProgress(st))
  }
  return out
})
const stageProgress = (stage) => {
  if (!stage) return buildStageProgress(stage)
  return stageProgressByKey.value.get(stage.stage_key) || buildStageProgress(stage)
}

const stageProgressTitle = (stage) => {
  const p = stageProgress(stage)
  if (
    stage?.status === 'rolling_back' ||
    p.rolling ||
    p.rollback_failed ||
    p.rollback_pending ||
    p.rolled_back
  ) {
    return `回滚 完成 ${p.rolled_back} · 进行中 ${p.rolling} · 失败 ${p.rollback_failed} · 待回滚 ${p.rollback_pending}（共 ${p.total}）`
  }
  return `已办结 ${p.completed}/${p.total}（会话完成或集群已是本单制品）`
}

const stageIsRollingBack = (stage) => stage?.status === 'rolling_back'

/** 本阶段成员是否都已发布完成（会话办结或 live 对齐）。 */
const stagePublishSettled = (stage) => {
  const p = stageProgress(stage)
  return p.total > 0 && p.completed >= p.total
}

const memberExecOf = (stage, serviceId) => {
  const phase = activePhaseOf(stage)?.phase
  const list = memberExecutions.value || []
  if (phase) {
    return list.find(
      (e) => e.stage_key === stage?.stage_key && e.service_id === serviceId && e.release_phase === phase,
    )
  }
  return list.find(
    (e) => e.stage_key === stage?.stage_key && e.service_id === serviceId,
  )
}

const isMemberRolledBack = (execOrRow) => {
  const st = execOrRow?.remediation_status
  if (st === 'done' || st === 'verified') return true
  return execOrRow?.session_status === 'rolled_back'
}

/** 成员行发布列应以补救态为主（含进行中/失败），不能再叠正向「已成功」。 */
const hasMemberRemediationFace = (execOrRow) => {
  const st = String(execOrRow?.remediation_status || '').trim()
  return (
    st === 'pending' ||
    st === 'rolling' ||
    st === 'failed' ||
    st === 'done' ||
    st === 'verified' ||
    st === 'skipped'
  )
}

const isSessionPostRollbackFace = (status) =>
  status === 'rolling_back' || status === 'rolled_back' || status === 'rollback_failed'

/** 本轮发布脸：活跃会话一律算本轮；接流已对齐可保留；制品落后时旧终态/回滚不算本轮。 */
const isActivePublishSessionStatus = (status) =>
  status === 'open' || status === 'awaiting_user' || status === 'rolling_back'

const isCurrentRoundPublishFace = ({ liveAligned, artifactBehind, sessionId, sessionStatus }) => {
  if (liveAligned) return true
  if (!sessionId) return false
  // 进行中的会话不能因「未到集群」被滤成未开，否则会再点去发布撞 409。
  if (isActivePublishSessionStatus(sessionStatus)) return true
  // 有会话 Id 但状态尚未水合：仍算本轮（避免「未开」误导）
  if (!sessionStatus) return true
  if (artifactBehind) return false
  if (isSessionPostRollbackFace(sessionStatus)) return false
  if (sessionStatus === 'cancelled' || sessionStatus === 'failed') return false
  return true
}

const rowExempt = (row) => Boolean(row?.live_aligned && !row?.release_phase)

const fullLinkBeforeFormal = (stage) => {
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  if (!phases.includes('pre') && !phases.includes('gray')) return false
  const rows = stageServiceRows(stage)
  if (!rows.length) return true
  return rows.some((row) => !rowExempt(row) && String(row.release_phase || phases[0] || '').toLowerCase() !== 'formal')
}

const stageWaveText = (stage) => {
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  const labels = phases.map((item) => applicationReleasePhaseLabel(item)).join(' → ')
  if (phases.length < 2) return ''
  const rows = stageServiceRows(stage)
  const opened = rows.filter((row) => row.release_phase)
  if (!opened.length) {
    return `会话阶段 ${labels}。去发布后在同一条会话里走完；全体结束当前阶段才进入下一步。`
  }
  const current = currentReleasePhase(stage)
  const min = phases.indexOf(current)
  const passed = rows.filter((row) => {
    if (rowExempt(row)) return true
    const idx = phases.indexOf(String(row.release_phase || '').toLowerCase())
    if (idx > min) return true
    const hint = row.progress_hint || ''
    return idx === min && (hint.includes('等待') || hint.startsWith('已进入'))
  }).length
  return `${applicationReleasePhaseLabel(current)} ${passed}/${rows.length} 已结束。全体结束且必选验证过后进入下一步。`
}

const memberProgressHint = (exec) => {
  if (!exec) return ''
  const hint = releaseSessionPhaseHintLabel(exec.phase_hint)
  if (hint) return hint
  const type = (exec.program_id && exec.program_session_type) || exec.session_type
  if (type === 'canary' && (exec.canary_weight === 0 || exec.canary_weight)) {
    return `金丝雀 ${exec.canary_weight}%`
  }
  if (exec.active_slot_role) return `流量在 ${exec.active_slot_role}`
  return ''
}

/** 该成员是否已单独采过基线（有 snap 记录即算已采）。 */
const isBaselineMemberCaptured = (m) => {
  if (!m?.service_id) return false
  return true
}

const phaseFocus = ref({})

const activePhaseOf = (stage) => {
  const phases = stage?.phases || []
  if (!phases.length) return null
  const picked = phaseFocus.value[stage.stage_key]
  const hit = phases.find((item) => item.phase === picked)
  if (hit) return hit
  return (
    phases.find((item) => item.status !== 'verified' && item.status !== 'passed') ||
    phases[0]
  )
}

const selectPhase = (stage, phase) => {
  phaseFocus.value = { ...phaseFocus.value, [stage.stage_key]: phase }
}

const workPhaseOf = (stage) => {
  const phases = stage?.phases || []
  return phases.find(
    (item) => item.status !== 'verified' && item.status !== 'passed' && item.status !== 'skipped',
  ) || null
}

const phaseFlowHint = (stage) => {
  const names = (stage?.phases || []).map((ph) => applicationReleasePhaseLabel(ph.phase))
  if (names.length < 2) return ''
  return `按顺序走：${names.join(' → ')}。点一步，下面的服务和验证只看这一步。`
}

const phaseProgressText = (ph) => {
  const members = ph?.members || []
  if (!members.length) return ''
  const done = members.filter((m) => m.status === 'done').length
  return `${done}/${members.length}`
}

const tracksOf = (stage) => stage?.tracks || []

const currentReleasePhase = (stage) => {
  const order = ['pre', 'gray', 'formal']
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  const listed = order.filter((item) => phases.includes(item))
  if (listed.length <= 1) return listed[0] || 'formal'
  const rows = stageServiceRows(stage)
  const opened = rows.filter((row) => row.release_phase)
  if (!opened.length) return listed[0]
  let min = listed.length - 1
  for (const row of opened) {
    const idx = listed.indexOf(String(row.release_phase).toLowerCase())
    if (idx >= 0 && idx < min) min = idx
  }
  return listed[min]
}

const displayTracksOf = (stage) => {
  const tracks = tracksOf(stage)
  if (!stageHasEarlyPhases(stage)) return tracks
  const phase = currentReleasePhase(stage)
  return tracks.filter((track) => trackPurpose(track) === phase)
}

const stageTracksTitle = (stage) => {
  const env = envLabel(stage?.environment_id || stage?.stage_key)
  const phaseLabel = applicationReleasePhaseLabel(currentReleasePhase(stage))
  return `${env}${phaseLabel}验证轨`
}

const stageTracksHint = (stage) => {
  const env = envLabel(stage?.environment_id || stage?.stage_key)
  const phase = currentReleasePhase(stage)
  if (phase === 'pre') {
    return `只看「${env}」预发这一步。预发默认不预填检查；结束靠预发槽就绪。若加了必选，没通过就不能进入灰度白名单验证。`
  }
  if (phase === 'gray') {
    return `只看「${env}」灰度白名单验证这一步。灰度白名单验证必选没通过，不能进入正式。`
  }
  if (stageHasEarlyPhases(stage)) {
    return `只看「${env}」正式这一步。正式必选没通过，不能进入下一环境。`
  }
  return `「${env}」这一步要完成的质量确认。标了「必选」的没通过，就不能进入下一环境。`
}

const stageTracksEmpty = (stage) => {
  const phase = currentReleasePhase(stage)
  const kind = envTypeOf(stage)
  if (phase === 'pre') {
    return '预发默认不配检查项。这一步过关看预发槽是否就绪。需要留下证据，再点「添加验证轨」。'
  }
  if (phase === 'gray') {
    return '灰度白名单验证通常会预填端到端。还没有时可以添加。必选没通过，不能进入正式。'
  }
  if (kind === 'test' || kind === 'integration') {
    return '还没有配置。测试/联调可按服务配置自动带出端到端、接口、集成、压测、安全等项。必选没通过，就不能进入下一环境。'
  }
  if (kind === 'prod') {
    return '生产正式默认不预填，靠探活和连通。需要回归证据时再添加。'
  }
  return '开发环境通常不需要额外检查。空着不影响进入下一环境。'
}

const isPreReleaseShape = (unit) => {
  const shape = String(unit?.shape || unit?.release_shape || '').toLowerCase()
  const slot = String(unit?.slot || unit?.slot_role || '').toLowerCase()
  return shape === 'pre_release' || slot === 'pre_release'
}

const isGrayShape = (unit) => {
  const shape = String(unit?.shape || unit?.release_shape || '').toLowerCase()
  const slot = String(unit?.slot || unit?.slot_role || '').toLowerCase()
  return shape === 'gray' || slot === 'gray'
}

const requiredSlotKinds = (stage) => {
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  const kinds = []
  if (phases.includes('pre')) kinds.push('pre')
  if (phases.includes('gray')) kinds.push('gray')
  return kinds
}

const initSlotsActionLabel = (stage) => {
  const kinds = requiredSlotKinds(stage)
  if (kinds.includes('pre') && kinds.includes('gray')) return '初始化发布槽'
  if (kinds.includes('gray')) return '初始化灰度白名单验证槽'
  return '初始化预发'
}

const humanizeMemberBlock = (reason) => {
  const text = String(reason || '')
  if (/pre_release|预发单元|预发槽/.test(text)) {
    return '这个服务还没有独立预发槽。点「初始化发布槽」，按当前接流的正式槽克隆。A/B、蓝绿是正式槽。'
  }
  if (/灰度槽|gray/.test(text)) {
    return '这个服务还没有灰度白名单验证槽。点「初始化发布槽」，按当前接流的正式槽克隆 1 个。'
  }
  return text
}

const rowHasPreReleaseSlot = (stage, serviceId) => {
  const ready = readinessFor(serviceId, stage?.environment_id)
  if ((ready?.units || []).some(isPreReleaseShape)) return true
  const pm = (activePhaseOf(stage)?.members || []).find((item) => item.service_id === serviceId)
  if (pm?.block_reason && /预发|pre_release/.test(pm.block_reason)) return false
  if (pm?.deploy_unit_id && !pm?.block_reason) return true
  if (!ready) return true
  return false
}

const rowHasGraySlot = (stage, serviceId) => {
  const ready = readinessFor(serviceId, stage?.environment_id)
  if ((ready?.units || []).some(isGrayShape)) return true
  if (!ready) return true
  return false
}

const rowMissingRequiredSlots = (stage, serviceId) => {
  const kinds = requiredSlotKinds(stage)
  const missing = []
  if (kinds.includes('pre') && !rowHasPreReleaseSlot(stage, serviceId)) missing.push('pre')
  if (kinds.includes('gray') && !rowHasGraySlot(stage, serviceId)) missing.push('gray')
  return missing
}

const missingReleaseSlotMembers = (stage) => {
  if (!stageHasEarlyPhases(stage)) return []
  if (currentReleasePhase(stage) !== 'pre' && currentReleasePhase(stage) !== 'gray') return []
  return (detail.value?.members || []).filter((member) => {
    const row = stageServiceRows(stage).find((item) => item.service_id === member.service_id)
    if (rowExempt(row)) return false
    if (row?.session_id) return false
    return rowMissingRequiredSlots(stage, member.service_id).length > 0
  })
}

const pendingWaveRequiredTracks = (stage) =>
  displayTracksOf(stage).filter(
    (track) => track.required && track.status !== 'passed' && track.status !== 'skipped',
  )

const pathLastStage = (stage) => {
  const list = stages.value || detail.value?.stages || []
  const idx = list.findIndex((item) => item.stage_key === stage?.stage_key)
  if (idx < 0) return true
  return !list.slice(idx + 1).some((item) => item.status !== 'skipped')
}

const stageJourneyHint = (stage) => {
  if (!stageHasEarlyPhases(stage)) return ''
  const env = envLabel(stage.environment_id || stage.stage_key)
  return pathLastStage(stage)
    ? `${env}这一站：预发 → 灰度白名单验证 → 正式 → 验证 → 关单`
    : `${env}这一站：预发 → 灰度白名单验证 → 正式 → 验证 → 通过并推进`
}

const passActionLabel = (stage) => (pathLastStage(stage) ? '通过' : '通过并推进')

const preReleaseCreateQuery = (stage, member) => {
  const ready = readinessFor(member.service_id, stage.environment_id)
  const serving = (ready?.units || []).find((unit) => unit?.id && !isPreReleaseShape(unit))
  const sessionType =
    (ready?.allowed_session_types || []).find((item) => item && item !== 'gray') || 'canary'
  const query = {
    service_id: member.service_id,
    environment_id: stage.environment_id,
    app_id: member.application_id || primaryApplicationId.value,
    slot_role: 'pre_release',
    release_shape: 'pre_release',
    capacity_class: 'validation',
    session_type: sessionType,
  }
  if (serving?.lane) query.lane_id = serving.lane
  return query
}

const missingReleaseSlotGuide = (stage, env) => {
  const missing = missingReleaseSlotMembers(stage)
  if (!missing.length) return null
  const kinds = requiredSlotKinds(stage)
  const path = []
  if (kinds.includes('pre')) path.push('预发')
  if (kinds.includes('gray')) path.push('灰度白名单验证')
  path.push('正式')
  const label = initSlotsActionLabel(stage)
  return {
    alertType: 'warning',
    title: `先给「${env}」补齐会话要用的槽`,
    desc: `本环境要走 ${path.join(' → ')}。点一次按正式槽克隆缺的预发和灰度白名单验证槽；正式槽已经有就沿用。还差 ${missing.length} 个服务。`,
    hint: '槽齐了的服务可以先「去发布」。打开页面不会自动建槽。',
    cta: {
      kind: 'init_pre_release',
      label: missing.length === 1 ? label : `${label}（${missing.length}）`,
      needsWrite: true,
    },
    secondaryCta: { kind: 'focus_services', label: '看缺槽的服务' },
  }
}

const productionWaveGuide = (stage, env) => {
  if (!stageHasEarlyPhases(stage)) return null
  const missing = missingReleaseSlotGuide(stage, env)
  if (missing) return missing
  const phase = currentReleasePhase(stage)
  const journey = stageJourneyHint(stage)
  const rows = stageServiceRows(stage)
  const openSessions = rows.filter(
    (row) =>
      row.session_id &&
      row.session_status &&
      row.session_status !== 'completed' &&
      !isSessionPostRollbackFace(row.session_status),
  )
  const blocking = pendingWaveRequiredTracks(stage)
  const last = pathLastStage(stage)
  if (phase === 'pre') {
    if (openSessions.length) {
      return {
        title: `把「${env}」预发做完`,
        desc: '开了会话不等于预发结束。进会话把预发跑完；全员结束且预发必选轨过了，才会进入灰度。',
        steps: [
          journey,
          '未办结的服务点「看会话」',
          blocking.length ? `回来跑「${stageTracksTitle(stage)}」` : '预发结束靠预发槽就绪，不必为凑数加检查',
          '下一步是灰度：白名单验证，不切主流量',
        ],
        hint: '',
        cta: { kind: 'focus_services', label: '去未办结的会话' },
      }
    }
    if (blocking.length) {
      return {
        title: `先完成「${stageTracksTitle(stage)}」`,
        desc: '预发必选检查没过，不能进入灰度。',
        steps: [journey, '在下方验证轨点「开始检查」或「再检查一次」'],
        hint: '',
        cta: { kind: 'focus_tracks', label: '去验证轨' },
      }
    }
    return {
      title: `开始「${env}」预发`,
      desc: '版本已就绪。在服务行点「去发布」，同一条会话先直发到预发槽，不接主流量。',
      steps: [journey, '在服务行点「去发布」', '进会话把预发跑完', '全员预发结束后进入灰度（白名单，不切主流量）'],
      hint: '正式方式和全链路要等进入正式之后。',
      cta: { kind: 'focus_services', label: '去发布' },
    }
  }
  if (phase === 'gray') {
    return {
      title: `做「${env}」灰度白名单验证`,
      desc: '在会话里写白名单，打已经初始化好的灰度白名单验证槽。这一步不切主流量。',
      steps: [
        journey,
        openSessions.length ? '未办结的服务点「看会话」继续灰度白名单验证' : '在服务行点「去发布」或「看会话」进入灰度白名单验证',
        blocking.length ? `灰度白名单验证必选轨在「${stageTracksTitle(stage)}」` : '灰度白名单验证结束后进入正式：发布方式在开会话时就按部署单元档案定下了',
      ],
      hint: '',
      cta: { kind: 'focus_services', label: openSessions.length ? '去未办结的会话' : '去成员进度' },
    }
  }
  const needFormalType = rows.some(
    (row) => row.release_phase === 'formal' && row.session_id && !row.session_type,
  )
  if (needFormalType) {
    return {
      title: `为「${env}」选择正式方式`,
      desc: '部署单元档案本身不明确（例如只声明了灰度白名单验证槽、未声明放量方式），需要显式选一次：直发、灰度滚动、金丝雀、蓝绿或逐台；多个服务也可走全链路。',
      steps: [journey, '在服务行点「选择正式方式」', '切主流量直到会话办结', last ? '回到本页点「验证」，再「通过」后关单' : '回到本页点「验证」→「通过并推进」'],
      hint: '',
      cta: { kind: 'focus_services', label: '去选正式方式' },
    }
  }
  if (openSessions.length) {
    return {
      title: `把「${env}」正式切流做完`,
      desc: '正式才切主流量。开了会话不等于办结，进会话放到结束线。',
      steps: [
        journey,
        '未办结的服务点「看会话」继续切流',
        last ? '全部办结后回到本页点「验证」，再「通过」后关单' : '全部办结后点「验证」→「通过并推进」',
      ],
      hint: '',
      cta: { kind: 'focus_services', label: '去未办结的会话' },
    }
  }
  return null
}

const stageHasEarlyPhases = (stage) => {
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  return phases.includes('pre') || phases.includes('gray')
}

const trackRunPhase = (stage, track) => currentReleasePhase(stage) || trackPurpose(track)

const trackPurpose = (track) => {
  const step = String(track?.step || '').toLowerCase()
  if (step === 'pre' || step === 'gray') return step
  return 'formal'
}

const phaseRank = (phase) => ['pre', 'gray', 'formal'].indexOf(String(phase || '').toLowerCase())

const purposeNotReady = (row, purpose) => {
  if (rowExempt(row)) return ''
  const current = String(row.release_phase || '').toLowerCase()
  const finished = (row.finished_phases || []).map((item) => String(item).toLowerCase())
  if (phaseRank(current) > phaseRank(purpose) || finished.includes(purpose)) return ''
  const label = applicationReleasePhaseLabel(purpose)
  if (current !== purpose) return `还有服务没到${label}，验证先不跑`
  if (purpose === 'pre' && !(Number(row.phase_deploy_count) > 0)) return '预发槽还没就绪，验证先不跑'
  if (purpose === 'gray' && !row.whitelist_applied) return '规则还没生效，或灰度白名单验证槽入口不可达。灰度白名单验证先不跑'
  if (purpose === 'formal' && !row.live_aligned && row.session_status !== 'completed') {
    return '主流量还不是本场版本，正式验证先不跑'
  }
  return ''
}

const trackRunBlock = (stage, track) => {
  if (stage?.status === 'passed') return '这个环境已经通过，不能再跑验证'
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  const purpose = trackPurpose(track)
  if (!phases.length) {
    return stage?.status === 'verified' ? '' : '等本环境发布完成后再跑'
  }
  return stageServiceRows(stage).map((row) => purposeNotReady(row, purpose)).find(Boolean) || ''
}

const phaseOpenBlock = (stage) => {
  const phases = stage?.phases || []
  const current = activePhaseOf(stage)
  if (!current || !phases.length) return ''
  const firstOpen = phases.find((item) => item.status !== 'verified' && item.status !== 'passed')
  if (firstOpen && firstOpen.phase !== current.phase) {
    return `请先完成${applicationReleasePhaseLabel(firstOpen.phase)}`
  }
  const earlier = phases.find((item) => {
    if (item.phase === current.phase) return false
    const order = ['pre', 'gray', 'formal']
    return order.indexOf(item.phase) < order.indexOf(current.phase)
      && (item.tracks || []).some((track) => track.required && track.status !== 'passed' && track.status !== 'skipped')
  })
  if (earlier) return `${applicationReleasePhaseLabel(earlier.phase)}还有验证没完成`
  return ''
}

/** 按成员拼出本阶段每服务状态行（制品 / 基线 / 执行 / 门禁） */
const buildStageServiceRows = (stage) => {
  const members = detail.value?.members || []
  const bindings = stage?.bindings || []
  const baselineBySvc = new Map(
    (stage?.baseline?.members || []).map((m) => [m.service_id, m]),
  )
  const gateBySvc = new Map(
    (stage?.gate_snapshot?.items || []).map((g) => [g.service_id, g]),
  )
  const remBySvc = new Map(
    (stage?.status === 'rolling_back' &&
    remIsActive.value &&
    remediation.value?.stage_key === stage?.stage_key
      ? remediation.value?.members || []
      : []
    ).map((m) => [m.service_id, m]),
  )
  const inProgram = !!stage?.execution_ref?.release_program_id
  const lookups = stageMemberLookups(stage)
  const remObserve = stage?.status === 'rolling_back'
  const isPathStart = isFirstReleaseStage(stage)
  const nextStage = nextStageAfter(stage)

  return members.map((m) => {
    const binding = lookups.bindingBySvc.get(m.service_id)
    const artifactId = binding?.artifact_id || ''
    const phaseMember = lookups.phaseMemberBySvc.get(m.service_id)
    const exec = lookups.execBySvc.get(m.service_id)
    // 阶段成员 / 水合成员行 / 绑定：任一有会话都算已开，避免「未开」再撞 409
    const sessionId = String(
      phaseMember?.session_id || exec?.session_id || sessionIdForService(binding, stage) || '',
    ).trim()
    const baseline = baselineBySvc.get(m.service_id)
    const baselineOk = isBaselineMemberCaptured(baseline)
    const gate = gateBySvc.get(m.service_id)
    const rem = remBySvc.get(m.service_id)

    let gateLabel = ''
    let gateColor = 'gray'
    let gateBlocked = false
    if (gate) {
      if (gate.blocked) {
        gateLabel = '阻断'
        gateColor = 'red'
        gateBlocked = true
      } else if (gate.passed) {
        gateLabel = '通过'
        gateColor = 'green'
      } else {
        gateLabel = gate.summary || '待评'
        gateColor = 'orangered'
      }
    } else if (remObserve && rem && rem.status && rem.status !== 'pending') {
      gateLabel = `补救·${rem.status}`
      gateColor = rem.status === 'done' || rem.status === 'completed' ? 'green' : 'orangered'
    }

    const bound = !!artifactId
    const liveArtifactId = String(binding?.live_artifact_id || '').trim()
    const artifactOnLive = bound && liveArtifactId !== '' && liveArtifactId === artifactId
    const artifactBehind = bound && liveArtifactId !== '' && liveArtifactId !== artifactId
    const lineageFlag = binding?.lineage_ok
    let lineageLabel = ''
    let lineageColor = ''
    if (bound && !isPathStart) {
      if (lineageFlag === true) {
        lineageLabel = '已到本环境'
        lineageColor = 'arcoblue'
      } else if (lineageFlag === false) {
        lineageLabel = '未到本环境'
        lineageColor = 'orangered'
      }
    }
    const rawSessionStatus = String(exec?.session_status || phaseMember?.status || '').trim()
    const currentRound = remObserve || isCurrentRoundPublishFace({
      liveAligned: artifactOnLive,
      artifactBehind,
      sessionId,
      sessionStatus: rawSessionStatus,
    })
    const sessionType = currentRound
      ? ((exec?.program_id && exec?.program_session_type)
        ? exec.program_session_type
        : (exec?.session_type || ''))
      : ''
    // 发布类型 = 正式方式，由部署单元档案在开会话那一刻就定了（后端 formal_session_type）。
    // 所以只要有本轮会话就展示，不再等 current phase 到正式（那正是"已进入正式。正式方式还未选择"的来源）。
    const formalSessionType =
      currentRound
        ? ((exec?.program_id && exec?.program_session_type)
          ? exec.program_session_type
          : (exec?.formal_session_type || ''))
        : ''
    const sessionStatus = currentRound ? rawSessionStatus : ''
    const displaySessionId = currentRound ? sessionId : ''
    const programId = currentRound ? (exec?.program_id || '') : ''

    // 非观察期卸掉补救态；历史 rem 不算本轮发布脸。
    const remStatus = remObserve
      ? exec?.remediation_status || rem?.status || ''
      : ''
    const remFace = remObserve && hasMemberRemediationFace({ remediation_status: remStatus })
    const sessionRbFace = remObserve && isSessionPostRollbackFace(sessionStatus)
    const baselineArtifactId = String(baseline?.artifact_id || '').trim()
    const liveMatchesBaseline =
      baselineArtifactId !== '' && liveArtifactId !== '' && liveArtifactId === baselineArtifactId
    const liveMatchesRelease = artifactOnLive

    let deployLabel = ''
    let deployColor = ''
    if (remFace || sessionRbFace) {
      if (liveMatchesBaseline || (remStatus === 'skipped' && !liveMatchesRelease && liveArtifactId)) {
        deployLabel = '已回基线'
        deployColor = 'green'
      } else if (liveMatchesRelease) {
        deployLabel = '仍为本发版'
        deployColor = 'orangered'
      } else if (liveArtifactId) {
        deployLabel = '线上其它版'
        deployColor = 'orangered'
      } else {
        deployLabel = '未读到线上'
        deployColor = 'gray'
      }
    } else if (artifactOnLive) {
      deployLabel = '已部署接流'
      deployColor = 'green'
    } else if (artifactBehind) {
      deployLabel = '未到集群'
      deployColor = 'orangered'
    } else if (bound && !liveArtifactId) {
      deployLabel = '未读到线上'
      deployColor = 'gray'
    }

    let nextHint = '本服务已办结'
    if (ticketIsClosed.value && !remIsActive.value) {
      nextHint = '发版单已结束，本行只可查看'
    } else if (remObserve && remStatus === 'failed') {
      nextHint = '基线回滚失败，点「看会话」或行操作「重试回滚」'
    } else if (remObserve && remStatus === 'rolling') {
      nextHint = '正在按基线回滚，点「看会话」观察'
    } else if (remObserve && remStatus === 'pending') {
      nextHint = '待按基线回滚，点行操作「回滚」'
    } else if (phaseMember?.block_reason) nextHint = humanizeMemberBlock(phaseMember.block_reason)
    else if (!bound) nextHint = '本行可点「绑定制品」'
    else if (!displaySessionId && (activePhaseOf(stage)?.execution_ref?.release_program_id || (!(stage?.phases || []).length && stage?.execution_ref?.release_program_id))) nextHint = '这一阶段已走全链路，不要再单独去发布'
    else if (!displaySessionId && artifactOnLive) nextHint = '线上已是这一版，不必再发'
    else if (!displaySessionId) nextHint = '本行可点「去发布」'
    else if (gateBlocked) nextHint = '门禁阻断，需处理'
    else if (remObserve && isMemberRolledBack({ remediation_status: remStatus, session_status: sessionStatus })) {
      nextHint = '本服务已按基线回滚'
    } else if (remObserve && sessionStatus === 'rolling_back') {
      nextHint = '办结后回滚中，点「看会话」观察'
    } else if (remObserve && sessionStatus === 'rollback_failed') {
      nextHint = '办结后回滚失败，点「看会话」重试'
    }     else if (sessionStatus === 'failed') nextHint = '发布失败，点「看会话」'
    else if (sessionStatus === 'cancelled') nextHint = '会话已取消，需重新去发布'
    else if (sessionStatus && sessionStatus !== 'completed' && !isSessionPostRollbackFace(sessionStatus)) {
      nextHint = '发布未办结，点「看会话」继续'
    } else if (!sessionStatus && displaySessionId) nextHint = '发布未办结，点「看会话」继续'
    else if (sessionStatus === 'completed' && artifactBehind) nextHint = '本行可点「去发布」'
    else if (sessionStatus === 'completed') nextHint = '本服务已办结'
    else if (stage?.status === 'verified') {
      const next = nextStage
      if (next && nextStageLineageMissingCount(stage, next) > 0) {
        nextHint = '下一环境尚未登记本单同源制品，先点「晋升制品」'
      } else {
        nextHint = pathLastStage(stage) ? '已验证，点「通过」后再关单' : '已验证，可用阶段「通过并推进」'
      }
    }
    else if (stage?.status === 'passed') nextHint = '本环境已通过'

    return {
      service_id: m.service_id,
      application_id: m.application_id,
      role: m.role,
      display_name: memberDisplayName(m),
      artifact_id: artifactId,
      git_ref: binding?.git_ref || '',
      git_sha: binding?.git_sha || '',
      deploy_label: deployLabel,
      deploy_color: deployColor,
      live_aligned: artifactOnLive,
      serving_units: exec?.serving_units || [],
      phase_deploys: resolvePhaseDeploys({
        requiredPhases: stage?.required_phases,
        phaseDeploys: exec?.phase_deploys,
        liveAligned: artifactOnLive,
        finishedPhases: exec?.finished_phases,
        phaseDeployCount: exec?.phase_deploy_count,
        releasePhase: exec?.release_phase,
      }),
      lineage_label: lineageLabel,
      lineage_color: lineageColor,
      session_id: displaySessionId,
      session_type: sessionType,
      formal_session_type: formalSessionType,
      session_status: sessionStatus,
      release_phase: exec?.release_phase || '',
      finished_phases: exec?.finished_phases || [],
      whitelist_applied: Boolean(exec?.whitelist_applied),
      phase_deploy_count: Number(exec?.phase_deploy_count) || 0,
      program_id: programId,
      remediation_status: remStatus,
      rem_observe: remObserve,
      rem_version_diff: rem?.version_diff,
      rem_traffic_aligned: rem?.traffic_aligned,
      rem_baseline_service_deploy_id: rem?.baseline_service_deploy_id || '',
      rem_session_id: remObserve ? (rem?.session_id || '') : '',
      progress_hint: memberProgressHint(exec),
      in_program: !!(programId || (inProgram && bound)),
      baseline_ok: baselineOk,
      baseline_artifact_id: String(baseline?.artifact_id || '').trim(),
      baseline_tag:
        baseline?.artifact_tag ||
        baseline?.workload_artifact_tag ||
        '',
      baseline_digest: String(baseline?.artifact_digest || '').trim(),
      baseline_ref: String(baseline?.artifact_ref || '').trim(),
      gate_label: gateLabel,
      gate_color: gateColor,
      gate_blocked: gateBlocked,
      gate_quality_eval: gate?.quality_eval || null,
      gate_policy_monitor: gate?.policy_monitor || null,
      gate_policy_enforced: !!gate?.policy_enforced,
      block_reason: humanizeMemberBlock(phaseMember?.block_reason || ''),
      next_hint: nextHint,
    }
  })
}

// 模板对选中阶段反复调用 stageServiceRows(record)（统计、行操作、表格 v-for 等）；
// 选中阶段结果用 computed 缓存，detail/memberExecutions/remediation 等变化时才重算。
const selectedStageRows = computed(() => buildStageServiceRows(selectedStage.value))
const stageServiceRows = (stage) => {
  if (!stage) return []
  if (stage === selectedStage.value) return selectedStageRows.value
  return buildStageServiceRows(stage)
}

// 几十个服务时首屏只渲染前 20 行（DOM 节点数随服务数放大），用户需要时再增量展开；
// 统计/校验仍基于 stageServiceRows 全量（同一 computed 缓存），不会漏服务。
const STAGE_SERVICE_ROWS_PAGE = 20
const stageRowsShown = ref({})
const visibleStageRows = (stage) => {
  const all = stageServiceRows(stage)
  const limit = Number(stageRowsShown.value[stage?.stage_key] || STAGE_SERVICE_ROWS_PAGE)
  return all.length > limit ? all.slice(0, limit) : all
}
const hiddenStageRowCount = (stage) =>
  Math.max(0, stageServiceRows(stage).length - visibleStageRows(stage).length)
const showMoreStageRows = (stage) => {
  const key = stage?.stage_key
  if (!key) return
  const next = Number(stageRowsShown.value[key] || STAGE_SERVICE_ROWS_PAGE) + STAGE_SERVICE_ROWS_PAGE
  stageRowsShown.value = { ...stageRowsShown.value, [key]: next }
}

function gatePolicyMonitorText(decision, enforced = false) {
  if (!decision) return ''
  const parts = [
    enforced ? `策略 enforce（可阻断）：${decision.result || '-'}` : `策略监控（当前 monitor，不阻断）：${decision.result || '-'}`,
    decision.engine ? `引擎：${decision.engine}` : '',
    decision.rule_id ? `规则：${decision.rule_id}` : '',
    decision.message || '',
  ]
  return parts.filter(Boolean).join('\n')
}

function gateEvalDetailText(qualityEval) {
  if (!qualityEval) return ''
  const parts = []
  const profile = qualityEval.profile_name || qualityEval.profile_id || '默认策略'
  const version = qualityEval.profile_id ? ` · ${qualityEval.profile_id}` : ''
  const updated = qualityEval.profile_updated_at
    ? ` · 更新于 ${String(qualityEval.profile_updated_at).slice(0, 19).replace('T', ' ')}`
    : ''
  parts.push(`策略：${profile}${version}${updated}`)
  parts.push(
    `档位：${qualityEval.criticality || '-'} · 结论：${qualityEval.result || '-'} · 阻断：${qualityEval.blocked ? '是' : '否'}`,
  )
  for (const r of qualityEval.reasons || []) {
    const waived = r.waived ? '（已豁免）' : ''
    parts.push(`${r.message || r.kind || '未通过'}${waived}${r.actual ? `：${r.actual}` : ''}`)
  }
  for (const b of qualityEval.finding_baselines || []) {
    if (b.warning) parts.push(`baseline ${b.kind} 未生效：${b.warning}`)
    else parts.push(`baseline ${b.kind}：已接受 ${b.accepted}，新增 ${b.new}`)
  }
  if ((qualityEval.evidence || []).length) {
    parts.push(
      `证据：${qualityEval.evidence.map((e) => `${e.kind}:${String(e.evidence_id || '').slice(0, 8)}`).join('，')}`,
    )
  }
  return parts.join('\n')
}

const canBindServiceRow = (stage, row) => {
  if (!row?.service_id) return false
  if (stageInactiveReason(stage)) return false
  return !artifactSelectionBlock(stage)
}

const canBaselineServiceRow = (stage, row) => {
  if (stageInactiveReason(stage)) return false
  return !!row?.service_id
}

const serviceRowBaselineBlock = (stage, _row) => stageInactiveReason(stage) || ''

/** 服务行操作：补救态优先；≤3 全部直出；超过 3 个时前 2 直出，其余进「更多」。 */
const serviceRowActionPlan = (stage, row) => {
  const all = []
  const remStageActive =
    stage?.status === 'rolling_back' &&
    remIsActive.value &&
    remediation.value?.stage_key === stage?.stage_key
  const remMember =
    remStageActive && row?.service_id
      ? (remediation.value?.members || []).find((m) => m.service_id === row.service_id)
      : null

  if (remMember) {
    const block = remMemberBlockReason(remMember)
    const label = remMemberActionLabel(remMember)
    const needsOp =
      !block ||
      remMember.status === 'failed' ||
      remMember.status === 'pending' ||
      remMember.status === 'rolling' ||
      remMember.version_diff === true
    if (needsOp) {
      all.push({
        key: 'rem_rollback',
        label,
        perm: 'mdeploy.deploy:rollback',
        loadingKey: `rem_rollback:${row.service_id}`,
        blockReason: block,
        run: () => doRollbackMember(remMember),
      })
    }
  }

  if (!remStageActive && canBindServiceRow(stage, row)) {
    all.push({
      key: 'bind',
      label: row.artifact_id ? '换制品' : '绑定制品',
      blockReason: stageInactiveReason(stage),
      run: () => openBindArtifactModal(stage, row.service_id),
    })
  }
  if (!remStageActive && canOpenServiceExecution(stage, row)) {
    const missingSlots =
      stageHasEarlyPhases(stage) && rowMissingRequiredSlots(stage, row.service_id).length > 0
    if (missingSlots) {
      all.push({
        key: 'init_pre',
        label: initSlotsActionLabel(stage),
        perm: 'mdeploy.release:write',
        loadingKey: `init_pre:${row.service_id}`,
        blockReason: '',
        run: () => doInitPreRelease(stage, row.service_id),
      })
    } else {
    const formalModeUnset = row.release_phase === 'formal' && row.session_id && !row.session_type
    const reopenBusy = !!row.session_id && !formalModeUnset && (stage.status === 'releasing' || stage.status === 'rolling_back')
    const postRb =
      !row.rem_observe && isSessionPostRollbackFace(row.session_status)
    all.push({
      key: 'open',
      label: formalModeUnset
        ? '选择正式方式'
        : row.live_aligned && !postRb
          ? '强制再发'
          : '去发布',
      blockReason:
        row.block_reason ||
        phaseOpenBlock(stage) ||
        (stage?.execution_ref?.release_program_id && !(stage.phases || []).length
          ? '这一环境已走全链路，不能再单独去发布'
          : '') ||
        // 就绪还没到手时**不能当成"可发布"** ✓：先禁用并说明原因 ✓，
        // 而不是拿 undefined 去算阻断（那会静默放行 ✗）。
        (cdLoading.value ? '正在核对环境就绪，稍后重试' : '') ||
        applicationReleaseOpenBlockReason(readinessFor(row.service_id, stage.environment_id)) ||
        stageOpBlockReason(stage, 'open'),
      run: () => openExecModal(stage, row.service_id, reopenBusy || postRb ? { force: true } : {}),
    })
    }
  }
  if (row.session_id && !(!row.rem_observe && isSessionPostRollbackFace(row.session_status))) {
    all.push({
      key: 'session',
      label: '看会话',
      blockReason: '',
      run: () => router.push(releaseSessionDetailRoute(row.session_id)),
    })
  } else if (remMember?.session_id) {
    all.push({
      key: 'rem_session',
      label: '看会话',
      blockReason: '',
      run: () => router.push(releaseSessionDetailRoute(remMember.session_id)),
    })
  }
  if (!remStageActive && canBaselineServiceRow(stage, row)) {
    all.push({
      key: 'baseline',
      label: row.baseline_ok ? '刷新基线' : '记回滚点',
      blockReason: serviceRowBaselineBlock(stage, row),
      run: () => doCaptureBaseline(stage, row.service_id),
    })
  }
  if (all.length <= 3) {
    return { primary: all, more: [] }
  }
  return { primary: all.slice(0, 2), more: all.slice(2) }
}

const hasServiceRowOps = (stage, row) => {
  const plan = serviceRowActionPlan(stage, row)
  return plan.primary.length > 0 || plan.more.length > 0
}

const canOpenServiceExecution = (stage, row) => {
  if (stageInactiveReason(stage)) return false
  if (!row?.artifact_id) return false
  const terminal = ['completed', 'failed', 'cancelled', 'rolled_back'].includes(row.session_status)
  const needDeploy = row.deploy_label === '未到集群'
  const postRbDone = !row.rem_observe && isSessionPostRollbackFace(row.session_status)
  const redeploy = (needDeploy || postRbDone) && (!row.session_id || terminal || postRbDone)
  // 有进行中会话且未要求重发：不开第二份。已对齐允许「强制再发」（无会话或终态会话）。
  if (row.session_id && !redeploy) {
    if (!row.live_aligned) return false
    if (row.session_status && !terminal) return false
  }
  if (stage.admission === 'pending' || stage.admission === 'failed') return false
  return (
    stage.status === 'ready' ||
    stage.status === 'pending' ||
    stage.status === 'releasing' ||
    stage.status === 'verified' ||
    stage.status === 'failed'
  )
}

// cdRows 是**跨服务×环境的就绪聚合**（cd-readiness，实测 ~2-3s ✓）：它只用来算「去发布」这类
// 动作的阻断原因 ✓，不是首屏内容 ⇒ 不挡首屏 ✓，也不跟着 4s 轮询重复拉 ✓。
// cdLoading 期间的语义是「还不知道」✓：动作先按"核对中"禁用 ✓，而不是误判成可点 ✓。
const cdRows = ref([])
const cdLoading = ref(false)
const cdLoadedAt = ref(0)
const cdLoadedApp = ref('')
// CD 就绪变化只由部署/会话动作驱动 ✓，所以轮询侧最多每 30s 复核一次 ✓（动作后的非 quiet 重载一定会拉 ✓）。
const CD_POLL_MS = 30000

const cdPollDue = (appId) =>
  cdLoadedApp.value !== appId || Date.now() - cdLoadedAt.value > CD_POLL_MS

const readinessFor = (serviceId, envId) =>
  (cdRows.value || []).find(
    (r) => r.service_id === serviceId && r.environment_id === envId,
  )

// 正式方式中文名以 catalog 为唯一来源（含 slot_rollout=灰度滚动、gray=灰度白名单验证），
// 认不出/还没加载时才退回「档案形态」，不再本地维护一份类型枚举。
const rolloutLabelOf = (types) => {
  const t = String((types || [])[0] || '').trim()
  const hit = RELEASE_SESSION_TYPE_OPTIONS.find((opt) => opt.value === t)
  return hit?.label || '档案形态'
}

const execConfirmSentence = computed(() => {
  const env = execModal.env_label || '该环境'
  const how = execModal.rollout_label || '档案形态'
  if (execModal.execution_mode === 'full_link') {
    return `将按 ${how} 把同泳道服务发到「${env}」`
  }
  const svc = execModal.service_label || '该服务'
  return `将按 ${how} 把「${svc}」发到「${env}」`
})

const execBlockReason = computed(() => {
  if (execModal.needs_force && !execModal.force) {
    return execModal.execution_mode === 'full_link'
      ? '同泳道已有执行面：请勾选「强制重开」，或先打回 / 办结后再发'
      : '该服务已有执行面：请勾选「强制重开」，或先打回 / 办结后再发'
  }
  if (execModal.execution_mode === 'single' && !execModal.service_id) {
    return '缺少服务'
  }
  if (execModal.need_session_pick && !execModal.session_type) {
    return '请选择正式发布方式'
  }
  if (execModal.execution_mode === 'full_link') {
    const bound = (detail.value?.stages || []).find((s) => s.stage_key === execModal.stage_key)
    if ((bound?.bindings || []).length < 2) return '全链路至少需要 2 个已绑定服务'
  }
  const row = readinessFor(
    execModal.service_id || execModal.entry_service_id,
    (detail.value?.stages || []).find((s) => s.stage_key === execModal.stage_key)?.environment_id,
  )
  return applicationReleaseOpenBlockReason(row)
})

const stageHasOpenExecution = (stage) => {
  if (!stage) return false
  if (stage.status !== 'releasing' && stage.status !== 'rolling_back') return false
  return !!(
    stage.execution_ref?.release_session_id || stage.execution_ref?.release_program_id
  )
}

const shortId = (id) => (id ? String(id).slice(0, 8) : '-')
const shortCommit = (sha) => {
  const s = String(sha || '').trim()
  if (!s) return ''
  return s.length > 7 ? s.slice(0, 7) : s
}
const artifactSourceTitle = (row) => {
  const parts = []
  if (row?.git_ref) parts.push(`分支 ${row.git_ref}`)
  if (row?.git_sha) parts.push(`提交 ${row.git_sha}`)
  return parts.join(' · ')
}
const baselineArtifactTitle = (row) => {
  const parts = []
  if (row?.baseline_tag) parts.push(`tag ${row.baseline_tag}`)
  if (row?.baseline_digest) parts.push(`digest ${row.baseline_digest}`)
  if (row?.baseline_ref) parts.push(row.baseline_ref)
  return parts.join(' · ')
}
const envLabel = (id) => envNameMap.value.get(id) || shortId(id)

const tracksModalTitle = computed(() => {
  const stage = (detail.value?.stages || []).find((s) => s.stage_key === tracksModal.stage_key)
  if (!stage) return '配置验证轨'
  return `配置「${envLabel(stage.environment_id || stage.stage_key)}」验证轨`
})
const serviceLabel = (id) => serviceNameMap.value.get(id) || shortId(id)

/** 验证轨主体名：服务 → 应用（平台级套件）→ 短码。 */
const trackSubjectLabel = (subject) => {
  const id = String(subject || '').trim()
  if (!id) return '本应用'
  if (serviceNameMap.value.get(id)) return serviceNameMap.value.get(id)
  if (detail.value?.application_id === id) return appLabel.value || shortId(id)
  return shortId(id)
}

const admissionColor = (v) => {
  switch (v) {
    case 'passed':
      return 'green'
    case 'pending':
      return 'orangered'
    case 'failed':
      return 'red'
    default:
      return 'gray'
  }
}

const formatTime = (v) => {
  if (!v) return '-'
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString()
}

const sessionIdOf = (binding, stage) =>
  binding?.session_id ||
  stage?.execution_ref?.release_session_id ||
  ''

/** 多服务场景：会话优先读 binding；阶段级 session 仅回落到「唯一已绑定」服务，避免全员误标。 */
const sessionIdForService = (binding, stage) => {
  if (binding?.session_id) return binding.session_id
  const stageSid = stage?.execution_ref?.release_session_id
  if (!stageSid || stage?.execution_ref?.release_program_id) return ''
  if ((stage.bindings || []).some((b) => b?.session_id)) return ''
  const bound = (stage.bindings || []).filter((b) => b?.artifact_id)
  if (bound.length === 1 && binding?.service_id === bound[0].service_id) return stageSid
  return ''
}
const executionOf = (stage) =>
  (executions.value || []).find((e) => e.stage_key === stage?.stage_key)

const envTypeOf = (stage) => envTypeMap.value.get(stage?.environment_id) || ''

const unsetRolloutText = (stage) => {
  const ph = currentReleasePhase(stage)
  if (ph === 'pre') return '未开。预发只走直发，请在下方服务行点「去发布」。'
  if (ph === 'gray') return '未开。灰度打候选，不切主流量。请在下方服务行各自发布。'
  if (fullLinkBeforeFormal(stage)) {
    return '未开。先在服务行去发布。预发和灰度在同一条会话里走完，发布方式开会话时就按部署单元档案定下；全链路留到正式。'
  }
  const kind = envTypeOf(stage)
  if (kind === 'dev') return '未开。开发环境通常各自发布，请在下方服务行点「去发布」。'
  if (kind === 'test') return '未开。测试环境通常各自发布，请在下方服务行点「去发布」。'
  if (kind === 'staging') {
    return '未开。集成是进入生产前的环境，通常各自发布，默认只有正式。请在下方服务行点「去发布」。'
  }
  if (kind === 'pre') {
    return '未开。生产里的预发是阶段，打独立入口，不再占主轴一站。这一站是旧的预发环境，自己只有正式。请在下方服务行点「去发布」。'
  }
  if (kind === 'prod') return '未开。生产要一起放量时走全链路；也可以在服务行各自发布。'
  return '未开。各自发布请在下方服务行点「去发布」。'
}

const fullLinkButtonType = (stage) => (envTypeOf(stage) === 'prod' ? 'primary' : 'outline')

const showFullLinkChoice = (stage) => {
  if (rolloutOf(stage).kind !== 'unset') return false
  if ((detail.value?.members || []).length < 2) return false
  const ph = currentReleasePhase(stage)
  if (ph === 'pre' || ph === 'gray') return false
  if (fullLinkBeforeFormal(stage)) return false
  if (stage?.status !== 'ready' && stage?.status !== 'releasing' && stage?.status !== 'verified') return false
  if (stageInactiveReason(stage)) return false
  return true
}

const rolloutOf = (stage) => {
  const ph = activePhaseOf(stage)
  if (ph) {
    const opened = stageServiceRows(stage).filter((row) => row.session_id)
    if (ph.rollout === 'full_link' || ph.execution_ref?.release_program_id) {
      return { kind: 'full_link', sessionType: '', inProgram: opened.length, outside: 0 }
    }
    if (opened.length) return { kind: 'separate' }
    return { kind: 'unset' }
  }
  const exec = executionOf(stage)
  const opened = stageServiceRows(stage).filter((row) => row.session_id)
  const inProgram = opened.filter((row) => row.program_id).length
  const outside = opened.length - inProgram
  if (exec?.release_program_id && inProgram > 0 && outside > 0) {
    return {
      kind: 'mixed',
      sessionType: exec.program_session_type || '',
      inProgram,
      outside,
    }
  }
  if (exec?.release_program_id) {
    return { kind: 'full_link', sessionType: exec.program_session_type || '', inProgram, outside: 0 }
  }
  if (opened.length) return { kind: 'separate' }
  return { kind: 'unset' }
}

const admitRuleText = (exec) => {
  const key = String(exec?.admit_key || '').trim()
  if (!key) return '未写入'
  const count = Number(exec?.admit_value_count) || 0
  return `${key} · ${count} 个值`
}

const admissionOf = (stage) =>
  (admissions.value || []).find((a) => a.stage_key === stage?.stage_key) ||
  (stage?.admission_ticket_id
    ? { stage_key: stage.stage_key, ticket_id: stage.admission_ticket_id }
    : null)

const ticketIdOf = (stage) =>
  stage?.admission_ticket_id ||
  admissionOf(stage)?.ticket_id ||
  ''

const promoteTaskId = (stage) =>
  stage?.execution_ref?.promote_pipeline_task_id ||
  executionOf(stage)?.promote_pipeline_task_id ||
  ''

const ticketIsClosed = computed(() => {
  const st = detail.value?.status
  return st === 'completed' || st === 'aborted' || st === 'failed'
})

const wantsRemediationFocus = computed(
  () => String(route.query.focus || '') === 'remediation',
)

const remIsActive = computed(() => {
  const st = remediation.value?.status
  return st === 'in_progress' || st === 'pending'
})

const pickRemediationStage = () => {
  const list = stages.value || []
  const focus = list.find((s) => s.stage_key === detail.value?.current_stage_key)
  if (focus?.baseline?.captured_at) return focus
  return (
    [...list]
      .filter(
        (s) =>
          s?.baseline?.captured_at &&
          s.status !== 'pending' &&
          s.status !== 'skipped',
      )
      .sort((a, b) => (b.order || 0) - (a.order || 0))[0] || null
  )
}

const closedRemediationCta = () => {
  if (!remediation.value) return null
  return {
    kind: 'focus_remediation',
    label: remIsActive.value ? '去成员进度收尾' : '查看回滚记录',
  }
}

const applyRemediationFocus = () => {
  if (!wantsRemediationFocus.value) return
  nextTick(() => {
    const el = document.querySelector('.stage-services')
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' })
      return
    }
    Message.info(
      ticketIsClosed.value
        ? '发版单已结束，不能再从本单回上一版。要回到上一版，请新建发版单'
        : '请点本环境「回上一版」发起，再在成员服务进度行操作回滚',
    )
  })
}

const canCompleteRemediationOnStage = (stage) =>
  stage?.status === 'rolling_back' &&
  remIsActive.value &&
  remediation.value?.stage_key === stage?.stage_key

const completeRemediationBlockReason = (stage) => {
  if (!canCompleteRemediationOnStage(stage)) return '当前环境没有进行中的回上一版'
  const members = remediation.value?.members || []
  const busy = members.filter((m) => m.status === 'rolling' || m.status === 'pending')
  if (busy.length) {
    return `还有 ${busy.length} 个服务待回滚或回滚中，先在行操作处理完`
  }
  const failed = members.filter((m) => m.status === 'failed')
  if (failed.length) {
    return `还有 ${failed.length} 个服务回滚失败，先在行操作「重试回滚」`
  }
  return ''
}

const canActStage = (stage) => {
  if (!detail.value || detail.value.status !== 'in_progress') return false
  return stage.stage_key === detail.value.current_stage_key
}

const focusStage = computed(
  () =>
    stages.value.find((s) => s.stage_key === detail.value?.current_stage_key) ||
    null,
)

/**
 * 可回退到该阶段：进行中发版单；目标非 pending/skipped；
 * 且目标顺序 ≤ 当前焦点（含焦点自身）。用于生产出问题后回到测试/开发重走。
 */
const canRetreatToStage = (stage) => {
  if (!detail.value || detail.value.status !== 'in_progress') return false
  if (!stage?.status || stage.status === 'pending' || stage.status === 'skipped') {
    return false
  }
  const focus = focusStage.value
  if (!focus) return false
  return (stage.order || 0) <= (focus.order || 0)
}

/** 焦点「阶段回退」可选目标（按路径顺序）。 */
const retreatTargetStages = computed(() =>
  (stages.value || []).filter((s) => canRetreatToStage(s)),
)

/** 路径首阶段无前序可回，不展示回退；仅非首焦点且有可回目标时开放。 */
const canPickRetreatFromFocus = (stage) => {
  if (!canActStage(stage)) return false
  const order = stage?.order || 0
  const isPathFirst = !(stages.value || []).some((s) => (s.order || 0) < order)
  if (isPathFirst) return false
  return retreatTargetStages.value.length > 0
}

const retreatTargetDownstreamHint = (target) => {
  if (!target) return ''
  const names = (stages.value || [])
    .filter(
      (s) =>
        (s.order || 0) > (target.order || 0) &&
        s.status &&
        s.status !== 'pending' &&
        s.status !== 'skipped',
    )
    .map((s) => envLabel(s.environment_id || s.stage_key))
  return names.length
    ? `将同时重置下游发版状态：${names.join('、')}。若这些环境仍在跑相对冻结基线有差异的版本，确认回退时会先还原到基线再改单据。`
    : ''
}

const retreatModalDownHint = computed(() => {
  const target = retreatTargetStages.value.find(
    (s) => s.stage_key === retreatModal.target_stage_key,
  )
  return retreatTargetDownstreamHint(target)
})

const openRetreatModal = () => {
  const opts = retreatTargetStages.value
  if (!opts.length) {
    Message.warning('没有可回退的阶段')
    return
  }
  const focusKey = detail.value?.current_stage_key
  // 默认选更早的已触达阶段（生产焦点待开始时，回到开发/测试）
  const preferred =
    opts.find((s) => s.stage_key !== focusKey) || opts[0]
  retreatModal.target_stage_key = preferred.stage_key
  retreatModal.visible = true
}

const submitRetreatModal = () => {
  const target = (stages.value || []).find(
    (s) => s.stage_key === retreatModal.target_stage_key,
  )
  if (!target || !canRetreatToStage(target)) {
    Message.warning('请选择可回退的目标阶段')
    return
  }
  return withAct(async () => {
    await API.mdeploy.ApplicationReleaseRetreat(
      detail.value.id,
      target.stage_key,
      {},
    )
    retreatModal.visible = false
    await loadDetail()
    selectStage(target.stage_key)
    Message.success(
      `已回退到「${envLabel(target.environment_id || target.stage_key)}」`,
    )
  })
}

const isSelfCreator = computed(() => {
  // 平台超管可自批，方便联调验收
  if (authzStore.isAdmin) return false
  const creator = String(detail.value?.create_by || '').trim()
  const me = String(token.value?.user_name || '').trim()
  return !!(creator && me && creator === me)
})

const canOpenExecution = (stage) => {
  if (!canActStage(stage)) return false
  if (stage.admission === 'pending' || stage.admission === 'failed') return false
  return true
}

/** draft 任意阶段，或 in_progress 且未 passed 的焦点阶段 */
const canConfigureTracks = (stage) => {
  const st = detail.value?.status
  if (!stage || stage.status === 'passed') return false
  if (st === 'draft') return true
  if (st === 'in_progress') return canActStage(stage)
  return false
}

const canDecideTracks = (stage) => {
  if (!canActStage(stage)) return false
  return stage.status !== 'passed'
}

const trackPurposeList = (stage) => {
  const order = ['pre', 'gray', 'formal']
  const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
  const listed = order.filter((item) => phases.includes(item))
  return listed.length ? listed : ['formal']
}

const trackRowOn = (step, key) =>
  tracksModal.rows.some((row) => row.step === step && row.track_key === key)

const trackRowRequired = (step, key) =>
  tracksModal.rows.some((row) => row.step === step && row.track_key === key && row.required)

const toggleTrackRow = (step, key, on) => {
  if (on) {
    if (!trackRowOn(step, key)) {
      tracksModal.rows.push({ step, track_key: key, required: false })
    }
    return
  }
  tracksModal.rows = tracksModal.rows.filter((row) => !(row.step === step && row.track_key === key))
}

const setTrackRequired = (step, key, required) => {
  const row = tracksModal.rows.find((item) => item.step === step && item.track_key === key)
  if (row) row.required = !!required
}

const openTracksModal = (stage) => {
  tracksModal.stage_key = stage.stage_key
  tracksModal.purposes = trackPurposeList(stage)
  tracksModal.multi = stageHasEarlyPhases(stage)
  const previous = tracksOf(stage)
  tracksModal.rows = previous.map((track) => ({
    step: trackPurpose(track),
    track_key: track.track_key,
    required: !!track.required,
  }))
  tracksModal.selectedKeys = previous.map((t) => t.track_key)
  tracksModal.requiredKeys = previous
    .filter((t) => t.required)
    .map((t) => t.track_key)
  tracksModal.visible = true
}

const saveTracksModal = () =>
  withAct(async () => {
    const stage = (detail.value?.stages || []).find((s) => s.stage_key === tracksModal.stage_key)
    const previous = tracksOf(stage)
    const prevByIdentity = new Map(
      previous.map((track) => [`${trackPurpose(track)}:${track.track_key}`, track]),
    )
    let tracks
    if (tracksModal.multi) {
      tracks = []
      for (const purpose of tracksModal.purposes) {
        for (const opt of trackKeyOptions.value) {
          if (!trackRowOn(purpose, opt.value)) continue
          const prev = prevByIdentity.get(`${purpose}:${opt.value}`)
          tracks.push({
            track_key: opt.value,
            step: purpose,
            required: trackRowRequired(purpose, opt.value),
            label: prev?.label || '',
            note: prev?.note || '',
          })
        }
      }
    } else {
      const selected = new Set(tracksModal.selectedKeys || [])
      const required = new Set(
        (tracksModal.requiredKeys || []).filter((k) => selected.has(k)),
      )
      const prevByKey = new Map(previous.map((track) => [track.track_key, track]))
      tracks = [...selected].map((key) => {
        const prev = prevByKey.get(key)
        return {
          track_key: key,
          step: prev?.step || '',
          required: required.has(key),
          label: prev?.label || '',
          note: prev?.note || '',
        }
      })
    }
    await API.mdeploy.ApplicationReleaseSetTracks(
      detail.value.id,
      tracksModal.stage_key,
      { tracks },
    )
    tracksModal.visible = false
    await loadDetail()
    Message.success('验证轨已保存')
  })

const latestTrackRuns = (track) => {
  const latest = new Map()
  for (const run of track?.runs || []) {
    if (run?.superseded) continue
    latest.set(run.subject || '', run)
  }
  return [...latest.values()]
}

const trackRunEntries = (track) => {
  const runs = latestTrackRuns(track)
  return runs.map((run, index) => {
    const report = run?.report || {}
    return {
      id: run.pipeline_task_id || run.subject || String(index),
      subject: run.subject || '',
      service_label: serviceLabel(run.subject),
      rawRef: report.raw_ref || '',
      status: run.status,
      note: run.note || '',
      startedAt: run.started_at || '',
      finishedAt: run.finished_at || '',
      pipelineTaskId: run.pipeline_task_id || '',
    }
  })
}

const trackIsMultiRun = (track) => trackRunEntries(track).length > 1

const soleTrackRun = (track) => {
  const runs = trackRunEntries(track)
  return runs.length === 1 ? runs[0] : null
}

const trackReportCoverage = (track) => {
  const items = trackRunEntries(track)
  const runnable = items.filter((item) => item.status !== 'noted')
  const withReport = runnable.filter((item) => item.rawRef).length
  return { withReport, runnable: runnable.length, total: items.length }
}

const trackReportLinkLabel = (track) => {
  const { withReport, runnable } = trackReportCoverage(track)
  if (!runnable) return '查看结果'
  if (withReport === runnable) return `查看结果 · 报告齐备`
  return `查看结果 · ${withReport}/${runnable} 有报告`
}

const trackNoReportShort = (item) => {
  if (item?.note === '验证没有跑完') return '未完成'
  if (item?.note === '跑完了，但没有本阶段的成功证据') return '报告同步中'
  return '暂无报告'
}

const trackNoReportReason = (item) => {
  if (item?.note === '验证没有跑完') return '这次检查没有跑完（排队超时或中途失败），所以还没有报告。可点「再检查一次」。'
  if (item?.note === '跑完了，但没有本阶段的成功证据') return '检查已结束，报告可能还在同步；刷新后仍没有，再点「再检查一次」。'
  if (item?.note) return item.note
  return '这次检查没有留下报告。打开「运行日志」确认检查命令是否写出了报告文件。'
}

const trackOverview = (stage) => {
  const tracks = displayTracksOf(stage)
  let passed = 0
  let blocking = 0
  let running = 0
  let withReport = 0
  let runnable = 0
  for (const track of tracks) {
    if (track.status === 'passed' || track.status === 'skipped') passed += 1
    if (track.required && track.status !== 'passed' && track.status !== 'skipped') blocking += 1
    running += runningTrackRuns(track).length
    const cov = trackReportCoverage(track)
    withReport += cov.withReport
    runnable += cov.runnable
  }
  const reportOk = runnable > 0 && withReport === runnable
  return {
    total: tracks.length,
    passed,
    blocking,
    running,
    reportText: runnable ? `${withReport}/${runnable}` : '—',
    reportColor: !runnable ? 'gray' : reportOk ? 'green' : withReport ? 'orangered' : 'red',
  }
}

const trackCanRerun = (stage, track) =>
  canDecideTracks(stage) && track?.status === 'passed'

const formatTrackWhen = (value) => {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const trackMoment = (track) => {
  let best = 0
  let iso = ''
  let running = false
  for (const item of trackRunEntries(track)) {
    const raw = item.status === 'running' ? (item.startedAt || item.finishedAt) : (item.finishedAt || item.startedAt)
    if (!raw) continue
    const ms = new Date(raw).getTime()
    if (Number.isNaN(ms) || ms < best) continue
    best = ms
    iso = raw
    running = item.status === 'running'
  }
  if (iso) return { text: formatTrackWhen(iso), running }
  if (track?.decided_at) return { text: formatTrackWhen(track.decided_at), decided: true }
  return null
}

const trackWhenText = (track) => {
  const moment = trackMoment(track)
  if (!moment?.text) return ''
  if (moment.running) return `开始于 ${moment.text}`
  if (moment.decided) return `结论于 ${moment.text}`
  return moment.text
}

const runWhenText = (item) => {
  if (item?.status === 'running' && item.startedAt) return `开始于 ${formatTrackWhen(item.startedAt)}`
  if (item?.finishedAt) return formatTrackWhen(item.finishedAt)
  if (item?.startedAt) return formatTrackWhen(item.startedAt)
  return '—'
}

const TRACK_REPORT_NOISE = new Set(['已有符合本阶段的证据', '已有报告', '套件没有留下报告', '这次没有报告'])

const trackFactText = (track) => {
  if (runningTrackRuns(track).length) return runningSummary(track)
  const parts = []
  const seen = new Set()
  const push = (text) => {
    if (!text || seen.has(text) || TRACK_REPORT_NOISE.has(text)) return
    seen.add(text)
    parts.push(text)
  }
  push(track?.note || '')
  for (const item of trackRunEntries(track)) {
    if (item.status === 'running') continue
    if (item.status === 'noted') push(item.note || '暂无入口')
    else if (item.note === '已取消' || item.status === 'failed') push(item.note)
  }
  return parts.join(' · ')
}

const trackProcess = (track) => {
  const running = runningTrackRuns(track)
  const one = soleTrackRun(track)
  if (running.length === 1 && running[0].pipelineTaskId) return { to: trackLogTo(running[0].pipelineTaskId) }
  if (running.length === 1) return { reason: '任务还没派出去，稍后再看日志' }
  if (running.length > 1) return {}
  if (one?.pipelineTaskId) return { to: trackLogTo(one.pipelineTaskId) }
  return {}
}

const trackActionPlan = (stage, track) => {
  const primary = []
  const more = []
  const running = runningTrackRuns(track)
  if (running.length === 1 && running[0].pipelineTaskId) {
    primary.push({
      key: 'cancel',
      label: '取消',
      danger: true,
      run: () => cancelTrackRun(running[0]),
    })
  } else if (running.length === 1) {
    primary.push({
      key: 'cancel',
      label: '取消',
      danger: true,
      disabled: true,
      reason: '任务还没派出去，稍后再取消',
    })
  }
  const block = trackRunBlock(stage, track)
  if (trackCanRerun(stage, track)) {
    primary.push({
      key: 'rerun',
      label: '再检查一次',
      disabled: !!block,
      reason: block,
      run: () => runTrack(stage, track, true),
    })
  } else if (canDecideTracks(stage) && (track.status === 'pending' || track.status === 'failed')) {
    const runAct = {
      key: 'run',
      label: '开始检查',
      disabled: !!block,
      reason: block,
      run: () => runTrack(stage, track),
    }
    if (running.length) more.push(runAct)
    else primary.push(runAct)
  }
  if (canDecideTracks(stage) && (track.status === 'pending' || track.status === 'failed')) {
    const deny = permDenyReason('mdeploy.release:write')
    more.push(
      { key: 'pass', label: '通过', disabled: !!deny, reason: deny, run: () => decideTrack(stage, track, 'passed') },
      { key: 'skip', label: '跳过', disabled: !!deny, reason: deny, run: () => decideTrack(stage, track, 'skipped') },
      { key: 'fail', label: '标为失败', danger: true, disabled: !!deny, reason: deny, run: () => decideTrack(stage, track, 'failed') },
    )
  }
  return { primary, more }
}

const trackLogTo = (id) => ({ name: 'TaskDetail', params: { id }, query: { tab: 'logs' } })

const runningTrackRuns = (track) => trackRunEntries(track).filter((item) => item.status === 'running')

const trackRunStatusLabel = (status, note) => {
  if (note === '已取消') return '已取消'
  if (status === 'running') return '检查中'
  if (status === 'noted') return '暂无入口'
  if (status === 'passed') return '已通过'
  if (status === 'failed') return '未通过'
  return applicationReleaseTrackStatusLabel(status)
}

const trackRunStatusColor = (status, note) => {
  if (note === '已取消' || status === 'noted') return 'gray'
  if (status === 'running') return 'arcoblue'
  return applicationReleaseTrackStatusColor(status)
}

const trackReportItems = computed(() => trackRunEntries(trackReport.value?.track))

const trackReportStats = computed(() => {
  const items = trackReportItems.value
  let passed = 0
  let failed = 0
  let withReport = 0
  let runnable = 0
  for (const item of items) {
    if (item.status === 'noted') continue
    runnable += 1
    if (item.rawRef) withReport += 1
    if (item.status === 'passed') passed += 1
    else if (item.status === 'failed') failed += 1
  }
  return {
    passed,
    failed,
    withReport,
    runnable,
    reportColor: !runnable ? 'gray' : withReport === runnable ? 'green' : withReport ? 'orangered' : 'red',
  }
})

const trackReportVisible = ref(false)
const trackReport = ref(null)

const trackReportTitle = computed(() => {
  const track = trackReport.value?.track
  const label = track?.label || applicationReleaseTrackKeyLabel(track?.track_key)
  return label ? `${label} · 各服务结果` : '各服务检查结果'
})

const openTrackReport = (stage, track) => {
  trackReport.value = { stage, track }
  trackReportVisible.value = true
}

const syncOpenTrackReport = () => {
  const current = trackReport.value
  if (!trackReportVisible.value || !current) return
  const stage = (detail.value?.stages || []).find((item) => item.stage_key === current.stage?.stage_key)
  const track = tracksOf(stage).find((item) => item.track_key === current.track?.track_key && trackPurpose(item) === trackPurpose(current.track))
  if (stage && track) trackReport.value = { stage, track }
}

const cancelTrackRun = (item) => {
  if (!item?.pipelineTaskId) return
  const name = item.service_label || '这一条'
  Modal.confirm({
    title: `取消「${name}」这次检查？`,
    content: '取消后可以再检查这一条。其他服务不受影响。',
    onOk: () => withAct(async () => {
      await API.flow.CancelTask(item.pipelineTaskId, { reason: '取消这次检查' })
      await loadDetail({ quiet: true })
      Message.success(`已取消 ${name}`)
    }),
  })
}

const rerunTrackSubject = (item) => {
  const current = trackReport.value
  if (!current?.stage || !current?.track || !item?.subject) return
  const name = item.service_label || '这一条'
  Modal.confirm({
    title: `再检查一次「${name}」？`,
    content: '只重新检查这一个服务。其他服务本次结果保留不变。',
    onOk: () => withAct(async () => {
      await API.mdeploy.ApplicationReleaseRunTrack(
        detail.value.id,
        current.stage.stage_key,
        current.track.track_key,
        { phase: trackRunPhase(current.stage, current.track), rerun: true, subject: item.subject },
      )
      await loadDetail({ quiet: true })
      Message.success(`已提交 ${name}`)
    }),
  })
}

const askTrackReport = () => {
  const current = trackReport.value
  const releaseId = detail.value?.id
  if (!current || !releaseId) return
  const label = current.track?.label || applicationReleaseTrackKeyLabel(current.track?.track_key)
  const taskIds = trackReportItems.value.map((item) => item.pipelineTaskId).filter(Boolean)
  assistant.open({
    namespace: detail.value?.namespace || token.value?.namespace_name || 'default',
    surface: 'verify_report',
    resource_kind: 'application_release',
    resource_id: releaseId,
    hints: {
      track_key: current.track?.track_key || '',
      track_label: `${label}报告`,
      stage_key: current.stage?.stage_key || '',
      pipeline_task_ids: taskIds.join(','),
    },
    preset_prompt: '看这次质量检查的运行日志：哪一步没过，日志里的原因是什么，要改哪里再检查',
  })
}

const runningSummary = (track) => {
  const running = runningTrackRuns(track)
  const names = running.map((item) => item.service_label).filter(Boolean)
  if (!names.length) return `${running.length} 个检查中`
  if (names.length <= 3) return `${names.join('、')}检查中`
  return `${names.slice(0, 2).join('、')}等 ${names.length} 个检查中`
}

const openTrackReportFile = async (item) => {
  const ref = item?.rawRef || ''
  if (!ref) return
  if (/^https?:\/\//.test(ref)) {
    window.open(ref, '_blank', 'noopener')
    return
  }
  const releaseId = detail.value?.id
  if (!releaseId || !item.pipelineTaskId) {
    Message.warning('这次检查还没有可打开的报告')
    return
  }
  await withAct(async () => {
    const out = await API.mdeploy.ApplicationReleaseTrackReportFile(releaseId, item.pipelineTaskId)
    const url = out?.url || out?.data?.url
    if (!url) {
      Message.warning('这次检查还没有可打开的报告')
      return
    }
    window.open(url, '_blank', 'noopener')
  })
}

const runTrack = (stage, track, rerun = false) => {
  const label = track.label || applicationReleaseTrackKeyLabel(track.track_key)
  Modal.confirm({
    title: rerun ? `再检查一次「${label}」？` : `开始检查「${label}」？`,
    content: rerun
      ? '会对相关服务再跑一轮检查。过程写在运行日志里，报告会更新为这一次的结果。'
      : '按各服务配置的检查命令执行。完成后可在「查看结果」里打开报告；没有检查入口的服务会标为「暂无入口」。',
    onOk: () =>
      withAct(async () => {
        await API.mdeploy.ApplicationReleaseRunTrack(
          detail.value.id,
          stage.stage_key,
          track.track_key,
          { phase: trackRunPhase(stage, track), rerun: !!rerun },
        )
        await loadDetail()
        Message.success(rerun ? `已重新提交 ${label}` : `已提交 ${label}`)
        if (trackReportVisible.value && trackReport.value?.track?.track_key === track.track_key) {
          const nextStage = (detail.value?.stages || []).find((item) => item.stage_key === stage.stage_key)
          const nextTrack = tracksOf(nextStage).find((item) => item.track_key === track.track_key)
          if (nextStage && nextTrack) {
            trackReport.value = { stage: nextStage, track: nextTrack }
          }
        }
      }),
  })
}

const decideTrack = (stage, track, status) => {
  const label =
    track.label || applicationReleaseTrackKeyLabel(track.track_key)
  const statusText =
    status === 'passed' ? '通过' : status === 'skipped' ? '跳过' : '失败'
  Modal.confirm({
    title: `把「${label}」记为${statusText}？`,
    content:
      status === 'failed'
        ? '记为失败不会自动打回环境；需要的话再手动打回或改结论。'
        : '人工改结论后，会按新结果判断能不能进入下一环境。',
    onOk: () =>
      withAct(async () => {
        await API.mdeploy.ApplicationReleaseDecideTrack(
          detail.value.id,
          stage.stage_key,
          track.track_key,
          { status, phase: trackRunPhase(stage, track) },
        )
        await loadDetail()
        Message.success(`已标记 ${label}：${statusText}`)
      }),
  })
}

const isFirstReleaseStage = (stage) => {
  const stages = detail.value?.stages || []
  if (!stage || !stages.length) return false
  const first = [...stages].sort((a, b) => (a.order || 0) - (b.order || 0))[0]
  return first?.stage_key === stage.stage_key
}

const artifactSelectionBlock = (stage) => {
  if (!stage) return '无法确定发版阶段'
  if (!isFirstReleaseStage(stage)) return '后续环境的制品只能由上一环境晋升而来，不能在这里更换'
  const status = stage.status || 'pending'
  if (status !== 'pending' && status !== 'ready') {
    return '这一版正在发布，不能中途更换。把本环境打回就绪后，才能再选制品'
  }
  return ''
}

const artifactHeadHint = (stage) => {
  if (stageIsRollingBack(stage)) {
    const p = stageProgress(stage)
    const parts = [`已回滚 ${p.rolled_back}/${p.total}`]
    if (p.rolling) parts.push(`${p.rolling} 进行中`)
    if (p.rollback_failed) parts.push(`${p.rollback_failed} 失败`)
    if (p.rollback_pending) parts.push(`${p.rollback_pending} 待回滚`)
    return `回滚观察：发布状态列以补救态为准。${parts.join(' · ')}。失败/待回滚在行操作处理，办结后点表头「完成补救」`
  }
  const base = '看每个服务怎么发、发到哪了；制品/基线/门禁齐了还不等于已发完'
  const block = artifactSelectionBlock(stage)
  if (block) return `${base}。${block}`
  if (isFirstReleaseStage(stage)) {
    return `${base}。可以「用最新制品」，或在服务行「换制品」。只改绑定，不发布`
  }
  return base
}

const showLatestArtifacts = (stage) => !stageInactiveReason(stage) && !artifactSelectionBlock(stage)

/** 非焦点 / 草稿时整行操作替换为说明（阶段操作仅焦点可做）。 */
const latestArtifactBlock = (stage) => stageInactiveReason(stage) || artifactSelectionBlock(stage)

const fillLatestArtifacts = (stage) => {
  const reason = latestArtifactBlock(stage)
  if (reason) {
    Message.warning(reason)
    return
  }
  Modal.confirm({
    title: '用最新制品',
    content: '本环境每个服务都会改成当前最新可用制品。已经手选的版本会被盖掉。这一步只改绑定，不会发布。',
    okText: '确认填充',
    cancelText: '取消',
    onOk: () =>
      withAct(async () => {
        try {
          await API.mdeploy.ApplicationReleaseBindArtifacts(
            detail.value.id,
            stage.stage_key,
            { auto_latest: true },
            { skipErrorMessage: true },
          )
          await loadDetail()
          Message.success('已按最新可用制品填充。标着「未到集群」的服务再点「去发布」')
        } catch (e) {
          const payload = getApiExceptionPayload(e)
          if (payload?.reason === APPRELEASE_REASON_NO_AVAILABLE_ARTIFACT) {
            guideRegisterArtifact(payload, stage)
            return
          }
          Message.error(payload?.message || e?.message || '填充最新制品失败')
        }
      }),
  })
}

const stageInactiveReason = (stage) => {
  const st = detail.value?.status
  if (st === 'draft') return '草稿阶段：请先点右上角「启动发版」'
  if (st === 'completed' || st === 'aborted' || st === 'failed') {
    if (remediation.value && remediation.value.stage_key === stage?.stage_key && remIsActive.value) {
      return '发版单已关。这次回上一版还没做完，请到成员服务进度逐个服务点「回滚」。'
    }
    if (remediation.value && remediation.value.stage_key === stage?.stage_key) {
      return '发版单已关。回上一版记录只可查看。'
    }
    return '发版单已结束。本单不再改线上。要回到上一版，请新建发版单。'
  }
  if (st !== 'in_progress') return '当前状态不可操作阶段'
  if (stage?.stage_key !== detail.value?.current_stage_key) {
    return '仅可操作带「焦点」标签的环境；回退请到焦点阶段使用「阶段回退」'
  }
  return ''
}

/** 阶段级去发布：每个成员都被 CD 硬拦时，用同一句原因停住，避免开出没有单元的会话。
 * 缺预发/灰度槽按行处理（初始化发布槽 / 去发布），不要用「还差 N 个」锁住已经齐槽的服务。
 * A/B、蓝绿是正式槽，不能当成缺了多个预发槽。 */
const stageCdOpenBlock = (stage) => {
  const members = detail.value?.members || []
  if (!stage || !members.length) return ''
  // 就绪还没到手时**不能当成"都能发"** ✓：这是首屏要不要禁用主按钮的依据 ✓，
  // 拿 undefined 去算会静默放行 ✗（真实踩到：cd-readiness 是 2-3s 的慢接口 ✓）。
  if (cdLoading.value) return '正在核对环境就绪，稍后重试'
  const reasons = members
    .map((m) => applicationReleaseOpenBlockReason(readinessFor(m.service_id, stage.environment_id)))
    .filter(Boolean)
  if (reasons.length !== members.length) return ''
  const uniq = [...new Set(reasons)]
  if (uniq.length === 1) return uniq[0]
  return `有 ${reasons.length} 个服务还不能发：${uniq[0]}`
}

const stageOpBlockReason = (stage, op) => {
  if (op === 'retreat_pick') {
    if (detail.value?.status !== 'in_progress') return '仅进行中的发版单可回退'
    if (!canPickRetreatFromFocus(stage)) {
      const order = stage?.order || 0
      const isPathFirst = !(stages.value || []).some((s) => (s.order || 0) < order)
      if (isPathFirst) return '路径首阶段无法回退'
      return '没有可回退的前序或本阶段'
    }
    return ''
  }
  const inactive = stageInactiveReason(stage)
  if (inactive) return inactive
  const bindings = stage?.bindings || []
  switch (op) {
    case 'admit':
      if (admissionOf(stage)?.provider === 'webhook') {
        return '本阶段准入走外部 Webhook，请用回调接口决裁（站内不可通过）'
      }
      if (isSelfCreator.value) {
        return `职责分离：你是创建人（${detail.value?.create_by}），不能自批「准入通过」，请换其他审批人`
      }
      return ''
    case 'reject':
      if (admissionOf(stage)?.provider === 'webhook') {
        return '本阶段准入走外部 Webhook，请用回调接口决裁（站内不可驳回）'
      }
      return ''
    case 'promote':
      if (!bindings.length) return '请先在服务行绑定制品后再晋升'
      return ''
    case 'open':
    case 'open_full_link': {
      if (phaseOpenBlock(stage)) return phaseOpenBlock(stage)
      if (op === 'open_full_link' && (currentReleasePhase(stage) === 'pre' || currentReleasePhase(stage) === 'gray')) {
        return currentReleasePhase(stage) === 'pre'
          ? '预发只走直发，不走开全链路'
          : '灰度白名单验证不走开全链路。全链路只在正式阶段'
      }
      if (op === 'open_full_link' && fullLinkBeforeFormal(stage)) {
        return '全链路只在正式阶段。请先在各自会话里走完预发和灰度白名单验证'
      }
      if (stage.admission === 'pending') return '准入审批通过后才能去发布'
      if (stage.admission === 'failed') return '准入已驳回，请重新申请或调整'
      if (op === 'open_full_link' && (detail.value?.members || []).length < 2) {
        return '全链路至少需要 2 个成员服务'
      }
      if (op === 'open_full_link' && bindings.length < 2) {
        return '全链路至少需要 2 个已绑定服务'
      }
      if (
        op === 'open_full_link' &&
        !activePhaseOf(stage)?.execution_ref?.release_program_id &&
        !(stage?.phases || []).length &&
        !stage?.execution_ref?.release_program_id &&
        bindings.some((b) => b?.session_id)
      ) {
        const phases = (stage?.required_phases || []).map((item) => String(item).toLowerCase())
        if (!phases.includes('pre') && !phases.includes('gray')) {
          return '这一环境已有服务各自发布，不能再开全链路'
        }
      }
      if (
        op === 'open_full_link' &&
        (stage?.phases || []).length &&
        !activePhaseOf(stage)?.execution_ref?.release_program_id &&
        (activePhaseOf(stage)?.members || []).some((m) => m.session_id)
      ) {
        return '这一阶段已有服务各自发布，不能再开全链路'
      }
      const cdBlock = stageCdOpenBlock(stage)
      if (cdBlock) return cdBlock
      if (!bindings.length) return '请先在服务行绑定制品'
      return ''
    }
    case 'baseline':
      if (!bindings.length) return '请先绑定至少一个服务的制品'
      return ''
    case 'verify':
      if (undeployedBindingCount(stage)) {
        return `还有 ${undeployedBindingCount(stage)} 个服务的制品未到集群，请先去发布`
      }
      if (
        stage.status === 'releasing' ||
        stage.execution_ref?.release_session_id ||
        stage.execution_ref?.release_program_id ||
        stagePublishSettled(stage)
      ) {
        return ''
      }
      return '请先在服务行「去发布」后再验证（集群已是本单制品时可直接验证）'
    case 'pass':
      return passBlockReason(stage) || ''
    case 'remediation':
      if (!stage.baseline?.captured_at) return '请先在服务行采集基线，再回上一版'
      return ''
    default:
      return ''
  }
}

/**
 * 阶段状态机驱动的操作清单：只收录当前态允许的动作。
 * ≤3 个全部直出；超过 3 个时前 3 直出，其余进「更多」。
 * 仅焦点可操作；「阶段回退」在焦点弹窗中指定目标阶段。
 */
const stageActionPlan = (stage) => {
  if (!canActStage(stage)) {
    return { primary: [], more: [] }
  }

  const bindings = stage?.bindings || []
  const status = stage?.status || 'pending'
  const actions = []
  const push = (item) => {
    actions.push({
      ...item,
      tip: item.tip || STAGE_ACTION_TIPS[item.op] || '',
      blockReason: stageOpBlockReason(stage, item.op),
    })
  }

  // 准入：与阶段态正交，待审时出现
  if (stage.admission === 'pending') {
    if (!ticketIdOf(stage)) {
      push({ op: 'request_admission', label: '申请准入', type: 'outline' })
    }
    push({
      op: 'admit',
      label: '准入通过',
      type: 'primary',
    })
    push({ op: 'reject', label: '驳回准入', status: 'warning' })
  }

  switch (status) {
    case 'pending':
      if (bindings.length) {
        push({ op: 'promote', label: '晋升制品' })
      }
      break
    case 'ready':
      if (stagePublishSettled(stage)) {
        push({ op: 'verify', label: '验证', type: 'primary' })
      }
      push({ op: 'promote', label: '晋升制品' })
      break
    case 'releasing':
      push({ op: 'verify', label: '验证', type: 'primary' })
      if (stage.baseline?.captured_at) {
        push({ op: 'remediation', label: '回上一版', status: 'warning' })
      }
      if (stageHasOpenExecution(stage)) {
        const onProgram = !!stage?.execution_ref?.release_program_id
        push({
          op: 'reopen',
          label: '强制重开',
          tip: onProgram
            ? '废弃这次全链路并按同样方式新建。不会改成各自发布。'
            : '本环境已有发布会话时，废弃旧会话并新建。制品绑定与基线保留。',
        })
      }
      push({ op: 'promote', label: '晋升制品' })
      break
    case 'verified': {
      const next = nextStageAfter(stage)
      const needPromote = next && nextStageLineageMissingCount(stage, next) > 0
      if (needPromote) {
        push({ op: 'promote', label: '晋升制品', type: 'primary' })
        push({ op: 'pass', label: passActionLabel(stage) })
      } else {
        push({ op: 'pass', label: passActionLabel(stage), type: 'primary' })
        if (next) push({ op: 'promote', label: '晋升制品' })
      }
      if (stage.baseline?.captured_at) {
        push({ op: 'remediation', label: '回上一版', status: 'warning' })
      }
      break
    }
    case 'failed':
      if (stage.baseline?.captured_at) {
        push({ op: 'remediation', label: '回上一版', status: 'warning', type: 'primary' })
      }
      break
    default:
      break
  }

  // 焦点：弹窗指定回退到哪个阶段（含前序；焦点自身已触达也可选）
  if (canPickRetreatFromFocus(stage)) {
    push({
      op: 'retreat_pick',
      label: '阶段回退',
      status: 'warning',
      type: status === 'failed' ? 'primary' : undefined,
    })
  }

  if (actions.length && !actions.some((a) => a.type === 'primary')) {
    const firstOk = actions.find((a) => !a.blockReason)
    if (firstOk) firstOk.type = 'primary'
  }

  if (actions.length <= 3) {
    return { primary: actions, more: [] }
  }
  return {
    primary: actions.slice(0, 3),
    more: actions.slice(3),
  }
}

const hasStageActions = (stage) => {
  const plan = stageActionPlan(stage)
  return plan.primary.length > 0 || plan.more.length > 0
}

/** 主按钮禁用时旁白可见原因（不只靠悬停 Tooltip） */
const stagePrimaryBlockHint = (stage) => {
  const blocked = stageActionPlan(stage).primary.find((a) => a.blockReason)
  return blocked?.blockReason || ''
}

const runStageOp = (stage, op) => {
  switch (op) {
    case 'request_admission':
      return doRequestAdmission(stage)
    case 'admit':
      return doAdmit(stage)
    case 'reject':
      return doRejectAdmission(stage)
    case 'promote':
      return openPromoteModal(stage)
    case 'open':
      return openExecModal(stage, null, { force: stageHasOpenExecution(stage) })
    case 'reopen':
      return openExecModal(stage, null, {
        force: true,
        preferFullLink: !!stage?.execution_ref?.release_program_id,
      })
    case 'open_full_link':
      return openExecModal(stage, null, { preferFullLink: true })
    case 'verify':
      return doVerify(stage)
    case 'pass':
      return doAdvance(stage)
    case 'retreat_pick':
      return openRetreatModal()
    case 'remediation':
      return doCreateRemediation(stage)
    default:
      return undefined
  }
}

const startBlockReason = computed(() => {
  if (!detail.value || detail.value.status !== 'draft') return ''
  if (!(detail.value.members || []).length) return '缺少成员服务，请编辑草稿补充'
  if (!(detail.value.stages || []).length) return '缺少环境路径，请编辑草稿补充'
  return ''
})

const nextStepGuideRaw = computed(() => {
  const d = detail.value
  if (!d) return null
  if (d.status === 'draft') {
    return {
      title: '先启动发版',
      desc: '草稿只记下「发哪些服务、走哪些环境」。启动后才能选版本并真正发布。',
      steps: [
        '核对成员服务与环境路径（不对可点「编辑草稿」）',
        '点右上角「启动发版」',
        '在带「焦点」的环境里：绑定制品 →（如需）准入 → 去发布',
      ],
      hint: '启动前表格里的发布操作会灰掉，这是正常的',
      cta: {
        kind: 'start',
        label: '启动发版',
        needsWrite: true,
        blockReason: startBlockReason.value,
      },
    }
  }
  if (d.status === 'in_progress') {
    const stage = (d.stages || []).find((s) => s.stage_key === d.current_stage_key)
    if (!stage) {
      return {
        title: '当前环境信息异常',
        desc: '发版已开始，但找不到正在进行的环境。请刷新页面；仍异常可联系管理员。',
        steps: [],
        hint: '',
        cta: { kind: 'refresh', label: '刷新页面' },
      }
    }
    const env = envLabel(stage.environment_id || stage.stage_key)
    if (!(stage.bindings || []).length) {
      return {
        title: `为「${env}」里的服务绑定制品`,
        desc: '每个服务都要指定「这次要发哪个构建版本」（绑定制品），选齐后才能继续。',
        steps: [
          '在下方成员服务表，逐行点「绑定制品」',
          '如果没有可用版本，按页面提示去登记或晋升制品',
          '全部选好后，在服务行点「去发布」',
        ],
        hint: '选版本入口在服务行，不在环境标题旁',
        cta: { kind: 'focus_services', label: '去绑定制品' },
      }
    }
    // 基线可由去发布自动采集，不作为主路径阻塞步骤
    if (stage.admission === 'pending') {
      if (isSelfCreator.value) {
        return {
          title: `「${env}」需要其他人审批后才能发`,
          desc: `该环境不允许创建人自己批。你是本单创建人（${detail.value?.create_by}），请让同事完成审批。`,
          steps: [
            '请有审批权限的同事打开「发版准入待办」处理',
            '或让审批人登录后在本页点「准入通过」',
            '仅开发联调需要自批时：到环境设置里关闭「禁止自批」',
          ],
          hint: '这是为了职责分离，不是你缺权限码',
          cta: { kind: 'admission_list', label: '打开准入待办' },
        }
      }
      return {
        title: `完成「${env}」准入审批`,
        desc: '这个环境要求审批通过后，才能开始把新版本发上去。',
        steps: [
          '有权限可直接在本页点「准入通过」',
          '也可以打开「发版准入待办」统一处理',
        ],
        hint: '',
        cta: {
          kind: 'stage_op',
          op: 'admit',
          label: '准入通过',
          needsWrite: true,
          blockReason: stageOpBlockReason(stage, 'admit'),
        },
      }
    }
    if (stage.status === 'ready' || stage.status === 'pending') {
      const wave = productionWaveGuide(stage, env)
      if (wave) return wave
      const cdBlock = stageCdOpenBlock(stage)
      if (cdBlock) {
        return {
          title: `还不能把服务发到「${env}」`,
          desc: cdBlock,
          steps: [
            '到部署单元向导，为这个环境补上正式阶段要用的单元',
            '补好后回到本页，在服务行点「去发布」',
          ],
          hint: '没有单元时不会开发布会话。',
          cta: {
            kind: 'stage_op',
            op: 'open',
            label: '去发布',
            needsWrite: true,
            blockReason: cdBlock,
          },
        }
      }
      if (stagePublishSettled(stage)) {
        return {
          title: `「${env}」制品已在集群运行`,
          desc: '本单绑定版本与线上一致，不必为凑数再开会话。确认运行正常后直接验证；配置有变可在行「更多」里强制再发。',
          steps: [
            '本页点「验证」',
            pathLastStage(stage)
              ? '这是路径最后一站，验证后点「通过」，再关单'
              : '若还有下一环境：先「晋升制品」再「通过并推进」',
          ],
          hint: pathLastStage(stage)
            ? '发布计数认「已对齐」；验证轨仍按规则完成。'
            : '发布计数认「已对齐」；验证轨仍按规则完成。',
          cta: {
            kind: 'stage_op',
            op: 'verify',
            label: '验证',
            needsWrite: true,
            blockReason: stageOpBlockReason(stage, 'verify'),
          },
        }
      }
      const beforeFormal = fullLinkBeforeFormal(stage)
      const kind = envTypeOf(stage)
      if (kind === 'test' || kind === 'integration') {
        return {
          title: `开始把服务发到「${env}」`,
          desc: pathLastStage(stage)
            ? '测试环境走正式发布，不必预发和灰度。发完后跑本环境验证轨，再通过并关单。'
            : '测试环境走正式发布，不必预发和灰度。发完后跑验证轨，再把同源制品晋升到下一环境。',
          hint: '必选验证轨过了才能推进。',
          cta: {
            kind: 'stage_op',
            op: 'open',
            label: '去发布',
            needsWrite: true,
            blockReason: stageOpBlockReason(stage, 'open'),
          },
        }
      }
      if (kind === 'prod') {
        return {
          title: `开始「${env}」预发`,
          desc: '生产要先走预发和灰度，再正式切流。点「初始化发布槽」一次把会话要用的预发、灰度补齐；正式槽沿用现有。',
          hint: '缺槽的服务点「初始化发布槽」。齐了的可以先去发布。',
          cta: {
            kind: 'stage_op',
            op: 'open',
            label: '去发布',
            needsWrite: true,
            blockReason: stageOpBlockReason(stage, 'open'),
          },
        }
      }
      if (kind === 'dev' || kind === 'disaster' || !kind) {
        return {
          title: `开始把服务发到「${env}」`,
          desc: pathLastStage(stage)
            ? '开发联调通常各自直发，不必预发和灰度。发完确认即可通过并关单。'
            : '开发联调通常各自直发。发完确认后通过并推进到下一环境。',
          hint: '开发环境预填轨通常为空，不必为凑数跑生产级验证。',
          cta: {
            kind: 'stage_op',
            op: 'open',
            label: '去发布',
            needsWrite: true,
            blockReason: stageOpBlockReason(stage, 'open'),
          },
        }
      }
      return {
        title: `开始把服务发到「${env}」`,
        desc: beforeFormal
          ? '版本已就绪。在服务行点「去发布」。预发和灰度在同一条会话里走完；发布方式开会话时就按部署单元档案定下，多个服务一起走全链路留到正式。'
          : '版本已就绪。各自发布在服务行点「去发布」；多个服务一起走时，在「发布方式」点「走全链路」。',
        hint: '',
        cta: {
          kind: 'stage_op',
          op: 'open',
          label: '去发布',
          needsWrite: true,
          blockReason: stageOpBlockReason(stage, 'open'),
        },
      }
    }
    if (stage.status === 'rolling_back') {
      const p = stageProgress(stage)
      const leftover = p.total - p.rolled_back
      const failN = p.rollback_failed
      const rollN = p.rolling
      const pendingN = p.rollback_pending
      let desc = '看成员服务进度「发布状态」：谁在回滚、谁失败、谁待回滚一目了然。'
      if (failN > 0) {
        desc = `有 ${failN} 个服务基线回滚失败。在成员行操作「重试回滚」，办结后再点阶段回退。`
      } else if (rollN > 0) {
        desc = `正在回滚 ${rollN} 个服务。点成员行「看会话」观察本场回滚进度。`
      } else if (pendingN > 0) {
        desc = `还有 ${pendingN} 个服务待回滚。在成员行操作点「回滚」。`
      } else if (leftover <= 0) {
        desc = '成员已按基线回滚完。点成员表头「完成补救」，再继续阶段回退。'
      }
      return {
        title: failN > 0
          ? `「${env}」回滚有失败`
          : leftover > 0
            ? `「${env}」回滚中 · 还剩 ${leftover} 个`
            : `「${env}」回滚待办结`,
        desc,
        steps: [
          '成员表「发布状态」以补救态为准（回滚中 / 回滚失败 / 已回滚），不再叠正向「已成功」',
          failN > 0
            ? '失败行在行操作「重试回滚」，或打开会话看失败原因'
            : '进行中点「看会话」观察；待回滚在行操作点「回滚」',
          '全部完成后点成员表头「完成补救」，再继续阶段回退',
        ],
        hint: '打回阶段不会把线上改回发版前；按基线回滚才会。阶段回退前须先办结本环境补救单。',
        cta: { kind: 'focus_remediation', label: failN > 0 ? '去处理失败回滚' : '去成员进度收尾' },
      }
    }
    if (stage.status === 'releasing') {
      const wave = productionWaveGuide(stage, env)
      if (wave) return wave
      const p = stageProgress(stage)
      const leftover = p.total - p.completed
      if (leftover > 0) {
        return {
          title: `还有 ${leftover} 个服务没发完`,
          desc: '开了会话不等于发完。看下方「发布状态」：等待操作 / 进行中都要进会话做完。',
          steps: [
            '未办结的服务点「看会话」继续放量',
            '全部变成「已办结」后再点「验证」',
          ],
          hint: '制品、基线、门禁变绿只说明准备齐了，不是已经发布成功。',
          cta: { kind: 'focus_services', label: '去未办结的会话' },
        }
      }
      return {
        title: `确认「${env}」发布结果`,
        desc:
          envTypeOf(stage) === 'test' || envTypeOf(stage) === 'integration'
            ? '本环境成员都已办结。测试环境接着跑验证轨，再决定是否晋升。'
            : '本环境成员都已办结。确认运行正常后，在本页标记验证。',
        hint: pathLastStage(stage)
          ? '没有下一环境，不要找晋升。'
          : '通过并推进不拷镜像；下一环境缺同源制品时会拦住。',
        cta: {
          kind: 'stage_op',
          op: 'verify',
          label: '验证',
          needsWrite: true,
          blockReason: stageOpBlockReason(stage, 'verify'),
        },
      }
    }
    if (stage.status === 'verified') {
      const pendingRequired = pendingRequiredTracks(stage)
      if (pendingRequired.length) {
        const names = pendingRequired
          .map((t) => t.label || applicationReleaseTrackKeyLabel(t.track_key))
          .join('、')
        const kind = envTypeOf(stage)
        const trackTitle = stageTracksTitle(stage)
        return {
          title: `先完成「${trackTitle}」`,
          desc:
            kind === 'test' || kind === 'integration'
              ? `测试环境靠验证轨拦住有问题的版本。还差：${names}。`
              : `正式结束线到了，还要把必选检查跑完才能推进。还差：${names}。`,
          hint: '必选轨通过或有权跳过之后，才能点通过。',
          cta: { kind: 'focus_tracks', label: '去验证轨' },
        }
      }
      const unopened = membersNotDone(stage).length
      if (unopened) {
        return {
          title: `还有 ${unopened} 个服务没发`,
          desc: '这张发版单上的成员都要在本环境发完，才能通过并推进。',
          steps: [
            '在下方「未开」的服务行点「去发布」',
            '会话办结后再回来点「通过并推进」',
          ],
          hint: '',
          cta: { kind: 'focus_services', label: '去发布未开的服务' },
        }
      }
      const next = nextStageAfter(stage)
      const missingLineage = next ? nextStageLineageMissingCount(stage, next) : 0
      if (missingLineage > 0) {
        const nextName = envLabel(next.environment_id || next.stage_key)
        return {
          title: `先把本单制品晋升到「${nextName}」`,
          desc: `下一环境还有 ${missingLineage} 个服务未登记本单同源制品。通过并推进只切焦点，不会拷镜像或改绑定。`,
          steps: [
            '点「晋升制品」：共享仓库选「逻辑登记」，隔离仓库选「推送流水线」',
            '确认下一环境成员表出现「已到本环境」',
            '再点「通过并推进」',
          ],
          hint: '「已到本环境」≠「已部署接流」；推进后还要在下一环境去发布。',
          cta: {
            kind: 'stage_op',
            op: 'promote',
            label: '晋升制品',
            needsWrite: true,
            blockReason: stageOpBlockReason(stage, 'promote'),
          },
          secondaryCta: {
            kind: 'stage_op',
            op: 'pass',
            label: passActionLabel(stage),
            needsWrite: true,
            blockReason: passBlockReason(stage),
          },
        }
      }
      const soak = passBlockReason(stage)
      if (pathLastStage(stage)) {
        return {
          title: `通过「${env}」，然后关单`,
          desc: soak || '这是路径最后一站，没有下一环境。点「通过」完成本环境，再点右上角「关单」。',
          steps: soak
            ? [soak, '条件满足后点「通过」', '再点「关单」']
            : ['点「通过」', '点「关单」选择结果（成功 / 失败 / 终止 / 已回滚）'],
          hint: '不要找「晋升到下一环境」。',
          cta: {
            kind: 'stage_op',
            op: 'pass',
            label: '通过',
            needsWrite: true,
            blockReason: soak || '',
          },
          secondaryCta: { kind: 'close', label: '关单', needsWrite: true },
        }
      }
      return {
        title: `通过「${env}」，继续往后发`,
        desc: soak || '本环境已验证通过。点「通过并推进」后，会自动进入下一个环境。',
        steps: soak
          ? [soak, '条件满足后点「通过并推进」']
          : ['点「通过并推进」，推进到下一环境'],
        hint: '',
        cta: {
          kind: 'stage_op',
          op: 'pass',
          label: '通过并推进',
          needsWrite: true,
          blockReason: soak || '',
        },
      }
    }
    if (stage.status === 'passed') {
      const hasNext = (d.stages || []).some(
        (s) =>
          (s.order || 0) > (stage.order || 0) &&
          s.status !== 'skipped' &&
          s.status !== 'passed',
      )
      if (hasNext) {
        return {
          title: '本环境已发完',
          desc: '请到带「焦点」的环境继续绑定制品并发布。',
          steps: [],
          hint: '',
          cta: null,
        }
      }
      return {
        title: '路径已走完，关单结束',
        desc: '本单环境路径已经全部通过。点「关单」选择结果后，发版单结束。',
        steps: ['点「关单」选择结果（成功 / 失败 / 终止 / 已回滚）'],
        hint: '',
        cta: { kind: 'close', label: '关单', needsWrite: true },
      }
    }
    return {
      title: `当前正在发「${env}」`,
      desc: `本环境状态：${applicationReleaseStageStatusLabel(stage.status)}。按页面按钮提示继续即可。`,
      steps: [],
      hint: '',
      cta: null,
    }
  }
  if (d.status === 'completed' || d.status === 'aborted' || d.status === 'failed') {
    if (remIsActive.value) {
      return {
        alertType: 'warning',
        title: '正在按基线回上一版',
        desc: '关单前已经开始的回上一版还没做完。到成员服务进度按服务点「回滚」，全部完成后点表头「完成补救」。不能从已结束的单再新开一次。',
        steps: ['每个已发服务在行操作点「回滚」', '全部完成后点成员表头「完成补救」'],
        hint: '不会重开整张发版单。',
        cta: { kind: 'focus_remediation', label: '去成员进度收尾' },
      }
    }
    return closedTicketGuide(d)
  }
  return null
})

const primaryApplicationId = computed(() => {
  const id = String(detail.value?.application_id || '').trim()
  return id || ''
})

const stageCardScopeText = computed(() => {
  const st = detail.value?.status
  const outcome = detail.value?.outcome
  if (st === 'completed' && outcome === 'rolled_back') {
    return '本单已按基线回滚。打开部署单元确认「这次发布」是已回滚、访问地址仍通。'
  }
  if (st === 'completed' && (outcome === 'success' || !outcome)) {
    return '本单已关。打开部署单元看「这次发布」和访问地址。'
  }
  if (st === 'completed' || st === 'aborted' || st === 'failed') {
    return '本单已结束，可回看本环境记录。'
  }
  const stage = selectedStage.value
  if (!stage) {
    return '在下方服务行完成当前环境的发布动作。'
  }
  const next = nextStageAfter(stage)
  const journey = resolveReleaseEnvJourney({
    ticketStatus: st || 'in_progress',
    envKind: envTypeOf(stage),
    hasEarlyPhases: stageHasEarlyPhases(stage),
    isLast: pathLastStage(stage),
    stageStatus: stage.status,
    hasBindings: !!(stage.bindings || []).length,
    pendingTracks: pendingRequiredTracks(stage).length,
    needsPromote: !!(next && nextStageLineageMissingCount(stage, next) > 0),
  })
  return `本环境路径：${journey.steps.join(' → ')}。`
})

const pickHandoverDeployUnitId = () => {
  const d = detail.value
  if (!d) return ''
  const stages = d.stages || []
  const stage =
    stages.find((s) => s.stage_key === d.current_stage_key) ||
    [...stages].reverse().find((s) => (s.bindings || []).length) ||
    stages[0]
  if (!stage) return ''
  const envId = stage.environment_id
  const members = d.members || []
  const prefer = [d.entry_service_id, ...members.map((m) => m.service_id)].filter(Boolean)
  const snaps = stage.baseline?.members || []
  for (const sid of prefer) {
    const snap = snaps.find((m) => m.service_id === sid && m.deploy_unit_id)
    if (snap?.deploy_unit_id) return snap.deploy_unit_id
  }
  const anySnap = snaps.find((m) => m.deploy_unit_id)
  if (anySnap?.deploy_unit_id) return anySnap.deploy_unit_id
  for (const sid of prefer) {
    const row = readinessFor(sid, envId)
    const units = row?.units || []
    const preferred =
      units.find((u) => u.slot === 'slot_a' || u.slot === 'serving') || units[0]
    if (preferred?.id) return preferred.id
  }
  return ''
}

const closedTicketGuide = (d) => {
  const unitId = pickHandoverDeployUnitId()
  const createCta = { kind: 'create_release', label: '新建发版单' }
  const listCta = { kind: 'list_create', label: '返回发版单列表' }
  const unitCta = {
    kind: 'handover_unit',
    unitId,
    blockReason: unitId
      ? ''
      : cdLoading.value
        ? '正在核对部署单元，稍后重试'
        : '本单没有记下部署单元，请从成员服务进入会话后再打开单元',
  }
  const remCta = closedRemediationCta()

  if (wantsRemediationFocus.value && remCta) {
    return {
      alertType: 'warning',
      title: '回到发这一版之前',
      desc: remIsActive.value
        ? '关单前已经开始的回上一版还没做完。收尾不会重开整张单，也不能再新开一次。'
        : '这次回上一版已经结束，记录只可查看。要再改线上，请新建发版单。',
      steps: remIsActive.value
        ? ['到成员服务进度按服务点「回滚」', '全部完成后点表头「完成补救」']
        : ['在成员服务进度查看回滚结果'],
      hint: remIsActive.value
        ? '做完每个服务后再点成员表头「完成补救」。'
        : '记录只可查看。要改线上，请新建发版单。',
      cta: remCta,
      secondaryCta: { ...unitCta, label: '去看这次发布' },
    }
  }

  if (d.status === 'failed') {
    return {
      alertType: 'error',
      title: '本单已失败',
      desc: '可以回看各环境记录。若要再发一版，请新建发版单。',
      steps: [],
      hint: '',
      cta: createCta,
      secondaryCta: listCta,
    }
  }
  if (d.status === 'aborted') {
    return {
      alertType: 'warning',
      title: '本单已终止',
      desc: '未按成功关单。若要再发一版，请新建发版单。',
      steps: [],
      hint: '',
      cta: createCta,
      secondaryCta: listCta,
    }
  }
  if (d.outcome === 'rolled_back') {
    return {
      alertType: 'warning',
      title: '已按基线回滚',
      desc: '制品和入口应回到发版前。请打开部署单元确认「这次发布」是已回滚、访问地址仍通。要再发一版，点「新建发版单」。',
      steps: ['打开部署单元看「这次发布」是否为已回滚', '点开访问地址确认入口回到发版前'],
      hint: '打回阶段不会改线上；这里是按基线回滚后的确认。',
      cta: { ...unitCta, label: '去确认入口' },
      secondaryCta: createCta,
    }
  }
  if (d.outcome === 'success' || !d.outcome) {
    return {
      alertType: 'success',
      title: '去确认这次发布还活着',
      desc: '发版单已关，不能再从本单改线上。打开部署单元看「这次发布」和访问地址；点开 URL 才算用户侧发完。要回到上一版或再发一版，点「新建发版单」。',
      steps: ['打开部署单元看「这次发布」是否成功', '点开访问地址（没有则去加网关）'],
      hint: '',
      cta: { ...unitCta, label: '去看这次发布' },
      secondaryCta: createCta,
    }
  }
  return {
    alertType: 'info',
    title: '本单已结束',
    desc: '可以回看各环境的发布记录。若要再发一版，请新建发版单。',
    steps: [],
    hint: '',
    cta: createCta,
    secondaryCta: listCta,
  }
}

const doInitPreRelease = async (stage, serviceId) => {
  const d = detail.value
  if (!d || !stage?.stage_key) return
  acting.value = true
  if (serviceId) actingRowKey.value = `init_pre:${serviceId}`
  try {
    const resp = await API.mdeploy.ApplicationReleaseInitPreRelease(
      d.id,
      stage.stage_key,
      serviceId ? { service_id: serviceId } : {},
      { timeout: 30000 },
    )
    const body = Array.isArray(resp?.items) ? resp : (resp?.data || resp || {})
    const items = body?.items || []
    const created = Number(body?.created || 0)
    const failed = Number(body?.failed || 0)
    const existed = Number(body?.existed || 0)
    const firstErr = items.find((x) => x.error)
    const errHint = firstErr?.error
      ? `${serviceLabel(firstErr.service_id)}：${firstErr.error}`
      : ''
    if (failed && !created) {
      Message.error(errHint || '初始化发布槽失败')
      return
    }
    if (failed) {
      Message.warning(
        `已建 ${created} 个槽，还有 ${failed} 项没建成。${errHint || '建成的可以去发布。'}`,
      )
    } else if (created) {
      Message.success(`已初始化 ${created} 个槽。服务行可以「去发布」了。`)
    } else {
      Message.success(existed ? '会话要用的槽已经齐了' : '没有需要新建的槽')
    }
    await loadDetail()
  } catch (e) {
    Message.error(getApiExceptionPayload(e)?.message || e?.message || '初始化发布槽失败')
  } finally {
    acting.value = false
    actingRowKey.value = ''
  }
}

const runCta = (cta) => {
  if (!cta) return undefined
  switch (cta.kind) {
    case 'start':
      return doStart()
    case 'refresh':
      return loadDetail()
    case 'focus_services': {
      const el = document.querySelector('.stage-services')
      el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      return undefined
    }
    case 'focus_tracks': {
      const el = document.querySelector('.stage-tracks')
      el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      return undefined
    }
    case 'init_pre_release': {
      const d = detail.value
      const stage = (d?.stages || []).find((s) => s.stage_key === d.current_stage_key)
      return doInitPreRelease(stage, cta.serviceId || '')
    }
    case 'create_pre_release': {
      const query = cta.query || {}
      return router.push({
        name: 'DeployUnitCreateK8s',
        query,
      })
    }
    case 'focus_remediation': {
      const el = document.querySelector('.stage-services')
      if (el) {
        el.scrollIntoView({ behavior: 'smooth', block: 'start' })
        return undefined
      }
      Message.info(
        ticketIsClosed.value
          ? '发版单已结束，不能再从本单回上一版。要回到上一版，请新建发版单'
          : '请点本环境「回上一版」发起，再在成员服务进度行操作回滚',
      )
      return undefined
    }
    case 'admission_list':
      return router.push({ name: 'ApplicationReleaseApprovalList' })
    case 'list_create':
      return router.push({ name: 'ApplicationReleaseList' })
    case 'create_release': {
      const appId = primaryApplicationId.value
      return router.push({
        name: 'ApplicationReleaseCreate',
        query: appId ? { application_id: appId } : {},
      })
    }
    case 'handover_unit': {
      const id = cta.unitId || pickHandoverDeployUnitId()
      if (!id) {
        Message.warning(cta.blockReason || '本单没有记下部署单元')
        return undefined
      }
      return router.push({ name: 'DeployUnitDetail', params: { id } })
    }
    case 'close':
      return openCloseModal()
    case 'stage_op': {
      const d = detail.value
      let stage = (d?.stages || []).find((s) => s.stage_key === d?.current_stage_key)
      if (cta.op === 'remediation') {
        stage = pickRemediationStage() || stage
      }
      if (!stage) return undefined
      return runStageOp(stage, cta.op)
    }
    default:
      return undefined
  }
}

const runNextStepCta = () => runCta(nextStepGuide.value?.cta)
const runNextStepSecondary = () => runCta(nextStepGuide.value?.secondaryCta)


const unopenedBindings = (stage) =>
  (stage?.bindings || []).filter((b) => {
    if (String(b?.session_id || '').trim()) return false
    const want = String(b?.artifact_id || '').trim()
    const live = String(b?.live_artifact_id || '').trim()
    if (want && live && want === live) return false
    return true
  })

// 有发布阶段时，办结记在阶段成员上，不在环境级 bindings.session_id。
// 与后端 assertMembersReadyForPass 对齐：live 已是本单制品 / 会话已办结 / 阶段成员 done|有会话 → 不算「未去发布」。
const membersNotDone = (stage) => {
  return unopenedBindings(stage)
}

const pendingRequiredTracks = (stage) => {
  const tracks = (stage?.tracks || []).filter((track) => trackPurpose(track) === 'formal')
  return tracks.filter(
    (t) => t.required && t.status !== 'passed' && t.status !== 'skipped',
  )
}

const undeployedBindingCount = (stage) =>
  (stage?.bindings || []).filter((b) => {
    const want = String(b?.artifact_id || '').trim()
    const live = String(b?.live_artifact_id || '').trim()
    return want && live && want !== live
  }).length

const passBlockReason = (stage) => {
  if (!stage) return '无效阶段'
  const undeployed = undeployedBindingCount(stage)
  if (undeployed) return `还有 ${undeployed} 个服务的制品未到集群，请先去发布`
  const unopened = membersNotDone(stage).length
  if (unopened) {
    return `还有 ${unopened} 个服务未去发布，请先在服务行点「去发布」并办结会话`
  }
  const pendingRequired = pendingRequiredTracks(stage)
  if (pendingRequired.length) {
    const names = pendingRequired
      .map((t) => t.label || applicationReleaseTrackKeyLabel(t.track_key))
      .join('、')
    return `必选验证轨未完成：${names}`
  }
  const soak = Number(stage.min_soak_minutes || 0)
  if (soak > 0) {
    if (stage.status !== 'verified') return `需先「验证」并观察满 ${soak} 分钟`
    if (!stage.verified_at) return '缺少验证时间'
    const elapsed = Date.now() - new Date(stage.verified_at).getTime()
    const need = soak * 60 * 1000
    if (elapsed < need) {
      const remainSec = Math.ceil((need - elapsed) / 1000)
      return `观察窗剩余约 ${remainSec}s`
    }
  }
  const next = nextStageAfter(stage)
  if (next) {
    const missing = nextStageLineageMissingCount(stage, next)
    if (missing > 0) {
      return `下一环境「${envLabel(next.environment_id || next.stage_key)}」还有 ${missing} 个服务未登记本单同源制品，请先「晋升制品」`
    }
  }
  return ''
}

const nextStageAfter = (stage) => {
  if (!stage) return null
  const list = stages.value || []
  const idx = list.findIndex((s) => s.stage_key === stage.stage_key)
  if (idx < 0 || idx + 1 >= list.length) return null
  return list[idx + 1]
}

const nextStageLineageMissingCount = (current, next) => {
  if (!current || !next) return 0
  const nextBySvc = new Map(
    (next.bindings || []).map((b) => [String(b.service_id || '').trim(), b]),
  )
  let n = 0
  for (const b of current.bindings || []) {
    const sid = String(b?.service_id || '').trim()
    const aid = String(b?.artifact_id || '').trim()
    if (!sid || !aid) continue
    const nb = nextBySvc.get(sid)
    if (!nb?.artifact_id) {
      n++
      continue
    }
    if (nb.lineage_ok === false) n++
  }
  return n
}

const nextStepGuide = computed(() => {
  const raw = nextStepGuideRaw.value
  if (!raw) return null
  const d = detail.value
  const stage =
    d?.status === 'in_progress'
      ? (d.stages || []).find((s) => s.stage_key === d.current_stage_key) || null
      : null
  const next = stage ? nextStageAfter(stage) : null
  const rows = stage ? stageServiceRows(stage) : []
  return decorateApplicationReleaseNextStep(raw, {
    ticketStatus: d?.status || '',
    envKind: stage ? envTypeOf(stage) : '',
    hasEarlyPhases: stage ? stageHasEarlyPhases(stage) : false,
    isLast: stage ? pathLastStage(stage) : true,
    stageStatus: stage?.status || '',
    hasBindings: !!(stage?.bindings || []).length,
    admissionPending: stage?.admission === 'pending',
    missingPreCount: stage ? missingReleaseSlotMembers(stage).length : 0,
    wavePhase: stage ? currentReleasePhase(stage) : '',
    hasOpenSessions: rows.some(
      (row) =>
        row.session_id &&
        row.session_status &&
        row.session_status !== 'completed' &&
        !isSessionPostRollbackFace(row.session_status),
    ),
    pendingTracks: stage ? pendingRequiredTracks(stage).length : 0,
    needsPromote: !!(next && nextStageLineageMissingCount(stage, next) > 0),
  })
})

const selectedStagePathHint = computed(() => {
  const stage = selectedStage.value
  if (!stage) {
    return '按环境顺序发布：上方点选环境（「焦点」= 当前正在发）。'
  }
  const next = nextStageAfter(stage)
  const journey = resolveReleaseEnvJourney({
    ticketStatus: detail.value?.status || 'in_progress',
    envKind: envTypeOf(stage),
    hasEarlyPhases: stageHasEarlyPhases(stage),
    isLast: pathLastStage(stage),
    stageStatus: stage.status,
    hasBindings: !!(stage.bindings || []).length,
    admissionPending: stage.admission === 'pending',
    missingPreCount: missingReleaseSlotMembers(stage).length,
    wavePhase: currentReleasePhase(stage),
    pendingTracks: pendingRequiredTracks(stage).length,
    needsPromote: !!(next && nextStageLineageMissingCount(stage, next) > 0),
  })
  return `按环境顺序发布：上方点选环境（「焦点」= 当前正在发）。本环境路径：${journey.steps.join(' → ')}。`
})

let lastNameMapsKey = ''
let lastNameMapsAt = 0
const loadNameMaps = async (rel) => {
  const appIds = new Set()
  if (rel?.application_id) appIds.add(rel.application_id)
  for (const m of rel?.members || []) {
    if (m?.application_id) appIds.add(m.application_id)
  }
  const nameMapsKey = [...appIds].sort().join(',') || '-'
  if (nameMapsKey === lastNameMapsKey && Date.now() - lastNameMapsAt < 60000) return

  try {
    const envResp = await API.mdeploy.ApplicationReleaseVisibleEnvironments()
    const emap = new Map()
    const tmap = new Map()
    for (const e of envResp?.items || []) {
      emap.set(e.id, e.display_name || e.name || e.id)
      tmap.set(e.id, e.env_type || e.type || '')
    }
    if (emap.size) {
      envNameMap.value = emap
      envTypeMap.value = tmap
    }
  } catch {
    try {
      const envResp = await API.cmdb.EnvironmentList({ page_number: 1, page_size: 500 })
      const emap = new Map()
      const tmap = new Map()
      for (const e of envResp?.items || []) {
        emap.set(e.id, e.display_name || e.name || e.id)
        tmap.set(e.id, e.env_type || e.type || '')
      }
      envNameMap.value = emap
      envTypeMap.value = tmap
    } catch {
      /* ignore */
    }
  }

  if (!appIds.size) {
    appLabel.value = '-'
    serviceNameMap.value = new Map()
    appNameMap.value = new Map()
    lastNameMapsKey = nameMapsKey
    lastNameMapsAt = Date.now()
    return
  }

  const amap = new Map()
  const smap = new Map()
  await Promise.all(
    [...appIds].map(async (appId) => {
      try {
        const app = await API.flow.ApplicationDetail(appId)
        amap.set(appId, app?.display_name || app?.name || shortId(appId))
        const svcResp = await API.flow.AppServiceList(appId, {
          page_number: 1,
          page_size: 200,
        })
        for (const s of svcResp?.items || []) {
          smap.set(s.id, s.display_name || s.name || s.id)
        }
      } catch {
        amap.set(appId, shortId(appId))
      }
    }),
  )
  appNameMap.value = amap
  serviceNameMap.value = smap
  const names = [...appIds].map((id) => amap.get(id) || shortId(id))
  appLabel.value = names.join('、') || '-'
  lastNameMapsKey = nameMapsKey
  lastNameMapsAt = Date.now()
}

const loadRemediation = async (rel) => {
  remediation.value = null
  const list = Array.isArray(rel?.remediations) ? rel.remediations : []
  // 优先最新进行中的补救单；execution_ref 可能钉着旧单，导致「部署已回滚成功、发版卡仍失败」
  const activeSorted = [...list]
    .filter((r) => r?.status === 'in_progress' || r?.status === 'pending')
    .sort((a, b) => String(b?.create_at || '').localeCompare(String(a?.create_at || '')))
  if (activeSorted[0]) {
    remediation.value = activeSorted[0]
    return
  }
  const rid = (rel?.stages || [])
    .map((s) => s.execution_ref?.remediation_id)
    .find(Boolean)
  if (rid) {
    const hit = list.find((r) => r?.id === rid)
    if (hit) {
      remediation.value = hit
      return
    }
    try {
      remediation.value = await API.mdeploy.ApplicationReleaseRemediationDetail(rid)
      return
    } catch {
      /* fall through */
    }
  }
  remediation.value = list[0] || null
}

const applyRelease = (data) => {
  detail.value = data
  // 验证轨按需加载：**每次换响应都重置** ✓ —— 服务端只带 `tracks_stage_key` 那一个阶段的
  // 验证轨，其余阶段的 tracks 是空的 ⇒ 本地标记必须跟着回到「只有它已加载」，
  // 否则切回旧阶段会渲染上一次合并进来的旧数据 ✗。
  const tracksStage = String(data?.tracks_stage_key || '').trim()
  loadedTrackStages.value = tracksStage ? [tracksStage] : []
  trackFoldedStages.value = tracksStage ? { [tracksStage]: !!data?.tracks_folded } : {}
  trackStageLoading.value = ''
  if (Array.isArray(data?.executions)) {
    executions.value = data.executions
  }
  if (Array.isArray(data?.member_executions)) {
    memberExecutions.value = data.member_executions
  } else {
    memberExecutions.value = []
  }
  if (Array.isArray(data?.admissions)) {
    admissions.value = data.admissions
  }
}

const loadCdReadiness = async (rel) => {
  const appId = rel?.application_id || detail.value?.application_id
  if (!appId) {
    cdRows.value = []
    cdLoading.value = false
    return
  }
  cdLoading.value = true
  try {
    // 按需范围：只问本单「成员服务 × 阶段环境」✓（全量既慢又大 ✗）。
    const scope = applicationReleaseCdScope(rel)
    const resp = await API.mdeploy.ApplicationReleaseCDReadiness({
      application_id: appId,
      ...scope,
    })
    cdRows.value = resp?.items || []
    cdLoadedApp.value = appId
    cdLoadedAt.value = Date.now()
  } catch {
    cdRows.value = []
  } finally {
    cdLoading.value = false
  }
}

const loadDetail = async (options = {}) => {
  const id = route.params.id
  if (!id) return
  const quiet = options.quiet === true
  if (!quiet) loading.value = true
  try {
    // 焦点阶段决定**只有哪个阶段**带验证轨（非焦点阶段切过去时才按需取 ✓）：
    // 实测非焦点阶段的运行历史单阶段就 174.8KB，而模板只渲染焦点阶段 ✗。
    const data = await API.mdeploy.ApplicationReleaseDetail(id, {
      stage_key: focusStageKey() || undefined,
    })
    applyRelease(data)
    // 名称映射（环境/应用/服务名）是**装饰性二级数据** ✓：不再挡首屏 ✗ ——
    // 先用 id 短码渲染，名称到了再补齐 ✓（此前为几个标签多等 2~3 个**串行**请求 ✗）。
    void loadNameMaps(data)
    await loadRemediation(data)
    applyRemediationFocus()
    syncOpenTrackReport()
    // 就绪聚合**不挡首屏** ✓：详情到了就渲染 ✓，就绪随后补齐 ✓（填的是动作阻断原因 ✓）。
    const appId = data?.application_id || ''
    if (!quiet || cdPollDue(appId)) void loadCdReadiness(data)
  } catch (e) {
    if (!quiet) {
      detail.value = null
      executions.value = []
      memberExecutions.value = []
      admissions.value = []
    }
    Message.error(e?.message || '加载失败')
  } finally {
    if (!quiet) loading.value = false
  }
}

const withAct = async (fn) => {
  acting.value = true
  try {
    await fn()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  } finally {
    acting.value = false
  }
}

const withRowAct = async (key, fn) => {
  actingRowKey.value = key
  try {
    await fn()
  } catch (e) {
    // client 拦截器已 Toast 时仍可能带 message；短提示即可
    const msg = e?.response?.data?.message || e?.message
    if (msg && !e?.config?.skipErrorMessage) {
      // 拦截器已提示过，避免双份；仅当无拦截提示时补一条
    } else if (msg) {
      Message.error(msg)
    } else {
      Message.error('操作失败')
    }
  } finally {
    if (actingRowKey.value === key) actingRowKey.value = ''
  }
}

const doRollbackMember = (member) => {
  const sid = String(member?.service_id || '').trim()
  if (!sid || !remediation.value?.id) {
    Message.warning('缺少补救单或服务，请刷新后重试')
    return
  }
  return withRowAct(`rem_rollback:${sid}`, async () => {
    remediation.value = await API.mdeploy.ApplicationReleaseRollbackMember(
      remediation.value.id,
      sid,
    )
    Message.success(
      member?.version_diff === false ? '已恢复基线切流' : '已触发成员回滚',
    )
    await loadDetail()
  })
}

const doStart = () =>
  withAct(async () => {
    if (startBlockReason.value) {
      Message.warning(startBlockReason.value)
      return
    }
    detail.value = await API.mdeploy.ApplicationReleaseStart(detail.value.id)
    Message.success('已启动，请在焦点环境绑定制品')
    await loadDetail()
  })

const goEditDraft = () => {
  if (!detail.value?.id) return
  router.push({ name: 'ApplicationReleaseEdit', params: { id: detail.value.id } })
}

const closeBindModal = () => {
  bindModal.visible = false
}

const openBindArtifactModal = async (stage, serviceId) => {
  const sid = String(serviceId || '').trim()
  if (!sid || !stage) {
    Message.warning('缺少服务或阶段信息')
    return
  }
  const member = (detail.value?.members || []).find((m) => m.service_id === sid)
  const binding = (stage.bindings || []).find((b) => b.service_id === sid)
  const currentId = String(binding?.artifact_id || '').trim()
  bindModal.stage_key = stage.stage_key
  bindModal.environment_id = stage.environment_id
  bindModal.service_id = sid
  bindModal.service_label = memberDisplayName(member || { service_id: sid })
  bindModal.application_id =
    member?.application_id || detail.value?.application_id || ''
  bindModal.current_artifact_id = currentId
  bindModal.isReplace = !!currentId
  bindModal.artifact_id = ''
  bindModal.options = []
  bindModal.loadError = ''
  bindModal.visible = true
  bindModal.loading = true
  try {
    const resp = await API.flow.ArtifactList(
      {
        application_id: bindModal.application_id || undefined,
        service_id: sid,
        environment_id: stage.environment_id,
        status: 'available',
        page_number: 1,
        page_size: 50,
      },
      { skipErrorMessage: true },
    )
    const items = resp?.items || []
    bindModal.options = items
    if (!items.length) {
      bindModal.loadError = `${bindModal.service_label} 在当前环境无可用制品，请先登记或晋升后再绑定`
      return
    }
    // 默认最新（列表按 create_at DESC）；换绑时若当前仍在列表中则预选当前
    if (currentId && items.some((a) => a.id === currentId)) {
      bindModal.artifact_id = currentId
    } else {
      bindModal.artifact_id = items[0].id
    }
  } catch (e) {
    bindModal.loadError = e?.response?.data?.message || e?.message || '加载可用制品失败'
  } finally {
    bindModal.loading = false
  }
}

const goBindArtifactDetail = () => {
  const id = bindModal.artifact_id
  if (!id) return
  bindModal.visible = false
  router.push({
    name: 'AppArtifactDetail',
    params: { id },
    query: { tab: 'evidence' },
  })
}

const goRegisterFromBindModal = () => {
  const envId = bindModal.environment_id
  const serviceId = bindModal.service_id
  bindModal.visible = false
  if (!envId) {
    Message.warning('缺少环境信息，无法跳转登记页')
    return
  }
  router.push({
    name: 'ArtifactCreate',
    params: { envId },
    query: serviceId ? { service_id: serviceId } : undefined,
  })
}

const submitBindModal = () =>
  withAct(async () => {
    if (bindSubmitBlockReason.value) {
      Message.warning(bindSubmitBlockReason.value)
      return
    }
    const sid = bindModal.service_id
    const artifactId = bindModal.artifact_id
    try {
      await API.mdeploy.ApplicationReleaseBindArtifacts(
        detail.value.id,
        bindModal.stage_key,
        {
          service_id: sid,
          bindings: [{ service_id: sid, artifact_id: artifactId }],
        },
        { skipErrorMessage: true },
      )
      bindModal.visible = false
      await loadDetail()
      Message.success(
        bindModal.isReplace
          ? `已更新 ${bindModal.service_label} 绑定制品`
          : `已绑定 ${bindModal.service_label} 制品`,
      )
    } catch (e) {
      const payload = getApiExceptionPayload(e)
      if (payload?.reason === APPRELEASE_REASON_NO_AVAILABLE_ARTIFACT) {
        bindModal.visible = false
        guideRegisterArtifact(payload, {
          stage_key: bindModal.stage_key,
          environment_id: bindModal.environment_id,
        })
        return
      }
      Message.error(payload?.message || e?.message || '绑定失败')
    }
  })

/** 无可用制品：引导去当前环境登记制品（预填 service_id）。 */
const guideRegisterArtifact = (payload, stage) => {
  const data = payload?.data && typeof payload.data === 'object' ? payload.data : {}
  const serviceId = String(data.service_id || '').trim()
  const envId = String(data.environment_id || stage?.environment_id || '').trim()
  const name = serviceId ? serviceLabel(serviceId) : data.service_name || '成员服务'
  const msg = `${name} 在当前环境无可用制品，请先登记或晋升制品后再绑定`
  Modal.warning({
    title: '暂无可用制品',
    content: `${msg}。登记完成后回到本页，在该服务行再点「绑定制品」。`,
    okText: '去登记制品',
    cancelText: '稍后再说',
    hideCancel: false,
    onOk: () => {
      if (!envId) {
        Message.warning('缺少环境信息，无法跳转登记页')
        return
      }
      router.push({
        name: 'ArtifactCreate',
        params: { envId },
        query: serviceId ? { service_id: serviceId } : undefined,
      })
    },
  })
}

const doCaptureBaseline = (stage, serviceId) =>
  withAct(async () => {
    const sid = String(serviceId || '').trim()
    const row = sid
      ? stageServiceRows(stage).find((r) => r.service_id === sid)
      : null
    await API.mdeploy.ApplicationReleaseCaptureBaseline(
      detail.value.id,
      stage.stage_key,
      {
        service_id: sid || undefined,
        force_refresh: !!(sid ? row?.baseline_ok : stage.baseline?.captured_at),
      },
    )
    await loadDetail()
    Message.success(
      sid
        ? row?.baseline_ok
          ? `已刷新 ${serviceLabel(sid)} 基线`
          : `已采集 ${serviceLabel(sid)} 基线`
        : '基线已采集',
    )
  })

const loadDefaultPromoteTemplateId = async () => {
  const code = String(detail.value?.namespace || token.value?.namespace_name || '').trim()
  if (!code) {
    defaultPromoteTemplateId.value = ''
    allowAutoBatchRemediation.value = false
    return
  }
  try {
    const policy = await API.mdeploy.SpaceReleasePolicyDescribe({ namespace: code })
    defaultPromoteTemplateId.value = String(policy?.default_promote_template_id || '').trim()
    allowAutoBatchRemediation.value = !!policy?.allow_auto_batch_remediation
  } catch {
    defaultPromoteTemplateId.value = ''
    allowAutoBatchRemediation.value = false
  }
}

const loadMemberCriticalities = async () => {
  const members = detail.value?.members || []
  const map = new Map()
  const byApp = new Map()
  for (const m of members) {
    const appId = m.application_id
    const sid = m.service_id
    if (!appId || !sid) continue
    if (!byApp.has(appId)) byApp.set(appId, [])
    byApp.get(appId).push(sid)
  }
  await Promise.all(
    [...byApp.entries()].map(async ([appId, sids]) => {
      try {
        const resp = await API.flow.AppServiceList(appId, {
          page_size: 500,
          page_number: 1,
        })
        const wanted = new Set(sids)
        for (const svc of resp?.items || []) {
          if (!wanted.has(svc.id)) continue
          map.set(svc.id, String(svc.criticality || 'medium').toLowerCase())
        }
      } catch {
        for (const sid of sids) {
          if (!map.has(sid)) map.set(sid, 'medium')
        }
      }
    }),
  )
  memberCriticalityMap.value = map
}

const autoBatchBlockReason = computed(() => {
  if (!allowAutoBatchRemediation.value) {
    return '这个空间关掉了自动回上一版。到空间详情「交付配置 → 发版策略」打开'
  }
  return ''
})

const autoBatchRiskNote = computed(() => {
  const names = []
  for (const m of detail.value?.members || []) {
    const c = memberCriticalityMap.value.get(m.service_id) || 'medium'
    if (c === 'high' || c === 'critical') names.push(serviceLabel(m.service_id))
  }
  if (!names.length) return ''
  return `含高或核心服务：${names.join('、')}。确认后也会一起回到基线。`
})

const remediationSubmitBlockReason = computed(() => {
  if (remediationModal.mode === 'auto_batch') {
    return autoBatchBlockReason.value
  }
  return ''
})

const openPromoteModal = async (stage) => {
  promoteModal.stage_key = stage.stage_key
  promoteModal.target_stage_key = ''
  promoteModal.mode = 'logical'
  promoteModal.visible = true
  templatesLoading.value = true
  try {
    const tasks = []
    if (!templateOptions.value.length) {
      tasks.push(
        API.flow.PipelineTemplateList({ page_number: 1, page_size: 200 }).then((resp) => {
          templateOptions.value = resp?.items || []
        }),
      )
    }
    tasks.push(loadDefaultPromoteTemplateId())
    await Promise.all(tasks)
  } catch (e) {
    Message.error(e?.message || '加载晋升模板失败')
  } finally {
    templatesLoading.value = false
  }
  const def = defaultPromoteTemplateId.value
  promoteModal.template_id = def || ''
  promoteModal.from_namespace_default = !!def
}

const doRequestPromote = () =>
  withAct(async () => {
    const mode = promoteModal.mode === 'physical' ? 'physical' : 'logical'
    if (mode === 'physical' && !promoteModal.template_id && !defaultPromoteTemplateId.value) {
      Message.warning('请选择晋升模板，或先在空间设置中配置默认制品晋升模板')
      return
    }
    const payload = {
      mode,
      target_stage_key: promoteModal.target_stage_key || undefined,
    }
    if (mode === 'physical' && promoteModal.template_id) {
      payload.template_id = promoteModal.template_id
    }
    const data = await API.mdeploy.ApplicationReleaseRequestPromote(
      detail.value.id,
      promoteModal.stage_key,
      payload,
    )
    applyRelease(data)
    promoteModal.visible = false
    Message.success(mode === 'logical' ? '已逻辑登记并绑定下一环境' : '晋升流水线已触发')
  })

const openExecModal = (stage, serviceId, opts = {}) => {
  execModal.stage_key = stage.stage_key
  const preferFullLink = !!opts.preferFullLink
  execModal.execution_mode = preferFullLink ? 'full_link' : 'single'
  const prefer =
    serviceId ||
    detail.value?.members?.[0]?.service_id ||
    ''
  execModal.service_id = prefer
  execModal.entry_service_id = prefer
  const row = readinessFor(prefer, stage.environment_id)
  const tableRow = stageServiceRows(stage).find((r) => r.service_id === prefer)
  const allowed = row?.allowed_session_types || []
  const ambiguous = (row?.blockers || []).some((b) => b?.code === 'session_type_ambiguous')
  const activePh = currentReleasePhase(stage)
  execModal.release_phase = activePh || ''
  execModal.need_session_pick = false
  execModal.session_type = ''
  if (activePh === 'gray') {
    execModal.rollout_label = '灰度白名单验证阶段'
  } else if (activePh === 'pre') {
    execModal.rollout_label = '直发到预发槽'
    execModal.session_type = 'direct'
  } else if (ambiguous || allowed.length !== 1) {
    execModal.need_session_pick = true
    // 无法 1:1 定型（如 A/B 双槽）：给默认值让用户可改选，默认取后端第一个（多槽为「灰度」）。
    execModal.session_type = allowed[0] || 'direct'
    execModal.rollout_label = releaseSessionTypeLabel(execModal.session_type)
  } else {
    execModal.session_type = allowed[0]
    execModal.rollout_label = rolloutLabelOf(allowed)
  }
  execModal.env_label = envLabel(stage.environment_id)
  execModal.service_label =
    (serviceNameMap.value.has(prefer) && serviceLabel(prefer)) ||
    tableRow?.display_name ||
    (row?.units || []).find((u) => u.name)?.name ||
    serviceLabel(prefer)
  const laneName = (row?.units || []).find((u) => u.lane)?.lane
  execModal.lane_display = laneName ? '泳道已从部署单元推断，无需手填' : ''
  execModal.needs_force = !!opts.force
    ? true
    : preferFullLink
      ? !!stage.execution_ref?.release_program_id
      : !!tableRow?.session_id
  execModal.force = false
  execModal.cancel_abandoned = true
  execModal.abandoned_program_id = stage?.execution_ref?.release_program_id || ''
  execModal.abandoned_session_id = stage?.execution_ref?.release_session_id || ''
  execModal.visible = true
}

const doOpenExecution = () =>
  withAct(async () => {
    if (execBlockReason.value) {
      Message.warning(execBlockReason.value)
      return
    }
    const mode = execModal.execution_mode
    const stageKey = execModal.stage_key
    const forced = execModal.needs_force
    const cancelAbandoned = forced && execModal.cancel_abandoned
    const abandonedProg = execModal.abandoned_program_id
    const abandonedSess = execModal.abandoned_session_id
    const payload =
      mode === 'full_link'
        ? {
            execution_mode: 'full_link',
            release_phase: execModal.release_phase || undefined,
            entry_service_id: execModal.entry_service_id || undefined,
            session_type: execModal.session_type || undefined,
            force: forced ? true : undefined,
            cancel_abandoned: cancelAbandoned || undefined,
          }
        : {
            execution_mode: 'single',
            release_phase: execModal.release_phase || undefined,
            service_id: execModal.service_id,
            session_type:
              execModal.release_phase === 'gray' || execModal.release_phase === 'pre'
                ? undefined
                : execModal.session_type || undefined,
            force: forced ? true : undefined,
            cancel_abandoned: cancelAbandoned || undefined,
          }
    const out = await API.mdeploy.ApplicationReleaseOpenExecution(
      detail.value.id,
      stageKey,
      payload,
    )
    applyRelease(out)
    execModal.visible = false
    const stage = (out?.stages || detail.value?.stages || []).find((s) => s.stage_key === stageKey)
    const progId = stage?.execution_ref?.release_program_id
    const sessId = stage?.execution_ref?.release_session_id
    const goNew = () => {
      if (progId) {
        router.push({ name: 'ReleaseProgramDetail', params: { id: progId } })
        return
      }
      if (sessId) {
        router.push({ name: 'ReleaseSessionDetail', params: { id: sessId } })
      }
    }
    if (progId || sessId) {
      const abandonedHint =
        forced && !cancelAbandoned && (abandonedProg || abandonedSess)
          ? `旧执行面未自动取消：${abandonedProg ? `Program ${abandonedProg.slice(0, 8)}…` : `Session ${abandonedSess.slice(0, 8)}…`}，请自行关闭。`
          : forced && cancelAbandoned
            ? '已尝试取消旧执行面。'
            : ''
      Modal.confirm({
        title: forced
          ? progId
            ? '已强制重开全链路 Program'
            : '已强制重开执行会话'
          : progId
            ? '全链路 Program 已创建'
            : '执行会话已打开',
        content: [abandonedHint, '是否前往新的执行工作台继续切流 / 染色 / 验证？']
          .filter(Boolean)
          .join('\n'),
        okText: progId ? '前往 Program' : '前往会话',
        cancelText: '留在发版单',
        onOk: goNew,
      })
      return
    }
    Message.success(forced ? '已强制重开执行面（旧引用已废弃）' : '执行面已打开')
  })

const doVerify = (stage) =>
  withAct(async () => {
    await API.mdeploy.ApplicationReleaseAdvance(
      detail.value.id,
      stage.stage_key,
      { mark_passed: false },
    )
    // Advance 返回未水合单据（无 live_artifact_id / member_executions），须重拉详情，
    // 否则会误报「还有 N 个服务未去发布」。
    await loadDetail()
    Message.success('已标记验证')
  })

const doAdvance = (stage) => {
  const block = passBlockReason(stage)
  if (block) {
    Message.warning(block)
    return
  }
  Modal.confirm({
    title: pathLastStage(stage) ? '标记本环境通过？' : '标记阶段通过？',
    content: pathLastStage(stage)
      ? `将 ${envLabel(stage.environment_id)} 标记为已通过。这是路径最后一站，通过后请关单。`
      : `将 ${envLabel(stage.environment_id)} 标记为已通过并推进到下一环境。`,
    // onBeforeOk：等请求完成再关弹窗。不要在弹窗关闭前改 detail，否则父级重绘会把 confirm 卡在进出场动画。
    onBeforeOk: async () => {
      acting.value = true
      try {
        await API.mdeploy.ApplicationReleaseAdvance(
          detail.value.id,
          stage.stage_key,
          { mark_passed: true },
        )
        Message.success('阶段已通过')
        return true
      } catch (e) {
        Message.error(e?.message || '操作失败')
        return false
      } finally {
        acting.value = false
      }
    },
    onOk: () => {
      window.setTimeout(() => {
        loadDetail()
      }, 50)
    },
  })
}

const doAdmit = (stage) =>
  withAct(async () => {
    const tid = ticketIdOf(stage)
    const data = tid
      ? await API.mdeploy.ApplicationReleaseApprovalAdmit(tid, {})
      : await API.mdeploy.ApplicationReleaseAdmit(
          detail.value.id,
          stage.stage_key,
          {},
        )
    applyRelease(data)
    if (!Array.isArray(data?.admissions)) await loadDetail()
    Message.success('准入已通过')
  })

const doRejectAdmission = (stage) =>
  withAct(async () => {
    const tid = ticketIdOf(stage)
    const data = tid
      ? await API.mdeploy.ApplicationReleaseApprovalReject(tid, {})
      : await API.mdeploy.ApplicationReleaseRejectAdmission(
          detail.value.id,
          stage.stage_key,
          {},
        )
    applyRelease(data)
    if (!Array.isArray(data?.admissions)) await loadDetail()
    Message.success('准入已驳回')
  })

const doRequestAdmission = (stage) =>
  withAct(async () => {
    const data = await API.mdeploy.ApplicationReleaseRequestAdmission(
      detail.value.id,
      stage.stage_key,
    )
    applyRelease(data)
    if (!Array.isArray(data?.admissions)) await loadDetail()
    Message.success('已申请准入')
  })


const openCloseModal = () => {
  closeModal.outcome = ''
  closeModal.visible = true
}

const doClose = () =>
  withAct(async () => {
    await API.mdeploy.ApplicationReleaseClose(detail.value.id, {
      outcome: closeModal.outcome,
    })
    closeModal.visible = false
    await loadDetail()
    Message.success('已关单')
  })

const doCreateRemediation = async (stage) => {
  if (ticketIsClosed.value) {
    Message.warning('发版单已结束，不能再从本单回上一版。要回到上一版，请新建发版单')
    return
  }
  remediationModal.stage_key = stage.stage_key
  await loadMemberCriticalities()
  await loadDefaultPromoteTemplateId()
  remediationModal.mode = autoBatchBlockReason.value ? 'manual' : 'auto_batch'
  remediationModal.visible = true
}

const submitRemediationModal = () => {
  if (remediationSubmitBlockReason.value) {
    Message.warning(remediationSubmitBlockReason.value)
    return
  }
  withAct(async () => {
    const rem = await API.mdeploy.ApplicationReleaseCreateRemediation(
      detail.value.id,
      remediationModal.stage_key,
      { mode: remediationModal.mode },
    )
    remediation.value = rem
    remediationModal.visible = false
    await loadDetail()
    Message.success(
      rem?.mode === 'auto_batch' ? '已按基线回上一版' : '已创建。到成员服务进度按行回滚',
    )
  })
}

const remMemberBlockReason = (record) => {
  // 接流槽仍相对基线有 Diff 时，即使曾标 skipped/done 也允许重试
  if (record?.version_diff === true) {
    if (record?.status === 'rolling') {
      return '该服务正在回滚，请稍候或刷新'
    }
    if (!record?.baseline_service_deploy_id) {
      return '该服务没有可回滚的基线部署，请先采集基线'
    }
    return ''
  }
  if (record?.status === 'done' || record?.status === 'verified') {
    return record?.version_diff === false
      ? '已与基线一致（切流已恢复或无需换版）'
      : '该服务已按基线回滚'
  }
  if (record?.status === 'skipped') {
    return '已与基线一致，无需操作'
  }
  if (record?.status === 'rolling') {
    return '该服务正在回滚，请稍候或刷新'
  }
  if (!record?.baseline_service_deploy_id) {
    return '该服务没有可回滚的基线部署，请先采集基线'
  }
  if (record?.version_diff === false && record?.traffic_aligned === true) {
    return '已与基线一致'
  }
  return ''
}

const remMemberActionLabel = (record) => {
  if (record?.status === 'failed' || (record?.version_diff === true && (record?.status === 'skipped' || record?.status === 'done' || record?.status === 'verified'))) {
    return '重试回滚'
  }
  if (record?.status === 'rolling') return '回滚中…'
  if (record?.version_diff === false && record?.traffic_aligned === true) return '已与基线一致'
  if (record?.version_diff === false) return '只恢复切流'
  if (record?.version_diff === true) return '回滚到基线版'
  return '回滚'
}

const doCompleteRemediation = () =>
  withAct(async () => {
    remediation.value = await API.mdeploy.ApplicationReleaseCompleteRemediation(
      remediation.value.id,
    )
    Message.success('补救已完成')
    await loadDetail()
  })

watch(
  () => route.params.id,
  () => loadDetail(),
)

watch(
  () => route.query.focus,
  () => {
    if (detail.value) applyRemediationFocus()
  },
)

const anyTrackRunning = computed(() => (detail.value?.stages || []).some((stage) =>
  tracksOf(stage).some((track) => runningTrackRuns(track).length > 0),
))

let trackPoll = 0
watch(anyTrackRunning, (running) => {
  clearInterval(trackPoll)
  trackPoll = 0
  if (!running) return
  trackPoll = setInterval(() => {
    if (!loading.value && !acting.value) loadDetail({ quiet: true })
  }, 4000)
})

onMounted(async () => {
  await Promise.all([
    ensureApplicationReleaseCatalog(),
    ensureReleaseSessionCatalog(),
    ensureReleaseProgramCatalog(),
  ])
  await loadDetail()
})

onUnmounted(() => {
  clearInterval(trackPoll)
})
</script>

<style scoped>
.detail-spin {
  width: 100%;
}
.disabled-btn-wrap {
  display: inline-block;
}
.phase-flow {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}
.phase-flow-head {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
}
.phase-flow-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}
.phase-flow-hint {
  font-size: 12px;
  line-height: 1.5;
}
.phase-flow-path {
  display: flex;
  align-items: stretch;
  gap: 0;
}
.phase-flow-node {
  flex: 1 1 0;
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  color: var(--color-text-1);
  cursor: pointer;
  font: inherit;
  text-align: left;
}
.phase-flow-node:hover {
  border-color: rgba(var(--primary-6), 0.45);
}
.phase-flow-node:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 2px;
}
.phase-flow-node.is-on {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
  box-shadow: inset 3px 0 0 rgb(var(--primary-6));
}
.phase-flow-node.is-done:not(.is-on) {
  color: var(--color-text-2);
}
.phase-flow-order {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  border: 1px solid currentColor;
}
.phase-flow-name {
  font-size: 14px;
  font-weight: 600;
}
.phase-flow-count {
  margin-left: auto;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-3);
}
.phase-flow-node.is-on .phase-flow-count {
  color: rgb(var(--primary-6));
}
.phase-flow-arrow {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  padding: 0 8px;
  color: var(--color-text-3);
  font-size: 16px;
}
.phase-flow-block {
  color: rgb(var(--warning-6));
}
.stage-rollout.is-phase-step {
  margin-top: 8px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  align-items: center;
}
.stage-rollout.is-phase-step .stage-rollout-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}
.meta-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.next-step-inline-block {
  font-size: 12px;
  color: rgb(var(--warning-6));
}
.disabled-btn-wrap {
  display: inline-flex;
}
.detail-hero-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}
.meta-sep {
  color: var(--color-text-3);
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}
.muted {
  color: var(--color-text-3);
}
.ticket-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.3;
}
.is-muted {
  color: var(--color-text-3);
}
.binding-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.binding-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.block-head {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.block-head .detail-block-title {
  margin: 0;
}
.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}
.actions-cell {
  display: flex;
  justify-content: center;
}
.detail-block-head {
  margin-bottom: 12px;
}
.detail-block-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
}
.detail-block-head .detail-block-title {
  margin: 0;
}
.detail-block-sub {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.section-help-trigger {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  line-height: 1;
  outline: none;
}
.section-help-icon {
  color: var(--color-text-3);
  font-size: 15px;
  transition: color 0.15s ease;
}
.section-help-trigger:hover .section-help-icon,
.section-help-trigger:focus-visible .section-help-icon {
  color: rgb(var(--primary-6));
}
.stage-status-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.stage-op-hint {
  display: inline-block;
  max-width: 280px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
  text-align: left;
}
.stage-path {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  padding: 10px 12px;
  background: var(--color-fill-1);
}
.stage-path-node {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  color: var(--color-text-2);
  background: transparent;
  border: 1px solid transparent;
  cursor: pointer;
  font: inherit;
}
.stage-path-node:hover {
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
}
.stage-path-node.is-selected {
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.08);
  border-color: rgba(var(--primary-6), 0.35);
}
.stage-path-node.is-done:not(.is-selected) {
  color: var(--color-text-3);
}
.stage-path-order {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  font-size: 12px;
  font-weight: 600;
  border: 1px solid currentColor;
}
.stage-path-name {
  font-size: 13px;
}
.stage-path-focus-tag,
.stage-path-status-tag {
  margin: 0;
}
.stage-path-progress {
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-3);
}
.stage-path-node.is-selected .stage-path-progress {
  color: rgb(var(--primary-6));
}
.stage-path-arrow {
  color: var(--color-text-4);
}
.stage-card-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.stage-card {
  border: 1px solid var(--color-border-2);
  padding: 14px 16px;
  background: var(--color-bg-2);
}
.stage-card.is-focus {
  border-color: rgba(var(--primary-6), 0.45);
  box-shadow: inset 3px 0 0 rgb(var(--primary-6));
}
.stage-card.is-inactive {
  opacity: 0.86;
}
.stage-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.stage-card-title {
  display: flex;
  gap: 10px;
  min-width: 0;
}
.stage-card-order {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-top: 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
  border: 1px solid var(--color-border-3);
}
.stage-card-name-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.stage-card-name {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}
.stage-card-idle {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.stage-card-scope {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.stage-card-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex: none;
}
.stage-card-actions-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
  flex: none;
  max-width: 420px;
}
.stage-action-hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.45;
  color: rgb(var(--warning-6));
  text-align: right;
}
.stage-more-btn {
  color: var(--color-text-2);
}
.stage-tracks {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}
.stage-tracks-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.stage-tracks-titles {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
/* 头部右侧动作区：配置验证轨 + 历次运行，同一排右对齐（别让 space-between 把它们拆开 ✗）。 */
.stage-tracks-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex: none;
}
.stage-tracks-title-row {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.stage-tracks-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}
.stage-tracks-hint {
  font-size: 12px;
  line-height: 1.5;
}
.stage-tracks-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 12px;
}
.stage-tracks-metric {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  padding: 12px 14px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
}
.stage-tracks-metric.is-highlight {
  border-color: var(--color-border-2);
}
.stage-tracks-metric-value {
  font-size: 20px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-1);
  font-variant-numeric: tabular-nums;
}
.stage-tracks-metric-label {
  font-size: 12px;
  color: var(--color-text-3);
}
.stage-tracks-metric-status {
  justify-content: center;
}
.stage-tracks-metric-status-body {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.stage-tracks-empty {
  font-size: 12px;
  line-height: 1.5;
}
/* 历次运行（只读回看）：按轨分组，组内新→旧。 */
.track-history-group + .track-history-group {
  margin-top: 16px;
}
.track-history-group-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  margin-bottom: 6px;
}
.track-history-group .stage-track-table {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}
.stage-track-table-wrap {
  overflow-x: auto;
  border: 1px solid var(--color-border-2);
}
.track-name-cell {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.track-when-main {
  font-variant-numeric: tabular-nums;
}
.track-fact {
  margin-top: 2px;
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.track-no-report {
  cursor: help;
  border-bottom: 1px dashed var(--color-border-3);
}
@media (max-width: 960px) {
  .stage-tracks-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
.stage-track-table {
  width: 100%;
  table-layout: fixed;
  border-collapse: separate;
  border-spacing: 0;
  font-size: 13px;
}
.stage-track-table th,
.stage-track-table td {
  padding: 10px 12px;
  text-align: left;
  vertical-align: middle;
  border-bottom: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}
.stage-track-table th {
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-3);
  background: var(--color-fill-1);
  white-space: nowrap;
}
.stage-track-table tbody tr:last-child td {
  border-bottom: none;
}
.stage-track-table .col-name {
  width: 14%;
}
.stage-track-table td.col-name {
  font-weight: 500;
  color: var(--color-text-1);
  white-space: nowrap;
}
.stage-track-table .col-req {
  width: 12%;
}
.stage-track-table .col-status {
  width: 12%;
}
.stage-track-table .col-when {
  width: 168px;
  color: var(--color-text-2);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.stage-track-table .col-report,
.stage-track-table .col-process {
  width: 120px;
  white-space: nowrap;
}
.stage-track-table .col-ops {
  width: 168px;
  text-align: right;
  white-space: nowrap;
}
.stage-track-table .col-ops .svc-row-ops {
  flex-wrap: nowrap;
  justify-content: flex-end;
}
.track-log-link {
  display: inline-flex;
  align-items: center;
  height: 32px;
  padding: 0 12px;
  color: rgb(var(--primary-6));
  font-size: 14px;
  line-height: 1;
  text-decoration: none;
  white-space: nowrap;
}
.track-log-link:hover {
  background: var(--color-fill-2);
}
.track-running-link {
  display: inline;
  margin: 0;
  padding: 0;
  border: 0;
  background: none;
  color: rgb(var(--primary-6));
  font: inherit;
  cursor: pointer;
}
.track-running-link:hover {
  text-decoration: underline;
}
.stage-track-evidence-link {
  color: rgb(var(--link-6));
  font-size: 12px;
  text-decoration: none;
  cursor: pointer;
}
.stage-track-evidence-link:hover {
  text-decoration: underline;
}
.track-evidence-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.track-evidence-spin {
  display: block;
  min-height: 36px;
}
.track-evidence-empty {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.track-evidence-list {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 280px;
  overflow: auto;
}
.track-evidence-list li + li {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-2);
}
.track-evidence-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}
.track-evidence-svc {
  font-size: 13px;
  color: var(--color-text-1);
}
.track-report-toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.track-report-toolbar-main {
  flex: 1;
  min-width: 0;
}
.track-report-toolbar .track-report-note {
  margin: 0;
}
.track-report-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
}
.track-report-file {
  margin: 8px 0 0;
}
.track-report-note {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.track-report-section {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}
.track-evidence-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}
.tracks-modal-hint {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.tracks-purpose + .tracks-purpose {
  margin-top: 14px;
}
.tracks-purpose-title {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 600;
}
.tracks-purpose-row {
  display: flex;
  align-items: center;
  gap: 16px;
  min-height: 28px;
}
.retreat-target-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}
.retreat-target-list :deep(.arco-radio) {
  align-items: center;
}
.retreat-target-name {
  margin-right: 8px;
  font-weight: 500;
  color: var(--color-text-1);
}
.retreat-down-hint {
  margin: 12px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.bind-art-notice {
  margin-bottom: 12px;
  padding: 12px;
  background: rgba(var(--warning-6), 0.08);
  border: 1px solid rgba(var(--warning-6), 0.35);
}
.bind-art-notice-msg {
  margin-bottom: 10px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-1);
}
.bind-art-option-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--color-text-1);
}
.bind-art-latest-tag {
  margin: 0;
}
.bind-art-option-meta {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.35;
  word-break: break-all;
}
.bind-art-extra {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.bind-art-extra .dot {
  color: var(--color-text-4);
}
.bind-art-detail-link {
  padding: 0;
  height: auto;
  color: rgb(var(--primary-6));
}
.stage-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px 16px;
}
.stage-rollout {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px 12px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}
.stage-rollout-label {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-size: 12px;
  color: var(--color-text-3);
}
.stage-rollout-value {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 8px;
  min-width: 0;
  font-size: 13px;
  color: var(--color-text-1);
}
.stage-metric-label {
  margin-bottom: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}
.stage-metric-value {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 8px;
  min-height: 24px;
  font-size: 13px;
  color: var(--color-text-1);
}
.stage-metric-count {
  font-size: 16px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
}
.stage-metric-count.is-ok {
  color: rgb(var(--success-6));
}
.stage-metric-count.is-warn {
  color: rgb(var(--warning-6));
}
.svc-sub.is-danger {
  color: rgb(var(--danger-6));
}
.stage-services {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}
.stage-services-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}
.stage-services-head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.stage-services-titles {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.stage-services-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}
.stage-services-hint {
  font-size: 12px;
}
.latest-art-wrap {
  display: inline-flex;
  flex: none;
}
.stage-services-empty {
  font-size: 12px;
  line-height: 1.5;
}
.svc-row-ops {
  display: inline-flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: center;
  gap: 0 2px;
  max-width: 100%;
}
.svc-more-btn {
  color: var(--color-text-2);
}
.stage-service-table-wrap {
  overflow-x: auto;
  border: 1px solid var(--color-border-2);
}
.stage-service-table {
  width: 100%;
  min-width: 720px;
  border-collapse: separate;
  border-spacing: 0;
  font-size: 13px;
}
.stage-service-table th,
.stage-service-table td {
  padding: 10px 12px;
  text-align: left;
  vertical-align: middle;
  border-bottom: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}
.stage-service-table th {
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-3);
  background: var(--color-fill-1);
  white-space: nowrap;
}
.stage-service-table tbody tr:last-child td {
  border-bottom: none;
}
.stage-service-table tbody tr.is-blocked td {
  background: rgba(var(--danger-6), 0.04);
}
.stage-service-table .col-service {
  min-width: 160px;
  max-width: 220px;
}
.stage-service-table .col-release-type,
.stage-service-table .col-release-status {
  min-width: 120px;
}
.stage-service-table .col-artifact {
  min-width: 168px;
  max-width: 260px;
  white-space: normal;
}
.stage-service-table .col-serving {
  min-width: 148px;
  max-width: 220px;
}
.serving-unit-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 6px;
  line-height: 1.45;
}
.serving-unit-row .serving-tag {
  margin: 0;
}
.stage-service-table .col-ops {
  position: sticky;
  right: 0;
  z-index: 2;
  width: 220px;
  min-width: 200px;
  text-align: center;
  vertical-align: middle;
  box-shadow: -6px 0 8px -6px rgba(0, 0, 0, 0.08);
}
.stage-service-table thead .col-ops {
  z-index: 3;
  background: var(--color-fill-1);
}
.stage-service-table tbody .col-ops {
  background: var(--color-bg-2);
}
.stage-service-table tbody tr.is-blocked .col-ops {
  background: #fff8f7;
}
.svc-name {
  font-weight: 500;
  color: var(--color-text-1);
  line-height: 1.4;
  word-break: break-word;
}
.svc-name .primary-link,
.detail-field-value .primary-link {
  color: rgb(var(--link-6));
  font-weight: 500;
  text-decoration: none;
}
.svc-name .primary-link:hover,
.detail-field-value .primary-link:hover {
  text-decoration: underline;
}
.svc-meta {
  margin-top: 4px;
}
.svc-next {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
}
.svc-sub {
  margin-top: 4px;
  font-size: 12px;
}
.svc-status-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
}
.artifact-source {
  display: flex;
  gap: 4px;
  align-items: baseline;
  min-width: 0;
  white-space: nowrap;
}
.artifact-ref {
  min-width: 0;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.more-block-hint {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  white-space: normal;
  max-width: 220px;
}
.is-danger-opt {
  color: rgb(var(--warning-6));
}
@media (max-width: 900px) {
  .stage-card-head {
    flex-direction: column;
  }
  .stage-card-actions,
  .stage-card-actions-wrap {
    align-items: flex-start;
    justify-content: flex-start;
    max-width: none;
  }
  .stage-action-hint {
    text-align: left;
  }
  .stage-metrics {
    grid-template-columns: 1fr 1fr;
  }
  .phase-flow-path {
    flex-direction: column;
  }
  .phase-flow-arrow {
    align-self: center;
    padding: 4px 0;
    transform: rotate(90deg);
  }
}
.exec-force-alert {
  margin-bottom: 16px;
}
</style>

<!-- popover 内容 teleport 到 body，需非 scoped -->
<style>
.release-guide-pop-kicker {
  margin-bottom: 4px;
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-3);
  letter-spacing: 0.02em;
}

.release-guide-pop-title {
  margin: 0 0 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.45;
}

.release-guide-pop-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-2);
}

.release-guide-concepts {
  display: flex;
  flex-direction: column;
  gap: 0;
  margin-top: 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.release-guide-concept {
  display: grid;
  grid-template-columns: 64px 1fr;
  gap: 10px;
  align-items: start;
  padding: 8px 12px;
  border-top: 1px solid var(--color-border-2);
}

.release-guide-concept:first-child {
  border-top: none;
}

.release-guide-concept-key {
  font-size: 12px;
  font-weight: 600;
  line-height: 1.5;
  color: rgb(var(--primary-6));
}

.release-guide-concept-val {
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.release-guide-now-label {
  margin-bottom: 4px;
  font-size: 12px;
  font-weight: 500;
  color: rgb(var(--primary-6));
}

.release-guide-now-title {
  margin: 0 0 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.45;
}

.release-guide-pop-steps {
  margin: 10px 0 0;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--color-text-2);
}

.release-guide-pop-steps li + li {
  margin-top: 2px;
}

.release-guide-pop-hint {
  margin: 10px 0 0;
  padding: 8px 10px;
  font-size: 12px;
  line-height: 1.5;
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
  border-left: 2px solid rgb(var(--primary-6));
}

.release-guide-pop-divider {
  margin: 14px 0 10px;
  border-top: 1px solid var(--color-border-2);
}

.release-guide-pop-foot {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.status-guide-pop-title {
  margin-bottom: 4px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-guide-pop-path {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.status-guide-pop-list {
  max-height: 320px;
  overflow-y: auto;
}

.status-guide-pop-item {
  padding: 8px 0;
  border-top: 1px solid var(--color-border-2);
}

.status-guide-pop-item:first-of-type {
  border-top: none;
  padding-top: 0;
}

.status-guide-pop-item.is-current {
  margin: 0 -6px;
  padding-left: 6px;
  padding-right: 6px;
  background: rgba(var(--primary-6), 0.04);
}

.status-guide-pop-item.is-current .status-guide-pop-label {
  color: rgb(var(--primary-6));
}

.status-guide-pop-label {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-guide-pop-current {
  margin: 0;
}

.status-guide-pop-detail {
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
  word-break: break-word;
}

.status-guide-pop-item.is-current .status-guide-pop-detail {
  color: var(--color-text-1);
}
</style>
