<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="unit">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ unit.name }}</h1>
              <a-tag size="medium" color="arcoblue">{{ unit.platform }}/{{ unit.kind }}</a-tag>
              <a-tag v-if="unit.spec_profile" size="medium" color="purple">
                {{ dsProfileLabel(unit.spec_profile) }}
              </a-tag>
              <span class="hero-status-with-tip">
                <a-tag size="medium" :color="deployUnitPhaseColor(unit.phase || 'pending')">
                  {{ deployUnitPhaseLabel(unit.phase || 'pending') }}
                </a-tag>
                <a-tag size="medium" :color="deployUnitStatusColor(unit.status)">
                  {{ deployUnitStatusLabel(unit.status) }}
                </a-tag>
                <a-popover
                  trigger="click"
                  position="bl"
                  :content-style="{ padding: '12px 14px', maxWidth: '480px' }"
                >
                  <span
                    class="status-tip-trigger"
                    role="button"
                    tabindex="0"
                    aria-label="查看部署单元状态说明"
                  >
                    <icon-question-circle class="status-tip-icon" />
                  </span>
                  <template #content>
                    <div class="du-status-guide-pop">
                      <div class="du-status-guide-pop-head">
                        <div class="du-status-guide-pop-title">运行态说明</div>
                        <p class="du-status-guide-pop-path">{{ DEPLOY_UNIT_PHASE_TOOLTIP }}</p>
                        <p v-if="unit.phase_message" class="du-status-guide-pop-path is-last">
                          当前说明：{{ unit.phase_message }}
                        </p>
                      </div>
                      <div class="du-status-guide-pop-list">
                        <div
                          v-for="opt in DEPLOY_UNIT_PHASE_OPTIONS"
                          :key="`phase-${opt.value}`"
                          class="du-status-guide-pop-item"
                          :class="{ 'is-current': (unit.phase || 'pending') === opt.value }"
                        >
                          <div class="du-status-guide-pop-label">
                            <a-tag :color="deployUnitPhaseColor(opt.value)" size="small">
                              {{ opt.label }}
                            </a-tag>
                            <span v-if="opt.hint" class="du-status-guide-pop-hint">{{ opt.hint }}</span>
                            <a-tag
                              v-if="(unit.phase || 'pending') === opt.value"
                              size="small"
                              color="arcoblue"
                              class="du-status-guide-pop-current"
                            >
                              当前
                            </a-tag>
                          </div>
                          <div class="du-status-guide-pop-detail">{{ opt.detail || '暂无说明' }}</div>
                        </div>

                        <div class="du-status-guide-pop-title is-section">管理态说明</div>
                        <p class="du-status-guide-pop-path">{{ DEPLOY_UNIT_LIFECYCLE_TOOLTIP }}</p>
                        <div
                          v-for="opt in DEPLOY_UNIT_STATUS_OPTIONS"
                          :key="`status-${opt.value}`"
                          class="du-status-guide-pop-item"
                          :class="{ 'is-current': unit.status === opt.value }"
                        >
                          <div class="du-status-guide-pop-label">
                            <a-tag :color="deployUnitStatusColor(opt.value)" size="small">
                              {{ opt.label }}
                            </a-tag>
                            <span v-if="opt.hint" class="du-status-guide-pop-hint">{{ opt.hint }}</span>
                            <a-tag
                              v-if="unit.status === opt.value"
                              size="small"
                              color="arcoblue"
                              class="du-status-guide-pop-current"
                            >
                              当前
                            </a-tag>
                          </div>
                          <div class="du-status-guide-pop-detail">{{ opt.detail || '暂无说明' }}</div>
                        </div>
                      </div>
                    </div>
                  </template>
                </a-popover>
              </span>
            </div>
            <p class="detail-hero-desc">
              {{ unit.description || '服务在该环境下的运行载体：是否承接流量、访问地址、配置与实例' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button :loading="workloadObserveLoading" @click="loadWorkloadObserve">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <PermAction code="mdeploy.deploy:write">
              <template #default="{ disabled }">
                <a-button :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
            <PermAction v-if="primaryActiveSession" code="mdeploy.deploy:write">
              <template #default="{ disabled }">
                <a-button
                  type="primary"
                  status="warning"
                  :disabled="disabled"
                  @click="goActiveSession(primaryActiveSession)"
                >
                  继续发布会话
                </a-button>
              </template>
            </PermAction>
            <template v-else-if="preferPavedRelease">
              <a-button v-if="canOpenLastRelease" type="primary" @click="goLastRelease">
                看这次发布
              </a-button>
              <PermAction
                code="mdeploy.release:write"
                :disabled="!!createReleaseBlockReason"
                :block-reason="createReleaseBlockReason"
              >
                <template #default="{ disabled }">
                  <a-button
                    :type="canOpenLastRelease ? 'outline' : 'primary'"
                    :disabled="disabled"
                    @click="goCreateRelease"
                  >
                    去发版
                  </a-button>
                </template>
              </PermAction>
            </template>
            <PermAction v-else code="mdeploy.deploy:write">
              <template #default="{ disabled }">
                <a-button
                  type="primary"
                  :disabled="disabled"
                  :loading="deploying"
                  @click="openDeployModal"
                >
                  快速部署
                </a-button>
              </template>
            </PermAction>
            <DetailHeroMoreMenu
              v-if="heroMoreMenuVisible"
              :loading="heroMoreMenuLoading"
              :items="heroMoreMenuItems"
              @select="onHeroMoreSelect"
            />
          </div>
        </section>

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

        <a-alert
          v-if="unit.lane_integrity && !unit.lane_integrity.complete"
          type="warning"
          class="du-session-alert"
          show-icon
        >
          <div class="du-session-alert-body">
            <div class="du-session-alert-title">泳道尚未就绪，暂不能创建完整发布会话</div>
            <div class="du-session-alert-meta">
              {{ unit.lane_integrity.message || '请补齐对端部署单元后再开会话。' }}
              <span v-if="unit.lane_integrity.missing?.length" class="mono">
                · 缺少 {{ unit.lane_integrity.missing.join(' / ') }}
              </span>
            </div>
            <div class="du-session-alert-actions">
              <a-button type="primary" @click="goCompleteLane">补齐对端单元</a-button>
              <a-button v-if="unit.lane_id" @click="goLaneSessions">同泳道会话</a-button>
            </div>
          </div>
        </a-alert>

        <a-alert
          v-if="primaryActiveSession"
          type="warning"
          class="du-session-alert"
          show-icon
        >
          <div class="du-session-alert-body">
            <div class="du-session-alert-title">
              有进行中的发布会话，请到会话工作台继续操作
              <a-tag
                size="small"
                :color="releaseSessionStatusColor(primaryActiveSession.status)"
              >
                {{ releaseSessionStatusLabel(primaryActiveSession.status) }}
              </a-tag>
              <a-tag size="small" color="arcoblue">
                {{ releaseSessionTypeLabel(primaryActiveSession.session_type) }}
              </a-tag>
              <a-tag v-if="activeReleaseSessions.length > 1" size="small" color="orangered">
                共 {{ activeReleaseSessions.length }} 个
              </a-tag>
            </div>
            <div class="du-session-alert-meta">
              <template v-if="primaryActiveSession.status === 'awaiting_user'">
                会话等待人工推进（roll / 切流 / 验证 / 办结）。在本页重复「快速部署」可能冲突。
              </template>
              <template v-else>
                会话仍在进行中。切流、分批与办结请在发布会话详情完成。
              </template>
              <span v-if="primaryActiveSession.release_tag" class="mono">
                · tag {{ primaryActiveSession.release_tag }}
              </span>
            </div>
            <div class="du-session-alert-actions">
              <a-button type="primary" @click="goActiveSession(primaryActiveSession)">
                前往发布会话
              </a-button>
              <a-button
                v-if="activeReleaseSessions.length > 1 || unit.lane_id"
                @click="goRelatedSessions"
              >
                {{ activeReleaseSessions.length > 1 ? '查看全部相关会话' : '同泳道会话' }}
              </a-button>
            </div>
          </div>
        </a-alert>

        <section class="detail-runtime-panel">
          <DeployUnitWorkloadOverviewCard
            :observe="workloadObserve"
            :unit="unit"
            :loading="workloadObserveLoading"
            :traffic-weight-text="trafficObserveWeightText"
            :show-scale="showScaleCta"
            :scale-block-reason="scaleBlockReason"
            :rollback-block-reason="rollbackPreviousBlockReason"
            :not-ready-instance-id="notReadyInstance?.id || ''"
            :traffic-card-owns-access="showTrafficBinding"
            @scale="openScaleModal"
            @open-unhealthy-logs="openUnhealthyLogs"
          />
        </section>

        <section v-if="showTrafficBinding" class="detail-runtime-panel">
          <div class="page-panel du-traffic-card">
            <div class="block-title-row">
              <h3 class="detail-block-title">流量绑定</h3>
              <a-space>
                <a-button
                  v-if="unit.lane_id"
                  size="small"
                  :loading="trafficObserveLoading"
                  @click="loadTrafficObserve"
                >
                  <template #icon><icon-refresh /></template>
                  刷新权重
                </a-button>
                <a-button
                  v-if="unit.lane_id"
                  size="small"
                  @click="goLaneSessions"
                >
                  发布会话
                </a-button>
              </a-space>
            </div>
            <div class="detail-fields">
              <div v-if="unit.access" class="detail-field is-full">
                <div class="detail-field-label">访问</div>
                <DeployUnitGatewayAccess :unit="unit" :env-type="unitEnvType" />
              </div>
              <div class="detail-field">
                <div class="detail-field-label">对接方式</div>
                <div class="detail-field-value">
                  {{ deployUnitTrafficProviderLabel(unit.traffic_binding?.provider) }}
                </div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">活跃</div>
                <div class="detail-field-value">
                  <a-tag :color="unit.traffic_binding?.is_active ? 'green' : 'gray'" size="small">
                    {{ unit.traffic_binding?.is_active ? '承接流量' : '未承接' }}
                  </a-tag>
                </div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">泳道 / 槽位</div>
                <div class="detail-field-value">
                  <template v-if="unit.lane_id">
                    <router-link
                      class="primary-link"
                      :to="{
                        name: 'DeployManage',
                        query: {
                          lane_id: unit.lane_id,
                          environment_id: unit.environment_id,
                          service_id: unit.service_id,
                        },
                      }"
                    >
                      {{ unit.lane_id }}
                    </router-link>
                    <span v-if="unit.slot_role" class="is-muted">
                      · {{ deployUnitSlotRoleLabel(unit.slot_role) }}
                    </span>
                  </template>
                  <span v-else class="is-muted">未绑定泳道</span>
                </div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">网关</div>
                <div class="detail-field-value">
                  <router-link
                    v-if="resolvedGatewayId"
                    class="primary-link"
                    :to="{
                      name: 'GatewayDetail',
                      params: { id: resolvedGatewayId },
                      query: { tab: 'metrics' },
                    }"
                  >
                    {{ gatewayName || shortId(resolvedGatewayId) }}
                  </router-link>
                  <span v-else class="is-muted">自动挑选公共网关</span>
                </div>
              </div>
              <div v-if="unit.traffic_binding?.backend_ref" class="detail-field is-full">
                <div class="detail-field-label">节点</div>
                <div class="detail-field-value mono">{{ unit.traffic_binding.backend_ref }}</div>
              </div>
              <div v-if="unit.traffic_binding?.gateway_ref" class="detail-field">
                <div class="detail-field-label">路由 ID</div>
                <div class="detail-field-value mono">{{ unit.traffic_binding.gateway_ref }}</div>
              </div>
              <div v-if="unit.registry_binding?.registry_facility_ref" class="detail-field is-full">
                <div class="detail-field-label">注册中心</div>
                <div class="detail-field-value">
                  {{ registryName || shortId(unit.registry_binding.registry_facility_ref) }}
                </div>
              </div>
              <div v-if="unit.registry_binding?.registry_service_name" class="detail-field">
                <div class="detail-field-label">注册服务名</div>
                <div class="detail-field-value mono">{{ unit.registry_binding.registry_service_name }}</div>
              </div>
              <div v-if="unit.lane_id" class="detail-field is-full">
                <div class="detail-field-label">网关权重</div>
                <div class="detail-field-value">
                  <span v-if="trafficObserveLoading">读取中…</span>
                  <span v-else-if="trafficObserve?.executed && trafficObserveWeightText">
                    {{ trafficObserveWeightText }}
                    <span class="is-muted">
                      （{{ trafficObserve.provider }} / {{ trafficObserve.route_id || '-' }}）
                    </span>
                  </span>
                  <span v-else-if="trafficObserve && !trafficObserve.executed">
                    {{ trafficObserve.message || '仅账本，尚未下发网关' }}
                  </span>
                  <span v-else-if="trafficObserveError">{{ trafficObserveError }}</span>
                  <span v-else class="is-muted">—</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="workload" title="部署配置">
                <div class="detail-tab-panel">
                  <DeployWorkloadConfigPanel v-if="unit" :unit="unit" />
                </div>
              </a-tab-pane>

              <a-tab-pane key="config" title="应用配置">
                <div class="detail-tab-panel">
                  <a-spin :loading="configLoading" style="width: 100%">
                    <template v-if="configInitialized || releases.length">
                      <DeployUnitAppConfigOverview
                        :config-meta="configMeta"
                        :drift="configDrift"
                        :loading="configLoading"
                        :allow-quick-deploy="!preferPavedRelease"
                        @refresh="loadConfig"
                        @deploy="openDeployModal"
                        @manage="goConfigManage"
                        @release="goCreateRelease"
                      />

                      <div class="detail-blocks">
                        <section class="detail-block">
                          <div class="block-title-row">
                            <h3 class="detail-block-title">配置发布历史</h3>
                            <a-space>
                              <a-button :disabled="!canOpenReleaseDiff" @click="openReleaseDiff">
                                版本对比
                              </a-button>
                              <a-button :loading="releasesLoading" @click="loadReleases">
                                <template #icon><icon-refresh /></template>
                                刷新
                              </a-button>
                            </a-space>
                          </div>
                          <a-table
                            v-if="releases.length"
                            :columns="releaseViewColumns"
                            :data="releases"
                            :pagination="false"
                            :row-selection="releaseRowSelection"
                            row-key="id"
                            size="small"
                          >
                            <template #release_no="{ record }">
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="openReleasePreview(record)"
                              >
                                #{{ record.release_no }}
                              </a>
                            </template>
                            <template #source="{ record }">
                              {{ configReleaseSourceLabel(record.source) }}
                            </template>
                            <template #rollout="{ record }">
                              <a-tag
                                size="small"
                                :color="configRolloutStatusColor(record.rollout_status)"
                              >
                                {{ configRolloutStatusLabel(record.rollout_status) }}
                              </a-tag>
                            </template>
                            <template #create_at="{ record }">
                              <span class="time-cell">{{ formatConfigTime(record.create_at) }}</span>
                            </template>
                            <template #current="{ record }">
                              <span
                                v-if="record.release_no === configMeta?.current_release_no"
                                class="is-muted"
                              >
                                当前期望
                              </span>
                              <span v-else class="is-muted">—</span>
                            </template>
                            <template #ops="{ record }">
                              <a-space>
                                <a-button type="text" @click="openReleasePreview(record)">
                                  配置预览
                                </a-button>
                                <a-button
                                  v-if="hasPreviousConfigRelease(releases, record)"
                                  type="text"
                                  @click="openReleaseDiffWithPrev(record)"
                                >
                                  对比上版
                                </a-button>
                              </a-space>
                            </template>
                          </a-table>
                          <a-empty v-else description="暂无发布记录；在「配置管理」发布后生成">
                            <a-button type="primary" @click="goConfigManage">配置管理</a-button>
                          </a-empty>
                        </section>
                      </div>
                    </template>

                    <a-empty
                      v-else
                      description="尚未关联配置，部署将不注入额外 env/文件"
                    >
                      <DeployUnitConfigSetupActions
                        :unit-id="unit.id"
                        :environment-id="unit.environment_id"
                        @attached="loadConfig"
                      />
                    </a-empty>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="instances" title="运行实例">
                <div class="detail-tab-panel">
                  <a-alert
                    v-if="primaryActiveSession"
                    type="warning"
                    class="instance-deploy-alert du-session-alert-inline"
                    :show-icon="false"
                  >
                    <div class="instance-deploy-alert-body">
                      <div class="instance-deploy-alert-title">
                        发布会话进行中 · {{ releaseSessionStatusLabel(primaryActiveSession.status) }}
                        · {{ releaseSessionTypeLabel(primaryActiveSession.session_type) }}
                      </div>
                      <div class="instance-deploy-alert-meta is-muted">
                        实例变更多由会话推进；请到发布会话继续操作后再回看本页。
                      </div>
                      <a-link @click="goActiveSession(primaryActiveSession)">前往发布会话</a-link>
                    </div>
                  </a-alert>

                  <a-alert
                    v-if="activeDeploy"
                    type="info"
                    class="instance-deploy-alert"
                    :show-icon="false"
                  >
                    <div class="instance-deploy-alert-body">
                      <div class="instance-deploy-alert-title">
                        部署进行中 · {{ deployStatusLabel(activeDeploy.status) }}
                      </div>
                      <div class="instance-deploy-alert-meta is-muted">
                        {{ activeDeploy.artifact_ref || '-' }}:{{ activeDeploy.artifact_tag || '-' }}
                        · wave {{ activeDeploy.progress?.current_wave || 0 }}/{{ activeDeploy.progress?.total_wave || activeDeploy.progress?.total_waves || 0 }}
                        · pending {{ (activeDeploy.progress?.pending_keys || []).length }}
                        <template v-if="activeDeploy.message"> · {{ activeDeploy.message }}</template>
                      </div>
                      <a-link @click="goServiceDeployDetail(activeDeploy.id)">查看部署详情</a-link>
                    </div>
                  </a-alert>

                  <DeployUnitInstancesTabOverview
                    :instances="instances"
                    :desired-replicas="unit?.desired_replicas ?? 0"
                    :syncing="syncing"
                    @sync="handleSync"
                  />

                  <section class="detail-block du-tab-table-block">
                    <h3 class="detail-block-title">实例列表</h3>
                    <a-spin :loading="instancesLoading" style="width: 100%">
                    <a-table
                      v-if="instances.length"
                      :columns="instanceColumns"
                      :data="instances"
                      :pagination="false"
                      row-key="id"
                      size="small"
                      :scroll="{ x: 1800 }"
                    >
                      <template #instance_key="{ record }">
                        <div class="instance-key-cell">
                          <div class="instance-key-main">{{ record.instance_key }}</div>
                          <div v-if="record.location?.container_name" class="is-muted instance-key-sub">
                            容器 {{ record.location.container_name }}
                          </div>
                        </div>
                      </template>
                      <template #status="{ record }">
                        <a-space direction="vertical" :size="2">
                          <a-tag size="small" :color="instanceStatusColor(record.status)">
                            {{ instanceStatusLabel(record.status) }}
                          </a-tag>
                          <span v-if="record.phase" class="is-muted instance-phase">{{ record.phase }}</span>
                        </a-space>
                      </template>
                      <template #ready="{ record }">
                        <a-tag size="small" :color="record.ready ? 'green' : 'orangered'">
                          {{ record.ready ? 'Ready' : 'NotReady' }}
                        </a-tag>
                      </template>
                      <!-- 创建 / 启动**合并成一列上下两行** ✓：
                           上=创建时间（一定有值 ✓），下=启动时间（Pending / ContainerCreating 时为空 ✓）
                           ⇒ 两行并排看，一眼看出"创建了但一直没起来" ✓（比左右两列更省横向空间 ✓）。 -->
                      <template #created_started="{ record }">
                        <div class="instance-time-cell">
                          <span class="time-cell">
                            <span class="instance-time-label">创建</span>{{ formatConfigTime(record.create_at) }}
                          </span>
                          <span v-if="record.started_at" class="time-cell">
                            <span class="instance-time-label">启动</span>{{ formatConfigTime(record.started_at) }}
                          </span>
                          <!-- 已就绪却没有启动时间 ⇒ 只可能是本次改造前的旧记录（再同步一次即补齐）✓，
                               不要断言「未启动」✗ -->
                          <span v-else class="is-muted">
                            <span class="instance-time-label">启动</span>{{ record.ready ? '—' : '未启动' }}
                          </span>
                        </div>
                      </template>
                      <template #uptime="{ record }">
                        <span
                          v-if="record.started_at && instanceIsRunning(record)"
                          class="time-cell"
                        >
                          {{ formatDuration(record.started_at, nowTick) }}
                        </span>
                        <span v-else class="is-muted">—</span>
                      </template>
                      <template #ready_at="{ record }">
                        <span v-if="record.ready_at" class="time-cell">
                          {{ formatConfigTime(record.ready_at) }}
                        </span>
                        <span v-else class="is-muted">
                          {{ record.ready ? '—' : '未就绪' }}
                        </span>
                      </template>
                      <template #image="{ record }">
                        <span class="instance-image">{{ record.runtime?.image || '-' }}</span>
                      </template>
                      <template #restart_count="{ record }">
                        {{ record.runtime?.restart_count ?? 0 }}
                      </template>
                      <template #node="{ record }">
                        <div>
                          <div>{{ record.location?.node_name || record.location?.hostname || '-' }}</div>
                          <div v-if="record.location?.address" class="is-muted">{{ record.location.address }}</div>
                        </div>
                      </template>
                      <template #message="{ record }">
                        <span class="instance-message">{{ record.message || '-' }}</span>
                      </template>
                      <template #ops="{ record }">
                        <a-space wrap :size="4">
                          <a-button type="text" size="mini" @click="openInstanceTerminal(record, 'shell')">终端</a-button>
                          <a-button type="text" size="mini" @click="openInstanceTerminal(record, 'logs')">日志</a-button>
                          <a-tooltip
                            v-if="instanceOpBlock(record, 'restart')"
                            :content="instanceOpBlock(record, 'restart')"
                          >
                            <span class="disabled-btn-wrap">
                              <a-button type="text" size="mini" disabled>重启</a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else
                            type="text"
                            size="mini"
                            :loading="instanceOpLoading === record.id + ':restart'"
                            @click="runInstanceOp(record, 'restart')"
                          >
                            重启
                          </a-button>
                          <a-tooltip
                            v-if="instanceOpBlock(record, 'stop')"
                            :content="instanceOpBlock(record, 'stop')"
                          >
                            <span class="disabled-btn-wrap">
                              <a-button type="text" size="mini" status="warning" disabled>停止</a-button>
                            </span>
                          </a-tooltip>
                          <a-button
                            v-else
                            type="text"
                            size="mini"
                            status="warning"
                            :loading="instanceOpLoading === record.id + ':stop'"
                            @click="runInstanceOp(record, 'stop')"
                          >
                            停止
                          </a-button>
                        </a-space>
                      </template>
                    </a-table>
                    <a-empty v-else description="暂无实例；K8s 需在环境「公共设施」配置 kubernetes 并关联 Secret" />
                    </a-spin>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="deploys" title="部署记录">
                <div class="detail-tab-panel">
                  <DeployUnitDeploysTabOverview
                    :deploys="deploys"
                    :loading="deploysLoading"
                    :syncing="syncingDeploys"
                    :subtitle="deploysTabSubtitle"
                    :show-remediation-cta="true"
                    :can-go-remediation="!rollbackPreviousBlockReason"
                    remediation-cta-label="回滚到某版"
                    :remediation-block-reason="rollbackPreviousBlockReason"
                    @refresh="loadDeploys"
                    @sync-all="syncAllRunningDeploys"
                    @go-remediation="goUnitRollbackPrevious"
                  />

                  <section class="detail-block du-tab-table-block">
                    <h3 class="detail-block-title">部署列表</h3>
                    <a-spin :loading="deploysLoading" style="width: 100%">
                    <a-table
                      v-if="deploys.length"
                      :columns="deployColumns"
                      :data="deploys"
                      :pagination="false"
                      row-key="id"
                      size="small"
                    >
                      <template #status="{ record }">
                        <a-tag size="small" :color="deployStatusColor(record.status)">
                          {{ deployStatusLabel(record.status) }}
                        </a-tag>
                      </template>
                      <template #artifact="{ record }">
                        <span class="is-mono" :title="deployArtifactText(record)">
                          {{ deployArtifactText(record) }}
                        </span>
                      </template>
                      <template #progress="{ record }">
                        <span class="is-muted">
                          wave {{ record.progress?.current_wave || 0 }}/{{ record.progress?.total_waves || 0 }}
                          <template v-if="record.strategy === 'canary'">
                            · {{ record.progress?.canary_weight || 0 }}%
                          </template>
                          <template v-if="record.strategy === 'blue_green'">
                            · {{ record.progress?.current_color || '-' }}
                            → {{ record.progress?.target_color || '-' }}
                          </template>
                          · pending {{ (record.progress?.pending_keys || []).length }}
                        </span>
                      </template>
                      <template #message="{ record }">
                        <span
                          class="deploy-message-cell"
                          :title="deployAttentionMessage(record) || record.message"
                        >
                          {{ deployAttentionMessage(record) || record.message || '—' }}
                        </span>
                      </template>
                      <template #ops="{ record }">
                        <a-space :size="4">
                          <a-button type="text" size="small" @click="goServiceDeployDetail(record.id)">
                            详情
                          </a-button>
                          <a-button
                            v-if="canAdvance(record)"
                            type="text"
                            size="small"
                            @click="advanceDeploy(record)"
                          >
                            {{
                              record.strategy === 'blue_green'
                                ? '切流'
                                : record.strategy === 'canary'
                                  ? '放量'
                                  : '推进'
                            }}
                          </a-button>
                          <a-button
                            v-if="canCancel(record)"
                            type="text"
                            size="small"
                            status="warning"
                            @click="cancelDeploy(record)"
                          >
                            取消
                          </a-button>
                          <template v-if="canRollbackTo(record)">
                            <a-button
                              type="text"
                              size="small"
                              @click="goUnitRollback(record.id)"
                            >
                              回滚到此版
                            </a-button>
                          </template>
                          <a-button
                            v-if="canSyncOne(record)"
                            type="text"
                            size="small"
                            @click="syncOneDeploy(record)"
                          >
                            同步
                          </a-button>
                        </a-space>
                      </template>
                    </a-table>
                    <a-empty v-else description="暂无部署记录" />
                    </a-spin>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :deploy-unit-id="String(route.params.id || '')"
                    show-overview-header
                    kind-filterable
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="部署单元不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="deployModalVisible"
      title="快速部署"
      unmount-on-close
      width="520px"
      :body-style="{ maxHeight: '56vh', overflowY: 'auto', padding: '16px 20px' }"
    >
      <div class="quick-deploy">
        <p class="quick-deploy-lead">
          快速部署 = 直发发布会话（仅本部署单元）。选好版本后将创建会话并执行 rollout；多单元或切流请走「发布会话」菜单。
        </p>

        <div v-if="artifactLoadError" class="quick-deploy-notice is-warn">
          <div class="quick-deploy-notice-msg">{{ artifactLoadError }}</div>
          <a-button
            v-if="unit?.environment_id"
            class="quick-deploy-notice-action"
            type="outline"
            @click="goRegisterVersion"
          >
            去登记可用版本
          </a-button>
        </div>

        <div class="quick-deploy-field">
          <div class="quick-deploy-label">
            上线版本
            <span class="req">*</span>
          </div>
          <a-select
            v-model="deployForm.artifact_id"
            placeholder="请选择版本"
            allow-search
            allow-clear
            :loading="artifactsLoading"
            @change="onArtifactSelect"
          >
            <a-option
              v-for="a in artifactOptions"
              :key="a.id"
              :value="a.id"
              :label="artifactSelectLabel(a)"
            >
              <div class="version-option-title">
                {{ artifactSelectLabel(a) }}
                <a-tag
                  v-if="qualityMap[a.id]"
                  size="small"
                  :color="qualityEvalColor(qualityMap[a.id].result)"
                  style="margin-left: 6px"
                >
                  {{ qualityEvalLabel(qualityMap[a.id].result) }}
                </a-tag>
              </div>
              <div class="version-option-meta">
                {{ a.uri || a.repository || shortDigestHex(a.digest) }}
              </div>
            </a-option>
            <template #empty>暂无可上线版本</template>
          </a-select>
          <div class="quick-deploy-extra">
            <template v-if="selectedArtifactMeta">{{ selectedArtifactMeta }}</template>
            <template v-else>
              当前环境：{{ unit?.env_name || unit?.environment_id || '-' }}
              <span class="dot">·</span>
              目标架构：{{ unit?.target?.cpu_arch || '未设置' }}
            </template>
            <template v-if="qualityEval">
              <span class="dot">·</span>
              门禁
              <a-tag size="small" :color="qualityEvalColor(qualityEval.result)">
                {{ qualityEvalLabel(qualityEval.result) }}
              </a-tag>
            </template>
          </div>
        </div>

        <div
          v-if="qualityGateHint"
          class="quick-deploy-notice"
          :class="`is-${qualityGateHint.type}`"
        >
          <div class="quick-deploy-notice-title">{{ qualityGateHint.title }}</div>
          <div class="quick-deploy-notice-msg">{{ qualityGateHint.message }}</div>
          <a-button
            v-if="deployForm.artifact_id"
            class="quick-deploy-notice-action"
            type="outline"
            size="small"
            @click="goArtifactEvidence"
          >
            查看证据
          </a-button>
        </div>

        <div
          v-if="deployControlHint"
          class="quick-deploy-notice"
          :class="`is-${deployControlHint.type}`"
        >
          <div class="quick-deploy-notice-title">{{ deployControlHint.title }}</div>
          <div class="quick-deploy-notice-msg">{{ deployControlHint.message }}</div>
        </div>

        <div v-if="showBreakglassOption" class="quick-deploy-emergency">
          <div class="quick-deploy-emergency-row">
            <div>
              <div class="quick-deploy-label">紧急上线</div>
              <div class="quick-deploy-extra">
                当前环境限制从此页直接上线。开启后可继续部署，操作会记入操作记录。
              </div>
            </div>
            <a-switch v-model="deployForm.use_breakglass" />
          </div>
          <a-textarea
            v-if="deployForm.use_breakglass"
            v-model="deployForm.breakglass_reason"
            class="quick-deploy-reason"
            placeholder="请说明紧急上线原因"
            :auto-size="{ minRows: 2, maxRows: 4 }"
            allow-clear
          />
        </div>

        <div v-if="quickDeployBlockReason" class="quick-deploy-submit-hint">
          {{ quickDeployBlockReason }}
        </div>
      </div>
      <template #footer>
        <ModalSubmitFooter
          ok-text="开始部署"
          :block-reason="quickDeployBlockReason"
          :loading="deploying"
          @cancel="deployModalVisible = false"
          @ok="submitDeploy"
        />
      </template>
    </a-modal>

    <a-modal
      v-model:visible="scaleModal.visible"
      title="调整副本"
      unmount-on-close
      :width="440"
      @cancel="scaleModal.visible = false"
    >
      <p class="scale-modal-hint">
        改的是这份载体现在要跑几台。不换制品、不开发版单。缩到 0 请用「停止」。
      </p>
      <a-form layout="vertical">
        <a-form-item label="当前">
          <span class="is-muted">
            就绪 {{ scaleModal.ready }} / 当前 {{ scaleModal.currentDesired }}
          </span>
        </a-form-item>
        <a-form-item label="期望副本" required>
          <a-input-number
            v-model="scaleModal.replicas"
            :min="1"
            :max="999"
            :precision="0"
            style="width: 160px"
          />
        </a-form-item>
      </a-form>
      <template #footer>
        <ModalSubmitFooter
          ok-text="应用"
          :block-reason="scaleSubmitBlockReason"
          :loading="scaleModal.loading"
          @cancel="scaleModal.visible = false"
          @ok="submitScale"
        />
      </template>
    </a-modal>
    <ConfigReleasePreviewModal
      v-model:visible="releasePreviewVisible"
      :deploy-unit-id="unit?.id || ''"
      :release="releasePreviewRecord"
    />
    <ConfigReleaseDiffModal
      v-model:visible="releaseDiffVisible"
      :deploy-unit-id="unit?.id || ''"
      :releases="releaseDiffRecords"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconDelete,
  IconEdit,
  IconExport,
  IconLeft,
  IconPause,
  IconQuestionCircle,
  IconRefresh,
  IconSend,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailHeroMoreMenu from '@/components/DetailHeroMoreMenu.vue'
