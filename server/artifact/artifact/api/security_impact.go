package api

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"
)

// ArtifactSecurityImpactRequest 是 security-impact 的 HTTP 输入。
// vulnerability_id 与 component_* 必须严格二选一。
type ArtifactSecurityImpactRequest struct {
	// VulnerabilityId：漏洞编号。
	VulnerabilityId string `json:"vulnerability_id,omitempty"`
	// ComponentName：组件名称。
	ComponentName string `json:"component_name,omitempty"`
	// ComponentVersion：组件版本。
	ComponentVersion string `json:"component_version,omitempty"`
	// ComponentPurl：组件 purl。
	ComponentPurl string `json:"component_purl,omitempty"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id,omitempty"`
	// EnvironmentIds：环境 Id 列表。
	EnvironmentIds []string `json:"environment_ids,omitempty"`
	// IncludeInstances：是否返回实例详情。
	IncludeInstances bool `json:"include_instances"`
	// IncludeInactive：是否包含非活跃实例。
	IncludeInactive bool `json:"include_inactive"`
	// PageNumber：分页页码。
	PageNumber int `json:"page_number,omitempty"`
	// PageSize：分页大小。
	PageSize int `json:"page_size,omitempty"`
}

func (r *ArtifactSecurityImpactRequest) normalize() {
	r.VulnerabilityId = strings.TrimSpace(r.VulnerabilityId)
	r.ComponentName = strings.TrimSpace(r.ComponentName)
	r.ComponentVersion = strings.TrimSpace(r.ComponentVersion)
	r.ComponentPurl = strings.TrimSpace(r.ComponentPurl)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	seen := map[string]struct{}{}
	envs := make([]string, 0, len(r.EnvironmentIds))
	for _, env := range r.EnvironmentIds {
		if env = strings.TrimSpace(env); env != "" {
			if _, ok := seen[env]; !ok {
				seen[env] = struct{}{}
				envs = append(envs, env)
			}
		}
	}
	r.EnvironmentIds = envs
}

func (r *ArtifactSecurityImpactRequest) validate() error {
	hasVulnerability := r.VulnerabilityId != ""
	hasComponent := r.ComponentName != "" || r.ComponentVersion != "" || r.ComponentPurl != ""
	if hasVulnerability && hasComponent {
		return exception.NewBadRequest("vulnerability_id 与 component_* 只能二选一")
	}
	if !hasVulnerability && !hasComponent {
		return exception.NewBadRequest("vulnerability_id 或 component_name/component_purl 必填")
	}
	if hasVulnerability && len(r.VulnerabilityId) > 128 {
		return exception.NewBadRequest("vulnerability_id max 128")
	}
	if hasComponent && r.ComponentName == "" && r.ComponentPurl == "" {
		return exception.NewBadRequest("component_name 或 component_purl 必填")
	}
	return nil
}

