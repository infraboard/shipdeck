package artifact

import "testing"

func TestValidateProfileNotLooser_TightenOK(t *testing.T) {
	base := &ArtifactQualityProfile{
		Criticality: ProfileCriticalityHigh,
		Enabled:     true,
		Rules: []QualityRule{
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(3)},
			{Kind: EVIDENCE_COVERAGE, Require: true, MinLineRate: f64Ptr(0.80)},
		},
	}
	sp := &SpaceQualityProfileSpec{
		Criticality: ProfileCriticalityHigh,
		Enabled:     true,
		Rules: []QualityRule{
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(0)}, // tighter
			{Kind: EVIDENCE_COVERAGE, Require: true, MinLineRate: f64Ptr(0.90)},              // tighter
		},
	}
	if err := ValidateProfileNotLooser(base, sp); err != nil {
		t.Fatalf("expected ok: %v", err)
	}
}

func TestValidateProfileNotLooser_RejectRelax(t *testing.T) {
	base := &ArtifactQualityProfile{
		Criticality: ProfileCriticalityHigh,
		Enabled:     true,
		Rules: []QualityRule{
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(3)},
		},
	}
	sp := &SpaceQualityProfileSpec{
		Criticality: ProfileCriticalityHigh,
		Enabled:     true,
		Rules: []QualityRule{
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(10)},
		},
	}
	if err := ValidateProfileNotLooser(base, sp); err == nil {
		t.Fatal("expected reject looser max_high")
	}
}

func TestResolveSpaceQualityProfile_Inherit(t *testing.T) {
	sys := DefaultQualityProfiles()[1]
	space := NewEmptySpaceQualityPolicy("demo")
	got := ResolveSpaceQualityProfile(sys, space)
	if got != sys {
		t.Fatal("inherit should return system pointer")
	}
}

func TestResolveSpaceQualityProfile_Custom(t *testing.T) {
	sys := DefaultQualityProfiles()[1]
	space := &SpaceQualityPolicy{
		Mode: SPACE_QUALITY_MODE_CUSTOM,
		Profiles: []SpaceQualityProfileSpec{
			{
				Criticality: sys.Criticality,
				Name:        "空间加严",
				Enabled:     true,
				Rules: []QualityRule{
					{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(0)},
				},
			},
		},
	}
	got := ResolveSpaceQualityProfile(sys, space)
	if got == nil || got.Name != "空间加严" {
		t.Fatalf("got=%v", got)
	}
	if len(got.Rules) != 1 {
		t.Fatalf("rules=%d", len(got.Rules))
	}
}
