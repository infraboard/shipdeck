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
	// **显式 query 优先**：token 的当前空间可能与会话空间不同 ——
	// 排障时我用 API 触发同步一直 404，就是踩在这里（浏览器会话的空间与会话一致，
	// 但脚本/运维用的 token 未必）。列出会话级排障接口都能因此被脚本调用。
	if ns := r.QueryParameter("namespace"); ns != "" {
		return ns
	}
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

// InspectGrayLink 灰度链路诊断（只读）。
//
// 空间优先取显式 query（便于运维/脚本调用），否则取当前 token 的空间 ——
// 这次排障时我用 API 触发同步一直 404，就是因为少了这一步的显式空间。
func (h *ReleaseSessionRestfulApiHandler) InspectGrayLink(r *restful.Request, w *restful.Response) {
	ns := r.QueryParameter("namespace")
	if ns == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			ns = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.InspectGrayLink(r.Request.Context(), r.PathParameter("id"), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
