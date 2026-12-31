package event

// 事件 Label 键（写入 EventSpec.Label）。
// 详情页操作记录会筛选的键在写入时同步到同名列，见 indexed_label.go。
const (
	LabelBlueprintID       = "blueprint_id"
	LabelPipelineTaskID    = "pipeline_task_id"
	LabelTaskID            = "task_id"
	LabelTemplateID        = "template_id"
	LabelJobID             = "job_id"
	LabelTriggerPolicyID   = "trigger_policy_id"
	LabelTriggerRecordID   = "trigger_record_id"
	LabelSecretID          = "secret_id"
	LabelAgentID           = "agent_id"
	LabelCronScheduleID    = "cron_schedule_id"
	LabelApplicationID     = "application_id"
	LabelArtifactID        = "artifact_id"
	LabelDigest            = "digest"
	LabelServiceID         = "service_id"
	LabelEnvironmentID     = "environment_id"
	LabelFacilityID        = "facility_id"
	LabelResourceID        = "resource_id"
	LabelClusterID         = "cluster_id"
	LabelNamespaceID       = "namespace_id"
	LabelDeploySpecID      = "deploy_spec_id"
	LabelDeployTemplateID  = "deploy_template_id"
	LabelDeployUnitID      = "deploy_unit_id"
	LabelDeployConfigID    = "deploy_config_id"
	LabelConfigBlockID     = "config_block_id"
	LabelServiceDeployID   = "service_deploy_id"
	LabelServiceInstanceID = "service_instance_id"
	LabelTokenID           = "token_id"
	LabelOperator          = "operator"
	LabelActorKind         = "actor_kind"      // user | service_account
	LabelCredentialKind    = "credential_kind" // session | pat | api_key
	LabelCredentialID      = "credential_id"   // token/credential id，不存明文
	LabelVia               = "via"             // mcp | web | …（调用通道）
)

// ResourceKind 资源类型（EventSpec.ResourceKind）。
const (
	ResourceKindJob                = "job"
	ResourceKindSecret             = "secret"
	ResourceKindAgent              = "agent"
	ResourceKindTemplate           = "template"
	ResourceKindTriggerPolicy      = "trigger_policy"
	ResourceKindTriggerRecord      = "trigger_record"
	ResourceKindBlueprint          = "blueprint"
	ResourceKindTask               = "task"
	ResourceKindPipelineTask       = "pipeline_task"
	ResourceKindCronSchedule       = "cron_schedule"
	ResourceKindApplication        = "application"
	ResourceKindArtifact           = "artifact"
	ResourceKindAppService         = "app_service"
	ResourceKindEnvironment        = "environment"
	ResourceKindFacility           = "facility"
	ResourceKindResource           = "resource"
	ResourceKindCluster            = "cluster"
	ResourceKindNamespace          = "namespace"
	ResourceKindStorageRetention   = "storage_retention"
	ResourceKindDeployTemplate     = "deploy_template"
	ResourceKindDeploySpec         = "deploy_spec"
	ResourceKindDeployUnit         = "deploy_unit"
	ResourceKindDeployConfig       = "deploy_config"
	ResourceKindConfigBlock        = "config_block"
	ResourceKindServiceDeploy      = "service_deploy"
	ResourceKindServiceInstance    = "service_instance"
	ResourceKindApplicationRelease = "application_release"
	ResourceKindAPIKey             = "api_key"
	ResourceKindServiceAccount     = "service_account"
	ResourceKindSpaceBuildPolicy   = "space_build_policy"
	ResourceKindSpaceReleasePolicy = "space_release_policy"
	ResourceKindSpaceQualityPolicy = "space_quality_policy"
	ResourceKindAssistant          = "assistant"
)

