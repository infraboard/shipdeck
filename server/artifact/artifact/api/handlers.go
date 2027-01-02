package api

import (
	"strconv"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

// Catalog 返回制品字典。
func (h *ArtifactRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Catalog(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// QueryAnalytics 查询空间制品质量分析。
func (h *ArtifactRestfulApiHandler) QueryAnalytics(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryArtifactAnalyticsRequest{}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.QueryArtifactAnalytics(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

// Query 查询制品列表。
func (h *ArtifactRestfulApiHandler) Query(r *restful.Request, w *restful.Response) {
	req := artifact.NewQueryArtifactRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && req.Namespace == "" {
		req.Namespace = tk.CurrentNamespace()
	}
	if v := r.QueryParameter("deployable"); v != "" {
		b, _ := strconv.ParseBool(v)
		req.Deployable = &b
	}
	if v := r.QueryParameter("pinned"); v != "" {
		b, _ := strconv.ParseBool(v)
		req.Pinned = &b
	}
	set, err := h.svc.QueryArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ArtifactSet{Total: set.Total, Items: set.Items})
}

// Create 创建/补录制品。
func (h *ArtifactRestfulApiHandler) Create(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateArtifactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.CreateArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Register 幂等登记制品。
func (h *ArtifactRestfulApiHandler) Register(r *restful.Request, w *restful.Response) {
	req := &artifact.RegisterArtifactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		if ns := tk.CurrentNamespace(); ns != "" {
			req.Namespace = ns
		}
	}
	out, err := h.svc.RegisterArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Describe 读取制品详情。
func (h *ArtifactRestfulApiHandler) Describe(r *restful.Request, w *restful.Response) {
	req := artifact.NewDescribeArtifactRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Update 更新制品元数据。
func (h *ArtifactRestfulApiHandler) Update(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateArtifactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.UpdateArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Delete 删除制品。
func (h *ArtifactRestfulApiHandler) Delete(r *restful.Request, w *restful.Response) {
	req := &artifact.DeleteArtifactRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.DeleteArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Deprecate 将制品标为 deprecated。
func (h *ArtifactRestfulApiHandler) Deprecate(r *restful.Request, w *restful.Response) {
	req := &artifact.ChangeStatusRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.DeprecateArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Yank 将制品标为 yanked。
func (h *ArtifactRestfulApiHandler) Yank(r *restful.Request, w *restful.Response) {
	req := &artifact.ChangeStatusRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.YankArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// Pin 钉住或取消钉住制品。
func (h *ArtifactRestfulApiHandler) Pin(r *restful.Request, w *restful.Response) {
	req := &artifact.PinArtifactRequest{}
	_ = r.ReadEntity(req)
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.PinArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// GetRetention 读取环境制品清理策略。
func (h *ArtifactRestfulApiHandler) GetRetention(r *restful.Request, w *restful.Response) {
	req := &artifact.GetRetentionPolicyRequest{
		EnvironmentId: r.QueryParameter("environment_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetRetentionPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// UpdateRetention 保存环境制品清理策略。
func (h *ArtifactRestfulApiHandler) UpdateRetention(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateRetentionPolicyRequest{}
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
	out, err := h.svc.UpdateRetentionPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// RunGC 执行环境制品清理。
func (h *ArtifactRestfulApiHandler) RunGC(r *restful.Request, w *restful.Response) {
	req := &artifact.RunGCRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.RunGC(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// CheckIACApply 执行 IaC apply 前置预检。
func (h *ArtifactRestfulApiHandler) CheckIACApply(r *restful.Request, w *restful.Response) {
	req := &artifact.CheckIACApplyRequest{ArtifactId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CheckIACApply(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
