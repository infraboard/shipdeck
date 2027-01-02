package artifact

import (
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

// EvidenceMeta 六项证据表公共信封。
type EvidenceMeta struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// Digest：内容摘要 digest。
	Digest string `json:"digest,omitempty" gorm:"column:digest;type:varchar(256);index"`
	// ArtifactId：制品 Id。
	ArtifactId string `json:"artifact_id,omitempty" gorm:"column:artifact_id;type:varchar(64);index" description:"制品 Id"`
	// BuildId：构建 Id。
	BuildId string `json:"build_id,omitempty" gorm:"column:build_id;type:varchar(64);index"`
	// PipelineTaskId：流水线任务 Id。
	PipelineTaskId string `json:"pipeline_task_id,omitempty" gorm:"column:pipeline_task_id;type:varchar(64);index" description:"流水线任务 Id"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id,omitempty" gorm:"column:service_id;type:varchar(64);index"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace,omitempty" gorm:"column:namespace;type:varchar(100);index"`
	// GitSha：Git commit SHA。
	GitSha string `json:"git_sha,omitempty" gorm:"column:git_sha;type:varchar(64);index"`
	// GitRef：Git 分支或 Tag。
	GitRef string `json:"git_ref,omitempty" gorm:"column:git_ref;type:varchar(256)"`
	// Tool：采集工具。
	Tool string `json:"tool,omitempty" gorm:"column:tool;type:varchar(64);index"`
	// ToolVersion：工具版本。
	ToolVersion string `json:"tool_version,omitempty" gorm:"column:tool_version;type:varchar(64)"`
	// Status：状态。
	Status EVIDENCE_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	// Summary：摘要。
	Summary string `json:"summary,omitempty" gorm:"column:summary;type:varchar(512)"`
	// ReportURI：报告地址。
	ReportURI string `json:"report_uri,omitempty" gorm:"column:report_uri;type:varchar(1024)"`
	// RawRef：对象存储稳定引用 osf:// 或 s3://。
	RawRef string `json:"raw_ref,omitempty" gorm:"column:raw_ref;type:varchar(1024)" description:"对象存储稳定引用 osf:// 或 s3://"`
	// IdempotencyKey：证据上报幂等键。
	IdempotencyKey string `json:"idempotency_key,omitempty" gorm:"column:idempotency_key;type:varchar(191);index"`
	// SchemaVersion：证据 schema 版本。
	SchemaVersion int `json:"schema_version" gorm:"column:schema_version"`
	// CreateBy：创建人。
	CreateBy string `json:"create_by,omitempty" gorm:"column:create_by;type:varchar(60)"`
	// RecordedAt：记录时间。
	RecordedAt time.Time `json:"recorded_at" gorm:"column:recorded_at;index" description:"记录时间"`
}

func newEvidenceMeta() EvidenceMeta {
	return EvidenceMeta{
		Id:            uuid.NewString(),
		RecordedAt:    time.Now(),
		SchemaVersion: 1,
		Status:        EVIDENCE_STATUS_SUCCEEDED,
	}
}

// UnitTestEvidence 是单元测试证据记录。
type UnitTestEvidence struct {
	EvidenceMeta
	// Total：总数。
	Total int `json:"total" gorm:"column:total" description:"总数"`
	// Passed：通过数。
	Passed int `json:"passed" gorm:"column:passed"`
	// Failed：失败数。
	Failed int `json:"failed" gorm:"column:failed"`
	// Skipped：跳过数。
	Skipped int `json:"skipped" gorm:"column:skipped"`
	// PassRate：通过率（0–1）。
	PassRate float64 `json:"pass_rate" gorm:"column:pass_rate"`
	// DurationMs：耗时毫秒。
	DurationMs int64 `json:"duration_ms" gorm:"column:duration_ms"`
}

// TableName 返回 e 的数据库表名。
func (e *UnitTestEvidence) TableName() string { return "mflow_artifact_unit_tests" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *UnitTestEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *UnitTestEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_UNIT_TEST
}

// CoverageEvidence 是覆盖率证据记录。
type CoverageEvidence struct {
	EvidenceMeta
	// LineRate：行覆盖率（0–1）。
	LineRate float64 `json:"line_rate" gorm:"column:line_rate"`
	// BranchRate：分支覆盖率（0–1）。
	BranchRate float64 `json:"branch_rate" gorm:"column:branch_rate"`
	// DiffRate：增量覆盖率（0–1）。
	DiffRate float64 `json:"diff_rate" gorm:"column:diff_rate"`
}

// TableName 返回 e 的数据库表名。
func (e *CoverageEvidence) TableName() string { return "mflow_artifact_coverage" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *CoverageEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *CoverageEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_COVERAGE
}

