package gateway

import "testing"

func TestLaneIDFromLabels(t *testing.T) {
	if got := LaneIDFromLabels(map[string]string{LabelLaneIDDot: "lane-a"}); got != "lane-a" {
		t.Fatalf("dot key: %s", got)
	}
	if got := LaneIDFromLabels(map[string]string{LabelLaneID: "lane-b"}); got != "lane-b" {
		t.Fatalf("hyphen key: %s", got)
	}
	if !IsManaged(map[string]string{LabelManagedBy: LabelManagedValue}) {
		t.Fatal("expected managed")
	}
	if IsManaged(map[string]string{"managed-by": "ops"}) {
		t.Fatal("unmanaged")
	}
}
