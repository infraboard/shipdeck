package apprelease

import (
	"testing"
	"time"
)

func TestBuildMemberExecutions_OpenedIsNotCompleted(t *testing.T) {
	rel := &ApplicationRelease{
		Members: []ReleaseMember{
			{ServiceId: "web"},
			{ServiceId: "api"},
			{ServiceId: "pay"},
		},
		Stages: []ReleaseStage{{
			StageKey: "env-test",
			Bindings: []ServiceBinding{
				{ServiceId: "web", SessionId: "s-web"},
				{ServiceId: "api", SessionId: "s-api"},
				{ServiceId: "pay", SessionId: "s-pay"},
			},
			ExecutionRef: &ExecutionRef{ReleaseProgramId: "prog-1"},
		}},
	}
	got := BuildMemberExecutions(rel, map[string]SessionExecSnap{
		"s-web": {Type: "direct", Status: "completed", Verified: true, CurrentPhase: "formal"},
		"s-api": {Type: "canary", Status: "awaiting_user", PhaseHint: "weight 50", CanaryWeight: 50},
		"s-pay": {Type: "gray", Status: "awaiting_user", ProgramId: "prog-1"},
	}, map[string]ProgramExecSnap{
		"prog-1": {Status: "running", SessionType: "gray"},
	})
	if len(got) != 3 {
		t.Fatalf("len=%d", len(got))
	}
	by := map[string]MemberExecutionView{}
	for _, v := range got {
		by[v.ServiceId] = v
	}
	if by["web"].SessionStatus != "completed" || by["web"].SessionType != "direct" || by["web"].ReleasePhase != "formal" {
		t.Fatalf("web=%+v", by["web"])
	}
	if by["api"].SessionStatus != "awaiting_user" || by["api"].SessionType != "canary" {
		t.Fatalf("opened session must not look completed: %+v", by["api"])
	}
	if by["web"].ProgramId != "" {
		t.Fatalf("single session must not inherit stage program: %+v", by["web"])
	}
	if by["pay"].ProgramId != "prog-1" || by["pay"].ProgramSessionType != "gray" {
		t.Fatalf("pay program=%+v", by["pay"])
	}
}

func TestBuildMemberExecutions_FormalTypeNotPhase(t *testing.T) {
	rel := &ApplicationRelease{
		Members: []ReleaseMember{{ServiceId: "web"}},
		Stages: []ReleaseStage{{
			StageKey: "env-prod",
			Bindings: []ServiceBinding{{ServiceId: "web", SessionId: "s-web"}},
		}},
	}
	got := BuildMemberExecutions(rel, map[string]SessionExecSnap{
		"s-web": {Type: "direct", FormalType: "canary", Status: "awaiting_user", CurrentPhase: "pre"},
	}, nil)
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].ReleasePhase != "pre" || got[0].SessionType != "direct" || got[0].FormalSessionType != "canary" {
		t.Fatalf("got=%+v", got[0])
	}
}

func TestBuildMemberExecutions_PurposeEndLine(t *testing.T) {
	rel := &ApplicationRelease{
		Members: []ReleaseMember{{ServiceId: "web"}},
		Stages: []ReleaseStage{{
			StageKey: "env-prod",
			Bindings: []ServiceBinding{{ServiceId: "web", SessionId: "s-web"}},
		}},
	}
	got := BuildMemberExecutions(rel, map[string]SessionExecSnap{
		"s-web": {
			Type:             "gray",
			Status:           "awaiting_user",
			CurrentPhase:     "gray",
			FinishedPhases:   []string{"pre"},
			WhitelistApplied: true,
			DeployCount:      1,
		},
	}, nil)
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	view := got[0]
	if view.ReleasePhase != "gray" || !view.WhitelistApplied || view.PhaseDeployCount != 1 || len(view.FinishedPhases) != 1 {
		t.Fatalf("purpose facts=%+v", view)
	}
}

func TestOverlayMemberRemediations_DoneIsNotSuccess(t *testing.T) {
	views := []MemberExecutionView{
		{StageKey: "env-test", ServiceId: "web", SessionStatus: "completed", PhaseHint: "本服务已办结"},
		{StageKey: "env-test", ServiceId: "api", SessionStatus: "completed"},
	}
	rems := []*ReleaseRemediation{{
		StageKey: "env-test",
		Status:   REMEDIATION_STATUS_IN_PROGRESS,
		Members: []RemediationMember{
			{ServiceId: "web", Status: MEMBER_REMEDIATION_DONE, ServiceDeployId: "dep-rb"},
			{ServiceId: "api", Status: MEMBER_REMEDIATION_ROLLING},
		},
	}}
	got := OverlayMemberRemediations(views, rems)
	if got[0].RemediationStatus != "done" || got[0].PhaseHint != "已按基线回滚" || got[0].RollbackDeployId != "dep-rb" {
		t.Fatalf("web overlay %+v", got[0])
	}
	if got[1].RemediationStatus != "rolling" || got[1].PhaseHint != "正在按基线回滚" {
		t.Fatalf("api overlay %+v", got[1])
	}
}

func TestOverlayMemberRemediations_AppliesToGrayPhase(t *testing.T) {
	views := []MemberExecutionView{
		{StageKey: "env-test", ServiceId: "pay", ReleasePhase: "gray", SessionStatus: "cancelled"},
	}
	rems := []*ReleaseRemediation{{
		StageKey: "env-test",
		Status:   REMEDIATION_STATUS_IN_PROGRESS,
		Members: []RemediationMember{
			{ServiceId: "pay", Status: MEMBER_REMEDIATION_FAILED, ServiceDeployId: "dep-rb"},
		},
	}}
	got := OverlayMemberRemediations(views, rems)
	if got[0].RemediationStatus != "failed" || got[0].RollbackDeployId != "dep-rb" {
		t.Fatalf("gray must overlay remediation: %+v", got[0])
	}
}

