package impl

import (
	"strings"
	"testing"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestApplyNextPhaseRotatesPreTagOnGray(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		Id: "sess-1111-2222",
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			ReleasePhase: "pre",
			SessionType:  releasesession.SESSION_DIRECT,
		},
		Progress: releasesession.SessionProgress{
			ReleaseTag:        "pre-aaaaaaaa-bbbbbbbb",
			FormalSessionType: string(releasesession.SESSION_CANARY),
		},
	}
	applyNextPhase(sess, "gray")
	if sess.ReleasePhase != "gray" {
		t.Fatalf("phase=%s", sess.ReleasePhase)
	}
	if sess.Progress.ReleaseTag == "" || sess.Progress.ReleaseTag == "pre-aaaaaaaa-bbbbbbbb" {
		t.Fatalf("gray must not keep pre tag, got %q", sess.Progress.ReleaseTag)
	}
	if !strings.HasPrefix(sess.Progress.ReleaseTag, "rs-") {
		t.Fatalf("gray tag %q", sess.Progress.ReleaseTag)
	}
}

func TestApplyNextPhaseClearsPreTagOnFormalUnset(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			ReleasePhase: "pre",
			SessionType:  releasesession.SESSION_DIRECT,
		},
		Progress: releasesession.SessionProgress{ReleaseTag: "pre-aaaaaaaa-bbbbbbbb"},
	}
	applyNextPhase(sess, "formal")
	if sess.Progress.ReleaseTag != "" {
		t.Fatalf("unset formal must drop pre tag, got %q", sess.Progress.ReleaseTag)
	}
}

func TestApplyNextPhaseKeepsGrayTagOnFormal(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			ReleasePhase: "gray",
			SessionType:  releasesession.SESSION_GRAY,
		},
		Progress: releasesession.SessionProgress{
			ReleaseTag:        "rs-gray-keep",
			FormalSessionType: string(releasesession.SESSION_CANARY),
		},
	}
	applyNextPhase(sess, "formal")
	if sess.Progress.ReleaseTag != "rs-gray-keep" {
		t.Fatalf("must not rewrite gray tag, got %q", sess.Progress.ReleaseTag)
	}
}

// 阻塞原因的生命周期：被挡下时才写、推进时必须清。
//
// 不清的后果是**过期提示**比没有提示更误导：会话早就进入正式了，界面还在说
// "等待其他服务完成灰度（0/7）"。所以这里把"推进即清空"钉成用例。
func TestApplyNextPhaseClearsBlockReason(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			ReleasePhase: "gray",
			SessionType:  releasesession.SESSION_GRAY,
		},
		Progress: releasesession.SessionProgress{
			BlockReason: "等待其他服务完成灰度（0/7）",
			// 例行步骤（灰度槽清理）会把 PhaseHint 改写成这一句，它盖不住阻塞原因
			PhaseHint:  "灰度规则已删除，带标请求不再进入临时槽",
			ReleaseTag: "rs-gray-keep",
		},
	}
	applyNextPhase(sess, "formal")
	if sess.Progress.BlockReason != "" {
		t.Fatalf("advancing phases must clear block reason, got %q", sess.Progress.BlockReason)
	}
	if sess.ReleasePhase != "formal" {
		t.Fatalf("phase=%s", sess.ReleasePhase)
	}
}