// CodeQualityEvidence 是代码质量证据记录。
type CodeQualityEvidence struct {
	EvidenceMeta
	// Score：质量分。
	Score float64 `json:"score" gorm:"column:score"`
	// Rating：评级。
	Rating string `json:"rating,omitempty" gorm:"column:rating;type:varchar(16)"`
	// GateStatus：外部质量门禁状态。
	GateStatus string `json:"gate_status,omitempty" gorm:"column:gate_status;type:varchar(32)"`
	// SmellCount：异味数。
	SmellCount int `json:"smell_count" gorm:"column:smell_count"`
	// DuplicationPct：重复率百分比。
	DuplicationPct float64 `json:"duplication_pct" gorm:"column:duplication_pct"`
	// Dimensions：分维度质量指标。
	Dimensions map[string]any `json:"dimensions,omitempty" gorm:"column:dimensions;serializer:json;type:json"`
}

// TableName 返回 e 的数据库表名。
func (e *CodeQualityEvidence) TableName() string { return "mflow_artifact_code_qualities" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *CodeQualityEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *CodeQualityEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_CODE_QUALITY
}

// SastEvidence 是 SAST 证据记录。
type SastEvidence struct {
	EvidenceMeta
	// Critical：严重级 finding 数。
	Critical int `json:"critical" gorm:"column:critical"`
	// High：高危 finding 数。
	High int `json:"high" gorm:"column:high"`
	// Medium：中危 finding 数。
	Medium int `json:"medium" gorm:"column:medium"`
	// Low：低危 finding 数。
	Low int `json:"low" gorm:"column:low"`
	// FindingsCount：finding 总数。
	FindingsCount int `json:"findings_count" gorm:"column:findings_count"`
}

// TableName 返回 e 的数据库表名。
func (e *SastEvidence) TableName() string { return "mflow_artifact_sasts" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *SastEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *SastEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_SAST
}

// ScaEvidence 是 SCA 依赖漏洞证据记录。
type ScaEvidence struct {
	EvidenceMeta
	// Critical：严重级 finding 数。
	Critical int `json:"critical" gorm:"column:critical"`
	// High：高危 finding 数。
	High int `json:"high" gorm:"column:high"`
	// Medium：中危 finding 数。
	Medium int `json:"medium" gorm:"column:medium"`
	// Low：低危 finding 数。
	Low int `json:"low" gorm:"column:low"`
	// ComponentCount：组件数。
	ComponentCount int `json:"component_count" gorm:"column:component_count"`
}

// TableName 返回 e 的数据库表名。
func (e *ScaEvidence) TableName() string { return "mflow_artifact_scas" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *ScaEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *ScaEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_SCA
}

// ImageScanEvidence 是镜像扫描证据记录。
type ImageScanEvidence struct {
	EvidenceMeta
	// Critical：严重级 finding 数。
	Critical int `json:"critical" gorm:"column:critical"`
	// High：高危 finding 数。
	High int `json:"high" gorm:"column:high"`
	// Medium：中危 finding 数。
	Medium int `json:"medium" gorm:"column:medium"`
	// Low：低危 finding 数。
	Low int `json:"low" gorm:"column:low"`
	// TargetImage：扫描目标镜像。
	TargetImage string `json:"target_image,omitempty" gorm:"column:target_image;type:varchar(512)"`
}

// TableName 返回 e 的数据库表名。
func (e *ImageScanEvidence) TableName() string { return "mflow_artifact_image_scans" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *ImageScanEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *ImageScanEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_IMAGE_SCAN
}

// SbomEvidence 是 SBOM 证据记录。
type SbomEvidence struct {
	EvidenceMeta
	// Format：格式（如 spdx|cyclonedx）。
	Format string `json:"format,omitempty" gorm:"column:format;type:varchar(32)"` // cyclonedx|spdx
	// ComponentCount：组件数。
	ComponentCount int `json:"component_count" gorm:"column:component_count"`
	// SBOMSha256 是上传方声明的原始 SBOM 报告内容 SHA-256（sha256:<64hex>），用于和 digest 一起做不可变绑定。
	// 为空表示未绑定；不能把平台生成的组件索引摘要冒充原始报告 hash。
	SBOMSha256 string `json:"sbom_sha256,omitempty" gorm:"column:sbom_sha256;type:varchar(128)" description:"SBOM 原报告内容 sha256；与 artifact digest 一起绑定不可变引用"`
}

// TableName 返回 e 的数据库表名。
func (e *SbomEvidence) TableName() string { return "mflow_artifact_sboms" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *SbomEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *SbomEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_SBOM
}

// SignatureEvidence 是签名/验签证据记录。
type SignatureEvidence struct {
	EvidenceMeta
	// Scheme：签名方案。
	Scheme string `json:"scheme,omitempty" gorm:"column:scheme;type:varchar(64)"` // cosign…
	// Identity：签名身份。
	Identity string `json:"identity,omitempty" gorm:"column:identity;type:varchar(512)"`
	// Verified：是否验签通过。
	Verified bool `json:"verified" gorm:"column:verified"`
}

// TableName 返回 e 的数据库表名。
func (e *SignatureEvidence) TableName() string { return "mflow_artifact_signatures" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *SignatureEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *SignatureEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_SIGNATURE
}

// MiscEvidence 长尾兜底；列级门禁请升级为分型表。
type MiscEvidence struct {
	EvidenceMeta
	// MiscKind：misc 证据的子类型。
	MiscKind string `json:"misc_kind" gorm:"column:misc_kind;type:varchar(64);index"`
	// Title：标题。
	Title string `json:"title,omitempty" gorm:"column:title;type:varchar(256)"`
	// Payload：结构化 payload。
	Payload map[string]any `json:"payload,omitempty" gorm:"column:payload;serializer:json;type:json"`
}

