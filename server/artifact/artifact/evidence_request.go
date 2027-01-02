package artifact

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// reportNameRe 报告稳定键：小写字母开头，供 ?name= 与唯一索引使用。
var reportNameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

const maxEvidenceReports = 8

// ReportEvidenceRequest 上报证据（body 含信封 + 分型字段；kind 来自路径）。
type ReportEvidenceRequest struct {
	// Kind：类型。
	Kind EVIDENCE_KIND `json:"-"`
	// Digest：制品 digest，与 artifact_id 二选一。
	Digest string `json:"digest" description:"制品 digest，与 artifact_id 二选一"`
	// ArtifactId：已登记制品 Id，与 digest 二选一。
	ArtifactId string `json:"artifact_id" description:"已登记制品 Id，与 digest 二选一"`
	// BuildId：构建 Id。
	BuildId string `json:"build_id" description:"构建 Id"`
	// PipelineTaskId：流水线任务 Id。
	PipelineTaskId string `json:"pipeline_task_id" description:"流水线任务 Id"`
	// ServiceId：应用服务 Id。
	ServiceId string `json:"service_id" description:"应用服务 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// GitSha：Git commit SHA。
	GitSha string `json:"git_sha" description:"Git commit SHA"`
	// GitRef：Git 分支/Tag。
	GitRef string `json:"git_ref" description:"Git 分支/Tag"`
	// Tool：扫描/测试工具名。
	Tool string `json:"tool" description:"扫描/测试工具名"`
	// ToolVersion：工具版本。
	ToolVersion string `json:"tool_version" description:"工具版本"`
	// Status：证据状态，如 passed|failed|error。
	Status EVIDENCE_STATUS `json:"status" description:"证据状态，如 passed|failed|error"`
	// Summary：一句话摘要。
	Summary string `json:"summary" description:"一句话摘要"`
	// ReportURI：完整报告地址。
	ReportURI string `json:"report_uri" description:"完整报告地址"`
	// RawRef：主报告对象存储引用；有 reports 时由 sort 最小的一份回填。
	RawRef string `json:"raw_ref" description:"主报告对象存储引用；有 reports 时由 sort 最小的一份回填"`
	// Reports：多份报告；任何 kind 都可带。
	Reports []EvidenceReportInput `json:"reports" description:"多份报告；任何 kind 都可带"`
	// IdempotencyKey：幂等键，避免重复上报。
	IdempotencyKey string `json:"idempotency_key" description:"幂等键，避免重复上报"`
	// CreateBy：创建人。
	CreateBy string `json:"-"`

	// Total：用例总数（unit_test）。
	Total int `json:"total" description:"用例总数（unit_test）"`
	// Passed：通过数（unit_test）。
	Passed int `json:"passed" description:"通过数（unit_test）"`
	// Failed：失败数（unit_test）。
	Failed int `json:"failed" description:"失败数（unit_test）"`
	// Skipped：跳过数（unit_test）。
	Skipped int `json:"skipped" description:"跳过数（unit_test）"`
	// PassRate：通过率 0–1（unit_test）。
	PassRate float64 `json:"pass_rate" description:"通过率 0–1（unit_test）"`
	// DurationMs：耗时毫秒（unit_test）。
	DurationMs int64 `json:"duration_ms" description:"耗时毫秒（unit_test）"`

	// LineRate：行覆盖率 0–1（coverage）。
	LineRate float64 `json:"line_rate" description:"行覆盖率 0–1（coverage）"`
	// BranchRate：分支覆盖率 0–1（coverage）。
	BranchRate float64 `json:"branch_rate" description:"分支覆盖率 0–1（coverage）"`
	// DiffRate：增量覆盖率 0–1（coverage）。
	DiffRate float64 `json:"diff_rate" description:"增量覆盖率 0–1（coverage）"`

	// Score：质量分（code_quality）。
	Score float64 `json:"score" description:"质量分（code_quality）"`
	// Rating：评级 A–E（code_quality）。
	Rating string `json:"rating" description:"评级 A–E（code_quality）"`
	// GateStatus：门禁结果（code_quality）。
	GateStatus string `json:"gate_status" description:"门禁结果（code_quality）"`
	// SmellCount：异味数（code_quality）。
	SmellCount int `json:"smell_count" description:"异味数（code_quality）"`
	// DuplicationPct：重复率百分比（code_quality）。
	DuplicationPct float64 `json:"duplication_pct" description:"重复率百分比（code_quality）"`
	// Dimensions：分维度指标（code_quality）。
	Dimensions map[string]any `json:"dimensions" description:"分维度指标（code_quality）"`

	// Critical：严重漏洞数。
	Critical int `json:"critical" description:"严重漏洞数"`
	// High：高危数。
	High int `json:"high" description:"高危数"`
	// Medium：中危数。
	Medium int `json:"medium" description:"中危数"`
	// Low：低危数。
	Low int `json:"low" description:"低危数"`
	// FindingsCount：发现总数。
	FindingsCount int `json:"findings_count" description:"发现总数"`
	// ComponentCount：组件数（sca）。
	ComponentCount int `json:"component_count" description:"组件数（sca）"`
	// TargetImage：扫描目标镜像（image_scan）。
	TargetImage string `json:"target_image" description:"扫描目标镜像（image_scan）"`

	// Format：SBOM 格式，如 spdx|cyclonedx。
	Format string `json:"format" description:"SBOM 格式，如 spdx|cyclonedx"`
	// SBOMSha256：SBOM 原报告内容 SHA-256（sha256:<64hex>）；与 digest 共同做不可变绑定，空则未绑定。
	SBOMSha256 string `json:"sbom_sha256,omitempty" description:"SBOM 原报告内容 SHA-256（sha256:<64hex>）；与 digest 共同做不可变绑定，空则未绑定"`

	// Scheme：签名方案。
	Scheme string `json:"scheme" description:"签名方案"`
	// Identity：签名身份。
	Identity string `json:"identity" description:"签名身份"`
	// Verified：是否验签通过。
	Verified *bool `json:"verified" description:"是否验签通过"`

	// SubjectDigest：被证明的制品 digest（空则取 digest）。
	SubjectDigest string `json:"subject_digest" description:"被证明的制品 digest（空则取 digest）"`
	// PredicateType：SLSA provenance / in-toto predicate 类型。
	PredicateType string `json:"predicate_type" description:"SLSA provenance / in-toto predicate 类型"`
	// BuilderId：构建器身份。
	BuilderId string `json:"builder_id" description:"构建器身份"`
	// BuildType：构建类型。
	BuildType string `json:"build_type" description:"构建类型"`
	// Materials：构建输入引用。
	Materials []ProvenanceMaterial `json:"materials" description:"构建输入引用"`

	// PlanDigest：Terraform / OpenTofu plan 内容摘要。
	PlanDigest string `json:"plan_digest" description:"Terraform / OpenTofu plan 内容摘要"`
	// Target：IaC 工作区 / 变更目标（非镜像）。
	Target string `json:"target" description:"IaC 工作区 / 变更目标（非镜像）"`

	// PluginName：插件名。
	PluginName string `json:"plugin_name" description:"插件名"`
	// PluginVersion：插件版本。
	PluginVersion string `json:"plugin_version" description:"插件版本"`
	// Schema：输出 schema，如 devsecops/iac_plan@v1。
	Schema string `json:"schema" description:"输出 schema，如 devsecops/iac_plan@v1"`
	// PluginMetrics：插件声明并由核心校验的指标。
	PluginMetrics map[string]any `json:"plugin_metrics" description:"插件声明并由核心校验的指标"`
	// FindingsRef：结构化 findings 的 raw_ref / 外部引用。
	FindingsRef string `json:"findings_ref,omitempty" description:"结构化 findings 的 raw_ref / 外部引用"`

	// MiscKind：杂项证据子类型。
	MiscKind string `json:"misc_kind" description:"杂项证据子类型"`
	// Title：杂项标题。
	Title string `json:"title" description:"杂项标题"`
	// Payload：杂项扩展载荷。
	Payload map[string]any `json:"payload" description:"杂项扩展载荷"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *ReportEvidenceRequest) Normalize() {
	if r == nil {
		return
	}
	r.Kind = EVIDENCE_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	r.Digest = strings.TrimSpace(r.Digest)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.BuildId = strings.TrimSpace(r.BuildId)
	r.PipelineTaskId = strings.TrimSpace(r.PipelineTaskId)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.GitSha = strings.TrimSpace(r.GitSha)
	r.GitRef = strings.TrimSpace(r.GitRef)
	r.Tool = strings.TrimSpace(r.Tool)
	r.ToolVersion = strings.TrimSpace(r.ToolVersion)
	// DB 列为 varchar(64)；golangci-lint 等会吐出整段 version banner。
	if len(r.ToolVersion) > 64 {
		r.ToolVersion = r.ToolVersion[:64]
	}
	r.Status = EVIDENCE_STATUS(strings.ToLower(strings.TrimSpace(string(r.Status))))
	if r.Status == "" {
		r.Status = EVIDENCE_STATUS_SUCCEEDED
	}
	r.Summary = strings.TrimSpace(r.Summary)
	r.ReportURI = strings.TrimSpace(r.ReportURI)
	r.RawRef = strings.TrimSpace(r.RawRef)
	r.normalizeReports()
	r.IdempotencyKey = strings.TrimSpace(r.IdempotencyKey)
	r.Rating = strings.TrimSpace(r.Rating)
	r.GateStatus = strings.TrimSpace(r.GateStatus)
	r.TargetImage = strings.TrimSpace(r.TargetImage)
	r.Format = strings.ToLower(strings.TrimSpace(r.Format))
	r.SBOMSha256 = normalizeSHA256Binding(r.SBOMSha256)
	r.Scheme = strings.TrimSpace(r.Scheme)
	r.Identity = strings.TrimSpace(r.Identity)
	r.SubjectDigest = strings.TrimSpace(r.SubjectDigest)
	r.PredicateType = strings.TrimSpace(r.PredicateType)
	r.BuilderId = strings.TrimSpace(r.BuilderId)
	r.BuildType = strings.TrimSpace(r.BuildType)
	r.PlanDigest = strings.TrimSpace(r.PlanDigest)
	r.Target = strings.TrimSpace(r.Target)
	r.PluginName = strings.TrimSpace(r.PluginName)
	r.PluginVersion = strings.TrimSpace(r.PluginVersion)
	r.Schema = strings.TrimSpace(r.Schema)
	r.FindingsRef = strings.TrimSpace(r.FindingsRef)
	r.MiscKind = strings.TrimSpace(r.MiscKind)
	r.Title = strings.TrimSpace(r.Title)
	if r.IdempotencyKey == "" && r.PipelineTaskId != "" && r.Kind != "" {
		tool := r.Tool
		if tool == "" {
			tool = "-"
		}
		r.IdempotencyKey = r.PipelineTaskId + ":" + string(r.Kind) + ":" + tool
	}
}

