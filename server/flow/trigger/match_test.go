package trigger

import "testing"

func TestMatchPolicy(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_GITLAB,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(true),
			PolicyMatch: PolicyMatch{
				EventType:      EVENT_TYPE_PUSH_REQUEST,
				AppIds:         []string{"app-1"},
				BranchPatterns: []string{"main", "release/*"},
			},
		},
	}
	ev := &ExtractedEvent{
		Provider:  EVENT_PROVIDER_GITLAB,
		EventType: EVENT_TYPE_PUSH_REQUEST,
		AppId:     "app-1",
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
	ev.AppId = "other"
	if MatchPolicy(pol, ev) {
		t.Fatal("app should not match")
	}
}

func TestMatchPolicy_Disabled(t *testing.T) {
	pol := &Policy{
		EventProvider: EVENT_PROVIDER_CUSTOM,
		PolicySpec: PolicySpec{
			Enabled: boolPtr(false),
			PolicyMatch: PolicyMatch{
				EventType: EVENT_TYPE_PUSH_REQUEST,
			},
		},
	}
	ev := &ExtractedEvent{Provider: EVENT_PROVIDER_CUSTOM, EventType: EVENT_TYPE_PUSH_REQUEST}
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
				EventType: EVENT_TYPE("deploy"),
			},
		},
	}
	ev := &ExtractedEvent{Provider: EVENT_PROVIDER_CUSTOM, EventType: EVENT_TYPE("deploy")}
	if !MatchPolicy(pol, ev) {
		t.Fatal("expected custom event match")
	}
	ev.EventType = EVENT_TYPE_PUSH_REQUEST
	if MatchPolicy(pol, ev) {
		t.Fatal("event type mismatch")
	}
}

func boolPtr(v bool) *bool { return &v }
