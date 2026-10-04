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
              <a-tag v-if="session.release_phase" size="medium" color="purple">
                {{ sessionPhaseLabel(session.release_phase) }}
              </a-tag>
              <a-tag
                v-if="!session.release_phase || session.release_phase === 'formal'"
                size="medium"
                :color="formalModeUnset ? 'gray' : 'arcoblue'"
              >
                {{ formalModeUnset ? '未开' : releaseSessionTypeLabel(session.session_type) }}
              </a-tag>
            </div>
            <div
              v-if="(session.progress?.required_phases || []).length > 1"
              class="session-phase-track"
              aria-label="会话阶段"
            >
              <span
                v-for="(phase, idx) in session.progress.required_phases"
                :key="phase"
                class="session-phase-step"
                :class="{
                  'is-on': session.release_phase === phase,
                  'is-done': (session.progress.finished_phases || []).includes(phase),
                }"
              >
                <span v-if="idx > 0" class="session-phase-arrow" aria-hidden="true">→</span>
                {{ sessionPhaseLabel(phase) }}
              </span>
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
              <template v-if="targetArtifactLabel">
                <span class="meta-sep">·</span>
                <router-link
                  v-if="session.artifact_id"
                  class="primary-link"
                  :to="{ name: 'AppArtifactDetail', params: { id: session.artifact_id } }"
                >
                  制品 {{ targetArtifactLabel }}
                </router-link>
                <span v-else>制品 {{ targetArtifactLabel }}</span>
              </template>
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
                <a-button status="success" :disabled="true">{{ completeActionLabel }}</a-button>
              </a-tooltip>
              <PermAction v-else code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-button
                    status="success"
                    :disabled="disabled"
                    :loading="acting"
                    @click="doAction('complete')"
                  >
                    {{ completeActionLabel }}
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
                    发布失败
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
                    取消发布
                  </a-button>
                </template>
              </PermAction>
            </template>
            <template v-else-if="canRollback">
              <a-tooltip v-if="rollbackBlockReason" :content="rollbackBlockReason">
                <a-button status="warning" :disabled="true">{{ rollbackActionLabel }}</a-button>
              </a-tooltip>
              <PermAction v-else code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-button
                    status="warning"
                    :disabled="disabled"
                    :loading="acting"
                    @click="doAction('rollback')"
                  >
                    {{ rollbackActionLabel }}
                  </a-button>
                </template>
              </PermAction>
            </template>
            <a-tag
              v-if="isReleaseSessionRollingBack(session?.status)"
              color="orangered"
              size="medium"
            >
              办结后回滚中
            </a-tag>
            <a-tag v-else-if="session?.status === 'rolled_back'" color="gray" size="medium">
              已回滚到开场基线
            </a-tag>
          </div>
        </section>

        <a-alert
          v-if="session?.status === 'rollback_failed'"
          class="page-panel"
          type="error"
          style="margin-bottom: 12px"
        >
          办结后回滚未完成：{{ session.message || '请重试回滚或到发版单/单元页处理' }}
        </a-alert>
        <a-alert
          v-else-if="isReleaseSessionRollingBack(session?.status)"
          class="page-panel"
          type="warning"
          style="margin-bottom: 12px"
        >
          正在按开场基线收回本场。切流与回滚部署进度见时间线与子部署。
        </a-alert>

        <div class="detail-body">
          <section class="progress-card page-panel">
            <h3 class="detail-block-title">本场版本</h3>
            <div class="version-hub" :class="{ 'is-match': artifactOnLive, 'is-behind': artifactBehind }">
              <div class="version-hub-col">
                <div class="version-hub-label">本场目标制品</div>
                <div class="version-hub-value">
                  <router-link
                    v-if="session.artifact_id"
                    class="primary-link"
                    :to="artifactDetailRoute(session.artifact_id)"
                  >
                    {{ targetArtifactLabel || shortId(session.artifact_id) }}
                  </router-link>
                  <span v-else class="is-muted">未绑定制品</span>
                </div>
                <div v-if="targetArtifactMeta" class="version-hub-meta">{{ targetArtifactMeta }}</div>
              </div>
              <div class="version-hub-sep" aria-hidden="true">→</div>
              <div class="version-hub-col">
                <div class="version-hub-label">线上运行</div>
                <div class="version-hub-value">
                  <router-link
                    v-if="primaryLiveArtifactId"
                    class="primary-link"
                    :to="artifactDetailRoute(primaryLiveArtifactId)"
                  >
                    {{ liveArtifactLabel || shortId(primaryLiveArtifactId) }}
                  </router-link>
                  <span v-else class="is-muted">{{ versionContextLoading ? '读取中…' : '未读到线上制品' }}</span>
                </div>
                <div v-if="liveArtifactMeta" class="version-hub-meta">{{ liveArtifactMeta }}</div>
              </div>
              <div class="version-hub-status">
                <a-tag v-if="artifactOnLive" size="medium" color="green">已部署</a-tag>
                <a-tag v-else-if="artifactBehind" size="medium" color="orangered">未部署</a-tag>
                <a-tag v-else-if="session.artifact_id" size="medium" color="gray">待对照</a-tag>
                <a-tag v-else size="medium" color="gray">无目标</a-tag>
                <p class="version-hub-hint">{{ versionDeployHint }}</p>
              </div>
            </div>

            <h3 class="detail-block-title version-hub-progress-title">进度概览</h3>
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
              <div v-if="grayAdmitVisible" class="detail-field">
                <div class="detail-field-label">白名单</div>
                <div class="detail-field-value">
                  <a-tag size="small" :color="admitTagColor(session.progress?.admit_status)">
                    {{ admitTagText(session.progress?.admit_status) }}
                  </a-tag>
                </div>
              </div>
              <div v-else-if="session.progress?.gateway_tag_synced" class="detail-field">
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
                      ? deployUnitSlotRoleLabelForSession(
                          session.progress.active_slot_role,
                          session?.session_type,
                        )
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
                <div class="detail-field-value">{{ unitSnapshotCount }} 个（发布结束时留存）</div>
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

          <section v-if="approvalHold.visible" class="next-step-panel page-panel">
            <ExecutionApprovalHold
              :hold="approvalHold.visible"
              :executing="approvalHold.executing"
              :abandoning="approvalHold.abandoning"
              :refreshing="approvalHold.refreshing"
              @execute="approvalHold.execute"
              @abandon="approvalHold.abandon"
              @open="approvalHold.openApproval"
              @refresh="approvalHold.refreshNow"
              @dismiss="approvalHold.dismiss"
            />
          </section>

          <section v-if="nextStepGuide" class="next-step-panel page-panel">
            <a-alert :type="nextStepGuide.type" :show-icon="true">
              <template #title>{{ nextStepGuide.title }}</template>
              <div class="next-step-content">
                <p class="next-step-desc">{{ nextStepGuide.description }}</p>
                <p v-if="needsLiveSync" class="next-step-autosync muted">
                  {{ liveSyncing ? '正在自动同步现场…' : '将自动同步现场（约每 5 秒）；「立即同步」为手动兜底' }}
                </p>
                <ol
                  v-if="nextStepGuide.steps?.length"
                  class="next-step-steps"
                  aria-label="本场发布步骤"
                >
                  <li
                    v-for="(step, idx) in nextStepGuide.steps"
                    :key="`${idx}-${step}`"
                    class="next-step-step"
                    :class="{
                      'is-current': idx === nextStepGuide.currentStep,
                      'is-done': idx < nextStepGuide.currentStep,
                    }"
                  >
                    <span class="next-step-step-idx">{{ idx + 1 }}</span>
                    <span class="next-step-step-label">{{ step }}</span>
                  </li>
                </ol>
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
                    subtitle="以流量账本、步骤记录与子部署为权威历史；发布结束后仍可读（不依赖网关 live 观测）。"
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
                  <a-empty v-else description="尚无过程记录：部署、确认验证或切流后将出现在此" />
                </div>
              </a-tab-pane>
              <a-tab-pane key="units" :title="unitsTabTitle">
                <div class="detail-tab-panel units-tab-panel">
                  <div class="units-tab-head">
                    <div class="units-tab-head-main">
                      <h3 class="units-tab-title">{{ unitsPanelTitle }}</h3>
                      <p class="units-tab-desc">{{ unitsPanelDesc }}</p>
                    </div>
                    <a-space :size="8">
                      <a-button
                        v-if="session?.session_type === 'blue_green' && active"
                        type="outline"
                        :loading="acting || laneUnitsLoading"
                        :disabled="acting"
                        @click="syncLaneRuntime"
                      >
                        <template #icon><icon-refresh /></template>
                        同步运行态
                      </a-button>
                      <a-button :loading="laneUnitsLoading" @click="loadLaneUnits">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </a-space>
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
                        {{ laneActionLabel(act) }}
                      </a-button>
                    </a-space>
                  </section>

                  <a-alert
                    v-if="showingSnapshotsOnly"
                    type="info"
                    style="margin-bottom: 12px"
                  >
                    当前为发布结束时的单元快照（live 单元已释放或不存在），接流状态以快照为准。
                  </a-alert>

                  <a-spin :loading="laneUnitsLoading" class="units-spin">
                    <div v-if="displayUnits.length" class="unit-cards">
                      <article
                        v-for="unit in displayUnits"
                        :key="unit.id"
                        class="unit-card"
                        :class="{
                          'is-pre-release': isPreReleaseUnit(unit),
                          'is-ephemeral-gray': isEphemeralGrayCard(unit),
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
                              <span
                                v-if="unitReceivingTraffic(unit)"
                                class="unit-chip is-live"
                              >
                                {{ unitTrafficChipLabel(unit) }}
                              </span>
                              <span v-if="unit._ephemeral" class="unit-chip is-purple">临时灰度</span>
                              <span v-if="blueGreenUnitRole(unit) === 'primary'" class="unit-chip is-warn">主版本侧</span>
                              <span v-else-if="blueGreenUnitRole(unit) === 'opposite'" class="unit-chip is-purple">对侧</span>
                              <template v-if="isEphemeralGrayCard(unit)">
                                <span class="unit-chip">不接主流量</span>
                                <router-link
                                  v-if="admitRuleLink"
                                  class="unit-chip is-link"
                                  :class="grayAdmitChipClass"
                                  :to="admitRuleLink"
                                  title="查看这条灰度名单"
                                >
                                  {{ grayAdmitChipText }}
                                  <IconLink class="unit-chip-link-icon" :size="12" aria-hidden="true" />
                                </router-link>
                                <span v-else class="unit-chip" :class="grayAdmitChipClass">{{ grayAdmitChipText }}</span>
                              </template>
                              <template v-else>
                                <span class="unit-chip">{{
                                  deployUnitSlotRoleLabelForSession(unit.slot_role, session?.session_type)
                                }}</span>
                                <span class="unit-chip is-muted">
                                  {{ deployUnitReleaseShapeLabel(unit.release_shape) }}
                                </span>
                              </template>
                            </div>
                            <div class="unit-card-meta">
                              <span>{{ unit.platform }}/{{ unit.kind }}</span>
                              <template v-if="unit.lane_id">
                                <span class="unit-meta-dot">·</span>
                                <span class="unit-meta-lane">{{ unit.lane_id }}</span>
                              </template>
                            </div>
                          </div>

                          <div
                            class="unit-card-metrics"
                            :class="{ 'has-traffic': showUnitTrafficWeight && !unit._snapshotOnly }"
                          >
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
                            <div
                              v-if="showUnitTrafficWeight && !unit._snapshotOnly"
                              class="unit-metric"
                            >
                              <span
                                class="unit-metric-num tabular-nums"
                                :class="{
                                  'is-traffic-live': unitTrafficWeightPercent(unit) > 0,
                                  'is-muted': unitTrafficWeightPercent(unit) === 0 || isEphemeralGrayCard(unit),
                                }"
                              >
                                {{ unitTrafficWeightText(unit) }}
                              </span>
                              <span class="unit-metric-label">{{
                                session?.session_type === 'blue_green' ? '入口权重' : '流量'
                              }}</span>
                            </div>
                          </div>

                          <div v-if="!unit._snapshotOnly" class="unit-card-version">
                            <div class="unit-version-row">
                              <span class="unit-version-label">目标</span>
                              <div class="unit-version-body">
                                <router-link
                                  v-if="session.artifact_id"
                                  class="primary-link unit-version-value"
                                  :to="artifactDetailRoute(session.artifact_id)"
                                  :title="session.artifact_id"
                                >
                                  {{ targetArtifactLabel || shortId(session.artifact_id) }}
                                </router-link>
                                <span v-else class="unit-version-value is-muted">—</span>
                                <div
                                  v-if="unitTargetArtifactMeta || session.artifact_id"
                                  class="unit-version-meta"
                                  :title="session.artifact_id || ''"
                                >
                                  {{ unitTargetArtifactMeta || shortId(session.artifact_id) }}
                                </div>
                              </div>
                            </div>
                            <div class="unit-version-row">
                              <span class="unit-version-label">线上</span>
                              <div class="unit-version-body">
                                <router-link
                                  v-if="unitLiveArtifactId(unit.id)"
                                  class="primary-link unit-version-value"
                                  :to="artifactDetailRoute(unitLiveArtifactId(unit.id))"
                                  :title="unitLiveArtifactId(unit.id)"
                                >
                                  {{ unitLiveArtifactLabel(unit.id) }}
                                </router-link>
                                <span v-else class="unit-version-value is-muted">
                                  {{ versionContextLoading ? '读取中…' : '未读到' }}
                                </span>
                                <div
                                  v-if="unitLiveArtifactMeta(unit.id)"
                                  class="unit-version-meta"
                                  :title="unitLiveArtifactId(unit.id)"
                                >
                                  {{ unitLiveArtifactMeta(unit.id) }}
                                </div>
                              </div>
                            </div>
                            <div class="unit-version-row">
                              <span class="unit-version-label">对照</span>
                              <a-tag
                                v-if="unitArtifactOnLive(unit.id)"
                                size="small"
                                color="green"
                              >已部署</a-tag>
                              <a-tag
                                v-else-if="unitArtifactBehind(unit.id)"
                                size="small"
                                color="orangered"
                              >未部署</a-tag>
                              <span v-else class="is-muted">—</span>
                            </div>
                          </div>

                          <div
                            v-if="!unit._snapshotOnly && unit.access"
                            class="unit-card-access"
                          >
                            <div class="unit-access-row">
                              <span class="unit-access-label">{{ showUnitTrafficWeight ? '入口' : '访问' }}</span>
                              <div class="unit-access-body">
                                <DeployUnitGatewayAccess
                                  :unit="unit"
                                  :shared-entry="showUnitTrafficWeight"
                                  :traffic-percent="unitTrafficWeightPercent(unit)"
                                  :gray-admit="grayAdmitProbe(unit)"
                                />
                              </div>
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

                        <div v-if="active && !unit._snapshotOnly && unitDeployNeedsAction(unit.id)" class="unit-card-foot is-attention" :class="{ 'is-gray-actions': isEphemeralGrayCard(unit) }">
                          <a-button
                            type="primary"
                            :disabled="acting"
                            @click="handleUnitDeployAction(unit.id)"
                          >
                            {{ unitDeployActionLabel(unit.id) }}
                          </a-button>
                          <a-tooltip
                            v-if="isEphemeralGrayCard(unit) && grayWhitelistBlockReason"
                            :content="grayWhitelistBlockReason"
                          >
                            <span class="unit-deploy-disabled-wrap">
                              <a-button type="outline" disabled>配置白名单</a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else-if="isEphemeralGrayCard(unit)"
                            type="outline"
                            :disabled="acting"
                            @click="onActionClick('apply_whitelist')"
                          >
                            配置白名单
                          </a-button>
                          <a-button type="text" class="unit-detail-link" @click="goUnitDetail(unit.id)">
                            详情
                            <icon-right />
                          </a-button>
                        </div>
                        <div v-else-if="active && !unit._snapshotOnly && (canUnitDeploy || canUnitConfig)" class="unit-card-foot" :class="{ 'is-gray-actions': isEphemeralGrayCard(unit) }">
                          <a-tooltip
                            v-if="canUnitDeploy && unitDeployBlockReason(unit)"
                            :content="unitDeployBlockReason(unit)"
                          >
                            <span class="unit-deploy-disabled-wrap">
                              <a-button type="primary" disabled>
                                <template v-if="blueGreenUnitRole(unit) === 'opposite'" #icon><icon-plus /></template>
                                <template v-else-if="blueGreenUnitRole(unit) === 'primary'" #icon><icon-minus /></template>
                                <template v-else #icon><icon-launch /></template>
                                {{ unitDeployPrimaryLabel(unit) }}
                              </a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else-if="canUnitDeploy"
                            type="primary"
                            :disabled="acting"
                            @click="openUnitBlueGreenOrRoll(unit)"
                          >
                            <template v-if="blueGreenUnitRole(unit) === 'opposite'" #icon><icon-plus /></template>
                            <template v-else-if="blueGreenUnitRole(unit) === 'primary'" #icon><icon-minus /></template>
                            <template v-else #icon><icon-launch /></template>
                            {{ unitDeployPrimaryLabel(unit) }}
                          </a-button>
                          <a-button
                            v-if="canUnitConfig"
                            type="outline"
                            :disabled="acting"
                            @click="openRollForUnit(unit.id, 'deploy.config_only')"
                          >
                            仅配置
                          </a-button>
                          <a-tooltip
                            v-if="isEphemeralGrayCard(unit) && grayWhitelistBlockReason"
                            :content="grayWhitelistBlockReason"
                          >
                            <span class="unit-deploy-disabled-wrap">
                              <a-button type="outline" disabled>配置白名单</a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else-if="isEphemeralGrayCard(unit)"
                            type="outline"
                            :disabled="acting"
                            @click="onActionClick('apply_whitelist')"
                          >
                            配置白名单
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
                        <span class="deploy-message" :title="deploySessionFacingMessage(record) || record.message">
                          {{ deploySessionFacingMessage(record) || record.message || '—' }}
                        </span>
                      </template>
                      <template #deploy_time="{ record }">
                        <span class="deploy-time">{{ formatTimelineTime(record.finished_at || record.create_at) }}</span>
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
      :width="rollModalWidth"
      :body-style="{ maxHeight: '56vh', overflowY: 'auto', padding: '16px 20px' }"
    >
      <BlueGreenCapacityPanel
        v-if="pendingAction === 'deploy.scale'"
        ref="capacityPanelRef"
        :deploy-unit-id="rollForm.deploy_unit_id"
        :units="laneUnits"
        :capacity-mode="pendingBlueGreenBatch"
        :capacity-baseline="blueGreenCapacityBaseline"
        :capacity-ceiling="blueGreenCapacityCeiling"
        :capacity-peer-headroom="blueGreenOppositeHeadroom"
        @submit-ready-change="onRollSubmitReadyChange"
      />
      <QuickDeployRollPanel
        v-else-if="pendingAction === 'deploy.roll'"
        ref="quickDeployRef"
        v-model:deploy-unit-id="rollForm.deploy_unit_id"
        :units="laneUnits"
        :environment-name="environmentLabel(session?.environment_id)"
        :session-artifact-id="session?.artifact_id || ''"
        :session-artifact-tag="session?.artifact_tag || targetArtifact?.tag || ''"
        :capacity-mode="pendingBlueGreenBatch"
        :capacity-baseline="blueGreenCapacityBaseline"
        :capacity-ceiling="blueGreenCapacityCeiling"
        :capacity-peer-headroom="blueGreenOppositeHeadroom"
        :lead-text="rollLeadText"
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
            {{ deployUnitSlotRoleLabelForSession(selectedRollUnit.slot_role, session?.session_type) }}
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

    <a-modal v-model:visible="batchVisible" title="继续下一批实例" @ok="submitBatch">
      <p class="batch-modal-lead">
        仅用于分批/逐台：把下一组实例升到新版本。直发滚动已完成后，请改用「确认验证」或「发布成功」。
      </p>
      <a-form layout="vertical">
        <a-form-item label="暂停中的部署" required>
          <a-select v-model="batchForm.service_deploy_id" placeholder="选择要继续的部署">
            <a-option
              v-for="d in batchCandidates"
              :key="d.id"
              :value="d.id"
              :label="batchCandidateLabel(d)"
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

    <a-modal
      v-model:visible="weightVisible"
      :title="grayTrafficCutover ? '切流量观察' : '调整金丝雀权重'"
      ok-text="确认调权"
      :width="520"
      @ok="submitWeight"
    >
      <p v-if="grayTrafficCutover" class="weight-modal-lead">
        左边是当前接流的旧槽，右边是已部署本场版本的主版本槽。把左边的比例降下来，流量就切到新版本。每一档先观察，直到主版本槽
        <strong>100%</strong>，再发布成功。
      </p>
      <p v-else class="weight-modal-lead">
        金丝雀用<strong>少部分流量</strong>抽检即可（常见 5%～20%）。通过后升级主版本槽，再把权重调回
        <strong>0%</strong>——不必放到 100%。
      </p>
      <div class="weight-current-line">
        <span class="weight-current-label">当前网关</span>
        <span class="weight-current-value">
          {{
            trafficObserveLoading
              ? '读取中…'
              : observeWeightText || trafficObserveError || sessionWeightText || '—'
          }}
        </span>
      </div>
      <div class="weight-split-card">
        <div class="weight-split-head">
          <div class="weight-split-side is-canary">
            <span class="weight-split-name">目标 · 金丝雀 slot_b</span>
            <div class="weight-pct-wrap">
              <a-input-number
                v-model="weightForm.weight_percent"
                :min="0"
                :max="100"
                :step="5"
                hide-button
                class="weight-pct-input"
                aria-label="目标金丝雀权重百分比"
              />
              <span class="weight-pct-unit">%</span>
            </div>
          </div>
          <div class="weight-split-side is-stable">
            <span class="weight-split-name">目标 · 主版本 slot_a</span>
            <strong class="weight-split-pct">{{ 100 - weightForm.weight_percent }}%</strong>
          </div>
        </div>
        <p class="weight-target-hint">打开时默认等于上方「当前网关」；改目标后再确认调权。</p>
        <div
          class="weight-split-bar"
          role="img"
          :aria-label="`金丝雀 ${weightForm.weight_percent}%，主版本 ${100 - weightForm.weight_percent}%`"
        >
          <div
            class="weight-split-canary"
            :style="{ width: `${weightForm.weight_percent}%` }"
          />
          <div
            class="weight-split-stable"
            :style="{ width: `${100 - weightForm.weight_percent}%` }"
          />
        </div>
        <a-slider
          v-model="weightForm.weight_percent"
          :min="0"
          :max="100"
          :step="1"
          class="weight-slider"
        />
        <div class="weight-preset-row" role="group" aria-label="常用放量档">
          <button
            v-for="p in weightPresets"
            :key="p"
            type="button"
            class="weight-preset-btn"
            :class="{ 'is-active': weightForm.weight_percent === p }"
            @click="weightForm.weight_percent = p"
          >
            {{ p }}%
          </button>
        </div>
      </div>
      <div class="weight-verify-box">
        <div class="weight-verify-title">调权后怎么验证？</div>
        <ol v-if="grayTrafficCutover" class="weight-verify-list">
          <li>确认后刷新本页「网关权重」，核对主版本槽的比例已经升高。</li>
          <li>用部署单元卡上的访问或「测试连通」看这一档流量。异常就把比例调回去。</li>
          <li>观察通过后继续切，直到主版本槽 100%。然后标发布成功。</li>
        </ol>
        <ol v-else class="weight-verify-list">
          <li>确认后刷新本页「网关权重」，核对比例已生效。</li>
          <li>
            用本页「部署单元」卡上的访问 /「测试连通」确认经网关可达。流量比例以单元卡「流量」与页头网关权重为准，不解读业务响应体。金丝雀通常只需
            <strong>5%～20%</strong> 即可验证。
            <template v-if="canaryBackendHint">
              （金丝雀节点 <code>{{ canaryBackendHint }}</code>）
            </template>
          </li>
          <li>异常调回 <strong>0%</strong>；正常则<strong>升级主版本槽</strong>，再把权重调回 0%（不必放到 100%）。</li>
          <li>权重回到 0% 且主槽已是新版本后，点「确认验证」并发布成功。</li>
        </ol>
      </div>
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

    <a-modal
      v-model:visible="whitelistVisible"
      title="白名单"
      :ok-button-props="{ disabled: !!admitBlockReason }"
      :on-before-ok="submitWhitelist"
    >
      <a-form layout="vertical">
        <p v-if="admitBlockReason" class="whitelist-hint">{{ admitBlockReason }}</p>
        <a-form-item label="key">
          <a-select v-model="whitelistForm.key" placeholder="不选则用网关默认 key" allow-clear>
            <a-option v-for="item in admitKeys" :key="item.name" :value="item.name" :label="item.name" />
          </a-select>
          <template #extra>{{ admitKeyHint }}</template>
        </a-form-item>
        <a-form-item label="这次放行的值">
          <a-textarea v-model="whitelistForm.values" placeholder="每行一个，或用逗号分隔" :auto-size="{ minRows: 3, maxRows: 8 }" />
        </a-form-item>
        <p v-if="admitStatus" class="whitelist-hint">
          当前状态：{{ admitTagText(admitStatus) }}。保存会写入规则并立刻发起同步。已生效后，到下方临时灰度槽点「测网关入口」，带上同一个值。不带头仍走当前线上。
          <router-link v-if="admitRuleLink" class="primary-link" :to="admitRuleLink">查看规则详情</router-link>
        </p>
        <p v-else-if="!admitBlockReason" class="whitelist-hint">保存后到下方临时灰度槽，点「测网关入口」，带上同一个值。已生效之前，带头请求仍留在当前线上。</p>
        <p v-if="admitSyncMessage && admitStatus !== 'effective' && admitStatus !== 'deleted'" class="whitelist-hint" :class="{ 'is-warn': admitSyncFailed }">{{ admitSyncMessage }}</p>
        <div class="whitelist-actions">
          <a-button size="small" :loading="admitRefreshing" @click="refreshAdmitStatus">
            <template #icon><icon-refresh /></template>
            刷新状态
          </a-button>
          <PermAction code="mdeploy.release:write" :disabled="!!syncAdmitBlockReason" :block-reason="syncAdmitBlockReason">
            <template #default="{ disabled }">
              <a-button size="small" :disabled="disabled" @click="syncSessionAdmit">立即同步</a-button>
            </template>
          </PermAction>
          <PermAction code="mdeploy.release:write" :disabled="!!deleteAdmitBlockReason" :block-reason="deleteAdmitBlockReason">
            <template #default="{ disabled }">
              <a-button size="small" status="danger" :disabled="disabled" @click="deleteSessionAdmit">删除规则</a-button>
            </template>
          </PermAction>
        </div>
        <p v-for="item in admitWarnings" :key="item.rule_id" class="whitelist-hint">{{ item.message }}</p>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconApps, IconBulb, IconLaunch, IconLeft, IconLink, IconMinus, IconPlus, IconRefresh, IconRight } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import PermAction from '@/components/PermAction.vue'
