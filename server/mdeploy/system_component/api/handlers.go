package api

import (
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// QueryComponents 组件目录。
func (h *SystemComponentRestfulApiHandler) QueryComponents(r *restful.Request, w *restful.Response) {
	set, err := h.svc.QueryComponents(r.Request.Context(), &systemcomponent.QueryComponentsRequest{
		Keywords: strings.TrimSpace(r.QueryParameter("keywords")),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ComponentSet{Total: set.Total, Items: set.Items})
}

// DescribeComponent 组件详情（纯目录查询，直接走领域函数）。
func (h *SystemComponentRestfulApiHandler) DescribeComponent(r *restful.Request, w *restful.Response) {
	c, err := systemcomponent.Describe(r.PathParameter("id"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, c)
}

// InstallComponent 安装系统组件。
func (h *SystemComponentRestfulApiHandler) InstallComponent(r *restful.Request, w *restful.Response) {
	req := &systemcomponent.InstallComponentRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ComponentId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		if strings.TrimSpace(req.Namespace) == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if err := req.Validate(); err != nil {
		response.Failed(w, err)
		return
	}
	res, err := h.svc.InstallComponent(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, res)
}

// QueryInstalls 安装记录。
func (h *SystemComponentRestfulApiHandler) QueryInstalls(r *restful.Request, w *restful.Response) {
	req := &systemcomponent.QueryInstallsRequest{Namespace: strings.TrimSpace(r.QueryParameter("namespace"))}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && req.Namespace == "" {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryInstalls(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &InstallRecordSet{Total: set.Total, Items: set.Items})
}

// RollbackComponent 回滚到指定安装记录的内容。
func (h *SystemComponentRestfulApiHandler) RollbackComponent(r *restful.Request, w *restful.Response) {
	req := &systemcomponent.RollbackRequest{InstallId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	if err := req.Validate(); err != nil {
		response.Failed(w, err)
		return
	}
	res, err := h.svc.Rollback(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, res)
}

// InspectDrift 巡检系统组件版本落后。
func (h *SystemComponentRestfulApiHandler) InspectDrift(r *restful.Request, w *restful.Response) {
	req := &systemcomponent.InspectDriftRequest{}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	res, err := h.svc.InspectDrift(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, res)
}
