package api

import (
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func nsFrom(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func failed(w *restful.Response, err error) {
	response.Failed(w, agent.AsAPIException(err))
}

func (h *AgentRestfulApiHandler) GetGatewaySelf(r *restful.Request, w *restful.Response) {
	response.Success(w, h.svc.GatewaySelf(r.Request.Context()))
}

func (h *AgentRestfulApiHandler) GatewayBoard(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GatewayBoard(r.Request.Context(), nsFrom(r))
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) DrainGateway(r *restful.Request, w *restful.Response) {
	in := &agent.DrainRequest{On: true}
	_ = r.ReadEntity(in)
	if err := h.svc.DrainGateway(r.Request.Context(), in.On); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, h.svc.GatewaySelf(r.Request.Context()))
}

func (h *AgentRestfulApiHandler) Rebalance(r *restful.Request, w *restful.Response) {
	in := &agent.RebalanceRequest{}
	_ = r.ReadEntity(in)
	if strings.TrimSpace(in.Namespace) == "" {
		in.Namespace = nsFrom(r)
	}
	out, err := h.svc.Rebalance(r.Request.Context(), in)
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) Explain(r *restful.Request, w *restful.Response) {
	in := &agent.ExplainRequest{}
	if err := r.ReadEntity(in); err != nil {
		failed(w, err)
		return
	}
	if strings.TrimSpace(in.Namespace) == "" {
		in.Namespace = nsFrom(r)
	}
	if strings.TrimSpace(in.Env) == "" {
		in.Env = r.QueryParameter("env")
	}
	out, err := h.svc.Explain(r.Request.Context(), in)
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) RuntimeByEnv(r *restful.Request, w *restful.Response) {
	ns := nsFrom(r)
	env := strings.TrimSpace(r.QueryParameter("env"))
	if env == "" {
		response.Failed(w, exception.NewBadRequest("env required"))
		return
	}
	out, err := h.svc.RuntimeByEnv(r.Request.Context(), ns, env)
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) Runtime(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Runtime(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) QueryMetrics(r *restful.Request, w *restful.Response) {
	agentID := strings.TrimSpace(r.PathParameter("id"))
	if agentID == "" {
		failed(w, exception.NewBadRequest("agent_id required"))
		return
	}
	if _, err := h.svc.DescribeAgent(r.Request.Context(), agent.NewDescribeAgentRequestById(agentID)); err != nil {
		failed(w, err)
		return
	}
	req := agent_metric.NewQueryRequest(agentID)
	req.PageRequest = *request.NewPageRequestFromHTTP(r.Request)
	if hs := strings.TrimSpace(r.QueryParameter("hours")); hs != "" {
		v, err := strconv.ParseInt(hs, 10, 64)
		if err != nil || v < 0 {
			failed(w, exception.NewBadRequest("hours must be a non-negative integer"))
			return
		}
		if v > 168 {
			failed(w, exception.NewBadRequest("hours max is 168"))
			return
		}
		req.Hours = v
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	set, err := agent_metric.GetService().Query(r.Request.Context(), req)
	if err != nil {
		failed(w, err)
		return
	}
	items := make([]*agent.AgentMetricSnapshot, 0, len(set.Items))
	for _, m := range set.Items {
		if m == nil {
			continue
		}
		items = append(items, &agent.AgentMetricSnapshot{
			ReportTime:             m.ReportTime,
			CPUUsagePercent:        m.CPUUsagePercent,
			CPUCores:               m.CPUCores,
			MemoryUsedMB:           m.MemoryUsedMB,
			MemoryTotalMB:          m.MemoryTotalMB,
			MemoryUsagePercent:     m.MemoryUsagePercent,
			DiskUsedGB:             m.DiskUsedGB,
			DiskTotalGB:            m.DiskTotalGB,
			DiskUsagePercent:       m.DiskUsagePercent,
			LoadAverage1:           m.LoadAverage1,
			LoadAverage5:           m.LoadAverage5,
			LoadAverage15:          m.LoadAverage15,
			ProcessCount:           m.ProcessCount,
			InodeUsagePercent:      m.InodeUsagePercent,
			FileHandleUsagePercent: m.FileHandleUsagePercent,
			RunningTasks:           m.RunningTasks,
			GoroutineCount:         m.GoroutineCount,
		})
	}
	response.Success(w, &MetricSet{Total: set.Total, Items: items})
}

func (h *AgentRestfulApiHandler) Kick(r *restful.Request, w *restful.Response) {
	if err := h.svc.Kick(r.Request.Context(), r.PathParameter("id")); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}

func (h *AgentRestfulApiHandler) Echo(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Echo(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) DrainAgent(r *restful.Request, w *restful.Response) {
	in := &agent.DrainRequest{On: true}
	_ = r.ReadEntity(in)
	if err := h.svc.DrainAgent(r.Request.Context(), r.PathParameter("id"), in.On); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, map[string]any{"status": "ok", "on": in.On})
}

func (h *AgentRestfulApiHandler) CachePrune(r *restful.Request, w *restful.Response) {
	in := &agent.CachePruneRequest{}
	_ = r.ReadEntity(in)
	if in == nil {
		in = &agent.CachePruneRequest{}
	}
	in.AgentId = strings.TrimSpace(r.PathParameter("id"))
	if err := h.svc.CachePrune(r.Request.Context(), in); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, map[string]any{
		"status":    "ok",
		"agent_id":  in.AgentId,
		"namespace": in.Namespace,
		"scope":     in.Scope,
	})
}

func (h *AgentRestfulApiHandler) RepairOccupancy(r *restful.Request, w *restful.Response) {
	out, err := h.svc.RepairOccupancy(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) RepairOccupancyAll(r *restful.Request, w *restful.Response) {
	out, err := h.svc.RepairOccupancyAll(r.Request.Context())
	if err != nil {
		failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AgentRestfulApiHandler) PauseEnv(r *restful.Request, w *restful.Response) {
	in := &agent.PauseEnvRequest{}
	if err := r.ReadEntity(in); err != nil {
		failed(w, err)
		return
	}
	if strings.TrimSpace(in.Namespace) == "" {
		in.Namespace = nsFrom(r)
	}
	if err := h.svc.PauseEnv(r.Request.Context(), in); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}

func (h *AgentRestfulApiHandler) ResumeEnv(r *restful.Request, w *restful.Response) {
	in := &agent.ResumeEnvRequest{}
	if err := r.ReadEntity(in); err != nil {
		failed(w, err)
		return
	}
	if strings.TrimSpace(in.Namespace) == "" {
		in.Namespace = nsFrom(r)
	}
	if err := h.svc.ResumeEnv(r.Request.Context(), in); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}
