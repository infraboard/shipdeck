package template

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestVersionLess_Semver(t *testing.T) {
	if !versionLess("1.0.0", "1.0.1") {
		t.Fatal("1.0.0 < 1.0.1")
	}
	if versionLess("1.2.0", "1.1.9") {
		t.Fatal("1.2.0 not < 1.1.9")
	}
	if versionLess("", "1.0.0") {
		t.Fatal("empty should not be less")
	}
}

func TestBuildSyncForkDiff_DowngradeError(t *testing.T) {
	local := &Template{
		TemplateSpec: TemplateSpec{
			ForkMeta: &ForkMeta{SourceTemplateVersion: "2.0.0", SourceTemplateID: "s1"},
			Tasks:    []*task.Task{sampleTask("a", "j", "ci")},
		},
	}
	source := &Template{
		ID: "s1",
		TemplateSpec: TemplateSpec{
			Labels: map[string]string{"version": "1.0.0"},
			Tasks:  []*task.Task{sampleTask("a", "j", "ci")},
			Params: []*job.RunParam{},
		},
	}
	_, err := BuildSyncForkDiff(local, source)
	if err == nil {
		t.Fatal("expected downgrade 400")
	}
}

func TestAssertPinnedJobVersion(t *testing.T) {
	t0 := sampleTask("a", "git_clone", "ci")
	SetTaskJobVersion(t0, "1.2.0")
	live := &job.Job{}
	live.Name = "git_clone"
	live.Version = "1.3.0"
	if err := AssertPinnedJobVersion(t0, live); err == nil {
		t.Fatal("mismatch must fail")
	}
	live.Version = "1.2.0"
	if err := AssertPinnedJobVersion(t0, live); err != nil {
		t.Fatal(err)
	}
	SetTaskJobVersion(t0, "")
	live.Version = "9.9.9"
	if err := AssertPinnedJobVersion(t0, live); err != nil {
		t.Fatal("empty pin must pass")
	}
}
