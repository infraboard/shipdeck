package artifact

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
)

// MaxFindingBaselineDuration 是 finding baseline 的最长有效期（与 QualityWaiver 相同，任何例外都不能无限期）。
const MaxFindingBaselineDuration = 90 * 24 * time.Hour

// FindingBaselineStatus 是 finding baseline 读取时计算出的状态。
type FindingBaselineStatus string

const (
	// FINDING_BASELINE_STATUS_ACTIVE 表示 baseline 生效中。
	FINDING_BASELINE_STATUS_ACTIVE FindingBaselineStatus = "active"
	// FINDING_BASELINE_STATUS_REVOKED 表示 baseline 已撤销。
	FINDING_BASELINE_STATUS_REVOKED FindingBaselineStatus = "revoked"
	// FINDING_BASELINE_STATUS_EXPIRED 表示 baseline 已到期。
	FINDING_BASELINE_STATUS_EXPIRED FindingBaselineStatus = "expired"
)

// FindingBaselineEntry 是 baseline 中一条被接受的 finding 指纹条目。
type FindingBaselineEntry struct {
	// Fingerprint：finding 指纹。
	Fingerprint string `json:"fingerprint"`
	// FingerprintVersion：指纹规则版本。
	FingerprintVersion string `json:"fingerprint_version"`
	// Severity：严重级。
	Severity string `json:"severity"`
	// AcceptedCount：该 baseline 条目接受的 finding 数。
	AcceptedCount int `json:"accepted_count"`
	// RuleId：规则 Id。
	RuleId string `json:"rule_id,omitempty"`
	// Title：标题。
	Title string `json:"title,omitempty"`
	// File：问题所在文件路径。
	File string `json:"file,omitempty"`
	// Package：所属包。
	Package string `json:"package,omitempty"`
	// Module：所属模块。
	Module string `json:"module,omitempty"`
	// InstalledVersion：已安装版本。
	InstalledVersion string `json:"installed_version,omitempty"`
	// CveIds：关联的 CVE 编号列表。
	CveIds []string `json:"cve_ids,omitempty"`
	// FirstSeenAt：该 fingerprint 首次发现时间（若已记录）。
	FirstSeenAt *time.Time `json:"first_seen_at,omitempty" description:"该 fingerprint 首次发现时间（若已记录）"`
}

