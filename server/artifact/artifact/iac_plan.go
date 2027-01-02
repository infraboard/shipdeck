package artifact

import "github.com/infraboard/mcube/v2/tools/pretty"

// IacPlanEvidence 是 Terraform / OpenTofu plan 扫描的结构化结果证据。
// 它是构建 / apply 前的证据，不是 plan 文件本身；plan 原文走 RawRef / Reports。
type IacPlanEvidence struct {
	EvidenceMeta
	Critical      int    `json:"critical" gorm:"column:critical"`
	High          int    `json:"high" gorm:"column:high"`
	Medium        int    `json:"medium" gorm:"column:medium"`
	Low           int    `json:"low" gorm:"column:low"`
	FindingsCount int    `json:"findings_count" gorm:"column:findings_count"`
	PlanDigest    string `json:"plan_digest,omitempty" gorm:"column:plan_digest;type:varchar(256);index" description:"Terraform / OpenTofu plan 内容摘要"`
	Target        string `json:"target,omitempty" gorm:"column:target;type:varchar(512)" description:"IaC 工作区 / 变更目标"`
}

// TableName 返回 e 的数据库表名。
func (e *IacPlanEvidence) TableName() string { return "mflow_artifact_iac_plans" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *IacPlanEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *IacPlanEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_IAC_PLAN
}
