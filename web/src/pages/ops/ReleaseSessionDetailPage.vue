<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="session">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ sessionTitle }}</h1>
              <a-tag size="medium" :color="releaseSessionStatusColor(session.status)">
                {{ releaseSessionStatusLabel(session.status) }}
              </a-tag>
              <a-tag size="medium" color="arcoblue">{{ releaseSessionTypeLabel(session.session_type) }}</a-tag>
            </div>
            <p class="detail-hero-desc detail-hero-meta">
              <span>{{ sessionDesc }}</span>
              <span class="meta-sep">·</span>
              <router-link
                v-if="serviceAppId(session.service_id)"
                class="primary-link"
                :to="{
                  name: 'AppServiceDetail',
                  params: { id: serviceAppId(session.service_id), serviceId: session.service_id },
                }"
              >
                {{ serviceLabel(session.service_id) }}
              </router-link>
              <span v-else>{{ serviceLabel(session.service_id) }}</span>
              <span class="meta-sep">·</span>
              <span>{{ environmentLabel(session.environment_id) }}</span>
              <span v-if="session.artifact_tag" class="meta-sep">· 制品 {{ session.artifact_tag }}</span>
              <template v-if="session.application_release_id">
                <span class="meta-sep">·</span>
                <router-link
                  class="primary-link"
                  :to="{
                    name: 'ApplicationReleaseDetail',
                    params: { id: session.application_release_id },
                  }"
                >
                  发版单
                </router-link>
              </template>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button @click="askAssistant">
              <template #icon><icon-bulb /></template>
              问助手
            </a-button>
            <a-button
              v-if="session?.pipeline_task_id"
              type="outline"
              @click="goPipelineRun"
            >
              流水线运行
            </a-button>
            <a-button size="small" :loading="loading" @click="refreshSession">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <template v-if="active">
              <a-tooltip v-if="completeBlockReason" :content="completeBlockReason">
                <a-button status="success" :disabled="true">办结会话</a-button>
              </a-tooltip>
              <PermAction v-else code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-button
                    status="success"
                    :disabled="disabled"
                    :loading="acting"
                    @click="doAction('complete')"
                  >
                    办结会话
                  </a-button>
                </template>
              </PermAction>
              <PermAction code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-button
                    status="danger"
                    type="outline"
                    :disabled="disabled"
                    :loading="acting"
                    @click="doAction('fail')"
                  >
                    标记失败
                  </a-button>
                </template>
              </PermAction>
              <PermAction code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-button
                    status="danger"
                    type="outline"
                    :disabled="disabled"
                    :loading="acting"
                    @click="doAction('cancel')"
                  >
                    取消
                  </a-button>
                </template>
              </PermAction>
            </template>
          </div>
        </section>

        <div class="detail-body">
          <section class="progress-card page-panel">
            <h3 class="detail-block-title">进度概览</h3>
            <div class="detail-fields">
              <div class="detail-field">
                <div class="detail-field-label">当前进度</div>
                <div class="detail-field-value">{{ releaseSessionProgressLabel(session) }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">验证状态</div>
                <div class="detail-field-value">
                  <a-tag size="small" :color="session.progress?.verified ? 'green' : 'gold'">
                    {{ session.progress?.verified ? '已确认' : '未确认' }}
                  </a-tag>
                </div>
              </div>
              <div v-if="showPhaseHint" class="detail-field">
                <div class="detail-field-label">阶段提示</div>
                <div class="detail-field-value">
                  {{ releaseSessionPhaseHintLabel(session.progress.phase_hint) }}
                </div>
              </div>
              <div v-if="showCanaryWeight" class="detail-field">
                <div class="detail-field-label">金丝雀权重</div>
                <div class="detail-field-value">{{ session.progress?.canary_weight ?? 0 }}%</div>
              </div>
              <div v-if="session.progress?.release_tag" class="detail-field is-full">
                <div class="detail-field-label">染色 tag</div>
                <div class="detail-field-value mono release-tag-row">
                  <span>{{ session.progress.release_tag }}</span>
                  <a-button
                    v-if="laneUnits.length"
                    type="text"
                    size="mini"
                    :loading="injectPreviewLoading"
                    @click="openInjectPreview(laneUnits[0]?.id)"
                  >
                    预览注入 env
                  </a-button>
                </div>
              </div>
              <div v-if="session.progress?.gateway_tag_synced" class="detail-field">
                <div class="detail-field-label">网关染色</div>
                <div class="detail-field-value">
                  <a-tag size="small" color="green">已注入 {{ TRAFFIC_CATALOG.release_tag_header || 'x-release-tag' }}</a-tag>
                </div>
              </div>
              <div
                v-if="session.progress?.release_program_id"
                class="detail-field is-full"
              >
                <div class="detail-field-label">全链路发布</div>
                <div class="detail-field-value">
                  <router-link
                    class="primary-link"
                    :to="{
                      name: 'ReleaseProgramDetail',
                      params: { id: session.progress.release_program_id },
                    }"
                  >
                    {{ shortId(session.progress.release_program_id) }}
                  </router-link>
                  <div class="muted">入口盖标在全链路工作台，这个会话不再单独写入。</div>
                </div>
              </div>
              <div v-if="showActiveSlot" class="detail-field">
                <div class="detail-field-label">活跃槽</div>
                <div class="detail-field-value">
                  {{
                    session.progress?.active_slot_role
                      ? deployUnitSlotRoleLabel(session.progress.active_slot_role)
                      : '-'
                  }}
                </div>
              </div>
              <div v-if="showTrafficObserve" class="detail-field is-full">
                <div class="detail-field-label">网关权重</div>
                <div class="detail-field-value observe-row">
                  <span v-if="trafficObserveLoading">读取中…</span>
                  <span v-else-if="trafficObserve?.executed && observeWeightText">
                    {{ observeWeightText }}
                    <span class="observe-meta">（{{ trafficObserve.provider }} / {{ trafficObserve.route_id || '-' }}）</span>
                  </span>
                  <span v-else-if="trafficObserve && !trafficObserve.executed">
                    {{ trafficObserve.message || '仅账本，尚未下发网关' }}
                  </span>
                  <span v-else-if="trafficObserveError">{{ trafficObserveError }}</span>
                  <span v-else>—</span>
                  <router-link
                    v-if="trafficObserve?.gateway_facility_ref"
                    class="primary-link observe-gw-link"
                    :to="{
                      name: 'GatewayDetail',
                      params: { id: trafficObserve.gateway_facility_ref },
                    }"
                  >
                    网关
                  </router-link>
                  <a-button
                    type="text"
                    size="mini"
                    class="observe-refresh"
                    :loading="trafficObserveLoading"
                    @click="loadTrafficObserve"
                  >
                    <template #icon><icon-refresh /></template>
                    刷新
                  </a-button>
                </div>
              </div>
              <div v-if="showLastAction" class="detail-field">
                <div class="detail-field-label">最近动作</div>
                <div class="detail-field-value">
                  {{ releaseSessionActionLabel(session.progress.last_action) }}
                </div>
              </div>
              <div v-if="trafficOpCount > 0" class="detail-field">
                <div class="detail-field-label">流量账本</div>
                <div class="detail-field-value">
                  {{ trafficOpCount }} 次切流/调权
                  <a-button type="text" size="mini" @click="activeTab = 'timeline'">查看过程</a-button>
                </div>
              </div>
              <div v-if="unitSnapshotCount > 0 && !laneUnits.length" class="detail-field">
                <div class="detail-field-label">单元快照</div>
                <div class="detail-field-value">{{ unitSnapshotCount }} 个（办结时留存）</div>
              </div>
              <div
                v-if="session.session_type === 'gray' && session.progress?.ephemeral_gray_unit_id"
                class="detail-field is-full"
              >
                <div class="detail-field-label">临时灰度槽</div>
                <div class="detail-field-value">
                  <router-link
                    class="primary-link"
                    :to="{
                      name: 'DeployUnitDetail',
                      params: { id: session.progress.ephemeral_gray_unit_id },
                    }"
                  >
                    {{ ephemeralUnitName || shortId(session.progress.ephemeral_gray_unit_id) }}
                  </router-link>
                  <a-tag size="small" color="purple" style="margin-left: 8px">会话自动创建</a-tag>
                </div>
              </div>
              <div v-if="session.application_release_id" class="detail-field">
                <div class="detail-field-label">应用发版单</div>
                <div class="detail-field-value">
                  <router-link
                    class="primary-link"
                    :to="{
                      name: 'ApplicationReleaseDetail',
                      params: { id: session.application_release_id },
                    }"
                  >
                    {{ shortId(session.application_release_id) }}
                  </router-link>
                </div>
              </div>
              <div v-if="session.blueprint_run_id" class="detail-field">
                <div class="detail-field-label">Blueprint Run</div>
                <div class="detail-field-value">
                  <code>{{ shortId(session.blueprint_run_id) }}</code>
                </div>
              </div>
              <div v-if="session.pipeline_task_id" class="detail-field">
                <div class="detail-field-label">流水线运行</div>
                <div class="detail-field-value">
                  <a
                    class="primary-link"
                    href="javascript:;"
                    @click.prevent="goPipelineRun"
                  >
                    {{ shortId(session.pipeline_task_id) }}
                  </a>
                </div>
              </div>
              <div v-if="session.task_id" class="detail-field">
                <div class="detail-field-label">流水线步骤任务</div>
                <div class="detail-field-value">
                  <a class="primary-link" href="javascript:;" @click.prevent="goSessionTask">
                    {{ shortId(session.task_id) }}
                  </a>
                </div>
              </div>
              <div v-if="nextStepGuide" class="detail-field is-full">
                <div class="detail-field-label">下一步</div>
                <div class="detail-field-value next-step-inline">
                  <a-tag
                    size="small"
                    :color="
                      nextStepGuide.type === 'success'
                        ? 'green'
                        : nextStepGuide.type === 'error'
                          ? 'red'
                          : nextStepGuide.type === 'warning'
                            ? 'orangered'
                            : 'arcoblue'
                    "
                  >
                    {{ nextStepGuide.title }}
                  </a-tag>
                  <span class="next-step-inline-hint">{{ nextStepGuide.description }}</span>
                </div>
              </div>
              <div class="detail-field is-full">
                <div class="detail-field-label">会话 ID</div>
                <div class="detail-field-value is-muted">
                  <code>{{ session.id }}</code>
                </div>
              </div>
            </div>
          </section>

          <section v-if="sessionEndedGuide" class="session-ended-panel page-panel">
            <a-alert :type="sessionEndedGuide.type" :show-icon="true">
              <template #title>{{ sessionEndedGuide.title }}</template>
              <div class="next-step-content">
                <p v-if="sessionEndedGuide.description" class="next-step-desc">
                  {{ sessionEndedGuide.description }}
                </p>
                <div
                  v-if="
                    sessionEndedGuide.showTimelineLink ||
                    sessionEndedGuide.showPipelineLink ||
                    sessionEndedGuide.showReleaseLink ||
                    sessionEndedGuide.showUnitLink ||
                    sessionEndedGuide.showBackLink
                  "
                  class="next-step-actions"
                >
                  <a-button
                    v-if="sessionEndedGuide.showReleaseLink && session?.application_release_id"
                    type="primary"
                    size="small"
                    @click="goApplicationRelease"
                  >
                    回发版单继续验证
                  </a-button>
                  <a-button
                    v-if="sessionEndedGuide.showUnitLink && sessionEndedGuide.unitId"
                    :type="sessionEndedGuide.showReleaseLink ? 'outline' : 'primary'"
                    size="small"
                    @click="goUnitDetail(sessionEndedGuide.unitId)"
                  >
                    打开部署单元
                  </a-button>
                  <a-button
                    v-if="sessionEndedGuide.showTimelineLink"
                    :type="sessionEndedGuide.showReleaseLink || sessionEndedGuide.showUnitLink ? 'outline' : 'primary'"
                    size="small"
                    @click="activeTab = 'timeline'"
                  >
                    查看发布过程
                  </a-button>
                  <a-button
                    v-if="sessionEndedGuide.showPipelineLink && (session?.pipeline_task_id || session?.task_id)"
                    type="outline"
                    size="small"
                    @click="goSessionPipelineOrTask"
                  >
                    {{ session?.pipeline_task_id ? '查看流水线运行' : '查看流水线任务' }}
                  </a-button>
                  <a-button v-if="sessionEndedGuide.showBackLink" size="small" @click="goBack">
                    返回列表
                  </a-button>
                </div>
              </div>
            </a-alert>
          </section>

          <section v-if="pendingApproval" class="next-step-panel page-panel">
            <a-alert type="warning" :show-icon="true">
              <template #title>该操作须执行审批</template>
              <div class="next-step-content">
                <p class="next-step-desc">
                  {{
                    pendingApproval.message ||
                    '请到「执行审批」批准后，再在本页重试同一操作。批准后不会自动切流。'
                  }}
                </p>
                <div class="next-step-actions">
                  <a-button type="primary" size="small" @click="goPendingApproval">
                    去执行审批
                  </a-button>
                  <a-button size="small" @click="pendingApproval = null">知道了</a-button>
                </div>
              </div>
            </a-alert>
          </section>

          <section v-if="nextStepGuide" class="next-step-panel page-panel">
            <a-alert :type="nextStepGuide.type" :show-icon="true">
              <template #title>{{ nextStepGuide.title }}</template>
              <div class="next-step-content">
                <p class="next-step-desc">{{ nextStepGuide.description }}</p>
                <div
                  v-if="
                    nextStepGuide.primaryLabel ||
                    nextStepGuide.secondaryLabel ||
                    nextStepGuide.tertiaryLabel ||
                    nextStepGuide.quaternaryLabel
                  "
                  class="next-step-actions"
                >
                  <a-button type="primary" size="small" :loading="acting" @click="handleNextStepPrimary">
                    {{ nextStepGuide.primaryLabel }}
                  </a-button>
                  <a-button
                    v-if="nextStepGuide.secondaryLabel"
                    type="outline"
                    size="small"
                    @click="handleNextStepSecondary"
                  >
                    {{ nextStepGuide.secondaryLabel }}
                  </a-button>
                  <a-button
                    v-if="nextStepGuide.tertiaryLabel"
                    type="outline"
                    size="small"
                    status="danger"
                    :loading="acting"
                    @click="handleNextStepTertiary"
                  >
                    {{ nextStepGuide.tertiaryLabel }}
                  </a-button>
                  <a-button
                    v-if="nextStepGuide.quaternaryLabel"
                    type="text"
                    size="small"
                    :loading="acting"
                    @click="handleNextStepQuaternary"
                  >
                    {{ nextStepGuide.quaternaryLabel }}
                  </a-button>
                </div>
              </div>
            </a-alert>
          </section>

          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="timeline" :title="timelineTabTitle">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="发布过程"
                    subtitle="以流量账本与子部署为权威历史；办结后仍可读（不依赖网关 live 观测）。"
                  >
                    <template #actions>
                      <a-button :loading="loading" @click="refreshSession">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="流量操作" :value="trafficOpCount" highlight />
                      <DetailTabMetricChip label="子部署" :value="deployEventCount" />
                      <DetailTabMetricChip label="单元快照" :value="unitSnapshotCount" />
                      <DetailTabStatusPanel label="账本终态">
                        <a-tag size="small" :color="releaseSessionStatusColor(session?.status)">
                          {{ releaseSessionStatusLabel(session?.status) }}
                        </a-tag>
                        <span class="ledger-final-text">{{ ledgerFinalText }}</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <div v-if="timelineEvents.length" class="timeline-panel">
                    <a-timeline>
                      <a-timeline-item
                        v-for="ev in timelineEvents"
                        :key="ev.key"
                        :label="formatTimelineTime(ev.at)"
                      >
                        <div class="timeline-item-title">{{ ev.title }}</div>
                        <div v-if="ev.desc" class="timeline-item-desc">{{ ev.desc }}</div>
                        <a-button
                          v-if="ev.deployId"
                          type="text"
                          size="mini"
                          @click="goServiceDeployDetail(ev.deployId)"
                        >
                          查看部署记录
                        </a-button>
                      </a-timeline-item>
                    </a-timeline>
                  </div>
                  <a-empty v-else description="尚无过程记录：部署或切流后将出现在此" />
                </div>
              </a-tab-pane>
              <a-tab-pane key="units" :title="unitsTabTitle">
                <div class="detail-tab-panel units-tab-panel">
                  <div class="units-tab-head">
                    <div class="units-tab-head-main">
                      <h3 class="units-tab-title">{{ unitsPanelTitle }}</h3>
                      <p class="units-tab-desc">{{ unitsPanelDesc }}</p>
                    </div>
                    <a-button :loading="laneUnitsLoading" @click="loadLaneUnits">
                      <template #icon><icon-refresh /></template>
                      刷新
                    </a-button>
                  </div>

                  <section v-if="active && laneLevelActions.length" class="lane-actions-panel">
                    <span class="lane-actions-label">泳道级操作</span>
                    <a-space wrap :size="8">
                      <a-button
                        v-for="act in laneLevelActions"
                        :key="act"
                        type="outline"
                        :disabled="acting"
                        @click="onActionClick(act)"
                      >
                        {{ releaseSessionActionLabel(act) }}
                      </a-button>
                    </a-space>
                  </section>

                  <a-alert
                    v-if="showingSnapshotsOnly"
                    type="info"
                    style="margin-bottom: 12px"
                  >
                    当前为办结时单元快照（live 单元已释放或不存在），接流状态以快照为准。
                  </a-alert>

                  <a-spin :loading="laneUnitsLoading" class="units-spin">
                    <div v-if="displayUnits.length" class="unit-cards">
                      <article
                        v-for="unit in displayUnits"
                        :key="unit.id"
                        class="unit-card"
                        :class="{
                          'is-pre-release': isPreReleaseUnit(unit),
                          'is-active-slot': isActiveSlotUnit(unit),
                          'is-snapshot': unit._snapshotOnly,
                        }"
                      >
                        <div class="unit-card-body">
                          <div class="unit-card-top">
                            <router-link
                              v-if="!unit._snapshotOnly"
                              class="primary-link unit-card-name"
                              :to="{ name: 'DeployUnitDetail', params: { id: unit.id } }"
                            >
                              {{ unit.name }}
                            </router-link>
                            <span v-else class="unit-card-name">{{ unit.name || shortId(unit.id) }}</span>
                            <div class="unit-card-chips">
                              <span v-if="unit._snapshotOnly" class="unit-chip is-muted">快照</span>
                              <span v-if="isActiveSlotUnit(unit)" class="unit-chip is-live">接流中</span>
                              <span v-if="unit._ephemeral" class="unit-chip is-purple">临时灰度</span>
                              <span class="unit-chip">{{ deployUnitSlotRoleLabel(unit.slot_role) }}</span>
                              <span class="unit-chip is-muted">
                                {{ deployUnitReleaseShapeLabel(unit.release_shape) }}
                              </span>
                            </div>
                            <div class="unit-card-meta">
                              <span>{{ unit.platform }}/{{ unit.kind }}</span>
                              <template v-if="unit.lane_id">
                                <span class="unit-meta-dot">·</span>
                                <span class="unit-meta-lane">{{ unit.lane_id }}</span>
                              </template>
                            </div>
                          </div>

                          <div class="unit-card-metrics">
                            <div class="unit-metric">
                              <span class="unit-metric-num">{{ formatReadyReplicas(unit) }}</span>
                              <span class="unit-metric-label">就绪</span>
                            </div>
                            <div class="unit-metric">
                              <a-tag size="small" :color="deployUnitPhaseColor(unit.phase || 'pending')">
                                {{ deployUnitPhaseLabel(unit.phase || 'pending') }}
                              </a-tag>
                              <span class="unit-metric-label">运行态</span>
                            </div>
                            <div class="unit-metric">
                              <a-tag size="small" :color="deployUnitStatusColor(unit.status)">
                                {{ deployUnitStatusLabel(unit.status) }}
                              </a-tag>
                              <span class="unit-metric-label">管理态</span>
                            </div>
                          </div>

                          <div v-if="unit._snapshotOnly" class="unit-card-deploy-line">
                            <span class="unit-deploy-text is-muted">
                              快照时间 · {{ formatTimelineTime(unit._capturedAt) || '—' }}
                              <template v-if="unit.traffic_binding?.backend_ref">
                                · {{ unit.traffic_binding.backend_ref }}
                              </template>
                            </span>
                          </div>
                          <div v-else class="unit-card-deploy-line">
                            <template v-if="unitLatestDeploy(unit.id)">
                              <span class="unit-deploy-text">
                                最近部署
                                <strong>{{ deployStatusLabel(unitLatestDeploy(unit.id).status) }}</strong>
                                · {{ deployStrategyLabel(unitLatestDeploy(unit.id).strategy) }}
                              </span>
                              <p
                                v-if="deployAttentionMessage(unitLatestDeploy(unit.id))"
                                class="unit-deploy-attention"
                              >
                                {{ deployAttentionMessage(unitLatestDeploy(unit.id)) }}
                              </p>
                            </template>
                            <span v-else class="unit-deploy-text is-muted">最近部署 · 尚未发起</span>
                          </div>
                        </div>

                        <div v-if="active && !unit._snapshotOnly && unitDeployNeedsAction(unit.id)" class="unit-card-foot is-attention">
                          <a-button
                            type="primary"
                            :disabled="acting"
                            @click="handleUnitDeployAction(unit.id)"
                          >
                            {{ unitDeployActionLabel(unit.id) }}
                          </a-button>
                          <a-button type="text" class="unit-detail-link" @click="goUnitDetail(unit.id)">
                            详情
                            <icon-right />
                          </a-button>
                        </div>
                        <div v-else-if="active && !unit._snapshotOnly && (canUnitDeploy || canUnitConfig)" class="unit-card-foot">
                          <a-button
                            v-if="canUnitDeploy"
                            type="primary"
                            :disabled="acting"
                            @click="openRollForUnit(unit.id, 'deploy.roll')"
                          >
                            <template #icon><icon-launch /></template>
                            快速部署
                          </a-button>
                          <a-button
                            v-if="canUnitConfig"
                            type="outline"
                            :disabled="acting"
                            @click="openRollForUnit(unit.id, 'deploy.config_only')"
                          >
                            仅配置
                          </a-button>
                          <a-button type="text" class="unit-detail-link" @click="goUnitDetail(unit.id)">
                            详情
                            <icon-right />
                          </a-button>
                        </div>
                      </article>
                    </div>
                    <a-empty v-else :description="unitsEmptyDesc">
                      <template v-if="active && canUnitDeploy" #image>
                        <icon-apps style="font-size: 48px; color: var(--color-text-4)" />
                      </template>
                      <a-button
                        v-if="showUnitsEmptyTimelineCta"
                        type="outline"
                        size="small"
                        @click="activeTab = 'timeline'"
                      >
                        查看发布过程
                      </a-button>
                    </a-empty>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="deploys" title="部署记录">
                <div class="detail-tab-panel">
                  <div class="tab-toolbar">
                    <a-button :loading="deploysLoading" @click="loadDeploys">
                      <template #icon><icon-refresh /></template>
                      刷新
                    </a-button>
                  </div>
                  <a-spin :loading="deploysLoading" style="width: 100%">
                    <a-table
                      v-if="deployRows.length"
                      :columns="deployColumns"
                      :data="deployRows"
                      :pagination="false"
                      row-key="id"
                      size="medium"
                    >
                      <template #id="{ record }">
                        <router-link
                          class="primary-link"
                          :to="serviceDeployDetailRoute(record.id, releaseSessionQuery())"
                        >
                          <code>{{ shortDeployId(record.id) }}</code>
                        </router-link>
                      </template>
                      <template #deploy_unit_id="{ record }">
                        <router-link
                          v-if="record.deploy_unit_id && record.deploy_unit_id !== '-'"
                          class="primary-link"
                          :to="{ name: 'DeployUnitDetail', params: { id: record.deploy_unit_id } }"
                        >
                          {{ unitName(record.deploy_unit_id) }}
                        </router-link>
                        <span v-else class="is-muted">-</span>
                      </template>
                      <template #status="{ record }">
                        <a-tag size="small" :color="deployStatusColor(record.status)">
                          {{ deployStatusLabel(record.status) }}
                        </a-tag>
                      </template>
                      <template #message="{ record }">
                        <span class="deploy-message" :title="deployAttentionMessage(record) || record.message">
                          {{ deployAttentionMessage(record) || record.message || '—' }}
                        </span>
                      </template>
                      <template #strategy="{ record }">
                        {{ deployStrategyLabel(record.strategy) }}
                      </template>
                      <template #deploy_actions="{ record }">
                        <a-space :size="4">
                          <a-button type="text" size="small" @click="goServiceDeployDetail(record.id)">
                            详情
                          </a-button>
                          <a-button
                            v-if="canRetryDeploy(record)"
                            type="text"
                            size="small"
                            :loading="retryingDeployId === record.id"
                            @click="retryDeploy(record)"
                          >
                            重试
                          </a-button>
                          <a-button
                            v-if="canRedeployAfterFailure(record) && record.deploy_unit_id && canUnitDeploy"
                            type="text"
                            size="small"
                            @click="openRollForUnit(record.deploy_unit_id, 'deploy.roll')"
                          >
                            重新部署
                          </a-button>
                          <a-button
                            v-if="canSyncDeploy(record)"
                            type="text"
                            size="small"
                            @click="syncOneDeploy(record)"
                          >
                            同步
                          </a-button>
                          <a-button
                            v-if="canAdvanceDeploy(record)"
                            type="text"
                            size="small"
                            @click="advanceDeploy(record)"
                          >
                            推进
                          </a-button>
                          <a-button
                            v-if="record.pipeline_task_id"
                            type="text"
                            size="small"
                            @click="goDeployTask(record)"
                          >
                            流水线
                          </a-button>
                          <a-button
                            v-if="record.deploy_unit_id"
                            type="text"
                            size="small"
                            @click="goUnitDeployTab(record.deploy_unit_id)"
                          >
                            单元
                          </a-button>
                        </a-space>
                      </template>
                    </a-table>
                    <a-empty v-else :description="deploysEmptyDesc" />
                  </a-spin>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
    </a-spin>

    <a-modal
      v-model:visible="rollVisible"
      :title="rollModalTitle"
      unmount-on-close
      :width="pendingAction === 'deploy.config_only' ? '480px' : '520px'"
      :body-style="{ maxHeight: '56vh', overflowY: 'auto', padding: '16px 20px' }"
    >
      <QuickDeployRollPanel
        v-if="pendingAction === 'deploy.roll'"
        ref="quickDeployRef"
        v-model:deploy-unit-id="rollForm.deploy_unit_id"
        :units="laneUnits"
        :environment-name="environmentLabel(session?.environment_id)"
        :session-artifact-tag="session?.artifact_tag || ''"
        lead-text="发布会话内快速部署：选好版本后执行 rollout，并记入本会话子部署记录。"
        @register-version="onRegisterVersion"
        @submit-ready-change="onRollSubmitReadyChange"
      />
      <div
        v-if="pendingAction === 'deploy.roll' && rollForm.deploy_unit_id"
        class="inject-preview-bar"
      >
        <a-button type="text" size="small" :loading="injectPreviewLoading" @click="openInjectPreview(rollForm.deploy_unit_id)">
          预览本次 deploy 注入 env
        </a-button>
      </div>
      <div v-else-if="pendingAction === 'deploy.config_only'" class="config-roll-panel">
        <div v-if="selectedRollUnit" class="quick-deploy-unit">
          <router-link
            class="primary-link quick-deploy-unit-name"
            :to="{ name: 'DeployUnitDetail', params: { id: selectedRollUnit.id } }"
          >
            {{ selectedRollUnit.name }}
          </router-link>
          <div class="quick-deploy-unit-meta">
            {{ deployUnitSlotRoleLabel(selectedRollUnit.slot_role) }}
            · {{ deployUnitReleaseShapeLabel(selectedRollUnit.release_shape) }}
          </div>
        </div>
        <p class="config-roll-lead">仅发布配置变更，不更换制品版本。</p>
        <a-form layout="vertical">
          <a-form-item v-if="laneUnits.length > 1" label="部署单元" required>
            <a-select
              v-model="rollForm.deploy_unit_id"
              placeholder="选择部署单元"
              allow-search
              :loading="laneUnitsLoading"
            >
              <a-option v-for="u in laneUnits" :key="u.id" :value="u.id" :label="unitOptionLabel(u)" />
            </a-select>
          </a-form-item>
          <a-form-item label="配置发布号" required>
            <a-input v-model="rollForm.config_release_no" placeholder="published 组合号" />
          </a-form-item>
        </a-form>
      </div>
      <template #footer>
        <ModalSubmitFooter
          :ok-text="rollModalOkText"
          :block-reason="rollSubmitBlockReason"
          :loading="acting"
          @cancel="rollVisible = false"
          @ok="submitRoll"
        />
      </template>
    </a-modal>

    <a-modal v-model:visible="batchVisible" title="推进下一批" @ok="submitBatch">
      <a-form layout="vertical">
        <a-form-item label="部署记录" required>
          <a-select v-model="batchForm.service_deploy_id" placeholder="选择分批部署记录">
            <a-option
              v-for="d in batchCandidates"
              :key="d.id"
              :value="d.id"
              :label="`${shortId(d.id)} · ${deployStatusLabel(d.status)} · ${deployStrategyLabel(d.strategy)}`"
            />
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="switchVisible" title="切换流量" @ok="submitSwitch">
      <a-form layout="vertical">
        <a-form-item label="当前网关权重">
          <a-input
            :model-value="trafficObserveLoading ? '读取中…' : observeWeightText || trafficObserveError || '—'"
            disabled
          />
        </a-form-item>
        <a-form-item label="目标槽位" required>
          <a-select v-model="switchForm.to_slot_role">
            <a-option
              v-for="opt in switchSlotOptions"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="weightVisible" title="调整金丝雀权重" @ok="submitWeight">
      <a-form layout="vertical">
        <a-form-item v-if="observeWeightText || trafficObserveLoading" label="当前网关权重">
          <a-input
            :model-value="trafficObserveLoading ? '读取中…' : observeWeightText"
            disabled
          />
        </a-form-item>
        <a-form-item label="权重 %" required>
          <a-input-number v-model="weightForm.weight_percent" :min="0" :max="100" style="width: 100%" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="injectPreviewVisible" title="部署注入 env 预览" :footer="false" width="640px">
      <a-spin :loading="injectPreviewLoading">
        <div v-if="injectPreview?.release_tag" class="inject-preview-tag">
          release_tag：<code>{{ injectPreview.release_tag }}</code>
        </div>
        <a-table
          v-if="injectEnvRows.length"
          :data="injectEnvRows"
          :pagination="false"
          size="small"
          :scroll="{ y: 360 }"
        >
          <template #columns>
            <a-table-column title="变量" data-index="key" :width="220">
              <template #cell="{ record }">
                <code>{{ record.key }}</code>
              </template>
            </a-table-column>
            <a-table-column title="值" data-index="value">
              <template #cell="{ record }">
                <span class="mono">{{ record.value }}</span>
              </template>
            </a-table-column>
          </template>
        </a-table>
        <a-empty v-else description="无注入项（可能未绑定注册中心）" />
        <div v-if="injectEnvRows.length" class="inject-preview-actions">
          <a-button size="small" @click="copyInjectEnv">复制全部</a-button>
        </div>
      </a-spin>
    </a-modal>

    <a-modal v-model:visible="whitelistVisible" title="应用白名单" @ok="submitWhitelist">
      <a-form layout="vertical">
        <a-form-item label="用户 UID（逗号分隔）">
          <a-input v-model="whitelistForm.uids" placeholder="uid1,uid2" allow-clear />
        </a-form-item>
        <a-form-item label="账号（逗号分隔）">
          <a-input v-model="whitelistForm.accounts" placeholder="可选" allow-clear />
        </a-form-item>
        <a-form-item label="Header（name=value，逗号分隔多对）">
          <a-input v-model="whitelistForm.headers" placeholder="X-Gray-Flag=1,X-Tenant=demo" allow-clear />
        </a-form-item>
        <p class="whitelist-hint">
          客户端需携带 Header {{ TRAFFIC_CATALOG.gray_uid_header }} / {{ TRAFFIC_CATALOG.gray_account_header }}（或自定义 Header）；
          命中后打到灰度旁路，不改变 serving 权重。空名单关闭旁路。
        </p>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconApps, IconBulb, IconLaunch, IconLeft, IconRefresh, IconRight } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import PermAction from '@/components/PermAction.vue'