import ExecutionApprovalHold from '@/components/ExecutionApprovalHold.vue'
import PermAction from '@/components/PermAction.vue'
import ConfigReleasePreviewModal from '@/components/ConfigReleasePreviewModal.vue'
import DeployUnitConfigSetupActions from '@/components/DeployUnitConfigSetupActions.vue'
import DeployUnitAppConfigOverview from '@/components/DeployUnitAppConfigOverview.vue'
import DeployUnitDeploysTabOverview from '@/components/DeployUnitDeploysTabOverview.vue'
import DeployUnitInstancesTabOverview from '@/components/DeployUnitInstancesTabOverview.vue'
import DeployUnitGatewayAccess from '@/components/DeployUnitGatewayAccess.vue'
import DeployUnitWorkloadOverviewCard from '@/components/DeployUnitWorkloadOverviewCard.vue'
import DeployWorkloadConfigPanel from '@/components/deploy-workload-config/DeployWorkloadConfigPanel.vue'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import { useExecutionApprovalHold } from '@/composables/useExecutionApprovalHold'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { hasPerm } from '@/utils/perm'
import {
  configReleaseSourceLabel,
  configReleaseStatusColor,
  configReleaseStatusLabel,
  configRolloutStatusColor,
  configRolloutStatusLabel,
  ensureDeployConfigCatalog,
  formatConfigTime,
} from '@/utils/deployConfig'
import { dsProfileLabel, ensureDeploySpecCatalog } from '@/utils/deploySpec'
import {
  artifactSelectLabel,
  loadQualityEvalMap,
  qualityEvalColor,
  qualityEvalLabel,
  shortDigestHex,
} from '@/utils/artifact'
import {
  instanceStatusColor,
  instanceStatusLabel,
  ensureInstanceOpsCatalog,
} from '@/utils/instanceOps'
import {
  DEPLOY_UNIT_LIFECYCLE_TOOLTIP,
  DEPLOY_UNIT_PHASE_OPTIONS,
  DEPLOY_UNIT_PHASE_TOOLTIP,
  DEPLOY_UNIT_STATUS_OPTIONS,
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitSlotRoleLabel,
  deployUnitStatusColor,
  deployUnitStatusLabel,
  deployUnitTrafficProviderLabel,
  ensureDeployUnitCatalog,
} from '@/utils/deployUnit'
import { ensureEventCatalog } from '@/utils/operationLog'
import {
  ensureReleaseSessionCatalog,
  quickDeployViaSession,
  releaseSessionStatusColor,
  releaseSessionStatusLabel,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'
import { formatTrafficWeights } from '@/utils/traffic'
// 运行时长用既有的单一实现（`formatDuration` ✓），不在这页另写一份 ✗
import { formatDuration } from '@/utils/pipelineRun'
import {
  canAdvanceDeploy,
  canSyncDeploy,
  deployArtifactText,
  deployAttentionMessage,
  deployStatusColor,
  deployStatusLabel,
  ensureServiceDeployCatalog,
  isTerminalDeployStatus,
  serviceDeployDetailRoute,
  syncDeployToast,
} from '@/utils/serviceDeploy'
import {
  hasPreviousConfigRelease,
  resolveConfigReleaseDiffPair,
} from '@/utils/configReleaseDiff'

const route = useRoute()
const router = useRouter()

const approvalHold = useExecutionApprovalHold({
  scopeKey: () => `deploy-unit:${route.params.id}`,
  onExecuted: async () => {
    await loadUnit()
    await loadInstances()
    await loadWorkloadObserve()
    await loadUnitOpsActions()
  },
})

const unitExecuteUrl = (id) => `/api/devops-server/v1/instance_ops/unit/${id}/execute`

const captureUnitApproval = (error, { action, body, label }) =>
  approvalHold.capture(error, {
    method: 'POST',
    url: unitExecuteUrl(unit.value?.id || route.params.id),
    body: body || { action },
    label,
    actionKey: action,
  })

const instanceOpBlock = (record, action) =>
  approvalHold.blockReason(`instance:${record?.id}:${action}`)
const { goBack } = useFootprintBack({ name: 'DeployManage' })
const { activeTab } = useTabAnchor(['workload', 'config', 'instances', 'deploys', 'events'], {
  defaultTab: 'workload',
  legacyTabMap: { basic: 'workload' },
})

const loading = ref(false)
const deleting = ref(false)
const unit = ref(null)
const gatewayName = ref('')
const registryName = ref('')
const resolvedGatewayId = computed(() =>
  String(
    unit.value?.traffic_binding?.gateway_facility_ref || unit.value?.access?.gateway_facility_id || '',
  ).trim(),
)
const trafficObserve = ref(null)
const trafficObserveLoading = ref(false)
const trafficObserveError = ref('')

const configLoading = ref(false)
const configMeta = ref(null)
const releases = ref([])
const releasesLoading = ref(false)

const emptyConfigMeta = () => ({
  release_status: 'draft',
  current_release_no: 0,
  live_release_no: 0,
})
const configInitialized = computed(() => Boolean(configMeta.value?.id))

const showTrafficBinding = computed(() => {
  const u = unit.value
  if (!u) return false
  if (u.traffic_binding || u.lane_id || u.slot_role) return true
  const blocker = u.access?.blocker
  return Boolean(u.access) && blocker !== 'not_applicable'
})

const trafficObserveWeightText = computed(() => formatTrafficWeights(trafficObserve.value?.weights))

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 10 ? `${s.slice(0, 8)}…` : s
}

