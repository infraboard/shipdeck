package releaseprogram_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
)

func TestEntryAdmitNextHint(t *testing.T) {
	hint := releaseprogram.ComputeMemberNextHint(releaseprogram.ProgramMemberProgress{
		MemberStatus: releaseprogram.MEMBER_STATUS_VERIFIED,
		AdmitStatus:  gateway.AdmitStatusEffective,
	}, true)
	if hint != "已验证。入口规则已生效，办结时会标记删除" {
		t.Fatalf("hint=%s", hint)
	}
	empty := releaseprogram.ComputeMemberNextHint(releaseprogram.ProgramMemberProgress{
		MemberStatus: releaseprogram.MEMBER_STATUS_VERIFIED,
	}, true)
	if empty != "已验证。入口白名单还没保存，带标流量不会出现" {
		t.Fatalf("hint=%s", empty)
	}
}

func TestAggregateProgramStatus(t *testing.T) {
	members := []releaseprogram.ProgramMemberProgress{
		{MemberStatus: releaseprogram.MEMBER_STATUS_COMPLETED},
		{MemberStatus: releaseprogram.MEMBER_STATUS_COMPLETED},
	}
	if got := releaseprogram.AggregateProgramStatus(members); got != releaseprogram.PROGRAM_STATUS_COMPLETED {
		t.Fatalf("expected completed, got %s", got)
	}

	members[0].MemberStatus = releaseprogram.MEMBER_STATUS_FAILED
	if got := releaseprogram.AggregateProgramStatus(members); got != releaseprogram.PROGRAM_STATUS_FAILED {
		t.Fatalf("expected failed, got %s", got)
	}

	cancelled := []releaseprogram.ProgramMemberProgress{
		{MemberStatus: releaseprogram.MEMBER_STATUS_CANCELLED},
		{MemberStatus: releaseprogram.MEMBER_STATUS_CANCELLED},
	}
	if got := releaseprogram.AggregateProgramStatus(cancelled); got != releaseprogram.PROGRAM_STATUS_CANCELLED {
		t.Fatalf("expected cancelled, got %s", got)
	}
}

func TestMemberNeedsVerificationCompletedWithoutVerified(t *testing.T) {
	members := []releaseprogram.ProgramMemberProgress{
		{
			ProgramMember: releaseprogram.ProgramMember{ServiceId: "a", LaneId: "1", Order: 1},
			MemberStatus:  releaseprogram.MEMBER_STATUS_COMPLETED,
			Verified:      false,
		},
		{
			ProgramMember: releaseprogram.ProgramMember{ServiceId: "b", LaneId: "2", Order: 2},
		},
	}
	blocked, _ := releaseprogram.ComputeOrderBlock(members, members[1])
	if !blocked {
		t.Fatal("expected order block when prior member completed but not verified")
	}
}

func TestComputeCompleteBlockReasonFailedMember(t *testing.T) {
	members := []releaseprogram.ProgramMemberProgress{
		{ProgramMember: releaseprogram.ProgramMember{ServiceId: "a", LaneId: "1"}, MemberStatus: releaseprogram.MEMBER_STATUS_FAILED},
	}
	if reason := releaseprogram.ComputeCompleteBlockReason(members, false); reason == "" {
		t.Fatal("expected block reason for failed member")
	}
}

func TestEntrySessionActive(t *testing.T) {
	program := &releaseprogram.ReleaseProgram{
		CreateReleaseProgramSpec: releaseprogram.CreateReleaseProgramSpec{
			EntryServiceId: "gw",
			EntryLaneId:    "lane",
		},
	}
	verified := []releaseprogram.ProgramMemberProgress{
		{
			ProgramMember: releaseprogram.ProgramMember{ServiceId: "gw", LaneId: "lane"},
			MemberStatus:  releaseprogram.MEMBER_STATUS_VERIFIED,
		},
	}
	if !releaseprogram.EntrySessionActive(program, verified) {
		t.Fatal("verified entry session is still injectable")
	}
	done := []releaseprogram.ProgramMemberProgress{
		{
			ProgramMember: releaseprogram.ProgramMember{ServiceId: "gw", LaneId: "lane"},
			MemberStatus:  releaseprogram.MEMBER_STATUS_COMPLETED,
			Verified:      true,
		},
	}
	if releaseprogram.EntrySessionActive(program, done) {
		t.Fatal("completed entry session cannot sync x-release-tag")
	}
	if reason := releaseprogram.ComputeCompleteBlockReason(done, false); reason != "" {
		t.Fatalf("completed members must not block complete on missing tag, got %q", reason)
	}
}
