package api

import (
	"context"

	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// Service 是 policy HTTP 层依赖的领域能力集合。
type Service interface {
	// ListQualityProfiles 列出系统质量门禁档位。
	ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error)
	// GetQualityProfile 按服务关键级读取质量档位。
	GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error)
	// UpdateQualityProfile 更新质量档位阈值。
	UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error)
	// GetQualityEnvSettings 读取环境质量门禁设置；未配置时返回默认值。
	GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	// UpdateQualityEnvSettings 创建或更新环境质量门禁设置。
	UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	// DescribeSpaceQualityPolicy 读取空间 quality policy 及合并后的生效视图。
	DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error)
	// UpsertSpaceQualityPolicy 创建或更新空间 quality policy。
	UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error)
	// EvaluateQuality 计算单个 artifact 的质量门禁评估结果。
	EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error)
	// BatchEvaluateQuality 批量评估多个 artifact 的质量门禁。
	BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error)
	// ListQualityWaivers 查询当前空间的质量门禁 waiver。
	ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error)
	// CreateQualityWaiver 为质量门禁失败项创建 pending 的有时限 waiver。
	CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	// ApproveQualityWaiver 审批 waiver，使 active waiver 生效。
	ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	// RevokeQualityWaiver 撤销 waiver。
	RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
}

// Handler 是该领域的 HTTP 适配器，只做请求解析、调用 Service 和响应转换。
type Handler struct{ svc Service }

// NewHandler 构造该领域的 HTTP handler。
func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

// ListQualityProfiles 列出系统质量门禁档位。
func (h *Handler) ListQualityProfiles(r *restful.Request, w *restful.Response) {
	items, err := h.svc.ListQualityProfiles(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &policy.QualityProfileSet{Items: items})
}

// GetQualityProfile 按服务关键级读取质量档位。
func (h *Handler) GetQualityProfile(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetQualityProfile(r.Request.Context(), r.PathParameter("criticality"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// UpdateQualityProfile 更新质量档位阈值。
func (h *Handler) UpdateQualityProfile(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateQualityProfileRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Criticality = r.PathParameter("criticality")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.UpdateQualityProfile(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// GetQualityEnvSettings 读取环境质量门禁设置；未配置时返回默认值。
func (h *Handler) GetQualityEnvSettings(r *restful.Request, w *restful.Response) {
	req := &artifact.GetQualityEnvSettingsRequest{
		EnvironmentId: r.QueryParameter("environment_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetQualityEnvSettings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// UpdateQualityEnvSettings 创建或更新环境质量门禁设置。
func (h *Handler) UpdateQualityEnvSettings(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateQualityEnvSettingsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.UpdateQualityEnvSettings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// DescribeSpaceQualityPolicy 读取空间 quality policy 及合并后的生效视图。
func (h *Handler) DescribeSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	out, err := h.svc.DescribeSpaceQualityPolicy(r.Request.Context(), r.QueryParameter("namespace"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// UpsertSpaceQualityPolicy 创建或更新空间 quality policy。
func (h *Handler) UpsertSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	req := &artifact.UpsertSpaceQualityPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.UpsertSpaceQualityPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// EvaluateQuality 计算单个 artifact 的质量门禁评估结果。
func (h *Handler) EvaluateQuality(r *restful.Request, w *restful.Response) {
	req := &artifact.EvaluateQualityRequest{}
	_ = r.ReadEntity(req)
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.EvaluateQuality(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// EvaluateQualityGet 处理“获取制品质量门禁评估（即时计算）”的 HTTP 请求。
func (h *Handler) EvaluateQualityGet(r *restful.Request, w *restful.Response) {
	req := &artifact.EvaluateQualityRequest{
		ArtifactId:    r.PathParameter("id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		Criticality:   r.QueryParameter("criticality"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.EvaluateQuality(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// BatchEvaluateQuality 批量评估多个 artifact 的质量门禁。
func (h *Handler) BatchEvaluateQuality(r *restful.Request, w *restful.Response) {
	req := &artifact.BatchEvaluateQualityRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.BatchEvaluateQuality(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// ListQualityWaivers 查询当前空间的质量门禁 waiver。
func (h *Handler) ListQualityWaivers(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryArtifactQualityWaiversRequest{
		ServiceId:     r.QueryParameter("service_id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		Kind:          artifact.EVIDENCE_KIND(r.QueryParameter("kind")),
	}
	if v := r.QueryParameter("active_only"); v != "" {
		activeOnly, err := strconv.ParseBool(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.ActiveOnly = activeOnly
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ListQualityWaivers(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// CreateQualityWaiver 为质量门禁失败项创建 pending 的有时限 waiver。
func (h *Handler) CreateQualityWaiver(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateArtifactQualityWaiverRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.CreatedBy = tk.UserName
	}
	out, err := h.svc.CreateQualityWaiver(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// ApproveQualityWaiver 审批 waiver，使 active waiver 生效。
func (h *Handler) ApproveQualityWaiver(r *restful.Request, w *restful.Response) {
	req := &artifact.ApproveArtifactQualityWaiverRequest{Id: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.ApprovedBy = tk.UserName
	}
	out, err := h.svc.ApproveQualityWaiver(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// RevokeQualityWaiver 撤销 waiver。
func (h *Handler) RevokeQualityWaiver(r *restful.Request, w *restful.Response) {
	req := &artifact.RevokeArtifactQualityWaiverRequest{Id: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.RevokedBy = tk.UserName
	}
	out, err := h.svc.RevokeQualityWaiver(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
