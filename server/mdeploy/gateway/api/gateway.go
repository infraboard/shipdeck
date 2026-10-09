package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func viewerNS(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *GatewayRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, gateway.DefaultGatewayCatalog())
}

func (h *GatewayRestfulApiHandler) QueryGateway(r *restful.Request, w *restful.Response) {
	req := gateway.NewQueryGatewayRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &GatewaySet{Total: set.Total, Items: set.Items})
}

func (h *GatewayRestfulApiHandler) DescribeGateway(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeGateway(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *GatewayRestfulApiHandler) CreateGateway(r *restful.Request, w *restful.Response) {
	req := &gateway.CreateGatewayRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CreateGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *GatewayRestfulApiHandler) UpdateGateway(r *restful.Request, w *restful.Response) {
	req := &gateway.UpdateGatewayRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.FacilityId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.UpdateGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *GatewayRestfulApiHandler) DeleteGateway(r *restful.Request, w *restful.Response) {
	operator := ""
	ns := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		operator = tk.UserName
		ns = tk.CurrentNamespace()
	}
	ins, err := h.svc.DeleteGateway(r.Request.Context(), r.PathParameter("id"), operator, ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *GatewayRestfulApiHandler) ProbeGateway(r *restful.Request, w *restful.Response) {
	req := &gateway.ProbeGatewayRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.ProbeGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) ReconcileDataPlane(r *restful.Request, w *restful.Response) {
	req := &gateway.DataPlaneReconcileRequest{}
	if err := r.ReadEntity(req); err != nil {
		// body 可空（默认对账全部泳道）⇒ 空体不算错误 ✓。
		req = &gateway.DataPlaneReconcileRequest{}
	}
	req.FacilityId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.ReconcileDataPlane(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) PruneOrphans(r *restful.Request, w *restful.Response) {
	req := &gateway.PruneOrphansRequest{}
	if err := r.ReadEntity(req); err != nil {
		// body 可空（默认 dry_run=true 对账全部泳道）⇒ 空体不算错误 ✓。
		req = &gateway.PruneOrphansRequest{}
	}
	req.FacilityId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.PruneOrphans(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) ProbeGatewayByID(r *restful.Request, w *restful.Response) {
	req := &gateway.ProbeGatewayRequest{
		FacilityId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.ProbeGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) ListRoutes(r *restful.Request, w *restful.Response) {
	items, probe, err := h.svc.ListRoutes(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	ptrs := make([]*gateway.GatewayRoute, 0, len(items))
	for i := range items {
		ptrs = append(ptrs, &items[i])
	}
	response.Success(w, &GatewayRouteSet{Items: ptrs, Probe: probe})
}

func (h *GatewayRestfulApiHandler) ListUpstreams(r *restful.Request, w *restful.Response) {
	items, probe, err := h.svc.ListUpstreams(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	ptrs := make([]*gateway.GatewayUpstream, 0, len(items))
	for i := range items {
		ptrs = append(ptrs, &items[i])
	}
	response.Success(w, &GatewayUpstreamSet{Items: ptrs, Probe: probe})
}

func (h *GatewayRestfulApiHandler) DescribeGatewayUsage(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeGatewayUsage(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *GatewayRestfulApiHandler) ListBindings(r *restful.Request, w *restful.Response) {
	items, err := h.svc.ListBindings(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	ptrs := make([]*gateway.GatewayBinding, 0, len(items))
	for i := range items {
		ptrs = append(ptrs, &items[i])
	}
	response.Success(w, &GatewayBindingSet{Items: ptrs})
}

func (h *GatewayRestfulApiHandler) GetMetrics(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetMetrics(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
