package event

// indexedLabelIDLen 与列 varchar(64) 一致。详情页传入的都是 UUID。
const indexedLabelIDLen = 64

// indexedLabelColumns 详情页操作记录实际用来筛选的键。
// 判定标准是「**会不会被当作筛选条件**」：只作为取值保存（如取密审计的 resource_id）
// 或没有详情列表查询入口的键，仍留在 label JSON 里，避免无谓的列与索引开销。
var indexedLabelColumns = map[string]string{
	LabelApplicationID:   "application_id",
	LabelServiceID:       "service_id",
	LabelSecretID:        "secret_id",
	LabelTokenID:         "token_id",
	LabelJobID:           "job_id",
	LabelAgentID:         "agent_id",
	LabelNamespaceID:     "namespace_id",
	LabelEnvironmentID:   "environment_id",
	LabelFacilityID:      "facility_id",
	LabelCronScheduleID:  "cron_schedule_id",
	LabelTriggerPolicyID: "trigger_policy_id",
	LabelDeployUnitID:    "deploy_unit_id",
	// 非 ID 类但同样被当作过滤条件的键：留在 JSON 里就会导致全表扫描（见 model.go 的说明）
	LabelOperator:       "operator",
	LabelActorKind:      "actor_kind",
	LabelCredentialKind: "credential_kind",
	LabelVia:            "via",
	LabelBlueprintID:    "blueprint_id",
	LabelPipelineTaskID: "pipeline_task_id",
	LabelTaskID:         "task_id",
	LabelTemplateID:     "template_id",
	LabelResourceID:     "resource_id",
}

// IndexedLabelColumn 返回该筛选键对应的列名。不是独立列的键走 label JSON。
func IndexedLabelColumn(key string) (string, bool) {
	col, ok := indexedLabelColumns[key]
	return col, ok
}
