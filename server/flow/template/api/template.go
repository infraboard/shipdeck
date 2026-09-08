package api

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func namespaceFromToken(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *TemplateRestfulApiHandler) QueryCatalogOptions(r *restful.Request, w *restful.Response) {
	set, err := h.svc.QueryTemplateCatalogOptions(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *TemplateRestfulApiHandler) QueryTemplate(r *restful.Request, w *restful.Response) {
	req := template.NewQueryTemplateRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	set, err := h.svc.QueryTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &TemplateSet{Total: set.Total, Items: set.Items})
}

func (h *TemplateRestfulApiHandler) DescribeTemplate(r *restful.Request, w *restful.Response) {
	req := template.NewDescribeTemplateRequest(r.PathParameter("id"))
	// 允许显式 source_namespace=system 读平台货架（只读）；默认仍用当前 token 空间
	if sn := strings.TrimSpace(r.QueryParameter("source_namespace")); sn != "" {
		req.Namespace = sn
	} else {
		req.Namespace = namespaceFromToken(r)
	}
	ins, err := h.svc.DescribeTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TemplateRestfulApiHandler) CreateTemplate(r *restful.Request, w *restful.Response) {
	req := &template.CreateTemplateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Creator = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.CreateTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TemplateRestfulApiHandler) ForkTemplate(r *restful.Request, w *restful.Response) {
	req := &template.ForkTemplateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Creator = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.ForkTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TemplateRestfulApiHandler) SyncForkFromSource(r *restful.Request, w *restful.Response) {
	req := &template.SyncForkFromSourceRequest{}
	_ = r.ReadEntity(req)
	if req == nil {
		req = &template.SyncForkFromSourceRequest{}
	}
	req.Id = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Creator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	diff, err := h.svc.SyncForkFromSource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, diff)
}

func (h *TemplateRestfulApiHandler) UpdateTemplate(r *restful.Request, w *restful.Response) {
	req := &template.UpdateTemplateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	ins, err := h.svc.UpdateTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TemplateRestfulApiHandler) DeleteTemplate(r *restful.Request, w *restful.Response) {
	req := &template.DeleteTemplateRequest{
		Id:        r.PathParameter("id"),
		Namespace: namespaceFromToken(r),
	}
	if err := h.svc.DeleteTemplate(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}
