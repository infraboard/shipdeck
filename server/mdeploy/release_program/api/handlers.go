package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/token"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ReleaseProgramRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	namespace := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetCatalog(r.Request.Context(), namespace)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) QueryLinkTemplate(r *restful.Request, w *restful.Response) {
	req := releaseprogram.NewQueryLinkTemplateRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryLinkTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &LinkTemplateSet{Total: set.Total, Items: set.Items})
}

func (h *ReleaseProgramRestfulApiHandler) CreateLinkTemplate(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.CreateLinkTemplateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CreateLinkTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) DescribeLinkTemplate(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.DescribeLinkTemplateRequest{LinkTemplateId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeLinkTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) UpdateLinkTemplate(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.UpdateLinkTemplateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.UpdateLinkTemplate(r.Request.Context(), r.PathParameter("id"), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) DeleteLinkTemplate(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.DeleteLinkTemplateRequest{LinkTemplateId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	if err := h.svc.DeleteLinkTemplate(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, nil)
}

func (h *ReleaseProgramRestfulApiHandler) QueryReleaseProgram(r *restful.Request, w *restful.Response) {
	req := releaseprogram.NewQueryReleaseProgramRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryReleaseProgram(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ReleaseProgramSet{Total: set.Total, Items: set.Items})
}

func (h *ReleaseProgramRestfulApiHandler) DescribeReleaseProgram(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.DescribeReleaseProgramRequest{ReleaseProgramId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeReleaseProgram(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) CreateReleaseProgram(r *restful.Request, w *restful.Response) {
	req := releaseprogram.NewCreateReleaseProgramRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CreateReleaseProgram(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) CompleteReleaseProgram(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.CompleteReleaseProgramRequest{ReleaseProgramId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseProgramId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CompleteReleaseProgram(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) CancelReleaseProgram(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.CancelReleaseProgramRequest{ReleaseProgramId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseProgramId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CancelReleaseProgram(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) UpdateDyePolicy(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.UpdateDyePolicyRequest{ReleaseProgramId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseProgramId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.UpdateDyePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseProgramRestfulApiHandler) SyncEntryGateway(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.SyncEntryGatewayRequest{ReleaseProgramId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseProgramId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SyncEntryGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func programNS(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *ReleaseProgramRestfulApiHandler) DescribeAdmit(r *restful.Request, w *restful.Response) {
	form, err := h.svc.DescribeAdmit(r.Request.Context(), r.PathParameter("id"), programNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, form)
}

func (h *ReleaseProgramRestfulApiHandler) SaveAdmit(r *restful.Request, w *restful.Response) {
	req := &releaseprogram.SaveAdmitRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseProgramId = r.PathParameter("id")
	req.Namespace = programNS(r)
	form, err := h.svc.SaveAdmit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, form)
}

func (h *ReleaseProgramRestfulApiHandler) MarkDeleteAdmit(r *restful.Request, w *restful.Response) {
	form, err := h.svc.MarkDeleteAdmit(r.Request.Context(), r.PathParameter("id"), programNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, form)
}

func (h *ReleaseProgramRestfulApiHandler) SyncAdmit(r *restful.Request, w *restful.Response) {
	out, err := h.svc.SyncAdmit(r.Request.Context(), r.PathParameter("id"), programNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
