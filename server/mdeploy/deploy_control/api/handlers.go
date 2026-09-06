package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/token"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeployControlRestfulApiHandler) Evaluate(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.EvaluateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	ins, err := h.svc.Evaluate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) QueryDeployPolicy(r *restful.Request, w *restful.Response) {
	req := deploycontrol.NewQueryDeployPolicyRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	set, err := h.svc.QueryDeployPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &DeployPolicySet{Total: set.Total, Items: set.Items})
}

func (h *DeployControlRestfulApiHandler) DescribeEffectivePolicy(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.DescribeEffectivePolicyRequest{}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeEffectivePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) DescribeDeployPolicy(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeDeployPolicy(r.Request.Context(), &deploycontrol.DescribeDeployPolicyRequest{
		PolicyId: r.PathParameter("id"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) EnsureDeployPolicy(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.EnsureDeployPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
	}
	ins, err := h.svc.EnsureDeployPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) UpdateDeployPolicy(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.UpdateDeployPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.PolicyId = r.PathParameter("id")
	ins, err := h.svc.UpdateDeployPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) DeleteDeployPolicy(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DeleteDeployPolicy(r.Request.Context(), &deploycontrol.DeleteDeployPolicyRequest{
		PolicyId: r.PathParameter("id"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) QueryDeployWindow(r *restful.Request, w *restful.Response) {
	req := deploycontrol.NewQueryDeployWindowRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	set, err := h.svc.QueryDeployWindow(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &DeployWindowSet{Total: set.Total, Items: set.Items})
}

func (h *DeployControlRestfulApiHandler) DescribeDeployWindow(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeDeployWindow(r.Request.Context(), &deploycontrol.DescribeDeployWindowRequest{
		WindowId: r.PathParameter("id"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) CreateDeployWindow(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.CreateDeployWindowRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
	}
	ins, err := h.svc.CreateDeployWindow(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) UpdateDeployWindow(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.UpdateDeployWindowRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.WindowId = r.PathParameter("id")
	ins, err := h.svc.UpdateDeployWindow(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) DeleteDeployWindow(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DeleteDeployWindow(r.Request.Context(), &deploycontrol.DeleteDeployWindowRequest{
		WindowId: r.PathParameter("id"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) QueryBreakglassEvents(r *restful.Request, w *restful.Response) {
	req := deploycontrol.NewQueryBreakglassEventsRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	// 全局治理视图：不强制当前业务空间；仅当查询参数显式传 namespace 时过滤
	set, err := h.svc.QueryBreakglassEvents(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &BreakglassEventSet{Total: set.Total, Items: set.Items})
}

func (h *DeployControlRestfulApiHandler) DescribeBreakglassEvent(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeBreakglassEvent(r.Request.Context(), &deploycontrol.DescribeBreakglassEventRequest{
		EventId: r.PathParameter("id"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployControlRestfulApiHandler) ReviewBreakglassEvent(r *restful.Request, w *restful.Response) {
	req := &deploycontrol.ReviewBreakglassEventRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.EventId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Reviewer = tk.UserName
	}
	ins, err := h.svc.ReviewBreakglassEvent(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
