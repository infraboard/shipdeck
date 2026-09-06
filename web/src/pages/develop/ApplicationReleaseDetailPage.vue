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

        <a-alert
          v-if="nextStepGuide"
          type="info"
          class="release-next-banner"
          show-icon
        >
          <div class="release-next-banner-body">
            <div class="release-next-banner-kicker">下一步该做什么</div>
            <div class="release-next-banner-title">{{ nextStepGuide.title }}</div>
            <p class="release-next-banner-desc">{{ nextStepGuide.desc }}</p>
            <ol
              v-if="nextStepGuide.steps?.length"
              class="release-next-banner-steps"
            >
              <li v-for="(s, i) in nextStepGuide.steps" :key="i">{{ s }}</li>
            </ol>
            <p v-if="nextStepGuide.hint" class="release-next-banner-hint">
              {{ nextStepGuide.hint }}
            </p>
            <div v-if="nextStepGuide.cta" class="release-next-banner-actions">
              <PermAction
                v-if="nextStepGuide.cta.needsWrite"
                code="mdeploy.release:write"
                :block-reason="nextStepGuide.cta.blockReason || ''"
              >
                <template #default="{ disabled }">
                  <a-button
                    type="primary"
                    :disabled="disabled"
                    :loading="acting"
                    @click="runNextStepCta"
                  >
                    {{ nextStepGuide.cta.label }}
                  </a-button>
                </template>
              </PermAction>
              <a-button
                v-else
                type="primary"
                :disabled="!!nextStepGuide.cta.blockReason"
                @click="runNextStepCta"
              >
                {{ nextStepGuide.cta.label }}
              </a-button>
              <span
                v-if="nextStepGuide.cta.blockReason"
                class="release-next-banner-block"
              >
                {{ nextStepGuide.cta.blockReason }}
              </span>
            </div>
          </div>
        </a-alert>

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
                  <div class="detail-field-value">{{ appLabel }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">
                    成员服务
                    <HelpTip :text="FIELD_TIPS.members" />
                  </div>
                  <div class="detail-field-value">
                    {{ memberLabels.join('、') || '-' }}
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
                            <span class="release-guide-concept-key">确认通过</span>
                            <span class="release-guide-concept-val">环境验证没问题后点「通过并推进」，进入下一环境</span>
                          </div>
                        </div>

                        <template v-if="nextStepGuide">
                          <div class="release-guide-pop-divider" />
                          <div class="release-guide-now-label">你现在可以做</div>
                          <div class="release-guide-now-title">{{ nextStepGuide.title }}</div>
                          <p class="release-guide-pop-desc">{{ nextStepGuide.desc }}</p>
                          <ol
                            v-if="nextStepGuide.steps?.length"
                            class="release-guide-pop-steps"
                          >
                            <li v-for="(s, i) in nextStepGuide.steps" :key="i">{{ s }}</li>
                          </ol>
                          <p v-if="nextStepGuide.hint" class="release-guide-pop-hint">
                            {{ nextStepGuide.hint }}
                          </p>
                        </template>
                      </div>
                    </template>
                  </a-popover>
                </div>
                <p class="detail-block-sub">
                  按环境顺序发布：上方点选环境（「焦点」= 当前正在发），下方服务行完成
                  绑定制品 → 采基线 → 开执行；验证后点「通过并推进」。
                </p>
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
                    <span class="stage-path-progress">
                      {{ stageProgress(s).bound }}/{{ stageProgress(s).total }}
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
                          在下方服务行：绑定制品（选版本）→ 采基线（记现状）→ 开执行（去发布）；
                          验证后点「通过并推进」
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
                        执行
                        <HelpTip :text="FIELD_TIPS.execution" />
                      </div>
                      <div class="stage-metric-value">
                        <span
                          class="stage-metric-count"
                          :class="{ 'is-ok': stageProgress(record).executing > 0 }"
                        >
                          {{ stageProgress(record).executing }}/{{ stageProgress(record).total }}
                        </span>
                        <span class="muted">有会话</span>
                        <router-link
                          v-if="record.execution_ref?.release_program_id"
                          class="primary-link"
                          :to="{
                            name: 'ReleaseProgramDetail',
                            params: { id: record.execution_ref.release_program_id },
                          }"
                        >
                          Program
                        </router-link>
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

                  <div class="stage-services">
                    <div class="stage-services-head">
                      <div class="stage-services-titles">
                        <span class="stage-services-title">成员服务进度</span>
                        <span class="stage-services-hint muted">
                          按行：绑定/换制品（选版本）→ 采基线（记现状）→ 开执行（去发布）
                        </span>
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
                              环节
                              <HelpTip :text="FIELD_TIPS.pipeline" />
                            </th>
                            <th>
                              制品
                              <HelpTip :text="FIELD_TIPS.artifact" />
                            </th>
                            <th>
                              基线
                              <HelpTip :text="FIELD_TIPS.baseline" />
                            </th>
                            <th>
                              执行
                              <HelpTip :text="FIELD_TIPS.execution" />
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
                            v-for="row in stageServiceRows(record)"
                            :key="row.service_id"
                            :class="{ 'is-blocked': row.gate_blocked }"
                          >
                            <td class="col-service">
                              <div class="svc-name">{{ row.display_name }}</div>
                              <div v-if="row.role === 'entry'" class="svc-meta">
                                <a-tag size="small" color="purple">入口</a-tag>
                              </div>
                              <div class="svc-next muted">{{ row.next_hint }}</div>
                            </td>
                            <td class="col-pipeline">
                              <div class="svc-pipeline" aria-label="发布环节">
                                <span
                                  v-for="(step, si) in row.pipeline"
                                  :key="step.key"
                                  class="svc-pipe-step"
                                  :class="[`is-${step.state}`, { 'is-current': step.current }]"
                                  :title="step.label"
                                >
                                  <span class="svc-pipe-dot" />
                                  <span class="svc-pipe-label">{{ step.short }}</span>
                                  <span
                                    v-if="si < row.pipeline.length - 1"
                                    class="svc-pipe-line"
                                    aria-hidden="true"
                                  />
                                </span>
                              </div>
                            </td>
                            <td>
                              <template v-if="row.artifact_id">
                                <router-link
                                  class="primary-link mono"
                                  :to="{ name: 'AppArtifactDetail', params: { id: row.artifact_id } }"
                                >
                                  {{ shortId(row.artifact_id) }}
                                </router-link>
                              </template>
                              <span v-else class="is-muted">未绑定</span>
                            </td>
                            <td>
                              <template v-if="row.baseline_ok">
                                <a-tag size="small" color="green">已采集</a-tag>
                                <div v-if="row.baseline_tag" class="mono muted svc-sub">
                                  {{ row.baseline_tag }}
                                </div>
                              </template>
                              <span v-else class="is-muted">未采集</span>
                            </td>
                            <td>
                              <template v-if="row.session_id">
                                <router-link
                                  class="primary-link"
                                  :to="releaseSessionDetailRoute(row.session_id)"
                                >
                                  会话 {{ shortId(row.session_id) }}
                                </router-link>
                              </template>
                              <template v-else-if="row.in_program">
                                <span class="muted">全链路中</span>
                              </template>
                              <span v-else class="is-muted">未开</span>
                            </td>
                            <td>
                              <a-tag
                                v-if="row.gate_label"
                                size="small"
                                :color="row.gate_color"
                              >
                                {{ row.gate_label }}
                              </a-tag>
                              <span v-else class="is-muted">—</span>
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
                                    code="mdeploy.release:write"
                                    :block-reason="act.blockReason"
                                  >
                                    <template #default="{ disabled }">
                                      <a-button
                                        type="text"
                                        :disabled="disabled"
                                        :loading="acting"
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
                                        code="mdeploy.release:write"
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
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div class="stage-tracks">
                    <div class="stage-tracks-head">
                      <div class="stage-tracks-title-row">
                        <span class="stage-tracks-title">验证轨</span>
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
                              <div class="release-guide-pop-kicker">多一项质量确认</div>
                              <div class="release-guide-pop-title">验证轨是什么？</div>
                              <p class="release-guide-pop-desc">
                                发版时，上方「环境阶段」管的是：版本按顺序走到哪些环境（开发 → 测试 → 生产）。
                                验证轨是挂在<strong>某一个环境</strong>上的额外检查清单，用来记录这次发版还要确认的质量点，例如功能回归、联调、压测、安全。
                              </p>

                              <div class="release-guide-pop-divider" />
                              <div class="release-guide-now-label">和版本发布的关系</div>
                              <p class="release-guide-pop-desc">
                                它<strong>不是</strong>多开一条环境路径，也不会替代「选版本 → 去发布」。
                                发布仍在本环境完成；验证轨只回答：「这个环境里，约定的检查做完了吗？」
                                标成<strong>必选</strong>的轨没通过（或跳过）前，不能点「通过」进入下一环境。
                              </p>

                              <div class="release-guide-concepts" style="margin-top: 12px">
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">解决啥</span>
                                  <span class="release-guide-concept-val">
                                    避免把压测、安全等硬塞进下一站环境，导致路径又长又乱；检查可并行、可跳过
                                  </span>
                                </div>
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">何时用</span>
                                  <span class="release-guide-concept-val">
                                    上生产前要留证据：E2E 过了、压测达标、安全扫过、联调签收等
                                  </span>
                                </div>
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">何时不用</span>
                                  <span class="release-guide-concept-val">
                                    日常开发环境自测、没有额外门槛时，可以不配；空着不影响发版
                                  </span>
                                </div>
                                <div class="release-guide-concept">
                                  <span class="release-guide-concept-key">怎么用</span>
                                  <span class="release-guide-concept-val">
                                    点「添加/配置验证轨」勾选检查项；做完后在行里点通过 / 跳过 / 失败
                                  </span>
                                </div>
                              </div>
                            </div>
                          </template>
                        </a-popover>
                      </div>
                      <PermAction
                        v-if="canConfigureTracks(record)"
                        code="mdeploy.release:write"
                      >
                        <template #default="{ disabled }">
                          <a-button
                            type="text"
                            :disabled="disabled"
                            @click="openTracksModal(record)"
                          >
                            {{ (record.tracks || []).length ? '配置验证轨' : '添加验证轨' }}
                          </a-button>
                        </template>
                      </PermAction>
                    </div>
                    <div v-if="!(record.tracks || []).length" class="stage-tracks-empty is-muted">
                      未配置。日常发版可不加；若本环境要留功能 / 压测 / 安全等检查证据，再添加。必选轨会挡住进入下一环境。
                    </div>
                    <div v-else class="stage-track-list">
                      <div
                        v-for="t in record.tracks"
                        :key="t.track_key"
                        class="stage-track-row"
                      >
                        <div class="stage-track-main">
                          <span class="stage-track-name">
                            {{ t.label || applicationReleaseTrackKeyLabel(t.track_key) }}
                          </span>
                          <a-tag v-if="t.required" size="small" color="orangered">必选</a-tag>
                          <a-tag
                            size="small"
                            :color="applicationReleaseTrackStatusColor(t.status)"
                          >
                            {{ applicationReleaseTrackStatusLabel(t.status) }}
                          </a-tag>
                          <span v-if="t.note" class="is-muted stage-track-note">{{ t.note }}</span>
                        </div>
                        <a-space
                          v-if="canDecideTracks(record) && t.status === 'pending'"
                          :size="4"
                        >
                          <PermAction code="mdeploy.release:write">
                            <template #default="{ disabled }">
                              <a-button
                                type="text"
                                :disabled="disabled"
                                :loading="acting"
                                @click="decideTrack(record, t, 'passed')"
                              >
                                通过
                              </a-button>
                              <a-button
                                type="text"
                                :disabled="disabled"
                                :loading="acting"
                                @click="decideTrack(record, t, 'skipped')"
                              >
                                跳过
                              </a-button>
                              <a-button
                                type="text"
                                status="danger"
                                :disabled="disabled"
                                :loading="acting"
                                @click="decideTrack(record, t, 'failed')"
                              >
                                失败
                              </a-button>
                            </template>
                          </PermAction>
                        </a-space>
                      </div>
                    </div>
                  </div>
                </article>
              </div>
            </section>

            <section v-if="remediation" class="detail-block page-panel">
              <div class="block-head">
                <h3 class="detail-block-title">补救回滚</h3>
                <a-tag size="small" color="purple">
                  {{ applicationReleaseRemediationModeLabel(remediation.mode) }}
                </a-tag>
                <a-tag size="small" :color="remediation.status === 'completed' ? 'green' : 'orangered'">
                  {{ applicationReleaseRemediationStatusLabel(remediation.status) }}
                </a-tag>
                <PermAction
                  v-if="remediation.status === 'in_progress' || remediation.status === 'pending'"
                  code="mdeploy.release:write"
                >
                  <template #default="{ disabled }">
                    <a-button
                      size="small"
                      type="outline"
                      :disabled="disabled"
                      :loading="acting"
                      @click="doCompleteRemediation"
                    >
                      完成补救
                    </a-button>
                  </template>
                </PermAction>
              </div>
              <a-table
                :data="remediation.members || []"
                :pagination="false"
                row-key="service_id"
                size="small"
              >
                <template #columns>
                  <a-table-column title="服务">
                    <template #cell="{ record }">
                      {{ serviceLabel(record.service_id) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="状态" data-index="status" :width="100" />
                  <a-table-column title="会话" :width="120">
                    <template #cell="{ record }">
                      <router-link
                        v-if="record.session_id"
                        class="primary-link"
                        :to="releaseSessionDetailRoute(record.session_id)"
                      >
                        {{ shortId(record.session_id) }}
                      </router-link>
                      <span v-else class="is-muted">-</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="操作" :width="100" align="center">
                    <template #cell="{ record }">
                      <PermAction code="mdeploy.release:write">
                        <template #default="{ disabled }">
                          <a-button
                            type="text"
                            size="small"
                            :disabled="disabled || record.status === 'done'"
                            :loading="acting"
                            @click="doRollbackMember(record)"
                          >
                            回滚
                          </a-button>
                        </template>
                      </PermAction>
                    </template>
                  </a-table-column>
                </template>
              </a-table>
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
        选择本环境可用制品。默认最新；确认前可改选，并可打开制品详情核对。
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
      title="发起补救回滚"
      :footer="false"
      unmount-on-close
      :width="480"
      @cancel="remediationModal.visible = false"
    >
      <p class="tracks-modal-hint">
        {{ FIELD_TIPS.remediation }}
        默认人工逐服务；自动批量须空间开启且成员风险均为 low/medium。
      </p>
      <a-radio-group v-model="remediationModal.mode" direction="vertical">
        <a-radio value="manual">人工逐服务（推荐）</a-radio>
        <a-radio value="auto_batch" :disabled="!!autoBatchBlockReason">
          自动批量 Rollback
          <span v-if="autoBatchBlockReason" class="is-muted">
            · {{ autoBatchBlockReason }}
          </span>
        </a-radio>
      </a-radio-group>
      <ModalSubmitFooter
        ok-text="创建补救单"
        :loading="acting"
        :block-reason="remediationSubmitBlockReason"
        @cancel="remediationModal.visible = false"
        @ok="submitRemediationModal"
      />
    </a-modal>

    <a-modal
      v-model:visible="tracksModal.visible"
      title="配置验证轨"
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="tracksModal.visible = false"
    >
      <p class="tracks-modal-hint">
        为本环境勾选额外的质量检查（功能、压测、安全等）。标成「必选」的项通过或跳过后，才能点「通过并推进」进入下一环境。当前为手工确认结果，不会自动跑压测任务。
      </p>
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
      <ModalSubmitFooter
        ok-text="保存"
        :loading="acting"
        @cancel="tracksModal.visible = false"
        @ok="saveTracksModal"
      />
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
      title="开执行"
      :footer="false"
      unmount-on-close
    >
      <p class="tracks-modal-hint">
        把已绑定制品真正发到本环境。日常发一个服务选「单服务」；多个服务要一起灰度/蓝绿时选「全链路」。
      </p>
      <a-form :model="execModal" layout="vertical">
        <a-alert
          v-if="execModal.needs_force"
          type="warning"
          class="exec-force-alert"
          :show-icon="true"
        >
          本环境已有进行中的发布会话。强制重开会废弃旧会话并新建；制品绑定与基线保留。
          建议勾选「同时取消旧会话」，避免旧会话继续占用。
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
            强制重开（废弃当前发布会话）
          </a-checkbox>
        </a-form-item>
        <a-form-item v-if="execModal.needs_force && execModal.force">
          <a-checkbox v-model="execModal.cancel_abandoned">
            同时取消旧发布会话（推荐）
          </a-checkbox>
        </a-form-item>
        <a-form-item label="执行模式" required :tooltip="FIELD_TIPS.execMode">
          <a-radio-group v-model="execModal.execution_mode" type="button">
            <a-radio value="single">单服务</a-radio>
            <a-radio value="full_link">全链路</a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item
          v-if="execModal.execution_mode === 'single'"
          label="服务"
          required
          tooltip="只发这一个成员服务到本环境。"
        >
          <a-select v-model="execModal.service_id" placeholder="选择服务" allow-search>
            <a-option
              v-for="m in detail?.members || []"
              :key="m.service_id"
              :value="m.service_id"
              :label="serviceLabel(m.service_id)"
            />
          </a-select>
        </a-form-item>
        <a-form-item label="会话类型" required :tooltip="FIELD_TIPS.sessionType">
          <a-select v-model="execModal.session_type" placeholder="选择会话类型">
            <a-option
              v-for="opt in sessionTypeOptions"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
        </a-form-item>
        <a-form-item
          v-if="execModal.execution_mode === 'full_link'"
          label="共用泳道 ID"
          required
          :tooltip="FIELD_TIPS.laneId"
        >
          <a-input
            v-model="execModal.lane_id"
            placeholder="各成员部署单元须在同一泳道"
            allow-clear
          />
        </a-form-item>
        <a-form-item
          v-if="execModal.execution_mode === 'full_link'"
          label="入口服务"
          :tooltip="FIELD_TIPS.entryService"
        >
          <a-select
            v-model="execModal.entry_service_id"
            placeholder="默认第一个绑定服务"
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
        ok-text="开执行"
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
        ok-text="触发晋升"
        :disabled="!promoteModal.template_id && !defaultPromoteTemplateId"
        :block-reason="
          promoteModal.template_id || defaultPromoteTemplateId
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
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconMoreVertical, IconQuestionCircle, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import HelpTip from '@/components/HelpTip.vue'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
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
  applicationReleaseStageStatusColor,
  applicationReleaseStageStatusLabel,
  applicationReleaseStatusColor,
  applicationReleaseStatusLabel,
  applicationReleaseTrackKeyLabel,
  applicationReleaseTrackStatusColor,
  applicationReleaseTrackStatusLabel,
  APPRELEASE_REASON_NO_AVAILABLE_ARTIFACT,
  ensureApplicationReleaseCatalog,
  getApiExceptionPayload,
} from '@/utils/applicationRelease'
import {
  RELEASE_SESSION_TYPE_OPTIONS,
  ensureReleaseSessionCatalog,
} from '@/utils/releaseSession'
import { releaseSessionDetailRoute } from '@/utils/releaseSessionRoutes'
import { artifactSelectLabel, shortDigestHex } from '@/utils/artifact'

const route = useRoute()
const router = useRouter()
const authzStore = useAuthzStore()
const { goBack } = useFootprintBack({ name: 'ApplicationReleaseList' })

/** 用户可见术语说明：与按钮文案对齐，避免「选版本/记现状」与「绑定制品/采基线」两套说法。 */
const FIELD_TIPS = {
  pathProfile:
    '标准：按空间主轴走完整环境链。热修：缩短环境站、须填事故原因；不豁免生产质量门。',
  changeKind: '审计与过滤用：代码 / 纯配置 / 混合。纯配置启动前通常须填配置发布号。',
  focusEnv: '发版单当前正在推进的环境。请先在该环境做完绑定、基线与执行，再「通过并推进」。',
  focusTag: '「焦点」= 发版单当前正在发的环境；非焦点环境多为只读回顾或已完成。',
  application: '本单主要关联的应用；跨应用发版时成员服务可能来自多个应用。',
  members: '本次要一起发版的服务列表。启动后不可再改成员；操作在下方「成员服务进度」按行进行。',
  remark: '可选说明；热修未填事故单号时，备注也可作为原因审计依据。',
  admission:
    '部分环境要求审批通过后才能「开执行」。待审时可在本页点「准入通过」，或去右上角「准入待办」。',
  artifact: '制品 = 要发布的构建版本。在服务行点「绑定制品 / 换制品」选定。',
  baseline: '基线 = 发版前线上版本快照。点「采基线」记下现状，出问题可按基线回退。',
  execution: '执行 = 真正把新版本推到环境的发布会话。点「开执行」进入；已开则可「看会话」。',
  pipeline: '该服务在本环境的迷你进度：制品 → 基线 → 执行 → 门禁。',
  gate: '质量门禁结果。被拦截时需先处理门禁，再继续开执行或推进。',
  execMode:
    '单服务：只发某一个服务。全链路：多个服务共用泳道一起发（金丝雀/灰度/蓝绿）。',
  sessionType: '发布策略类型。日常直发选 direct；需要灰度/金丝雀/蓝绿时再选对应类型。',
  laneId: '全链路时各服务 DeployUnit 必须落在同一泳道。可从部署单元详情复制泳道 ID。',
  entryService: '全链路入口服务（流量先进来的那个）。不选则默认第一个已绑定服务。',
  promote:
    '把当前环境制品推到下一环境可用（跑晋升流水线）。不等于「通过并推进」；通过是环境验收完毕后换焦点。',
  remediation: '按本环境基线把服务回退到发版前版本。用于验证失败或线上异常止血。',
  verify: '标记本环境部署结果已人工确认。验证后通常还需观察，再点「通过并推进」。',
  pass: '本环境验收通过，焦点进入下一环境（若有）。必选验证轨与观察窗未完成时会禁用。',
  retreat: '回到更早的环境重走。会清空目标及之后的执行面，基线保留，便于重新测再发。',
}

/** 阶段按钮旁悬停说明（与按钮文案对齐）。 */
const STAGE_ACTION_TIPS = {
  request_admission: '向审批人发起本环境准入申请。通过后才能开执行。',
  admit: '批准本环境可以开始发布。创建人通常不可自批。',
  reject: '驳回准入；需重新申请或调整后再发。',
  promote: '触发制品晋升流水线，让下一环境有可用版本可选。',
  open: '打开发布会话，把已绑定制品真正发到本环境。',
  open_full_link: '一次打开多服务共用泳道的全链路发布（金丝雀/灰度/蓝绿）。',
  verify: '确认本环境部署与检查已完成，进入验证态。',
  pass: '本环境通过，推进到路径上的下一环境。',
  remediation: '按基线回滚本环境已发服务。',
  retreat_pick: '焦点回到更早环境，便于出问题后重走测试再部署。',
}

const loading = ref(false)
const acting = ref(false)
const detail = ref(null)
const executions = ref([])
const admissions = ref([])
const remediation = ref(null)
const envNameMap = ref(new Map())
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
  session_type: 'direct',
  lane_id: '',
  entry_service_id: '',
  needs_force: false,
  force: false,
  cancel_abandoned: true,
  abandoned_program_id: '',
  abandoned_session_id: '',
})