// TableName 返回 e 的数据库表名。
func (e *MiscEvidence) TableName() string { return "mflow_artifact_evidence_misc" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *MiscEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *MiscEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_MISC
}

// EvidenceReport 一份证据上的一个报告文件。任何 kind 共用这张表，不按类型加列。
type EvidenceReport struct {
	// Id：资源 Id。
	Id string `json:"-" gorm:"column:id;type:varchar(64);primaryKey"`
	// EvidenceId：关联的 evidence Id。
	EvidenceId string `json:"-" gorm:"column:evidence_id;type:varchar(64);uniqueIndex:uk_evidence_report,priority:1"`
	// Name：稳定键，打开时 ?name=。
	Name string `json:"name" gorm:"column:name;type:varchar(32);uniqueIndex:uk_evidence_report,priority:2" description:"稳定键，打开时 ?name="`
	// Title：入口文案。
	Title string `json:"title" gorm:"column:title;type:varchar(64)" description:"入口文案"`
	// Sort：越小越靠前；最小的一份是主报告。
	Sort int `json:"sort" gorm:"column:sort_order" description:"越小越靠前；最小的一份是主报告"`
	// RawRef：对象存储稳定引用。
	RawRef string `json:"raw_ref,omitempty" gorm:"column:raw_ref;type:varchar(1024)" description:"对象存储稳定引用"`
}

// TableName 返回 t 的数据库表名。
func (e *EvidenceReport) TableName() string { return "mflow_artifact_evidence_reports" }

// NewEvidenceReportID 生成 evidence report 的 id。
func NewEvidenceReportID() string { return uuid.NewString() }

// EvidenceReportInput 插件上报的一份报告。
type EvidenceReportInput struct {
	// Name：稳定键，小写字母开头。
	Name string `json:"name" description:"稳定键，小写字母开头"`
	// Title：入口文案。
	Title string `json:"title" description:"入口文案"`
	// Sort：越小越靠前。
	Sort int `json:"sort" description:"越小越靠前"`
	// RawRef：对象存储稳定引用。
	RawRef string `json:"raw_ref" description:"对象存储稳定引用"`
}

// EvidenceSummary 聚合列表中的一条（跨表统一形状）。
type EvidenceSummary struct {
	// Kind：类型/形态。
	Kind EVIDENCE_KIND `json:"kind" description:"类型/形态"`
	// Id：资源 Id。
	Id string `json:"id" description:"资源 Id"`
	// Digest：内容摘要（digest）。
	Digest string `json:"digest,omitempty" description:"内容摘要（digest）"`
	// ArtifactId：制品 Id。
	ArtifactId string `json:"artifact_id,omitempty" description:"制品 Id"`
	// BuildId：构建 Id。
	BuildId string `json:"build_id,omitempty" description:"构建 Id"`
	// PipelineTaskId：流水线任务 Id。
	PipelineTaskId string `json:"pipeline_task_id,omitempty" description:"流水线任务 Id"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id,omitempty" description:"服务 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace,omitempty" description:"所属空间 code"`
	// Tool：采集工具。
	Tool string `json:"tool,omitempty" description:"采集工具"`
	// Status：状态。
	Status EVIDENCE_STATUS `json:"status" description:"状态"`
	// Summary：汇总。
	Summary string `json:"summary,omitempty" description:"汇总"`
	// ReportURI：平台稳定报告入口。
	ReportURI string `json:"report_uri,omitempty" description:"平台稳定报告入口"`
	// RawRef：主报告对象存储引用。
	RawRef string `json:"raw_ref,omitempty" description:"主报告对象存储引用"`
	// Reports：可打开的报告，按 sort 排序。
	Reports []EvidenceReport `json:"reports,omitempty" description:"可打开的报告，按 sort 排序"`
	// HasReport：是否有可打开的全文报告。
	HasReport bool `json:"has_report" description:"是否有可打开的全文报告"`
	// RecordedAt：记录时间。
	RecordedAt time.Time `json:"recorded_at" description:"记录时间"`
	// Metrics：指标。
	Metrics map[string]any `json:"metrics,omitempty" description:"指标"`
}

// ArtifactEvidenceBundle 制品详情证据 Tab。
type ArtifactEvidenceBundle struct {
	// ArtifactId：制品 Id。
	ArtifactId string `json:"artifact_id" description:"制品 Id"`
	// Digest：制品 digest。
	Digest string `json:"digest,omitempty" description:"制品 digest"`
	// BuildId：关联构建 Id。
	BuildId string `json:"build_id,omitempty" description:"关联构建 Id"`
	// Latest：按证据类型取最新一条。
	Latest map[string]*EvidenceSummary `json:"latest" description:"按证据类型取最新一条"` // kind -> 最新一条
	// Items：证据历史列表。
	Items []*EvidenceSummary `json:"items" description:"证据历史列表"` // 历史（可选截断）
}