import QuickDeployRollPanel from '@/components/QuickDeployRollPanel.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useAssistant } from '@/composables/useAssistant'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import { executionApprovalFromAxiosError } from '@/utils/executionApproval'
import { goCurrentNamespaceExecutionApprovals } from '@/utils/namespaceNav'
import {
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabel,
  deployUnitStatusColor,
  deployUnitStatusLabel,
  ensureDeployUnitCatalog,
} from '@/utils/deployUnit'
import {
  ensureTrafficCatalog,
  formatTrafficWeights,
  trafficOpSummary,
  TRAFFIC_CATALOG,
} from '@/utils/traffic'
import {
  RELEASE_SESSION_TOOLTIP,
  ensureReleaseSessionCatalog,
  filterDirectAssociatedUnits,
  isReleaseSessionActive,
  releaseSessionActionLabel,
  releaseSessionPhaseHintLabel,
  releaseSessionProgressLabel,
  releaseSessionStatusColor,
  releaseSessionStatusLabel,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'
import {
  canAdvanceDeploy,
  canRedeployAfterFailure,
  canRetryDeploy,
  canSyncDeploy,
  deployAttentionMessage,
  isTerminalDeployStatus,
  notifyServiceDeployCreated,
  resolveReleaseSessionNextStep,
  resolveSessionEndedGuide,
} from '@/utils/releaseSessionNextStep'
import {
  deployStatusColor,
  deployStatusLabel,
  deployStrategyLabel,
  serviceDeployDetailRoute,
  shortDeployId,
} from '@/utils/serviceDeploy'

const route = useRoute()
const router = useRouter()
const sessionId = computed(() => route.params.id)
const loading = ref(false)
const acting = ref(false)
const retryingDeployId = ref('')
const deploysLoading = ref(false)
const session = ref(null)
const deployRows = ref([])
const laneUnits = ref([])
const laneUnitsLoading = ref(false)
const envNameMap = ref(new Map())
const serviceNameMap = ref(new Map())
const serviceAppMap = ref(new Map())

const rollVisible = ref(false)
const batchVisible = ref(false)
const switchVisible = ref(false)
const weightVisible = ref(false)
const whitelistVisible = ref(false)
const injectPreviewVisible = ref(false)
const injectPreviewLoading = ref(false)
const injectPreview = ref(null)
const pendingAction = ref('')
const pendingApproval = ref(null)
const quickDeployRef = ref(null)
const rollDeployBlockReason = ref('')

const rollForm = reactive({ deploy_unit_id: '', config_release_no: '' })
const batchForm = reactive({ service_deploy_id: '' })
const switchForm = reactive({ to_slot_role: 'green' })
const weightForm = reactive({ weight_percent: 10 })
const whitelistForm = reactive({ uids: '', accounts: '', headers: '' })
const trafficObserve = ref(null)
const trafficObserveLoading = ref(false)
const trafficObserveError = ref('')

const { goBack } = useFootprintBack({ name: 'ReleaseSessionList' })
const assistant = useAssistant()
const { activeTab } = useTabAnchor(['timeline', 'units', 'deploys'], { defaultTab: 'timeline' })
const active = computed(() => isReleaseSessionActive(session.value?.status))

const askAssistant = () => {
  const s = session.value
  if (!s?.id) {
    Message.warning('会话未加载')
    return
  }
  assistant.open({
    namespace: s.namespace || token.value?.namespace_name || 'default',
    surface: 'release_session',
    resource_kind: 'release_session',
    resource_id: s.id,
    hints: {
      release_session_id: s.id,
      service_id: s.service_id || '',
      environment_id: s.environment_id || '',
      artifact_id: s.artifact_id || '',
    },
    preset_prompt: '解释当前发布会话阶段与风险，并说明下一步该在页面上做什么（不代执行）',
  })
}

const UNIT_LEVEL_ACTIONS = ['deploy.roll', 'deploy.config_only']

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 10 ? `${s.slice(0, 8)}…` : s || '-'
}