const instancesLoading = ref(false)
const syncing = ref(false)
const instances = ref([])
// 「运行时长」= now - started_at，由前端算 ✓；定时器只为了让秒/分级的时长自己往前走 ✓。
const nowTick = ref(Date.now())
let nowTickTimer = null
const workloadObserve = ref(null)
const workloadObserveLoading = ref(false)
const unitOpsActions = ref([])
const unitOpLoading = ref('')
const instanceOpLoading = ref('')

const activeReleaseSessions = ref([])
const activeSessionsLoading = ref(false)

const envIsProduction = ref(false)
const unitEnvType = ref('')
const directDeployDenied = ref(false)
const preferPavedRelease = computed(
  () => envIsProduction.value || directDeployDenied.value,
)

const lastRelease = computed(() => unit.value?.last_release || null)
const lastReleaseReleaseId = computed(() => lastRelease.value?.application_release_id || '')
const lastReleaseSessionId = computed(() => lastRelease.value?.release_session_id || '')
const lastReleaseDeployId = computed(() => lastRelease.value?.service_deploy_id || '')
const canOpenLastRelease = computed(
  () =>
    Boolean(
      lastReleaseReleaseId.value || lastReleaseSessionId.value || lastReleaseDeployId.value,
    ),
)
const createReleaseBlockReason = computed(() => {
  const u = unit.value
  if (!u?.app_id && !u?.service_id) return '缺少应用或服务，无法开出发版单'
  return ''
})

