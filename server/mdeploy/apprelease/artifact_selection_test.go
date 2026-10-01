package apprelease_test

import (
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestArtifactSelectionOnlyAtStart(t *testing.T) {
	t.Parallel()
	now := time.Now()
	rel := &apprelease.ApplicationRelease{
		Stages: []apprelease.ReleaseStage{
			{StageKey: "dev", Order: 1, Status: apprelease.STAGE_STATUS_READY},
			{StageKey: "test", Order: 2, Status: apprelease.STAGE_STATUS_PENDING},
		},
	}
	if apprelease.FirstStage(rel).StageKey != "dev" {
		t.Fatal("first stage")
	}
	if msg := apprelease.ArtifactSelectionBlock(rel, &rel.Stages[0]); msg != "" {
		t.Fatal(msg)
	}
	if msg := apprelease.ArtifactSelectionBlock(rel, &rel.Stages[1]); msg == "" {
		t.Fatal("downstream should not select artifacts")
	}
	rel.Stages[0].Baseline = &apprelease.StageBaseline{CapturedAt: now}
	if msg := apprelease.ArtifactSelectionBlock(rel, &rel.Stages[0]); msg != "" {
		t.Fatal("ready start stage can rebind after retreat even with baseline: " + msg)
	}
	if msg := apprelease.ArtifactSelectionBlock(rel, &rel.Stages[1]); msg == "" {
		t.Fatal("downstream stays closed after the start stage reopens")
	}
	rel.Stages[0].Status = apprelease.STAGE_STATUS_VERIFIED
	if msg := apprelease.ArtifactSelectionBlock(rel, &rel.Stages[0]); msg == "" {
		t.Fatal("verified stage should keep the chosen version until retreat")
	}
}
