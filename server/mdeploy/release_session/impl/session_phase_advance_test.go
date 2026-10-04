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
