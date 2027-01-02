package artifact

import (
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/pkg/catalog"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

// QUALITY_EVAL_RESULT 门禁评估结论（与证据 status 分离）。
type QUALITY_EVAL_RESULT string

const (
	// QUALITY_EVAL_PASS 表示质量门禁通过。
	QUALITY_EVAL_PASS QUALITY_EVAL_RESULT = "pass"
	// QUALITY_EVAL_WARN 表示质量门禁告警但不阻断。
	QUALITY_EVAL_WARN QUALITY_EVAL_RESULT = "warn"
	// QUALITY_EVAL_FAIL 表示质量门禁未通过。
	QUALITY_EVAL_FAIL QUALITY_EVAL_RESULT = "fail"
	// QUALITY_EVAL_OFF 表示环境未启用质量门禁。
	QUALITY_EVAL_OFF QUALITY_EVAL_RESULT = "off" // 环境未启用门禁
)

// QUALITY_ON_FAIL 环境失败策略。
type QUALITY_ON_FAIL string

const (
	// QUALITY_ON_FAIL_OFF 表示质量失败不评估/不阻断。
	QUALITY_ON_FAIL_OFF QUALITY_ON_FAIL = "off"
	// QUALITY_ON_FAIL_WARN 表示质量失败只告警。
	QUALITY_ON_FAIL_WARN QUALITY_ON_FAIL = "warn"
	// QUALITY_ON_FAIL_BLOCK 表示质量失败阻断。
	QUALITY_ON_FAIL_BLOCK QUALITY_ON_FAIL = "block"
)

// ValidQualityOnFail 判断质量门禁失败策略是否合法。
func ValidQualityOnFail(v string) bool {
	switch QUALITY_ON_FAIL(v) {
	case QUALITY_ON_FAIL_OFF, QUALITY_ON_FAIL_WARN, QUALITY_ON_FAIL_BLOCK:
		return true
	default:
		return false
	}
}

// QualityOnFailOptions 返回质量门禁失败策略的字典选项。
func QualityOnFailOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(QUALITY_ON_FAIL_WARN), "告警", catalog.Desc("不阻断部署，选版/详情展示警告")),
		catalog.Opt(string(QUALITY_ON_FAIL_BLOCK), "阻断", catalog.Desc("CreateServiceDeploy 拒绝")),
		catalog.Opt(string(QUALITY_ON_FAIL_OFF), "关闭", catalog.Desc("本环境不评估门禁")),
	}
}

// ArtifactQualityEnvSettings 环境级门禁模式（不配六项数字）。
type ArtifactQualityEnvSettings struct {
	Id            string          `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	EnvironmentId string          `json:"environment_id" gorm:"column:environment_id;type:varchar(64);uniqueIndex" description:"环境 Id"`
	Namespace     string          `json:"namespace,omitempty" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	GateEnabled   bool            `json:"gate_enabled" gorm:"column:gate_enabled" description:"是否启用门禁"`
	OnFail        QUALITY_ON_FAIL `json:"on_fail" gorm:"column:on_fail;type:varchar(16)" description:"失败策略"`
	UpdateBy      string          `json:"update_by,omitempty" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
	UpdateAt      *time.Time      `json:"update_at,omitempty" gorm:"column:update_at" description:"更新时间"`
	CreateAt      time.Time       `json:"create_at" gorm:"column:create_at" description:"创建时间"`
}

// TableName 返回 s 的数据库表名。
func (s *ArtifactQualityEnvSettings) TableName() string { return "mflow_artifact_quality_env_settings" }

// String 返回 s 的可读 JSON 表示，用于日志和调试。
func (s *ArtifactQualityEnvSettings) String() string { return pretty.ToJSON(s) }

// DefaultQualityEnvSettings 返回环境质量门禁设置的默认值。
func DefaultQualityEnvSettings(environmentId, namespace string) *ArtifactQualityEnvSettings {
	now := time.Now()
	return &ArtifactQualityEnvSettings{
		Id:            uuid.NewString(),
		EnvironmentId: environmentId,
		Namespace:     namespace,
		GateEnabled:   true,
		OnFail:        QUALITY_ON_FAIL_WARN,
		CreateAt:      now,
		UpdateAt:      &now,
	}
}

// GetQualityEnvSettingsRequest 是读取环境质量门禁设置的请求。
type GetQualityEnvSettingsRequest struct {
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *GetQualityEnvSettingsRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *GetQualityEnvSettingsRequest) Validate() error {
	if r == nil || r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

// UpdateQualityEnvSettingsRequest 是更新环境质量门禁设置的请求。
type UpdateQualityEnvSettingsRequest struct {
	EnvironmentId string          `json:"environment_id" description:"环境 Id"`
	Namespace     string          `json:"namespace" description:"所属空间 code"`
	UpdateBy      string          `json:"update_by" description:"更新人"`
	GateEnabled   *bool           `json:"gate_enabled" description:"是否启用门禁"`
	OnFail        QUALITY_ON_FAIL `json:"on_fail" description:"失败策略"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *UpdateQualityEnvSettingsRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	r.OnFail = QUALITY_ON_FAIL(strings.ToLower(strings.TrimSpace(string(r.OnFail))))
}