// ArtifactFindingBaseline 是服务 × 环境 × 证据类型的一组存量 finding 有期限接受快照。
//
// 它不改变证据数字，只决定哪些 finding 属于“已经接受的存量”。
// 同一 scope 同时只允许一个 active baseline。
type ArtifactFindingBaseline struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" gorm:"column:service_id;type:varchar(64);index" description:"服务 Id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" description:"环境 Id"`
	// Kind：证据类型：sast|sca|image_scan。
	Kind EVIDENCE_KIND `json:"kind" gorm:"column:kind;type:varchar(32);index" description:"证据类型：sast|sca|image_scan"`
	// SourceArtifactId：来源制品 Id。
	SourceArtifactId string `json:"source_artifact_id" gorm:"column:source_artifact_id;type:varchar(64)" description:"来源制品 Id"`
	// SourceEvidenceId：来源证据 Id。
	SourceEvidenceId string `json:"source_evidence_id" gorm:"column:source_evidence_id;type:varchar(64)" description:"来源证据 Id"`
	// Entries：接受的 finding 指纹快照。
	Entries []FindingBaselineEntry `json:"entries" gorm:"column:entries;serializer:json;type:json" description:"接受的 finding 指纹快照"`
	// Owner：负责人。
	Owner string `json:"owner" gorm:"column:owner;type:varchar(100);not null" description:"负责人"`
	// Reason：原因。
	Reason string `json:"reason" gorm:"column:reason;type:varchar(1000);not null" description:"原因"`
	// Ticket：工单 / 审批链接。
	Ticket string `json:"ticket,omitempty" gorm:"column:ticket;type:varchar(255)" description:"工单 / 审批链接"`
	// ExpiresAt：到期时间。
	ExpiresAt time.Time `json:"expires_at" gorm:"column:expires_at;not null;index" description:"到期时间"`
	// CreatedBy：创建人。
	CreatedBy string `json:"created_by" gorm:"column:created_by;type:varchar(60)" description:"创建人"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	// RevokedBy：撤销人。
	RevokedBy string `json:"revoked_by,omitempty" gorm:"column:revoked_by;type:varchar(60)" description:"撤销人"`
	// RevokedAt：撤销时间。
	RevokedAt *time.Time `json:"revoked_at,omitempty" gorm:"column:revoked_at" description:"撤销时间"`
	// Status：active|revoked|expired（读取时计算）。
	Status FindingBaselineStatus `json:"status" gorm:"-" description:"active|revoked|expired（读取时计算）"`
	// ActiveKey：active 时唯一，撤销后置空以保留历史。
	ActiveKey *string `json:"-" gorm:"column:active_key;type:varchar(64);uniqueIndex" description:"active 时唯一，撤销后置空以保留历史"`
}

// TableName 返回 e 的数据库表名。
func (b *ArtifactFindingBaseline) TableName() string { return "mflow_artifact_finding_baselines" }

// IsActive 判断 e 在给定时间是否仍生效。
func (b *ArtifactFindingBaseline) IsActive(now time.Time) bool {
	return b != nil && b.RevokedAt == nil && b.ExpiresAt.After(now)
}

// FillStatus 根据时间与审批/撤销字段填充 e 的读取状态。
func (b *ArtifactFindingBaseline) FillStatus(now time.Time) {
	if b == nil {
		return
	}
	switch {
	case b.RevokedAt != nil:
		b.Status = FINDING_BASELINE_STATUS_REVOKED
	case !b.ExpiresAt.After(now):
		b.Status = FINDING_BASELINE_STATUS_EXPIRED
	default:
		b.Status = FINDING_BASELINE_STATUS_ACTIVE
	}
}

// CreateFindingBaselineRequest 是创建 finding baseline 的请求。
type CreateFindingBaselineRequest struct {
	// Namespace：所属空间 code，由当前会话决定。
	Namespace string `json:"-" description:"所属空间 code，由当前会话决定"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" description:"服务 Id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	// Kind：证据类型：sast|sca。
	Kind EVIDENCE_KIND `json:"kind" description:"证据类型：sast|sca"`
	// SourceArtifactId：从哪个制品接受当前 finding。
	SourceArtifactId string `json:"source_artifact_id" description:"从哪个制品接受当前 finding"`
	// Owner：负责人。
	Owner string `json:"owner" description:"负责人"`
	// Reason：接受原因。
	Reason string `json:"reason" description:"接受原因"`
	// Ticket：工单 / 审批链接。
	Ticket string `json:"ticket,omitempty" description:"工单 / 审批链接"`
	// ExpiresAt：到期时间（必填，最长 90 天）。
	ExpiresAt time.Time `json:"expires_at" description:"到期时间（必填，最长 90 天）"`
	// CreatedBy：创建人，由当前会话决定。
	CreatedBy string `json:"-" description:"创建人，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *CreateFindingBaselineRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Kind = EVIDENCE_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	r.SourceArtifactId = strings.TrimSpace(r.SourceArtifactId)
	r.Owner = strings.TrimSpace(r.Owner)
	r.Reason = strings.TrimSpace(r.Reason)
	r.Ticket = strings.TrimSpace(r.Ticket)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *CreateFindingBaselineRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.ServiceId == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.Kind != EVIDENCE_SAST && r.Kind != EVIDENCE_SCA && r.Kind != EVIDENCE_IMAGE_SCAN {
		return exception.NewBadRequest("finding baseline supports sast, sca and image_scan only")
	}
	if r.SourceArtifactId == "" {
		return exception.NewBadRequest("source_artifact_id is required")
	}
	if r.Owner == "" {
		return exception.NewBadRequest("owner is required")
	}
	if r.Reason == "" {
		return exception.NewBadRequest("reason is required")
	}
	if r.ExpiresAt.IsZero() {
		return exception.NewBadRequest("expires_at is required")
	}
	now := time.Now()
	if !r.ExpiresAt.After(now) {
		return exception.NewBadRequest("expires_at must be in the future")
	}
	if r.ExpiresAt.After(now.Add(MaxFindingBaselineDuration)) {
		return exception.NewBadRequest("finding baseline validity cannot exceed 90 days")
	}
	return nil
}

// QueryFindingBaselinesRequest 是 finding baseline 查询条件。
type QueryFindingBaselinesRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" form:"service_id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" form:"environment_id"`
	// Kind：类型。
	Kind EVIDENCE_KIND `json:"kind" form:"kind"`
	// ActiveOnly：是否只返回仍生效的记录。
	ActiveOnly bool `json:"active_only" form:"active_only"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QueryFindingBaselinesRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Kind = EVIDENCE_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
}

// Validate 校验 t 的必填字段和业务约束。
func (r *QueryFindingBaselinesRequest) Validate() error {
	if r == nil || r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Kind != "" && r.Kind != EVIDENCE_SAST && r.Kind != EVIDENCE_SCA && r.Kind != EVIDENCE_IMAGE_SCAN {
		return exception.NewBadRequest("finding baseline supports sast, sca and image_scan only")
	}
	return nil
}

// RevokeFindingBaselineRequest 是撤销 finding baseline 的请求。
type RevokeFindingBaselineRequest struct {
	// Id：基线 Id。
	Id string `json:"id" description:"基线 Id"`
	// Namespace：所属空间 code，由当前会话决定。
	Namespace string `json:"-" description:"所属空间 code，由当前会话决定"`
	// RevokedBy：撤销人，由当前会话决定。
	RevokedBy string `json:"-" description:"撤销人，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *RevokeFindingBaselineRequest) Normalize() {
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.RevokedBy = strings.TrimSpace(r.RevokedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *RevokeFindingBaselineRequest) Validate() error {
	if r == nil || r.Id == "" {
		return exception.NewBadRequest("id is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

// ArtifactFindingBaselineSet 是 finding baseline 查询结果集合。
type ArtifactFindingBaselineSet struct {
	// Items：finding baseline 列表。
	Items []*ArtifactFindingBaseline `json:"items" description:"finding baseline 列表"`
}

// FindingBaselineSummary 是质量门禁评估里的 baseline 应用摘要（给页面展示，不重新计算）。
type FindingBaselineSummary struct {
	// Kind：类型。
	Kind EVIDENCE_KIND `json:"kind"`
	// BaselineId：应用的 finding baseline Id。
	BaselineId string `json:"baseline_id,omitempty"`
	// Owner：负责人。
	Owner string `json:"owner,omitempty"`
	// ExpiresAt：到期时间。
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Accepted：已接受为存量的 finding 数。
	Accepted int `json:"accepted"`
	// New：未接受的新增 finding 数。
	New int `json:"new"`
	// NewCritical：未接受的新增严重 finding 数。
	NewCritical int `json:"new_critical"`
	// NewHigh：未接受的新增高危 finding 数。
	NewHigh int `json:"new_high"`
	// OldestFirstSeenAt：本 baseline 条目中最早的首次发现时间。
	OldestFirstSeenAt *time.Time `json:"oldest_first_seen_at,omitempty" description:"本 baseline 条目中最早的首次发现时间"`
	// Warning：告警信息。
	Warning string `json:"warning,omitempty"`
}

// FindingBaselineDelta 表示一次 baseline 比较的结果；Accepted + New = 当前（可匹配）finding 总数。
type FindingBaselineDelta struct {
	// Applied：baseline 是否成功应用。
	Applied bool `json:"applied"`
	// Total：总数。
	Total int `json:"total"`
	// Accepted：已接受为存量的 finding 数。
	Accepted int `json:"accepted"`
	// New：未接受的新增 finding 数。
	New int `json:"new"`
	// NewCritical：未接受的新增严重 finding 数。
	NewCritical int `json:"new_critical"`
	// NewHigh：未接受的新增高危 finding 数。
	NewHigh int `json:"new_high"`
}

// NewFindingBaselineFromRequest 根据请求构造 finding baseline。
func NewFindingBaselineFromRequest(in *CreateFindingBaselineRequest, now time.Time) *ArtifactFindingBaseline {
	activeKey := findingBaselineActiveKey(in.Namespace, in.ServiceId, in.EnvironmentId, in.Kind)
	return &ArtifactFindingBaseline{
		Id:               uuid.NewString(),
		Namespace:        in.Namespace,
		ServiceId:        in.ServiceId,
		EnvironmentId:    in.EnvironmentId,
		Kind:             in.Kind,
		SourceArtifactId: in.SourceArtifactId,
		Owner:            in.Owner,
		Reason:           in.Reason,
		Ticket:           in.Ticket,
		ExpiresAt:        in.ExpiresAt,
		CreatedBy:        in.CreatedBy,
		CreateAt:         now,
		ActiveKey:        &activeKey,
	}
}

func findingBaselineActiveKey(namespace, serviceID, environmentID string, kind EVIDENCE_KIND) string {
	return sha256Hex(strings.Join([]string{namespace, serviceID, environmentID, string(kind)}, "|"))
}

// BuildFindingBaselineEntries 按 fingerprint + fingerprint_version + severity 聚合 accepted_count。
func BuildFindingBaselineEntries(findings []Finding) []FindingBaselineEntry {
	type key struct{ fp, ver, sev string }
	index := map[key]int{}
	entries := make([]FindingBaselineEntry, 0)
	for _, f := range findings {
		k := key{f.Fingerprint, f.FingerprintVersion, strings.ToUpper(strings.TrimSpace(f.Severity))}
		if i, ok := index[k]; ok {
			entries[i].AcceptedCount++
			continue
		}
		index[k] = len(entries)
		entries = append(entries, FindingBaselineEntry{
			Fingerprint:        f.Fingerprint,
			FingerprintVersion: f.FingerprintVersion,
			Severity:           strings.ToUpper(strings.TrimSpace(f.Severity)),
			AcceptedCount:      1,
			RuleId:             f.RuleId,
			Title:              f.Title,
			File:               f.File,
			Package:            f.Package,
			Module:             f.Module,
			InstalledVersion:   f.InstalledVersion,
			CveIds:             append([]string(nil), f.CveIds...),
		})
	}
	return entries
}

// CompareFindingsToBaseline 用 baseline 的 accepted_count 抵扣当前 findings。
// 只有 active baseline、fingerprint_version 与 severity 都一致的条目才能抵扣。
// 同一指纹多出来的数量（重复片段）和 severity 变化都算 new，避免隐藏新增风险。
func CompareFindingsToBaseline(findings []Finding, baseline *ArtifactFindingBaseline, now time.Time) FindingBaselineDelta {
	out := FindingBaselineDelta{Total: len(findings)}
	if !baseline.IsActive(now) {
		out.New = len(findings)
		for _, f := range findings {
			switch strings.ToUpper(strings.TrimSpace(f.Severity)) {
			case "CRITICAL":
				out.NewCritical++
			case "HIGH":
				out.NewHigh++
			}
		}
		return out
	}
	out.Applied = true

	type key struct{ fp, ver, sev string }
	accepted := map[key]int{}
	for _, e := range baseline.Entries {
		k := key{e.Fingerprint, e.FingerprintVersion, strings.ToUpper(strings.TrimSpace(e.Severity))}
		if e.AcceptedCount > 0 {
			accepted[k] += e.AcceptedCount
		}
	}
	for _, f := range findings {
		k := key{f.Fingerprint, f.FingerprintVersion, strings.ToUpper(strings.TrimSpace(f.Severity))}
		if accepted[k] > 0 {
			accepted[k]--
			out.Accepted++
			continue
		}
		out.New++
		switch k.sev {
		case "CRITICAL":
			out.NewCritical++
		case "HIGH":
			out.NewHigh++
		}
	}
	return out
}
