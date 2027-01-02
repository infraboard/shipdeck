package artifact

import "github.com/infraboard/mcube/v2/tools/pretty"

// PluginEvidence 是外部 Job 插件的通用证据。
//
// 新插件只实现本契约，不再为每个工具增加 Go 证据类型 / 表 / switch 分支。
// metrics 由插件声明、核心按 schema / quality rule 读取；插件不返回“最终放行”。
type PluginEvidence struct {
	EvidenceMeta
	// PluginName：插件名。
	PluginName string `json:"plugin_name" gorm:"column:plugin_name;type:varchar(128);index" description:"插件名"`
	// PluginVersion：插件版本。
	PluginVersion string `json:"plugin_version,omitempty" gorm:"column:plugin_version;type:varchar(64)" description:"插件版本"`
	// Schema：输出 schema，如 devsecops/iac_plan@v1。
	Schema string `json:"schema" gorm:"column:schema;type:varchar(128);index" description:"输出 schema，如 devsecops/iac_plan@v1"`
	// Metrics：声明式指标，由质量规则阈值引用。
	Metrics map[string]any `json:"metrics,omitempty" gorm:"column:metrics;serializer:json;type:json" description:"声明式指标，由质量规则阈值引用"`
	// FindingsRef：结构化 findings 的对象存储引用。
	FindingsRef string `json:"findings_ref,omitempty" gorm:"column:findings_ref;type:varchar(1024)" description:"结构化 findings 的对象存储引用"`
}

// TableName 返回 e 的数据库表名。
func (e *PluginEvidence) TableName() string { return "mflow_artifact_plugin_evidence" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *PluginEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *PluginEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_PLUGIN
}
