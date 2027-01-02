import client from './client'

const FLOW_API = {
  AgentList: (params) => {
    return client.get('/api/devops-server/v1/agent', { params })
  },
  AgentDetail: (id) => {
    return client.get(`/api/devops-server/v1/agent/${id}`)
  },
  AgentCatalog: () => {
    return client.get('/api/devops-server/v1/agent/catalog')
  },
  AgentRuntime: (id) => {
    return client.get(`/api/devops-server/v1/agent/${id}/runtime`)
  },
  AgentMetrics: (id, params) => {
    return client.get(`/api/devops-server/v1/agent/${id}/metrics`, { params: params || {} })
  },
  AgentGatewayBoard: () => {
    return client.get('/api/devops-server/v1/agent/gateway/board')
  },
  AgentGatewayRebalance: (data) => {
    return client.post('/api/devops-server/v1/agent/gateway/rebalance', data || {})
  },
  AgentKick: (id) => {
    return client.post(`/api/devops-server/v1/agent/${id}/kick`)
  },
  AgentEcho: (id) => {
    return client.post(`/api/devops-server/v1/agent/${id}/echo`)
  },
  AgentDrain: (id, data) => {
    return client.post(`/api/devops-server/v1/agent/${id}/drain`, data || { on: true })
  },
  AgentRepairOccupancy: (id) => {
    return client.post(`/api/devops-server/v1/agent/${id}/repair_occupancy`)
  },
  CreateAgent: (data) => {
    return client.post('/api/devops-server/v1/agent', data)
  },
  UpdateAgent: (id, data) => {
    return client.put(`/api/devops-server/v1/agent/${id}`, data)
  },
  DeleteAgent: (id) => {
    return client.delete(`/api/devops-server/v1/agent/${id}`)
  },
  SecretCatalog: () => {
    return client.get('/api/devops-server/v1/secret/catalog')
  },
  SecretStorageStatus: (params) => {
    return client.get('/api/devops-server/v1/secret/storage/status', { params: params || {} })
  },
  /** 平台请求加密公钥（MLE）：创建/更新 Secret 可用 secret_value_sealed */
  GetPlatformEncryption: () => {
    return client.get('/api/devops-server/v1/secret/platform_encryption')
  },
  SecretList: (params) => {
    return client.get('/api/devops-server/v1/secret', { params })
  },
  SecretDetail: (id) => {
    return client.get(`/api/devops-server/v1/secret/${id}`)
  },
  SecretUsage: (id) => {
    return client.get(`/api/devops-server/v1/secret/${id}/usage`)
  },
  SecretMigrateDomain: (id, data) => {
    return client.post(`/api/devops-server/v1/secret/${id}/migrate-domain`, data || {})
  },
  SecretMigrateStorage: (id, data) => {
    return client.post(`/api/devops-server/v1/secret/${id}/migrate-storage`, data || {})
  },
  CreateSecret: (data) => {
    return client.post('/api/devops-server/v1/secret', data)
  },
  /** 开通托管平台 CI 引用（需 flow.secret:provision_platform_ci） */
  ProvisionPlatformCI: (data) => {
    return client.post('/api/devops-server/v1/secret/provision_platform_ci', data || {})
  },
  /** 平台 CI 约定名开通状态 */
  PlatformCIStatus: (params) => {
    return client.get('/api/devops-server/v1/secret/platform_ci_status', { params })
  },
  UpdateSecret: (data) => {
    return client.put('/api/devops-server/v1/secret', data)
  },
  DeleteSecret: (secretId) => {
    return client.delete('/api/devops-server/v1/secret', {
      data: { secret_id: String(secretId) },
    })
  },
  SecretVersions: (id, params) => {
    return client.get(`/api/devops-server/v1/secret/${id}/versions`, { params })
  },
  SecretVersionDetail: (id, version) => {
    return client.get(`/api/devops-server/v1/secret/${id}/versions/${version}`)
  },
  RollbackSecretVersion: (id, data) => {
    return client.post(`/api/devops-server/v1/secret/${id}/versions/rollback`, data)
  },
  TriggerSecretRotation: (id) => {
    return client.post(`/api/devops-server/v1/secret/${id}/rotate/trigger`)
  },
  UpdateSecretRotation: (id, data) => {
    return client.put(`/api/devops-server/v1/secret/${id}/rotation`, data)
  },
  UpdateSecretAccess: (id, data) => {
    return client.put(`/api/devops-server/v1/secret/${id}/access`, data)
  },
  UpdateSecretShare: (id, data) => {
    return client.put(`/api/devops-server/v1/secret/${id}/share`, data)
  },
  UpdateSecretOwners: (id, data) => {
    return client.put(`/api/devops-server/v1/secret/${id}/owners`, data)
  },
  UpdateSecretLifecycle: (id, data) => {
    return client.put(`/api/devops-server/v1/secret/${id}/lifecycle`, data)
  },
  PreviewSecretNotify: (id, data) => {
    return client.post(`/api/devops-server/v1/secret/${id}/notify/preview`, data || {})
  },
  TestSecretNotify: (id) => {
    return client.post(`/api/devops-server/v1/secret/${id}/notify/test`)
  },
  ScanSecretLifecycle: () => {
    return client.post('/api/devops-server/v1/secret/lifecycle/scan')
  },
  SecretLifecycleStats: (params) => {
    return client.get('/api/devops-server/v1/secret/lifecycle/stats', { params })
  },
  SecretNotifyInbox: (params) => {
    return client.get('/api/devops-server/v1/secret/notify/inbox', { params })
  },
  MarkSecretNotifyInboxRead: (data) => {
    return client.post('/api/devops-server/v1/secret/notify/inbox/read', data || {})
  },
  ShareableSecretList: (params) => {
    return client.get('/api/devops-server/v1/secret/shareable', { params })
  },
  CrontabCatalog: () => {
    return client.get('/api/devops-server/v1/crontab/catalog')
  },
  ScheduleList: (params) => {
    return client.get('/api/devops-server/v1/crontab', { params })
  },
  ScheduleDetail: (id) => {
    return client.get(`/api/devops-server/v1/crontab/${id}`)
  },
  CreateSchedule: (data) => {
    return client.post('/api/devops-server/v1/crontab', data)
  },
  UpdateSchedule: (id, data) => {
    return client.put(`/api/devops-server/v1/crontab/${id}`, data)
  },
  DeleteSchedule: (id) => {
    return client.delete(`/api/devops-server/v1/crontab/${id}`)
  },
  TriggerSchedule: (id) => {
    return client.post(`/api/devops-server/v1/crontab/${id}/trigger`)
  },
  CronRecordList: (params) => {
    return client.get('/api/devops-server/v1/crontab/records', { params })
  },
  CronRecordDetail: (id) => {
    return client.get(`/api/devops-server/v1/crontab/records/${id}`)
  },
  TriggerCatalog: () => {
    return client.get('/api/devops-server/v1/trigger/catalog')
  },
  TriggerPolicyList: (params) => {
    return client.get('/api/devops-server/v1/trigger', { params })
  },
  TriggerPolicyDetail: (id, params) => {
    return client.get(`/api/devops-server/v1/trigger/${id}`, { params })
  },
  CreateTriggerPolicy: (data) => {
    return client.post('/api/devops-server/v1/trigger', data)
  },
  UpdateTriggerPolicy: (id, data) => {
    return client.put(`/api/devops-server/v1/trigger/${id}`, data)
  },
  DeleteTriggerPolicy: (id) => {
    return client.delete(`/api/devops-server/v1/trigger/${id}`)
  },
  ManualTriggerPolicy: (data) => {
    return client.post('/api/devops-server/v1/trigger/manual', data)
  },
  TriggerRecordList: (params) => {
    return client.get('/api/devops-server/v1/trigger/records', { params })
  },
  TriggerRecordDetail: (id) => {
    return client.get(`/api/devops-server/v1/trigger/records/${id}`)
  },
  RetryTriggerRecord: (id) => {
    return client.post(`/api/devops-server/v1/trigger/records/${id}/retry`)
  },
  JobList: (params) => {
    return client.get('/api/devops-server/v1/job', { params })
  },
  JobDetail: (id) => {
    return client.get(`/api/devops-server/v1/job/${id}`)
  },
  JobRunnerCatalog: (params) => {
    return client.get('/api/devops-server/v1/job/catalog', { params })
  },
  JobEnumCatalog: () => {
    return client.get('/api/devops-server/v1/job/enum-catalog')
  },
  JobSubcategories: (params) => {
    return client.get('/api/devops-server/v1/job/subcategories', { params })
  },
  CreateJob: (data) => {
    return client.post('/api/devops-server/v1/job', data)
  },
  UpdateJob: (id, data) => {
    return client.put(`/api/devops-server/v1/job/${id}`, data)
  },
  ChangeJobStatus: (id, data) => {
    return client.post(`/api/devops-server/v1/job/${id}/status`, data)
  },
  DeleteJob: (idOrName) => {
    return client.delete('/api/devops-server/v1/job', {
      data: { id_or_name: String(idOrName) },
    })
  },
  PipelineTemplateList: (params) => {
    return client.get('/api/devops-server/v1/pipeline_template', { params })
  },
  PipelineTemplateDetail: (id, params) => {
    return client.get(`/api/devops-server/v1/pipeline_template/${id}`, { params })
  },
  /** Fork 系统空间平台模板到当前空间（需 flow.template:fork） */
  ForkPipelineTemplate: (data) => {
    return client.post('/api/devops-server/v1/pipeline_template/fork', data)
  },
  SyncForkPipelineTemplate: (id, data) => {
    return client.post(`/api/devops-server/v1/pipeline_template/${id}/sync_fork`, data || {})
  },
  PipelineTemplateCatalog: () => {
    return client.get('/api/devops-server/v1/pipeline_template/catalog-options')
  },
  CreatePipelineTemplate: (data) => {
    return client.post('/api/devops-server/v1/pipeline_template', data)
  },
  UpdatePipelineTemplate: (id, data) => {
    return client.put(`/api/devops-server/v1/pipeline_template/${id}`, data)
  },
  DeletePipelineTemplate: (id) => {
    return client.delete(`/api/devops-server/v1/pipeline_template/${id}`)
  },
  PipelineTaskCatalog: () => {
    return client.get('/api/devops-server/v1/pipeline_task/catalog')
  },
  PipelineAdmissionStats: (params) => {
    return client.get('/api/devops-server/v1/pipeline_task/admission_stats', { params })
  },
  PipelineTaskList: (params) => {
    return client.get('/api/devops-server/v1/pipeline_task', { params })
  },
  PipelineTaskAnalytics: (params) => {
    return client.get('/api/devops-server/v1/pipeline_task/analytics', { params, timeout: 20000 })
  },
  PipelineTaskDetail: (id, params) => {
    return client.get(`/api/devops-server/v1/pipeline_task/${id}`, { params })
  },
  RunPipeline: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task', data)
  },
  SyncPipeline: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task/sync', data)
  },
  CancelPipeline: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task/cancel', data)
  },
  PipelineTaskAudit: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task/audit', data)
  },
  PipelineTaskResumeWaiting: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task/resume_waiting', data)
  },
  PipelineTaskRerun: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task/rerun', data)
  },
  PipelineTaskRerunFromCheckpoint: (data) => {
    return client.post('/api/devops-server/v1/pipeline_task/rerun_from_checkpoint', data)
  },
  TaskList: (params) => {
    return client.get('/api/devops-server/v1/tasks', { params })
  },
  TaskAnalytics: (params) => {
    return client.get('/api/devops-server/v1/tasks/analytics', { params, timeout: 20000 })
  },
  TaskDetail: (id) => {
    return client.get(`/api/devops-server/v1/tasks/${id}`)
  },
  TaskCatalog: () => {
    return client.get('/api/devops-server/v1/tasks/catalog')
  },
  CancelTask: (id, data) => {
    return client.post(`/api/devops-server/v1/tasks/${id}/cancel`, data || {})
  },
  RunTask: (data) => {
    return client.post('/api/devops-server/v1/tasks', data)
  },
  TaskLogList: (taskId, params) => {
    return client.get(`/api/devops-server/v1/task_log/tasks/${taskId}`, { params })
  },
  ApplicationList: (params) => {
    return client.get('/api/devops-server/v1/application', { params })
  },
  ApplicationCatalog: () => {
    return client.get('/api/devops-server/v1/application/catalog')
  },
  ApplicationDetail: (id, params) => {
    return client.get(`/api/devops-server/v1/application/${id}`, { params })
  },
  CreateApplication: (data) => {
    return client.post('/api/devops-server/v1/application', data)
  },
  UpdateApplication: (id, data) => {
    return client.put(`/api/devops-server/v1/application/${id}`, data)
  },
  DeleteApplication: (idOrName) => {
    return client.delete('/api/devops-server/v1/application', {
      data: { id_or_name: String(idOrName) },
    })
  },
  AppServiceList: (appId, params) => {
    return client.get(`/api/devops-server/v1/application/${appId}/services`, { params })
  },
  AppServiceDetail: (appId, serviceId) => {
    return client.get(`/api/devops-server/v1/application/${appId}/services/${serviceId}`)
  },
  CreateAppService: (appId, data) => {
    return client.post(`/api/devops-server/v1/application/${appId}/services`, data)
  },
  UpdateAppService: (appId, serviceId, data) => {
    return client.put(`/api/devops-server/v1/application/${appId}/services/${serviceId}`, data)
  },
  DeleteAppService: (appId, serviceId) => {
    return client.delete(`/api/devops-server/v1/application/${appId}/services/${serviceId}`)
  },
  EventCatalog: () => {
    return client.get('/api/devops-server/v1/pipeline_events/catalog', { skipErrorMessage: true })
  },
  EventList: (params) => {
    return client.get('/api/devops-server/v1/pipeline_events', { params, skipErrorMessage: true })
  },
  ArtifactCatalog: () => client.get('/api/devops-server/v1/artifact/catalog'),
  ArtifactAnalytics: (params) =>
    client.get('/api/devops-server/v1/artifact/analytics', { params, timeout: 30000 }),
  ArtifactList: (params, config) =>
    client.get('/api/devops-server/v1/artifact', { params, ...(config || {}) }),
  ArtifactDetail: (id) => client.get(`/api/devops-server/v1/artifact/${id}`),
  CreateArtifact: (data) => client.post('/api/devops-server/v1/artifact', data),
  RegisterArtifact: (data) => client.post('/api/devops-server/v1/artifact/register', data),
  UpdateArtifact: (id, data) => client.put(`/api/devops-server/v1/artifact/${id}`, data),
  DeleteArtifact: (id) => client.delete(`/api/devops-server/v1/artifact/${id}`),
  DeprecateArtifact: (id) => client.post(`/api/devops-server/v1/artifact/${id}/deprecate`),
  YankArtifact: (id) => client.post(`/api/devops-server/v1/artifact/${id}/yank`),
  PinArtifact: (id, data) => client.post(`/api/devops-server/v1/artifact/${id}/pin`, data),
  ArtifactRetentionGet: (params) => client.get('/api/devops-server/v1/artifact/retention', { params }),
  ArtifactRetentionUpdate: (data) => client.put('/api/devops-server/v1/artifact/retention', data),
  ArtifactGC: (data) => client.post('/api/devops-server/v1/artifact/gc', data),
  ArtifactEvidenceReport: (kind, data) =>
    client.post(`/api/devops-server/v1/artifact/evidence/${kind}`, data),
  ArtifactEvidenceUploadURL: (data) =>
    client.post('/api/devops-server/v1/artifact/evidence/upload-url', data),
  ArtifactEvidenceReportURL: (evidenceId) =>
    client.get(`/api/devops-server/v1/artifact/evidence/${evidenceId}/report-url`),
  ArtifactEvidenceReportPath: (evidenceId, redirect = false, name = '') => {
    const qs = new URLSearchParams()
    if (redirect) qs.set('redirect', '1')
    if (name) qs.set('name', name)
    const q = qs.toString()
    return `/api/devops-server/v1/artifact/evidence/${evidenceId}/report${q ? `?${q}` : ''}`
  },
  ArtifactEvidenceList: (id, params) =>
    client.get(`/api/devops-server/v1/artifact/${id}/evidence`, { params }),
  ArtifactRuntimeExposures: (id, params) =>
    client.get(`/api/devops-server/v1/artifact/${id}/runtime-exposures`, { params }),
  ArtifactRuntimeExposuresBatch: (data) =>
    client.post('/api/devops-server/v1/artifact/runtime-exposures/batch', data || {}),
  ArtifactRuntimeExposureSecurityImpact: (data) =>
    client.post('/api/devops-server/v1/artifact/runtime-exposures/security-impact', data || {}),
  ArtifactQualityEval: (id, params) =>
    client.get(`/api/devops-server/v1/artifact/${id}/quality-eval`, { params }),
  ArtifactQualityEvalRun: (id, data) =>
    client.post(`/api/devops-server/v1/artifact/${id}/quality-eval`, data || {}),
  ArtifactQualityEvalBatch: (data) =>
    client.post('/api/devops-server/v1/artifact/quality-eval/batch', data),
  ArtifactQualityWaivers: (params) =>
    client.get('/api/devops-server/v1/artifact/quality-waivers', { params }),
  ArtifactQualityWaiverCreate: (data) =>
    client.post('/api/devops-server/v1/artifact/quality-waivers', data),
  ArtifactQualityWaiverApprove: (id) =>
    client.post(`/api/devops-server/v1/artifact/quality-waivers/${id}/approve`),
  ArtifactSBOMComponents: (params) =>
    client.get('/api/devops-server/v1/artifact/sbom-components', { params }),
  ArtifactSBOMSecurity: (id) =>
    client.get(`/api/devops-server/v1/artifact/${id}/sbom-security`),
  ArtifactSBOMDispositions: (id, params) =>
    client.get(`/api/devops-server/v1/artifact/${id}/sbom-dispositions`, { params }),
  ArtifactSBOMDispositionCreate: (id, data) =>
    client.post(`/api/devops-server/v1/artifact/${id}/sbom-dispositions`, data || {}),
  ArtifactSBOMDispositionApprove: (id, dispositionId) =>
    client.post(`/api/devops-server/v1/artifact/${id}/sbom-dispositions/${dispositionId}/approve`, {}),
  ArtifactSBOMDispositionRevoke: (id, dispositionId) =>
    client.post(`/api/devops-server/v1/artifact/${id}/sbom-dispositions/${dispositionId}/revoke`, {}),
  ArtifactPluginManifests: (params) =>
    client.get('/api/devops-server/v1/artifact/plugin-manifests', { params }),
  ArtifactQualityWaiverRevoke: (id) =>
    client.post(`/api/devops-server/v1/artifact/quality-waivers/${id}/revoke`),
  ArtifactFindingBaselines: (params) =>
    client.get('/api/devops-server/v1/artifact/finding-baselines', { params }),
  ArtifactFindingBaselineCreate: (data) =>
    client.post('/api/devops-server/v1/artifact/finding-baselines', data),
  ArtifactFindingBaselineRevoke: (id) =>
    client.post(`/api/devops-server/v1/artifact/finding-baselines/${id}/revoke`),
  ArtifactQualityProfiles: () => client.get('/api/devops-server/v1/artifact/quality-profiles'),
  ArtifactQualityProfileGet: (criticality) =>
    client.get(`/api/devops-server/v1/artifact/quality-profiles/${criticality}`),
  ArtifactQualityProfileUpdate: (criticality, data) =>
    client.put(`/api/devops-server/v1/artifact/quality-profiles/${criticality}`, data),
  ArtifactQualityEnvSettingsGet: (params) =>
    client.get('/api/devops-server/v1/artifact/quality-env-settings', { params }),
  ArtifactQualityEnvSettingsUpdate: (data) =>
    client.put('/api/devops-server/v1/artifact/quality-env-settings', data),
  SpaceQualityPolicyDescribe: (params) =>
    client.get('/api/devops-server/v1/artifact/space-quality-policy', { params }),
  SpaceQualityPolicyUpsert: (data) =>
    client.put('/api/devops-server/v1/artifact/space-quality-policy', data || {}),

  // 空间构建策略
  SpaceBuildPolicyDescribe: (params) =>
    client.get('/api/devops-server/v1/space_build_policy', { params }),
  SpaceBuildPolicyUpsert: (data) =>
    client.put('/api/devops-server/v1/space_build_policy', data || {}),
}

export default FLOW_API
