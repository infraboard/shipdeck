package impl

import "testing"

func TestVersionDiffAgainstLive(t *testing.T) {
	cases := []struct {
		name     string
		live     string
		baseline string
		known    bool
		wantDiff bool
	}{
		{name: "same_on_serving", live: "art-base", baseline: "art-base", known: true, wantDiff: false},
		{name: "peer_clean_serving_dirty", live: "art-release", baseline: "art-base", known: true, wantDiff: true},
		{name: "live_unknown_forbid_optimistic", live: "", baseline: "art-base", known: false, wantDiff: true},
		{name: "live_empty_but_known", live: "", baseline: "art-base", known: true, wantDiff: true},
		{name: "empty_baseline", live: "art-x", baseline: "", known: true, wantDiff: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := versionDiffAgainstLive(tc.live, tc.baseline, tc.known)
			if got != tc.wantDiff {
				t.Fatalf("got %v want %v", got, tc.wantDiff)
			}
		})
	}
}