// Validate 校验 t 的必填字段和业务约束。
func (r *ReportEvidenceRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if !ValidEvidenceKind(string(r.Kind)) {
		return exception.NewBadRequest("invalid evidence kind: %s", r.Kind)
	}
	if !ValidEvidenceStatus(string(r.Status)) {
		return exception.NewBadRequest("invalid status: %s", r.Status)
	}
	if r.Digest == "" && r.ArtifactId == "" && r.BuildId == "" {
		return exception.NewBadRequest("digest or artifact_id or build_id is required")
	}
	if r.ServiceId == "" && r.Namespace == "" {
		return exception.NewBadRequest("service_id or namespace is required")
	}
	if r.Kind == EVIDENCE_MISC && r.MiscKind == "" {
		return exception.NewBadRequest("misc_kind is required for kind=misc")
	}
	if r.Kind == EVIDENCE_PLUGIN {
		if r.PluginName == "" {
			return exception.NewBadRequest("plugin_name is required for kind=plugin")
		}
		if r.Schema == "" {
			return exception.NewBadRequest("schema is required for kind=plugin")
		}
	}
	if r.Kind == EVIDENCE_SBOM && r.SBOMSha256 != "" && !isSHA256Binding(r.SBOMSha256) {
		return exception.NewBadRequest("sbom_sha256 must be sha256:<64 lowercase hex>")
	}
	if err := r.validateReports(); err != nil {
		return err
	}
	return nil
}

