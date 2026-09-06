package trigger

import "testing"

func TestMatchSupportedEvents_EmptyAllows(t *testing.T) {
	if !MatchSupportedEvents(nil, EVENT_PROVIDER_GITHUB, EVENT_TYPE_PUSH_REQUEST, "") {
		t.Fatal("empty decls should allow")
	}
}

func TestMatchSupportedEvents_Filter(t *testing.T) {
	decls := []*SupportedEventDecl{
		{EventProvider: EVENT_PROVIDER_GITHUB, EventType: EVENT_TYPE_PUSH_REQUEST},
		{EventProvider: EVENT_PROVIDER_GITLAB, EventType: EVENT_TYPE_MERGE_REQUEST, SubEvent: SUB_EVENT_MR_OPEN},
	}
	if !MatchSupportedEvents(decls, EVENT_PROVIDER_GITHUB, EVENT_TYPE_PUSH_REQUEST, "") {
		t.Fatal("expected github push match")
	}
	if MatchSupportedEvents(decls, EVENT_PROVIDER_GITHUB, EVENT_TYPE_ADD_TAG, "") {
		t.Fatal("github tag should not match")
	}
	if !MatchSupportedEvents(decls, EVENT_PROVIDER_GITLAB, EVENT_TYPE_MERGE_REQUEST, SUB_EVENT_MR_OPEN) {
		t.Fatal("expected gitlab mr_open")
	}
	if MatchSupportedEvents(decls, EVENT_PROVIDER_GITLAB, EVENT_TYPE_MERGE_REQUEST, SUB_EVENT_MR_MERGE) {
		t.Fatal("mr_merge should not match specific open rule")
	}
}
