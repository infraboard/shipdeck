package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"

	restful "github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/types"
)

type agentHTTPStub struct {
	deleted string
	delErr  error
}

func (s *agentHTTPStub) CreateAgent(context.Context, *agent.CreateAgentRequest) (*agent.Agent, error) {
	return nil, nil
}
func (s *agentHTTPStub) UpdateAgent(context.Context, *agent.UpdateAgentRequest) (*agent.Agent, error) {
	return nil, nil
}
func (s *agentHTTPStub) QueryAgent(context.Context, *agent.QueryAgentRequest) (*types.Set[*agent.Agent], error) {
	return types.New[*agent.Agent](), nil
}
func (s *agentHTTPStub) DescribeAgent(context.Context, *agent.DescribeAgentRequest) (*agent.Agent, error) {
	return nil, nil
}
func (s *agentHTTPStub) DeleteAgent(_ context.Context, in *agent.DeleteAgentRequest) error {
	if in != nil {
		s.deleted = in.Value
	}
	return s.delErr
}
func (s *agentHTTPStub) RunTask(context.Context, *task.Task) (*task.Task, error) { return nil, nil }
func (s *agentHTTPStub) CancelTask(context.Context, *agent.CancelTaskRequest) error {
	return nil
}
func (s *agentHTTPStub) DrainGateway(context.Context, bool) error { return nil }
func (s *agentHTTPStub) GatewaySelf(context.Context) *agent.GatewaySelf {
	return &agent.GatewaySelf{}
}
func (s *agentHTTPStub) Kick(context.Context, string) error { return nil }
func (s *agentHTTPStub) Echo(context.Context, string) (*agent.EchoResponse, error) {
	return &agent.EchoResponse{}, nil
}
func (s *agentHTTPStub) Explain(context.Context, *agent.ExplainRequest) (*agent.ExplainResult, error) {
	return &agent.ExplainResult{}, nil
}
func (s *agentHTTPStub) Runtime(context.Context, string) (*agent.AgentRuntime, error) {
	return &agent.AgentRuntime{}, nil
}
func (s *agentHTTPStub) RuntimeByEnv(context.Context, string, string) (*agent.EnvRuntime, error) {
	return &agent.EnvRuntime{}, nil
}
func (s *agentHTTPStub) GatewayBoard(context.Context, string) (*agent.GatewayBoard, error) {
	return &agent.GatewayBoard{}, nil
}
func (s *agentHTTPStub) Rebalance(context.Context, *agent.RebalanceRequest) (*agent.RebalanceResult, error) {
	return &agent.RebalanceResult{}, nil
}
func (s *agentHTTPStub) RepairOccupancy(context.Context, string) (*agent.RepairOccupancyResult, error) {
	return &agent.RepairOccupancyResult{}, nil
}
func (s *agentHTTPStub) RepairOccupancyAll(context.Context) ([]*agent.RepairOccupancyResult, error) {
	return nil, nil
}
func (s *agentHTTPStub) DrainAgent(context.Context, string, bool) error    { return nil }
func (s *agentHTTPStub) WorkspaceGC(context.Context, string, string) error { return nil }
func (s *agentHTTPStub) CachePrune(context.Context, *agent.CachePruneRequest) error {
	return nil
}
func (s *agentHTTPStub) PauseEnv(context.Context, *agent.PauseEnvRequest) error {
	return nil
}
func (s *agentHTTPStub) ResumeEnv(context.Context, *agent.ResumeEnvRequest) error {
	return nil
}

func serveAgent(h *AgentRestfulApiHandler) http.Handler {
	ws := new(restful.WebService)
	ws.Path("/agent")
	ws.Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/catalog").To(h.GetCatalog))
	ws.Route(ws.DELETE("/{id}").To(h.DeleteAgent))
	c := restful.NewContainer()
	c.Add(ws)
	return c
}

func TestGetCatalogHTTPHasOnlineAndDeleted(t *testing.T) {
	h := &AgentRestfulApiHandler{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/agent/catalog", nil)
	serveAgent(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	raw, _ := io.ReadAll(rec.Body)
	body := string(raw)
	if !strings.Contains(body, `"ONLINE"`) || !strings.Contains(body, agent.CodeAgentDeleted) {
		t.Fatalf("catalog missing ONLINE/AGENT_DELETED: %s", body)
	}
}

func TestDeleteAgentHTTPCallsService(t *testing.T) {
	stub := &agentHTTPStub{}
	h := &AgentRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/agent/ag-del", nil)
	serveAgent(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.deleted != "ag-del" {
		t.Fatalf("svc got %q", stub.deleted)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
}