const unitName = (id) => {
  const live = laneUnits.value.find((u) => u.id === id)?.name
  if (live) return live
  const snap = (session.value?.progress?.unit_snapshots || []).find((s) => s.deploy_unit_id === id)
  if (snap?.name) return snap.name
  return shortId(id)
}

const serviceLabel = (id) => serviceNameMap.value.get(id) || shortId(id)
const serviceAppId = (id) => serviceAppMap.value.get(id)
const environmentLabel = (id) => envNameMap.value.get(id) || shortId(id)

const sessionTitle = computed(() => {
  const s = session.value
  if (!s) return '发布会话'
  if (s.lane_id) return s.lane_id
  const unit = laneUnits.value[0]
  if (unit?.name) return unit.name
  return serviceLabel(s.service_id)
})

const sessionDesc = computed(() => {
  const s = session.value
  if (!s) return RELEASE_SESSION_TOOLTIP
  return releaseSessionProgressLabel(s)
})

const isDirectSession = computed(() => {
  const s = session.value
  return !s?.lane_id
})

const unitsTabTitle = computed(() => '部署单元')
const timelineTabTitle = computed(() => {
  const n = timelineEvents.value.length
  return n > 0 ? `过程 (${n})` : '过程'
})
const trafficOpCount = computed(() => {
  const ops = session.value?.traffic_ops
  if (Array.isArray(ops) && ops.length) return ops.length
  return (session.value?.progress?.traffic_op_ids || []).length
})
const deployEventCount = computed(() => {
  if (session.value?.deploys?.length) return session.value.deploys.length
  return deployRows.value.length
})
const unitSnapshotCount = computed(() => (session.value?.progress?.unit_snapshots || []).length)
const ledgerFinalText = computed(() => {
  const s = session.value
  if (!s) return '—'
  const parts = []
  if (s.session_type === 'canary') {
    parts.push(`金丝雀 ${s.progress?.canary_weight ?? 0}%`)
  }
  const role = String(s.progress?.active_slot_role || '').trim()
  if (role) {
    parts.push(`活跃槽 ${deployUnitSlotRoleLabel(role)}`)
  }
  const ops = s.traffic_ops || []
  if (ops.length) {
    const sorted = [...ops].sort((a, b) => new Date(a.create_at) - new Date(b.create_at))
    const last = sorted[sorted.length - 1]
    if (last) parts.push(`末次 ${trafficOpSummary(last)}`)
  }
  if (!parts.length && s.progress?.last_action) {
    parts.push(releaseSessionActionLabel(s.progress.last_action))
  }
  return parts.join(' · ') || '无流量账本'
})
const displayUnits = computed(() => {
  if (laneUnits.value.length) {
    return laneUnits.value.map((u) => ({ ...u, _snapshotOnly: false }))
  }
  const snaps = session.value?.progress?.unit_snapshots || []
  return snaps.map((s) => ({
    id: s.deploy_unit_id,
    name: s.name || shortId(s.deploy_unit_id),
    slot_role: s.slot_role,
    release_shape: s.release_shape,
    phase: s.phase,
    status: s.status,
    platform: '-',
    kind: '-',
    lane_id: s.lane_id,
    traffic_binding: {
      is_active: !!s.is_active,
      backend_ref: s.backend_ref,
    },
    _ephemeral: !!s.ephemeral,
    _snapshotOnly: true,
    _capturedAt: s.captured_at,
  }))
})
const showingSnapshotsOnly = computed(
  () => !laneUnits.value.length && displayUnits.value.some((u) => u._snapshotOnly),
)
const timelineEvents = computed(() => {
  const s = session.value
  if (!s) return []
  const events = []
  events.push({
    key: 'created',
    at: s.create_at,
    title: `创建 · ${releaseSessionTypeLabel(s.session_type)}`,
    desc: s.remark || s.message || '',
  })
  for (const op of s.traffic_ops || []) {
    if (!op) continue
    events.push({
      key: `top-${op.id}`,
      at: op.create_at,
      title: trafficOpSummary(op),
      desc: op.message || (op.executed ? '已下发网关' : '仅账本登记'),
    })
  }
  const deploys = (s.deploys && s.deploys.length ? s.deploys : deployRows.value) || []
  for (const d of deploys) {
    if (!d?.id) continue
    const unitLabel = unitName(d.deploy_unit_id)
    const strategy = deployStrategyLabel(d.strategy)
    const attention = deployAttentionMessage(d)
    const msg = String(d.message || '').trim()
    const descParts = [`${unitLabel} · ${strategy}`]
    if (attention) descParts.push(attention)
    else if (msg && !/awaiting|no native|no execution/i.test(msg)) descParts.push(msg)
    else if (msg) descParts.push(msg.length > 80 ? `${msg.slice(0, 80)}…` : msg)
    events.push({
      key: `dep-${d.id}`,
      at: d.create_at,
      title: `部署 · ${deployStatusLabel(d.status)} · ${unitLabel}`,
      desc: descParts.join(' · '),
      deployId: d.id,
    })
  }
  if (!isReleaseSessionActive(s.status)) {
    events.push({
      key: 'closed',
      at: s.update_at || s.create_at,
      title: releaseSessionStatusLabel(s.status),
      desc: s.message || '',
    })
  }
  return events
    .filter((e) => e.at)
    .sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime())
})
const formatTimelineTime = (at) => {
  if (!at) return ''
  try {
    const d = new Date(at)
    if (Number.isNaN(d.getTime())) return String(at)
    return d.toLocaleString()
  } catch {
    return String(at)
  }
}

