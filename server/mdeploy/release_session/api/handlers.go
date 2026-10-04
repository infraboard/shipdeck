package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ReleaseSessionRestfulApiHandler) GetReleaseSessionCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, releasesession.DefaultReleaseSessionCatalog())
}

func (h *ReleaseSessionRestfulApiHandler) QueryReleaseSession(r *restful.Request, w *restful.Response) {
	req := releasesession.NewQueryReleaseSessionRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ReleaseSessionSet{Total: set.Total, Items: set.Items})
}

func (h *ReleaseSessionRestfulApiHandler) DescribeReleaseSession(r *restful.Request, w *restful.Response) {
	req := &releasesession.DescribeReleaseSessionRequest{ReleaseSessionId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ReleaseSessionRestfulApiHandler) CreateReleaseSession(r *restful.Request, w *restful.Response) {
	req := releasesession.NewCreateReleaseSessionRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CreateReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ReleaseSessionRestfulApiHandler) InjectPreview(r *restful.Request, w *restful.Response) {
	req := &discovery.InjectPreviewRequest{
		ReleaseSessionId: r.PathParameter("id"),
		DeployUnitId:     r.QueryParameter("deploy_unit_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.discoverySvc.PreviewInject(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseSessionRestfulApiHandler) ExecuteSessionAction(r *restful.Request, w *restful.Response) {
	req := &releasesession.ExecuteSessionActionRequest{ReleaseSessionId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseSessionId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ExecuteSessionAction(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ReleaseSessionRestfulApiHandler) CompleteReleaseSession(r *restful.Request, w *restful.Response) {
	req := &releasesession.CompleteReleaseSessionRequest{ReleaseSessionId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseSessionId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CompleteReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ReleaseSessionRestfulApiHandler) CancelReleaseSession(r *restful.Request, w *restful.Response) {
	req := &releasesession.CancelReleaseSessionRequest{ReleaseSessionId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseSessionId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CancelReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ReleaseSessionRestfulApiHandler) FailReleaseSession(r *restful.Request, w *restful.Response) {
	req := &releasesession.FailReleaseSessionRequest{ReleaseSessionId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseSessionId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.FailReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ReleaseSessionRestfulApiHandler) RollbackReleaseSession(r *restful.Request, w *restful.Response) {
	req := &releasesession.RollbackReleaseSessionRequest{ReleaseSessionId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		// body 可选；空 body 仍可回滚
		req = &releasesession.RollbackReleaseSessionRequest{ReleaseSessionId: r.PathParameter("id")}
	}
	req.ReleaseSessionId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.RollbackReleaseSession(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func sessionNS(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *ReleaseSessionRestfulApiHandler) DescribeAdmit(r *restful.Request, w *restful.Response) {
	form, err := h.svc.DescribeAdmit(r.Request.Context(), r.PathParameter("id"), sessionNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, form)
}

func (h *ReleaseSessionRestfulApiHandler) SaveAdmit(r *restful.Request, w *restful.Response) {
	req := &releasesession.SaveAdmitRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ReleaseSessionId = r.PathParameter("id")
	req.Namespace = sessionNS(r)
	form, err := h.svc.SaveAdmit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, form)
}

func (h *ReleaseSessionRestfulApiHandler) MarkDeleteAdmit(r *restful.Request, w *restful.Response) {
	form, err := h.svc.MarkDeleteAdmit(r.Request.Context(), r.PathParameter("id"), sessionNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, form)
}

func (h *ReleaseSessionRestfulApiHandler) SyncAdmit(r *restful.Request, w *restful.Response) {
	out, err := h.svc.SyncAdmit(r.Request.Context(), r.PathParameter("id"), sessionNS(r))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