import DeployUnitGatewayAccess from '@/components/DeployUnitGatewayAccess.vue'
import BlueGreenCapacityPanel from '@/components/BlueGreenCapacityPanel.vue'
import QuickDeployRollPanel from '@/components/QuickDeployRollPanel.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import ExecutionApprovalHold from '@/components/ExecutionApprovalHold.vue'
import { useAssistant } from '@/composables/useAssistant'
import { useExecutionApprovalHold } from '@/composables/useExecutionApprovalHold'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSessionLiveSync } from '@/composables/useSessionLiveSync'
import { useTabAnchor } from '@/composables/useTabAnchor'
import token from '@/stores/token'
import {
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabelForSession,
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
import { ensureGatewayCatalog, gatewayAdmitStatusLabel } from '@/utils/gateway'
import {
  RELEASE_SESSION_TOOLTIP,
  ensureReleaseSessionCatalog,
  filterDirectAssociatedUnits,
  canPostCompleteRollback,
  isReleaseSessionActive,
  isReleaseSessionRollingBack,
  releaseSessionActionLabel,
  releaseSessionPhaseHintLabel,
  releaseSessionProgressLabel,
  releaseSessionStatusColor,
  releaseSessionStatusLabel,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'
import {
  artifactSelectLabel,
  shortDigest,
  shortDigestHex,
} from '@/utils/artifact'
import {
  canAdvanceDeploy,
  canRedeployAfterFailure,
  canRetryDeploy,
  canSyncDeploy,
  deployAttentionMessage,
  isTerminalDeployStatus,
  notifyServiceDeployCreated,
  pickBlueGreenSides,
  resolveReleaseSessionNextStep,
  resolveSessionEndedGuide,
} from '@/utils/releaseSessionNextStep'
import {
  deploySessionFacingMessage,
  deployStatusColor,
  deployStatusLabel,
  deployStrategyLabel,
  serviceDeployDetailRoute,
  shortDeployId,
  syncDeployToast,
} from '@/utils/serviceDeploy'

const route = useRoute()
const router = useRouter()
const sessionId = computed(() => route.params.id)

const approvalHold = useExecutionApprovalHold({
  scopeKey: () => `release-session:${sessionId.value}`,
  match: (replay) =>
    replay?.scopeKey === `release-session:${sessionId.value}` ||
    String(replay?.url || '').includes(`/release_session/${sessionId.value}/`),
  onExecuted: async () => {
    await loadSession()
    await Promise.all([loadDeploys(), loadLaneUnits(), loadTrafficObserve()])
  },
})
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
/** 蓝绿本批：expand_opposite | shrink_primary | '' */
const pendingBlueGreenBatch = ref('')
const quickDeployRef = ref(null)
const capacityPanelRef = ref(null)
const rollDeployBlockReason = ref('')

const rollForm = reactive({ deploy_unit_id: '', config_release_no: '' })
const batchForm = reactive({ service_deploy_id: '' })
const switchForm = reactive({ to_slot_role: 'green' })
const weightForm = reactive({ weight_percent: 10 })
const weightPresets = [0, 5, 10, 20, 50, 100]
const whitelistForm = reactive({ key: '', values: '' })
const trafficObserve = ref(null)
const trafficObserveLoading = ref(false)
const trafficObserveError = ref('')

const { goBack } = useFootprintBack({ name: 'ReleaseSessionList' })
const assistant = useAssistant()
const { activeTab } = useTabAnchor(['timeline', 'units', 'deploys'], { defaultTab: 'units' })
const active = computed(() => isReleaseSessionActive(session.value?.status))
const canRollback = computed(() => canPostCompleteRollback(session.value?.status))
const rollbackActionLabel = computed(() =>
  session.value?.status === 'rollback_failed' ? '重试回滚' : '回滚',
)
const rollbackBlockReason = computed(() => {
  if (!canRollback.value) return ''
  if (session.value?.rollback_available === false) {
    return String(session.value?.rollback_block_reason || '当前不可回滚').trim()
  }
  return ''
})

const targetArtifact = ref(null)
const artifactById = ref({})
const liveByUnitId = ref({})
const versionContextLoading = ref(false)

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

const UNIT_LEVEL_ACTIONS = ['deploy.roll', 'deploy.scale', 'deploy.config_only']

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

const sessionPhaseLabel = (phase) => {
  const key = String(phase || '').trim().toLowerCase()
  if (key === 'pre') return '预发'
  if (key === 'gray') return '灰度'
  if (key === 'formal') return '正式'
  return key || '阶段'
}

const formalModeUnset = computed(() => {
  const phase = String(session.value?.release_phase || '').trim().toLowerCase()
  const type = String(session.value?.session_type || '').trim()
  return phase === 'formal' && (type === '' || type === 'gray')
})

const completeActionLabel = computed(() => {
  const phases = session.value?.progress?.required_phases || []
  const cur = String(session.value?.release_phase || '').trim().toLowerCase()
  const idx = phases.findIndex((item) => String(item).toLowerCase() === cur)
  if (cur === 'gray' && session.value?.progress?.gray_verified) return '发布成功'
  if ((idx >= 0 && idx + 1 < phases.length) || cur === 'pre' || cur === 'gray') {
    return `完成${sessionPhaseLabel(cur)}`
  }
  return '发布成功'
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
    parts.push(`活跃槽 ${deployUnitSlotRoleLabelForSession(role, s.session_type)}`)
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

function blueGreenDeployTimelineTitle(d, unitLabel) {
  const status = deployStatusLabel(d?.status)
  const text = `${d?.remark || ''} ${d?.message || ''}`
  if (/缩主侧/.test(text)) return `缩主侧 -N · ${status} · ${unitLabel}`
  if (/对侧扩容|对侧 \+N|本场版本/.test(text)) return `对侧 +N · ${status} · ${unitLabel}`
  if (/撤回对侧/.test(text)) return `撤回对侧 · ${status} · ${unitLabel}`
  if (/蓝绿/.test(text)) return `蓝绿调容 · ${status} · ${unitLabel}`
  return `部署 · ${status} · ${unitLabel}`
}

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
  for (const step of s.progress?.process_events || []) {
    if (!step?.at) continue
    events.push({
      key: `step-${step.key}`,
      at: step.at,
      title: step.title,
      desc: step.detail || '',
    })
  }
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
    const facing = deploySessionFacingMessage(d)
    const title = blueGreenDeployTimelineTitle(d, unitLabel)
    const descParts = []
    if (facing) descParts.push(facing)
    else {
      const strategy = deployStrategyLabel(d.strategy)
      descParts.push(`${unitLabel} · ${strategy}`)
    }
    events.push({
      key: `dep-${d.id}`,
      at: d.create_at || d.finished_at || d.update_at,
      title,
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

const artifactDetailRoute = (id) => {
  if (!id) return { name: 'AppArtifactList' }
  return { name: 'AppArtifactDetail', params: { id } }
}

const formatArtifactMeta = (art) => {
  if (!art) return ''
  const parts = []
  if (art.git_ref) parts.push(art.git_ref)
  if (art.git_sha) parts.push(shortDigest(art.git_sha))
  else if (art.digest) parts.push(shortDigestHex(art.digest))
  return parts.filter(Boolean).join(' · ')
}

/** 列表/卡片副文案：制品 id 短码 + commit/digest，避免只显示同名 tag 分不清 */
const formatArtifactIdentity = (art, artifactId, live = null) => {
  const parts = []
  const id = String(artifactId || art?.id || '').trim()
  if (id) parts.push(shortId(id))
  if (art?.git_ref) parts.push(String(art.git_ref).trim())
  if (art?.git_sha) parts.push(shortDigest(art.git_sha))
  else if (art?.digest) parts.push(shortDigestHex(art.digest))
  else if (live?.artifact_digest) parts.push(shortDigestHex(live.artifact_digest))
  return parts.filter(Boolean).join(' · ')
}

const targetArtifactLabel = computed(() => {
  const s = session.value
  if (!s) return ''
  if (targetArtifact.value) return artifactSelectLabel(targetArtifact.value)
  if (s.artifact_tag) return s.artifact_tag
  return s.artifact_id ? shortId(s.artifact_id) : ''
})

const targetArtifactMeta = computed(() =>
  formatArtifactIdentity(targetArtifact.value, session.value?.artifact_id) ||
  formatArtifactMeta(targetArtifact.value),
)

const primaryLiveUnitId = computed(() => {
  const units = (displayUnits.value || []).filter((u) => u && !u._snapshotOnly)
  const receiving = units.find((u) => unitReceivingTraffic(u))
  if (receiving?.id) return receiving.id
  const active = units.find((u) => isActiveSlotUnit(u))
  if (active?.id) return active.id
  if (session.value?.deploy_unit_id) return session.value.deploy_unit_id
  return units[0]?.id || ''
})

const primaryLive = computed(() => {
  const uid = primaryLiveUnitId.value
  return uid ? liveByUnitId.value[uid] || null : null
})

const primaryLiveArtifactId = computed(() => String(primaryLive.value?.artifact_id || '').trim())

const liveArtifactLabel = computed(() => {
  const live = primaryLive.value
  if (!live?.artifact_id) return ''
  const art = artifactById.value[live.artifact_id]
  if (art) return artifactSelectLabel(art)
  if (live.artifact_tag) return live.artifact_tag
  return shortId(live.artifact_id)
})

const liveArtifactMeta = computed(() => {
  const live = primaryLive.value
  if (!live?.artifact_id) return ''
  const art = artifactById.value[live.artifact_id]
  return (
    formatArtifactIdentity(art, live.artifact_id, live) ||
    formatArtifactMeta(art) ||
    (live.artifact_digest ? shortDigestHex(live.artifact_digest) : '')
  )
})

const artifactOnLive = computed(() => {
  const want = String(session.value?.artifact_id || '').trim()
  const live = primaryLiveArtifactId.value
  return Boolean(want && live && want === live)
})

const artifactBehind = computed(() => {
  const want = String(session.value?.artifact_id || '').trim()
  const live = primaryLiveArtifactId.value
  return Boolean(want && live && want !== live)
})

const versionDeployHint = computed(() => {
  if (!session.value?.artifact_id) return '本场未绑定目标制品，无法对照是否已发布。'
  if (versionContextLoading.value) return '正在读取部署单元上的运行版本…'
  const type = session.value?.session_type
  if (type === 'canary') {
    return '金丝雀：部署 slot_b → 小流量抽检（约 5%～20%）→ 升级 slot_a → 权重调回 0% → 确认验证。'
  }
  if (type === 'blue_green') {
    return '蓝绿分批：对侧 +N → 自动权重 → 观察 → 主侧 -N；不要手填切流%。'
  }
  if (String(session.value?.release_phase || '').toLowerCase() === 'gray') {
    if (session.value?.progress?.gray_verified) {
      return '灰度验证已完成。部署主版本槽，切流量并观察，直到新版本承接全部流量，再发布成功。'
    }
    return '灰度阶段：部署临时验证槽并配置白名单。确认之前不切主流量。'
  }
  if (type === 'sequential') {
    return '逐台：启动部署后按批「继续下一批」，全部实例升级后再确认验证。'
  }
  if (artifactOnLive.value) return '线上已是本场目标版本，可确认验证或标「发布成功」结束。'
  if (artifactBehind.value) return '线上还不是本场目标，请先在部署单元「快速部署」。'
  return '尚未读到线上制品，请打开部署单元核对，或先发起一次部署。'
})

const unitLiveArtifactId = (unitId) => String(liveByUnitId.value[unitId]?.artifact_id || '').trim()

const unitLiveArtifactLabel = (unitId) => {
  const live = liveByUnitId.value[unitId]
  if (!live?.artifact_id) return '—'
  const art = artifactById.value[live.artifact_id]
  if (art) return artifactSelectLabel(art)
  if (live.artifact_tag) return live.artifact_tag
  return shortId(live.artifact_id)
}

const unitLiveArtifactMeta = (unitId) => {
  const live = liveByUnitId.value[unitId]
  if (!live?.artifact_id) return ''
  const art = artifactById.value[live.artifact_id]
  return formatArtifactIdentity(art, live.artifact_id, live)
}

const unitTargetArtifactMeta = computed(() =>
  formatArtifactIdentity(targetArtifact.value, session.value?.artifact_id),
)

const unitArtifactOnLive = (unitId) => {
  const want = String(session.value?.artifact_id || '').trim()
  const live = unitLiveArtifactId(unitId)
  return Boolean(want && live && want === live)
}

const unitArtifactBehind = (unitId) => {
  const want = String(session.value?.artifact_id || '').trim()
  const live = unitLiveArtifactId(unitId)
  return Boolean(want && live && want !== live)
}

const handoverUnitId = computed(() => {
  if (session.value?.deploy_unit_id) return session.value.deploy_unit_id
  const units = displayUnits.value || []
  const serving = units.find(
    (u) => u.traffic_binding?.is_active || u.slot_role === 'slot_a' || u.slot_role === 'blue',
  )
  return serving?.id || units[0]?.id || ''
})

const laneUnitGuideContext = computed(() => {
  const units = (displayUnits.value || []).filter((u) => u && !u._snapshotOnly)
  return units.map((u) => ({
    id: u.id,
    name: u.name,
    slot_role: u.slot_role,
    phase: u.phase,
    status: u.status,
    ready_replicas: u.ready_replicas,
    desired_replicas: u.desired_replicas,
    artifactOnLive: unitArtifactOnLive(u.id),
    artifactBehind: unitArtifactBehind(u.id),
    is_active: Boolean(u.traffic_binding?.is_active || isActiveSlotUnit(u)),
    weight: unitTrafficWeightPercent(u),
    _ephemeral: Boolean(u._ephemeral),
  }))
})

const nextStepGuide = computed(() =>
  resolveReleaseSessionNextStep({
    session: session.value,
    deployRows: deployRows.value,
    operationalActions: operationalActions.value,
    extras: {
      artifactOnLive: artifactOnLive.value,
      unitId: handoverUnitId.value || session.value?.deploy_unit_id || '',
      laneUnits: laneUnitGuideContext.value,
      admitStatus: admitStatus.value || session.value?.progress?.admit_status || '',
    },
  }),
)

const sessionEndedGuide = computed(() =>
  resolveSessionEndedGuide(session.value, { unitId: handoverUnitId.value }),
)

const hasFailedDeploy = computed(() => deployRows.value.some((d) => d?.status === 'failed'))

const completeBlockReason = computed(() => {
  if (!active.value) return ''
  if (formalModeUnset.value) {
    return '正式方式还没选。请回到发版单，在这一服务行点「选择正式方式」'
  }
  if (hasFailedDeploy.value) {
    return '存在失败的部署记录，请先重试部署，或将本场标为「发布失败」'
  }
  const running = deployRows.value.find(
    (d) => d && ['pending', 'running', 'paused'].includes(d.status),
  )
  if (running) {
    return '仍有进行中的部署，请等待完成或标「发布失败」后再结束'
  }
  const phase = String(session.value?.release_phase || '').toLowerCase()
  if (phase === 'pre') {
    const deployed = deployRows.value.some((d) => d?.status === 'success') || artifactOnLive.value
    if (!deployed) return '预发槽还没就绪'
  }
  if (session.value?.session_type === 'canary') {
    const weight = Number(session.value?.progress?.canary_weight ?? 0)
    if (weight > 0) {
      return `金丝雀仍在接流（当前 ${weight}%）。请先升级主版本槽，再把权重调回 0% 后发布成功`
    }
    if (!session.value?.progress?.verified) {
      return '请先「确认验证」后再标发布成功'
    }
  }
  if (session.value?.session_type === 'blue_green') {
    const role = String(session.value?.progress?.active_slot_role || '').trim()
    if (!session.value?.progress?.verified) {
      return '请先「确认验证」后再标发布成功'
    }
    if (!role) {
      return '蓝绿办结前需主侧缩到 0（权重会切到对侧），或纠偏切流后再发布成功'
    }
    const baseline = String(session.value?.progress?.baseline_primary_slot_role || '').trim()
    const units = (displayUnits.value || []).filter((u) => u && !u._snapshotOnly)
    const primary =
      (baseline && units.find((u) => String(u.slot_role || '').trim() === baseline)) ||
      units.find((u) => u.is_active === false && String(u.slot_role || '') !== role) ||
      null
    if (primary) {
      const desired = Number(primary.desired_replicas)
      const ready = Number(primary.ready_replicas)
      const d = Number.isFinite(desired) ? desired : 0
      const r = Number.isFinite(ready) ? ready : 0
      if (d > 0 || r > 0) {
        return `主侧「${primary.name || primary.slot_role}」仍有容量（期望 ${d} / Ready ${r}）。请先缩主侧到 0 后再发布成功`
      }
    }
  }
  if (String(session.value?.release_phase || '').toLowerCase() === 'gray') {
    if (session.value?.progress?.gray_verified) {
      if (nextStepGuide.value?.finishRelease) return ''
      return '主版本还没承接全部流量。先部署主版本，切流量并观察，全部切到新版本后再发布成功'
    }
    const admitReady =
      session.value?.progress?.whitelist_applied ||
      String(admitStatus.value || session.value?.progress?.admit_status || '').toLowerCase() === 'effective'
    if (!admitReady) return '白名单还没生效。先保存规则，等状态变成已生效，并在临时槽测通网关入口'
    return '请先「确认验证」，再完成灰度去部署主版本'
  }
  return ''
})

const hasSessionSuccessDeploy = computed(() =>
  deployRows.value.some((d) => d?.status === 'success'),
)

const laneLevelActions = computed(() => {
  const filtered = operationalActions.value.filter((act) => {
    if (UNIT_LEVEL_ACTIONS.includes(act)) return false
    // sync_live 由页面自动轮询；手动兜底仍用「同步运行态」
    if (act === 'sync_live') return false
    if (act === 'ack_verify' && artifactBehind.value && !hasSessionSuccessDeploy.value) {
      if (session.value?.session_type !== 'canary') return false
    }
    if (act === 'ack_verify' && session.value?.session_type === 'canary') {
      const weight = Number(session.value?.progress?.canary_weight ?? 0)
      if (weight > 0) return false
    }
    if (act === 'promote_weight' && session.value?.session_type === 'blue_green') {
      return false
    }
    if (act === 'apply_whitelist' && String(session.value?.release_phase || '').toLowerCase() !== 'gray') {
      return false
    }
    if (
      act === 'switch_traffic' &&
      (formalModeUnset.value ||
        String(session.value?.release_phase || '').toLowerCase() === 'gray' ||
        session.value?.session_type === 'gray')
    ) {
      return false
    }
    if (act === 'deploy.continue_batch') {
      const paused = deployRows.value.some((d) => d?.status === 'paused')
      if (!paused) return false
    }
    return true
  })
  // 蓝绿：同步副本权重优先于切流纠偏
  if (session.value?.session_type === 'blue_green') {
    const rank = (a) => {
      if (a === 'sync_unit_runtime') return 0
      if (a === 'sync_capacity_weights') return 1
      if (a === 'ack_verify') return 2
      if (a === 'switch_traffic') return 9
      return 5
    }
    return [...filtered].sort((a, b) => rank(a) - rank(b))
  }
  return filtered
})


const laneActionLabel = (act) => {
  if (act === 'switch_traffic' && session.value?.session_type === 'blue_green') {
    return '切流纠偏'
  }
  if (act === 'sync_capacity_weights') return '同步副本权重'
  if (act === 'sync_unit_runtime') return '同步运行态'
  if (act === 'sync_live') return '立即同步'
  return releaseSessionActionLabel(act)
}

const canUnitDeploy = computed(() =>
  operationalActions.value.includes('deploy.roll') ||
  operationalActions.value.includes('deploy.scale'),
)
const canUnitConfig = computed(() => operationalActions.value.includes('deploy.config_only'))

const actionSectionDesc = computed(() => {
  const type = session.value?.session_type
  if (type === 'direct') {
    return '对绑定部署单元执行扩缩或配置发布；每次动作产生审计子记录。'
  }
  if (type === 'blue_green') {
    const b = Number(session.value?.progress?.baseline_primary_replicas)
    const baseline = Number.isFinite(b) && b > 0 ? Math.round(b) : 0
    const envelope = baseline
      ? `容量信封开场基线 B=${baseline}：对侧 ≤ B；缩主侧后合计 ≥ B（可缩量受对侧已有容量限制）；对侧盖住 B 后主侧才可到 0。`
      : '容量信封：对侧 ≤ 开场基线 B；缩主侧后合计 ≥ B；对侧盖住 B 后主侧才可到 0。'
    return `蓝绿分批：对侧首次落地用「部署」；之后 +N/-N 用「副本调整」（只改副本）。Ready 后平台自动按副本改网关权重。切流仅作纠偏。${envelope}`
  }
  if (type === 'canary') {
    return '金丝雀：先部署 slot_b → 小流量抽检 → 升级 slot_a → 权重调回 0% → 确认验证。'
  }
  if (String(session.value?.release_phase || '').toLowerCase() === 'gray') {
    if (session.value?.progress?.gray_verified) {
      return '灰度验证已完成。部署主版本槽，切流量并观察，直到新版本承接全部流量，再发布成功。'
    }
    return '灰度阶段：把目标版本部署到临时验证槽，再配置白名单。确认之前不切主流量。'
  }
  if (type === 'sequential') {
    return '逐台：启动分批部署后，每批完成点「继续下一批」，直到全部实例为新版本。'
  }
  return '对泳道内各部署单元分别扩缩/部署；切流与调权作用于整条泳道。'
})

const showPhaseHint = computed(() => Boolean(releaseSessionPhaseHintLabel(session.value?.progress?.phase_hint)))

const grayAdmitVisible = computed(() => String(session.value?.release_phase || '').toLowerCase() === 'gray')

function admitTagText(status) {
  if (!status) return '未写入'
  return gatewayAdmitStatusLabel(status)
}

function admitTagColor(status) {
  if (status === 'effective') return 'green'
  if (status === 'deleted') return 'gray'
  return 'orangered'
}
const grayTrafficCutover = computed(
  () =>
    String(session.value?.release_phase || '').toLowerCase() === 'gray' &&
    Boolean(session.value?.progress?.gray_verified),
)
const showCanaryWeight = computed(() => session.value?.session_type === 'canary' || grayTrafficCutover.value)
const showActiveSlot = computed(() =>
  ['blue_green', 'canary', 'gray'].includes(session.value?.session_type),
)
const showTrafficObserve = computed(() =>
  ['blue_green', 'canary', 'gray'].includes(session.value?.session_type) && Boolean(session.value?.lane_id),
)
const showUnitTrafficWeight = computed(() =>
  ['blue_green', 'canary', 'gray'].includes(String(session.value?.session_type || '')),
)
const observeWeightText = computed(() => formatTrafficWeights(trafficObserve.value?.weights))

const sessionWeightText = computed(() => {
  if (session.value?.session_type !== 'canary') return ''
  const w = Number(session.value?.progress?.canary_weight ?? 0)
  return `会话记录 slot_b=${w}% · slot_a=${100 - w}%`
})

/** 当前金丝雀权重：优先网关 observe，否则会话 progress。 */
const currentCanaryWeightPercent = () => {
  const weights = trafficObserve.value?.weights
  if (weights && typeof weights === 'object') {
    const raw = weights.slot_b ?? weights.canary
    const n = Number(raw)
    if (Number.isFinite(n)) return Math.min(100, Math.max(0, Math.round(n)))
  }
  const cur = Number(session.value?.progress?.canary_weight ?? 0)
  if (Number.isFinite(cur)) return Math.min(100, Math.max(0, Math.round(cur)))
  return 0
}

const unitTrafficWeightPercent = (unit) => {
  if (!unit || unit._snapshotOnly) return null
  const role = String(unit.slot_role || '').trim()
  if (!role) return null
  const weights = trafficObserve.value?.weights
  if (weights && typeof weights === 'object') {
    const aliases = [role]
    if (role === 'slot_b') aliases.push('canary')
    if (role === 'canary') aliases.push('slot_b')
    if (role === 'slot_a') aliases.push('stable', 'main', 'blue')
    if (role === 'green') aliases.push('slot_b')
    if (role === 'blue') aliases.push('slot_a')
    for (const key of aliases) {
      if (weights[key] == null) continue
      const n = Number(weights[key])
      if (Number.isFinite(n)) return Math.min(100, Math.max(0, Math.round(n)))
    }
  }
  if (session.value?.session_type === 'canary') {
    const canary = Number(session.value?.progress?.canary_weight)
    if (!Number.isFinite(canary)) return null
    const c = Math.min(100, Math.max(0, Math.round(canary)))
    if (role === 'slot_b' || role === 'canary') return c
    if (role === 'slot_a' || role === 'stable' || role === 'main') return 100 - c
  }
  return null
}

function isEphemeralGrayCard(unit) {
  return Boolean(unit?._ephemeral) && grayAdmitVisible.value && !unit?._snapshotOnly
}

const grayWhitelistBlockReason = computed(() => admitBlockReason.value || '')

const grayAdmitChipText = computed(() => {
  const status = String(admitStatus.value || session.value?.progress?.admit_status || '').trim()
  if (!status) return '白名单未保存'
  const label = gatewayAdmitStatusLabel(status)
  return label && label !== status ? `白名单${label}` : '白名单未生效'
})

const grayAdmitChipClass = computed(() => {
  const status = String(admitStatus.value || session.value?.progress?.admit_status || '').trim()
  if (status === 'effective') return 'is-live'
  if (!status || status === 'deleted') return ''
  return 'is-pending'
})

function grayAdmitProbe(unit) {
  if (String(session.value?.release_phase || '').toLowerCase() !== 'gray') return null
  const ephemeralId = String(session.value?.progress?.ephemeral_gray_unit_id || '').trim()
  if (!ephemeralId || unit?.id !== ephemeralId) return null
  const savedKey = String(whitelistForm.key || '').trim()
  const fallback = (admitKeys.value || []).find((item) => item.default && item.name)
  const values = String(whitelistForm.values || '')
    .split(/[\n,;]+/)
    .map((item) => item.trim())
    .filter(Boolean)
  return {
    key: savedKey || String(fallback?.name || '').trim(),
    values,
    status: admitStatus.value || session.value?.progress?.admit_status || '',
  }
}

const unitTrafficWeightText = (unit) => {
  if (isEphemeralGrayCard(unit)) return '不接流'
  if (trafficObserveLoading.value && unitTrafficWeightPercent(unit) == null) return '…'
  const w = unitTrafficWeightPercent(unit)
  if (w == null) return '—'
  return `${w}%`
}

const unitReceivingTraffic = (unit) => {
  const w = unitTrafficWeightPercent(unit)
  if (w != null) return w > 0
  return isActiveSlotUnit(unit)
}

const unitTrafficChipLabel = (unit) => {
  const w = unitTrafficWeightPercent(unit)
  if (w != null && w > 0) return `接流 ${w}%`
  return '接流中'
}

const canaryBackendHint = computed(() => {
  const units = displayUnits.value || []
  const canary =
    units.find((u) => String(u.slot_role || '').trim() === 'slot_b') ||
    units.find((u) => String(u.slot_role || '').trim() === 'canary')
  return String(canary?.traffic_binding?.backend_ref || canary?.backend_ref || '').trim()
})

const onWeightModalOpen = async (preferred) => {
  const useExplicit =
    preferred === 0 || (typeof preferred === 'number' && Number.isFinite(preferred))
  if (useExplicit) {
    weightForm.weight_percent = Math.min(100, Math.max(0, Number(preferred)))
  } else {
    weightForm.weight_percent = currentCanaryWeightPercent()
  }
  await loadTrafficObserve()
  // 无显式目标时，以刚读到的网关为准，避免会话账本滞后造成「以为上次是 15%」
  if (!useExplicit) {
    weightForm.weight_percent = currentCanaryWeightPercent()
  }
}
const showLastAction = computed(() => Boolean(session.value?.progress?.last_action))

const ephemeralUnitName = computed(() => {
  const id = session.value?.progress?.ephemeral_gray_unit_id
  if (!id) return ''
  const unit = laneUnits.value.find((u) => u.id === id)
  return unit?.name || ''
})

const unitsEmptyDesc = computed(() => {
  if (showingSnapshotsOnly.value) return '无 live 单元，且发布结束时未留下快照'
  if (!active.value && trafficOpCount.value > 0 && unitSnapshotCount.value === 0) {
    return '发布结束前未留单元快照；切流/调权过程请看「过程」Tab'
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
  if (pendingAction.value === 'deploy.scale') {
    if (pendingBlueGreenBatch.value === 'expand_opposite') return '蓝绿：对侧 +N'
    if (pendingBlueGreenBatch.value === 'shrink_primary') return '蓝绿：缩主侧 -N'
    return '副本调整'
  }
  if (pendingBlueGreenBatch.value === 'expand_opposite') return '蓝绿：部署并对侧 +N'
  return '快速部署'
})

const rollModalWidth = computed(() => {
  if (pendingAction.value === 'deploy.config_only') return '480px'
  if (pendingAction.value === 'deploy.scale') return '440px'
  return '520px'
})

const rollLeadText = computed(() => {
  if (pendingBlueGreenBatch.value === 'expand_opposite') {
    return '对侧首次落地本场制品并设定本批副本。Ready 后平台按就绪占比自动改网关权重。'
  }
  return '发布会话内快速部署：本场制品已固定，确认策略后执行 rollout，并记入本会话子部署记录。'
})

const rollModalOkText = computed(() => {
  if (pendingAction.value === 'deploy.config_only') return '确认发布'
  if (pendingAction.value === 'deploy.scale') {
    if (pendingBlueGreenBatch.value === 'expand_opposite') return '确认扩对侧'
    if (pendingBlueGreenBatch.value === 'shrink_primary') return '确认缩主侧'
    return '确认调整'
  }
  if (pendingBlueGreenBatch.value === 'expand_opposite') return '确认部署并扩对侧'
  return '开始部署'
})

const rollSubmitBlockReason = computed(() => {
  if (pendingAction.value === 'deploy.config_only') {
    if (!rollForm.deploy_unit_id) return '请选择部署单元'
    if (!String(rollForm.config_release_no || '').trim()) return '请填写配置发布号'
    return ''
  }
  if (pendingAction.value === 'deploy.roll' || pendingAction.value === 'deploy.scale') {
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

const batchCandidateLabel = (d) => {
  if (!d) return ''
  const unit = laneUnits.value.find((u) => u.id === d.deploy_unit_id)
  const unitName = unit?.name || shortId(d.deploy_unit_id) || '部署单元'
  const strategy = deployStrategyLabel(d.strategy) || d.strategy || '分批'
  return `${unitName} · ${deployStatusLabel(d.status)} · ${strategy}`
}

const switchSlotOptions = computed(() => {
  const roles = new Set()
  for (const u of laneUnits.value) {
    if (u?._ephemeral) continue
    const role = String(u?.slot_role || '').trim()
    if (!role || role === 'gray' || role === 'pre_release') continue
    roles.add(role)
  }
  const values = roles.size ? [...roles] : ['slot_a', 'slot_b']
  return values.map((value) => ({
    value,
    label: deployUnitSlotRoleLabelForSession(value, session.value?.session_type),
  }))
})

const deployColumns = [
  { title: 'ID', slotName: 'id', width: 96 },
  { title: '单元', slotName: 'deploy_unit_id', width: 140, ellipsis: true },
  { title: '状态', slotName: 'status', width: 88 },
  { title: '说明', slotName: 'message', ellipsis: true, minWidth: 220 },
  { title: '时间', slotName: 'deploy_time', width: 148 },
  { title: '操作', slotName: 'deploy_actions', width: 200, align: 'center' },
]

const unitOptionLabel = (u) => {
  if (!u) return ''
  const slot = deployUnitSlotRoleLabelForSession(u.slot_role, session.value?.session_type)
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
  if (d.status === 'paused' && operationalActions.value.includes('deploy.continue_batch')) return '继续下一批'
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

const executeGuideAction = async (action, guide = {}, which = 'primary') => {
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
  if (action === 'tab_units') {
    activeTab.value = 'units'
    return
  }
  if (action === 'sync_live') {
    await syncLiveNow()
    return
  }
  if (action === 'sync_unit_runtime') {
    await syncLaneRuntime()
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
  if (action === 'redeploy_unit') {
    const useSecondary = which === 'secondary' && guide.secondaryUnitId
    const unitId = useSecondary ? guide.secondaryUnitId : guide.unitId
    if (!unitId) return
    const unit = (displayUnits.value || []).find((u) => u.id === unitId)
    if (unit && session.value?.session_type === 'blue_green') {
      const resolved = resolveBlueGreenUnitAction(unit)
      await openRollForUnit(unitId, resolved.action, { blueGreenBatch: resolved.blueGreenBatch })
      return
    }
    const batch = useSecondary
      ? guide.secondaryBlueGreenBatch || ''
      : guide.blueGreenBatch || ''
    await openRollForUnit(unitId, 'deploy.roll', { blueGreenBatch: batch })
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
  executeGuideAction(guide.primaryAction, guide, 'primary')
}

const handleNextStepSecondary = () => {
  const guide = nextStepGuide.value
  if (!guide?.secondaryAction) return
  executeGuideAction(guide.secondaryAction, guide, 'secondary')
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

const syncLaneRuntime = async () => {
  const ok = await runAction({ action: 'sync_unit_runtime' })
  if (ok) {
    activeTab.value = 'units'
  }
}

const syncLiveNow = async () => {
  const ok = await runAction({ action: 'sync_live' })
  if (ok) {
    activeTab.value = 'units'
  }
}

const syncOneDeploy = async (record, { quiet = false } = {}) => {
  if (!record?.id) return null
  try {
    const next = await API.mdeploy.SyncServiceDeploy(record.id)
    if (!quiet) {
      const toast = syncDeployToast(next || record)
      if (toast.type === 'warning') Message.warning(toast.text)
      else Message.success(toast.text)
    }
    // Sync 只改部署行；会话水合的 deploys 要重拉，否则界面仍停在 running。
    await loadSession({ quiet: true })
    return next
  } catch (e) {
    if (!quiet) Message.error(e?.message || '同步失败')
    return null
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
    Message.success('已继续下一批')
    await Promise.all([loadDeploys(), loadLaneUnits()])
  } catch (e) {
    Message.error(e?.message || '推进失败')
  }
}

const openRollForUnit = async (unitId, action, opts = {}) => {
  pendingAction.value = action
  pendingBlueGreenBatch.value = opts.blueGreenBatch || ''
  rollForm.deploy_unit_id = unitId
  rollDeployBlockReason.value = ''
  rollVisible.value = true
  if (action === 'deploy.roll') {
    await nextTick()
    await quickDeployRef.value?.init?.()
  }
}

const inferBlueGreenBatchForUnit = (unit) => {
  if (session.value?.session_type !== 'blue_green' || !unit?.id) return ''
  const role = blueGreenUnitRole(unit)
  if (role === 'primary') return 'shrink_primary'
  if (role === 'opposite') return 'expand_opposite'
  return ''
}

/** 蓝绿：对侧未落地 → 快速部署；已落地 / 缩主侧 → 副本调整。 */
const resolveBlueGreenUnitAction = (unit) => {
  const batch = inferBlueGreenBatchForUnit(unit)
  if (!batch) return { action: 'deploy.roll', blueGreenBatch: '' }
  if (batch === 'expand_opposite' && !unitArtifactOnLive(unit.id)) {
    return { action: 'deploy.roll', blueGreenBatch: batch }
  }
  return { action: 'deploy.scale', blueGreenBatch: batch }
}

/** 蓝绿容量角色：只认 baseline_primary，不随接流翻转；两侧制品可纠偏误钉。 */
const blueGreenSides = computed(() => {
  if (session.value?.session_type !== 'blue_green') {
    return { primary: null, opposite: null }
  }
  const units = (displayUnits.value || []).filter((u) => u && !u._snapshotOnly)
  const baseline = String(session.value?.progress?.baseline_primary_slot_role || '').trim()
  const active = String(session.value?.progress?.active_slot_role || '').trim()
  const enriched = units.map((u) => ({
    ...u,
    is_active: Boolean(u.traffic_binding?.is_active || isActiveSlotUnit(u)),
    artifactOnLive: unitArtifactOnLive(u.id),
  }))
  let { primary, opposite } = pickBlueGreenSides(enriched, baseline, active)

  // baseline 缺失：接流更多的一侧若已是本场制品、另一侧未部署 → 接流侧是新侧，对侧才是主版本侧
  if (!baseline && primary && opposite) {
    const pOn = unitArtifactOnLive(primary.id)
    const oOn = unitArtifactOnLive(opposite.id)
    if (pOn && !oOn) {
      ;[primary, opposite] = [opposite, primary]
    }
  }

  // baseline 误钉成接流新侧：该侧已是本场制品，另一侧仍是旧制品
  if (baseline && active && baseline === active && primary && opposite) {
    const pOn = unitArtifactOnLive(primary.id)
    const oOn = unitArtifactOnLive(opposite.id)
    if (pOn && !oOn) {
      ;[primary, opposite] = [opposite, primary]
    }
  }

  // 仍认不出时：按 blue/green 对落下，接流侧优先作主侧（开场常见）
  if (!primary || !opposite) {
    const serving = enriched.filter((u) => {
      const r = String(u.slot_role || '').trim()
      return r === 'blue' || r === 'green' || r === 'slot_a' || r === 'slot_b'
    })
    if (serving.length >= 2) {
      primary =
        (baseline && serving.find((u) => String(u.slot_role || '').trim() === baseline)) ||
        serving.find((u) => u.is_active) ||
        serving[0]
      opposite = serving.find((u) => u.id !== primary?.id) || null
    }
  }

  return { primary, opposite }
})

/** 开场容量信封 B：优先会话钉死值，否则用当前主侧 headroom 回退展示。 */
const blueGreenCapacityBaseline = computed(() => {
  if (session.value?.session_type !== 'blue_green') return 0
  const pinned = Number(session.value?.progress?.baseline_primary_replicas)
  if (Number.isFinite(pinned) && pinned > 0) return Math.round(pinned)
  const primary = blueGreenSides.value.primary
  if (!primary) return 0
  const d = Number(primary.desired_replicas)
  const r = Number(primary.ready_replicas)
  const desired = Number.isFinite(d) && d >= 0 ? d : 0
  const ready = Number.isFinite(r) && r >= 0 ? r : 0
  return Math.max(desired, ready)
})

const blueGreenCapacityCeiling = computed(() => blueGreenCapacityBaseline.value)

/** 对侧 Ready 容量，供缩主侧合计下界钳制（未 Ready 的期望不算已承接）。 */
const blueGreenOppositeHeadroom = computed(() => {
  const opp = blueGreenSides.value.opposite
  if (!opp) return 0
  const r = Number(opp.ready_replicas)
  return Number.isFinite(r) && r > 0 ? Math.round(r) : 0
})

const unitReplicasSettled = (unit) => {
  if (!unit) return false
  const d = Number(unit.desired_replicas)
  const r = Number(unit.ready_replicas)
  const desired = Number.isFinite(d) ? Math.round(d) : 0
  const ready = Number.isFinite(r) ? Math.round(r) : 0
  return ready === desired
}

const blueGreenBothSettled = computed(() => {
  const { primary, opposite } = blueGreenSides.value
  if (!primary || !opposite) return false
  return unitReplicasSettled(primary) && unitReplicasSettled(opposite)
})

const blueGreenUnitRole = (unit) => {
  if (!unit?.id || session.value?.session_type !== 'blue_green') return ''
  const { primary, opposite } = blueGreenSides.value
  if (primary?.id === unit.id) return 'primary'
  if (opposite?.id === unit.id) return 'opposite'
  return ''
}

const unitDeployBlockReason = (unit) => {
  if (session.value?.session_type !== 'blue_green' || !unit?.id) return ''
  const role = blueGreenUnitRole(unit)
  if (!role) return ''
  if (blueGreenBothSettled.value) return ''
  const { primary, opposite } = blueGreenSides.value
  const fmt = (u) => {
    const d = Number(u?.desired_replicas)
    const r = Number(u?.ready_replicas)
    return `${Number.isFinite(r) ? Math.round(r) : 0}/${Number.isFinite(d) ? Math.round(d) : 0}`
  }
  if (role === 'primary') {
    if (!unitReplicasSettled(opposite)) {
      return `对侧尚未稳定（Ready ${fmt(opposite)}），请等待扩容就绪后再缩主侧`
    }
    if (!unitReplicasSettled(primary)) {
      return `主侧上一批缩容尚未完成（Ready ${fmt(primary)}），请等待旧节点降完`
    }
  }
  if (role === 'opposite') {
    if (!unitReplicasSettled(opposite)) {
      return `对侧上一批尚未稳定（Ready ${fmt(opposite)}），请等待后再继续 +N`
    }
    if (!unitReplicasSettled(primary)) {
      return `主侧缩容尚未完成（Ready ${fmt(primary)}），请等待旧节点降完后再 +N`
    }
  }
  return ''
}

const unitDeployPrimaryLabel = (unit) => {
  if (session.value?.session_type === 'blue_green') {
    const role = blueGreenUnitRole(unit)
    if (role === 'primary') return '缩主侧 -N'
    if (role === 'opposite') {
      return unitArtifactOnLive(unit.id) ? '对侧 +N' : '部署并对侧 +N'
    }
  }
  return '快速部署'
}

const openUnitBlueGreenOrRoll = async (unit) => {
  const reason = unitDeployBlockReason(unit)
  if (reason) {
    Message.warning(reason)
    return
  }
  const { action, blueGreenBatch } = resolveBlueGreenUnitAction(unit)
  await openRollForUnit(unit.id, action, { blueGreenBatch })
}

const openRollModal = async (action) => {
  pendingAction.value = action
  pendingBlueGreenBatch.value = ''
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

const loadVersionContext = async () => {
  const s = session.value
  if (!s) {
    targetArtifact.value = null
    liveByUnitId.value = {}
    return
  }
  versionContextLoading.value = true
  try {
    const units = laneUnits.value.length
      ? laneUnits.value
      : (s.deploy_unit_id ? [{ id: s.deploy_unit_id, workload_spec: {} }] : [])
    const liveMap = {}
    const needIds = new Set()
    if (s.artifact_id) needIds.add(String(s.artifact_id).trim())

    await Promise.all(
      units.map(async (u) => {
        if (!u?.id) return
        let artId = String(u.workload_spec?.artifact_id || '').trim()
        let tag = String(u.workload_spec?.artifact_tag || '').trim()
        let digest = String(u.workload_spec?.artifact_digest || '').trim()
        try {
          const resp = await API.mdeploy.ServiceDeployList({
            deploy_unit_id: u.id,
            status: 'success',
            page_size: 20,
            page_number: 1,
          })
          const row = (resp?.items || []).find((item) => {
            if (item?.spec_snapshot?.scale_only) return false
            return String(item?.artifact_id || '').trim()
          })
          if (row?.artifact_id) {
            artId = String(row.artifact_id).trim()
            tag = String(row.artifact_tag || tag || '').trim()
            digest = String(row.artifact_digest || digest || '').trim()
          }
        } catch {
          /* keep workload_spec fallback */
        }
        liveMap[u.id] = {
          artifact_id: artId,
          artifact_tag: tag,
          artifact_digest: digest,
        }
        if (artId) needIds.add(artId)
      }),
    )

    const cache = { ...artifactById.value }
    await Promise.all(
      [...needIds].map(async (id) => {
        if (!id || cache[id]) return
        try {
          cache[id] = await API.flow.ArtifactDetail(id)
        } catch {
          /* ignore missing artifact */
        }
      }),
    )
    artifactById.value = cache
    targetArtifact.value = s.artifact_id ? cache[s.artifact_id] || null : null
    liveByUnitId.value = liveMap
  } finally {
    versionContextLoading.value = false
  }
}

const loadLaneUnits = async () => {
  const s = session.value
  if (!s) {
    laneUnits.value = []
    return
  }
  laneUnitsLoading.value = true
  try {
    // 有泳道时必须拉全侧（蓝绿/金丝雀）；勿因 deploy_unit_id 早退只剩单卡，否则 Ready≠Desired 自动同步会漏对侧
    if (s.lane_id) {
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
      const pinnedId = String(s.deploy_unit_id || '').trim()
      if (pinnedId && !items.some((u) => u.id === pinnedId)) {
        try {
          const du = await API.mdeploy.DeployUnitDetail(pinnedId)
          if (du?.id) items.push(du)
        } catch {
          /* pinned unit may be gone */
        }
      }
      laneUnits.value = items
      return
    }
    if (s.deploy_unit_id) {
      try {
        const du = await API.mdeploy.DeployUnitDetail(s.deploy_unit_id)
        laneUnits.value = du?.id ? [du] : []
      } catch {
        laneUnits.value = []
      }
      return
    }
    const resp = await API.mdeploy.DeployUnitList({
      service_id: s.service_id,
      environment_id: s.environment_id,
      page_size: 100,
    })
    laneUnits.value = filterDirectAssociatedUnits(resp?.items || [])
  } catch {
    laneUnits.value = []
  } finally {
    laneUnitsLoading.value = false
    loadTrafficObserve()
    loadVersionContext()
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

const loadSession = async ({ quiet = false } = {}) => {
  if (!quiet) loading.value = true
  try {
    session.value = await API.mdeploy.ReleaseSessionDetail(sessionId.value)
    await Promise.all([loadDeploys(), loadLaneUnits()])
    if (String(session.value?.release_phase || '').toLowerCase() === 'gray') {
      await loadAdmitForm()
    }
    if (laneUnits.value.length === 1) {
      rollForm.deploy_unit_id = laneUnits.value[0].id
    }
    const firstSlot = switchSlotOptions.value[0]?.value
    if (firstSlot) switchForm.to_slot_role = firstSlot
  } catch (e) {
    if (!quiet) Message.error(e?.message || '加载失败')
  } finally {
    if (!quiet) loading.value = false
  }
}

const refreshSession = async () => {
  await loadSession()
}

const { needsLiveSync, liveSyncing } = useSessionLiveSync({
  sessionId: () => sessionId.value,
  session,
  deployRows,
  laneUnits,
  reloadSession: loadSession,
})

const goPipelineRun = async () => {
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

const actionApprovalLabel = (payload) => {
  const action = String(payload?.action || '').trim()
  if (action === 'promote_weight') {
    const w = Number(payload?.weight_percent)
    return Number.isFinite(w) ? `金丝雀调权到 ${w}%` : '金丝雀调权'
  }
  if (action === 'switch_traffic') {
    const slot = String(payload?.to_slot_role || '').trim()
    return slot ? `切流到 ${slot}` : '切流'
  }
  if (action === 'apply_whitelist') return '应用灰度白名单'
  if (action === 'sync_gateway_tag') return '同步网关染色'
  return releaseSessionActionLabel(action) || action || '发布场次动作'
}

const runAction = async (payload) => {
  acting.value = true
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
      const stillOpen = ['open', 'awaiting_user'].includes(session.value?.status)
      if (!stillOpen) {
        Message.success('本场发布已成功结束')
      } else if (String(session.value?.release_phase || '').toLowerCase() === 'formal') {
        Message.success('这一阶段已完成，进入正式。接着把主版本发出去')
      } else if (session.value?.message) {
        Message.info(session.value.message)
      } else {
        Message.success('这一阶段已完成，会话继续')
      }
    }
    if (payload.action === 'sync_capacity_weights') {
      await loadTrafficObserve()
      Message.success('已按 Ready 同步副本权重')
    }
    if (payload.action === 'sync_unit_runtime') {
      await loadTrafficObserve()
      Message.success('已同步运行态（Ready/Desired）并更新权重')
    }
    if (payload.action === 'sync_live') {
      await loadTrafficObserve()
      Message.success(session.value?.message || '现场已同步')
    }
    return true
  } catch (e) {
    if (
      approvalHold.capture(e, {
        method: 'POST',
        url: `/api/devops-server/v1/release_session/${sessionId.value}/action`,
        body: payload,
        label: actionApprovalLabel(payload),
        actionKey: String(payload?.action || ''),
      })
    ) {
      return false
    }
    Message.error(e?.message || e?.response?.data?.message || '操作失败')
    return false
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
    const preferZero = String(nextStepGuide.value?.primaryLabel || '').includes('0%')
    onWeightModalOpen(preferZero ? 0 : undefined)
    weightVisible.value = true
    return
  }
  if (act === 'apply_whitelist') {
    whitelistVisible.value = true
    await loadAdmitForm()
    return
  }
  if (act === 'sync_capacity_weights') {
    const ok = await runAction({ action: 'sync_capacity_weights' })
    if (ok) {
      await loadTrafficObserve()
    }
    return
  }
  if (act === 'sync_unit_runtime') {
    await syncLaneRuntime()
    return
  }
  if (act === 'sync_live') {
    await syncLiveNow()
    return
  }
  if (act === 'sync_gateway_tag') {
    const ok = await runAction({ action: 'sync_gateway_tag' })
    if (ok) Message.success('已同步网关入口染色 Header')
    return
  }
  if (act === 'deploy.continue_batch') {
    const paused =
      batchCandidates.value.find((d) => d.status === 'paused') || batchCandidates.value[0]
    if (!paused?.id) {
      Message.warning(
        '当前没有暂停中的分批部署。直发完成后请「确认验证」，再点「发布成功」结束本场。',
      )
      return
    }
    batchForm.service_deploy_id = paused.id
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

  if (pendingAction.value === 'deploy.scale') {
    const panel = capacityPanelRef.value
    const blockReason = panel?.getSubmitBlockReason?.() || ''
    if (blockReason) {
      Message.warning(blockReason)
      return
    }
    const extra = panel?.getPayload?.() || {}
    if (extra.target_replicas == null) {
      Message.warning('请设置本批目标副本')
      return
    }
    rollVisible.value = false
    await runAction({
      action: 'deploy.scale',
      deploy_unit_id: rollForm.deploy_unit_id,
      target_replicas: extra.target_replicas,
    })
    activeTab.value = 'deploys'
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
  const target = Number(weightForm.weight_percent)
  if (!Number.isFinite(target) || target < 0 || target > 100) {
    Message.warning('请填写 0～100 的权重')
    return
  }
  weightVisible.value = false
  const ok = await runAction({ action: 'promote_weight', weight_percent: target })
  if (!ok) return
  activeTab.value = 'units'
  await loadTrafficObserve()
  if (target <= 0) {
    Message.info('权重已回 0%：流量回到主版本槽。确认主槽已是新版本后，可「确认验证」并发布成功。')
  } else if (target >= 50) {
    Message.success(
      `已调到金丝雀 ${target}%。可在下方部署单元卡「测试连通」抽检；通过后升级主版本槽，再把权重调回 0%。`,
    )
  } else {
    Message.success(
      `已调到金丝雀 ${target}%。请刷新「网关权重」，并用部署单元卡上的访问 /「测试连通」抽检。`,
    )
  }
}

const admitKeys = ref([])
const admitBlockReason = ref('')
const admitStatus = ref('')
const admitRuleId = ref('')
const admitGatewayId = ref('')
const admitSyncMessage = ref('')
const admitSyncFailed = ref(false)
const admitRefreshing = ref(false)
const admitWarnings = ref([])
const syncAdmitBlockReason = computed(() => {
  if (admitBlockReason.value) return admitBlockReason.value
  if (!admitStatus.value) return '还没有规则，先保存这次放行的值'
  return ''
})
const deleteAdmitBlockReason = computed(() => {
  if (admitBlockReason.value) return admitBlockReason.value
  if (!admitStatus.value) return '还没有规则'
  if (admitStatus.value === 'delete_pending' || admitStatus.value === 'deleted') return '已经标记删除，等插件确认'
  return ''
})
const admitKeyHint = computed(() => {
  const hit = admitKeys.value.find((item) => item.name === whitelistForm.key)
  if (hit?.description) return hit.description
  const fallback = admitKeys.value.find((item) => item.default)
  return fallback ? `不选则使用默认 key ${fallback.name}。${fallback.description || ''}` : 'key 由网关登记，不能在这里新造名字'
})

const admitRuleLink = computed(() => {
  if (!admitRuleId.value || !admitGatewayId.value) return null
  return { name: 'GatewayAdmitRule', params: { id: admitGatewayId.value, ruleId: admitRuleId.value } }
})

function applyAdmitIdentity(form) {
  admitRuleId.value = form?.rule?.id || ''
  admitGatewayId.value = form?.gateway_id || ''
}

const loadAdmitForm = async () => {
  admitWarnings.value = []
  try {
    const form = await API.mdeploy.ReleaseSessionAdmit(sessionId.value)
    admitKeys.value = form?.keys || []
    admitBlockReason.value = form?.block_reason || ''
    admitStatus.value = form?.rule?.status || ''
    applyAdmitIdentity(form)
    admitSyncMessage.value = form?.sync_message || ''
    admitSyncFailed.value = !!form?.sync_failed
    whitelistForm.key = form?.rule?.key || ''
    whitelistForm.values = (form?.rule?.values || []).join('\n')
  } catch (err) {
    admitBlockReason.value = err?.message || '加载白名单失败'
  }
}

const refreshAdmitStatus = async () => {
  admitRefreshing.value = true
  try {
    const form = await API.mdeploy.ReleaseSessionAdmit(sessionId.value)
    admitStatus.value = form?.rule?.status || ''
    applyAdmitIdentity(form)
    admitSyncMessage.value = form?.sync_message || ''
    admitSyncFailed.value = !!form?.sync_failed
    admitBlockReason.value = form?.block_reason || ''
  } catch (err) {
    Message.error(err?.message || '刷新状态失败')
  } finally {
    admitRefreshing.value = false
  }
}

const syncSessionAdmit = async () => {
  if (syncAdmitBlockReason.value) return
  try {
    const result = await API.mdeploy.SyncReleaseSessionAdmit(sessionId.value)
    if (result?.message === '同步进行中') {
      const reason = result.last_error ? `。${result.last_error}` : '。稍后再点「刷新状态」'
      Message.info(`同步进行中${reason}`)
    } else if (result?.last_error) {
      Message.warning(result.last_error)
    } else {
      Message.success(result?.message || '已发起同步，等待数据面确认')
    }
    await loadAdmitForm()
    await loadSession()
  } catch (err) {
    Message.error(err?.message || '同步失败')
  }
}

const deleteSessionAdmit = () => {
  if (deleteAdmitBlockReason.value) return
  Modal.confirm({
    title: '删除这次白名单？',
    content: '只标记删除并立刻发起同步，会话仍停在灰度。插件确认已删除后才会撤掉按标签选临时槽的路由。',
    onOk: async () => {
      const form = await API.mdeploy.DeleteReleaseSessionAdmit(sessionId.value)
      admitWarnings.value = []
      admitStatus.value = form?.rule?.status || 'delete_pending'
      if (form?.sync_failed) Message.warning(form?.sync_message || '已标记删除，同步没有发起')
      else Message.success(form?.sync_message || '已标记删除，等待数据面确认')
      await loadAdmitForm()
      await loadSession()
    },
  })
}

const submitWhitelist = async () => {
  if (admitBlockReason.value) return false
  const values = String(whitelistForm.values || '')
    .split(/[\n,;]+/)
    .map((item) => item.trim())
    .filter(Boolean)
  if (!values.length) {
    Message.warning('请至少填写一个放行值')
    return false
  }
  try {
    const form = await API.mdeploy.SaveReleaseSessionAdmit(sessionId.value, {
      key: whitelistForm.key || '',
      values,
    })
    admitWarnings.value = form?.warnings || []
    admitStatus.value = form?.rule?.status || 'pending'
    if (form?.sync_failed) Message.warning(form?.sync_message || '规则已写入，同步没有发起')
    else Message.success(form?.sync_message || admitWarnings.value[0]?.message || '规则已写入网关清单，当前未生效')
    await loadSession()
    return true
  } catch (err) {
    Message.error(err?.message || '保存失败')
    return false
  }
}

const doAction = (kind) => {
  if (kind === 'complete') {
    if (completeBlockReason.value) {
      Message.warning(completeBlockReason.value)
      return
    }
    Modal.confirm({
      title: completeActionLabel.value === '发布成功' ? '确认发布成功？' : `确认${completeActionLabel.value}？`,
      content:
        completeActionLabel.value === '发布成功'
          ? '确认本场已成功完成？结束后若关联流水线会继续后续步骤；若部署尚未成功，请先重试或标「发布失败」。'
          : String(session.value?.release_phase || '').toLowerCase() === 'gray'
            ? '灰度这一步结束。主版本还在这一场会话的正式阶段发，全部发完才关闭。'
            : '这一阶段结束后，要等本环境其他服务和必选验证都齐，才会进入下一步。会话不会在这里结束。',
      okText: completeActionLabel.value,
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.CompleteReleaseSession(sessionId.value, {})
          Message.success(
            session.value?.status === 'completed'
              ? '本场发布已成功结束'
              : session.value?.message || '本阶段已记录',
          )
          await loadLaneUnits()
        } catch (e) {
          Message.error(e?.message || '结束失败')
        } finally {
          acting.value = false
        }
      },
    })
    return
  }
  if (kind === 'fail') {
    Modal.confirm({
      title: '确认发布失败？',
      content:
        '确认将本场标为失败并结束？关联流水线将按失败策略继续，临时灰度槽将被释放。此操作不可撤销。',
      okText: '发布失败',
      okButtonProps: { status: 'danger' },
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.FailReleaseSession(sessionId.value, {})
          Message.warning('本场已标为发布失败')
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
      title: '确认取消发布？',
      content: '取消会先把入口收回基线接流（金丝雀权重归 0% / 蓝绿切回开场槽），再关闭本场。若只是部署失败想重试，请用「重试部署」而非取消。',
      okText: '取消发布',
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.CancelReleaseSession(sessionId.value, {})
          Message.success('本场发布已取消')
          await loadLaneUnits()
        } catch (e) {
          Message.error(e?.message || '取消失败')
        } finally {
          acting.value = false
        }
      },
    })
    return
  }
  if (kind === 'rollback') {
    if (rollbackBlockReason.value) {
      Message.warning(rollbackBlockReason.value)
      return
    }
    Modal.confirm({
      title: rollbackActionLabel.value === '重试回滚' ? '确认重试回滚？' : '确认回滚到开场基线？',
      content:
        '将按本场开场基线收回：先恢复切流（金丝雀 0% / 蓝绿开场槽），有制品或配置 Diff 时再换回基线版本。不会另开回滚会话。',
      okText: rollbackActionLabel.value,
      okButtonProps: { status: 'warning' },
      onOk: async () => {
        acting.value = true
        try {
          session.value = await API.mdeploy.RollbackReleaseSession(sessionId.value, {})
          if (session.value?.status === 'rolled_back') {
            Message.success('已回滚到开场基线')
          } else if (session.value?.status === 'rollback_failed') {
            Message.error(session.value?.message || '回滚未完成')
          } else {
            Message.success(session.value?.message || '回滚已开始')
          }
          await Promise.all([loadDeploys(), loadLaneUnits()])
        } catch (e) {
          Message.error(e?.message || '回滚失败')
          await loadSession()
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
    ensureGatewayCatalog(),
    loadScopeNameMaps(),
  ])
  await loadSession()
  // 现场自动同步由 useSessionLiveSync 按 needsLiveSync 启停
})

watch(
  () => sessionId.value,
  async (id, prev) => {
    if (!id || id === prev) return
    stopLiveSync()
    await loadSession()
  },
)

/** P3：助手深链 ?action=… → 会话页写操作入口（仍人在环确认）。 */
watch(
  () => [session.value?.id, route.query.action],
  async ([sid, act]) => {
    const action = String(act || '').trim()
    if (!sid || !action) return
    const q = { ...route.query }
    delete q.action
    await router.replace({ query: q })
    if (action === 'complete' || action === 'cancel' || action === 'fail' || action === 'rollback') {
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

.whitelist-hint.is-warn {
  color: rgb(var(--orangered-6));
}

.whitelist-actions {
  display: flex;
  gap: 8px;
  margin: 8px 0;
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

.session-phase-track {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.session-phase-step.is-on {
  color: rgb(var(--primary-6));
  font-weight: 600;
}

.session-phase-step.is-done {
  color: rgb(var(--green-6));
}

.session-phase-arrow {
  margin-right: 6px;
  color: var(--color-text-4);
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

.version-hub {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr) minmax(140px, 0.7fr);
  gap: 12px 16px;
  align-items: start;
  margin-bottom: 18px;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.version-hub.is-match {
  border-color: rgba(var(--success-6), 0.35);
  background: rgba(var(--success-1), 0.45);
}

.version-hub.is-behind {
  border-color: rgba(var(--orange-6), 0.35);
  background: rgba(var(--orange-1), 0.4);
}

.version-hub-col {
  min-width: 0;
}

.version-hub-label {
  margin-bottom: 6px;
  font-size: 12px;
  line-height: 1.2;
  color: var(--color-text-3);
}

.version-hub-value {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.35;
  word-break: break-all;
  color: var(--color-text-1);
}

.version-hub-meta {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-3);
  word-break: break-all;
}

.version-hub-sep {
  padding-top: 22px;
  font-size: 16px;
  color: var(--color-text-4);
  user-select: none;
}

.version-hub-status {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  min-width: 0;
}

.version-hub-hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.version-hub-progress-title {
  margin-top: 4px;
}

.unit-card-version {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.unit-version-row {
  display: grid;
  grid-template-columns: 36px minmax(0, 1fr);
  gap: 8px;
  align-items: start;
}

.unit-version-label {
  font-size: 11px;
  color: var(--color-text-3);
  line-height: 1.45;
  padding-top: 1px;
}

.unit-version-body {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.unit-version-value {
  font-size: 12px;
  font-weight: 500;
  line-height: 1.35;
  word-break: break-all;
}

.unit-version-meta {
  font-size: 11px;
  line-height: 1.4;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  word-break: break-all;
}

@media (max-width: 900px) {
  .version-hub {
    grid-template-columns: 1fr;
  }

  .version-hub-sep {
    display: none;
  }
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

.next-step-autosync {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.4;
}

.next-step-steps {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  margin: 0 0 14px;
  padding: 0;
  list-style: none;
}

.next-step-step {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.next-step-step.is-done {
  color: var(--color-text-2);
}

.next-step-step.is-current {
  color: rgb(var(--primary-6));
  font-weight: 600;
}

.next-step-step-idx {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border: 1px solid currentColor;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  opacity: 0.85;
}

.next-step-step.is-done .next-step-step-idx {
  background: var(--color-fill-2);
  border-color: transparent;
}

.next-step-step.is-current .next-step-step-idx {
  background: rgb(var(--primary-6));
  border-color: transparent;
  color: #fff;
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

.deploy-time {
  font-size: 12px;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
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
  /* 定宽卡：不跟容器 1fr 拉满；440 下宽屏可排 3 列（灰度 A/B + 临时槽） */
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 440px), 440px));
  gap: 14px;
  justify-content: start;
}

.unit-card {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 440px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  transition: border-color 0.15s ease;
}

.unit-card:hover {
  border-color: var(--color-border-3);
}

.unit-card.is-pre-release,
.unit-card.is-ephemeral-gray {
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

.unit-chip.is-pending {
  color: rgb(var(--orangered-6));
  background: var(--color-fill-2);
}

a.unit-chip.is-link {
  gap: 4px;
  text-decoration: none;
  cursor: pointer;
}

.unit-chip-link-icon {
  flex: none;
}

a.unit-chip.is-link:hover {
  text-decoration: underline;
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

.unit-card-metrics.has-traffic {
  grid-template-columns: repeat(4, minmax(0, 1fr));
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

.unit-metric-num.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.unit-metric-num.is-traffic-live {
  color: rgb(var(--green-6));
}

.unit-metric-num.is-muted {
  color: var(--color-text-3);
  font-weight: 500;
}

.unit-metric-label {
  font-size: 11px;
  line-height: 1.2;
  color: var(--color-text-3);
}

.unit-card-access {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.unit-access-row {
  display: grid;
  grid-template-columns: 36px minmax(0, 1fr);
  gap: 8px;
  align-items: start;
}

.unit-access-label {
  font-size: 11px;
  line-height: 1.45;
  color: var(--color-text-3);
  padding-top: 2px;
}

.unit-access-body {
  min-width: 0;
}

.unit-access-body :deep(.du-access-line) {
  flex-wrap: wrap;
  gap: 6px 8px;
}

.unit-access-body :deep(.du-access-url) {
  max-width: 100%;
}

.unit-access-body :deep(.du-access-note) {
  margin-top: 6px;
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

.unit-deploy-disabled-wrap {
  display: inline-flex;
}

.unit-card-foot.is-gray-actions {
  flex-wrap: wrap;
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

  .unit-card {
    max-width: none;
  }

  .unit-card-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .unit-card-metrics.has-traffic {
    grid-template-columns: repeat(2, minmax(0, 1fr));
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

.config-roll-lead,
.batch-modal-lead {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.weight-modal-lead {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.weight-current-line {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 10px;
  font-size: 12px;
  line-height: 1.4;
}

.weight-current-label {
  flex-shrink: 0;
  color: var(--color-text-3);
}

.weight-current-value {
  min-width: 0;
  color: var(--color-text-2);
  font-variant-numeric: tabular-nums;
  word-break: break-all;
}

.weight-split-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 12px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.weight-target-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}

.weight-split-head {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  align-items: end;
}

.weight-split-side {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.weight-split-side.is-stable {
  align-items: flex-end;
  text-align: right;
}

.weight-split-name {
  font-size: 12px;
  color: var(--color-text-3);
}

.weight-split-pct {
  font-size: 20px;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
}

.weight-split-side.is-canary .weight-pct-wrap {
  color: rgb(var(--primary-6));
}

.weight-split-bar {
  display: flex;
  width: 100%;
  height: 8px;
  overflow: hidden;
  background: var(--color-fill-2);
}

.weight-split-canary {
  min-width: 0;
  background: rgb(var(--primary-6));
  transition: width 0.15s ease;
}

.weight-split-stable {
  min-width: 0;
  background: var(--color-fill-3);
  transition: width 0.15s ease;
}

.weight-slider {
  margin: 2px 4px 0;
}

.weight-slider :deep(.arco-slider-road) {
  height: 4px;
}

.weight-pct-wrap {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.weight-pct-input {
  width: 64px;
}

.weight-pct-input :deep(.arco-input) {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: rgb(var(--primary-6));
}

.weight-pct-unit {
  font-size: 14px;
  font-weight: 600;
  color: rgb(var(--primary-6));
}

.weight-preset-row {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 6px;
}

.weight-preset-btn {
  height: 28px;
  padding: 0;
  border: 1px solid var(--color-border-2);
  background: #fff;
  color: var(--color-text-2);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
}

.weight-preset-btn:hover {
  border-color: rgb(var(--primary-6));
  color: rgb(var(--primary-6));
}

.weight-preset-btn.is-active {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6));
  color: #fff;
}

.weight-verify-box {
  padding: 12px 14px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.weight-verify-title {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.weight-verify-list {
  margin: 0;
  padding-left: 1.2em;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.weight-verify-list code {
  font-size: 12px;
  padding: 0 4px;
  background: var(--color-fill-2);
}
</style>