const goLastRelease = () => {
  if (lastReleaseReleaseId.value) {
    router.push({ name: 'ApplicationReleaseDetail', params: { id: lastReleaseReleaseId.value } })
    return
  }
  if (lastReleaseSessionId.value) {
    router.push({ name: 'ReleaseSessionDetail', params: { id: lastReleaseSessionId.value } })
    return
  }
  if (lastReleaseDeployId.value) {
    router.push({ name: 'ServiceDeployDetail', params: { id: lastReleaseDeployId.value } })
  }
}

const deploysTabSubtitle = computed(
  () => '本单元的制品发布与回滚历史。回滚到某版请走对照页，不要在行上直接提交。',
)

/** awaiting_user 优先，便于用户先处理卡住的会话 */
const primaryActiveSession = computed(() => {
  const list = activeReleaseSessions.value || []
  if (!list.length) return null
  return (
    list.find((s) => s.status === 'awaiting_user') ||
    list.find((s) => s.status === 'open') ||
    list[0]
  )
})

/** 运行面 / 部署 Tab 入口阻断（权威仍以对照页 blockers 为准） */
const rollbackPreviousBlockReason = computed(() => {
  if (primaryActiveSession.value) return '请先办结或取消发布会话'
  const ok = (deploys.value || []).filter(
    (d) => d?.status === 'success' || d?.status === 'rollback_success',
  )
  if (ok.length < 2) return '还没有可回的上一版'
  return ''
})

const goUnitRollback = (toId) => {
  const q = toId ? { to: toId } : { focus: 'previous' }
  router.push({ name: 'DeployUnitRollback', params: { id: route.params.id }, query: q })
}

const goUnitRollbackPrevious = () => {
  if (rollbackPreviousBlockReason.value) return
  goUnitRollback()
}

const deploysLoading = ref(false)
const syncingDeploys = ref(false)
const deploys = ref([])

const deployModalVisible = ref(false)
const deploying = ref(false)
const deployControlHint = ref(null)
const showBreakglassOption = ref(false)
const artifactsLoading = ref(false)
const artifactOptions = ref([])
const artifactLoadError = ref('')
const qualityEval = ref(null)
const qualityEvalLoading = ref(false)
const qualityMap = ref({})
const deployForm = reactive({
  artifact_id: '',
  artifact_tag: '',
  artifact_ref: '',
  manual_tag: false,
  strategy: 'rolling',
  pipeline_id: '',
  remark: '',
  batch_size: 1,
  pause_between_batches: false,
  switch_requires_approve: true,
  auto_retire_old: false,
  canary_steps: '10,50,100',
  requires_approve_per_step: true,
  use_breakglass: false,
  breakglass_reason: '',
})

const artifactText = computed(() => {
  const id = unit.value?.workload_spec?.artifact_id
  const ref = unit.value?.workload_spec?.artifact_ref
  const tag = unit.value?.workload_spec?.artifact_tag
  if (id) return `${ref || '-'}:${tag || '-'} (${String(id).slice(0, 8)}…)`
  if (!ref && !tag) return '-'
  return `${ref || '-'}:${tag || '-'}`
})

const selectedArtifactMeta = computed(() => {
  const a = artifactOptions.value.find((x) => x.id === deployForm.artifact_id)
  if (!a) return ''
  const parts = []
  if (a.tag) parts.push(`版本 ${a.tag}`)
  if (a.platform) parts.push(`架构 ${a.platform}`)
  return parts.join(' · ') || '已选择版本'
})

const qualityGateHint = computed(() => {
  const e = qualityEval.value
  if (!e || e.result === 'pass' || e.result === 'off') return null
  const reasons = (e.reasons || [])
    .map((r) => `${r.kind}: ${r.message}`)
    .slice(0, 3)
    .join('；')
  if (e.blocked) {
    return {
      type: 'error',
      title: '质量门禁已阻断',
      message: reasons || '当前版本未通过质量阈值，无法发起部署。请先补齐证据或调整档位/环境策略。',
    }
  }
  if (e.result === 'warn') {
    return {
      type: 'warn',
      title: '质量门禁告警',
      message: reasons || '当前版本未完全满足阈值，本环境为 warn 模式，仍可部署。',
    }
  }
  if (e.result === 'fail') {
    return {
      type: 'warn',
      title: '质量门禁未通过',
      message: reasons || '当前版本未通过质量阈值；本环境未阻断提交，仍可部署。',
    }
  }
  return null
})