func (r *ReportEvidenceRequest) normalizeReports() {
	if r == nil || len(r.Reports) == 0 {
		return
	}
	cleaned := make([]EvidenceReportInput, 0, len(r.Reports))
	for _, rep := range r.Reports {
		rep.Name = strings.ToLower(strings.TrimSpace(rep.Name))
		rep.Title = strings.TrimSpace(rep.Title)
		rep.RawRef = strings.TrimSpace(rep.RawRef)
		if rep.Title == "" {
			rep.Title = rep.Name
		}
		if len([]rune(rep.Title)) > 64 {
			rep.Title = string([]rune(rep.Title)[:64])
		}
		cleaned = append(cleaned, rep)
	}
	sort.SliceStable(cleaned, func(i, j int) bool {
		if cleaned[i].Sort != cleaned[j].Sort {
			return cleaned[i].Sort < cleaned[j].Sort
		}
		return cleaned[i].Name < cleaned[j].Name
	})
	r.Reports = cleaned
	if cleaned[0].RawRef != "" {
		r.RawRef = cleaned[0].RawRef
	}
}

func (r *ReportEvidenceRequest) validateReports() error {
	if len(r.Reports) > maxEvidenceReports {
		return exception.NewBadRequest("一份证据最多 %d 份报告", maxEvidenceReports)
	}
	seen := map[string]struct{}{}
	for _, rep := range r.Reports {
		if !reportNameRe.MatchString(rep.Name) {
			return exception.NewBadRequest("报告 name 须为小写字母开头的短名: %s", rep.Name)
		}
		if _, ok := seen[rep.Name]; ok {
			return exception.NewBadRequest("报告 name 重复: %s", rep.Name)
		}
		seen[rep.Name] = struct{}{}
		if !validObjectRef(rep.RawRef) {
			return exception.NewBadRequest("报告 %s 的 raw_ref 须为 osf:// 或 s3://", rep.Name)
		}
	}
	if r.RawRef != "" && !validObjectRef(r.RawRef) {
		return exception.NewBadRequest("raw_ref 须为 osf:// 或 s3://")
	}
	return nil
}

