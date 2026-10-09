package api

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeployUnitRestfulApiHandler) GetDeployUnitCatalog(r *restful.Request, w *restful.Response) {
	cat := deployunit.DefaultDeployUnitCatalog()
	tk := token.GetTokenFromCtx(r.Request.Context())
	manage, _ := authz.UserHasAnyRole(r.Request.Context(), tk, role.ROLE_BIZ_OPS)
	cat.Permissions = &deployunit.DeployUnitPermissions{Manage: manage}
	response.Success(w, cat)
}

func (h *DeployUnitRestfulApiHandler) QueryDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewQueryDeployUnitRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	set, err := h.svc.QueryDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &DeployUnitSet{Total: set.Total, Items: set.Items})
}

func (h *DeployUnitRestfulApiHandler) GatewayCheck(r *restful.Request, w *restful.Response) {
	req := &deployunit.GatewayCheckRequest{DeployUnitId: r.PathParameter("id")}
	_ = r.ReadEntity(req)
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.GatewayCheck(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) SlotProbe(r *restful.Request, w *restful.Response) {
	req := &deployunit.SlotProbeRequest{DeployUnitId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.SlotProbe(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) ObserveWorkload(r *restful.Request, w *restful.Response) {
	req := &deployunit.ObserveWorkloadRequest{DeployUnitId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ObserveWorkload(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) DescribeDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewDescribeDeployUnitRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.DescribeDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) CreateDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewCreateDeployUnitRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.CreateDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) MigrateServiceGateway(r *restful.Request, w *restful.Response) {
	req := &deployunit.MigrateServiceGatewayRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	plan, err := h.svc.MigrateServiceGateway(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, plan)
}

func (h *DeployUnitRestfulApiHandler) UpdateDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewUpdateDeployUnitRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.UpdateDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) MarkReleased(r *restful.Request, w *restful.Response) {
	req := deployunit.NewMarkReleasedRequest(r.PathParameter("id"))
	_ = r.ReadEntity(req)
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.MarkReleased(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) DescribeWorkloadConfig(r *restful.Request, w *restful.Response) {
	req := deployunit.NewDescribeWorkloadConfigRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.DescribeWorkloadConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) ValidateWorkloadConfig(r *restful.Request, w *restful.Response) {
	req := deployunit.NewValidateWorkloadConfigRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ValidateWorkloadConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) SaveWorkloadConfig(r *restful.Request, w *restful.Response) {
	req := deployunit.NewSaveWorkloadConfigRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.SaveWorkloadConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) DeleteDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewDeleteDeployUnitRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.DeleteDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) DescribeRollbackPlan(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.DescribeRollbackPlanRequest{DeployUnitId: r.PathParameter("id")}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := servicedeploy.GetService().DescribeRollbackPlan(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	annotateReleaseBaseline(r.Request.Context(), out)
	response.Success(w, out)
}

// annotateReleaseBaseline：对照页候选标「发版基线」。
// 放在 API 层，避免 service_deploy ↔ apprelease 循环依赖。
func annotateReleaseBaseline(ctx context.Context, plan *servicedeploy.RollbackPlan) {
	if plan == nil || len(plan.Candidates) == 0 {
		return
	}
	relID := strings.TrimSpace(plan.ReleaseId)
	if relID == "" {
		return
	}
	detail, err := apprelease.GetService().DescribeApplicationRelease(ctx, &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: relID,
	})
	if err != nil || detail == nil || detail.ApplicationRelease == nil {
		return
	}
	baselineIDs := map[string]struct{}{}
	for i := range detail.Stages {
		st := detail.Stages[i]
		if st.Baseline == nil {
			continue
		}
		for _, m := range st.Baseline.Members {
			id := strings.TrimSpace(m.BaselineServiceDeployId)
			if id != "" {
				baselineIDs[id] = struct{}{}
			}
		}
	}
	if len(baselineIDs) == 0 {
		return
	}
	for _, c := range plan.Candidates {
		if c == nil {
			continue
		}
		if _, ok := baselineIDs[strings.TrimSpace(c.ServiceDeployId)]; ok {
			c.IsReleaseBaseline = true
		}
	}
}

func (h *DeployUnitRestfulApiHandler) RollbackDeployUnit(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.RollbackDeployUnitRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.CreateBy == "" {
			req.CreateBy = tk.UserName
		}
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := servicedeploy.GetService().RollbackDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

// RedeployDeployUnit 重新下发某部署单元的**当前期望态**（重建工作负载 + Service）。
//
// 与会话解耦 ✓ —— 会话走过 `gray`/`pre` 后（`assertUnitInSession` 会拒 `deploy.roll` ✗），
// 仍能修该槽 Service 的形态漂移（A56 ✓）。语义/边界见 `servicedeploy.BuildRedeploySpec` ✓。
func (h *DeployUnitRestfulApiHandler) RedeployDeployUnit(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.RedeployDeployUnitRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.CreateBy == "" {
			req.CreateBy = tk.UserName
		}
		// 显式 query 优先：脚本/运维用的 token 其当前空间常与目标空间不同 ⇒ 否则一律 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := servicedeploy.GetService().RedeployDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