const unitsPanelTitle = computed(() => {
  if (session.value?.lane_id) return `泳道 ${session.value.lane_id}`
  return '本场发布涉及的部署单元'
})

const unitsPanelDesc = computed(() => actionSectionDesc.value)

const operationalActions = computed(() =>
  (session.value?.available_actions || []).filter((act) => act !== 'complete'),
)

const nextStepGuide = computed(() =>
  resolveReleaseSessionNextStep({
    session: session.value,
    deployRows: deployRows.value,
    operationalActions: operationalActions.value,
  }),
)

const handoverUnitId = computed(() => {
  if (session.value?.deploy_unit_id) return session.value.deploy_unit_id
  const units = displayUnits.value || []
  const serving = units.find(
    (u) => u.traffic_binding?.is_active || u.slot_role === 'slot_a' || u.slot_role === 'blue',
  )
  return serving?.id || units[0]?.id || ''
})

const sessionEndedGuide = computed(() =>
  resolveSessionEndedGuide(session.value, { unitId: handoverUnitId.value }),
)

const hasFailedDeploy = computed(() => deployRows.value.some((d) => d?.status === 'failed'))

const completeBlockReason = computed(() => {
  if (!active.value) return ''
  if (hasFailedDeploy.value) {
    return '存在失败的部署记录，请先重试部署，或标记发布会话为失败'
  }
  const running = deployRows.value.find(
    (d) => d && ['pending', 'running', 'paused'].includes(d.status),
  )
  if (running) {
    return '仍有进行中的部署，请等待完成或标记失败后再办结'
  }
  return ''
})

