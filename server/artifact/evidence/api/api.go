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

type Service interface {
	ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error)
	CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error)
	GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error)
	OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error)
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
	QueryPluginManifests(ctx context.Context, in *artifact.QueryPluginManifestsRequest) (*artifact.PluginManifestSet, error)
	RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error)
}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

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
