package artifact

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// SBOMComponent 是从 SBOM 产品报告 / CycloneDX / SPDX 归一化出的组件。
// 它回答“用了哪个包、哪个版本”，不携带漏洞或可达性判断。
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

type SBOMComponent struct {
	Name     string   `json:"name"`
	Version  string   `json:"version,omitempty"`
	Type     string   `json:"type,omitempty"`
	Purl     string   `json:"purl,omitempty"`
	Supplier string   `json:"supplier,omitempty"`
	Hashes   []string `json:"hashes,omitempty"`
}

// ArtifactSBOMComponent 是「制品 × 组件」的检索行；每次重建该制品的索引时整组替换。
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
	Purl          string    `json:"purl,omitempty" gorm:"column:purl;type:varchar(1024);index" description:"Package URL"`
	Supplier      string    `json:"supplier,omitempty" gorm:"column:supplier;type:varchar(512)" description:"供应商"`
	Hashes        []string  `json:"hashes,omitempty" gorm:"column:hashes;serializer:json;type:json" description:"组件摘要"`
	IndexedAt     time.Time `json:"indexed_at" gorm:"column:indexed_at" description:"索引时间"`
}

func (c *ArtifactSBOMComponent) TableName() string { return "mflow_artifact_sbom_components" }

const SBOMComponentsSchema = "devsecops/sbom_components@v1"

var sbomDataScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sbom-data["'][^>]*>([\s\S]*?)</script>`)

type rawSBOMComponent struct {
	Name     string          `json:"name"`
	Version  string          `json:"version"`
	Type     string          `json:"type"`
	Purl     string          `json:"purl"`
	Supplier json.RawMessage `json:"supplier"`
	Hashes   []struct {
		Content string `json:"content"`
	} `json:"hashes"`
}

type rawSBOMPayload struct {
	BOMFormat  string             `json:"bomFormat"`
	Components []rawSBOMComponent `json:"components"`
	Packages   []struct {
		Name        string `json:"name"`
		VersionInfo string `json:"versionInfo"`
	} `json:"packages"`
	SPDXVersion string `json:"spdxVersion"`
}

// ParseSBOMComponents 解析平台 sbom-data 锚点、CycloneDX 或 SPDX JSON。
// ok=false 表示正文里没有可识别的 SBOM 结构；解析器只读 JSON，不执行脚本。
func ParseSBOMComponents(text string) ([]SBOMComponent, bool) {
	body := strings.TrimSpace(text)
	if m := sbomDataScriptRe.FindStringSubmatch(text); len(m) > 1 {
		body = strings.TrimSpace(m[1])
	}
	var raw rawSBOMPayload
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return nil, false
	}
	if len(raw.Components) == 0 && len(raw.Packages) == 0 && raw.SPDXVersion == "" && raw.BOMFormat == "" {
		return nil, false
	}
	out := make([]SBOMComponent, 0, len(raw.Components)+len(raw.Packages))
	seen := map[string]bool{}
	for _, c := range raw.Components {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			continue
		}
		comp := SBOMComponent{
			Name:     name,
			Version:  strings.TrimSpace(c.Version),
			Type:     strings.TrimSpace(c.Type),
			Purl:     strings.TrimSpace(c.Purl),
			Supplier: sbomSupplier(c.Supplier),
		}
		for _, h := range c.Hashes {
			if h.Content != "" {
				comp.Hashes = append(comp.Hashes, h.Content)
			}
		}
		if sbomComponentSeen(seen, comp) {
			continue
		}
		out = append(out, comp)
	}
	for _, p := range raw.Packages {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		comp := SBOMComponent{Name: name, Version: strings.TrimSpace(p.VersionInfo), Type: "library"}
		if sbomComponentSeen(seen, comp) {
			continue
		}
		out = append(out, comp)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		if out[i].Version != out[j].Version {
			return out[i].Version < out[j].Version
		}
		return out[i].Purl < out[j].Purl
	})
	return out, true
}

func sbomComponentSeen(seen map[string]bool, c SBOMComponent) bool {
	k := strings.TrimSpace(c.Purl)
	if k == "" {
		k = c.Name + "\x00" + c.Version
	}
	if seen[k] {
		return true
	}
	seen[k] = true
	return false
}

func sbomSupplier(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var obj struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Name)
	}
	return ""
}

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

func (r *QuerySBOMComponentsRequest) Validate() error {
	if r == nil || r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Limit > 500 {
		return exception.NewBadRequest("limit max 500")
	}
	return nil
}

type SBOMComponentHit struct {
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

type SBOMComponentHitSet struct {
	Total int                 `json:"total"`
	Items []*SBOMComponentHit `json:"items"`
}

type IndexArtifactSBOMRequest struct {
	ArtifactId string `json:"id" description:"制品 Id"`
	Namespace  string `json:"-" description:"所属空间 code，由当前会话决定"`
}

func (r *IndexArtifactSBOMRequest) Normalize() {
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

func (r *IndexArtifactSBOMRequest) Validate() error {
	if r == nil || r.ArtifactId == "" {
		return exception.NewBadRequest("artifact_id is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

type SBOMIndexResult struct {
	ArtifactId     string `json:"artifact_id"`
	EvidenceId     string `json:"evidence_id"`
	ComponentCount int    `json:"component_count"`
}
