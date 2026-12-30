package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *NamespaceRestfulApiHandler) QueryWorkloadIdentityBindings(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.saSvc.QueryWorkloadIdentityBindings(r.Request.Context(), &serviceaccount.QueryWorkloadIdentityBindingsRequest{Namespace: ns.Code, ServiceAccountId: saID})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *NamespaceRestfulApiHandler) CreateWorkloadIdentityBinding(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.CreateWorkloadIdentityBindingRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid body: %s", err))
		return
	}
	req.Namespace = ns.Code
	req.ServiceAccountId = saID
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreatedBy = tk.UserName
	}
	out, err := h.saSvc.CreateWorkloadIdentityBinding(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *NamespaceRestfulApiHandler) DeleteWorkloadIdentityBinding(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.DeleteWorkloadIdentityBindingRequest{Id: r.PathParameter("binding_id"), Namespace: ns.Code, ServiceAccountId: saID}
	if err := h.saSvc.DeleteWorkloadIdentityBinding(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]any{"deleted": true})
}
