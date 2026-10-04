package event

// indexedLabelIDLen 与列 varchar(64) 一致。详情页传入的都是 UUID。
const indexedLabelIDLen = 64

// indexedLabelColumns 详情页操作记录实际用来筛选的键。
// 取密审计里的 resource_id、以及没有详情列表的 blueprint/task/template/pipeline_task 仍留在 label。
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
}

// IndexedLabelColumn 返回该筛选键对应的列名。不是独立列的键走 label JSON。
func IndexedLabelColumn(key string) (string, bool) {
	col, ok := indexedLabelColumns[key]
	return col, ok
}