// 常见事件类型（EventSpec.Type）。
const (
	TypeCreated = "created"
	TypeUpdated = "updated"
	TypeDeleted = "deleted"

	TypeJobCreated       = "job.created"
	TypeJobUpdated       = "job.updated"
	TypeJobDeleted       = "job.deleted"
	TypeJobStatusChanged = "job.status_changed" // 兜底
	TypeJobPublished     = "job.published"      // → published（发布 / 恢复发布）
	TypeJobWithdrawn     = "job.withdrawn"      // → draft（撤回）
	TypeJobDeprecated    = "job.deprecated"     // → deprecated（废弃）

	TypeSecretCreated            = "secret.created"
	TypeSecretUpdated            = "secret.updated"
	TypeSecretDeleted            = "secret.deleted"
	TypeSecretVersionCreated     = "secret.version_created"
	TypeSecretVersionRollback    = "secret.version_rollback"
	TypeSecretRotated            = "secret.rotated"
	TypeSecretAccessDenied       = "secret.access_denied"    // 域/白名单拒绝取密（无明文）
	TypeSecretResolved           = "secret.resolved"         // 运行时成功取明文（不记明文）
	TypeSecretDomainMigrated     = "secret.domain_migrated"  // 产品域显式迁移 delivery↔ops
	TypeSecretStorageMigrated    = "secret.storage_migrated" // 存储引擎迁仓 application↔vault
	TypeSecretExpiryRemind       = "secret.expiry.remind"
	TypeSecretExpiryOverdue      = "secret.expiry.overdue"
	TypeSecretExpiryEscalated    = "secret.expiry.escalated"
	TypeSecretPendingStale       = "secret.pending_stale"
	TypeSecretRefTargetRemind    = "secret.ref_target.remind"
	TypeSecretRefTargetOverdue   = "secret.ref_target.overdue"
	TypeSecretRotationUpcoming   = "secret.rotation.upcoming"
	TypeSecretRotationSucceeded  = "secret.rotation.succeeded"
	TypeSecretRotationFailed     = "secret.rotation.failed"
	TypeSecretRotationIncomplete = "secret.rotation.incomplete"
	TypeAPIKeySyncedSecret       = "api_key.synced_secret"
	TypeAPIKeySyncFailed         = "api_key.sync_failed"
	TypeAPIKeyCreated            = "api_key.created"
	TypeAPIKeyRotated            = "api_key.rotated"
	TypeAPIKeyRevoked            = "api_key.revoked"
	TypeAPIKeyScopesUpdated      = "api_key.scopes_updated"
	TypeAPIKeyEncryptionUpdated  = "api_key.encryption_updated"

	TypeAgentCreated = "agent.created"
	TypeAgentUpdated = "agent.updated"
	TypeAgentDeleted = "agent.deleted"
	TypeAgentOnline  = "agent.online"
	TypeAgentOffline = "agent.offline"

	TypeTemplateCreated = "template.created"
	TypeTemplateUpdated = "template.updated"
	TypeTemplateDeleted = "template.deleted"

	TypeTriggerPolicyCreated    = "trigger_policy.created"
	TypeTriggerPolicyUpdated    = "trigger_policy.updated"
	TypeTriggerPolicyDeleted    = "trigger_policy.deleted"
	TypeTriggerRecordDispatched = "trigger_record.dispatched"
	TypeTriggerRecordFailed     = "trigger_record.failed"
	TypeTriggerRecordUnmatched  = "trigger_record.unmatched"
	TypeTriggerRecordRetried    = "trigger_record.retried"

	TypePipelineAdmissionEnqueue         = "pipeline_admission.enqueue"
	TypePipelineAdmissionAcquire         = "pipeline_admission.acquire"
	TypePipelineAdmissionWaitTimeout     = "pipeline_admission.wait_timeout"
	TypePipelineAdmissionCoalesced       = "pipeline_admission.coalesced"
	TypePipelineAdmissionReplaced        = "pipeline_admission.replaced"
	TypePipelineAdmissionQueueFull       = "pipeline_admission.queue_full"
	TypePipelineAdmissionEmptyDAG        = "pipeline_admission.empty_dag"
	TypePipelineAdmissionReplaceDegraded = "pipeline_admission.replace_degraded"

	TypeCronScheduleCreated   = "cron_schedule.created"
	TypeCronScheduleUpdated   = "cron_schedule.updated"
	TypeCronScheduleDeleted   = "cron_schedule.deleted"
	TypeCronScheduleTriggered = "cron_schedule.triggered"

	TypeBlueprintCreated            = "blueprint.created"
	TypeBlueprintUpdated            = "blueprint.updated"
	TypeBlueprintClosed             = "blueprint.closed"
	TypeBlueprintPipelineRun        = "blueprint.pipeline_run"
	TypeBlueprintTerminalSyncFailed = "blueprint.terminal_sync_failed"

	TypeApplicationCreated = "application.created"
	TypeApplicationUpdated = "application.updated"
	TypeApplicationDeleted = "application.deleted"

	TypeAppServiceCreated = "app_service.created"
	TypeAppServiceUpdated = "app_service.updated"
	TypeAppServiceDeleted = "app_service.deleted"

	TypeEnvironmentCreated                  = "environment.created"
	TypeEnvironmentUpdated                  = "environment.updated"
	TypeEnvironmentDeleted                  = "environment.deleted"
	TypeEnvironmentAssetSync                = "environment.asset_sync"
	TypeEnvironmentArtifactRetentionUpdated = "environment.artifact_retention_updated"
	TypeEnvironmentArtifactGC               = "environment.artifact_gc"

	TypeFacilityCreated = "facility.created"
	TypeFacilityUpdated = "facility.updated"

	// 系统组件版本生命周期（安装 / 回滚 / 版本落后）
	TypeSystemComponentInstalled = "system_component.installed"
	TypeSystemComponentRollback  = "system_component.rollback"
	TypeSystemComponentDrift     = "system_component.drift"
	TypeFacilityDeleted          = "facility.deleted"

	TypeDeployTemplateCreated = "deploy_template.created"
	TypeDeployTemplateUpdated = "deploy_template.updated"
	TypeDeployTemplateDeleted = "deploy_template.deleted"

	TypeDeploySpecCreated  = "deploy_spec.created"
	TypeDeploySpecUpdated  = "deploy_spec.updated"
	TypeDeploySpecDeleted  = "deploy_spec.deleted"
	TypeDeploySpecImported = "deploy_spec.imported"

	TypeDeployUnitCreated      = "deploy_unit.created"
	TypeDeployUnitUpdated      = "deploy_unit.updated"
	TypeDeployUnitDeleted      = "deploy_unit.deleted"
	TypeDeployUnitPhaseChanged = "deploy_unit.phase_changed"
	TypeDeployUnitReleased     = "deploy_unit.released" // 运行面已释放

	// 当前应用配置组合（DeployConfig / LocalItem / Binding）
	TypeDeployConfigProvidersUpdated = "deploy_config.providers_updated"
	TypeLocalConfigItemUpserted      = "deploy_config.local_item_upserted"
	TypeLocalConfigItemDeleted       = "deploy_config.local_item_deleted"
	TypeConfigAttached               = "config_attachment.created"
	TypeConfigDetached               = "config_attachment.deleted"
	TypeConfigAttachmentUpdated      = "config_attachment.updated"
	TypeConfigPublished              = "config_release.published"
	TypeConfigRolledBack             = "config_release.rollback"
	TypeConfigCopied                 = "config.copy_from_unit"

	// 配置块模型（DESIGN 预留）
	TypeConfigBlockCreated  = "config_block.created"
	TypeConfigBlockUpdated  = "config_block.updated"
	TypeConfigBlockDeleted  = "config_block.deleted"
	TypeConfigBlockRollback = "config_block.rollback"

	TypeServiceDeployCreated           = "service_deploy.created"
	TypeServiceDeploySucceeded         = "service_deploy.succeeded"
	TypeServiceDeployFailed            = "service_deploy.failed"
	TypeServiceDeployCancelled         = "service_deploy.cancelled"
	TypeServiceDeployRollback          = "service_deploy.rollback"
	TypeServiceDeployRollbackSucceeded = "service_deploy.rollback.succeeded"
	TypeServiceDeployRollbackFailed    = "service_deploy.rollback.failed"
	TypeServiceDeployRollbackCancelled = "service_deploy.rollback.cancelled"

	TypeArtifactExposureQueried = "artifact.exposure_queried"
	TypeServiceInstanceSynced   = "service_instance.synced"
	TypeServiceInstanceUpdated  = "service_instance.updated"
	TypeServiceInstanceDeleted  = "service_instance.deleted"

	TypeResourceCreated = "resource.created"
	TypeResourceUpdated = "resource.updated"
	TypeResourceDeleted = "resource.deleted"

	TypeClusterCreated = "cluster.created"
	TypeClusterUpdated = "cluster.updated"
	TypeClusterDeleted = "cluster.deleted"

	TypeNamespaceCreated       = "namespace.created"
	TypeNamespaceUpdated       = "namespace.updated"
	TypeNamespaceDeleted       = "namespace.deleted"
	TypeNamespaceMemberAdded   = "namespace.member_added"
	TypeNamespaceMemberUpdated = "namespace.member_updated"
	TypeNamespaceMemberRemoved = "namespace.member_removed"

	TypeServiceAccountCreated = "service_account.created"
	TypeServiceAccountUpdated = "service_account.updated"
	TypeServiceAccountDeleted = "service_account.deleted"

	TypeSpaceBuildPolicyUpdated   = "space_build_policy.updated"
	TypeSpaceReleasePolicyUpdated = "space_release_policy.updated"
	TypeSpaceQualityPolicyUpdated = "space_quality_policy.updated"

	TypeAssistantChat             = "assistant.chat"
	TypeAssistantContextPack      = "assistant.context_pack"
	TypeAssistantCorrelateChanges = "assistant.correlate_changes"
	TypeAssistantReportExcerpt    = "assistant.report_excerpt"
	TypeAssistantChatOps          = "assistant.chatops"

	TypeStoragePurged = "storage.purged"
)
