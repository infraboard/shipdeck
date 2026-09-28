package api

import (
	"net/http"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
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

func templateRunPolicy(tpl *template.Template) pipeline.TemplateRunPolicy {
	if tpl == nil {
		return pipeline.TemplateRunPolicy{}
	}
	return pipeline.TemplateRunPolicy{
		Enabled:    tpl.EnabledValue(),
		RunRoles:   tpl.NormalizedRunRoles(),
		AuditRoles: tpl.NormalizedAuditRoles(),
	}
}

// authorizeTemplateRunAtAPI 人机入口：在 api 层做模板 enabled + run_roles 校验。
func (h *PipelineRestfulApiHandler) authorizeTemplateRunAtAPI(r *restful.Request, req *pipeline.RunPipelineRequest) error {
	if req == nil || len(req.Tasks) > 0 {
		return nil
	}
	tid := strings.TrimSpace(req.TemplateId)
	if tid == "" {
		return nil
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespaceFromToken(r)
	}
	tpl, err := template.ResolveForRun(r.Request.Context(), tid, ns)
	if err != nil {
		return err
	}
	src := pipeline.NormalizeTriggerSource(req.TriggerSource)
	return pipeline.AuthorizeTemplateRun(r.Request.Context(), templateRunPolicy(tpl), src)
}

func (h *PipelineRestfulApiHandler) loadPipelineForACL(r *restful.Request, id, ns string) (*pipeline.PipelineTask, error) {
	req := pipeline.NewDescribePipelineTask(id)
	req.Namespace = ns
	return h.svc.DescribePipelineTask(r.Request.Context(), req)
}

func (h *PipelineRestfulApiHandler) RunPipeline(r *restful.Request, w *restful.Response) {
	req := pipeline.NewRunPipelineRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 与 DescribeTemplate 一致：API 入口始终按 Token 当前空间隔离，避免 NewRunPipelineRequest 预填 default 导致查不到模板。
		req.Namespace = tk.CurrentNamespace()
		if req.RunBy == "" {
			req.RunBy = tk.UserName
		}
	}
	req.TriggerSource = pipeline.NormalizeTriggerSource(req.TriggerSource)
	if err := h.authorizeTemplateRunAtAPI(r, req); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.RunPipeline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if ins != nil && pipeline.NormalizeAdmissionState(ins.AdmissionState) == pipeline.ADMISSION_STATE_WAITING {
		w.WriteHeader(http.StatusAccepted)
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) QueryPipelineTask(r *restful.Request, w *restful.Response) {
	req := pipeline.NewQueryPipelineTaskRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}

	set, err := h.svc.QueryPipelineTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &PipelineTaskSet{Total: set.Total, Items: set.Items})
}

func (h *PipelineRestfulApiHandler) QueryPipelineAnalytics(r *restful.Request, w *restful.Response) {
	req := &pipeline.QueryPipelineAnalyticsRequest{}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	ins, err := h.svc.QueryPipelineAnalytics(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) DescribePipelineTask(r *restful.Request, w *restful.Response) {
	req := pipeline.NewDescribePipelineTask(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.PipelineTaskId == "" {
		req.PipelineTaskId = r.PathParameter("id")
	}

	ins, err := h.svc.DescribePipelineTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) SyncPipeline(r *restful.Request, w *restful.Response) {
	req := pipeline.NewSyncPipelineRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	for _, id := range req.PipelineTaskIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		p, err := h.loadPipelineForACL(r, id, req.Namespace)
		if err != nil {
			response.Failed(w, err)
			return
		}
		if err := pipeline.AuthorizePipelineOperate(r.Request.Context(), p.RunRolesSnapshot); err != nil {
			response.Failed(w, err)
			return
		}
	}

	if err := h.svc.SyncPipeline(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}

func (h *PipelineRestfulApiHandler) CancelPipeline(r *restful.Request, w *restful.Response) {
	req := &pipeline.CancelPipelineRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	if p, err := h.loadPipelineForACL(r, req.PipelineTaskId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	} else if err := pipeline.AuthorizePipelineOperate(r.Request.Context(), p.RunRolesSnapshot); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.CancelPipeline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) CancelPipelineByID(r *restful.Request, w *restful.Response) {
	req := pipeline.NewCancelPipelineRequest(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)
	_ = r.ReadEntity(req)
	if p, err := h.loadPipelineForACL(r, req.PipelineTaskId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	} else if err := pipeline.AuthorizePipelineOperate(r.Request.Context(), p.RunRolesSnapshot); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.CancelPipeline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) authorizeOperateByTaskID(r *restful.Request, taskID, ns string) error {
	t, err := h.taskSvc.DescribeTask(r.Request.Context(), &task.DescribeTaskRequest{
		TaskId:    strings.TrimSpace(taskID),
		Namespace: ns,
	})
	if err != nil {
		return err
	}
	pid := strings.TrimSpace(t.PipelineTaskId)
	if pid == "" {
		return nil
	}
	p, err := h.loadPipelineForACL(r, pid, ns)
	if err != nil {
		return err
	}
	return pipeline.AuthorizePipelineOperate(r.Request.Context(), p.RunRolesSnapshot)
}

func (h *PipelineRestfulApiHandler) RerunTask(r *restful.Request, w *restful.Response) {
	req := &pipeline.RerunTaskRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	if err := h.authorizeOperateByTaskID(r, req.TaskId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.RerunTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) RerunFromCheckpoint(r *restful.Request, w *restful.Response) {
	req := &pipeline.RerunFromCheckpointRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	if err := h.authorizeOperateByTaskID(r, req.FailedTaskId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.RerunFromCheckpoint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) AuditTask(r *restful.Request, w *restful.Response) {
	req := &pipeline.AuditTaskRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && req.ApprovedBy == "" {
		req.ApprovedBy = tk.UserName
	}
	p, err := h.loadPipelineForACL(r, req.PipelineTaskId, req.Namespace)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := pipeline.AuthorizePipelineAudit(r.Request.Context(), p.AuditRolesSnapshot, p.RunRolesSnapshot); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.AuditTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) ResumeWaitingTask(r *restful.Request, w *restful.Response) {
	req := &pipeline.ResumeWaitingTaskRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	if err := h.authorizeOperateByTaskID(r, req.TaskId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.ResumeWaitingTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *PipelineRestfulApiHandler) CallbackResumeTask(r *restful.Request, w *restful.Response) {
	req := &pipeline.CallbackResumeTaskRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.CallbackResumeTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
