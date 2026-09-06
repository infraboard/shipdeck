package event

import (
	"strings"
	"testing"

	"github.com/infraboard/mcube/v2/tools/diff"
)

func TestBuildDiffEventSpec_NilBase(t *testing.T) {
	if got := BuildDiffEventSpec(nil, []diff.DiffRecord{{FieldPath: "A"}}); got != nil {
		t.Fatalf("expected nil, got %#v", got)
	}
}

func TestBuildDiffEventSpec_EmptyRecords(t *testing.T) {
	base := NewEventSpec().
		SetType(TypeJobUpdated).
		SetMessage("更新 Job").
		SetResourceKind(ResourceKindJob).
		SetStoragePriority(StoragePriorityMedium)
	base.SetLabel(LabelJobID, "job-1")

	got := BuildDiffEventSpec(base, nil)
	if got == nil {
		t.Fatal("expected non-nil spec")
	}
	if got.IsDiff {
		t.Fatal("empty records should not set IsDiff")
	}
	if got.StoragePriority != StoragePriorityMedium {
		t.Fatalf("storage priority = %v, want Medium", got.StoragePriority)
	}
	if got.Message != "更新 Job" {
		t.Fatalf("message = %q", got.Message)
	}
	// clone must not share label map
	got.SetLabel(LabelJobID, "job-2")
	if base.Label[LabelJobID] != "job-1" {
		t.Fatal("base label mutated via clone")
	}
}

func TestBuildDiffEventSpec_SingleRecord(t *testing.T) {
	base := NewEventSpec().SetType(TypeJobUpdated).SetMessage("更新 Job")
	records := []diff.DiffRecord{{
		FieldPath: "Name",
		FieldDesc: "名称",
		OldValue:  "a",
		NewValue:  "b",
		Level:     diff.LevelWarn,
	}}

	got := BuildDiffEventSpec(base, records)
	if !got.IsDiff {
		t.Fatal("expected IsDiff")
	}
	if got.Level != diff.LevelWarn {
		t.Fatalf("level = %v, want Warn", got.Level)
	}
	if got.StoragePriority != StoragePriorityPermanent {
		t.Fatalf("storage priority = %v, want Permanent", got.StoragePriority)
	}
	if got.DiffFieldName != "名称" {
		t.Fatalf("diff field = %q", got.DiffFieldName)
	}
	if got.Before != "a" || got.After != "b" {
		t.Fatalf("before/after = %q/%q", got.Before, got.After)
	}
	if !strings.Contains(got.Message, "变更 名称") {
		t.Fatalf("message = %q", got.Message)
	}
}

func TestBuildDiffEventSpec_MultiRecords(t *testing.T) {
	base := NewEventSpec().SetMessage("更新 Job")
	records := []diff.DiffRecord{
		{FieldPath: "Name", FieldDesc: "名称", OldValue: "a", NewValue: "b", Level: diff.LevelInfo},
		{FieldPath: "Desc", FieldDesc: "描述", OldValue: "x", NewValue: "y", Level: diff.LevelError},
	}

	got := BuildDiffEventSpec(base, records)
	if got.Level != diff.LevelError {
		t.Fatalf("level = %v, want max Error", got.Level)
	}
	if got.DiffFieldName != "变更内容" {
		t.Fatalf("diff field = %q", got.DiffFieldName)
	}
	if !strings.Contains(got.Message, "2 项变更") {
		t.Fatalf("message = %q", got.Message)
	}
	if got.Detail == "" {
		t.Fatal("expected Detail summary")
	}
	if got.Before != "" {
		t.Fatalf("multi diff before should be empty, got %q", got.Before)
	}
	if !strings.Contains(got.After, "@@ 名称 @@") || !strings.Contains(got.After, "@@ 描述 @@") {
		t.Fatalf("unified after=%q", got.After)
	}
	if !strings.Contains(got.After, "- a") || !strings.Contains(got.After, "+ b") {
		t.Fatalf("unified after missing +/- lines: %q", got.After)
	}
}