func validObjectRef(ref string) bool {
	ref = strings.TrimSpace(ref)
	return strings.HasPrefix(ref, "osf://") || strings.HasPrefix(ref, "s3://")
}

// ApplyMeta 把请求中的公共证据元数据回填到 EvidenceMeta。
func (r *ReportEvidenceRequest) ApplyMeta(m *EvidenceMeta) {
	*m = newEvidenceMeta()
	m.Digest = r.Digest
	m.ArtifactId = r.ArtifactId
	m.BuildId = r.BuildId
	m.PipelineTaskId = r.PipelineTaskId
	m.ServiceId = r.ServiceId
	m.Namespace = r.Namespace
	m.GitSha = r.GitSha
	m.GitRef = r.GitRef
	m.Tool = r.Tool
	m.ToolVersion = r.ToolVersion
	m.Status = r.Status
	m.Summary = r.Summary
	m.ReportURI = r.ReportURI
	m.RawRef = r.RawRef
	m.IdempotencyKey = r.IdempotencyKey
	m.CreateBy = r.CreateBy
	if m.RawRef != "" && m.ReportURI == "" {
		m.ReportURI = StableEvidenceReportPath(m.Id)
	}
}

// StableEvidenceReportPath 平台稳定报告入口（相对 API 前缀路径）。
func StableEvidenceReportPath(evidenceID string) string {
	return fmt.Sprintf("/api/devops-server/v1/artifact/evidence/%s/report", strings.TrimSpace(evidenceID))
}

