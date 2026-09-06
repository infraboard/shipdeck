package blueprint

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

func TestNormalizePipelinePlans_InfersAndDedups(t *testing.T) {
	plans := []*pipeline.RunPipelineRequest{
		{
			Labels: map[string]string{
				LabelBlueprintEntity: "pay",
				LabelBlueprintStage:  "dev",
			},
		},
		{
			Labels: map[string]string{LabelBlueprintPlanKey: "pay@test"},
		},
	}
	if err := NormalizePipelinePlans(plans); err != nil {
		t.Fatal(err)
	}
	if plans[0].Labels[LabelBlueprintPlanKey] != "pay@dev" {
		t.Fatalf("got %s", plans[0].Labels[LabelBlueprintPlanKey])
	}
	plans = append(plans, &pipeline.RunPipelineRequest{
		Labels: map[string]string{LabelBlueprintPlanKey: "pay@dev"},
	})
	if err := NormalizePipelinePlans(plans); err == nil {
		t.Fatal("expected duplicate key error")
	}
}

func TestBuildPlanRunRequest_SetsNamespaceAndRef(t *testing.T) {
	bp := &Blueprint{
		ID: "bp-1",
		BlueprintSpec: BlueprintSpec{
			Namespace:    "ns-a",
			ScenarioName: ScenarioMultiApp,
			PipelinePlans: []*pipeline.RunPipelineRequest{
				{
					TemplateId: "tpl-1",
					Labels: map[string]string{
						LabelBlueprintPlanKey: "pay@dev",
					},
					Params: pipeline.PipelineRunParams{
						{Name: "git_branch", Value: "main"},
					},
				},
			},
		},
	}
	req, err := BuildPlanRunRequest(bp, "pay@dev", map[string]any{"env_name": "dev"})
	if err != nil {
		t.Fatal(err)
	}
	if req.Namespace != "ns-a" || req.RefBlueprintId != "bp-1" {
		t.Fatalf("ns/ref=%s/%s", req.Namespace, req.RefBlueprintId)
	}
	if req.Labels[LabelBlueprintScenario] != ScenarioMultiApp {
		t.Fatalf("labels=%v", req.Labels)
	}
	if PlanParamValue(req, "env_name") != "dev" {
		t.Fatalf("params=%v", req.Params)
	}
}