const laneLevelActions = computed(() =>
  operationalActions.value.filter((act) => !UNIT_LEVEL_ACTIONS.includes(act)),
)

const canUnitDeploy = computed(() => operationalActions.value.includes('deploy.roll'))
const canUnitConfig = computed(() => operationalActions.value.includes('deploy.config_only'))

const actionSectionDesc = computed(() => {
  const type = session.value?.session_type
  if (type === 'direct') {
    return '对绑定部署单元执行扩缩或配置发布；每次动作产生审计子记录。'
  }
  if (type === 'blue_green') {
    return '对泳道内各部署单元分别扩缩/部署；切流作用于整条泳道。每次动作产生审计记录。'
  }
  if (type === 'gray' || type === 'canary') {
    return '对泳道内单元部署后，可通过调权/切流/白名单推进灰度或金丝雀发布。'
  }
  return '对泳道内各部署单元分别扩缩/部署；切流与调权作用于整条泳道。每次动作产生审计记录。'
})

const showPhaseHint = computed(() => Boolean(releaseSessionPhaseHintLabel(session.value?.progress?.phase_hint)))
const showCanaryWeight = computed(() => session.value?.session_type === 'canary')
const showActiveSlot = computed(() =>
  ['blue_green', 'canary', 'gray'].includes(session.value?.session_type),
)
const showTrafficObserve = computed(() =>
  ['blue_green', 'canary', 'gray'].includes(session.value?.session_type) && Boolean(session.value?.lane_id),
)
const observeWeightText = computed(() => formatTrafficWeights(trafficObserve.value?.weights))
const showLastAction = computed(() => Boolean(session.value?.progress?.last_action))

const ephemeralUnitName = computed(() => {
  const id = session.value?.progress?.ephemeral_gray_unit_id
  if (!id) return ''
  const unit = laneUnits.value.find((u) => u.id === id)
  return unit?.name || ''
})

const unitsEmptyDesc = computed(() => {
  if (showingSnapshotsOnly.value) return '无 live 单元，且办结时未留下快照'
  if (!active.value && trafficOpCount.value > 0 && unitSnapshotCount.value === 0) {
    return '办结前未留单元快照；切流/调权过程请看「过程」Tab'
  }
  if (isDirectSession.value) return '未加载到绑定部署单元'
  if (session.value?.lane_id) return '该泳道下暂无部署单元'
  return '当前会话未关联泳道或部署单元'
})

const showUnitsEmptyTimelineCta = computed(
  () =>
    !active.value &&
    !displayUnits.value.length &&
    trafficOpCount.value > 0 &&
    unitSnapshotCount.value === 0,
)

const deploysEmptyDesc = computed(() => {
  if (!active.value) {
    if (trafficOpCount.value > 0 && deployEventCount.value === 0) {
      return '本会话未产生子部署记录（纯切流会话属正常）；过程见「过程」Tab'
    }
    return '本会话未产生子部署记录'
  }
  return '尚未发起部署，可在「部署单元」卡片上点击「部署/扩缩」开始'
})

const rollModalTitle = computed(() => {
  if (pendingAction.value === 'deploy.config_only') return '仅配置发布'
  return '快速部署'
})

const rollModalOkText = computed(() =>
  pendingAction.value === 'deploy.config_only' ? '确认发布' : '开始部署',
)

const rollSubmitBlockReason = computed(() => {
  if (pendingAction.value === 'deploy.config_only') {
    if (!rollForm.deploy_unit_id) return '请选择部署单元'
    if (!String(rollForm.config_release_no || '').trim()) return '请填写配置发布号'
    return ''
  }
  if (pendingAction.value === 'deploy.roll') {
    return rollDeployBlockReason.value
  }
  return ''
})

function onRollSubmitReadyChange({ ready, reason }) {
  rollDeployBlockReason.value = ready ? '' : reason || ''
}

