package api

import (
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/resource"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ResourceRestfulApiHandler) GetResourceCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, resource.DefaultResourceCatalog())
}

func (h *ResourceRestfulApiHandler) QueryResource(r *restful.Request, w *restful.Response) {
	req := resource.NewQueryResourceRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CallerNamespace = tk.CurrentNamespace()
		// 仅当客户端显式传 namespace 时按「已分配空间」过滤；
		// 默认不注入 namespace，便于资源检索默认看可见环境下的全部资源（含未分配）。
	}
	set, err := h.svc.QueryResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ResourceSet{Total: set.Total, Items: set.Items})
}

func (h *ResourceRestfulApiHandler) DescribeResource(r *restful.Request, w *restful.Response) {
	req := resource.NewDescribeResourceRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	if v := strings.TrimSpace(r.QueryParameter("include_attrs")); v == "1" || strings.EqualFold(v, "true") {
		req.IncludeAttrs = true
	}
	ins, err := h.svc.DescribeResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) DescribeResourceAttrs(r *restful.Request, w *restful.Response) {
	req := resource.NewDescribeResourceAttrsRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeResourceAttrs(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ResourceRestfulApiHandler) CreateResource(r *restful.Request, w *restful.Response) {
	req := resource.NewCreateResourceRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		if strings.TrimSpace(req.Namespace) == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.CreateResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) UpsertResource(r *restful.Request, w *restful.Response) {
	req := resource.NewUpsertResourceRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.CreateBy == "" {
			req.CreateBy = tk.UserName
		}
		if req.SyncBy == "" {
			req.SyncBy = tk.UserName
		}
		if strings.TrimSpace(req.Namespace) == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if req.Source == "" {
		req.Source = resource.SOURCE_SYNC
	}
	ins, err := h.svc.UpsertResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) UpdateResource(r *restful.Request, w *restful.Response) {
	req := resource.NewUpdateResourceRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.UpdateResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) SyncResource(r *restful.Request, w *restful.Response) {
	req := resource.NewSyncResourceRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		// 允许空 body（仅 path id）；agent_env_name 由 Validate 校验
		req = resource.NewSyncResourceRequest(r.PathParameter("id"))
	} else if req != nil {
		req.Id = r.PathParameter("id")
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.SyncBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SyncResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ResourceRestfulApiHandler) ListResourceSyncTasks(r *restful.Request, w *restful.Response) {
	req := resource.NewListResourceSyncTasksRequest(r.PathParameter("id"))
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.ListResourceSyncTasks(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ResourceSyncTaskSet{Total: set.Total, Items: set.Items})
}

type ResourceSyncTaskSet struct {
	Total int64        `json:"total" description:"总数"`
	Items []*task.Task `json:"items" description:"列表项"`
}

func (h *ResourceRestfulApiHandler) DeleteResource(r *restful.Request, w *restful.Response) {
	req := resource.NewDeleteResourceRequest(r.PathParameter("id"))
	soft := true
	if raw := strings.TrimSpace(r.QueryParameter("soft")); raw != "" {
		if v, err := strconv.ParseBool(raw); err == nil {
			soft = v
		}
	}
	req.Soft = soft
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.DeleteBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DeleteResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) AssignResource(r *restful.Request, w *restful.Response) {
	req := resource.NewAssignResourceRequest(r.PathParameter("id"), "")
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.CallerNamespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.AssignResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) UnassignResource(r *restful.Request, w *restful.Response) {
	req := resource.NewUnassignResourceRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.CallerNamespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.UnassignResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) SetResourceUsage(r *restful.Request, w *restful.Response) {
	req := resource.NewSetResourceUsageRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.SetResourceUsage(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) ReallocateResource(r *restful.Request, w *restful.Response) {
	req := resource.NewReallocateResourceRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.CallerNamespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.ReallocateResource(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) GetNamespaceSyncPolicy(r *restful.Request, w *restful.Response) {
	ns := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		ns = tk.CurrentNamespace()
	}
	ins, err := h.svc.GetNamespaceSyncPolicy(r.Request.Context(), resource.NewGetNamespaceSyncPolicyRequest(ns))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ResourceRestfulApiHandler) PutNamespaceSyncPolicy(r *restful.Request, w *restful.Response) {
	ns := ""
	updateBy := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		ns = tk.CurrentNamespace()
		updateBy = tk.UserName
	}
	req := resource.NewPutNamespaceSyncPolicyRequest(ns)
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Namespace = ns
	req.UpdateBy = updateBy
	ins, err := h.svc.PutNamespaceSyncPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
