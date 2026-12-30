package api

import (
	"fmt"
	"github.com/infraboard/shipdeck/server/flow/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *PolicyRestfulApiHandler) QueryPolicyBundles(r *restful.Request, w *restful.Response) {
	req := &policy.QueryPolicyBundlesRequest{}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	if limit := r.QueryParameter("limit"); limit != "" {
		var n int
		_, _ = fmt.Sscan(limit, &n)
		req.Limit = n
	}
	out, err := h.svc.QueryPolicyBundles(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *PolicyRestfulApiHandler) CreatePolicyBundle(r *restful.Request, w *restful.Response) {
	req := &policy.CreatePolicyBundleRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.CreatedBy = tk.UserName
	}
	out, err := h.svc.CreatePolicyBundle(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *PolicyRestfulApiHandler) ActivatePolicyBundle(r *restful.Request, w *restful.Response) {
	req := &policy.ActivatePolicyBundleRequest{Id: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.ActivatePolicyBundle(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *PolicyRestfulApiHandler) EvaluatePolicy(r *restful.Request, w *restful.Response) {
	req := &policy.EvaluatePolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.EvaluatePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *PolicyRestfulApiHandler) QueryPolicyDecisions(r *restful.Request, w *restful.Response) {
	req := &policy.QueryPolicyDecisionsRequest{Action: r.QueryParameter("action")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	if limit := r.QueryParameter("limit"); limit != "" {
		var n int
		_, _ = fmt.Sscan(limit, &n)
		req.Limit = n
	}
	out, err := h.svc.QueryPolicyDecisions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