const selectedRollUnit = computed(
  () => laneUnits.value.find((u) => u.id === rollForm.deploy_unit_id) || null,
)

const batchCandidates = computed(() => {
  const terminal = new Set([
    'success',
    'failed',
    'cancelled',
    'rolled_back',
    'rollback_success',
    'rollback_failed',
    'rollback_cancelled',
  ])
  return deployRows.value.filter((d) => {
    if (!d || terminal.has(d.status)) return false
    return (
      d.strategy === 'sequential' ||
      d.status === 'paused' ||
      d.status === 'running' ||
      d.status === 'rolling_back' ||
      d.status === 'rollback_paused'
    )
  })
})

const switchSlotOptions = computed(() => {
  const roles = new Set()
  for (const u of laneUnits.value) {
    if (u?._ephemeral) continue
    const role = String(u?.slot_role || '').trim()
    if (!role || role === 'gray' || role === 'pre_release') continue
    roles.add(role)
  }
  const values = roles.size ? [...roles] : ['slot_a', 'slot_b']
  return values.map((value) => ({ value, label: deployUnitSlotRoleLabel(value) }))
})

const deployColumns = [
  { title: 'ID', slotName: 'id', width: 96 },
  { title: '单元', slotName: 'deploy_unit_id', width: 140, ellipsis: true },
  { title: '状态', slotName: 'status', width: 88 },
  { title: '说明', slotName: 'message', ellipsis: true },
  { title: '策略', slotName: 'strategy', width: 72 },
  { title: '操作', slotName: 'deploy_actions', width: 240, align: 'center' },
]

const unitOptionLabel = (u) => {
  if (!u) return ''
  const slot = deployUnitSlotRoleLabel(u.slot_role)
  const shape = deployUnitReleaseShapeLabel(u.release_shape)
  const ephemeral = u._ephemeral ? ' · 临时灰度' : ''
  return `${u.name} · ${slot} · ${shape}${ephemeral}`
}

const formatReadyReplicas = (record) => {
  const ready = record?.ready_replicas
  const desired = record?.desired_replicas
  if (ready == null && desired == null) return '-'
  if (desired == null) return String(ready ?? 0)
  return `${ready ?? 0}/${desired}`
}

const isPreReleaseUnit = (unit) => {
  const shape = String(unit?.release_shape || '').trim()
  const cls = String(unit?.capacity_class || '').trim()
  return shape === 'pre_release' || cls === 'validation'
}

const isActiveSlotUnit = (unit) => {
  if (unit?.traffic_binding?.is_active) return true
  const activeRole = String(session.value?.progress?.active_slot_role || '').trim()
  if (!activeRole) return false
  return String(unit?.slot_role || '').trim() === activeRole
}

const unitLatestDeploy = (unitId) => {
  const rows = deployRows.value.filter((d) => d.deploy_unit_id === unitId)
  return rows.length ? rows[rows.length - 1] : null
}

const unitDeployNeedsAction = (unitId) => {
  const d = unitLatestDeploy(unitId)
  if (!d) return false
  if (d.status === 'failed') return true
  if (isTerminalDeployStatus(d.status)) return false
  if (d.status === 'pending' || d.status === 'paused') return true
  if (canAdvanceDeploy(d) || canSyncDeploy(d)) return true
  return false
}

const unitDeployActionLabel = (unitId) => {
  const d = unitLatestDeploy(unitId)
  if (!d) return '去处理'
  if (d.status === 'failed') {
    if (canRetryDeploy(d)) return '重试部署'
    if (d.deploy_unit_id && canUnitDeploy.value) return '重新部署'
    return '查看失败原因'
  }
  if (d.status === 'pending' && !d.pipeline_task_id) return '同步并启动'
  if (d.status === 'pending') return '同步部署'
  if (d.status === 'paused' && operationalActions.value.includes('deploy.continue_batch')) return '推进下一批'
  if (d.status === 'paused' && operationalActions.value.includes('switch_traffic')) return '切换流量'
  return '查看部署记录'
}

const handleUnitDeployAction = async (unitId) => {
  const d = unitLatestDeploy(unitId)
  if (!d) {
    activeTab.value = 'deploys'
    return
  }
  if (d.status === 'failed') {
    if (canRetryDeploy(d)) {
      await retryDeploy(d)
      return
    }
    if (d.deploy_unit_id && canUnitDeploy.value) {
      await openRollForUnit(d.deploy_unit_id, 'deploy.roll')
      return
    }
    goServiceDeployDetail(d.id)
    return
  }
  if (d.status === 'pending' && !d.pipeline_task_id) {
    await syncOneDeploy(d)
    return
  }
  if (d.status === 'pending' && d.pipeline_task_id) {
    await syncOneDeploy(d)
    return
  }
  if (d.status === 'paused' && operationalActions.value.includes('deploy.continue_batch')) {
    batchForm.service_deploy_id = d.id
    await onActionClick('deploy.continue_batch')
    return
  }
  if (d.status === 'paused' && operationalActions.value.includes('switch_traffic')) {
    await onActionClick('switch_traffic')
    return
  }
  activeTab.value = 'deploys'
}

const executeGuideAction = async (action, guide = {}) => {
  if (action === 'deploy_detail' && guide.deployId) {
    goServiceDeployDetail(guide.deployId)
    return
  }
  if (action === 'unit_detail' && guide.unitId) {
    goUnitDeployTab(guide.unitId)
    return
  }
  if (action === 'tab_deploys') {
    activeTab.value = 'deploys'
    return
  }
  if (action === 'sync_deploy' && guide.deployId) {
    const record = deployRows.value.find((d) => d.id === guide.deployId)
    if (record) await syncOneDeploy(record)
    return
  }
  if (action === 'retry_deploy' && guide.deployId) {
    const record = deployRows.value.find((d) => d.id === guide.deployId)
    if (record) await retryDeploy(record)
    return
  }
  if (action === 'fail_session') {
    doAction('fail')
    return
  }
  if (action === 'cancel_session') {
    doAction('cancel')
    return
  }
  if (action === 'complete_session') {
    doAction('complete')
    return
  }
  if (action === 'redeploy_unit' && guide.unitId) {
    await openRollForUnit(guide.unitId, 'deploy.roll')
    return
  }
  if (action === 'pipeline_task') {
    const runId =
      guide.pipelineTaskId ||
      guide.taskId ||
      deployRows.value.find((d) => d.id === guide.deployId)?.pipeline_task_id
    if (runId) {
      router.push({ name: 'PipelineTaskDetail', params: { id: runId } })
    }
    return
  }
  if (action === 'deploy.continue_batch' && guide.deployId) {
    batchForm.service_deploy_id = guide.deployId
  }
  await onActionClick(action)
}

const handleNextStepPrimary = () => {
  const guide = nextStepGuide.value
  if (!guide?.primaryAction) return
  executeGuideAction(guide.primaryAction, guide)
}

const handleNextStepSecondary = () => {
  const guide = nextStepGuide.value
  if (!guide?.secondaryAction) return
  executeGuideAction(guide.secondaryAction, guide)
}

const handleNextStepTertiary = () => {
  const guide = nextStepGuide.value
  if (!guide?.tertiaryAction) return
  executeGuideAction(guide.tertiaryAction, guide)
}

const handleNextStepQuaternary = () => {
  const guide = nextStepGuide.value
  if (!guide?.quaternaryAction) return
  executeGuideAction(guide.quaternaryAction, guide)
}

const goUnitDeployTab = (unitId) => {
  router.push({ name: 'DeployUnitDetail', params: { id: unitId }, query: { tab: 'deploys' } })
}

const releaseSessionQuery = () => ({
  from: 'release_session',
  release_session_id: sessionId.value,
})

const goServiceDeployDetail = (deployId) => {
  if (!deployId) return
  router.push(serviceDeployDetailRoute(deployId, releaseSessionQuery()))
}

const goDeployTask = (record) => {
  const runId = record?.pipeline_task_id
  if (!runId) return
  router.push({ name: 'PipelineTaskDetail', params: { id: runId } })
}

const syncOneDeploy = async (record) => {
  if (!record?.id) return
  try {
    await API.mdeploy.SyncServiceDeploy(record.id)
    Message.success('已同步部署状态')
    await Promise.all([loadDeploys(), loadLaneUnits()])
  } catch (e) {
    Message.error(e?.message || '同步失败')
  }
}

const retryDeploy = async (record) => {
  if (!record?.id) return
  retryingDeployId.value = record.id
  acting.value = true
  try {
    const updated = await API.mdeploy.RetryServiceDeploy(record.id, {})
    if (updated?.status === 'failed') {
      Message.warning(updated.message || '重试后仍失败，请查看详情')
    } else if (updated?.status === 'running' || updated?.status === 'pending') {
      Message.success('已重新发起部署，请稍候同步进度')
    } else {
      Message.success('已重试部署')
    }
    await Promise.all([loadDeploys(), loadLaneUnits()])
    if (session.value?.id) {
      session.value = await API.mdeploy.ReleaseSessionDetail(sessionId.value)
    }
  } catch (e) {
    Message.error(e?.message || '重试失败')
  } finally {
    retryingDeployId.value = ''
    acting.value = false
  }
}

const advanceDeploy = async (record) => {
  if (!record?.id) return
  try {
    await API.mdeploy.AdvanceServiceDeploy(record.id, { action: 'continue_batch' })
    Message.success('已推进')
    await Promise.all([loadDeploys(), loadLaneUnits()])
  } catch (e) {
    Message.error(e?.message || '推进失败')
  }
}

