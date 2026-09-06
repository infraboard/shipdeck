package api

import (
	"io"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/flow/trigger"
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

func (h *TriggerRestfulApiHandler) QueryPolicy(r *restful.Request, w *restful.Response) {
	req := trigger.NewQueryPolicyRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	set, err := h.svc.QueryPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &PolicySet{Total: set.Total, Items: set.Items})
}

func (h *TriggerRestfulApiHandler) GetTriggerCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, trigger.DefaultTriggerCatalog())
}

func (h *TriggerRestfulApiHandler) DescribePolicy(r *restful.Request, w *restful.Response) {
	req := &trigger.DescribePolicyRequest{
		Id:        r.PathParameter("id"),
		Namespace: namespaceFromToken(r),
	}
	_ = binding.Query.Bind(r.Request, req)
	ins, err := h.svc.DescribePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TriggerRestfulApiHandler) CreatePolicy(r *restful.Request, w *restful.Response) {
	req := &trigger.CreatePolicyRequest{}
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
	ins, err := h.svc.CreatePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TriggerRestfulApiHandler) UpdatePolicy(r *restful.Request, w *restful.Response) {
	req := &trigger.UpdatePolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	ins, err := h.svc.UpdatePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TriggerRestfulApiHandler) DeletePolicy(r *restful.Request, w *restful.Response) {
	req := &trigger.DeletePolicyRequest{
		Id:        r.PathParameter("id"),
		Namespace: namespaceFromToken(r),
	}
	if err := h.svc.DeletePolicy(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}

func (h *TriggerRestfulApiHandler) ManualTrigger(r *restful.Request, w *restful.Response) {
	req := &trigger.ManualTriggerRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.TriggerUser = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if err := h.authorizeManualTrigger(r, req); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.ManualTrigger(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

// authorizeManualTrigger 人机入口：校验模板 enabled + run_roles（与 pipeline API 一致）。
func (h *TriggerRestfulApiHandler) authorizeManualTrigger(r *restful.Request, req *trigger.ManualTriggerRequest) error {
	if req == nil {
		return nil
	}
	pol, err := h.svc.DescribePolicy(r.Request.Context(), &trigger.DescribePolicyRequest{
		Id:        req.PolicyId,
		Namespace: req.Namespace,
	})
	if err != nil {
		return err
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = pol.Namespace
	}
	tpl, err := template.GetService().DescribeTemplate(r.Request.Context(), &template.DescribeTemplateRequest{
		Id:        pol.PipelineTemplateID,
		Namespace: ns,
	})
	if err != nil {
		return err
	}
	polRun := pipeline.TemplateRunPolicy{
		Enabled:    tpl.EnabledValue(),
		RunRoles:   tpl.NormalizedRunRoles(),
		AuditRoles: tpl.NormalizedAuditRoles(),
	}
	return pipeline.AuthorizeTemplateRun(r.Request.Context(), polRun, pipeline.TRIGGER_SOURCE_MANUAL)
}

func (h *TriggerRestfulApiHandler) HandleWebhook(r *restful.Request, w *restful.Response) {
	body, err := io.ReadAll(r.Request.Body)
	if err != nil {
		response.Failed(w, err)
		return
	}
	provider := trigger.EVENT_PROVIDER(strings.TrimSpace(r.PathParameter("provider")))
	req := &trigger.HandleWebhookRequest{
		Provider:  provider,
		Namespace: r.QueryParameter("namespace"),
		AppId:     r.QueryParameter("app_id"),
		Headers:   r.Request.Header,
		Body:      body,
	}
	resp, err := h.svc.HandleWebhook(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, resp)
}

func (h *TriggerRestfulApiHandler) QueryTriggerRecord(r *restful.Request, w *restful.Response) {
	req := trigger.NewQueryTriggerRecordRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}
	set, err := h.svc.QueryTriggerRecord(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &TriggerRecordSet{Total: set.Total, Items: set.Items})
}

func (h *TriggerRestfulApiHandler) DescribeTriggerRecord(r *restful.Request, w *restful.Response) {
	req := &trigger.DescribeTriggerRecordRequest{
		Id:        r.PathParameter("id"),
		Namespace: namespaceFromToken(r),
	}
	_ = binding.Query.Bind(r.Request, req)
	ins, err := h.svc.DescribeTriggerRecord(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TriggerRestfulApiHandler) RetryTriggerRecord(r *restful.Request, w *restful.Response) {
	req := &trigger.RetryTriggerRecordRequest{
		Id:        r.PathParameter("id"),
		Namespace: namespaceFromToken(r),
	}
	ins, err := h.svc.RetryTriggerRecord(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
