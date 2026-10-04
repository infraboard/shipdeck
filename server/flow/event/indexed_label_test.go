package event

import "testing"

func TestSyncIndexedLabels(t *testing.T) {
	spec := NewEventSpec().
		SetLabel(LabelApplicationID, "app-1").
		SetLabel(LabelServiceID, "svc-1").
		SetLabel(LabelSecretID, "sec-1").
		SetLabel("resource_id", "consumer-1").
		SetLabel(LabelBlueprintID, "bp-1")
	spec.SyncIndexedLabels()

	if spec.ApplicationID != "app-1" || spec.ServiceID != "svc-1" || spec.SecretID != "sec-1" {
		t.Fatalf("indexed labels not copied: %+v", spec)
	}
	if spec.JobID != "" || spec.TokenID != "" {
		t.Fatalf("unset filters should stay empty: job=%q token=%q", spec.JobID, spec.TokenID)
	}
	if spec.Label["resource_id"] != "consumer-1" || spec.Label[LabelBlueprintID] != "bp-1" {
		t.Fatalf("non-column labels should remain in JSON")
	}
	if _, ok := IndexedLabelColumn("resource_id"); ok {
		t.Fatal("resource_id is the secret consumer, not a detail-page filter")
	}
	if _, ok := IndexedLabelColumn(LabelApplicationID); !ok {
		t.Fatal("application_id should be a column")
	}
}

func TestClipIndexedID(t *testing.T) {
	long := make([]byte, 80)
	for i := range long {
		long[i] = 'a'
	}
	got := ClipIndexedID("  " + string(long) + "  ")
	if len(got) != indexedLabelIDLen {
		t.Fatalf("len=%d", len(got))
	}
}
