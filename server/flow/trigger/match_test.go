package trigger

import "testing"

func TestMatchPolicy(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_GITLAB,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(true),
			PolicyMatch: PolicyMatch{
				EventType:      EVENT_TYPE_PUSH_REQUEST,
				ServiceIds:     []string{"svc-1"},
				BranchPatterns: []string{"main", "release/*"},
			},
		},
	}
	ev := &ExtractedEvent{
		Provider:  EVENT_PROVIDER_GITLAB,
		EventType: EVENT_TYPE_PUSH_REQUEST,
		ServiceId: "svc-1",
		Branch:    "release/1.0",
	}
	if !MatchPolicy(pol, ev) {
		t.Fatal("expected match")
	}
	ev.Branch = "dev"
	if MatchPolicy(pol, ev) {
		t.Fatal("branch should not match")
	}
	ev.Branch = "main"
	ev.ServiceId = "other"
	if MatchPolicy(pol, ev) {
		t.Fatal("service should not match")
	}
}

func TestMatchPolicy_Disabled(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_CUSTOM,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(false),
			PolicyMatch: PolicyMatch{
				EventType:  EVENT_TYPE_PUSH_REQUEST,
				ServiceIds: []string{"svc-1"},
			},
		},
	}
	ev := &ExtractedEvent{Provider: EVENT_PROVIDER_CUSTOM, EventType: EVENT_TYPE_PUSH_REQUEST, ServiceId: "svc-1"}
	if MatchPolicy(pol, ev) {
		t.Fatal("disabled policy must not match")
	}
}

func TestMatchPolicy_CustomEventType(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_CUSTOM,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(true),
			PolicyMatch: PolicyMatch{
				EventType:  EVENT_TYPE("deploy"),
				ServiceIds: []string{"svc-1"},
			},
		},
	}
	ev := &ExtractedEvent{Provider: EVENT_PROVIDER_CUSTOM, EventType: EVENT_TYPE("deploy"), ServiceId: "svc-1"}
	if !MatchPolicy(pol, ev) {
		t.Fatal("expected custom event match")
	}
	ev.EventType = EVENT_TYPE_PUSH_REQUEST
	if MatchPolicy(pol, ev) {
		t.Fatal("event type mismatch")
	}
}

func TestMatchPolicy_RequiresService(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_GITLAB,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(true),
			PolicyMatch: PolicyMatch{
				EventType: EVENT_TYPE_PUSH_REQUEST,
			},
		},
	}
	ev := &ExtractedEvent{Provider: EVENT_PROVIDER_GITLAB, EventType: EVENT_TYPE_PUSH_REQUEST, ServiceId: "svc-1"}
	if MatchPolicy(pol, ev) {
		t.Fatal("policy without service_ids must not match")
	}
	pol.ServiceIds = []string{"svc-1"}
	ClearServiceOnEvent(ev)
	if MatchPolicy(pol, ev) {
		t.Fatal("event without service_id must not match")
	}
	ev.ServiceId = "svc-1"
	if !MatchPolicy(pol, ev) {
		t.Fatal("expected service match")
	}
}

func TestMatchPolicy_PathFilters(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_GITLAB,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(true),
			PolicyMatch: PolicyMatch{
				EventType:          EVENT_TYPE_PUSH_REQUEST,
				ServiceIds:         []string{"svc-1"},
				PathPatterns:       []string{"services/**"},
				PathIgnorePatterns: []string{"**/*.md"},
			},
		},
	}
	ev := &ExtractedEvent{
		Provider:     EVENT_PROVIDER_GITLAB,
		EventType:    EVENT_TYPE_PUSH_REQUEST,
		ServiceId:    "svc-1",
		ChangedPaths: []string{"docs/readme.md", "services/api/main.go"},
	}
	if !MatchPolicy(pol, ev) {
		t.Fatal("expected path include match after ignore")
	}
	ev.ChangedPaths = []string{"docs/readme.md"}
	if MatchPolicy(pol, ev) {
		t.Fatal("all ignored paths must not match")
	}
	ev.ChangedPaths = nil
	if !MatchPolicy(pol, ev) {
		t.Fatal("empty changed paths should skip path filters")
	}
}

func TestSortPoliciesForMatch(t *testing.T) {
	low := &Policy{PolicySpec: PolicySpec{Priority: 1}}
	high := &Policy{PolicySpec: PolicySpec{Priority: 10}}
	items := []*Policy{low, high}
	SortPoliciesForMatch(items)
	if items[0] != high {
		t.Fatal("higher priority first")
	}
}

func TestRecordCanRetry(t *testing.T) {
	if !RecordCanRetry(TRIGGER_RECORD_STATUS_FAILED) || !RecordCanRetry(TRIGGER_RECORD_STATUS_UNMATCHED) {
		t.Fatal("expected retryable")
	}
	if RecordCanRetry(TRIGGER_RECORD_STATUS_DISPATCHED) {
		t.Fatal("dispatched should not retry")
	}
}

func boolPtr(v bool) *bool { return &v }