const openRollForUnit = async (unitId, action) => {
  pendingAction.value = action
  rollForm.deploy_unit_id = unitId
  rollVisible.value = true
  if (action === 'deploy.roll') {
    await nextTick()
    await quickDeployRef.value?.init?.()
  }
}

const openRollModal = async (action) => {
  pendingAction.value = action
  if (!rollForm.deploy_unit_id && laneUnits.value.length === 1) {
    rollForm.deploy_unit_id = laneUnits.value[0].id
  }
  rollVisible.value = true
  if (action === 'deploy.roll') {
    await nextTick()
    await quickDeployRef.value?.init?.()
  }
}

const goUnitDetail = (unitId) => {
  router.push({ name: 'DeployUnitDetail', params: { id: unitId } })
}

const injectEnvRows = computed(() => {
  const env = injectPreview.value?.env || {}
  return Object.entries(env)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([key, value]) => ({ key, value: String(value ?? '') }))
})

const openInjectPreview = async (unitId) => {
  const uid = String(unitId || '').trim()
  if (!uid) {
    Message.warning('请先选择部署单元')
    return
  }
  injectPreviewLoading.value = true
  injectPreviewVisible.value = true
  try {
    injectPreview.value = await API.mdeploy.ReleaseSessionInjectPreview(sessionId.value, {
      deploy_unit_id: uid,
    })
  } catch (e) {
    injectPreview.value = null
    Message.error(e?.message || '预览失败')
  } finally {
    injectPreviewLoading.value = false
  }
}

const copyInjectEnv = async () => {
  const lines = injectEnvRows.value.map((row) => `${row.key}=${row.value}`)
  if (!lines.length) return
  try {
    await navigator.clipboard.writeText(lines.join('\n'))
    Message.success('已复制')
  } catch {
    Message.warning('复制失败，请手动选择')
  }
}

const loadScopeNameMaps = async () => {
  const envMap = new Map()
  const svcMap = new Map()
  const appMap = new Map()
  try {
    const envResp = await API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 })
    for (const item of envResp?.items || []) {
      envMap.set(item.id, item.display_name || item.name || item.id)
    }
  } catch {
    /* ignore */
  }
  try {
    const appResp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    await Promise.all(
      (appResp?.items || []).map(async (app) => {
        const svcResp = await API.flow.AppServiceList(app.id, { page_size: 500, page_number: 1 })
        for (const svc of svcResp?.items || []) {
          svcMap.set(svc.id, svc.display_name || svc.name || svc.id)
          appMap.set(svc.id, app.id)
        }
      }),
    )
  } catch {
    /* ignore */
  }
  envNameMap.value = envMap
  serviceNameMap.value = svcMap
  serviceAppMap.value = appMap
}

const loadLaneUnits = async () => {
  const s = session.value
  if (!s) {
    laneUnits.value = []
    return
  }
  laneUnitsLoading.value = true
  try {
    if (s.deploy_unit_id) {
      try {
        const du = await API.mdeploy.DeployUnitDetail(s.deploy_unit_id)
        laneUnits.value = du?.id ? [du] : []
      } catch {
        laneUnits.value = []
      }
      return
    }
    if (!s.lane_id) {
      const resp = await API.mdeploy.DeployUnitList({
        service_id: s.service_id,
        environment_id: s.environment_id,
        page_size: 100,
      })
      laneUnits.value = filterDirectAssociatedUnits(resp?.items || [])
      return
    }
    const resp = await API.mdeploy.DeployUnitList({
      service_id: s.service_id,
      environment_id: s.environment_id,
      lane_id: s.lane_id,
      page_size: 100,
    })
    const items = resp?.items || []
    const ephemeralId = String(s?.progress?.ephemeral_gray_unit_id || '').trim()
    if (ephemeralId && !items.some((u) => u.id === ephemeralId)) {
      try {
        const du = await API.mdeploy.DeployUnitDetail(ephemeralId)
        if (du?.id) items.push({ ...du, _ephemeral: true })
      } catch {
        /* ephemeral unit may already be released */
      }
    }
    laneUnits.value = items
  } catch {
    laneUnits.value = []
  } finally {
    laneUnitsLoading.value = false
    loadTrafficObserve()
  }
}

const loadTrafficObserve = async () => {
  const s = session.value
  if (!s?.lane_id || !s.service_id || !s.environment_id) {
    trafficObserve.value = null
    trafficObserveError.value = ''
    return
  }
  trafficObserveLoading.value = true
  trafficObserveError.value = ''
  try {
    trafficObserve.value = await API.mdeploy.TrafficObserve({
      service_id: s.service_id,
      environment_id: s.environment_id,
      lane_id: s.lane_id,
    })
  } catch (e) {
    trafficObserve.value = null
    trafficObserveError.value = e?.message || '读取网关权重失败'
  } finally {
    trafficObserveLoading.value = false
  }
}

const loadDeploys = async () => {
  const hydrated = session.value?.deploys
  if (Array.isArray(hydrated) && hydrated.length) {
    deployRows.value = hydrated
    return
  }
  const sid = sessionId.value
  deploysLoading.value = true
  try {
    if (sid) {
      try {
        const resp = await API.mdeploy.ServiceDeployList({
          release_session_id: sid,
          page_size: 100,
          page_number: 1,
        })
        if (resp?.items?.length) {
          deployRows.value = resp.items
          return
        }
      } catch {
        /* fallback deploy_ids */
      }
    }
    const ids = session.value?.progress?.deploy_ids || []
    if (!ids.length) {
      deployRows.value = []
      return
    }
    const rows = await Promise.all(
      ids.map(async (id) => {
        try {
          return await API.mdeploy.ServiceDeployDetail(id)
        } catch {
          return { id, deploy_unit_id: '-', status: '-', strategy: '-' }
        }
      }),
    )
    deployRows.value = rows
  } finally {
    deploysLoading.value = false
  }
}

