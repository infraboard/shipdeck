package artifact

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// SBOMComponentsFromPluginMetrics 从 PluginEvidence.metrics["components"] 读取组件数组。
// 这是 SBOM 解析从核心迁出后的入口：插件提交归一化组件，核心只做类型校验与建索引。
func SBOMComponentsFromPluginMetrics(metrics map[string]any) ([]SBOMComponent, bool) {
	if metrics == nil {
		return nil, false
	}
	raw, ok := metrics["components"]
	if !ok || raw == nil {
		return nil, false
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, false
	}
	var out []SBOMComponent
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, false
	}
	return out, true
}

// SBOMComponent 是从 SBOM 产品报告 / CycloneDX / SPDX 归一化出的组件。
// 它回答“用了哪个包、哪个版本”，不携带漏洞或可达性判断。
type SBOMComponent struct {
	Name     string   `json:"name"`
	Version  string   `json:"version,omitempty"`
	Type     string   `json:"type,omitempty"`
	Purl     string   `json:"purl,omitempty"`
	Supplier string   `json:"supplier,omitempty"`
	Hashes   []string `json:"hashes,omitempty"`
}

// ArtifactSBOMComponent 是 P2 之前的遗留「制品 × 组件」投影行。
// 新代码只读 SBOMComponentMaster + ArtifactSBOMComponentLink；旧表仅用于一次性 backfill/回滚。
type ArtifactSBOMComponent struct {
	Id            string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	Namespace     string    `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	ServiceId     string    `json:"service_id" gorm:"column:service_id;type:varchar(64);index" description:"服务 Id"`
	EnvironmentId string    `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" description:"环境 Id"`
	ArtifactId    string    `json:"artifact_id" gorm:"column:artifact_id;type:varchar(64);index" description:"制品 Id"`
	Digest        string    `json:"digest,omitempty" gorm:"column:digest;type:varchar(256);index" description:"制品 digest"`
	EvidenceId    string    `json:"evidence_id" gorm:"column:evidence_id;type:varchar(64);index" description:"来源 SBOM 证据 Id"`
	ComponentName string    `json:"name" gorm:"column:component_name;type:varchar(512);index" description:"组件名称"`
	Version       string    `json:"version,omitempty" gorm:"column:version;type:varchar(255);index" description:"组件版本"`
	Type          string    `json:"type,omitempty" gorm:"column:type;type:varchar(64)" description:"组件类型"`
	Purl          string    `json:"purl,omitempty" gorm:"column:purl;type:varchar(1024);index:idx_mflow_artifact_sbom_components_purl,length:512" description:"Package URL（索引前缀 512）"`
	Supplier      string    `json:"supplier,omitempty" gorm:"column:supplier;type:varchar(512)" description:"供应商"`
	Hashes        []string  `json:"hashes,omitempty" gorm:"column:hashes;serializer:json;type:json" description:"组件摘要"`
	IndexedAt     time.Time `json:"indexed_at" gorm:"column:indexed_at" description:"索引时间"`
}

// TableName 返回 t 的数据库表名。
func (c *ArtifactSBOMComponent) TableName() string { return "mflow_artifact_sbom_components" }

// SBOMComponentMaster is the canonical component record. Its IdentityHash is the
// stable globally-shared identity; use canonical purl when present, otherwise
// type + name + version. A component may be linked to many artifacts.
type SBOMComponentMaster struct {
	Id           string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"组件 Id"`
	IdentityHash string    `json:"identity_hash" gorm:"column:identity_hash;type:varchar(64);not null;uniqueIndex:uk_mflow_sbom_components_identity" description:"组件身份 sha256（64 hex）"`
	Purl         string    `json:"purl,omitempty" gorm:"column:purl;type:varchar(1024);index:idx_mflow_sbom_components_purl,length:512" description:"Package URL（索引前缀 512）"`
	Name         string    `json:"name" gorm:"column:name;type:varchar(512);index:idx_mflow_sbom_components_name_version,priority:1" description:"组件名称"`
	Version      string    `json:"version,omitempty" gorm:"column:version;type:varchar(255);index:idx_mflow_sbom_components_name_version,priority:2" description:"组件版本"`
	Type         string    `json:"type,omitempty" gorm:"column:type;type:varchar(64)" description:"组件类型"`
	Supplier     string    `json:"supplier,omitempty" gorm:"column:supplier;type:varchar(512)"`
	Hashes       []string  `json:"hashes,omitempty" gorm:"column:hashes;serializer:json;type:json" description:"组件摘要"`
	FirstSeenAt  time.Time `json:"first_seen_at" gorm:"column:first_seen_at" description:"首次被引用时间"`
	LastSeenAt   time.Time `json:"last_seen_at" gorm:"column:last_seen_at" description:"最近被引用时间"`
	CreateAt     time.Time `json:"create_at" gorm:"column:create_at"`
	UpdateAt     time.Time `json:"update_at" gorm:"column:update_at"`
}

// TableName 返回 r 的数据库表名。
func (c *SBOMComponentMaster) TableName() string { return "mflow_sbom_components" }

// ArtifactSBOMComponentLink is the artifact × canonical component relation.
// A unique (artifact_id, component_id) link prevents duplicate component entries
// within the same artifact while allowing reuse across artifacts.
type ArtifactSBOMComponentLink struct {
	Id             string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace      string    `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	ArtifactId     string    `json:"artifact_id" gorm:"column:artifact_id;type:varchar(64);not null;uniqueIndex:uk_artifact_sbom_component_link,priority:1" description:"制品 Id"`
	ArtifactDigest string    `json:"artifact_digest,omitempty" gorm:"column:artifact_digest;type:varchar(256);index" description:"制品 digest"`
	ComponentId    string    `json:"component_id" gorm:"column:component_id;type:varchar(64);not null;uniqueIndex:uk_artifact_sbom_component_link,priority:2;index:idx_artifact_sbom_component_link_component" description:"SBOM 组件 Id"`
	EvidenceId     string    `json:"evidence_id" gorm:"column:evidence_id;type:varchar(64);index" description:"来源 SBOM evidence Id"`
	IndexedAt      time.Time `json:"indexed_at" gorm:"column:indexed_at"`
}