const tracksModal = reactive({
  visible: false,
  stage_key: '',
  selectedKeys: [],
  requiredKeys: [],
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

const memberLabels = computed(() =>
  (detail.value?.members || []).map((m) => memberDisplayName(m)),
)

const memberDisplayName = (m) => {
  if (!m) return '-'
  const svc = serviceLabel(m.service_id)
  const appId = m.application_id
  if (!appId) return svc
  const app = appNameMap.value.get(appId) || shortId(appId)
  return `${app} / ${svc}`
}

/** 阶段级汇总：制品/基线/执行覆盖人数 */
const stageProgress = (stage) => {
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
  let executing = 0
  for (const m of members) {
    const b = bindings.find((x) => x.service_id === m.service_id)
    if (
      sessionIdForService(b, stage) ||
      (stage?.execution_ref?.release_program_id && boundIds.has(m.service_id))
    ) {
      executing += 1
    }
  }
  return {
    total,
    bound: boundIds.size,
    baselined: baselinedIds.size,
    executing,
  }
}

/** 该成员是否已单独采过基线（有 snap 记录即算已采）。 */
const isBaselineMemberCaptured = (m) => {
  if (!m?.service_id) return false
  return true
}

/** 按成员拼出本阶段每服务状态行（制品 / 基线 / 执行 / 门禁） */
const stageServiceRows = (stage) => {
  const members = detail.value?.members || []
  const bindings = stage?.bindings || []
  const baselineBySvc = new Map(
    (stage?.baseline?.members || []).map((m) => [m.service_id, m]),
  )
  const gateBySvc = new Map(
    (stage?.gate_snapshot?.items || []).map((g) => [g.service_id, g]),
  )
  const remBySvc = new Map(
    (remediation.value?.stage_key === stage?.stage_key
      ? remediation.value?.members || []
      : []
    ).map((m) => [m.service_id, m]),
  )
  const inProgram = !!stage?.execution_ref?.release_program_id

  return members.map((m) => {
    const binding = bindings.find((b) => b.service_id === m.service_id)
    const artifactId = binding?.artifact_id || ''
    const sessionId = sessionIdForService(binding, stage)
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
    } else if (rem && rem.status && rem.status !== 'pending') {
      gateLabel = `补救·${rem.status}`
      gateColor = rem.status === 'done' || rem.status === 'completed' ? 'green' : 'orangered'
    }

    const bound = !!artifactId
    const executing = !!(sessionId || (inProgram && bound))
    const steps = [
      { key: 'artifact', short: '制品', label: '绑定制品', done: bound },
      { key: 'baseline', short: '基线', label: '采集基线', done: baselineOk },
      { key: 'exec', short: '执行', label: '开执行', done: executing },
      {
        key: 'gate',
        short: '门禁',
        label: '质量门禁',
        done: !!(gate?.passed) || stage?.status === 'passed' || stage?.status === 'verified',
        failed: gateBlocked,
      },
    ]
    let currentIdx = steps.findIndex((s) => !s.done && !s.failed)
    if (currentIdx < 0) currentIdx = steps.length - 1
    const pipeline = steps.map((s, i) => ({
      ...s,
      state: s.failed ? 'failed' : s.done ? 'done' : i === currentIdx ? 'todo' : 'pending',
      current: i === currentIdx && !s.done && !s.failed,
    }))

    let nextHint = '本环境已齐'
    if (!bound) nextHint = '本行可点「绑定制品」'
    else if (!baselineOk) nextHint = '本行可点「采基线」'
    else if (!executing) nextHint = '本行可点「开执行」'
    else if (gateBlocked) nextHint = '门禁阻断，需处理'
    else if (stage?.status === 'releasing') nextHint = '执行中，可用阶段「验证」'
    else if (stage?.status === 'verified') nextHint = '已验证，可用阶段「通过并推进」'
    else if (stage?.status === 'passed') nextHint = '本环境已通过'

    return {
      service_id: m.service_id,
      application_id: m.application_id,
      role: m.role,
      display_name: memberDisplayName(m),
      artifact_id: artifactId,
      session_id: sessionId,
      in_program: inProgram && bound,
      baseline_ok: baselineOk,
      baseline_tag:
        baseline?.artifact_tag ||
        baseline?.workload_artifact_tag ||
        (baseline?.artifact_id ? shortId(baseline.artifact_id) : ''),
      gate_label: gateLabel,
      gate_color: gateColor,
      gate_blocked: gateBlocked,
      pipeline,
      next_hint: nextHint,
    }
  })
}

const canBindServiceRow = (stage, row) => {
  if (!row?.service_id) return false
  return !stageInactiveReason(stage)
}

const canBaselineServiceRow = (stage, row) => {
  if (stageInactiveReason(stage)) return false
  return !!row?.service_id
}

const serviceRowBaselineBlock = (stage, _row) => stageInactiveReason(stage) || ''

/** 服务行操作：≤3 直出，超出进「更多」；均为单服务动作。 */
const serviceRowActionPlan = (stage, row) => {
  const actions = []
  if (canBindServiceRow(stage, row)) {
    actions.push({
      key: 'bind',
      label: row.artifact_id ? '换制品' : '绑定制品',
      blockReason: stageInactiveReason(stage),
      run: () => openBindArtifactModal(stage, row.service_id),
    })
  }
  if (canBaselineServiceRow(stage, row)) {
    actions.push({
      key: 'baseline',
      label: row.baseline_ok ? '刷新基线' : '采基线',
      blockReason: serviceRowBaselineBlock(stage, row),
      run: () => doCaptureBaseline(stage, row.service_id),
    })
  }
  if (canOpenServiceExecution(stage, row)) {
    actions.push({
      key: 'open',
      label: '开执行',
      blockReason: stageOpBlockReason(stage, 'open'),
      run: () => openExecModal(stage, row.service_id),
    })
  } else if (row.session_id) {
    actions.push({
      key: 'session',
      label: '看会话',
      blockReason: '',
      run: () => router.push(releaseSessionDetailRoute(row.session_id)),
    })
  }
  if (actions.length <= 3) {
    return { primary: actions, more: [] }
  }
  return { primary: actions.slice(0, 3), more: actions.slice(3) }
}

const hasServiceRowOps = (stage, row) => serviceRowActionPlan(stage, row).primary.length > 0

const canOpenServiceExecution = (stage, row) => {
  if (stageInactiveReason(stage)) return false
  if (!row?.artifact_id) return false
  if (row.session_id) return false
  if (stage.admission === 'pending' || stage.admission === 'failed') return false
  return stage.status === 'ready' || stage.status === 'pending' || stage.status === 'releasing'
}

const FULL_LINK_SESSION_TYPES = new Set(['canary', 'gray', 'blue_green'])

const sessionTypeOptions = computed(() => {
  const all = RELEASE_SESSION_TYPE_OPTIONS || []
  if (execModal.execution_mode === 'full_link') {
    return all.filter((o) => FULL_LINK_SESSION_TYPES.has(o.value))
  }
  return all
})

const execBlockReason = computed(() => {
  if (execModal.needs_force && !execModal.force) {
    return '本阶段已有执行面：请勾选「强制重开」，或先打回 / 办结后再开'
  }
  if (execModal.execution_mode === 'single') {
    if (!execModal.service_id) return '请选择服务'
    return ''
  }
  if (!execModal.session_type || !FULL_LINK_SESSION_TYPES.has(execModal.session_type)) {
    return '全链路需 canary / gray / blue_green'
  }
  if (!execModal.lane_id?.trim()) return '请填写共用泳道 ID'
  const bound = (detail.value?.stages || []).find((s) => s.stage_key === execModal.stage_key)
  if ((bound?.bindings || []).length < 2) return '全链路至少需要 2 个已绑定服务'
  return ''
})

const stageHasOpenExecution = (stage) => {
  if (!stage) return false
  if (stage.status !== 'releasing' && stage.status !== 'rolling_back') return false
  return !!(
    stage.execution_ref?.release_session_id || stage.execution_ref?.release_program_id
  )
}

const shortId = (id) => (id ? String(id).slice(0, 8) : '-')
const envLabel = (id) => envNameMap.value.get(id) || shortId(id)
const serviceLabel = (id) => serviceNameMap.value.get(id) || shortId(id)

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
  return names.length ? `将同时重置下游：${names.join('、')}。` : ''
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
    detail.value = await API.mdeploy.ApplicationReleaseRetreat(
      detail.value.id,
      target.stage_key,
      {},
    )
    retreatModal.visible = false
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

const openTracksModal = (stage) => {
  tracksModal.stage_key = stage.stage_key
  tracksModal.selectedKeys = (stage.tracks || []).map((t) => t.track_key)
  tracksModal.requiredKeys = (stage.tracks || [])
    .filter((t) => t.required)
    .map((t) => t.track_key)
  tracksModal.visible = true
}

const saveTracksModal = () =>
  withAct(async () => {
    const selected = new Set(tracksModal.selectedKeys || [])
    const required = new Set(
      (tracksModal.requiredKeys || []).filter((k) => selected.has(k)),
    )
    const prevByKey = new Map(
      (
        (detail.value?.stages || []).find(
          (s) => s.stage_key === tracksModal.stage_key,
        )?.tracks || []
      ).map((t) => [t.track_key, t]),
    )
    const tracks = [...selected].map((key) => {
      const prev = prevByKey.get(key)
      return {
        track_key: key,
        required: required.has(key),
        label: prev?.label || '',
        note: prev?.note || '',
      }
    })
    detail.value = await API.mdeploy.ApplicationReleaseSetTracks(
      detail.value.id,
      tracksModal.stage_key,
      { tracks },
    )
    tracksModal.visible = false
    Message.success('验证轨已保存')
  })

const decideTrack = (stage, track, status) => {
  const label =
    track.label || applicationReleaseTrackKeyLabel(track.track_key)
  const statusText =
    status === 'passed' ? '通过' : status === 'skipped' ? '跳过' : '失败'
  Modal.confirm({
    title: `标记验证轨「${label}」为${statusText}？`,
    content:
      status === 'failed'
        ? '失败不会自动打回阶段；请按需打回或重新决裁。'
        : '决裁后可影响「通过并推进」门禁。',
    onOk: () =>
      withAct(async () => {
        detail.value = await API.mdeploy.ApplicationReleaseDecideTrack(
          detail.value.id,
          stage.stage_key,
          track.track_key,
          { status },
        )
        Message.success(`已标记 ${label}：${statusText}`)
      }),
  })
}

/** 非焦点 / 草稿时整行操作替换为说明（阶段操作仅焦点可做）。 */
const stageInactiveReason = (stage) => {
  const st = detail.value?.status
  if (st === 'draft') return '草稿阶段：请先点右上角「启动发版」'
  if (st === 'completed' || st === 'aborted' || st === 'failed') {
    return '发版单已结束，阶段操作已锁定'
  }
  if (st !== 'in_progress') return '当前状态不可操作阶段'
  if (stage?.stage_key !== detail.value?.current_stage_key) {
    return '仅可操作带「焦点」标签的环境；回退请到焦点阶段使用「阶段回退」'
  }
  return ''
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
    case 'open_full_link':
      if (!bindings.length) return '请先在服务行绑定制品'
      if (stage.admission === 'pending') return '准入审批通过后才能开执行'
      if (stage.admission === 'failed') return '准入已驳回，请重新申请或调整'
      if (op === 'open_full_link' && (detail.value?.members || []).length < 2) {
        return '全链路至少需要 2 个成员服务'
      }
      return ''
    case 'baseline':
      if (!bindings.length) return '请先绑定至少一个服务的制品'
      return ''
    case 'verify':
      if (stage.status !== 'releasing' && !stage.execution_ref?.release_session_id && !stage.execution_ref?.release_program_id) {
        return '请先在服务行「开执行」后再验证'
      }
      return ''
    case 'pass':
      return passBlockReason(stage) || ''
    case 'remediation':
      if (!stage.baseline?.captured_at) return '请先在服务行采集基线，再开补救回滚'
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
      if ((detail.value?.members || []).length >= 2) {
        push({ op: 'open_full_link', label: '开全链路', type: 'outline' })
      }
      push({ op: 'promote', label: '晋升制品' })
      break
    case 'releasing':
      push({ op: 'verify', label: '验证', type: 'primary' })
      if (stageHasOpenExecution(stage)) {
        push({
          op: 'open',
          label: '强制重开',
          tip: '本环境已有发布会话时，废弃旧会话并新建。制品绑定与基线保留。',
        })
      }
      push({ op: 'promote', label: '晋升制品' })
      if (stage.baseline?.captured_at) {
        push({ op: 'remediation', label: '补救回滚', status: 'warning' })
      }
      break
    case 'verified':
      push({ op: 'pass', label: '通过并推进', type: 'primary' })
      push({ op: 'promote', label: '晋升制品' })
      if (stage.baseline?.captured_at) {
        push({ op: 'remediation', label: '补救回滚', status: 'warning' })
      }
      break
    case 'failed':
      if (stage.baseline?.captured_at) {
        push({ op: 'remediation', label: '补救回滚', status: 'warning', type: 'primary' })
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
      return openExecModal(stage)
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

const nextStepGuide = computed(() => {
  const d = detail.value
  if (!d) return null
  if (d.status === 'draft') {
    return {
      title: '先启动发版',
      desc: '草稿只记下「发哪些服务、走哪些环境」。启动后才能选版本并真正发布。',
      steps: [
        '核对成员服务与环境路径（不对可点「编辑草稿」）',
        '点右上角「启动发版」',
        '在带「焦点」的环境里：绑定制品 → 采基线 →（如需）准入 → 开执行',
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
          '全部选好后，再「采基线」并「开执行」',
        ],
        hint: '选版本入口在服务行，不在环境标题旁',
        cta: { kind: 'focus_services', label: '去绑定制品' },
      }
    }
    if (!stage.baseline?.captured_at) {
      return {
        title: `为「${env}」采基线（记下发版前线上版本）`,
        desc: '发布前先保存当前线上版本。万一新版本有问题，可以按这份记录回退。',
        steps: [
          '在已绑定制品的服务行点「采基线」',
          '完成后点「开执行」，开始把新版本发到该环境',
        ],
        hint: '',
        cta: { kind: 'focus_services', label: '去采基线' },
      }
    }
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
      return {
        title: `开始把服务发到「${env}」`,
        desc: '版本与基线已就绪。点「开执行」进入发布流程；可只发某一个服务，也可一次发全部。',
        steps: [
          '在服务行或阶段操作里点「开执行」',
          '在打开发布页完成部署与检查',
          '确认没问题后回到本页，点「验证」→「通过并推进」',
        ],
        hint: '',
        cta: {
          kind: 'stage_op',
          op: 'open',
          label: '开执行',
          needsWrite: true,
          blockReason: stageOpBlockReason(stage, 'open'),
        },
      }
    }
    if (stage.status === 'releasing') {
      return {
        title: `确认「${env}」发布结果`,
        desc: '发布流程已打开。请确认服务在该环境运行正常，再在本页标记验证。',
        steps: [
          '到已打开的发布页（看会话）完成检查',
          '回本页点「验证」',
          '观察一段时间后点「通过并推进」，进入下一环境（如有）',
        ],
        hint: '',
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
      const soak = passBlockReason(stage)
      return {
        title: `通过「${env}」，继续往后发`,
        desc: soak || '本环境已验证通过。点「通过并推进」后，会自动进入下一个环境（如果有）。',
        steps: soak
          ? [soak, '条件满足后点「通过并推进」']
          : ['点「通过并推进」，推进到下一环境或准备结束发版'],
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
      return {
        title: '本环境已发完',
        desc: '若还有下一个环境，请到带「焦点」的环境继续绑定制品并发布；全部环境完成后可点「关单」。',
        steps: [],
        hint: '',
        cta: null,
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
    return {
      title: '本单已结束',
      desc: '可以回看各环境的发布记录。若要再发一版，请新建发版单。',
      steps: [],
      hint: '',
      cta: { kind: 'list_create', label: '返回发版单列表' },
    }
  }
  return null
})

const runNextStepCta = () => {
  const cta = nextStepGuide.value?.cta
  if (!cta) return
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
    case 'admission_list':
      return router.push({ name: 'ApplicationReleaseApprovalList' })
    case 'list_create':
      return router.push({ name: 'ApplicationReleaseList' })
    case 'stage_op': {
      const d = detail.value
      const stage = (d?.stages || []).find((s) => s.stage_key === d?.current_stage_key)
      if (!stage) return undefined
      return runStageOp(stage, cta.op)
    }
    default:
      return undefined
  }
}


const passBlockReason = (stage) => {
  if (!stage) return '无效阶段'
  const pendingRequired = (stage.tracks || []).filter(
    (t) =>
      t.required &&
      t.status !== 'passed' &&
      t.status !== 'skipped',
  )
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
  return ''
}

const loadNameMaps = async (rel) => {
  try {
    const envResp = await API.cmdb.EnvironmentList({ page_number: 1, page_size: 500 })
    const emap = new Map()
    for (const e of envResp?.items || []) {
      emap.set(e.id, e.display_name || e.name || e.id)
    }
    envNameMap.value = emap
  } catch {
    /* ignore */
  }

  const appIds = new Set()
  if (rel?.application_id) appIds.add(rel.application_id)
  for (const m of rel?.members || []) {
    if (m?.application_id) appIds.add(m.application_id)
  }
  if (!appIds.size) {
    appLabel.value = '-'
    serviceNameMap.value = new Map()
    appNameMap.value = new Map()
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
}

const loadRemediation = async (rel) => {
  remediation.value = null
  const rid = (rel?.stages || [])
    .map((s) => s.execution_ref?.remediation_id)
    .find(Boolean)
  if (!rid) return
  try {
    remediation.value = await API.mdeploy.ApplicationReleaseRemediationDetail(rid)
  } catch {
    /* ignore */
  }
}

const applyRelease = (data) => {
  detail.value = data
  if (Array.isArray(data?.executions)) {
    executions.value = data.executions
  }
  if (Array.isArray(data?.admissions)) {
    admissions.value = data.admissions
  }
}

const loadDetail = async () => {
  const id = route.params.id
  if (!id) return
  loading.value = true
  try {
    const data = await API.mdeploy.ApplicationReleaseDetail(id)
    applyRelease(data)
    await Promise.all([loadNameMaps(data), loadRemediation(data)])
  } catch (e) {
    detail.value = null
    executions.value = []
    admissions.value = []
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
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

const doStart = () =>
  withAct(async () => {
    if (startBlockReason.value) {
      Message.warning(startBlockReason.value)
      return
    }
    detail.value = await API.mdeploy.ApplicationReleaseStart(detail.value.id)
    Message.success('已启动，请在焦点环境绑定制品')
    await loadRemediation(detail.value)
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
      detail.value = await API.mdeploy.ApplicationReleaseBindArtifacts(
        detail.value.id,
        bindModal.stage_key,
        {
          service_id: sid,
          bindings: [{ service_id: sid, artifact_id: artifactId }],
        },
        { skipErrorMessage: true },
      )
      bindModal.visible = false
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
    detail.value = await API.mdeploy.ApplicationReleaseCaptureBaseline(
      detail.value.id,
      stage.stage_key,
      {
        service_id: sid || undefined,
        force_refresh: !!(sid ? row?.baseline_ok : stage.baseline?.captured_at),
      },
    )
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
    return '空间未开启 allow_auto_batch_remediation'
  }
  const blocked = []
  for (const m of detail.value?.members || []) {
    const c = memberCriticalityMap.value.get(m.service_id) || 'medium'
    if (c === 'high' || c === 'critical') {
      blocked.push(`${serviceLabel(m.service_id)}(${c})`)
    }
  }
  if (blocked.length) {
    return `含高危服务：${blocked.join('、')}，请用人工逐服务`
  }
  return ''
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
    if (!promoteModal.template_id && !defaultPromoteTemplateId.value) {
      Message.warning('请选择晋升模板，或先在空间设置中配置默认制品晋升模板')
      return
    }
    const payload = {
      target_stage_key: promoteModal.target_stage_key || undefined,
    }
    if (promoteModal.template_id) {
      payload.template_id = promoteModal.template_id
    }
    const data = await API.mdeploy.ApplicationReleaseRequestPromote(
      detail.value.id,
      promoteModal.stage_key,
      payload,
    )
    applyRelease(data)
    promoteModal.visible = false
    Message.success('晋升流水线已触发')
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
  execModal.session_type = preferFullLink ? 'canary' : 'direct'
  execModal.lane_id = ''
  execModal.entry_service_id = prefer
  execModal.needs_force = stageHasOpenExecution(stage)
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
            session_type: execModal.session_type,
            lane_id: execModal.lane_id.trim(),
            entry_service_id: execModal.entry_service_id || undefined,
            force: forced ? true : undefined,
            cancel_abandoned: cancelAbandoned || undefined,
          }
        : {
            execution_mode: 'single',
            session_type: execModal.session_type || 'direct',
            service_id: execModal.service_id,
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
    detail.value = await API.mdeploy.ApplicationReleaseAdvance(
      detail.value.id,
      stage.stage_key,
      { mark_passed: false },
    )
    Message.success('已标记验证')
  })

const doAdvance = (stage) => {
  const block = passBlockReason(stage)
  if (block) {
    Message.warning(block)
    return
  }
  Modal.confirm({
    title: '标记阶段通过？',
    content: `将 ${envLabel(stage.environment_id)} 标记为已通过并推进到下一环境。`,
    onOk: () =>
      withAct(async () => {
        detail.value = await API.mdeploy.ApplicationReleaseAdvance(
          detail.value.id,
          stage.stage_key,
          { mark_passed: true },
        )
        Message.success('阶段已通过')
      }),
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
    detail.value = await API.mdeploy.ApplicationReleaseClose(detail.value.id, {
      outcome: closeModal.outcome,
    })
    closeModal.visible = false
    Message.success('已关单')
  })

const doCreateRemediation = async (stage) => {
  remediationModal.stage_key = stage.stage_key
  remediationModal.mode = 'manual'
  await loadMemberCriticalities()
  if (!allowAutoBatchRemediation.value) {
    // refresh ns extras in case space policy changed
    await loadDefaultPromoteTemplateId()
  }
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
      rem?.mode === 'auto_batch' ? '自动批量补救已执行' : '补救单已创建',
    )
  })
}

const doRollbackMember = (member) =>
  withAct(async () => {
    remediation.value = await API.mdeploy.ApplicationReleaseRollbackMember(
      remediation.value.id,
      member.service_id,
    )
    Message.success('已触发成员回滚')
  })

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

onMounted(async () => {
  await Promise.all([ensureApplicationReleaseCatalog(), ensureReleaseSessionCatalog()])
  await loadDetail()
})
</script>

<style scoped>
.detail-spin {
  width: 100%;
}
.meta-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.release-next-banner {
  margin: 0 0 16px;
  border-radius: 0;
}
.release-next-banner :deep(.arco-alert-body) {
  flex: 1;
  min-width: 0;
}
.release-next-banner-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.release-next-banner-kicker {
  font-size: 12px;
  color: var(--color-text-3);
  letter-spacing: 0.02em;
}
.release-next-banner-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}
.release-next-banner-desc {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.55;
}
.release-next-banner-steps {
  margin: 2px 0 0;
  padding-left: 18px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.55;
}
.release-next-banner-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.release-next-banner-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 6px;
}
.release-next-banner-block {
  font-size: 12px;
  color: rgb(var(--warning-6));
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
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}
.stage-tracks-title-row {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.stage-tracks-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}
.stage-tracks-empty {
  font-size: 12px;
  line-height: 1.5;
}
.stage-track-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.stage-track-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}
.stage-track-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.stage-track-name {
  font-size: 13px;
  color: var(--color-text-1);
}
.stage-track-note {
  font-size: 12px;
}
.tracks-modal-hint {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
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
.stage-service-table .col-pipeline {
  min-width: 200px;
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
.svc-pipeline {
  display: flex;
  align-items: flex-start;
  gap: 0;
}
.svc-pipe-step {
  position: relative;
  display: inline-flex;
  flex-direction: column;
  align-items: center;
  width: 44px;
  color: var(--color-text-4);
}
.svc-pipe-dot {
  width: 8px;
  height: 8px;
  border-radius: 0;
  background: var(--color-border-3);
  border: 1px solid var(--color-border-3);
}
.svc-pipe-label {
  margin-top: 4px;
  font-size: 11px;
  line-height: 1.2;
  white-space: nowrap;
}
.svc-pipe-line {
  position: absolute;
  top: 3px;
  left: calc(50% + 6px);
  width: 32px;
  height: 1px;
  background: var(--color-border-3);
}
.svc-pipe-step.is-done {
  color: rgb(var(--success-6));
}
.svc-pipe-step.is-done .svc-pipe-dot {
  background: rgb(var(--success-6));
  border-color: rgb(var(--success-6));
}
.svc-pipe-step.is-done .svc-pipe-line {
  background: rgba(var(--success-6), 0.45);
}
.svc-pipe-step.is-current {
  color: rgb(var(--primary-6));
}
.svc-pipe-step.is-current .svc-pipe-dot {
  background: #fff;
  border-color: rgb(var(--primary-6));
  box-shadow: 0 0 0 2px rgba(var(--primary-6), 0.18);
}
.svc-pipe-step.is-failed {
  color: rgb(var(--danger-6));
}
.svc-pipe-step.is-failed .svc-pipe-dot {
  background: rgb(var(--danger-6));
  border-color: rgb(var(--danger-6));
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
  .stage-service-table .col-pipeline {
    min-width: 180px;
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
