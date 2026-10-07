package api

import (
	"context"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ServiceDeployRestfulApiHandler) GetServiceDeployCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, servicedeploy.DefaultServiceDeployCatalog())
}

func (h *ServiceDeployRestfulApiHandler) QueryServiceDeploy(r *restful.Request, w *restful.Response) {
	req := servicedeploy.NewQueryServiceDeployRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	set, err := h.svc.QueryServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ServiceDeploySet{Total: set.Total, Items: set.Items})
}

func (h *ServiceDeployRestfulApiHandler) DescribeServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.DescribeServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) CreateServiceDeploy(r *restful.Request, w *restful.Response) {
	req := servicedeploy.NewCreateServiceDeployRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.CreateServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) AdvanceServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.AdvanceServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceDeployId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if err := h.requireRollbackPermIfRollbackIntent(r.Request.Context(), req.ServiceDeployId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.AdvanceServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) CancelServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.CancelServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceDeployId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if err := h.requireRollbackPermIfRollbackIntent(r.Request.Context(), req.ServiceDeployId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.CancelServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

// requireRollbackPermIfRollbackIntent：回滚族推进/取消须 deploy:rollback（路由层仍是 release:write 覆盖升级族）。
func (h *ServiceDeployRestfulApiHandler) requireRollbackPermIfRollbackIntent(ctx context.Context, id, ns string) error {
	ins, err := h.svc.DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: id,
		Namespace:       ns,
	})
	if err != nil {
		return err
	}
	if ins == nil || ins.EffectiveIntent() != servicedeploy.DEPLOY_INTENT_ROLLBACK {
		return nil
	}
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		return exception.NewUnauthorized("未登录")
	}
	if !tk.IsAPIToken() && tk.IsAdmin && (!tk.IsPAT() || len(tk.Scopes()) == 0) {
		return nil
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, tk.CurrentNamespace())
	if err != nil {
		return err
	}
	if !tk.IsAPIToken() && eff.IsAdmin && (!tk.IsPAT() || len(tk.Scopes()) == 0) {
		return nil
	}
	required := permission.PermMdeployDeployRollback
	if !authz.HasPermission(eff.Permissions, required) {
		return exception.NewPermissionDeny("推进/取消回滚需要权限 %s", required)
	}
	if tk.IsAPIToken() && !authz.HasAgentDebug(eff) {
		scopes := tk.Scopes()
		if len(scopes) > 0 && !authz.HasPermission(scopes, required) {
			return exception.NewPermissionDeny("API Key scopes 不包含 %s", required)
		}
	}
	if tk.IsPAT() {
		scopes := tk.Scopes()
		if len(scopes) > 0 && !authz.HasPermission(scopes, required) {
			return exception.NewPermissionDeny("PAT scopes 不包含 %s", required)
		}
	}
	return nil
}

func (h *ServiceDeployRestfulApiHandler) SyncServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.SyncServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.SyncServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) RetryServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.RetryServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceDeployId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		// 显式 query 优先（A9 统一规范 ✓）：脚本/运维 token 的空间常与目标不同 ⇒ 否则 404 ✗
		if ns := r.QueryParameter("namespace"); ns != "" {
			req.Namespace = ns
		} else {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.RetryServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) RollbackServiceDeploy(r *restful.Request, w *restful.Response) {
	response.Failed(w, exception.NewBadRequest("此接口已废弃，请到部署单元独立页「回滚到某版」，或调用 POST /deploy_unit/{id}/rollback"))
}
