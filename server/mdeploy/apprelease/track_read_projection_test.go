package apprelease

import (
	"encoding/json"
	"testing"
)

func run(subject string, status string, superseded bool) TrackRun {
	return TrackRun{Subject: subject, Status: status, Superseded: superseded}
}

// 真实形状：同一主体先失败后通过（同轮），再换制品后整轮作废。
func TestLatestRunPerSubjectKeepsLastNonSuperseded(t *testing.T) {
	runs := []TrackRun{
		run("svc-a", "failed", false),
		run("svc-b", "failed", false),
		run("svc-a", "passed", false), // 同主体后写覆盖先写 ✓
		run("svc-a", "failed", true),  // 作废轮次不参与 ✓
		run("svc-b", "passed", true),  // 作废轮次不参与 ✓
	}
	got := LatestRunPerSubject(runs)
	if len(got) != 2 {
		t.Fatalf("want 2 rows (latest per subject), got %d: %+v", len(got), got)
	}
	if got[0].Subject != "svc-b" || got[0].Status != "failed" {
		t.Errorf("order must be preserved; got first=%+v", got[0])
	}
	if got[1].Subject != "svc-a" || got[1].Status != "passed" {
		t.Errorf("svc-a must keep the LAST non-superseded run; got %+v", got[1])
	}
}

// 全部作废 ⇒ 详情不带运行（作废轮次不得冒充当前结果）。
func TestLatestRunPerSubjectDropsFullySuperseded(t *testing.T) {
	got := LatestRunPerSubject([]TrackRun{
		run("svc-a", "passed", true),
		run("svc-b", "passed", true),
	})
	if len(got) != 0 {
		t.Fatalf("fully superseded track must carry no runs, got %+v", got)
	}
}

// 缺省主体（平台级套件）不参与按主体去重：后端按主体取用时取不到它们，不能顺手删掉。
func TestLatestRunPerSubjectKeepsSubjectlessRuns(t *testing.T) {
	got := LatestRunPerSubject([]TrackRun{
		run("", "passed", false),
		run("", "failed", false),
	})
	if len(got) != 2 {
		t.Fatalf("subjectless runs must all be kept, got %d", len(got))
	}
}

func stageWith(key string, tracks []ReleaseStageTrack) ReleaseStage {
	return ReleaseStage{StageKey: key, Tracks: tracks, Phases: []ReleasePhase{
		{Phase: "gray", Tracks: []ReleaseStageTrack{{TrackKey: "api", Runs: []TrackRun{run("svc-a", "passed", false)}}}},
	}}
}

// 只有焦点阶段带 tracks；其余阶段清空（模板只渲染焦点阶段 ✓）。
// 顺带钉住：副本不得改写入参（写路径还拿着 rel ✓）。
func TestProjectTrackReadsOnlyFocusStageCarriesTracks(t *testing.T) {
	stages := []ReleaseStage{
		stageWith("env-a", []ReleaseStageTrack{{TrackKey: "api", Runs: []TrackRun{run("svc-a", "passed", false)}}}),
		stageWith("env-b", []ReleaseStageTrack{{TrackKey: "e2e", Runs: []TrackRun{run("svc-a", "passed", false)}}}),
		stageWith("env-c", nil),
	}
	got := ProjectTrackReads(stages, "env-b")
	if got.FocusStageKey != "env-b" {
		t.Fatalf("focus stage key must be echoed, got %q", got.FocusStageKey)
	}
	if len(got.Stages) != 3 {
		t.Fatalf("stage count must be preserved, got %d", len(got.Stages))
	}
	for _, s := range got.Stages {
		switch s.StageKey {
		case "env-b":
			if len(s.Tracks) != 1 || s.Tracks[0].TrackKey != "e2e" {
				t.Errorf("focus stage must keep its tracks, got %+v", s.Tracks)
			}
			// 焦点阶段：已废弃的 phases[].tracks 要**留着**（phaseOpenBlock 读 status/required ✓）。
			if len(s.Phases) != 1 || len(s.Phases[0].Tracks) != 1 {
				t.Errorf("focus stage must keep phases[].tracks, got %+v", s.Phases)
			}
		default:
			if len(s.Tracks) != 0 {
				t.Errorf("stage %s must not carry tracks, got %+v", s.StageKey, s.Tracks)
			}
			if len(s.Phases) != 1 || len(s.Phases[0].Tracks) != 0 {
				t.Errorf("stage %s must drop phases[].tracks, got %+v", s.StageKey, s.Phases)
			}
		}
	}
	// 反证：入参 rel 必须原样保留（否则写路径会丢数据 ✗）。
	if len(stages[0].Tracks) != 1 || len(stages[1].Tracks) != 1 {
		t.Errorf("input stages must not be mutated, got %+v", stages)
	}
	if len(stages[0].Phases[0].Tracks) != 1 {
		t.Errorf("input phases[].tracks must not be mutated, got %+v", stages[0].Phases[0].Tracks)
	}
}

