package api

import (
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *GatewayRestfulApiHandler) SyncAdmitRule(r *restful.Request, w *restful.Response) {
	out, err := h.svc.SyncAdmitRule(r.Request.Context(), r.PathParameter("id"), r.PathParameter("rule_id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) DescribeAdmitRule(r *restful.Request, w *restful.Response) {
	view, err := h.svc.DescribeAdmitRule(r.Request.Context(), r.PathParameter("id"), r.PathParameter("rule_id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, view)
}

func (h *GatewayRestfulApiHandler) DescribeAdmit(r *restful.Request, w *restful.Response) {
	view, err := h.svc.DescribeAdmit(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, view)
}

func (h *GatewayRestfulApiHandler) SaveAdmitMode(r *restful.Request, w *restful.Response) {
	req := &gateway.SaveAdmitModeRequest{}
	if err := binding.JSON.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.GatewayId = r.PathParameter("id")
	req.Namespace = viewerNS(r)
	cfg, err := h.svc.SaveAdmitMode(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, cfg)
}

func (h *GatewayRestfulApiHandler) SyncAdmit(r *restful.Request, w *restful.Response) {
	out, err := h.svc.SyncAdmit(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) PullAdmitSnapshot(r *restful.Request, w *restful.Response) {
	out, err := h.svc.PullAdmitSnapshot(r.Request.Context(), r.PathParameter("id"), viewerNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *GatewayRestfulApiHandler) AckAdmit(r *restful.Request, w *restful.Response) {
	req := &gateway.AdmitAckRequest{}
	if err := binding.JSON.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.GatewayId = r.PathParameter("id")
	req.Namespace = viewerNS(r)
	out, err := h.svc.AckAdmit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
