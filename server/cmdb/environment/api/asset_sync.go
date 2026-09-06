package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *EnvironmentRestfulApiHandler) ListAssetSyncJobs(r *restful.Request, w *restful.Response) {
	req := &environment.ListAssetSyncJobsRequest{
		EnvironmentId: r.PathParameter("id"),
		ChannelKind:   environment.AssetSyncChannelKind(r.QueryParameter("channel_kind")),
		ChannelId:     r.QueryParameter("channel_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.ListAssetSyncJobs(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *EnvironmentRestfulApiHandler) RunAssetSync(r *restful.Request, w *restful.Response) {
	req := &environment.RunAssetSyncRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.EnvironmentId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.RunAssetSync(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *EnvironmentRestfulApiHandler) QueryAssetSyncTasks(r *restful.Request, w *restful.Response) {
	req := environment.NewQueryAssetSyncTasksRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.EnvironmentId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryAssetSyncTasks(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &environment.AssetSyncTaskSet{Total: set.Total, Items: set.Items})
}

func (h *EnvironmentRestfulApiHandler) DescribeAssetSyncTask(r *restful.Request, w *restful.Response) {
	req := &environment.DescribeAssetSyncTaskRequest{
		EnvironmentId: r.PathParameter("id"),
		TaskId:        r.PathParameter("taskId"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeAssetSyncTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
