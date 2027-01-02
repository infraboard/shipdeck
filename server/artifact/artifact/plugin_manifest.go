package artifact

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// PluginManifest 声明一个外部 Job 插件的输出契约。
//
// Manifest 属于平台级元数据，不按 namespace 复制；同一 plugin_name + schema
// 只保留一个启用声明。插件 evidence 上报时按这个声明校验 plugin_name/schema 与 metrics 键。
type PluginManifest struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// PluginName：插件名。
	PluginName string `json:"plugin_name" gorm:"column:plugin_name;type:varchar(128);not null;uniqueIndex:idx_plugin_manifest_key,priority:1" description:"插件名"`
	// Schema：输出 schema，如 devsecops/iac_plan@v1。
	Schema string `json:"schema" gorm:"column:schema;type:varchar(128);not null;uniqueIndex:idx_plugin_manifest_key,priority:2" description:"输出 schema，如 devsecops/iac_plan@v1"`
	// Description：说明。
	Description string `json:"description,omitempty" gorm:"column:description;type:varchar(1000)" description:"说明"`
	// PluginVersion：当前声明版本（展示用）。
	PluginVersion string `json:"plugin_version,omitempty" gorm:"column:plugin_version;type:varchar(64)" description:"当前声明版本（展示用）"`
	// Metrics：允许上报的 metric 字段。
	Metrics []string `json:"metrics,omitempty" gorm:"column:metrics;serializer:json;type:json" description:"允许上报的 metric 字段"`
	// MetricTypes：metric 字段类型：number|bool|string。
	MetricTypes map[string]string `json:"metric_types,omitempty" gorm:"column:metric_types;serializer:json;type:json" description:"metric 字段类型：number|bool|string"`
	// Inputs：插件需要的输入。
	Inputs []string `json:"inputs,omitempty" gorm:"column:inputs;serializer:json;type:json" description:"插件需要的输入"`
	// Scopes：插件需要的权限范围。
	Scopes []string `json:"scopes,omitempty" gorm:"column:scopes;serializer:json;type:json" description:"插件需要的权限范围"`
	// Enabled：是否允许上报。
	Enabled bool `json:"enabled" gorm:"column:enabled" description:"是否允许上报"`
	// CreatedBy：创建人。
	CreatedBy string `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(60)"`
	// CreatedAt：创建时间。
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	// UpdatedAt：更新时间。
	UpdatedAt *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at"`
}

// TableName 返回 t 的数据库表名。
func (m *PluginManifest) TableName() string { return "mflow_artifact_plugin_manifests" }

// RegisterPluginManifestRequest 是注册或更新 plugin manifest 的请求。
type RegisterPluginManifestRequest struct {
	// PluginName：插件名称。
	PluginName string `json:"plugin_name"`
	// Schema：插件 schema。
	Schema string `json:"schema"`
	// Description：描述。
	Description string `json:"description,omitempty"`
	// PluginVersion：插件版本。
	PluginVersion string `json:"plugin_version,omitempty"`
	// Metrics：metric 定义。
	Metrics []string `json:"metrics,omitempty"`
	// MetricTypes：metric 声明类型映射。
	MetricTypes map[string]string `json:"metric_types,omitempty"`
	// Inputs：插件输入说明。
	Inputs []string `json:"inputs,omitempty"`
	// Scopes：插件作用范围。
	Scopes []string `json:"scopes,omitempty"`
	// Enabled：是否启用。
	Enabled *bool `json:"enabled,omitempty"`
	// CreatedBy：创建人。
	CreatedBy string `json:"-"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *RegisterPluginManifestRequest) Normalize() {
	r.PluginName = strings.TrimSpace(r.PluginName)
	r.Schema = strings.TrimSpace(r.Schema)
	r.Description = strings.TrimSpace(r.Description)
	r.PluginVersion = strings.TrimSpace(r.PluginVersion)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
	r.Metrics = normalizedStringSet(r.Metrics)
	if r.MetricTypes == nil {
		r.MetricTypes = map[string]string{}
	}
	cleanTypes := make(map[string]string, len(r.MetricTypes))
	for k, v := range r.MetricTypes {
		k = strings.TrimSpace(k)
		v = strings.ToLower(strings.TrimSpace(v))
		if k != "" && v != "" {
			cleanTypes[k] = v
		}
	}
	r.MetricTypes = cleanTypes
	r.Inputs = normalizedStringSet(r.Inputs)
	r.Scopes = normalizedStringSet(r.Scopes)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *RegisterPluginManifestRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.PluginName == "" {
		return exception.NewBadRequest("plugin_name is required")
	}
	if r.Schema == "" {
		return exception.NewBadRequest("schema is required")
	}
	if len(r.PluginName) > 128 || len(r.Schema) > 128 {
		return exception.NewBadRequest("plugin_name and schema must be <= 128 bytes")
	}
	for key, typ := range r.MetricTypes {
		switch typ {
		case "number", "bool", "string":
		default:
			return exception.NewBadRequest("metric_types[%s] must be number|bool|string", key)
		}
		if len(r.Metrics) > 0 {
			found := false
			for _, m := range r.Metrics {
				if m == key {
					found = true
					break
				}
			}
			if !found {
				return exception.NewBadRequest("metric_types key %s is not declared in metrics", key)
			}
		}
	}
	return nil
}

func normalizedStringSet(items []string) []string {
	out := make([]string, 0, len(items))
	seen := map[string]bool{}
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// QueryPluginManifestsRequest 是 plugin manifest 查询条件。
type QueryPluginManifestsRequest struct {
	// PluginName：插件名称。
	PluginName string `json:"plugin_name"`
	// Schema：插件 schema。
	Schema string `json:"schema"`
	// Enabled：是否启用。
	Enabled *bool `json:"enabled,omitempty"`
	// Limit：分页/查询条数上限。
	Limit int `json:"limit"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QueryPluginManifestsRequest) Normalize() {
	r.PluginName = strings.TrimSpace(r.PluginName)
	r.Schema = strings.TrimSpace(r.Schema)
	if r.Limit <= 0 {
		r.Limit = 100
	}
	if r.Limit > 500 {
		r.Limit = 500
	}
}

// PluginManifestSet 是 plugin manifest 查询结果集合。
type PluginManifestSet struct {
	// Total：总数。
	Total int `json:"total"`
	// Items：列表项。
	Items []*PluginManifest `json:"items"`
}

// MetricType 返回 manifest 中指定 metric 的声明类型。
func (m *PluginManifest) MetricType(name string) string {
	if m == nil || m.MetricTypes == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m.MetricTypes[name]))
}

// AllowsMetric 判断 manifest 是否允许指定 metric 键。
func (m *PluginManifest) AllowsMetric(name string) bool {
	if len(m.Metrics) == 0 {
		return true
	}
	for _, v := range m.Metrics {
		if v == name {
			return true
		}
	}
	return false
}
