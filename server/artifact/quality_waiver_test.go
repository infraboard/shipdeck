package artifact

import (
	"testing"
	"time"
)

func qualityWaiverRequest() *CreateArtifactQualityWaiverRequest {
	return &CreateArtifactQualityWaiverRequest{
		Namespace:     "default",
		ServiceId:     "svc-1",
		EnvironmentId: "env-1",
		Kind:          EVIDENCE_SAST,
		Owner:         "security-admin",
		Reason:        "存量问题，按计划修复",
		Ticket:        "SEC-1",
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		CreatedBy:     "admin",
	}
}

func TestCreateArtifactQualityWaiverRequestValidate(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*CreateArtifactQualityWaiverRequest)
		valid  bool
	}{
		{name: "valid", mutate: func(r *CreateArtifactQualityWaiverRequest) {}, valid: true},
		{name: "missing owner", mutate: func(r *CreateArtifactQualityWaiverRequest) { r.Owner = "" }, valid: false},
		{name: "missing reason", mutate: func(r *CreateArtifactQualityWaiverRequest) { r.Reason = "" }, valid: false},
		{name: "invalid kind", mutate: func(r *CreateArtifactQualityWaiverRequest) { r.Kind = "unknown" }, valid: false},
		{name: "expired", mutate: func(r *CreateArtifactQualityWaiverRequest) { r.ExpiresAt = time.Now().Add(-time.Hour) }, valid: false},
		{name: "over 90 days", mutate: func(r *CreateArtifactQualityWaiverRequest) {
			r.ExpiresAt = time.Now().Add(MaxQualityWaiverDuration + time.Hour)
		}, valid: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := qualityWaiverRequest()
			req.Normalize()
			tc.mutate(req)
			err := req.Validate()
			if tc.valid && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestApplyQualityWaivers(t *testing.T) {
	now := time.Now()
	expires := now.Add(time.Hour)
	results := []QualityEvalReason{
		{Kind: EVIDENCE_SAST, Passed: false},
		{Kind: EVIDENCE_SCA, Passed: false},
		{Kind: EVIDENCE_UNIT_TEST, Passed: true},
	}
	waivers := []*ArtifactQualityWaiver{
		{Id: "w-sast", Kind: EVIDENCE_SAST, Owner: "alice", Reason: "legacy", ExpiresAt: expires},
		{Id: "w-unit", Kind: EVIDENCE_UNIT_TEST, Owner: "alice", ExpiresAt: expires},
	}

	waived := ApplyQualityWaivers(results, waivers, "artifact-1", now)
	if waived != 1 {
		t.Fatalf("expected 1 waiver, got %d", waived)
	}
	if !results[0].Waived || results[0].WaiverId != "w-sast" {
		t.Fatalf("expected sast waived: %+v", results[0])
	}
	if results[1].Waived {
		t.Fatalf("sca should not waived without a waiver: %+v", results[1])
	}
	if results[2].Waived {
		t.Fatalf("passed result must not be marked waived: %+v", results[2])
	}
}

func TestMatchQualityWaiverScopeAndExpiry(t *testing.T) {
	now := time.Now()
	expired := now.Add(-time.Minute)
	revokedAt := now.Add(-time.Minute)
	waivers := []*ArtifactQualityWaiver{
		{Id: "expired", Kind: EVIDENCE_SAST, ExpiresAt: expired},
		{Id: "revoked", Kind: EVIDENCE_SAST, ExpiresAt: now.Add(time.Hour), RevokedAt: &revokedAt},
		{Id: "other-artifact", Kind: EVIDENCE_SAST, ArtifactId: "artifact-2", ExpiresAt: now.Add(time.Hour)},
		{Id: "specific", Kind: EVIDENCE_SAST, ArtifactId: "artifact-1", ExpiresAt: now.Add(2 * time.Hour)},
		{Id: "general", Kind: EVIDENCE_SAST, ExpiresAt: now.Add(3 * time.Hour)},
	}

	got := MatchQualityWaiver(waivers, EVIDENCE_SAST, "artifact-1", now)
	if got == nil || got.Id != "specific" {
		t.Fatalf("expected specific artifact waiver, got %+v", got)
	}

	got = MatchQualityWaiver(waivers, EVIDENCE_SAST, "artifact-other", now)
	if got == nil || got.Id != "general" {
		t.Fatalf("expected general waiver fallback, got %+v", got)
	}

	if got := MatchQualityWaiver(waivers, EVIDENCE_SCA, "artifact-1", now); got != nil {
		t.Fatalf("kind must match, got %+v", got)
	}
}
