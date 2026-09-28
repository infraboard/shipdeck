package impl

import (
	"strings"
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestRollbackDiffHasDiff(t *testing.T) {
	d := &servicedeploy.RollbackDiff{}
	if d.HasDiff() {
		t.Fatal("empty diff")
	}
	d.Config = true
	if !d.HasDiff() {
		t.Fatal("config is a version diff")
	}
}

func TestAddBlockerDedupes(t *testing.T) {
	out := &servicedeploy.RollbackPlan{}
	addBlocker(out, "no_diff", "a")
	addBlocker(out, "no_diff", "b")
	if len(out.Blockers) != 1 {
		t.Fatalf("got %d", len(out.Blockers))
	}
}

func TestFormatArtifactConfigPlanConfigOnly(t *testing.T) {
	plan := &servicedeploy.RollbackPlan{
		Diff: &servicedeploy.RollbackDiff{Config: true},
		Current: &servicedeploy.RollbackSideView{
			ArtifactTag:     "node-ci",
			ArtifactDigest:  "sha256:bfcd272392e3322332d0e83545bfe0d23960e041bb35d79098f10ee220c62cb3",
			ConfigReleaseNo: "1",
		},
		Target: &servicedeploy.RollbackSideView{
			ArtifactTag:    "node-ci",
			ArtifactDigest: "sha256:bfcd272392e3322332d0e83545bfe0d23960e041bb35d79098f10ee220c62cb3",
		},
	}
	got := formatArtifactConfigPlan(plan)
	if !strings.Contains(got, "制品不变") || !strings.Contains(got, "配置从") {
		t.Fatalf("config-only plan unclear: %s", got)
	}
}

func TestBuildRollbackPlanSentencesDualSlot(t *testing.T) {
	unit := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			ReleaseShape: deployunit.SHAPE_BLUE_GREEN,
			SlotRole:     deployunit.SLOT_BLUE,
			Platform:     deployunit.PLATFORM_K8S,
		},
	}
	plan := &servicedeploy.RollbackPlan{
		Diff:    &servicedeploy.RollbackDiff{Artifact: true},
		Current: &servicedeploy.RollbackSideView{ArtifactTag: "v2"},
		Target:  &servicedeploy.RollbackSideView{ArtifactTag: "v1"},
	}
	lines := buildRollbackPlanSentences(unit, plan)
	if len(lines) != 3 {
		t.Fatalf("got %d lines", len(lines))
	}
	if lines[0] == "流量：保持当前入口" {
		t.Fatal("dual-slot with diff should restore traffic first")
	}
}

func TestDigestFromImageRef(t *testing.T) {
	if got := digestFromImageRef("registry/app:v1"); got != "" {
		t.Fatalf("tag should not look like digest, got %q", got)
	}
	if got := digestFromImageRef("registry/app@sha256:abc"); got != "sha256:abc" {
		t.Fatalf("got %q", got)
	}
}

func TestDetectRollbackDriftComparesDigestNotTag(t *testing.T) {
	cur := &servicedeploy.ServiceDeploy{
		CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{ArtifactTag: "v1"},
		ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
			SpecSnapshot: map[string]any{"artifact_digest": "sha256:abc"},
		},
	}
	if detectRollbackDrift(cur, "", nil) {
		t.Fatal("no observe digest, no live tag mismatch")
	}
	if detectRollbackDrift(cur, "sha256:abc", nil) {
		t.Fatal("same digest is not drift")
	}
	if !detectRollbackDrift(cur, "sha256:def", nil) {
		t.Fatal("digest mismatch is drift")
	}
	unit := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			WorkloadSpec: deployunit.WorkloadSpec{ArtifactTag: "v2"},
		},
	}
	if !detectRollbackDrift(cur, "", unit) {
		t.Fatal("live tag mismatch is drift when observe has no digest")
	}
}

func TestPinDigestAcceptsShaTag(t *testing.T) {
	d := &servicedeploy.ServiceDeploy{
		CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{ArtifactTag: "sha256:abc"},
	}
	if pinDigest(d) != "sha256:abc" {
		t.Fatal("tag sha256 should count as pin")
	}
}