// SelectReportRawRef 按 name 选出对象。
// name 为空时打开主报告：有报告行则取调用方已按 sort 排好的第一份，否则用信封 raw_ref。
func SelectReportRawRef(primary string, reports []EvidenceReport, name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	primary = strings.TrimSpace(primary)
	if name == "" {
		for _, rep := range reports {
			if strings.TrimSpace(rep.Name) == "" {
				continue
			}
			if ref := strings.TrimSpace(rep.RawRef); ref != "" {
				return ref, nil
			}
		}
		if primary == "" {
			return "", exception.NewNotFound("没有可打开的报告")
		}
		return primary, nil
	}
	if !reportNameRe.MatchString(name) {
		return "", exception.NewBadRequest("报告 name 不合法")
	}
	for _, rep := range reports {
		if rep.Name != name {
			continue
		}
		ref := strings.TrimSpace(rep.RawRef)
		if ref == "" {
			return "", exception.NewNotFound("没有可打开的报告")
		}
		return ref, nil
	}
	return "", exception.NewNotFound("没有名为 %s 的报告", name)
}

// ListArtifactEvidenceRequest 是 artifact 证据查询请求。
type ListArtifactEvidenceRequest struct {
	// ArtifactId：制品 Id。
	ArtifactId string `json:"artifact_id" validate:"required" description:"制品 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" description:"所属空间 code"`
	// History：是否返回历史证据。
	History bool `json:"history"` // true 返回多条历史；默认只要 latest
}

// ListQualityProfilesRequest 是质量档位列表查询的兼容请求类型。
type ListQualityProfilesRequest struct{}

// GetQualityProfileRequest 是读取质量档位的兼容请求类型。
type GetQualityProfileRequest struct {
	// Criticality：业务关键级。
	Criticality string `json:"criticality" validate:"required" description:"业务关键级"`
}

// UpdateQualityProfileRequest 是更新质量档位的请求。
type UpdateQualityProfileRequest struct {
	// Criticality：档位：critical|high|medium|low。
	Criticality string `json:"criticality" validate:"required" description:"档位：critical|high|medium|low"`
	// Name：档位显示名。
	Name string `json:"name" description:"档位显示名"`
	// Enabled：是否启用该档位规则。
	Enabled *bool `json:"enabled" description:"是否启用该档位规则"`
	// Rules：门禁规则列表（证据类型与阈值）。
	Rules []QualityRule `json:"rules" description:"门禁规则列表（证据类型与阈值）"`
	// UpdateBy：更新人。
	UpdateBy string `json:"update_by" description:"更新人"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *UpdateQualityProfileRequest) Normalize() {
	r.Criticality = strings.ToLower(strings.TrimSpace(r.Criticality))
	r.Name = strings.TrimSpace(r.Name)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *UpdateQualityProfileRequest) Validate() error {
	if !ValidProfileCriticality(r.Criticality) {
		return exception.NewBadRequest("invalid criticality: %s", r.Criticality)
	}
	for _, rule := range r.Rules {
		if !ValidQualityRuleKind(string(rule.Kind)) {
			return exception.NewBadRequest("invalid rule kind: %s", rule.Kind)
		}
		if IsDeployVerifyKind(string(rule.Kind)) && DeployVerifyRuleHasThreshold(rule) {
			return exception.NewBadRequest("发布验证只认有没有成功证据，不设数字阈值")
		}
	}
	return nil
}

// DecodeReportEvidence 从 JSON 解码（保留分型字段）。
func DecodeReportEvidence(kind EVIDENCE_KIND, raw []byte) (*ReportEvidenceRequest, error) {
	req := &ReportEvidenceRequest{Kind: kind}
	if err := json.Unmarshal(raw, req); err != nil {
		return nil, exception.NewBadRequest("invalid json: %s", err)
	}
	req.Kind = kind
	req.Normalize()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	return req, nil
}

// normalizeSHA256Binding 接受 "sha256:<64hex>" 或裸 64-hex（补前缀），统一小写；非法输入原样返回由 Validate 报错。
func normalizeSHA256Binding(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return ""
	}
	if len(v) == 64 && isHex64(v) {
		return "sha256:" + v
	}
	return v
}

func isSHA256Binding(v string) bool {
	if !strings.HasPrefix(v, "sha256:") {
		return false
	}
	return isHex64(strings.TrimPrefix(v, "sha256:"))
}

func isHex64(v string) bool {
	if len(v) != 64 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}