// TableName 返回 k 的数据库表名。
func (l *ArtifactSBOMComponentLink) TableName() string {
	return "mflow_artifact_sbom_component_links"
}

// SBOMComponentIdentityHash returns a deterministic component identity. A purl
// contains ecosystem/type/namespace/name/version, so equal purls are the same
// component across artifacts. Fallback never uses just name+version.
func SBOMComponentIdentityHash(c SBOMComponent) string {
	key := ""
	if purl := strings.TrimSpace(c.Purl); purl != "" {
		key = "purl\x00" + purl
	} else {
		key = "fallback\x00" + strings.ToLower(strings.TrimSpace(c.Type)) + "\x00" +
			strings.ToLower(strings.TrimSpace(c.Name)) + "\x00" + strings.TrimSpace(c.Version)
	}
	return sha256Hex(key)
}

// SBOMComponentsSchema 是 SBOM 组件 plugin evidence 的 schema 名。
const SBOMComponentsSchema = "devsecops/sbom_components@v1"

// QuerySBOMComponentsRequest 是 SBOM 组件查询条件。
type QuerySBOMComponentsRequest struct {
	Namespace     string `json:"-" form:"-"`
	Name          string `json:"name" form:"name"`
	Version       string `json:"version" form:"version"`
	Purl          string `json:"purl" form:"purl"`
	ServiceId     string `json:"service_id" form:"service_id"`
	EnvironmentId string `json:"environment_id" form:"environment_id"`
	ArtifactId    string `json:"artifact_id" form:"artifact_id"`
	Limit         int    `json:"limit" form:"limit"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QuerySBOMComponentsRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.Version = strings.TrimSpace(r.Version)
	r.Purl = strings.TrimSpace(r.Purl)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	if r.Limit <= 0 {
		r.Limit = 100
	}
	if r.Limit > 500 {
		r.Limit = 500
	}
}

// Validate 校验 t 的必填字段和业务约束。
func (r *QuerySBOMComponentsRequest) Validate() error {
	if r == nil || r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Limit > 500 {
		return exception.NewBadRequest("limit max 500")
	}
	return nil
}

// SBOMComponentHit 是 SBOM 组件查询命中项。
type SBOMComponentHit struct {
	ComponentId   string `json:"component_id,omitempty"`
	ArtifactId    string `json:"artifact_id"`
	ArtifactName  string `json:"artifact_name,omitempty"`
	Digest        string `json:"digest,omitempty"`
	Repository    string `json:"repository,omitempty"`
	Tag           string `json:"tag,omitempty"`
	ServiceId     string `json:"service_id,omitempty"`
	EnvironmentId string `json:"environment_id,omitempty"`
	Namespace     string `json:"namespace,omitempty"`
	EvidenceId    string `json:"evidence_id,omitempty"`
	SBOMComponent
}

// SBOMComponentHitSet 是 SBOM 组件查询结果集合。
type SBOMComponentHitSet struct {
	Total int                 `json:"total"`
	Items []*SBOMComponentHit `json:"items"`
}

// IndexArtifactSBOMRequest 是重建 artifact SBOM 组件索引的请求。
type IndexArtifactSBOMRequest struct {
	ArtifactId string `json:"id" description:"制品 Id"`
	Namespace  string `json:"-" description:"所属空间 code，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *IndexArtifactSBOMRequest) Normalize() {
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *IndexArtifactSBOMRequest) Validate() error {
	if r == nil || r.ArtifactId == "" {
		return exception.NewBadRequest("artifact_id is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

// SBOMIndexResult 是一次 SBOM 组件索引的结果。
type SBOMIndexResult struct {
	ArtifactId     string `json:"artifact_id"`
	EvidenceId     string `json:"evidence_id"`
	ComponentCount int    `json:"component_count"`
}
