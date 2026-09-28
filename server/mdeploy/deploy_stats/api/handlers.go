package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeployStatsRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	response.Success(w, h.svc.Catalog())
}

func (h *DeployStatsRestfulApiHandler) EnvSummary(r *restful.Request, w *restful.Response) {
	envID := r.PathParameter("environment_id")
	if err := h.requireVisibleEnv(r, envID); err != nil {
		response.Failed(w, err)
		return
	}
	in := &deploystats.EnvQuery{
		EnvironmentId: envID,
		Window:        deploystats.ParseWindow(r.QueryParameter("window")),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		in.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.EnvSummary(r.Request.Context(), in)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployStatsRestfulApiHandler) EnvSpaces(r *restful.Request, w *restful.Response) {
	envID := r.PathParameter("environment_id")
	if err := h.requireVisibleEnv(r, envID); err != nil {
		response.Failed(w, err)
		return
	}
	in := &deploystats.EnvQuery{
		EnvironmentId: envID,
		Window:        deploystats.ParseWindow(r.QueryParameter("window")),
		Sort:          deploystats.ParseSort(r.QueryParameter("sort")),
	}
	out, err := h.svc.EnvSpaces(r.Request.Context(), in)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployStatsRestfulApiHandler) SpaceSummary(r *restful.Request, w *restful.Response) {
	in := &deploystats.SpaceQuery{
		Window:        deploystats.ParseWindow(r.QueryParameter("window")),
		EnvironmentId: r.QueryParameter("environment_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		in.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SpaceSummary(r.Request.Context(), in)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployStatsRestfulApiHandler) EnvCompareTrend(r *restful.Request, w *restful.Response) {
	envID := r.PathParameter("environment_id")
	if err := h.requireVisibleEnv(r, envID); err != nil {
		response.Failed(w, err)
		return
	}
	in := &deploystats.CompareQuery{
		Scope:         deploystats.COMPARE_SPACES,
		EnvironmentId: envID,
		Window:        deploystats.ParseWindow(r.QueryParameter("window")),
		Keys:          deploystats.ParseCompareKeysCSV(r.QueryParameter("keys")),
	}
	out, err := h.svc.EnvCompareTrend(r.Request.Context(), in)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployStatsRestfulApiHandler) SpaceCompareTrend(r *restful.Request, w *restful.Response) {
	in := &deploystats.CompareQuery{
		Scope:         deploystats.COMPARE_APPS,
		Window:        deploystats.ParseWindow(r.QueryParameter("window")),
		EnvironmentId: r.QueryParameter("environment_id"),
		Keys:          deploystats.ParseCompareKeysCSV(r.QueryParameter("keys")),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		in.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SpaceCompareTrend(r.Request.Context(), in)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployStatsRestfulApiHandler) requireVisibleEnv(r *restful.Request, envID string) error {
	req := environment.NewDescribeEnvironmentRequest(envID)
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	_, err := environment.GetService().DescribeEnvironment(r.Request.Context(), req)
	return err
}
