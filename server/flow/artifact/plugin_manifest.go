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
	Id            string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	PluginName    string     `json:"plugin_name" gorm:"column:plugin_name;type:varchar(128);not null;uniqueIndex:idx_plugin_manifest_key,priority:1" description:"插件名"`
	Schema        string     `json:"schema" gorm:"column:schema;type:varchar(128);not null;uniqueIndex:idx_plugin_manifest_key,priority:2" description:"输出 schema，如 devsecops/iac_plan@v1"`
	Description   string     `json:"description,omitempty" gorm:"column:description;type:varchar(1000)" description:"说明"`
	PluginVersion string     `json:"plugin_version,omitempty" gorm:"column:plugin_version;type:varchar(64)" description:"当前声明版本（展示用）"`
	Metrics       []string   `json:"metrics,omitempty" gorm:"column:metrics;serializer:json;type:json" description:"允许上报的 metric 字段"`
	Inputs        []string   `json:"inputs,omitempty" gorm:"column:inputs;serializer:json;type:json" description:"插件需要的输入"`
	Scopes        []string   `json:"scopes,omitempty" gorm:"column:scopes;serializer:json;type:json" description:"插件需要的权限范围"`
	Enabled       bool       `json:"enabled" gorm:"column:enabled" description:"是否允许上报"`
	CreatedBy     string     `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(60)"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at"`
}

func (m *PluginManifest) TableName() string { return "mflow_artifact_plugin_manifests" }

type RegisterPluginManifestRequest struct {
	PluginName    string   `json:"plugin_name"`
	Schema        string   `json:"schema"`
	Description   string   `json:"description,omitempty"`
	PluginVersion string   `json:"plugin_version,omitempty"`
	Metrics       []string `json:"metrics,omitempty"`
	Inputs        []string `json:"inputs,omitempty"`
	Scopes        []string `json:"scopes,omitempty"`
	Enabled       *bool    `json:"enabled,omitempty"`
	CreatedBy     string   `json:"-"`
}

func (r *RegisterPluginManifestRequest) Normalize() {
	r.PluginName = strings.TrimSpace(r.PluginName)
	r.Schema = strings.TrimSpace(r.Schema)
	r.Description = strings.TrimSpace(r.Description)
	r.PluginVersion = strings.TrimSpace(r.PluginVersion)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
	r.Metrics = normalizedStringSet(r.Metrics)
	r.Inputs = normalizedStringSet(r.Inputs)
	r.Scopes = normalizedStringSet(r.Scopes)
}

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

type QueryPluginManifestsRequest struct {
	PluginName string `json:"plugin_name"`
	Schema     string `json:"schema"`
	Enabled    *bool  `json:"enabled,omitempty"`
	Limit      int    `json:"limit"`
}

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

type PluginManifestSet struct {
	Total int               `json:"total"`
	Items []*PluginManifest `json:"items"`
}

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