const quickDeployBlockReason = computed(() => {
  if (!deployForm.artifact_id?.trim()) return '请选择上线版本'
  if (qualityEval.value?.blocked) return '质量门禁已阻断，请更换版本或先处理质量证据'
  if (showBreakglassOption.value && !deployForm.use_breakglass) {
    return '当前环境禁止直发，请开启「紧急上线」后再部署'
  }
  if (deployForm.use_breakglass && !deployForm.breakglass_reason?.trim()) {
    return '请填写紧急上线原因'
  }
  if (deployControlHint.value?.type === 'error') {
    return deployControlHint.value.message || '当前环境策略不允许部署'
  }
  return ''
})

const canSubmitQuickDeploy = computed(() => !quickDeployBlockReason.value)

async function loadDeployArtifacts() {
  artifactOptions.value = []
  artifactLoadError.value = ''
  qualityEval.value = null
  const envId = unit.value?.environment_id
  const serviceId = unit.value?.service_id
  if (!envId || !serviceId) {
    artifactLoadError.value = '当前部署单元信息不完整，请先完善环境与服务关联后再试。'
    return
  }
  const arch = String(unit.value?.target?.cpu_arch || '').trim()
  if (unit.value?.platform === 'vm' && !arch) {
    artifactLoadError.value =
      '当前是虚拟机部署，但未设置目标架构。请先编辑部署单元补充架构信息。'
    return
  }
  artifactsLoading.value = true
  try {
    const params = {
      environment_id: envId,
      service_id: serviceId,
      status: 'available',
      deployable: true,
      variant: 'release',
      page_size: 50,
      page_number: 1,
    }
    if (arch && arch !== 'multi') {
      params.platform = arch
    }
    const data = await API.flow.ArtifactList(params)
    let items = data?.items || []
    if (arch && arch !== 'multi') {
      const multi = await API.flow.ArtifactList({
        ...params,
        platform: 'multi',
      })
      const seen = new Set(items.map((x) => x.id))
      for (const m of multi?.items || []) {
        if (!seen.has(m.id)) items.push(m)
      }
    }
    artifactOptions.value = items
    qualityMap.value = await loadQualityEvalMap(
      items.map((x) => x.id),
      envId,
    )
    if (!items.length) {
      artifactLoadError.value =
        '当前环境还没有可上线的版本。请先到环境里登记可用版本，再回来部署。'
    }
    const preferId = unit.value?.workload_spec?.artifact_id
    if (preferId && items.some((x) => x.id === preferId)) {
      deployForm.artifact_id = preferId
      onArtifactSelect(preferId)
    } else if (unit.value?.workload_spec?.artifact_tag) {
      const hit = items.find((x) => x.tag === unit.value.workload_spec.artifact_tag)
      if (hit) {
        deployForm.artifact_id = hit.id
        onArtifactSelect(hit.id)
      }
    }
  } catch (e) {
    artifactLoadError.value = e?.message || '加载可上线版本失败，请稍后重试'
    qualityMap.value = {}
  } finally {
    artifactsLoading.value = false
  }
}

function onArtifactSelect(id) {
  const a = artifactOptions.value.find((x) => x.id === id)
  if (!a) {
    qualityEval.value = null
    return
  }
  deployForm.artifact_id = a.id
  deployForm.artifact_tag = a.tag || a.digest || ''
  deployForm.artifact_ref = a.repository || a.uri || ''
  deployForm.manual_tag = false
  loadQualityEval(a.id)
}

async function loadQualityEval(artifactId) {
  qualityEval.value = null
  const id = String(artifactId || '').trim()
  if (!id) return
  qualityEvalLoading.value = true
  try {
    qualityEval.value = await API.flow.ArtifactQualityEval(id, {
      environment_id: unit.value?.environment_id,
    })
  } catch {
    qualityEval.value = null
  } finally {
    qualityEvalLoading.value = false
  }
}

function goArtifactEvidence() {
  const id = deployForm.artifact_id
  if (!id) return
  deployModalVisible.value = false
  router.push({
    name: 'AppArtifactDetail',
    params: { id },
    query: { tab: 'evidence' },
  })
}

const goRegisterVersion = () => {
  const envId = unit.value?.environment_id
  if (!envId) {
    Message.warning('当前部署单元未关联环境，无法跳转登记')
    return
  }
  deployModalVisible.value = false
  router.push({
    name: 'ArtifactCreate',
    params: { envId },
    query: unit.value?.service_id ? { service_id: unit.value.service_id } : undefined,
  })
}

const configDrift = computed(() => {
  const current = Number(configMeta.value?.current_release_no || 0)
  const live = Number(configMeta.value?.live_release_no || 0)
  return current > 0 && current !== live
})

/**
 * 「此刻在跑」才有运行时长 ✓：已退出 / 已停止的实例（Succeeded / Failed / Evicted）若照算
 * `now - started_at`，数字会一路往上涨 ✗ —— 它们的运行时长需要 `finished_at`，本列先显示 `—` ✓。
 */
const instanceIsRunning = (record) =>
  ['running', 'unhealthy'].includes(String(record?.status || ''))

const instanceColumns = [
  { title: '实例', slotName: 'instance_key', width: 220, ellipsis: true, tooltip: true },
  { title: '类型', dataIndex: 'kind', width: 88 },
  { title: '状态', slotName: 'status', width: 120 },
  { title: '就绪', slotName: 'ready', width: 96 },
  // 时间列紧邻状态列：Pending / NotReady 时「创建时间有、启动/就绪时间空」⇒ 一眼看出卡在哪 ✓
  // 创建 + 启动合并为一格两行（`created_started` ✓）：两者是"同一个实例的时间线"，拆两列
  // 既占横向空间、又要在两列之间来回对照 ✗；上下两行读起来就是"创建 → 启动"一条线 ✓。
  { title: '创建 / 启动', slotName: 'created_started', width: 240 },
  { title: '运行时长', slotName: 'uptime', width: 116 },
  { title: '就绪时间', slotName: 'ready_at', width: 160 },
  { title: '镜像', slotName: 'image', ellipsis: true, tooltip: true },
  { title: '重启', slotName: 'restart_count', width: 72 },
  { title: '节点 / IP', slotName: 'node', width: 160, ellipsis: true },
  { title: '说明', slotName: 'message', ellipsis: true, tooltip: true },
  { title: '操作', slotName: 'ops', width: 220, fixed: 'right' },
]

const activeDeploy = computed(() =>
  (deploys.value || []).find((d) => d && !isTerminalDeployStatus(d.status)),
)

const unitActionMap = computed(() => {
  const map = {}
  for (const item of unitOpsActions.value || []) {
    if (item?.action) map[item.action] = item
  }
  return map
})

const unitOpDisabled = (action) => Boolean(unitActionMap.value[action]?.disabled)

const unitOpPresent = (action) => {
  if ((unitOpsActions.value || []).length) {
    return Boolean(unitActionMap.value[action])
  }
  return unitOpVisible(action)
}

const unitOpDisabledReason = (action) => {
  const held = approvalHold.blockReason(action)
  if (held) return held
  const item = unitActionMap.value[action]
  if (item?.disabled) return item.reason || '当前不能执行该操作'
  return ''
}

/** 按运行态状态机展示按钮：不可用则不渲染（非 disabled 隐藏） */
const unitOpVisible = (action) => {
  if (!unit.value || unit.value.status === 'deleting') return false
  if ((unitOpsActions.value || []).length) {
    return !unitOpDisabled(action)
  }
  const phase = unit.value.phase || 'pending'
  switch (action) {
    case 'delete':
      return phase === 'released' || phase === 'pending'
    case 'release':
    case 'restart':
    case 'stop':
    case 'scale':
      return phase !== 'released' && phase !== 'pending'
    default:
      return false
  }
}

const showScaleCta = computed(() => {
  const u = unit.value
  if (!u || u.platform !== 'k8s' || u.status === 'deleting') return false
  if ((unitOpsActions.value || []).length) {
    return Boolean(unitActionMap.value.scale)
  }
  return unitOpVisible('scale')
})

const scaleBlockReason = computed(() => {
  const held = approvalHold.blockReason('scale')
  if (held) return held
  const item = unitActionMap.value.scale
  if (item?.disabled) return item.reason || '当前不能调整副本'
  if (primaryActiveSession.value) return '有进行中发布会话，请在会话里放量，或等办结后再改副本'
  return ''
})

const scaleModal = reactive({
  visible: false,
  loading: false,
  replicas: 1,
  ready: 0,
  currentDesired: 0,
})

const scaleSubmitBlockReason = computed(() => {
  if (scaleBlockReason.value) return scaleBlockReason.value
  const n = Number(scaleModal.replicas)
  if (!Number.isInteger(n) || n < 1) return '期望副本至少为 1；缩到 0 请用「停止」'
  if (n > 999) return '期望副本不能超过 999'
  if (n === Number(scaleModal.currentDesired)) return '与当前运行副本相同'
  return ''
})

const openScaleModal = () => {
  if (!showScaleCta.value) return
  const u = unit.value
  const ready = workloadObserve.value?.runtime?.ready_count ?? u?.ready_replicas ?? 0
  const liveDesired = workloadObserve.value?.runtime?.desired_count ?? ready
  const configured =
    (u?.desired_replicas > 0 ? u.desired_replicas : 0) ||
    u?.workload_spec?.replicas ||
    (liveDesired > 0 ? liveDesired : 1)
  scaleModal.ready = ready
  scaleModal.currentDesired = liveDesired
  scaleModal.replicas = configured > 0 ? configured : 1
  scaleModal.visible = true
}

const submitScale = async () => {
  if (scaleSubmitBlockReason.value) {
    Message.warning(scaleSubmitBlockReason.value)
    return
  }
  scaleModal.loading = true
  try {
    const replicas = Number(scaleModal.replicas)
    const resp = await API.instanceOps.ExecuteUnitOp(
      unit.value.id,
      'scale',
      { replicas },
      { skipErrorMessage: true },
    )
    Message.success(resp?.message || '已调整副本')
    scaleModal.visible = false
    await loadUnit()
    await loadInstances()
    await loadWorkloadObserve()
    await loadUnitOpsActions()
  } catch (e) {
    if (
      captureUnitApproval(e, {
        action: 'scale',
        body: { action: 'scale', replicas: Number(scaleModal.replicas) },
        label: `调整副本到 ${Number(scaleModal.replicas)}`,
      })
    ) {
      scaleModal.visible = false
      return
    }
    Message.error(e?.message || '调整副本失败')
  } finally {
    scaleModal.loading = false
  }
}