// Validate 校验 t 的必填字段和业务约束。
func (r *UpdateQualityEnvSettingsRequest) Validate() error {
	if r == nil || r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.OnFail != "" && !ValidQualityOnFail(string(r.OnFail)) {
		return exception.NewBadRequest("invalid on_fail")
	}
	return nil
}

// QualityEvalReason 单项比对失败/告警原因。
type QualityEvalReason struct {
	Kind             EVIDENCE_KIND `json:"kind" description:"类型/形态"`
	Message          string        `json:"message" description:"说明信息"`
	Actual           string        `json:"actual,omitempty" description:"actual"`
	Expected         string        `json:"expected,omitempty" description:"expected"`
	Passed           bool          `json:"passed" description:"passed"`
	Waived           bool          `json:"waived,omitempty" description:"是否被质量门禁例外豁免"`
	WaiverId         string        `json:"waiver_id,omitempty" description:"命中的例外 Id"`
	WaiverOwner      string        `json:"waiver_owner,omitempty" description:"例外负责人"`
	WaiverReason     string        `json:"waiver_reason,omitempty" description:"例外原因"`
	WaiverExpiresAt  *time.Time    `json:"waiver_expires_at,omitempty" description:"例外到期时间"`
	BaselineId       string        `json:"baseline_id,omitempty" description:"命中的 finding baseline Id"`
	BaselineAccepted int           `json:"baseline_accepted,omitempty" description:"baseline 已接受的存量 finding 数量"`
	BaselineNew      int           `json:"baseline_new,omitempty" description:"未接受、参与门禁的新增 finding 数量"`
}

// QualityEvalEvidenceRef 记录这次评估引用的最新证据身份，用于门禁决策留痕。
type QualityEvalEvidenceRef struct {
	Kind       EVIDENCE_KIND   `json:"kind"`
	EvidenceId string          `json:"evidence_id"`
	Digest     string          `json:"digest,omitempty"`
	Status     EVIDENCE_STATUS `json:"status"`
	RecordedAt time.Time       `json:"recorded_at"`
}

// ArtifactQualityEval 评估结果（可即时计算，不强制落库）。
type ArtifactQualityEval struct {
	ArtifactId       string                   `json:"artifact_id" description:"制品 Id"`
	Digest           string                   `json:"digest,omitempty" description:"制品 digest"`
	ServiceId        string                   `json:"service_id,omitempty" description:"服务 Id"`
	Criticality      string                   `json:"criticality" description:"评估所用档位"`
	ProfileId        string                   `json:"profile_id,omitempty" description:"质量档位配置 Id"`
	ProfileName      string                   `json:"profile_name,omitempty" description:"质量档位名称"`
	ProfileSource    string                   `json:"profile_source,omitempty" description:"阈值来源：system|space"`
	ProfileUpdatedAt *time.Time               `json:"profile_updated_at,omitempty" description:"门禁档位最后更新时间，用作决策时的策略版本"`
	EnvironmentId    string                   `json:"environment_id,omitempty" description:"评估环境 Id"`
	GateEnabled      bool                     `json:"gate_enabled" description:"环境是否启用门禁"`
	OnFail           QUALITY_ON_FAIL          `json:"on_fail" description:"失败策略：block|warn"`
	Result           QUALITY_EVAL_RESULT      `json:"result" description:"评估结果：pass|fail|unknown"`
	Blocked          bool                     `json:"blocked" description:"是否阻断部署（on_fail=block 且 fail）"`
	Reasons          []QualityEvalReason      `json:"reasons" description:"失败原因列表"`
	KindResults      []QualityEvalReason      `json:"kind_results" description:"各证据类型逐项结果（含通过）"`
	WaivedCount      int                      `json:"waived_count,omitempty" description:"被质量门禁例外豁免的失败项数量"`
	FindingBaselines []FindingBaselineSummary `json:"finding_baselines,omitempty" description:"Finding baseline 应用摘要"`
	Evidence         []QualityEvalEvidenceRef `json:"evidence,omitempty" description:"本次评估引用的最新证据快照"`
	EvaluatedAt      time.Time                `json:"evaluated_at" description:"评估时间"`
}

