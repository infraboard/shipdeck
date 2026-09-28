package impl

import (
	"strings"
	"testing"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestFormatArtifactConfigPlan(t *testing.T) {
	cur := &servicedeploy.RollbackSideView{
		ArtifactTag:     "v2",
		ArtifactDigest:  "sha256:aaaaaaaaaaaaaaaa",
		ConfigReleaseNo: "10",
	}
	to := &servicedeploy.RollbackSideView{
		ArtifactTag:     "v1",
		ArtifactDigest:  "sha256:bbbbbbbbbbbbbbbb",
		ConfigReleaseNo: "9",
	}

	onlyCfg := formatArtifactConfigPlan(&servicedeploy.RollbackPlan{
		Current: cur,
		Target:  to,
		Diff:    &servicedeploy.RollbackDiff{Config: true},
	})
	if !strings.Contains(onlyCfg, "制品不变") || !strings.Contains(onlyCfg, "配置从 10 回到 9") {
		t.Fatalf("config-only plan: %s", onlyCfg)
	}

	onlyDig := formatArtifactConfigPlan(&servicedeploy.RollbackPlan{
		Current: cur,
		Target:  to,
		Diff:    &servicedeploy.RollbackDiff{Digest: true},
	})
	if !strings.Contains(onlyDig, "digest 从") || !strings.Contains(onlyDig, "配置不变") {
		t.Fatalf("digest-only plan: %s", onlyDig)
	}

	full := formatArtifactConfigPlan(&servicedeploy.RollbackPlan{
		Current: cur,
		Target:  to,
		Diff:    &servicedeploy.RollbackDiff{Artifact: true, Digest: true, Config: true},
	})
	if !strings.Contains(full, "从 ") || !strings.Contains(full, "回到 ") {
		t.Fatalf("full plan: %s", full)
	}
}