const heroMoreHasQuickDeploy = computed(
  () =>
    preferPavedRelease.value &&
    !primaryActiveSession.value &&
    hasPerm('mdeploy.deploy:write'),
)
const heroMoreHasRuntimeOps = computed(
  () => unitOpPresent('restart') || unitOpPresent('stop'),
)
const heroMoreHasDestructiveOps = computed(
  () => unitOpVisible('release') || unitOpVisible('delete'),
)
const heroMoreMenuVisible = computed(
  () =>
    heroMoreHasQuickDeploy.value ||
    heroMoreHasRuntimeOps.value ||
    heroMoreHasDestructiveOps.value,
)
const heroMoreMenuLoading = computed(() => Boolean(unitOpLoading.value) || deleting.value)

const heroMoreMenuItems = computed(() => {
  const busy = Boolean(unitOpLoading.value)
  const items = []
  if (heroMoreHasQuickDeploy.value) {
    items.push({
      key: 'quick_deploy',
      label: '快速部署',
      icon: IconSend,
      disabled: busy || deploying.value,
    })
  }
  if (unitOpPresent('restart')) {
    const reason = unitOpDisabledReason('restart')
    items.push({
      key: 'restart',
      label: '重启',
      icon: IconRefresh,
      disabled: busy || Boolean(reason),
      disabledReason: reason,
    })
  }
  if (unitOpPresent('stop')) {
    const reason = unitOpDisabledReason('stop')
    items.push({
      key: 'stop',
      label: '停止',
      icon: IconPause,
      disabled: busy || Boolean(reason),
      disabledReason: reason,
    })
  }
  if (items.length && heroMoreHasDestructiveOps.value) {
    items.push({ key: '__divider__', divider: true })
  }
  if (unitOpVisible('release')) {
    const reason = unitOpDisabledReason('release')
    items.push({
      key: 'release',
      label: '释放',
      icon: IconExport,
      tone: 'danger',
      disabled: busy || Boolean(reason),
      disabledReason: reason,
    })
  }
  if (unitOpVisible('delete')) {
    const reason = unitOpDisabledReason('delete')
    items.push({
      key: 'delete',
      label: '删除',
      icon: IconDelete,
      tone: 'danger',
      disabled: busy || deleting.value || Boolean(reason),
      disabledReason: reason,
    })
  }
  return items
})

const onHeroMoreSelect = (key) => {
  if (key === 'quick_deploy') {
    openDeployModal()
    return
  }
  if (key === 'delete') {
    confirmDelete()
    return
  }
  if (key === 'restart' || key === 'stop' || key === 'release') {
    runUnitOp(key)
  }
}

const loadUnitOpsActions = async () => {
  if (!unit.value?.id) return
  try {
    const resp = await API.instanceOps.ListUnitOpsActions(unit.value.id)
    unitOpsActions.value = resp?.items || []
  } catch {
    unitOpsActions.value = []
  }
}

const runUnitOp = (action) => {
  if (!unit.value || !unitOpPresent(action)) return
  const gated = unitOpDisabledReason(action)
  if (gated) {
    Message.warning(gated)
    return
  }
  const labels = { restart: '重启', stop: '停止', release: '释放' }
  Modal.confirm({
    title: `${labels[action] || action}部署单元`,
    content:
      action === 'release'
        ? '将删除集群侧工作负载并标记为已释放，部署单元与部署记录保留。'
        : `确认对「${unit.value.name}」执行${labels[action] || action}？`,
    okButtonProps: action === 'release' ? { status: 'danger' } : undefined,
    onOk: async () => {
      unitOpLoading.value = action
      try {
        const resp = await API.instanceOps.ExecuteUnitOp(unit.value.id, action, {}, {
          skipErrorMessage: true,
        })
        Message.success(resp?.message || '操作成功')
        await loadUnit()
        await loadInstances()
        await loadWorkloadObserve()
        await loadUnitOpsActions()
        if (action !== 'stop') await loadDeploys()
      } catch (e) {
        if (
          captureUnitApproval(e, {
            action,
            label: `${labels[action] || action}部署单元`,
          })
        ) {
          return
        }
        Message.error(e?.message || '操作失败')
      } finally {
        unitOpLoading.value = ''
      }
    },
  })
}

const openInstanceTerminal = (record, mode) => {
  if (!record?.id) return
  router.push({
    name: mode === 'shell' ? 'DeployUnitInstanceShell' : 'DeployUnitInstanceLogs',
    params: { id: route.params.id, instanceId: record.id },
  })
}

const notReadyInstance = computed(
  () => (instances.value || []).find((row) => row && row.ready === false) || null,
)

const openUnhealthyLogs = () => {
  const inst = notReadyInstance.value
  if (inst?.id) {
    openInstanceTerminal(inst, 'logs')
    return
  }
  if (!unit.value?.id) return
  router.replace({
    name: 'DeployUnitDetail',
    params: { id: unit.value.id },
    query: { ...route.query, tab: 'instances' },
  })
}

const runInstanceOp = (record, action) => {
  if (!record?.id) return
  const labels = { restart: '重启', stop: '停止' }
  Modal.confirm({
    title: `${labels[action] || action}实例`,
    content: `确认对实例「${record.instance_key}」执行${labels[action] || action}？`,
    onOk: async () => {
      instanceOpLoading.value = `${record.id}:${action}`
      try {
        const resp = await API.instanceOps.ExecuteInstanceOp(record.id, action)
        Message.success(resp?.message || '操作成功')
        await loadInstances()
        await loadUnitOpsActions()
      } catch (e) {
        Message.error(e?.message || '操作失败')
      } finally {
        instanceOpLoading.value = ''
      }
    },
  })
}

const releaseViewColumns = [
  { title: 'Release', slotName: 'release_no', width: 90 },
  { title: '来源', slotName: 'source', width: 90 },
  { title: '上线态', slotName: 'rollout', width: 130 },
  { title: '备注', dataIndex: 'remark', ellipsis: true, tooltip: true },
  { title: '时间', slotName: 'create_at', width: 168 },
  { title: '标记', slotName: 'current', width: 90, align: 'center' },
  { title: '操作', slotName: 'ops', width: 180, align: 'center' },
]

const deployColumns = [
  { title: '状态', slotName: 'status', width: 96 },
  { title: '策略', dataIndex: 'strategy', width: 88 },
  { title: '制品', slotName: 'artifact', ellipsis: true, tooltip: true },
  { title: '进度', slotName: 'progress', width: 160 },
  { title: '说明', slotName: 'message', ellipsis: true },
  { title: '操作', slotName: 'ops', width: 260, fixed: 'right' },
]

const isTerminalDeploy = (status) => isTerminalDeployStatus(status)

const goServiceDeployDetail = (deployId) => {
  if (!deployId) return
  router.push(
    serviceDeployDetailRoute(deployId, {
      from: 'deploy_unit',
      deploy_unit_id: String(route.params.id || ''),
    }),
  )
}

const canAdvance = (record) => canAdvanceDeploy(record)

const canSyncOne = (record) => canSyncDeploy(record)

const canCancel = (record) => !isTerminalDeploy(record.status)

const canRollbackTo = (record) =>
  record && (record.status === 'success' || record.status === 'rollback_success')

const goEdit = () => {
  router.push({ name: 'DeployUnitEdit', params: { id: route.params.id } })
}

const confirmDelete = () => {
  if (!unit.value || unit.value.status === 'deleting') return
  if (!unitOpVisible('delete')) {
    Message.warning('请先执行「释放」，运行态为「已释放」后方可删除')
    return
  }
  Modal.confirm({
    title: '删除部署单元',
    content: `确认删除「${unit.value.name}」？部署单元及其配置关联将被移除，此操作不可恢复。`,
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      deleting.value = true
      try {
        await API.instanceOps.ExecuteUnitOp(unit.value.id, 'delete')
        Message.success('已删除')
        router.push({ name: 'DeployManage' })
      } catch (e) {
        Message.error(e?.message || '删除失败')
      } finally {
        deleting.value = false
      }
    },
  })
}

const loadUnit = async () => {
  loading.value = true
  try {
    unit.value = await API.mdeploy.DeployUnitDetail(route.params.id)
    await Promise.all([
      loadUnitOpsActions(),
      loadWorkloadObserve(),
      loadGatewayName(),
      loadRegistryName(),
      loadTrafficObserve(),
      loadActiveReleaseSessions(),
      loadEnvAndPolicy(),
      loadDeploys(),
    ])
  } catch {
    unit.value = null
    workloadObserve.value = null
    gatewayName.value = ''
    registryName.value = ''
    trafficObserve.value = null
    activeReleaseSessions.value = []
    envIsProduction.value = false
    unitEnvType.value = ''
    directDeployDenied.value = false
  } finally {
    loading.value = false
  }
}

const isActiveSessionStatus = (status) => status === 'open' || status === 'awaiting_user'

const mergeSessionsById = (lists) => {
  const map = new Map()
  for (const list of lists) {
    for (const s of list || []) {
      if (!s?.id || !isActiveSessionStatus(s.status)) continue
      map.set(s.id, s)
    }
  }
  return [...map.values()].sort((a, b) => {
    const rank = (s) => (s.status === 'awaiting_user' ? 0 : 1)
    const d = rank(a) - rank(b)
    if (d !== 0) return d
    return String(b.create_at || '').localeCompare(String(a.create_at || ''))
  })
}

const loadActiveReleaseSessions = async () => {
  if (!unit.value?.id) {
    activeReleaseSessions.value = []
    return
  }
  activeSessionsLoading.value = true
  try {
    const tasks = [
      API.mdeploy.ReleaseSessionList({
        deploy_unit_id: unit.value.id,
        active_only: true,
        page_size: 20,
        page_number: 1,
      }),
    ]
    if (unit.value.lane_id && unit.value.service_id && unit.value.environment_id) {
      tasks.push(
        API.mdeploy.ReleaseSessionList({
          lane_id: unit.value.lane_id,
          service_id: unit.value.service_id,
          environment_id: unit.value.environment_id,
          active_only: true,
          page_size: 20,
          page_number: 1,
        }),
      )
    }
    const results = await Promise.all(tasks.map((p) => p.catch(() => ({ items: [] }))))
    activeReleaseSessions.value = mergeSessionsById(results.map((r) => r?.items || []))
  } catch {
    activeReleaseSessions.value = []
  } finally {
    activeSessionsLoading.value = false
  }
}

const goActiveSession = (session) => {
  if (!session?.id) return
  router.push({ name: 'ReleaseSessionDetail', params: { id: session.id } })
}

const goRelatedSessions = () => {
  const u = unit.value
  if (!u) return
  const query = {}
  if (u.lane_id) {
    query.lane_id = u.lane_id
  } else if (u.service_id && u.environment_id) {
    query.service_id = u.service_id
    query.environment_id = u.environment_id
  }
  query.status = primaryActiveSession.value?.status || 'awaiting_user'
  router.push({ name: 'ReleaseSessionList', query })
}