// String 返回 l 的可读 JSON 表示，用于日志和调试。
func (e *ArtifactQualityEval) String() string { return pretty.ToJSON(e) }

// BuildQualityEvalEvidenceRefs 把 latest 证据摘要转为稳定的引用列表（不复制大报告）。
func BuildQualityEvalEvidenceRefs(latest map[string]*EvidenceSummary) []QualityEvalEvidenceRef {
	refs := make([]QualityEvalEvidenceRef, 0, len(latest))
	for _, ev := range latest {
		if ev == nil || ev.Id == "" {
			continue
		}
		refs = append(refs, QualityEvalEvidenceRef{
			Kind:       ev.Kind,
			EvidenceId: ev.Id,
			Digest:     ev.Digest,
			Status:     ev.Status,
			RecordedAt: ev.RecordedAt,
		})
	}
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].Kind != refs[j].Kind {
			return refs[i].Kind < refs[j].Kind
		}
		return refs[i].EvidenceId < refs[j].EvidenceId
	})
	return refs
}

// EvaluateQualityRequest 是质量门禁评估请求。
type EvaluateQualityRequest struct {
	ArtifactId    string `json:"artifact_id" description:"制品 Id（路径已带时可省略）"`
	EnvironmentId string `json:"environment_id" description:"环境 Id；空则用制品所属环境"`
	Criticality   string `json:"criticality" description:"可选覆盖档位 critical|high|medium|low（预览）"`
	Namespace     string `json:"namespace" description:"所属空间 code"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *EvaluateQualityRequest) Normalize() {
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Criticality = strings.ToLower(strings.TrimSpace(r.Criticality))
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *EvaluateQualityRequest) Validate() error {
	if r == nil || r.ArtifactId == "" {
		return exception.NewBadRequest("artifact_id is required")
	}
	if r.Criticality != "" && !ValidProfileCriticality(r.Criticality) {
		return exception.NewBadRequest("invalid criticality")
	}
	return nil
}

// QualityEvalSummary 列表/选版徽章用的轻量结论。
type QualityEvalSummary struct {
	ArtifactId  string              `json:"artifact_id" description:"制品 Id"`
	Result      QUALITY_EVAL_RESULT `json:"result" description:"result"`
	Blocked     bool                `json:"blocked" description:"blocked"`
	Criticality string              `json:"criticality,omitempty" description:"criticality"`
	OnFail      QUALITY_ON_FAIL     `json:"on_fail,omitempty" description:"on fail"`
	ReasonCount int                 `json:"reason_count,omitempty" description:"reason count"`
	WaivedCount int                 `json:"waived_count,omitempty" description:"质量门禁例外豁免的失败项数量"`
}

// BatchEvaluateQualityRequest 是批量质量门禁评估请求。
type BatchEvaluateQualityRequest struct {
	ArtifactIds   []string `json:"artifact_ids" description:"制品 Id 列表"`
	EnvironmentId string   `json:"environment_id" description:"评估所用环境 Id"`
	Namespace     string   `json:"namespace" description:"所属空间 code"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *BatchEvaluateQualityRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	out := make([]string, 0, len(r.ArtifactIds))
	seen := map[string]struct{}{}
	for _, id := range r.ArtifactIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	r.ArtifactIds = out
}

// Validate 校验 t 的必填字段和业务约束。
func (r *BatchEvaluateQualityRequest) Validate() error {
	if r == nil || len(r.ArtifactIds) == 0 {
		return exception.NewBadRequest("artifact_ids is required")
	}
	if len(r.ArtifactIds) > 50 {
		return exception.NewBadRequest("artifact_ids max 50")
	}
	return nil
}

// BatchEvaluateQualityResponse 是批量质量门禁评估响应。
type BatchEvaluateQualityResponse struct {
	Items []*QualityEvalSummary `json:"items" description:"列表项"`
}
