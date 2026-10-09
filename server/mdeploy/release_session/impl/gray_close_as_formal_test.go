package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// 灰度会话在主版本槽已承接全量流量时办结：必须落成「正式 + 已办结」的字段。
//
// 真实踩到：演示商城 2026-10-08 的 shop-api —— 会话已办结、线上已是本场版本，
// 但 release_phase 还是 gray ⇒ 发版单那一行显示「灰度白名单验证」，整个阶段的
// 当前阶段判定被拖回 gray（用户看到的就是"还剩 1 个没进正式"）。
func TestCloseGrayAsFormal_LandsOnFormal(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			ReleasePhase: "gray",
			SessionType:  releasesession.SESSION_GRAY,
			DeployUnitId: "unit-should-be-cleared",
		},
		Progress: releasesession.SessionProgress{
			FormalSessionType: string(releasesession.SESSION_CANARY),
			FinishedPhases:    []string{"pre"},
			GrayVerified:      true,
			CanaryWeight:      100,
		},
	}
	closeGrayAsFormal(sess)

	if sess.ReleasePhase != "formal" {
		t.Fatalf("phase=%q, want formal", sess.ReleasePhase)
	}
	if sess.SessionType != releasesession.SESSION_CANARY {
		t.Fatalf("session_type=%q, want canary（正式阶段的类型就是正式方式）", sess.SessionType)
	}
	if !releasesession.HasFinishedPhase(sess.Progress.FinishedPhases, "gray") {
		t.Fatalf("finished_phases=%v, want 含 gray", sess.Progress.FinishedPhases)
	}
	if !sess.Progress.Verified {
		t.Fatalf("办结行要显示「验证已通过」，Verified 必须为真")
	}
	if sess.Progress.PhaseHint != releasesession.PhaseHintVerified {
		t.Fatalf("phase_hint=%q, want %q", sess.Progress.PhaseHint, releasesession.PhaseHintVerified)
	}
	// 多槽会话不带单槽部署单元（与 applyNextPhase 对 canary 的处理一致）。
	if sess.DeployUnitId != "" {
		t.Fatalf("canary 会话不该带 deploy_unit_id, got %q", sess.DeployUnitId)
	}
}

// 重复结束线不叠加（幂等）：同一阶段只记一次，避免 finished_phases 长出 ["pre","gray","gray"]。
func TestCloseGrayAsFormal_IdempotentFinishedPhases(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{ReleasePhase: "gray"},
		Progress: releasesession.SessionProgress{
			FormalSessionType: string(releasesession.SESSION_DIRECT),
			FinishedPhases:    []string{"pre", "gray"},
		},
	}
	closeGrayAsFormal(sess)
	n := 0
	for _, ph := range sess.Progress.FinishedPhases {
		if ph == "gray" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("finished_phases=%v, want 只记一次 gray", sess.Progress.FinishedPhases)
	}
	if sess.SessionType != releasesession.SESSION_DIRECT {
		t.Fatalf("session_type=%q, want direct", sess.SessionType)
	}
}

// 终态会话不再被**例行**灰度槽同步改写 Message/PhaseHint。
//
// DescribeAdmit 是读接口，但它也调 syncGrayTagSlot —— 实测已办结/已取消的会话
// 因此被写成「灰度规则已删除，带标请求不再进入临时槽」，发版单那一行就显示成
// 一句灰度槽提示，而不是「发布成功 / 已取消」。
//
// 用例故意不给可用 DB：一旦守卫失效，syncGrayTagSlot 会走到 saveSession 并炸掉。
func TestSyncGrayTagSlot_SkipsTerminalSession(t *testing.T) {
	for _, status := range []releasesession.SESSION_STATUS{
		releasesession.SESSION_STATUS_COMPLETED,
		releasesession.SESSION_STATUS_CANCELLED,
	} {
		sess := &releasesession.ReleaseSession{
			CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
				ReleasePhase: "gray",
				SessionType:  releasesession.SESSION_GRAY,
			},
		}
		sess.Status = status
		sess.Message = "已办结"
		sess.Progress.PhaseHint = releasesession.PhaseHintVerified

		(&ReleaseSessionServiceImpl{}).syncGrayTagSlot(context.Background(), sess, &gateway.AdmitRule{
			Status: gateway.AdmitStatusDeleted,
		})

		if sess.Message != "已办结" || sess.Progress.PhaseHint != releasesession.PhaseHintVerified {
			t.Fatalf("status=%s 被例行同步改写: message=%q phase_hint=%q",
				status, sess.Message, sess.Progress.PhaseHint)
		}
	}
}