const loadConfig = async () => {
  if (!unit.value) return
  configLoading.value = true
  try {
    const resp = await API.mdeploy.DescribeDeployConfigByUnit({
      deploy_unit_id: unit.value.id,
    })
    configMeta.value = resp || emptyConfigMeta()
    await loadReleases()
  } catch (e) {
    configMeta.value = emptyConfigMeta()
    Message.error(e?.message || '加载配置失败')
  } finally {
    configLoading.value = false
  }
}

const loadReleases = async () => {
  if (!unit.value) return
  releasesLoading.value = true
  try {
    const resp = await API.mdeploy.ConfigReleaseList({
      deploy_unit_id: unit.value.id,
      page_size: 50,
      page_number: 1,
    })
    releases.value = resp?.items || []
    selectedReleaseKeys.value = []
  } catch {
    releases.value = []
    selectedReleaseKeys.value = []
  } finally {
    releasesLoading.value = false
  }
}

const goConfigManage = () => {
  router.push({ name: 'DeployUnitConfigManage', params: { id: unit.value.id } })
}

const goCreateRelease = () => {
  const u = unit.value
  if (!u) return
  if (createReleaseBlockReason.value) return
  const query = {}
  if (u.app_id) query.application_id = u.app_id
  if (u.service_id) query.service_id = u.service_id
  router.push({ name: 'ApplicationReleaseCreate', query })
}

const loadEnvAndPolicy = async () => {
  const envId = unit.value?.environment_id
  if (!envId) {
    envIsProduction.value = false
    unitEnvType.value = ''
    directDeployDenied.value = false
    return
  }
  const [env, policy] = await Promise.all([
    API.cmdb.EnvironmentDetail(envId).catch(() => null),
    API.mdeploy
      .DeployPolicyEffective({
        environment_id: envId,
        namespace: unit.value?.namespace || undefined,
      })
      .catch(() => null),
  ])
  envIsProduction.value = Boolean(env?.is_production)
  unitEnvType.value = String(env?.env_type || env?.type || '').toLowerCase()
  directDeployDenied.value = String(policy?.direct_deploy || '').toLowerCase() === 'deny'
}

const releasePreviewVisible = ref(false)
const releasePreviewRecord = ref(null)
const openReleasePreview = (record) => {
  releasePreviewRecord.value = record
  releasePreviewVisible.value = true
}

const selectedReleaseKeys = ref([])
const releaseRowSelection = reactive({
  type: 'checkbox',
  showCheckedAll: false,
  selectedRowKeys: selectedReleaseKeys,
  onChange: (keys) => {
    if (keys.length > 2) {
      Message.warning('请选择恰好 2 个版本进行对比')
      selectedReleaseKeys.value = keys.slice(-2)
      return
    }
    selectedReleaseKeys.value = keys
  },
})

const releaseDiffVisible = ref(false)
const releaseDiffPair = ref([])

const canOpenReleaseDiff = computed(() =>
  Boolean(
    resolveConfigReleaseDiffPair(releases.value, { selected: selectedReleaseKeys.value }),
  ),
)

const releaseDiffRecords = computed(() => releaseDiffPair.value)

const openReleaseDiff = () => {
  const pair = resolveConfigReleaseDiffPair(releases.value, {
    selected: selectedReleaseKeys.value,
  })
  if (!pair) {
    if (selectedReleaseKeys.value.length === 1) {
      Message.warning('当前版本无上一版可对比')
    } else {
      Message.warning('请选择 1 或 2 个版本进行对比')
    }
    return
  }
  releaseDiffPair.value = pair
  releaseDiffVisible.value = true
}

const openReleaseDiffWithPrev = (record) => {
  const pair = resolveConfigReleaseDiffPair(releases.value, { focus: record })
  if (!pair) {
    Message.warning('已是首个版本，无上一版可对比')
    return
  }
  releaseDiffPair.value = pair
  releaseDiffVisible.value = true
}

watch(releaseDiffVisible, (visible) => {
  if (!visible) releaseDiffPair.value = []
})

const loadWorkloadObserve = async () => {
  if (!unit.value?.id) return
  workloadObserveLoading.value = true
  try {
    workloadObserve.value = await API.mdeploy.DeployUnitWorkloadObserve(unit.value.id)
  } catch (e) {
    workloadObserve.value = null
    Message.error(e?.message || '加载工作负载观测失败')
  } finally {
    workloadObserveLoading.value = false
  }
}

const loadGatewayName = async () => {
  gatewayName.value = ''
  const ref = resolvedGatewayId.value
  if (!ref) return
  try {
    const gw = await API.mdeploy.GatewayDetail(ref)
    gatewayName.value = gw?.name || ''
  } catch {
    gatewayName.value = ''
  }
}

const loadRegistryName = async () => {
  registryName.value = ''
  const ref = unit.value?.registry_binding?.registry_facility_ref
  if (!ref || !unit.value?.environment_id) return
  try {
    const resp = await API.mdeploy.DiscoveryRegistries(unit.value.environment_id)
    const hit = (resp?.items || []).find((r) => r.facility_id === ref)
    registryName.value = hit?.name || ''
  } catch {
    registryName.value = ''
  }
}

const loadTrafficObserve = async () => {
  const u = unit.value
  if (!u?.lane_id || !u.service_id || !u.environment_id) {
    trafficObserve.value = null
    trafficObserveError.value = ''
    return
  }
  trafficObserveLoading.value = true
  trafficObserveError.value = ''
  try {
    trafficObserve.value = await API.mdeploy.TrafficObserve({
      service_id: u.service_id,
      environment_id: u.environment_id,
      lane_id: u.lane_id,
    })
  } catch (e) {
    trafficObserve.value = null
    trafficObserveError.value = e?.message || '读取网关权重失败'
  } finally {
    trafficObserveLoading.value = false
  }
}

const goLaneSessions = () => {
  const u = unit.value
  if (!u?.lane_id) return
  router.push({
    name: 'ReleaseSessionList',
    query: {
      lane_id: u.lane_id,
      environment_id: u.environment_id,
      service_id: u.service_id,
    },
  })
}

/** 半泳道补齐对端：带入 lane / 形态，落到对应平台创建页 */
const goCompleteLane = () => {
  const u = unit.value
  if (!u) return
  const shape = u.release_shape || 'blue_green'
  const sessionType =
    shape === 'multi_slot' ? 'canary' : shape === 'gray' ? 'gray' : shape === 'blue_green' ? 'blue_green' : 'rolling'
  const name = u.platform === 'vm' ? 'DeployUnitCreateVm' : 'DeployUnitCreateK8s'
  router.push({
    name,
    query: {
      session_type: sessionType,
      lane_id: u.lane_id || '',
      service_id: u.service_id || '',
      environment_id: u.environment_id || '',
      app_id: u.app_id || '',
      capacity_class: u.capacity_class || '',
      release_shape: shape,
      slot_role: (u.lane_integrity?.missing || [])[0] || '',
    },
  })
}

const loadInstances = async () => {
  if (!unit.value) return
  instancesLoading.value = true
  try {
    const resp = await API.mdeploy.ServiceInstanceList({
      deploy_unit_id: unit.value.id,
      page_size: 100,
      page_number: 1,
    })
    instances.value = resp?.items || []
  } catch {
    instances.value = []
  } finally {
    instancesLoading.value = false
  }
}

const handleSync = async () => {
  if (!unit.value) return
  syncing.value = true
  try {
    await API.mdeploy.SyncServiceInstances({ deploy_unit_id: unit.value.id })
    Message.success('已触发同步')
    await loadInstances()
    await loadWorkloadObserve()
    await loadUnitOpsActions()
    await loadUnit()
  } catch (e) {
    Message.warning(e?.message || '同步暂未就绪（P1）')
  } finally {
    syncing.value = false
  }
}

const loadDeploys = async () => {
  if (!unit.value) return
  deploysLoading.value = true
  try {
    const resp = await API.mdeploy.ServiceDeployList({
      deploy_unit_id: unit.value.id,
      page_size: 50,
      page_number: 1,
    })
    deploys.value = resp?.items || []
  } catch {
    deploys.value = []
  } finally {
    deploysLoading.value = false
  }
}

const syncOneDeploy = async (record) => {
  try {
    const next = await API.mdeploy.SyncServiceDeploy(record.id)
    const toast = syncDeployToast(next || record)
    if (toast.type === 'warning') Message.warning(toast.text)
    else Message.success(toast.text)
    await loadDeploys()
  } catch (e) {
    Message.error(e?.message || '同步失败')
  }
}

const syncAllRunningDeploys = async () => {
  const targets = deploys.value.filter((d) => canSyncDeploy(d))
  if (!targets.length) {
    Message.info('没有需要同步的部署')
    return
  }
  syncingDeploys.value = true
  try {
    const results = await Promise.all(targets.map((d) => API.mdeploy.SyncServiceDeploy(d.id)))
    const failed = results.find((r) => r?.status === 'rollback_failed' || r?.status === 'failed')
    if (failed) {
      const toast = syncDeployToast(failed)
      Message.warning(toast.text)
    } else {
      const still = results.find((r) => r && !isTerminalDeployStatus(r.status))
      if (still?.message) {
        Message.success(`已同步 ${targets.length} 条（仍有进行中）：${still.message}`)
      } else {
        Message.success(`已同步 ${targets.length} 条`)
      }
    }
    await loadDeploys()
  } catch (e) {
    Message.error(e?.message || '同步失败')
  } finally {
    syncingDeploys.value = false
  }
}

const advanceDeploy = async (record) => {
  let action = 'continue_batch'
  if (record.strategy === 'blue_green') action = 'switch_traffic'
  if (record.strategy === 'canary') action = 'promote_canary'
  try {
    await API.mdeploy.AdvanceServiceDeploy(record.id, { action })
    Message.success(action === 'switch_traffic' ? '已切流' : action === 'promote_canary' ? '已放量' : '已推进')
    await loadDeploys()
  } catch (e) {
    Message.error(e?.message || '推进失败')
  }
}

const cancelDeploy = async (record) => {
  try {
    await API.mdeploy.CancelServiceDeploy(record.id, { remark: 'cancelled from UI' })
    Message.success('已取消')
    await loadDeploys()
  } catch (e) {
    Message.error(e?.message || '取消失败')
  }
}

const onTabChange = (key) => {
  if (key === 'config') loadConfig()
  if (key === 'instances') {
    loadInstances()
    loadDeploys()
  }
  if (key === 'deploys') loadDeploys()
}

watch(activeTab, (key) => {
  onTabChange(key)
})

const resetDeployControlHint = () => {
  deployControlHint.value = null
  showBreakglassOption.value = false
}

const evaluateDeployControl = async (source = 'direct') => {
  if (!unit.value?.id) return null
  try {
    const result = await API.mdeploy.EvaluateDeployControl({
      deploy_unit_id: unit.value.id,
      environment_id: unit.value.environment_id,
      strategy: deployForm.strategy,
      source,
      breakglass_reason: deployForm.breakglass_reason?.trim() || undefined,
    })
    return result
  } catch (e) {
    Message.error(e?.message || '部署管控预检失败')
    return null
  }
}