func TestOverlayMemberRemediations_MergesDeployFromSiblingRem(t *testing.T) {
	views := []MemberExecutionView{
		{StageKey: "env-test", ServiceId: "web", ReleasePhase: "formal"},
	}
	older := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	newer := older.Add(time.Minute)
	rems := []*ReleaseRemediation{
		{
			CreateAt: newer,
			StageKey: "env-test",
			Status:   REMEDIATION_STATUS_IN_PROGRESS,
			Members:  []RemediationMember{{ServiceId: "web", Status: MEMBER_REMEDIATION_FAILED}},
		},
		{
			CreateAt: older,
			StageKey: "env-test",
			Status:   REMEDIATION_STATUS_COMPLETED,
			Members: []RemediationMember{
				{ServiceId: "web", Status: MEMBER_REMEDIATION_DONE, ServiceDeployId: "dep-from-old"},
			},
		},
	}
	got := OverlayMemberRemediations(views, rems)
	if got[0].RemediationStatus != "failed" || got[0].RollbackDeployId != "dep-from-old" {
		t.Fatalf("should keep latest status but merge deploy link: %+v", got[0])
	}
}

func TestOverlayMemberRemediations_FillsSessionFromRemMember(t *testing.T) {
	views := []MemberExecutionView{
		{StageKey: "env-test", ServiceId: "web", SessionId: "old-sess"},
	}
	rems := []*ReleaseRemediation{{
		StageKey: "env-test",
		Status:   REMEDIATION_STATUS_IN_PROGRESS,
		Members: []RemediationMember{{
			ServiceId:       "web",
			Status:          MEMBER_REMEDIATION_DONE,
			SessionId:       "rb-sess",
			ServiceDeployId: "dep-rb",
		}},
	}}
	got := OverlayMemberRemediations(views, rems)
	if got[0].SessionId != "rb-sess" || got[0].RollbackDeployId != "dep-rb" {
		t.Fatalf("rem session should overlay for 原会话 link: %+v", got[0])
	}
}

func TestOverlayMemberRemediations_CompletedDoesNotOverlay(t *testing.T) {
	views := []MemberExecutionView{
		{
			StageKey:      "env-test",
			ServiceId:     "web",
			SessionId:     "fwd-sess",
			SessionStatus: "completed",
			PhaseHint:     "本服务已办结",
		},
	}
	rems := []*ReleaseRemediation{{
		StageKey: "env-test",
		Status:   REMEDIATION_STATUS_COMPLETED,
		Members: []RemediationMember{{
			ServiceId:       "web",
			Status:          MEMBER_REMEDIATION_DONE,
			SessionId:       "rb-sess",
			ServiceDeployId: "dep-rb",
		}},
	}}
	got := OverlayMemberRemediations(views, rems)
	if got[0].RemediationStatus != "" || got[0].RollbackDeployId != "" {
		t.Fatalf("completed rem must not overlay face: %+v", got[0])
	}
	if got[0].SessionId != "fwd-sess" || got[0].PhaseHint != "本服务已办结" {
		t.Fatalf("forward face must stay: %+v", got[0])
	}
}

func TestRemediationsEligibleForMemberOverlay_RequiresRollingBackStage(t *testing.T) {
	rel := &ApplicationRelease{
		Stages: []ReleaseStage{
			{StageKey: "env-test", Status: STAGE_STATUS_READY},
			{StageKey: "env-prod", Status: STAGE_STATUS_ROLLING_BACK},
		},
	}
	rems := []*ReleaseRemediation{
		{
			StageKey: "env-test",
			Status:   REMEDIATION_STATUS_IN_PROGRESS,
			Members:  []RemediationMember{{ServiceId: "web", Status: MEMBER_REMEDIATION_DONE}},
		},
		{
			StageKey: "env-prod",
			Status:   REMEDIATION_STATUS_IN_PROGRESS,
			Members:  []RemediationMember{{ServiceId: "web", Status: MEMBER_REMEDIATION_ROLLING}},
		},
	}
	got := RemediationsEligibleForMemberOverlay(rel, rems)
	if len(got) != 1 || got[0].StageKey != "env-prod" {
		t.Fatalf("only rolling_back stage rem eligible: %+v", got)
	}
	views := []MemberExecutionView{
		{StageKey: "env-test", ServiceId: "web", SessionStatus: "completed"},
		{StageKey: "env-prod", ServiceId: "web"},
	}
	over := OverlayMemberRemediations(views, got)
	if over[0].RemediationStatus != "" {
		t.Fatalf("ready stage must not overlay: %+v", over[0])
	}
	if over[1].RemediationStatus != "rolling" {
		t.Fatalf("rolling_back stage must overlay: %+v", over[1])
	}
}

func TestBuildMemberExecutions_Unopened(t *testing.T) {
	rel := &ApplicationRelease{
		Members: []ReleaseMember{{ServiceId: "web"}},
		Stages:  []ReleaseStage{{StageKey: "env-test", Bindings: []ServiceBinding{{ServiceId: "web"}}}},
	}
	got := BuildMemberExecutions(rel, nil, nil)
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].SessionId != "" || got[0].SessionStatus != "" || got[0].SessionType != "" {
		t.Fatalf("unopened must not invent type/status: %+v", got[0])
	}
}