func TestPreviewBlueprintPlans_Ready(t *testing.T) {
	resp, err := PreviewBlueprintPlans(ScenarioMultiApp, map[string]any{
		"publish_type": PublishTypeRegular,
		"default_templates": map[string]any{
			"dev": "tpl-d", "test": "tpl-t", "prod": "tpl-p",
		},
		"apps": []any{
			map[string]any{
				"app_id": "a1", "app_name": "pay",
				"dev_branch": "feat", "test_branch": "rel",
				"dev_env": "dev", "test_env": "test", "prod_env": "prod",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Ready || len(resp.Items) != 3 {
		t.Fatalf("ready=%v items=%d", resp.Ready, len(resp.Items))
	}
	if resp.Items[0].PlanKey != "pay@dev" {
		t.Fatalf("plan_key=%s", resp.Items[0].PlanKey)
	}
}

func TestExpandScenarioPlans(t *testing.T) {
	plans, err := ExpandScenarioPlans("default", ScenarioMultiApp, map[string]any{
		"stages": []any{"dev", "test"},
		"default_templates": map[string]any{
			"dev": "tpl-d", "test": "tpl-t",
		},
		"admission_templates": map[string]any{"test": "tpl-adm"},
		"apps": []any{
			map[string]any{
				"app_id": "a1", "app_name": "pay",
				"dev_branch": "feat", "test_branch": "rel",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// main×2 + admission(test)×1
	if len(plans) != 3 {
		t.Fatalf("len=%d", len(plans))
	}
	if plans[0].TemplateId == "" || plans[0].Namespace != "default" {
		t.Fatalf("%+v", plans[0])
	}
	var adm bool
	for _, p := range plans {
		if p.Labels[LabelBlueprintPlanRole] == PlanRoleAdmission {
			adm = true
			if PlanKeyFromRunRequest(p) != "pay@test-admission" {
				t.Fatalf("adm key=%s", PlanKeyFromRunRequest(p))
			}
		}
	}
	if !adm {
		t.Fatal("expected admission plan")
	}
}

func TestExpandScenarioPlans_ProdRequiresAdmission(t *testing.T) {
	_, err := ExpandScenarioPlans("default", ScenarioMultiApp, map[string]any{
		"stages": []any{"dev", "test", "prod"},
		"default_templates": map[string]any{
			"dev": "tpl-d", "test": "tpl-t", "prod": "tpl-p",
		},
		"apps": []any{
			map[string]any{
				"app_id": "a1", "app_name": "pay",
				"dev_branch": "feat", "test_branch": "rel",
			},
		},
	})
	if err == nil {
		t.Fatal("expected prod admission required")
	}
}

func TestValidateStageGate_PreviousRequired(t *testing.T) {
	bp := &Blueprint{
		BlueprintSpec: BlueprintSpec{
			Stages: []string{"dev", "test"},
			PipelinePlans: []*pipeline.RunPipelineRequest{
				{Labels: map[string]string{
					LabelBlueprintPlanKey: "pay@dev", LabelBlueprintEntity: "pay", LabelBlueprintStage: "dev", LabelBlueprintPlanRole: PlanRoleMain,
				}},
				{Labels: map[string]string{
					LabelBlueprintPlanKey: "pay@test", LabelBlueprintEntity: "pay", LabelBlueprintStage: "test", LabelBlueprintPlanRole: PlanRoleMain,
				}},
			},
		},
	}
	g := ValidateStageGate(bp, "pay@test")
	if !g.Blocked {
		t.Fatal("test should block without dev success")
	}
	bp.RefPipelineTasks = []*pipeline.PipelineTask{
		{
			Id: "r1",
			RunPipelineRequest: &pipeline.RunPipelineRequest{
				Labels: map[string]string{LabelBlueprintPlanKey: "pay@dev"},
			},
			PipelineTaskStatus: &pipeline.PipelineTaskStatus{Status: pipeline.STATUS_SUCCESS},
		},
	}
	g = ValidateStageGate(bp, "pay@test")
	if g.Blocked {
		t.Fatalf("should pass: %s", g.Reason)
	}
}

func TestResolveOutcomeFromRefPipelines(t *testing.T) {
	o := ResolveOutcomeFromRefPipelines(nil, 2)
	if o != OUTCOME_ABORTED {
		t.Fatal(o)
	}
}

func TestResolveOutcomeIgnoresAdmissionPlanCount(t *testing.T) {
	now := time.Now()
	mk := func(key string, st pipeline.STATUS, role string) *pipeline.PipelineTask {
		return &pipeline.PipelineTask{
			PipelineTaskStatus: &pipeline.PipelineTaskStatus{Status: st, StartAt: now},
			RunPipelineRequest: &pipeline.RunPipelineRequest{
				Labels: map[string]string{
					LabelBlueprintPlanKey:  key,
					LabelBlueprintPlanRole: role,
					LabelBlueprintEntity:   "pay",
					LabelBlueprintStage:    "prod",
				},
			},
		}
	}
	// 3 主计划全成功 + 未跑的 admission 不应阻止 success
	rec := &Blueprint{
		BlueprintSpec: BlueprintSpec{
			Stages: []string{"dev", "test", "prod"},
			InputParams: map[string]any{
				"apps": []any{map[string]any{"app_id": "1", "app_name": "pay"}},
			},
			PipelinePlans: []*pipeline.RunPipelineRequest{
				{Labels: map[string]string{LabelBlueprintPlanKey: "pay@dev", LabelBlueprintPlanRole: PlanRoleMain}},
				{Labels: map[string]string{LabelBlueprintPlanKey: "pay@test", LabelBlueprintPlanRole: PlanRoleMain}},
				{Labels: map[string]string{LabelBlueprintPlanKey: "pay@prod", LabelBlueprintPlanRole: PlanRoleMain}},
				{Labels: map[string]string{LabelBlueprintPlanKey: "pay@prod-admission", LabelBlueprintPlanRole: PlanRoleAdmission}},
			},
		},
		RefPipelineTasks: []*pipeline.PipelineTask{
			mk("pay@dev", pipeline.STATUS_SUCCESS, PlanRoleMain),
			mk("pay@test", pipeline.STATUS_SUCCESS, PlanRoleMain),
			mk("pay@prod", pipeline.STATUS_SUCCESS, PlanRoleMain),
		},
	}
	if n := MainPlanCount(rec); n != 3 {
		t.Fatalf("MainPlanCount=%d want 3", n)
	}
	if o := ResolveOutcomeOnClose(rec, nil); o != OUTCOME_SUCCESS {
		t.Fatalf("outcome=%s want success", o)
	}
	// admission 失败 → failed
	rec.RefPipelineTasks = append(rec.RefPipelineTasks, mk("pay@prod-admission", pipeline.STATUS_FAILED, PlanRoleAdmission))
	if o := ResolveOutcomeOnClose(rec, nil); o != OUTCOME_FAILED {
		t.Fatalf("outcome=%s want failed", o)
	}
}

func TestReleaseStagesForPublishType(t *testing.T) {
	if len(ReleaseStagesForPublishType(PublishTypeHotfix)) != 2 {
		t.Fatal("hotfix")
	}
}

func TestBuildPlanRunPreview_P1Fields(t *testing.T) {
	now := time.Now()
	rec := &Blueprint{
		BlueprintSpec: BlueprintSpec{
			Namespace: "default",
			Status:    STATUS_RUNNING,
			Stages:    []string{"dev", "prod"},
			PipelinePlans: []*pipeline.RunPipelineRequest{
				{
					TemplateId: "tpl-dev",
					Params: pipeline.PipelineRunParams{
						{Name: "app_id", Value: "1"},
						{Name: "env_name", Value: "dev"},
					},
					Labels: map[string]string{
						LabelBlueprintPlanKey: "pay@dev", LabelBlueprintEntity: "pay",
						LabelBlueprintStage: "dev", LabelBlueprintPlanRole: PlanRoleMain,
					},
				},
				{
					TemplateId: "tpl-prod",
					Params: pipeline.PipelineRunParams{
						{Name: "app_id", Value: "1"},
						{Name: "env_name", Value: "prod"},
					},
					Labels: map[string]string{
						LabelBlueprintPlanKey: "pay@prod", LabelBlueprintEntity: "pay",
						LabelBlueprintStage: "prod", LabelBlueprintPlanRole: PlanRoleMain,
					},
				},
				{
					TemplateId: "tpl-adm",
					Params: pipeline.PipelineRunParams{
						{Name: "app_id", Value: "1"},
						{Name: "env_name", Value: "prod"},
					},
					Labels: map[string]string{
						LabelBlueprintPlanKey: "pay@prod-admission", LabelBlueprintEntity: "pay",
						LabelBlueprintStage: "prod", LabelBlueprintPlanRole: PlanRoleAdmission,
					},
				},
			},
		},
		RefPipelineTasks: []*pipeline.PipelineTask{
			{
				PipelineTaskStatus: &pipeline.PipelineTaskStatus{Status: pipeline.STATUS_SUCCESS, StartAt: now},
				RunPipelineRequest: &pipeline.RunPipelineRequest{Labels: map[string]string{
					LabelBlueprintPlanKey: "pay@dev", LabelBlueprintPlanRole: PlanRoleMain,
					LabelBlueprintEntity: "pay", LabelBlueprintStage: "dev",
				}},
			},
		},
	}
	// prod 主计划：准入未跑 → AdmissionBlocked + GateBlocked
	prev, err := BuildPlanRunPreview(rec, "pay@prod")
	if err != nil {
		t.Fatal(err)
	}
	if !prev.AdmissionBlocked || !prev.GateBlocked || prev.Ready {
		t.Fatalf("admission/gate: %+v", prev)
	}
	// dev 已成功 → AwaitingConfirm
	prevDev, err := BuildPlanRunPreview(rec, "pay@dev")
	if err != nil {
		t.Fatal(err)
	}
	if !prevDev.AwaitingConfirm {
		t.Fatalf("expect awaiting confirm: %+v", prevDev)
	}
	// 缺参
	bad := &Blueprint{BlueprintSpec: BlueprintSpec{
		PipelinePlans: []*pipeline.RunPipelineRequest{{
			Labels: map[string]string{LabelBlueprintPlanKey: "x@dev", LabelBlueprintEntity: "x", LabelBlueprintStage: "dev"},
		}},
	}}
	prevBad, err := BuildPlanRunPreview(bad, "x@dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(prevBad.MissingParams) == 0 || prevBad.Ready {
		t.Fatalf("missing params: %+v", prevBad)
	}
}

func TestNotifyPipelineTerminal_HandlerErrorNoPanic(t *testing.T) {
	RegisterPipelineTerminalHandler(func(ctx context.Context, ev PipelineTerminalEvent) error {
		return context.Canceled
	})
	t.Cleanup(func() { RegisterPipelineTerminalHandler(nil) })
	NotifyPipelineTerminal(context.TODO(), &pipeline.PipelineTask{
		Id:             "p1",
		RefBlueprintId: "bp-err",
		RunPipelineRequest: &pipeline.RunPipelineRequest{
			Namespace: "default",
		},
		PipelineTaskStatus: &pipeline.PipelineTaskStatus{
			Status: pipeline.STATUS_FAILED,
		},
	})
}