const openDeployModal = async () => {
  deployForm.artifact_id = ''
  deployForm.artifact_tag = unit.value?.workload_spec?.artifact_tag || ''
  deployForm.artifact_ref = unit.value?.workload_spec?.artifact_ref || ''
  deployForm.manual_tag = false
  deployForm.strategy = 'rolling'
  deployForm.pipeline_id = ''
  deployForm.remark = ''
  deployForm.batch_size = 1
  deployForm.pause_between_batches = false
  deployForm.switch_requires_approve = true
  deployForm.auto_retire_old = false
  deployForm.canary_steps = '10,50,100'
  deployForm.requires_approve_per_step = true
  deployForm.use_breakglass = false
  deployForm.breakglass_reason = ''
  resetDeployControlHint()
  deployModalVisible.value = true
  await loadDeployArtifacts()

  const result = await evaluateDeployControl('direct')
  if (!result) return
  if (result.allowed) {
    deployControlHint.value = null
    return
  }
  if (result.code === 'DIRECT_DEPLOY_DENIED') {
    showBreakglassOption.value = !!result.policy?.breakglass_enabled
    deployControlHint.value = {
      type: 'warning',
      title: '当前环境限制直接上线',
      message:
        friendlyControlReason(result.reason) ||
        '请走正式发布流程。如需紧急处理，可开启下方「紧急上线」。',
    }
    return
  }
  deployControlHint.value = {
    type: 'error',
    title: '暂时无法部署',
    message: friendlyControlReason(result.reason) || '当前环境策略不允许部署，请联系管理员。',
  }
}

function friendlyControlReason(reason) {
  const raw = String(reason || '').trim()
  if (!raw) return ''
  return raw
    .replace(/Blueprint|blueprint|蓝图/gi, '正式发布流程')
    .replace(/breakglass/gi, '紧急上线')
    .replace(/直发/g, '直接上线')
    .replace(/部署单元页/g, '本页')
}

const submitDeploy = async () => {
  if (!deployForm.artifact_id?.trim()) {
    Message.warning('请选择要上线的版本')
    return
  }
  const source = deployForm.use_breakglass ? 'breakglass' : 'direct'
  if (source === 'breakglass' && !deployForm.breakglass_reason?.trim()) {
    Message.warning('请填写紧急上线原因')
    return
  }

  const precheck = await evaluateDeployControl(source)
  if (!precheck) return
  if (!precheck.allowed) {
    deployControlHint.value = {
      type: 'error',
      title: '暂时无法部署',
      message: friendlyControlReason(precheck.reason) || '当前环境策略不允许部署',
    }
    if (precheck.code === 'DIRECT_DEPLOY_DENIED') {
      showBreakglassOption.value = !!precheck.policy?.breakglass_enabled
    }
    Message.error(friendlyControlReason(precheck.reason) || '部署被策略拦截')
    return
  }

  deploying.value = true
  try {
    const { serviceDeploy: created } = await quickDeployViaSession({
      unit: unit.value,
      artifactId: deployForm.artifact_id,
      artifactTag: deployForm.artifact_tag,
      artifactRef: deployForm.artifact_ref,
      deploySource: source,
      breakglassReason: source === 'breakglass' ? deployForm.breakglass_reason : undefined,
    })
    if (created?.status === 'failed') {
      Message.warning(created.message || '部署已创建，但启动失败，请到部署记录查看')
    } else if (created?.status === 'pending') {
      Message.info(created.message || '部署已创建，等待后续处理')
    } else if (created?.status === 'paused') {
      Message.info(created.message || '部署已暂停，需要人工继续')
    } else {
      Message.success(source === 'breakglass' ? '紧急上线已启动' : '快速部署已启动')
    }
    deployModalVisible.value = false
    activeTab.value = 'deploys'
    await loadDeploys()
  } catch (e) {
    const msg = String(e?.message || '快速部署失败')
    if (/secret|密钥|授权|domain|域/i.test(msg)) {
      Message.error(`${msg}（请检查配置块引用的运维密钥是否已授权给本应用/部署单元）`)
    } else {
      Message.error(msg)
    }
  } finally {
    deploying.value = false
  }
}

onMounted(async () => {
  // 运行时长（now - started_at）自己往前走：15s 一跳，秒/分级的实例不会一直停在同步那一刻 ✓
  nowTickTimer = window.setInterval(() => {
    nowTick.value = Date.now()
  }, 15000)
  await Promise.all([
    ensureDeploySpecCatalog(),
    ensureDeployUnitCatalog(),
    ensureEventCatalog(),
    ensureDeployConfigCatalog(),
    ensureInstanceOpsCatalog(),
    ensureReleaseSessionCatalog(),
    ensureServiceDeployCatalog(),
  ])
  await loadUnit()
  await loadInstances()

  // 无显式 ?tab= 且已有运行实例 → 默认落到「运行实例」（仍写回 URL，刷新可还原）
  const hasExplicitTab = Boolean(route.query.tab)
  if (!hasExplicitTab && instances.value.length > 0) {
    activeTab.value = 'instances'
    return
  }
  onTabChange(activeTab.value)
})

onUnmounted(() => {
  if (nowTickTimer) {
    window.clearInterval(nowTickTimer)
    nowTickTimer = null
  }
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.detail-runtime-panel {
  margin-bottom: 12px;
  width: 100%;
}

.du-session-alert {
  margin: 0 0 16px;
  border: 1px solid rgb(var(--warning-6));
  background: var(--color-warning-light-1);
}

.du-session-alert :deep(.arco-alert-body) {
  width: 100%;
}

.du-session-alert-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.du-session-alert-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}

.du-session-alert-meta {
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.5;
}

.du-session-alert-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 2px;
}

.du-session-alert-inline {
  border-color: rgb(var(--warning-6));
  background: var(--color-warning-light-1);
}

.du-traffic-card {
  padding: 16px 20px;
}

.du-traffic-card .mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  word-break: break-all;
}
.hero-status-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.status-tip-trigger {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  line-height: 1;
  outline: none;
}
.status-tip-icon {
  color: var(--color-text-3);
  font-size: 15px;
  transition: color 0.15s ease;
}
.status-tip-trigger:hover .status-tip-icon,
.status-tip-trigger:focus-visible .status-tip-icon {
  color: rgb(var(--primary-6));
}
.block-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.block-title-row .detail-block-title {
  margin: 0;
}

.du-tab-table-block .detail-block-title {
  margin: 0 0 12px;
}

.primary-link {
  color: rgb(var(--primary-6));
}
.detail-id-link {
  text-decoration: none;
}
.detail-id-link:hover code {
  text-decoration: underline;
}
.time-cell {
  white-space: nowrap;
  /* 时间也是数字列：等宽数字，避免列宽跳动（ui-craft） */
  font-variant-numeric: tabular-nums;
}
/* 「创建 / 启动」两行一格 ✓：行距收紧（两行同属一条时间线，不该像两条独立记录 ✗），
   标签等宽固定（创建 / 启动 都是 2 字）⇒ 两行时间**左对齐**，一眼能比先后 ✓。 */
.instance-time-cell {
  display: flex;
  flex-direction: column;
  line-height: 1.5;
}
.instance-time-label {
  display: inline-block;
  width: 34px;
  margin-right: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}
.is-muted {
  color: var(--color-text-3);
}
.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}
.quick-deploy-lead {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}
.quick-deploy-field {
  margin-bottom: 16px;
}
.quick-deploy-label {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.quick-deploy-label .req {
  margin-left: 2px;
  color: rgb(var(--danger-6));
}
.quick-deploy-extra {
  margin-top: 8px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.quick-deploy-extra .dot {
  margin: 0 6px;
}
.version-option-title {
  font-size: 13px;
  color: var(--color-text-1);
}
.version-option-meta {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  word-break: break-all;
}
.quick-deploy-notice {
  margin-bottom: 16px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.quick-deploy-notice.is-warn,
.quick-deploy-notice.is-warning {
  border-color: rgba(var(--warning-6), 0.35);
  background: rgba(var(--warning-1), 0.65);
}
.quick-deploy-notice.is-error {
  border-color: rgba(var(--danger-6), 0.28);
  background: rgba(var(--danger-1), 0.55);
}
.quick-deploy-notice-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.quick-deploy-notice-msg {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
}
.quick-deploy-notice.is-warn .quick-deploy-notice-msg,
.quick-deploy-notice.is-warning .quick-deploy-notice-msg {
  margin-top: 0;
}
.quick-deploy-notice-action {
  margin-top: 10px;
}
.quick-deploy-emergency {
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}
.quick-deploy-emergency-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}
.quick-deploy-reason {
  margin-top: 12px;
}
.quick-deploy-submit-hint {
  margin-top: 12px;
  padding: 8px 10px;
  font-size: 13px;
  line-height: 1.5;
  color: rgb(var(--orange-6));
  background: rgba(var(--orange-1), 0.45);
  border: 1px solid rgba(var(--orange-6), 0.28);
}

.scale-modal-hint {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}
</style>

<!-- popover 内容 teleport 到 body，需非 scoped -->
<style>
.du-status-guide-pop {
  display: flex;
  flex-direction: column;
  max-height: min(720px, 82vh);
  max-width: 460px;
}

.du-status-guide-pop-head {
  flex-shrink: 0;
  padding-bottom: 8px;
  margin-bottom: 2px;
  border-bottom: 1px solid var(--color-border-2);
}

.du-status-guide-pop-title {
  margin-bottom: 4px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.du-status-guide-pop-title.is-section {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.du-status-guide-pop-path {
  margin: 0 0 6px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.du-status-guide-pop-path.is-last {
  margin-bottom: 0;
}

.du-status-guide-pop-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding-right: 4px;
  margin-right: -4px;
}

.du-status-guide-pop-item {
  padding: 8px 0;
  border-top: 1px solid var(--color-border-2);
}

.du-status-guide-pop-item:first-child {
  border-top: none;
  padding-top: 8px;
}

.du-status-guide-pop-item.is-current .du-status-guide-pop-label {
  color: var(--color-text-1);
}

.du-status-guide-pop-label {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-2);
}

.du-status-guide-pop-hint {
  font-size: 12px;
  font-weight: 400;
  color: var(--color-text-3);
}

.du-status-guide-pop-current {
  margin-left: auto;
}

.du-status-guide-pop-detail {
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.du-status-guide-pop-item.is-current .du-status-guide-pop-detail {
  color: var(--color-text-2);
}

.instance-deploy-alert {
  margin-bottom: 12px;
}

.instance-deploy-alert-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.instance-deploy-alert-title {
  font-weight: 600;
  color: var(--color-text-1);
}

.instance-key-main {
  font-weight: 500;
}

.instance-key-sub,
.instance-phase {
  font-size: 12px;
}

.instance-message,
.instance-image {
  font-size: 12px;
  word-break: break-all;
}

.disabled-btn-wrap {
  display: inline-flex;
}
</style>