// ArtifactSecurityImpactMatch 是一条漏洞/组件到运行暴露面的安全影响命中。
type ArtifactSecurityImpactMatch struct {
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"artifact_id"`
	// Digest：内容摘要 digest。
	Digest string `json:"digest,omitempty"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id,omitempty"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id,omitempty"`
	// EvidenceId：关联的 evidence Id。
	EvidenceId string `json:"evidence_id,omitempty"`
	// EvidenceKind：证据类型。
	EvidenceKind artifact.EVIDENCE_KIND `json:"evidence_kind,omitempty"`
	// Tool：采集工具。
	Tool string `json:"tool,omitempty"`
	// ComponentName：组件名称。
	ComponentName string `json:"component_name,omitempty"`
	// ComponentVersion：组件版本。
	ComponentVersion string `json:"component_version,omitempty"`
	// Purl：Package URL。
	Purl string `json:"purl,omitempty"`
}

// ArtifactSecurityImpactResponse 是安全影响查询的组合响应。
type ArtifactSecurityImpactResponse struct {
	// GeneratedAt：响应生成时间。
	GeneratedAt time.Time `json:"generated_at"`
	// Source：来源。
	Source string `json:"source"`
	// Matches：命中列表。
	Matches []*ArtifactSecurityImpactMatch `json:"matches"`
	// Exposures：运行态暴露面查询结果。
	Exposures *artifactexposure.QueryResponse `json:"exposures"`
	// Warnings：告警列表。
	Warnings []string `json:"warnings,omitempty"`
}

// SecurityImpact 按漏洞标识或 SBOM 组件定位 artifact/digest，再复用 exposure 读模型。
func (h *ArtifactRestfulApiHandler) SecurityImpact(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	req := &ArtifactSecurityImpactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid request: %s", err))
		return
	}
	req.normalize()
	if err := req.validate(); err != nil {
		response.Failed(w, err)
		return
	}
	ns := tk.CurrentNamespace()

	var matches []*ArtifactSecurityImpactMatch
	warnings := make([]string, 0, 2)
	source := ""
	if req.VulnerabilityId != "" {
		source = "vulnerability"
		set, err := h.svc.QueryArtifactsByVulnerability(ctx, &artifact.QueryArtifactsByVulnerabilityRequest{
			Namespace: ns, VulnerabilityId: req.VulnerabilityId,
		})
		if err != nil {
			response.Failed(w, err)
			return
		}
		for _, m := range set.Items {
			matches = append(matches, &ArtifactSecurityImpactMatch{
				ArtifactId: m.ArtifactId, Digest: m.Digest, ServiceId: m.ServiceId,
				EnvironmentId: m.EnvironmentId, EvidenceId: m.EvidenceId, EvidenceKind: m.EvidenceKind, Tool: m.Tool,
			})
		}
		warnings = append(warnings,
			"仅匹配已成功建立 finding snapshot 的 SCA/image_scan 证据；未建立快照或未索引的证据可能漏报，未命中不代表不受影响")
	} else {
		source = "sbom_component"
		sbq := &artifact.QuerySBOMComponentsRequest{
			Namespace: ns, Name: req.ComponentName, Version: req.ComponentVersion,
			Purl: req.ComponentPurl, ServiceId: req.ServiceId, Limit: 500,
		}
		if len(req.EnvironmentIds) == 1 {
			sbq.EnvironmentId = req.EnvironmentIds[0]
		}
		set, err := h.svc.QuerySBOMComponents(ctx, sbq)
		if err != nil {
			response.Failed(w, err)
			return
		}
		for _, hit := range set.Items {
			matches = append(matches, &ArtifactSecurityImpactMatch{
				ArtifactId: hit.ArtifactId, Digest: hit.Digest, ServiceId: hit.ServiceId,
				EnvironmentId: hit.EnvironmentId, EvidenceId: hit.EvidenceId,
				ComponentName: hit.Name, ComponentVersion: hit.Version, Purl: hit.Purl,
			})
		}
		if set.Total > len(set.Items) {
			warnings = append(warnings, fmt.Sprintf("SBOM 组件命中 %d 条，超过 500 上限，仅使用前 %d 条", set.Total, len(set.Items)))
		}
		warnings = append(warnings, "仅匹配当前 SBOM 组件索引；未命中不代表不受影响")
	}

	matches = applySecurityImpactFilters(matches, req)
	digests := make([]string, 0, len(matches))
	seenDigest := map[string]struct{}{}
	missingDigest := 0
	for _, m := range matches {
		if m.Digest == "" {
			missingDigest++
			continue
		}
		if _, ok := seenDigest[m.Digest]; ok {
			continue
		}
		seenDigest[m.Digest] = struct{}{}
		digests = append(digests, m.Digest)
	}
	if missingDigest > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 条 match 缺少 digest，未进入运行时暴露查询", missingDigest))
	}
	if len(digests) > artifactexposure.MaxDigests {
		response.Failed(w, exception.NewBadRequest("matched digests %d 超过上限 %d，请缩小 service/environment 过滤", len(digests), artifactexposure.MaxDigests))
		return
	}

	now := time.Now()
	out := &artifactexposure.QueryResponse{GeneratedAt: now, Items: []*artifactexposure.DigestExposure{}}
	q := &artifactexposure.QueryRequest{
		Namespace: ns, Digests: digests, EnvironmentIds: req.EnvironmentIds,
		IncludeInstances: req.IncludeInstances, IncludeInactive: req.IncludeInactive,
		PageNumber: req.PageNumber, PageSize: req.PageSize,
	}
	if len(digests) > 0 {
		var err error
		out, err = h.exposure.Query(ctx, q)
		if err != nil {
			response.Failed(w, err)
			return
		}
		now = out.GeneratedAt
	}

	artifactIDs := make([]string, 0, len(matches))
	for _, m := range matches {
		artifactIDs = append(artifactIDs, m.ArtifactId)
	}
	h.recordRuntimeExposureAudit(ctx, q, out, artifactIDs)
	response.Success(w, &ArtifactSecurityImpactResponse{
		GeneratedAt: now, Source: source, Matches: matches, Exposures: out, Warnings: warnings,
	})
}

func applySecurityImpactFilters(in []*ArtifactSecurityImpactMatch, req *ArtifactSecurityImpactRequest) []*ArtifactSecurityImpactMatch {
	envs := map[string]struct{}{}
	for _, env := range req.EnvironmentIds {
		envs[env] = struct{}{}
	}
	seen := map[string]struct{}{}
	out := make([]*ArtifactSecurityImpactMatch, 0, len(in))
	for _, m := range in {
		if m == nil {
			continue
		}
		if req.ServiceId != "" && m.ServiceId != req.ServiceId {
			continue
		}
		if len(envs) > 0 {
			if _, ok := envs[m.EnvironmentId]; !ok {
				continue
			}
		}
		if _, ok := seen[m.ArtifactId]; ok {
			continue
		}
		seen[m.ArtifactId] = struct{}{}
		out = append(out, m)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ArtifactId < out[b].ArtifactId })
	return out
}