// 焦点阶段被折叠过才给出「历次运行」入口依据。
func TestProjectTrackReadsReportsFolded(t *testing.T) {
	tracks := []ReleaseStageTrack{{TrackKey: "api", Runs: []TrackRun{
		run("svc-a", "failed", false),
		run("svc-a", "passed", false),
	}}}
	got := ProjectTrackReads([]ReleaseStage{{StageKey: "env-a", Tracks: tracks}}, "env-a")
	if !got.Folded {
		t.Fatalf("dropping a run must report folded=true")
	}
	if len(got.Stages[0].Tracks[0].Runs) != 1 {
		t.Fatalf("focus track must keep 1 run, got %+v", got.Stages[0].Tracks[0].Runs)
	}

	// 未丢运行 ⇒ folded=false（前端不给多余入口）。
	only := []ReleaseStage{{StageKey: "env-a", Tracks: []ReleaseStageTrack{
		{TrackKey: "api", Runs: []TrackRun{run("svc-a", "passed", false)}},
	}}}
	if ProjectTrackReads(only, "env-a").Folded {
		t.Fatalf("nothing dropped must report folded=false")
	}
}

// 空 focus（调用方没指定）⇒ 一个阶段的 tracks 都不下发。
func TestProjectTrackReadsEmptyFocusDropsAllTracks(t *testing.T) {
	stages := []ReleaseStage{stageWith("env-a", []ReleaseStageTrack{{TrackKey: "api"}})}
	got := ProjectTrackReads(stages, "")
	for _, s := range got.Stages {
		if len(s.Tracks) != 0 {
			t.Fatalf("empty focus must drop all tracks, got %+v", s.Tracks)
		}
	}
}

// 详情读投影：空焦点回落 current_stage_key；陈旧/不存在焦点也回落并回显实际生效值。
func TestApplyTrackReadProjectionFallsBackToCurrentStage(t *testing.T) {
	rel := &ApplicationRelease{
		CurrentStageKey: "env-b",
		Stages: []ReleaseStage{
			stageWith("env-a", []ReleaseStageTrack{{TrackKey: "api"}}),
			stageWith("env-b", []ReleaseStageTrack{{TrackKey: "e2e"}}),
		},
	}
	out := ApplyTrackReadProjection(&ApplicationReleaseDetail{ApplicationRelease: rel}, "")
	if out.TracksStageKey != "env-b" {
		t.Fatalf("empty focus must fall back to current_stage_key, got %q", out.TracksStageKey)
	}
	if len(out.Stages[1].Tracks) != 1 || len(out.Stages[0].Tracks) != 0 {
		t.Fatalf("only current stage may carry tracks, got %+v", out.Stages)
	}

	// 陈旧 stage_key（阶段已被删掉）不得把整页打成错误，回落并回显 ✓。
	stale := ApplyTrackReadProjection(&ApplicationReleaseDetail{ApplicationRelease: rel}, "env-gone")
	if stale.TracksStageKey != "env-b" {
		t.Fatalf("stale focus must fall back, got %q", stale.TracksStageKey)
	}
	if stale.TracksFolded {
		t.Fatalf("nothing folded must report folded=false")
	}
}

// 读投影不得改写入参 rel（写路径随后还要 saveRelease 它 ✗）。
func TestApplyTrackReadProjectionDoesNotMutateRelease(t *testing.T) {
	rel := &ApplicationRelease{
		CurrentStageKey: "env-a",
		Stages: []ReleaseStage{
			stageWith("env-a", []ReleaseStageTrack{{TrackKey: "api", Runs: []TrackRun{run("svc-a", "failed", false), run("svc-a", "passed", false)}}}),
			stageWith("env-b", []ReleaseStageTrack{{TrackKey: "e2e"}}),
		},
	}
	out := ApplyTrackReadProjection(&ApplicationReleaseDetail{ApplicationRelease: rel}, "env-a")
	if !out.TracksFolded {
		t.Fatalf("dropping a run must report folded=true")
	}
	if len(rel.Stages[0].Tracks[0].Runs) != 2 || len(rel.Stages[1].Tracks) != 1 {
		t.Fatalf("input release must stay untouched, got %+v", rel.Stages)
	}
	if out.ApplicationRelease == rel {
		t.Fatalf("projection must swap in a response shell, not alias the stored release")
	}
}

// 投影必须真的把 186 条收到「每主体一条」（用真实形状的体量做一次端到端断言）。
func TestProjectTrackReadsShrinksRealisticPayload(t *testing.T) {
	runs := make([]TrackRun, 0, 81)
	for i := 0; i < 81; i++ {
		runs = append(runs, TrackRun{
			Subject: []string{"svc-a", "svc-b", "svc-c"}[i%3],
			Status:  "failed",
			Note:    "some note that used to bloat the payload",
			Report:  &TrackReport{Summary: "通过 1，失败 0", RawRef: "osf://bucket/key"},
		})
	}
	stages := []ReleaseStage{{StageKey: "env-a", Tracks: []ReleaseStageTrack{{TrackKey: "api", Runs: runs}}}}
	got := ProjectTrackReads(stages, "env-a")

	before, err := json.Marshal(stages)
	if err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(got.Stages)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Stages[0].Tracks[0].Runs) != 3 {
		t.Fatalf("want 3 rows (one per subject), got %d", len(got.Stages[0].Tracks[0].Runs))
	}
	if len(after) >= len(before) {
		t.Fatalf("projection must shrink payload: before=%d after=%d", len(before), len(after))
	}
}
