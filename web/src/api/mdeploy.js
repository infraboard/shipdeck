import client from './client'

const DC = '/api/devops-server/v1/deploy_config'

const MDEPLOY_API = {
  DeployUnitList: (params) => client.get('/api/devops-server/v1/deploy_unit', { params }),
  DeployUnitDetail: (id) => client.get(`/api/devops-server/v1/deploy_unit/${id}`),
  DeployUnitGatewayCheck: (id, data) =>
    client.post(`/api/devops-server/v1/deploy_unit/${id}/gateway_check`, data || {}, {
      // 网关 502/超时是这次探测的返回，留在弹窗里，不跳系统异常页。
      skipErrorMessage: true,
      timeout: 20000,
    }),
  DeployUnitSlotProbe: (id) =>
    client.post(`/api/devops-server/v1/deploy_unit/${id}/slot_probe`, {}, {
      skipErrorMessage: true,
      timeout: 20000,
    }),
  DeployUnitCatalog: () => client.get('/api/devops-server/v1/deploy_unit/catalog'),
  CreateDeployUnit: (data) => client.post('/api/devops-server/v1/deploy_unit', data),
  UpdateDeployUnit: (id, data) => client.put(`/api/devops-server/v1/deploy_unit/${id}`, data),
  MarkDeployUnitReleased: (id, data) =>
    client.post(`/api/devops-server/v1/deploy_unit/${id}/mark-released`, data || {}),
  DeleteDeployUnit: (id) => client.delete(`/api/devops-server/v1/deploy_unit/${id}`),
  DeployUnitWorkloadObserve: (id) =>
    client.get(`/api/devops-server/v1/deploy_unit/${id}/workload-observe`),
  DeployUnitWorkloadConfig: (id) =>
    client.get(`/api/devops-server/v1/deploy_unit/${id}/workload-config`),
  ValidateDeployUnitWorkloadConfig: (id, data) =>
    client.post(`/api/devops-server/v1/deploy_unit/${id}/workload-config/validate`, data),
  SaveDeployUnitWorkloadConfig: (id, data) =>
    client.put(`/api/devops-server/v1/deploy_unit/${id}/workload-config`, data),

  // 应用配置 / 配置块
  DeployConfigCatalog: () => client.get(`${DC}/catalog`),

  ConfigBlockList: (params) => client.get(`${DC}/blocks`, { params }),
  CreateConfigBlock: (data) => client.post(`${DC}/blocks`, data),
  ConfigBlockDetail: (id) => client.get(`${DC}/blocks/${id}`),
  UpdateConfigBlock: (id, data) => client.put(`${DC}/blocks/${id}`, data),
  UpdateConfigBlockMeta: (id, data) => client.put(`${DC}/blocks/${id}/meta`, data),
  DeleteConfigBlock: (id) => client.delete(`${DC}/blocks/${id}`),
  DisableConfigBlock: (id) => client.post(`${DC}/blocks/${id}/disable`),

  ConfigBlockRevisions: (id, params) => client.get(`${DC}/blocks/${id}/revisions`, { params }),
  DescribeConfigBlockRevision: (id, rev) => client.get(`${DC}/blocks/${id}/revisions/${rev}`),
  DiffConfigBlockRevisions: (id, params) =>
    client.get(`${DC}/blocks/${id}/revisions/diff`, { params }),
  ConfigBlockRevisionRefs: (id, rev) => client.get(`${DC}/blocks/${id}/revisions/${rev}/refs`),
  RollbackConfigBlock: (id, data) => client.post(`${DC}/blocks/${id}/rollback`, data),

  ConfigBlocksAvailable: (params) => client.get(`${DC}/blocks/available`, { params }),

  AttachmentList: (params) => client.get(`${DC}/attachments`, { params }),
  CreateAttachment: (data) => client.post(`${DC}/attachments`, data),
  UpdateAttachment: (id, data) => client.put(`${DC}/attachments/${id}`, data),
  DeleteAttachment: (id) => client.delete(`${DC}/attachments/${id}`),

  DescribeDeployConfigByUnit: (params) => client.get(`${DC}/by-deploy-unit`, { params }),
  PreviewEffectiveConfig: (params) => client.get(`${DC}/preview-effective`, { params }),
  PublishConfig: (data) => client.post(`${DC}/publish`, data),
  RollbackUnitConfig: (data) => client.post(`${DC}/rollback`, data),

  ConfigReleaseList: (params) => client.get(`${DC}/releases`, { params }),
  ConfigReleaseDetail: (id, params) => client.get(`${DC}/releases/${id}`, { params }),

  CopyConfigPreview: (params) => client.get(`${DC}/copy-preview`, { params }),
  CopyConfigApply: (data) => client.post(`${DC}/copy-apply`, data),

  ConfigPolicyEffective: (params) => client.get(`${DC}/config-policies/effective`, { params }),
  ConfigPolicyList: (params) => client.get(`${DC}/config-policies`, { params }),
  EnsureConfigPolicy: (data) => client.post(`${DC}/config-policies`, data),
  UpdateConfigPolicy: (id, data) => client.put(`${DC}/config-policies/${id}`, data),
  DeleteConfigPolicy: (id) => client.delete(`${DC}/config-policies/${id}`),

  ServiceInstanceList: (params) => client.get('/api/devops-server/v1/service_instance', { params }),
  SyncServiceInstances: (data) => client.post('/api/devops-server/v1/service_instance/sync', data),

  ServiceDeployList: (params) => client.get('/api/devops-server/v1/service_deploy', { params }),
  ServiceDeployDetail: (id) => client.get(`/api/devops-server/v1/service_deploy/${id}`),
  CreateServiceDeploy: (data) => client.post('/api/devops-server/v1/service_deploy', data),
  AdvanceServiceDeploy: (id, data) => client.post(`/api/devops-server/v1/service_deploy/${id}/advance`, data),
  CancelServiceDeploy: (id, data) => client.post(`/api/devops-server/v1/service_deploy/${id}/cancel`, data),
  SyncServiceDeploy: (id) => client.post(`/api/devops-server/v1/service_deploy/${id}/sync`, {}),
  RetryServiceDeploy: (id, data) => client.post(`/api/devops-server/v1/service_deploy/${id}/retry`, data || {}),
  // 已废弃：请用 RollbackDeployUnit
  RollbackServiceDeploy: (data) => client.post('/api/devops-server/v1/service_deploy/rollback', data),
  ServiceDeployCatalog: () => client.get('/api/devops-server/v1/service_deploy/catalog'),
  DeployStatsCatalog: () => client.get('/api/devops-server/v1/deploy_stats/catalog'),
  DeployStatsEnv: (id, params) =>
    client.get(`/api/devops-server/v1/deploy_stats/environments/${id}`, { params, timeout: 15000 }),
  DeployStatsEnvSpaces: (id, params, config) =>
    client.get(`/api/devops-server/v1/deploy_stats/environments/${id}/spaces`, {
      params,
      timeout: 15000,
      ...config,
    }),
  DeployStatsEnvCompareTrend: (id, params, config) =>
    client.get(`/api/devops-server/v1/deploy_stats/environments/${id}/compare_trend`, {
      params,
      timeout: 15000,
      ...config,
    }),
  DeployStatsSpace: (params, config) =>
    client.get('/api/devops-server/v1/deploy_stats/space', { params, timeout: 15000, ...config }),
  DeployStatsSpaceCompareTrend: (params, config) =>
    client.get('/api/devops-server/v1/deploy_stats/space/compare_trend', {
      params,
      timeout: 15000,
      ...config,
    }),
  DeployUnitRollbackPlan: (id, params) =>
    client.get(`/api/devops-server/v1/deploy_unit/${id}/rollback_plan`, { params }),
  RollbackDeployUnit: (id, data, config) =>
    client.post(`/api/devops-server/v1/deploy_unit/${id}/rollback`, data, config),

  ReleaseSessionCatalog: () => client.get('/api/devops-server/v1/release_session/catalog'),
  ReleaseSessionList: (params) => client.get('/api/devops-server/v1/release_session', { params }),
  ReleaseSessionDetail: (id) => client.get(`/api/devops-server/v1/release_session/${id}`),
  // 灰度链路诊断（只读）：返回是否可测、阻塞项与排障提示。
  // 空间显式传入：token 的当前空间可能与会话空间不同（排障时踩过）。
  // 统一对账：就绪度总览（含启动自检 + 每条缺口带 session_id/next_action 可下钻）
  ReconcileReadiness: () => client.get('/api/devops-server/v1/reconcile/readiness'),
  // 一键修复：返回 outcomes（含**框架强制复核**的 verified —— 只有缺口真的减少才算成功）
  ReconcileConverge: () =>
    client.post('/api/devops-server/v1/reconcile/converge', {}, {
      headers: { 'Content-Type': 'application/json' },
    }),
  ReleaseSessionGrayLink: (id, namespace) =>
    client.get(`/api/devops-server/v1/release_session/${id}/gray_link`, {
      params: namespace ? { namespace } : undefined,
    }),
  CreateReleaseSession: (data) => client.post('/api/devops-server/v1/release_session', data),
  ReleaseSessionAction: (id, data, config) =>
    client.post(`/api/devops-server/v1/release_session/${id}/action`, data, config),
  CompleteReleaseSession: (id, data) => client.post(`/api/devops-server/v1/release_session/${id}/complete`, data || {}),
  CancelReleaseSession: (id, data) => client.post(`/api/devops-server/v1/release_session/${id}/cancel`, data || {}),
  FailReleaseSession: (id, data) => client.post(`/api/devops-server/v1/release_session/${id}/fail`, data || {}),
  RollbackReleaseSession: (id, data) => client.post(`/api/devops-server/v1/release_session/${id}/rollback`, data || {}),

  TrafficSwitch: (data) => client.post('/api/devops-server/v1/traffic/switch', data),
  TrafficPromote: (data) => client.post('/api/devops-server/v1/traffic/promote', data),
  TrafficWhitelist: (data) => client.post('/api/devops-server/v1/traffic/whitelist', data),
  TrafficObserve: (params) => client.get('/api/devops-server/v1/traffic/observe', { params }),
  TrafficOpList: (params) => client.get('/api/devops-server/v1/traffic', { params }),
  TrafficOpDetail: (id) => client.get(`/api/devops-server/v1/traffic/${id}`),
  TrafficCatalog: () => client.get('/api/devops-server/v1/traffic/catalog'),

  GatewayCatalog: () => client.get('/api/devops-server/v1/gateway/catalog'),
  GatewayList: (params) => client.get('/api/devops-server/v1/gateway', { params }),
  GatewayDetail: (id) => client.get(`/api/devops-server/v1/gateway/${id}`),
  CreateGateway: (data) => client.post('/api/devops-server/v1/gateway', data),
  UpdateGateway: (id, data) => client.put(`/api/devops-server/v1/gateway/${id}`, data),
  DeleteGateway: (id) => client.delete(`/api/devops-server/v1/gateway/${id}`),
  ProbeGateway: (data) => client.post('/api/devops-server/v1/gateway/probe', data),
  ProbeGatewayById: (id) => client.post(`/api/devops-server/v1/gateway/${id}/probe`, {}),
  GatewayRoutes: (id) => client.get(`/api/devops-server/v1/gateway/${id}/routes`),
  GatewayUpstreams: (id) => client.get(`/api/devops-server/v1/gateway/${id}/upstreams`),
  GatewayBindings: (id) => client.get(`/api/devops-server/v1/gateway/${id}/bindings`),
  GatewayMetrics: (id) => client.get(`/api/devops-server/v1/gateway/${id}/metrics`),
  GatewayAdmit: (id) => client.get(`/api/devops-server/v1/gateway/${id}/admit`),
  GatewayAdmitRule: (id, ruleId) => client.get(`/api/devops-server/v1/gateway/${id}/admit/rules/${ruleId}`),
  SyncGatewayAdmitRule: (id, ruleId) =>
    client.post(`/api/devops-server/v1/gateway/${id}/admit/rules/${ruleId}/sync`, {}),
  SaveGatewayAdmit: (id, data) => client.put(`/api/devops-server/v1/gateway/${id}/admit`, data),
  SyncGatewayAdmit: (id) => client.post(`/api/devops-server/v1/gateway/${id}/admit/sync`, {}),
  ReleaseSessionAdmit: (id) => client.get(`/api/devops-server/v1/release_session/${id}/admit`),
  SaveReleaseSessionAdmit: (id, data) => client.put(`/api/devops-server/v1/release_session/${id}/admit`, data),
  DeleteReleaseSessionAdmit: (id) => client.delete(`/api/devops-server/v1/release_session/${id}/admit`),
  SyncReleaseSessionAdmit: (id) => client.post(`/api/devops-server/v1/release_session/${id}/admit/sync`, {}),
  ReleaseProgramAdmit: (id) => client.get(`/api/devops-server/v1/release_program/${id}/admit`),
  SaveReleaseProgramAdmit: (id, data) => client.put(`/api/devops-server/v1/release_program/${id}/admit`, data),
  DeleteReleaseProgramAdmit: (id) => client.delete(`/api/devops-server/v1/release_program/${id}/admit`),
  SyncReleaseProgramAdmit: (id) => client.post(`/api/devops-server/v1/release_program/${id}/admit/sync`, {}),

  DiscoveryCatalog: () => client.get('/api/devops-server/v1/discovery/catalog'),
  DiscoveryRegistries: (environmentId) =>
    client.get(`/api/devops-server/v1/discovery/environments/${environmentId}/registries`),
  DiscoveryInjectPreview: (params) =>
    client.get('/api/devops-server/v1/discovery/inject_preview', { params }),

  ReleaseProgramCatalog: () => client.get('/api/devops-server/v1/release_program/catalog'),
  ReleaseProgramLinkTemplateList: (params) =>
    client.get('/api/devops-server/v1/release_program/link_templates', { params }),
  ReleaseProgramLinkTemplateDetail: (id) =>
    client.get(`/api/devops-server/v1/release_program/link_templates/${id}`),
  ReleaseProgramLinkTemplateCreate: (data) =>
    client.post('/api/devops-server/v1/release_program/link_templates', data),
  ReleaseProgramLinkTemplateUpdate: (id, data) =>
    client.put(`/api/devops-server/v1/release_program/link_templates/${id}`, data),
  ReleaseProgramLinkTemplateDelete: (id) =>
    client.delete(`/api/devops-server/v1/release_program/link_templates/${id}`),
  ReleaseProgramList: (params) => client.get('/api/devops-server/v1/release_program', { params }),
  ReleaseProgramDetail: (id) => client.get(`/api/devops-server/v1/release_program/${id}`),
  ReleaseProgramCreate: (data) => client.post('/api/devops-server/v1/release_program', data),
  ReleaseProgramComplete: (id, data) =>
    client.post(`/api/devops-server/v1/release_program/${id}/complete`, data || {}),
  ReleaseProgramCancel: (id, data) =>
    client.post(`/api/devops-server/v1/release_program/${id}/cancel`, data || {}),
  ReleaseProgramSyncEntryGateway: (id, data) =>
    client.post(`/api/devops-server/v1/release_program/${id}/sync_entry_gateway`, data || {}),
  ReleaseProgramUpdateDyePolicy: (id, data) =>
    client.put(`/api/devops-server/v1/release_program/${id}/dye_policy`, data || {}),

  ReleaseSessionInjectPreview: (id, params) =>
    client.get(`/api/devops-server/v1/release_session/${id}/inject_preview`, { params }),

  // 部署管控
  EvaluateDeployControl: (data) => client.post('/api/devops-server/v1/deploy_control/evaluate', data),
  DeployPolicyList: (params) => client.get('/api/devops-server/v1/deploy_control/policies', { params }),
  DeployPolicyEffective: (params) =>
    client.get('/api/devops-server/v1/deploy_control/policies/effective', { params }),
  DeployPolicyDetail: (id) => client.get(`/api/devops-server/v1/deploy_control/policies/${id}`),
  EnsureDeployPolicy: (data) => client.post('/api/devops-server/v1/deploy_control/policies', data),
  UpdateDeployPolicy: (id, data) => client.put(`/api/devops-server/v1/deploy_control/policies/${id}`, data),
  DeleteDeployPolicy: (id) => client.delete(`/api/devops-server/v1/deploy_control/policies/${id}`),
  DeployWindowList: (params) => client.get('/api/devops-server/v1/deploy_control/windows', { params }),
  DeployWindowDetail: (id) => client.get(`/api/devops-server/v1/deploy_control/windows/${id}`),
  CreateDeployWindow: (data) => client.post('/api/devops-server/v1/deploy_control/windows', data),
  UpdateDeployWindow: (id, data) => client.put(`/api/devops-server/v1/deploy_control/windows/${id}`, data),
  DeleteDeployWindow: (id) => client.delete(`/api/devops-server/v1/deploy_control/windows/${id}`),
  BreakglassEventList: (params) =>
    client.get('/api/devops-server/v1/deploy_control/breakglass-events', { params }),
  BreakglassEventDetail: (id) =>
    client.get(`/api/devops-server/v1/deploy_control/breakglass-events/${id}`),
  ReviewBreakglassEvent: (id, data) =>
    client.post(`/api/devops-server/v1/deploy_control/breakglass-events/${id}/review`, data || {}),

  // 部署模版
  DeployTemplateCatalog: () => client.get('/api/devops-server/v1/deploy_template/catalog'),
  DeployTemplateList: (params) => client.get('/api/devops-server/v1/deploy_template', { params }),
  DeployTemplateDetail: (id) => client.get(`/api/devops-server/v1/deploy_template/${id}`),
  CreateDeployTemplate: (data) => client.post('/api/devops-server/v1/deploy_template', data),
  UpdateDeployTemplate: (id, data) => client.put(`/api/devops-server/v1/deploy_template/${id}`, data),
  DeleteDeployTemplate: (id) => client.delete(`/api/devops-server/v1/deploy_template/${id}`),
  ResolveDeployTemplate: (data) => client.post('/api/devops-server/v1/deploy_template/resolve', data),
  RenderDeployTemplate: (data) => client.post('/api/devops-server/v1/deploy_template/render', data),
  GetDeployTemplateStarter: (platform, kind, starterId) =>
    client.get(`/api/devops-server/v1/deploy_template/starters/${platform}/${kind}/${starterId}`),

  // 部署规格
  DeploySpecCatalog: () => client.get('/api/devops-server/v1/deploy_spec/catalog'),
  DeploySpecList: (params) => client.get('/api/devops-server/v1/deploy_spec', { params }),
  DeploySpecDetail: (id) => client.get(`/api/devops-server/v1/deploy_spec/${id}`),
  CreateDeploySpec: (data) => client.post('/api/devops-server/v1/deploy_spec', data),
  UpdateDeploySpec: (id, data) => client.put(`/api/devops-server/v1/deploy_spec/${id}`, data),
  DeleteDeploySpec: (id) => client.delete(`/api/devops-server/v1/deploy_spec/${id}`),
  ImportDeploySpec: (data) => client.post('/api/devops-server/v1/deploy_spec/import', data),
  ResolveDeploySpec: (data) => client.post('/api/devops-server/v1/deploy_spec/resolve', data),
  PreviewDeploySpecScale: (data) => client.post('/api/devops-server/v1/deploy_spec/preview-scale', data),
  GetDeploySpecPreset: (mode, profile, size) =>
    client.get(`/api/devops-server/v1/deploy_spec/presets/${mode}/${profile}/${size}`),

  // 应用发布（发版单）
  ApplicationReleaseCatalog: () =>
    client.get('/api/devops-server/v1/application_release/catalog'),
  ApplicationReleaseSuggestPath: (params) =>
    client.get('/api/devops-server/v1/application_release/suggest-path', { params }),
  ApplicationReleaseVisibleEnvironments: (params) =>
    client.get('/api/devops-server/v1/application_release/visible-environments', { params }),
  ApplicationReleaseCDReadiness: (params) =>
    client.get('/api/devops-server/v1/application_release/cd-readiness', { params }),
  ApplicationReleaseList: (params) =>
    client.get('/api/devops-server/v1/application_release', { params }),
  ApplicationReleaseDetail: (id, params) =>
    client.get(`/api/devops-server/v1/application_release/${id}`, { params }),
  ApplicationReleaseCreate: (data) =>
    client.post('/api/devops-server/v1/application_release', data),
  ApplicationReleaseUpdate: (id, data) =>
    client.put(`/api/devops-server/v1/application_release/${id}`, data),
  ApplicationReleaseStart: (id) =>
    client.post(`/api/devops-server/v1/application_release/${id}/start`, {}),
  ApplicationReleaseInitPreRelease: (id, stageKey, data, config) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/init-pre-release`,
      data || {},
      config || {},
    ),
  ApplicationReleaseBindArtifacts: (id, stageKey, data, config) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/bind-artifacts`,
      data || {},
      config || {},
    ),
  ApplicationReleaseCaptureBaseline: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/capture-baseline`,
      data || {},
    ),
  ApplicationReleaseOpenExecution: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/open-execution`,
      data || {},
    ),
  ApplicationReleaseRequestPromote: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/request-promote`,
      data || {},
    ),
  ApplicationReleaseAdvance: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/advance`,
      data || {},
    ),
  ApplicationReleaseRetreat: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/retreat`,
      data || {},
    ),
  ApplicationReleaseSetTracks: (id, stageKey, data) =>
    client.put(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/tracks`,
      data || {},
    ),
  // 某阶段验证轨（只读）：详情首屏只带焦点阶段的「每主体最新一条未作废运行」，
  // 切焦点 / 点「历次运行」时才取（惰性 ✓）。include_history=true 取完整追加记录。
  ApplicationReleaseStageTrackHistory: (id, stageKey, params) =>
    client.get(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/tracks`,
      { params },
    ),
  ApplicationReleaseTrackReportFile: (id, pipelineTaskId) =>
    client.get(
      `/api/devops-server/v1/application_release/${id}/track-runs/report-file`,
      { params: { pipeline_task_id: pipelineTaskId } },
    ),
  ApplicationReleaseRunTrack: (id, stageKey, trackKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/tracks/${encodeURIComponent(trackKey)}/run`,
      data || {},
    ),
  ApplicationReleaseDecideTrack: (id, stageKey, trackKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/tracks/${encodeURIComponent(trackKey)}/decide`,
      data || {},
    ),
  ApplicationReleaseAdmit: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/admit`,
      data || {},
    ),
  ApplicationReleaseRejectAdmission: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/reject-admission`,
      data || {},
    ),
  ApplicationReleaseRequestAdmission: (id, stageKey) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/request-admission`,
      {},
    ),
  ApplicationReleaseApprovalList: (params) =>
    client.get('/api/devops-server/v1/application_release/approvals', { params }),
  ApplicationReleaseApprovalAdmit: (ticketId, data) =>
    client.post(
      `/api/devops-server/v1/application_release/approvals/${encodeURIComponent(ticketId)}/admit`,
      data || {},
    ),
  ApplicationReleaseApprovalReject: (ticketId, data) =>
    client.post(
      `/api/devops-server/v1/application_release/approvals/${encodeURIComponent(ticketId)}/reject`,
      data || {},
    ),
  ApplicationReleaseClose: (id, data) =>
    client.post(`/api/devops-server/v1/application_release/${id}/close`, data || {}),
  ApplicationReleaseCreateRemediation: (id, stageKey, data) =>
    client.post(
      `/api/devops-server/v1/application_release/${id}/stages/${encodeURIComponent(stageKey)}/remediation`,
      data || {},
    ),
  ApplicationReleaseRemediationDetail: (rid) =>
    client.get(`/api/devops-server/v1/application_release/remediations/${rid}`),
  ApplicationReleaseRollbackMember: (rid, serviceId) =>
    client.post(
      `/api/devops-server/v1/application_release/remediations/${rid}/members/${encodeURIComponent(serviceId)}/rollback`,
      {},
    ),
  ApplicationReleaseCompleteRemediation: (rid) =>
    client.post(`/api/devops-server/v1/application_release/remediations/${rid}/complete`, {}),

  // 系统组件（平台内置组件的安装 / 升级 / 回滚 / 版本漂移）
  SystemComponentCatalog: (params) =>
    client.get('/api/devops-server/v1/system_component', { params }),
  SystemComponentInstalls: (params) =>
    client.get('/api/devops-server/v1/system_component/installs', { params }),
  // 安装/回滚是**长耗时**操作（含健康门禁轮询），必须显式放宽超时：
  // 全局默认只有 5s，用默认值会在 5 秒后报超时而后端仍在继续执行。
  InstallSystemComponent: (id, data) =>
    client.post(`/api/devops-server/v1/system_component/${id}/install`, data || {}, {
      timeout: 1800000,
    }),
  RollbackSystemComponent: (installId) =>
    client.post(`/api/devops-server/v1/system_component/installs/${installId}/rollback`, {}, {
      timeout: 1800000,
    }),
  SystemComponentDrift: () =>
    client.get('/api/devops-server/v1/system_component/drift', { timeout: 30000 }),

  // 空间发版策略
  SpaceReleasePolicyDescribe: (params) =>
    client.get('/api/devops-server/v1/space_release_policy', { params }),
  SpaceReleasePolicyUpsert: (data) =>
    client.put('/api/devops-server/v1/space_release_policy', data || {}),
}

export default MDEPLOY_API
