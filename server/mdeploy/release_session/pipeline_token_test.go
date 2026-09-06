package releasesession

import "testing"

func TestParsePipelineWaitToken(t *testing.T) {
	pt, tid, ok := ParsePipelineWaitToken("pt-1|task-2")
	if !ok || pt != "pt-1" || tid != "task-2" {
		t.Fatalf("got %q %q %v", pt, tid, ok)
	}
	if _, _, ok := ParsePipelineWaitToken("bad"); ok {
		t.Fatal("expected invalid")
	}
}

func TestApplyPipelineLinkFields(t *testing.T) {
	spec := &CreateReleaseSessionSpec{PipelineWaitToken: "p1|t1"}
	spec.ApplyPipelineLinkFields()
	if spec.PipelineTaskId != "p1" || spec.TaskId != "t1" {
		t.Fatalf("got %q %q", spec.PipelineTaskId, spec.TaskId)
	}
}
