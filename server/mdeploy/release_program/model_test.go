package releaseprogram_test

import (
	"testing"

	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestCreateReleaseProgramRequestValidate(t *testing.T) {
	req := &releaseprogram.CreateReleaseProgramRequest{
		CreateReleaseProgramSpec: releaseprogram.CreateReleaseProgramSpec{
			Namespace:     "default",
			EnvironmentId: "env-1",
			SessionType:   releasesession.SESSION_CANARY,
		},
		Members: []releaseprogram.ProgramMemberSpec{
			{ServiceId: "svc-a", LaneId: "lane-a"},
		},
	}
	if err := req.Validate(); err == nil {
		t.Fatal("expected error for single member")
	}

	req.Members = append(req.Members, releaseprogram.ProgramMemberSpec{ServiceId: "svc-b", LaneId: "lane-b"})
	if err := req.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req.SessionType = releasesession.SESSION_DIRECT
	if err := req.Validate(); err == nil {
		t.Fatal("expected error for direct session type")
	}

	req.SessionType = releasesession.SESSION_CANARY
	req.Members = append(req.Members, releaseprogram.ProgramMemberSpec{ServiceId: "svc-a", LaneId: "lane-a"})
	if err := req.Validate(); err == nil {
		t.Fatal("expected error for duplicate member")
	}
}

func TestValidateEntryMember(t *testing.T) {
	members := []releaseprogram.ProgramMemberSpec{
		{ServiceId: "svc-a", LaneId: "lane-a"},
		{ServiceId: "svc-b", LaneId: "lane-b"},
	}
	if err := releaseprogram.ValidateEntryMember("svc-a", "lane-a", members); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := releaseprogram.ValidateEntryMember("svc-a", "", members); err == nil {
		t.Fatal("expected error when entry lane missing")
	}
	if err := releaseprogram.ValidateEntryMember("svc-x", "lane-a", members); err == nil {
		t.Fatal("expected error when entry not in members")
	}
}

func TestComputeOrderBlock(t *testing.T) {
	members := []releaseprogram.ProgramMemberProgress{
		{ProgramMember: releaseprogram.ProgramMember{ServiceId: "a", LaneId: "1", Order: 1}, MemberStatus: releaseprogram.MEMBER_STATUS_ACTIVE},
		{ProgramMember: releaseprogram.ProgramMember{ServiceId: "b", LaneId: "2", Order: 2}, MemberStatus: releaseprogram.MEMBER_STATUS_ACTIVE},
	}
	blocked, _ := releaseprogram.ComputeOrderBlock(members, members[1])
	if !blocked {
		t.Fatal("expected order block when prior member not verified")
	}
	members[0].Verified = true
	members[0].MemberStatus = releaseprogram.MEMBER_STATUS_VERIFIED
	blocked, _ = releaseprogram.ComputeOrderBlock(members, members[1])
	if blocked {
		t.Fatal("expected no block when prior member verified")
	}
}

func TestApplyPipelineLinkFields(t *testing.T) {
	spec := &releaseprogram.CreateReleaseProgramSpec{PipelineWaitToken: "p1|t1"}
	spec.ApplyPipelineLinkFields()
	if spec.PipelineTaskId != "p1" || spec.TaskId != "t1" {
		t.Fatalf("got %q %q", spec.PipelineTaskId, spec.TaskId)
	}
}

func TestComputeCompleteBlockReason(t *testing.T) {
	members := []releaseprogram.ProgramMemberProgress{
		{ProgramMember: releaseprogram.ProgramMember{ServiceId: "a", LaneId: "1"}, MemberStatus: releaseprogram.MEMBER_STATUS_ACTIVE},
		{ProgramMember: releaseprogram.ProgramMember{ServiceId: "b", LaneId: "2"}, Verified: true, MemberStatus: releaseprogram.MEMBER_STATUS_VERIFIED},
	}
	if reason := releaseprogram.ComputeCompleteBlockReason(members, false, false, false); reason == "" {
		t.Fatal("expected block reason for unverified member")
	}
	if reason := releaseprogram.ComputeCompleteBlockReason(members, true, true, false); reason != "" {
		t.Fatalf("expected no block with force, got %q", reason)
	}
	members[0].Verified = true
	members[0].MemberStatus = releaseprogram.MEMBER_STATUS_VERIFIED
	if reason := releaseprogram.ComputeCompleteBlockReason(members, false, false, false); reason != "" {
		t.Fatalf("expected no block when all verified and no entry, got %q", reason)
	}
	if reason := releaseprogram.ComputeCompleteBlockReason(members, false, true, false); reason == "" {
		t.Fatal("expected block when entry not synced")
	}
	if reason := releaseprogram.ComputeCompleteBlockReason(members, false, true, true); reason != "" {
		t.Fatalf("expected no block when entry synced, got %q", reason)
	}
}
