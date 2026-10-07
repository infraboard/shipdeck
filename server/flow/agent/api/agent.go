package api

import (
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *AgentRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, agent.DefaultAgentCatalog())
}

func (h *AgentRestfulApiHandler) QueryAgent(r *restful.Request, w *restful.Response) {
	req := agent.NewQueryAgentRequest()
	req.PageRequest = *request.NewPageRequestFromHTTP(r.Request)
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	// 解析查询参数?env_name=local&enabled=true&status=running&feature=aws_sam
	if envName := r.QueryParameter("env_name"); envName != "" {
		req.SetEnvName(envName)
	}
	if enabled := r.QueryParameter("enabled"); enabled != "" {
		switch enabled {
		case "true":
			req.SetEnabled(true)
		case "false":
			req.SetEnabled(false)
		}
	}
	if status := r.QueryParameter("status"); status != "" {
		req.SetStatus(agent.ParseSTATUSFromString(status))
	}
	if feature := r.QueryParameter("feature"); feature != "" {
		req.SetFeature(feature)
	}

	// 解析标签查询参数?label=env_name=local,status=running
	if label := r.QueryParameter("label"); label != "" {
		labels := strings.SplitSeq(label, ",")
		for label := range labels {
			parts := strings.Split(label, "=")
			if len(parts) != 2 {
				continue
			}
			key, value := parts[0], parts[1]
			req.SetLable(strings.TrimSpace(key), strings.TrimSpace(value))
		}
	}

	set, err := h.svc.QueryAgent(r.Request.Context(), req)
	if err != nil {
		failed(w, err)
		return
	}

	response.Success(w, set)
}

func (h *AgentRestfulApiHandler) DescribeAgent(r *restful.Request, w *restful.Response) {
	req := agent.NewDescribeAgentRequestById(r.PathParameter("id"))

	ins, err := h.svc.DescribeAgent(r.Request.Context(), req)
	if err != nil {
		failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *AgentRestfulApiHandler) DeleteAgent(r *restful.Request, w *restful.Response) {
	req := agent.NewDeleteAgentRequestById(r.PathParameter("id"))
	if err := h.svc.DeleteAgent(r.Request.Context(), req); err != nil {
		failed(w, err)
		return
	}
	response.Success(w, map[string]string{"status": "ok"})
}

func (h *AgentRestfulApiHandler) CreateAgent(r *restful.Request, w *restful.Response) {
	req := agent.NewCreateAgentRequest()

	err := r.ReadEntity(req)
	if err != nil {
		failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.CreateAgent(r.Request.Context(), req)
	if err != nil {
		failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *AgentRestfulApiHandler) UpdateAgent(r *restful.Request, w *restful.Response) {
	req := agent.NewUpdateAgentRequest()
	req.DescribeAgentRequest = *agent.NewDescribeAgentRequestById(r.PathParameter("id"))

	err := r.ReadEntity(&req.CreateAgentRequest)
	if err != nil {
		failed(w, err)
		return
	}
	// namespace 创建后不可由客户端修改，更新时保留原值（由 impl 从已有记录回填）

	ins, err := h.svc.UpdateAgent(r.Request.Context(), req)
	if err != nil {
		failed(w, err)
		return
	}

	response.Success(w, ins)
}

type AgentSet struct {
	Total int64          `json:"total" description:"总数"`
	Items []*agent.Agent `json:"items" description:"列表项"`
}

type MetricSet struct {
	Total int64                        `json:"total" description:"总数"`
	Items []*agent.AgentMetricSnapshot `json:"items" description:"指标快照列表"`
}
