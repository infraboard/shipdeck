package spacebuildpolicy

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const APP_NAME = "space_build_policy"

// SpaceBuildPolicy 空间构建策略（每空间至多一行）。
type SpaceBuildPolicy struct {
	Id        string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace string     `json:"namespace" gorm:"column:namespace;type:varchar(64);not null;uniqueIndex"`
	CreateAt  time.Time  `json:"create_at" gorm:"column:create_at"`
	UpdateAt  *time.Time `json:"update_at" gorm:"column:update_at"`
	CreateBy  string     `json:"create_by" gorm:"column:create_by;type:varchar(100)"`
	UpdateBy  string     `json:"update_by" gorm:"column:update_by;type:varchar(100)"`

	DefaultBuildTemplateID string   `json:"default_build_template_id" gorm:"column:default_build_template_id;type:varchar(64)"`
	DefaultAgentLabels     []string `json:"default_agent_labels" gorm:"column:default_agent_labels;serializer:json;type:json"`
	DefaultRunnerHint      string   `json:"default_runner_hint" gorm:"column:default_runner_hint;type:varchar(256)"`
	DefaultArtifactRegistryHint string `json:"default_artifact_registry_hint" gorm:"column:default_artifact_registry_hint;type:varchar(512)"`
	DefaultBuildTimeoutSec int      `json:"default_build_timeout_sec" gorm:"column:default_build_timeout_sec;type:int;default:0"`
}

func (p *SpaceBuildPolicy) TableName() string { return "mflow_space_build_policies" }
func (p *SpaceBuildPolicy) String() string    { return pretty.ToJSON(p) }

func NewEmptyPolicy(nsCode string) *SpaceBuildPolicy {
	return &SpaceBuildPolicy{
		Namespace:          strings.TrimSpace(nsCode),
		DefaultAgentLabels: []string{},
	}
}

func (p *SpaceBuildPolicy) Normalize() {
	if p == nil {
		return
	}
	if p.DefaultAgentLabels == nil {
		p.DefaultAgentLabels = []string{}
	}
	p.DefaultBuildTemplateID = strings.TrimSpace(p.DefaultBuildTemplateID)
	p.DefaultRunnerHint = strings.TrimSpace(p.DefaultRunnerHint)
	p.DefaultArtifactRegistryHint = strings.TrimSpace(p.DefaultArtifactRegistryHint)
	if p.DefaultBuildTimeoutSec < 0 {
		p.DefaultBuildTimeoutSec = 0
	}
}

type UpsertSpaceBuildPolicyRequest struct {
	Namespace                   string   `json:"namespace"`
	UpdateBy                    string   `json:"update_by"`
	DefaultBuildTemplateID      string   `json:"default_build_template_id"`
	DefaultAgentLabels          []string `json:"default_agent_labels"`
	DefaultRunnerHint           string   `json:"default_runner_hint"`
	DefaultArtifactRegistryHint string   `json:"default_artifact_registry_hint"`
	DefaultBuildTimeoutSec      int      `json:"default_build_timeout_sec"`
}

func (r *UpsertSpaceBuildPolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	r.DefaultBuildTemplateID = strings.TrimSpace(r.DefaultBuildTemplateID)
	r.DefaultRunnerHint = strings.TrimSpace(r.DefaultRunnerHint)
	r.DefaultArtifactRegistryHint = strings.TrimSpace(r.DefaultArtifactRegistryHint)
	labels := make([]string, 0, len(r.DefaultAgentLabels))
	for _, l := range r.DefaultAgentLabels {
		l = strings.TrimSpace(l)
		if l != "" {
			labels = append(labels, l)
		}
	}
	r.DefaultAgentLabels = labels
	if r.DefaultBuildTimeoutSec < 0 {
		return exception.NewBadRequest("default_build_timeout_sec must be >= 0")
	}
	return nil
}

func NewPolicyID() string { return uuid.NewString() }
