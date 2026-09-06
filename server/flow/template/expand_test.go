package template

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestExpandToRunPipelineRequest(t *testing.T) {
	strict := true
	tpl := &Template{
		ID: "tpl-1",
		TemplateSpec: TemplateSpec{
			Namespace:        "default",
			Name:             "demo",
			Catalog:          "golang",
			Strict:           &strict,
			Enabled:          boolPtr(true),
			TimeoutSecond:    1800,
			ConcurrencyGroup: "prod-deploy",
			Params: []*job.RunParam{
				{Name: "env", Value: "dev", Required: true},
				{Name: "branch", Value: "main"},
			},
			Labels: map[string]string{"owner": "platform"},
			Tasks: []*task.Task{
				{TaskSpec: task.TaskSpec{
					Name: "build", NodeName: "build", RefJobName: "build-job",
					AgentLable: map[string]string{"env_name": "dev"},
				}},
				{TaskSpec: task.TaskSpec{
					Name: "deploy", NodeName: "deploy", RefJobName: "deploy-job",
					DependsTasks: []string{"build"},
					AgentLable:   map[string]string{"env_name": "dev"},
				}},
			},
		},
	}
	req, err := ExpandToRunPipelineRequest(context.Background(), tpl, &ExpandOptions{
		ParamOverlay:   map[string]any{"env": "prod"},
		LabelOverlay:   map[string]string{"trigger": "cron"},
		SkipJobHydrate: true, // 单测不连 Job 服务
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.TemplateId != "tpl-1" || len(req.Tasks) != 2 {
		t.Fatalf("template_id/tasks: %+v", req)
	}
	if req.Tasks[0].NodeName != "build" {
		t.Fatalf("node_name=%q", req.Tasks[0].NodeName)
	}
	pm := req.Params.ToMap()
	if pm["env"] != "prod" || pm["branch"] != "main" {
		t.Fatalf("params=%v", pm)
	}
	if req.Labels["template_catalog"] != "golang" || req.Labels["trigger"] != "cron" {
		t.Fatalf("labels=%v", req.Labels)
	}
	if req.TimeoutSecond != 1800 {
		t.Fatalf("timeout_second=%d", req.TimeoutSecond)
	}
	if req.ConcurrencyGroup != "prod-deploy" {
		t.Fatalf("concurrency_group=%q", req.ConcurrencyGroup)
	}
}

func TestMergePipelineRunParams(t *testing.T) {
	decls := []*job.RunParam{{Name: "a", Value: "1"}, {Name: "b", Value: "2"}}
	m := MergePipelineRunParams(decls, map[string]any{"b": "x"}, map[string]any{"c": "3"})
	if m["a"] != "1" || m["b"] != "x" || m["c"] != "3" {
		t.Fatalf("%v", m)
	}
}

func boolPtr(v bool) *bool { return &v }
