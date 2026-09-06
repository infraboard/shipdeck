package api

import (
	"github.com/infraboard/shipdeck/server/flow/blueprint"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func actorFromToken(r *restful.Request) (email string, isAdmin bool) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		return "", false
	}
	return tk.UserName, authz.IsEffectiveAdmin(r.Request.Context(), tk)
}

func (h *BlueprintRestfulApiHandler) ListEntityStageStates(r *restful.Request, w *restful.Response) {
	req := &blueprint.ListEntityStageStatesRequest{
		BlueprintId: r.PathParameter("id"),
		Namespace:   namespaceFromToken(r),
	}
	items, err := h.svc.ListEntityStageStates(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, items)
}

func (h *BlueprintRestfulApiHandler) CompleteEntityStage(r *restful.Request, w *restful.Response) {
	req := &blueprint.CompleteEntityStageRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	out, err := h.svc.CompleteEntityStage(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *BlueprintRestfulApiHandler) CreateStageRollback(r *restful.Request, w *restful.Response) {
	req := &blueprint.CreateStageRollbackRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	out, err := h.svc.CreateStageRollback(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *BlueprintRestfulApiHandler) QueryStageRollbacks(r *restful.Request, w *restful.Response) {
	req := &blueprint.QueryStageRollbacksRequest{
		BlueprintId: r.PathParameter("id"),
		Namespace:   namespaceFromToken(r),
	}
	_ = binding.Query.Bind(r.Request, req)
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	items, err := h.svc.QueryStageRollbacks(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, items)
}

func (h *BlueprintRestfulApiHandler) PatchStageParams(r *restful.Request, w *restful.Response) {
	req := &blueprint.PatchStageParamsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	ins, err := h.svc.PatchStageParams(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *BlueprintRestfulApiHandler) PatchStageDynamicEnv(r *restful.Request, w *restful.Response) {
	req := &blueprint.PatchStageDynamicEnvRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	ins, err := h.svc.PatchStageDynamicEnv(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *BlueprintRestfulApiHandler) UnwindStageRollback(r *restful.Request, w *restful.Response) {
	req := &blueprint.UnwindStageRollbackRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	out, err := h.svc.UnwindStageRollback(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *BlueprintRestfulApiHandler) RevokeStageRollback(r *restful.Request, w *restful.Response) {
	req := &blueprint.RevokeStageRollbackRequest{}
	_ = r.ReadEntity(req)
	req.BlueprintId = r.PathParameter("id")
	req.RollbackId = r.PathParameter("rollback_id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	out, err := h.svc.RevokeStageRollback(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *BlueprintRestfulApiHandler) QueryStageRollbackMetrics(r *restful.Request, w *restful.Response) {
	req := &blueprint.QueryStageRollbackMetricsRequest{}
	_ = binding.Query.Bind(r.Request, req)
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	out, err := h.svc.QueryStageRollbackMetrics(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
