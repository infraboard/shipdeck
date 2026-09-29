package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/domain"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DomainRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, domain.DefaultDomainCatalog())
}

func (h *DomainRestfulApiHandler) QueryZones(r *restful.Request, w *restful.Response) {
	req := domain.NewQueryZoneRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	set, err := h.svc.QueryZones(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ZoneSet{Total: set.Total, Items: set.Items})
}

func (h *DomainRestfulApiHandler) DescribeZone(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeZone(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DomainRestfulApiHandler) CreateZone(r *restful.Request, w *restful.Response) {
	req := &domain.CreateZoneRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CreateZone(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DomainRestfulApiHandler) DeleteZone(r *restful.Request, w *restful.Response) {
	operator := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		operator = tk.UserName
	}
	ins, err := h.svc.DeleteZone(r.Request.Context(), r.PathParameter("id"), operator)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DomainRestfulApiHandler) SyncZone(r *restful.Request, w *restful.Response) {
	req := &domain.SyncZoneRequest{}
	_ = r.ReadEntity(req)
	req.ZoneId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.SyncBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SyncZone(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DomainRestfulApiHandler) ApplyZoneSync(r *restful.Request, w *restful.Response) {
	req := &domain.ApplyZoneSyncRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && req.SyncBy == "" {
		req.SyncBy = tk.UserName
	}
	out, err := h.svc.ApplyZoneSync(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DomainRestfulApiHandler) QueryRecords(r *restful.Request, w *restful.Response) {
	req := domain.NewQueryRecordRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	set, err := h.svc.QueryRecords(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &RecordSet{Total: set.Total, Items: set.Items})
}

func (h *DomainRestfulApiHandler) DescribeRecord(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.DescribeRecord(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DomainRestfulApiHandler) ResolveHostname(r *restful.Request, w *restful.Response) {
	req := &domain.ResolveHostnameRequest{Host: r.QueryParameter("host")}
	out, err := h.svc.ResolveHostname(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DomainRestfulApiHandler) CheckGatewayHosts(r *restful.Request, w *restful.Response) {
	req := &domain.CheckGatewayHostsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.CheckGatewayHosts(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DomainRestfulApiHandler) QueryBindings(r *restful.Request, w *restful.Response) {
	req := domain.NewQueryBindingRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	set, err := h.svc.QueryBindings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &BindingSet{Total: set.Total, Items: set.Items})
}

func (h *DomainRestfulApiHandler) BindHostname(r *restful.Request, w *restful.Response) {
	req := &domain.BindHostnameRequest{}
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
	ins, err := h.svc.BindHostname(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DomainRestfulApiHandler) UnbindHostname(r *restful.Request, w *restful.Response) {
	ins, err := h.svc.UnbindHostname(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
