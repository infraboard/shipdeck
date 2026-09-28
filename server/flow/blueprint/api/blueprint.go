package api

import (
	"net/http"

	"github.com/infraboard/shipdeck/server/flow/blueprint"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func namespaceFromToken(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if ns := tk.CurrentNamespace(); ns != "" {
			return ns
		}
	}
	return namespace.DEFAULT_NS_NAME
}

func (h *BlueprintRestfulApiHandler) ListScenarios(r *restful.Request, w *restful.Response) {
	items, err := h.svc.ListScenarios(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, items)
}

func (h *BlueprintRestfulApiHandler) PreviewPlans(r *restful.Request, w *restful.Response) {
	req := &blueprint.PreviewBlueprintPlansRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	out, err := h.svc.PreviewPlans(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *BlueprintRestfulApiHandler) ValidateBlueprintTemplate(r *restful.Request, w *restful.Response) {
	req := &blueprint.ValidateBlueprintTemplateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	if err := h.svc.ValidateBlueprintTemplate(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, nil)
}

func (h *BlueprintRestfulApiHandler) QueryBlueprint(r *restful.Request, w *restful.Response) {
	req := blueprint.NewQueryBlueprintRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	set, err := h.svc.QueryBlueprint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &BlueprintSet{Total: set.Total, Items: set.Items})
}

func (h *BlueprintRestfulApiHandler) CreateBlueprint(r *restful.Request, w *restful.Response) {
	req := &blueprint.CreateBlueprintRequest{}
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
	ins, err := h.svc.CreateBlueprint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *BlueprintRestfulApiHandler) DescribeBlueprint(r *restful.Request, w *restful.Response) {
	req := &blueprint.DescribeBlueprintRequest{
		BlueprintId: r.PathParameter("id"),
		Namespace:   namespaceFromToken(r),
	}
	_ = binding.Query.Bind(r.Request, req)
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	// 详情默认水合关联流水线 / 推进态；显式 =false 可关闭
	if _, ok := r.Request.URL.Query()["with_ref_pipeline_tasks"]; !ok {
		req.WithRefPipelineTasks = true
	}
	if _, ok := r.Request.URL.Query()["with_entity_stage_states"]; !ok {
		req.WithEntityStageStates = true
	}
	ins, err := h.svc.DescribeBlueprint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *BlueprintRestfulApiHandler) UpdateBlueprint(r *restful.Request, w *restful.Response) {
	req := &blueprint.UpdateBlueprintRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	req.ActorEmail, req.IsAdmin = actorFromToken(r)
	ins, err := h.svc.UpdateBlueprint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *BlueprintRestfulApiHandler) CloseBlueprint(r *restful.Request, w *restful.Response) {
	req := &blueprint.CloseBlueprintRequest{}
	// body 可选（仅 close_note / reason）；空 body 时忽略 ReadEntity 错误
	_ = r.ReadEntity(req)
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	ins, err := h.svc.CloseBlueprint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *BlueprintRestfulApiHandler) RunBlueprintPipeline(r *restful.Request, w *restful.Response) {
	req := &blueprint.RunBlueprintPipelineRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	pt, err := h.svc.RunBlueprintPipeline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if pt != nil && pipeline.NormalizeAdmissionState(pt.AdmissionState) == pipeline.ADMISSION_STATE_WAITING {
		w.WriteHeader(http.StatusAccepted)
	}
	response.Success(w, pt)
}

func (h *BlueprintRestfulApiHandler) PreviewBlueprintPlanRun(r *restful.Request, w *restful.Response) {
	req := &blueprint.PreviewBlueprintPlanRunRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.BlueprintId = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	out, err := h.svc.PreviewBlueprintPlanRun(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *BlueprintRestfulApiHandler) ComputeBlueprintStatus(r *restful.Request, w *restful.Response) {
	req := &blueprint.ComputeBlueprintStatusRequest{
		BlueprintId: r.PathParameter("id"),
		Namespace:   namespaceFromToken(r),
	}
	ins, err := h.svc.ComputeBlueprintStatus(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