const loadSession = async () => {
  loading.value = true
  try {
    session.value = await API.mdeploy.ReleaseSessionDetail(sessionId.value)
    await Promise.all([loadDeploys(), loadLaneUnits()])
    if (laneUnits.value.length === 1) {
      rollForm.deploy_unit_id = laneUnits.value[0].id
    }
    const firstSlot = switchSlotOptions.value[0]?.value
    if (firstSlot) switchForm.to_slot_role = firstSlot
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const refreshSession = async () => {
  await loadSession()
}

const goPipelineRun = () => {
  const id = session.value?.pipeline_task_id
  if (!id) return
  router.push({ name: 'PipelineTaskDetail', params: { id } })
}

const goSessionTask = () => {
  const id = session.value?.task_id
  if (!id) return
  router.push({ name: 'TaskDetail', params: { id } })
}

const goSessionPipelineOrTask = () => {
  if (session.value?.pipeline_task_id) {
    goPipelineRun()
    return
  }
  goSessionTask()
}

const goApplicationRelease = () => {
  const id = session.value?.application_release_id
  if (!id) return
  router.push({ name: 'ApplicationReleaseDetail', params: { id } })
}

const goPendingApproval = async () => {
  try {
    await goCurrentNamespaceExecutionApprovals(router, { status: 'pending' })
  } catch (e) {
    Message.error(e?.message || '打不开执行审批')
  }
}

const runAction = async (payload) => {
  acting.value = true
  pendingApproval.value = null
  try {
    const out = await API.mdeploy.ReleaseSessionAction(sessionId.value, payload, {
      skipErrorMessage: true,
    })
    session.value = out?.session || session.value
    if (out?.service_deploy) {
      const sd = out.service_deploy
      const hint = notifyServiceDeployCreated(sd)
      if (hint?.level === 'warning') Message.warning(hint.text)
      else if (hint?.level === 'info') Message.info(hint.text)
      else Message.success(hint?.text || '部署已创建')
      activeTab.value = 'deploys'
      if (sd.status === 'failed') {
        goServiceDeployDetail(sd.id)
      }
    }
    await Promise.all([loadDeploys(), loadLaneUnits()])
    if (payload.action === 'complete') {
      Message.success('会话已办结')
    }
  } catch (e) {
    const pending = executionApprovalFromAxiosError(e)
    if (pending?.approval_id) {
      pendingApproval.value = pending
      return
    }
    Message.error(e?.message || e?.response?.data?.message || '操作失败')
  } finally {
    acting.value = false
  }
}

const onActionClick = async (act) => {
  if (act === 'deploy.roll' || act === 'deploy.config_only') {
    await openRollModal(act)
    return
  }
  if (act === 'switch_traffic') {
    switchVisible.value = true
    loadTrafficObserve()
    return
  }
  if (act === 'promote_weight') {
    weightVisible.value = true
    loadTrafficObserve()
    return
  }
  if (act === 'apply_whitelist') {
    whitelistVisible.value = true
    loadTrafficObserve()
    return
  }
  if (act === 'sync_gateway_tag') {
    await runAction({ action: 'sync_gateway_tag' })
    Message.success('已同步网关入口染色 Header')
    return
  }
  if (act === 'deploy.continue_batch') {
    batchForm.service_deploy_id =
      batchCandidates.value[0]?.id || deployRows.value[deployRows.value.length - 1]?.id || ''
    batchVisible.value = true
    return
  }
  if (act === 'ack_verify') {
    runAction({ action: 'ack_verify' })
  }
}

const onRegisterVersion = ({ envId, serviceId }) => {
  rollVisible.value = false
  router.push({
    name: 'ArtifactCreate',
    params: { envId },
    query: serviceId ? { service_id: serviceId } : undefined,
  })
}

const submitRoll = async () => {
  if (!rollForm.deploy_unit_id) {
    Message.warning('请选择部署单元')
    return
  }
  if (pendingAction.value === 'deploy.config_only') {
    if (!String(rollForm.config_release_no || '').trim()) {
      Message.warning('请填写配置发布号')
      return
    }
    rollVisible.value = false
    await runAction({
      action: 'deploy.config_only',
      deploy_unit_id: rollForm.deploy_unit_id,
      config_release_no: Number(rollForm.config_release_no),
    })
    return
  }

  const panel = quickDeployRef.value
  const blockReason = panel?.getSubmitBlockReason?.() || ''
  if (blockReason) {
    Message.warning(blockReason)
    return
  }
  const ok = await panel.validateBeforeSubmit()
  if (!ok) return

  rollVisible.value = false
  const extra = panel.getPayload()
  await runAction({
    action: 'deploy.roll',
    deploy_unit_id: rollForm.deploy_unit_id,
    ...extra,
  })
  activeTab.value = 'deploys'
}

const submitBatch = async () => {
  if (!batchForm.service_deploy_id) {
    Message.warning('请选择部署记录')
    return
  }
  batchVisible.value = false
  await runAction({ action: 'deploy.continue_batch', service_deploy_id: batchForm.service_deploy_id })
}

const submitSwitch = async () => {
  switchVisible.value = false
  await runAction({ action: 'switch_traffic', to_slot_role: switchForm.to_slot_role })
}

const submitWeight = async () => {
  weightVisible.value = false
  await runAction({ action: 'promote_weight', weight_percent: weightForm.weight_percent })
}

const submitWhitelist = async () => {
  const uids = String(whitelistForm.uids || '')
    .split(/[,;\s]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  const accounts = String(whitelistForm.accounts || '')
    .split(/[,;\s]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  const headers = {}
  String(whitelistForm.headers || '')
    .split(/[,;]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .forEach((pair) => {
      const i = pair.indexOf('=')
      if (i <= 0) return
      const k = pair.slice(0, i).trim()
      const v = pair.slice(i + 1).trim()
      if (k) headers[k] = v
    })
  if (!uids.length && !accounts.length && !Object.keys(headers).length) {
    Message.warning('请至少填写 UID、账号或 Header')
    return
  }
  whitelistVisible.value = false
  await runAction({
    action: 'apply_whitelist',
    whitelist: { uids, accounts, headers },
  })
}

const doAction = (kind) => {
  if (kind === 'complete') {
    if (completeBlockReason.value) {
      Message.warning(completeBlockReason.value)
      return
    }
    Modal.confirm({
      title: '办结发布会话',
      content:
        '确认本场发布已成功完成？办结后 Pipeline 将继续后续步骤；若部署尚未成功，请先重试或标记失败。',
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.CompleteReleaseSession(sessionId.value, {})
          Message.success('已办结')
          await loadLaneUnits()
        } catch (e) {
          Message.error(e?.message || '办结失败')
        } finally {
          acting.value = false
        }
      },
    })
    return
  }
  if (kind === 'fail') {
    Modal.confirm({
      title: '标记发布会话失败',
      content:
        '确认将本场发布标记为失败并结束会话？Pipeline 将按失败策略继续，临时灰度槽将被释放。此操作不可撤销。',
      okText: '确认失败',
      okButtonProps: { status: 'danger' },
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.FailReleaseSession(sessionId.value, {})
          Message.warning('发布会话已标记为失败')
          await Promise.all([loadDeploys(), loadLaneUnits()])
        } catch (e) {
          Message.error(e?.message || '操作失败')
        } finally {
          acting.value = false
        }
      },
    })
    return
  }
  if (kind === 'cancel') {
    Modal.confirm({
      title: '取消发布会话',
      content: '取消后 Pipeline 将按失败策略处理。若只是部署失败想重试，请使用「重试部署」而非取消。',
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.CancelReleaseSession(sessionId.value, {})
          Message.success('已取消')
          await loadLaneUnits()
        } catch (e) {
          Message.error(e?.message || '取消失败')
        } finally {
          acting.value = false
        }
      },
    })
  }
}

onMounted(async () => {
  await Promise.all([
    ensureReleaseSessionCatalog(),
    ensureDeployUnitCatalog(),
    ensureTrafficCatalog(),
    loadScopeNameMaps(),
  ])
  await loadSession()
})

/** P3：助手深链 ?action=… → 会话页写操作入口（仍人在环确认）。 */
watch(
  () => [session.value?.id, route.query.action],
  async ([sid, act]) => {
    const action = String(act || '').trim()
    if (!sid || !action) return
    const q = { ...route.query }
    delete q.action
    await router.replace({ query: q })
    if (action === 'complete' || action === 'cancel' || action === 'fail') {
      doAction(action)
      return
    }
    await onActionClick(action)
  },
)
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.detail-spin :deep(.arco-spin) {
  display: block;
  width: 100%;
}

.detail-block-desc {
  margin: 0 0 12px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.observe-meta {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.observe-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
}

.observe-refresh {
  margin-left: 4px;
}

.observe-gw-link {
  margin-left: 4px;
  font-size: 13px;
}

.whitelist-hint {
  margin: 0;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.release-tag-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.inject-preview-bar {
  margin: 8px 0 0;
}

.inject-preview-tag {
  margin-bottom: 12px;
  font-size: 13px;
}

.inject-preview-actions {
  margin-top: 12px;
  text-align: right;
}

.detail-block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.detail-block-head .detail-block-title {
  margin-bottom: 0;
}

.action-bar {
  margin-top: 4px;
}

.detail-hero-meta {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  max-width: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.detail-hero-meta .meta-sep {
  flex-shrink: 0;
  margin: 0 6px;
  color: var(--color-text-4);
}

.detail-hero-meta > span:first-child {
  flex-shrink: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.detail-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.progress-card {
  padding: 20px 24px;
}

.next-step-panel {
  padding: 16px 20px;
}

.next-step-content {
  margin-top: 4px;
}

.next-step-desc {
  margin: 0 0 10px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.next-step-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.deploy-message {
  font-size: 12px;
  color: var(--color-text-2);
}

.unit-deploy-attention {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.45;
  color: rgb(var(--orange-6));
}

.unit-card-foot.is-attention {
  border-top-color: rgba(var(--orange-6), 0.25);
  background: rgba(var(--orange-1), 0.35);
}

.next-step-inline {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.next-step-inline-hint {
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.progress-card .detail-block-title {
  margin: 0 0 14px;
  font-size: 15px;
  font-weight: 600;
}

.tab-toolbar {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 12px;
}

.units-tab-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.units-tab-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.units-tab-head-main {
  min-width: 0;
}

.units-tab-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.units-tab-desc {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.lane-actions-panel {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 12px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.lane-actions-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  white-space: nowrap;
}

.units-spin {
  display: block;
  width: 100%;
}

.unit-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 14px;
}

.unit-card {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--color-border-2);
  background: #fff;
  transition: border-color 0.15s ease;
}

.unit-card:hover {
  border-color: var(--color-border-3);
}

.unit-card.is-pre-release {
  background: #faf8ff;
}

.unit-card.is-active-slot {
  border-color: rgb(var(--primary-6));
}

.unit-card.is-snapshot {
  background: var(--color-fill-1);
  border-style: dashed;
}

.timeline-panel {
  padding: 8px 4px 4px;
}

.timeline-item-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.timeline-item-desc {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.ledger-final-text {
  font-size: 12px;
  color: var(--color-text-2);
  line-height: 1.4;
}

.unit-card-body {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 12px;
  padding: 16px 16px 12px;
}

.unit-card-top {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.unit-card-name {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.35;
  word-break: break-all;
}

.unit-card-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.unit-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-2);
  background: var(--color-fill-2);
}

.unit-chip.is-muted {
  color: var(--color-text-3);
  background: transparent;
  padding-left: 0;
  padding-right: 0;
}

.unit-chip.is-live {
  color: rgb(var(--success-6));
  background: var(--color-fill-2);
}

.unit-chip.is-purple {
  color: rgb(var(--primary-6));
  background: var(--color-fill-2);
}

.unit-card-meta {
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-3);
}

.unit-meta-dot {
  margin: 0 4px;
}

.unit-meta-lane {
  word-break: break-all;
}

.unit-card-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  padding: 10px 12px;
  background: var(--color-fill-1);
}

.unit-metric {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  min-width: 0;
}

.unit-metric-num {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-1);
}

.unit-metric-label {
  font-size: 11px;
  line-height: 1.2;
  color: var(--color-text-3);
}

.unit-card-deploy-line {
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.unit-deploy-text strong {
  font-weight: 600;
  color: var(--color-text-1);
}

.unit-card-foot {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  box-sizing: border-box;
  min-height: 56px;
  margin-top: auto;
  padding: 12px 16px;
  border-top: 1px solid var(--color-border-2);
}

.unit-card-foot :deep(.arco-btn) {
  height: 32px;
}

.unit-detail-link {
  margin-left: auto;
  padding-right: 0;
  color: var(--color-text-3);
}

.unit-detail-link:hover {
  color: rgb(var(--primary-6));
}

.is-muted {
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .unit-cards {
    grid-template-columns: 1fr;
  }

  .unit-card-metrics {
    grid-template-columns: 1fr;
  }

  .unit-detail-link {
    margin-left: 0;
  }
}

.config-roll-panel .quick-deploy-unit {
  margin-bottom: 14px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.config-roll-panel .quick-deploy-unit-name {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  word-break: break-all;
}

.config-roll-panel .quick-deploy-unit-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.config-roll-lead {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}
</style>
