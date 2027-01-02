package artifact

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
)

// CreateEvidenceUploadURLRequest Agent 申请报告上传预签名。
// environment_id = 制品/证据所属环境（非 Agent env_name）。
type CreateEvidenceUploadURLRequest struct {
	// EnvironmentID：制品所属环境 Id。
	EnvironmentID string `json:"environment_id" validate:"required" description:"制品所属环境 Id"`
	// Namespace：空间 code（写入 key 布局）。
	Namespace string `json:"namespace" description:"空间 code（写入 key 布局）"`
	// Kind：证据类型。
	Kind EVIDENCE_KIND `json:"kind" validate:"required" description:"证据类型"`
	// Digest：制品 digest。
	Digest string `json:"digest" description:"制品 digest"`
	// BuildId：构建 Id。
	BuildId string `json:"build_id" description:"构建 Id"`
	// PipelineTaskId：流水线任务 Id。
	PipelineTaskId string `json:"pipeline_task_id" description:"流水线任务 Id"`
	// Filename：对象文件名。
	Filename string `json:"filename" validate:"required" description:"对象文件名"`
	// ContentType：Content-Type。
	ContentType string `json:"content_type" description:"Content-Type"`
	// ContentLength：预期字节数，用于配额校验。
	ContentLength int64 `json:"content_length" description:"预期字节数，用于配额校验"`
	// FacilityRef：可选钉死 object_storage 设施 Id。
	FacilityRef string `json:"facility_ref" description:"可选钉死 object_storage 设施 Id"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *CreateEvidenceUploadURLRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentID = strings.TrimSpace(r.EnvironmentID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Kind = EVIDENCE_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	r.Digest = strings.TrimSpace(r.Digest)
	r.BuildId = strings.TrimSpace(r.BuildId)
	r.PipelineTaskId = strings.TrimSpace(r.PipelineTaskId)
	r.Filename = path.Base(strings.TrimSpace(r.Filename))
	r.ContentType = strings.TrimSpace(r.ContentType)
	r.FacilityRef = strings.TrimSpace(r.FacilityRef)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *CreateEvidenceUploadURLRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !ValidEvidenceKind(string(r.Kind)) {
		return exception.NewBadRequest("invalid evidence kind: %s", r.Kind)
	}
	if r.Digest == "" && r.BuildId == "" {
		return exception.NewBadRequest("digest or build_id is required")
	}
	if r.Filename == "" || r.Filename == "." || r.Filename == "/" {
		return exception.NewBadRequest("filename is required")
	}
	return nil
}

// CreateEvidenceUploadURLResponse 预签名上传结果。
type CreateEvidenceUploadURLResponse struct {
	// RawRef：稳定引用 osf://...
	RawRef string `json:"raw_ref" description:"稳定引用 osf://..."`
	// UploadURL：预签名 PUT URL。
	UploadURL string `json:"upload_url" description:"预签名 PUT URL"`
	// Headers：PUT 须携带的头。
	Headers map[string]string `json:"headers,omitempty" description:"PUT 须携带的头"`
	// ExpiresAt：签名过期时间。
	ExpiresAt time.Time `json:"expires_at" description:"签名过期时间"`
	// Bucket：桶名。
	Bucket string `json:"bucket" description:"桶名"`
	// ObjectKey：对象 key。
	ObjectKey string `json:"object_key" description:"对象 key"`
	// FacilityID：设施 Id。
	FacilityID string `json:"facility_id" description:"设施 Id"`
}

// GetEvidenceReportURLRequest 人端获取短时报告 URL。
type GetEvidenceReportURLRequest struct {
	// EvidenceID：证据 Id。
	EvidenceID string `json:"evidence_id" validate:"required" description:"证据 Id"`
	// Namespace：空间（权限上下文）。
	Namespace string `json:"namespace" description:"空间（权限上下文）"`
	// Mode：redirect|proxy 偏好，默认 proxy 语义由 HTTP 路径区分。
	Mode string `json:"mode" description:"redirect|proxy 偏好，默认 proxy 语义由 HTTP 路径区分"`
	// Name：报告稳定键；空则打开主报告。
	Name string `json:"name" description:"报告稳定键；空则打开主报告"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *GetEvidenceReportURLRequest) Normalize() {
	if r == nil {
		return
	}
	r.EvidenceID = strings.TrimSpace(r.EvidenceID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Mode = strings.ToLower(strings.TrimSpace(r.Mode))
	r.Name = strings.ToLower(strings.TrimSpace(r.Name))
}

// Validate 校验 t 的必填字段和业务约束。
func (r *GetEvidenceReportURLRequest) Validate() error {
	if r == nil || r.EvidenceID == "" {
		return exception.NewBadRequest("evidence_id is required")
	}
	return nil
}

// EvidenceReportURLResponse 短时访问信息。
type EvidenceReportURLResponse struct {
	// URL：短时预签名 GET 或平台路径。
	URL string `json:"url" description:"短时预签名 GET 或平台路径"`
	// ExpiresAt：到期时间。
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	// RawRef：证据报告对象引用。
	RawRef string `json:"raw_ref,omitempty"`
	// Mode：presign|stable_path。
	Mode string `json:"mode" description:"presign|stable_path"`
}

// BuildReportObjectKey 按设计 §3.1 生成对象 key。
func BuildReportObjectKey(ns, environmentID, digestOrBuild, kind, pipelineTaskID, filename string) string {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		ns = "_"
	}
	scope := strings.TrimSpace(digestOrBuild)
	if scope == "" {
		scope = "_"
	}
	// digest 含冒号时替换，避免部分存储对 key 敏感
	scope = strings.ReplaceAll(scope, ":", "_")
	kind = strings.TrimSpace(kind)
	task := strings.TrimSpace(pipelineTaskID)
	if task == "" {
		task = uuid.NewString()
	}
	filename = path.Base(strings.TrimSpace(filename))
	return fmt.Sprintf("reports/%s/%s/%s/%s/%s/%s",
		ns, strings.TrimSpace(environmentID), scope, kind, task, filename)
}
