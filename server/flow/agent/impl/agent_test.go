package impl_test

import (
	"github.com/infraboard/shipdeck/server/flow/agent"
	"testing"
)

func TestQueryAgent(t *testing.T) {
	request := agent.NewQueryAgentRequest()
	request.PageRequest.PageNumber = 1
	request.PageRequest.PageSize = 10
	ins, err := svc.QueryAgent(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("query agent success, agent: %s", ins.String())
}

func TestCreateAgent(t *testing.T) {
	request := agent.NewCreateAgentRequest()
	request.Name = "local-agent"
	request.Description = "本地Agent, 用于测试"
	request.SetEnabled(true)
	request.SetMaxRunningTasks(10)
	request.AddFeature("docker_runner")
	request.SetEnv("local")

	ins, err := svc.CreateAgent(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("create agent success, agent id: %s", ins.Id)
}

func TestDescribeAgent(t *testing.T) {
	request := agent.NewDescribeAgentRequestByName("local-agent")
	ins, err := svc.DescribeAgent(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("describe agent success, agent: %s", ins.String())
}

func TestUpdateAgent(t *testing.T) {
	request := agent.NewUpdateAgentRequest()
	request.DescribeAgentRequest = *agent.NewDescribeAgentRequestByName("local-agent")
	request.CreateAgentRequest.Description = "本地Agent, 用于测试-update"
	ins, err := svc.UpdateAgent(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("update agent success, agent: %s", ins.String())
}

func TestDeleteAgent(t *testing.T) {
	request := agent.NewDeleteAgentRequestByName("local-agent")
	err := svc.DeleteAgent(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("delete agent success")
}
