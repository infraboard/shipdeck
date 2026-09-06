package blueprint

import "testing"

func TestResolveEffectiveStageSpecs_FromStrings(t *testing.T) {
	specs := ResolveEffectiveStageSpecs(nil, []string{"dev", "prod"}, nil, ScenarioMultiApp)
	if len(specs) != 2 {
		t.Fatalf("len=%d", len(specs))
	}
	if specs[0].Code != "dev" || specs[0].Title == "" {
		t.Fatalf("spec0=%+v", specs[0])
	}
	if specs[0].Owner == nil {
		t.Fatal("expected owner from contract")
	}
}

func TestHydrateStageSpecsOnWrite_FromSpecs(t *testing.T) {
	spec := &BlueprintSpec{
		ScenarioName: ScenarioMultiApp,
		StageSpecs: []StageSpec{
			{Code: "test", Title: "自定义提测"},
			{Code: "prod"},
		},
	}
	HydrateStageSpecsOnWrite(spec)
	if len(spec.Stages) != 2 || spec.Stages[0] != "test" {
		t.Fatalf("stages=%v", spec.Stages)
	}
	if spec.StageSpecs[0].Title != "自定义提测" {
		t.Fatalf("title=%s", spec.StageSpecs[0].Title)
	}
}
