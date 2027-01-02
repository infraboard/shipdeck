package api

import (
	"context"

	"io"
	"net/http"
	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// Service 是 evidence HTTP 层依赖的领域能力集合。
type Service interface {
	// ReportEvidence 幂等上报并存储一类制品证据。
	ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error)
	// CreateEvidenceUploadURL 为证据报告对象生成上传预签名 URL。
	CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error)
	// GetEvidenceReportURL 返回证据报告的短时读取 URL。
	GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error)
	// OpenEvidenceReportNamed 按报告名打开证据报告的对象流。
	OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error)
	// ListArtifactEvidence 通过 Evidence 子域读取 artifact 证据聚合。
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
	// QueryPluginManifests 按插件名、schema 等条件查询 manifest。
	QueryPluginManifests(ctx context.Context, in *artifact.QueryPluginManifestsRequest) (*artifact.PluginManifestSet, error)
	// RegisterPluginManifest 创建或更新插件 evidence 的 manifest 契约。
	RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error)
}

// Handler 是该领域的 HTTP 适配器，只做请求解析、调用 Service 和响应转换。
type Handler struct{ svc Service }

// NewHandler 构造该领域的 HTTP handler。
func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

// ReportEvidence 幂等上报并存储一类制品证据。
func (h *Handler) ReportEvidence(r *restful.Request, w *restful.Response) {
	kind := artifact.EVIDENCE_KIND(r.PathParameter("kind"))
	req := &artifact.ReportEvidenceRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Kind = kind
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		// 强制使用 token 当前空间，禁止 body 伪造 namespace
		if ns := tk.CurrentNamespace(); ns != "" {
			req.Namespace = ns
		}
	}
	out, err := h.svc.ReportEvidence(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// CreateEvidenceUploadURL 为证据报告对象生成上传预签名 URL。
func (h *Handler) CreateEvidenceUploadURL(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateEvidenceUploadURLRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if ns := tk.CurrentNamespace(); ns != "" && req.Namespace == "" {
			req.Namespace = ns
		}
	}
	out, err := h.svc.CreateEvidenceUploadURL(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// GetEvidenceReportURL 返回证据报告的短时读取 URL。
func (h *Handler) GetEvidenceReportURL(r *restful.Request, w *restful.Response) {
	req := &artifact.GetEvidenceReportURLRequest{
		EvidenceID: r.PathParameter("evidence_id"),
		Name:       r.QueryParameter("name"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetEvidenceReportURL(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// GetEvidenceReport 处理“打开证据报告（控制面反代）”的 HTTP 请求。
func (h *Handler) GetEvidenceReport(r *restful.Request, w *restful.Response) {
	evidenceID := r.PathParameter("evidence_id")
	name := r.QueryParameter("name")
	redirect := r.QueryParameter("redirect") == "1" || r.QueryParameter("redirect") == "true"
	if redirect {
		out, err := h.svc.GetEvidenceReportURL(r.Request.Context(), &artifact.GetEvidenceReportURLRequest{
			EvidenceID: evidenceID,
			Name:       name,
		})
		if err != nil {
			response.Failed(w, err)
			return
		}
		http.Redirect(w.ResponseWriter, r.Request, out.URL, http.StatusFound)
		return
	}
	body, contentType, contentLength, _, err := h.svc.OpenEvidenceReportNamed(r.Request.Context(), evidenceID, name)
	if err != nil {
		response.Failed(w, err)
		return
	}
	defer body.Close()
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data: https: http:; script-src 'none'")
	if contentLength > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	}
	if _, err := io.Copy(w.ResponseWriter, body); err != nil {
		return
	}
}

// ListEvidence 处理“制品证据聚合”的 HTTP 请求。
func (h *Handler) ListEvidence(r *restful.Request, w *restful.Response) {
	req := &artifact.ListArtifactEvidenceRequest{
		ArtifactId: r.PathParameter("id"),
		History:    r.QueryParameter("history") == "true" || r.QueryParameter("history") == "1",
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ListArtifactEvidence(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// QueryPluginManifests 按插件名、schema 等条件查询 manifest。
func (h *Handler) QueryPluginManifests(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryPluginManifestsRequest{
		PluginName: r.QueryParameter("plugin_name"),
		Schema:     r.QueryParameter("schema"),
	}
	if v := r.QueryParameter("enabled"); v != "" {
		enabled, err := strconv.ParseBool(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.Enabled = &enabled
	}
	if v := r.QueryParameter("limit"); v != "" {
		limit, err := strconv.Atoi(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.Limit = limit
	}
	out, err := h.svc.QueryPluginManifests(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// RegisterPluginManifest 创建或更新插件 evidence 的 manifest 契约。
func (h *Handler) RegisterPluginManifest(r *restful.Request, w *restful.Response) {
	req := &artifact.RegisterPluginManifestRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreatedBy = tk.UserName
	}
	out, err := h.svc.RegisterPluginManifest(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
