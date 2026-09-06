package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *FacilityRestfulApiHandler) GetFacilityCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, facility.DefaultFacilityCatalog())
}

func (h *FacilityRestfulApiHandler) QueryFacility(r *restful.Request, w *restful.Response) {
	req := facility.NewQueryFacilityRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryFacility(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &FacilitySet{Total: set.Total, Items: set.Items})
}

func (h *FacilityRestfulApiHandler) DescribeFacility(r *restful.Request, w *restful.Response) {
	req := facility.NewDescribeFacilityRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeFacility(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *FacilityRestfulApiHandler) CreateFacility(r *restful.Request, w *restful.Response) {
	req := facility.NewCreateFacilityRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CreateFacility(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *FacilityRestfulApiHandler) UpdateFacility(r *restful.Request, w *restful.Response) {
	req := facility.NewUpdateFacilityRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.FacilityId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.UpdateFacility(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *FacilityRestfulApiHandler) DeleteFacility(r *restful.Request, w *restful.Response) {
	req := facility.NewDeleteFacilityRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DeleteFacility(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
