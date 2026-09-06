package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestParseChangeRefPatterns(t *testing.T) {
	t.Parallel()
	re, err := apprelease.ParseChangeRefPatterns(" ^refs/tags/v.*$ \n ^[0-9a-f]{7,40}$ ")
	if err != nil {
		t.Fatal(err)
	}
	if len(re) != 2 {
		t.Fatalf("want 2 patterns, got %d", len(re))
	}
	if _, err := apprelease.ParseChangeRefPatterns("("); err == nil {
		t.Fatal("expected invalid regexp error")
	}
}

func TestValidateChangeRefAgainstPatterns(t *testing.T) {
	t.Parallel()
	patterns, err := apprelease.ParseChangeRefPatterns(`^refs/tags/v\d+\.\d+\.\d+$`)
	if err != nil {
		t.Fatal(err)
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns("refs/tags/v1.2.3", patterns, false); err != nil {
		t.Fatalf("should match: %v", err)
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns("main", patterns, false); err == nil {
		t.Fatal("expected mismatch")
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns("", patterns, false); err != nil {
		t.Fatalf("empty allowed when not requireNonEmpty: %v", err)
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns("", patterns, true); err == nil {
		t.Fatal("expected requireNonEmpty")
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns("anything", nil, true); err != nil {
		t.Fatalf("no patterns should pass: %v", err)
	}
}

func TestValidateConfigOnlyMembers(t *testing.T) {
	t.Parallel()
	no := uint64(12)
	if err := apprelease.ValidateConfigOnlyMembers(apprelease.CHANGE_KIND_CODE, nil); err != nil {
		t.Fatal(err)
	}
	if err := apprelease.ValidateConfigOnlyMembers(apprelease.CHANGE_KIND_CONFIG_ONLY, []apprelease.ReleaseMember{
		{ServiceId: "s1"},
	}); err == nil {
		t.Fatal("expected missing config_release_no")
	}
	if err := apprelease.ValidateConfigOnlyMembers(apprelease.CHANGE_KIND_CONFIG_ONLY, []apprelease.ReleaseMember{
		{ServiceId: "s1", ConfigReleaseNo: &no},
	}); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeChangeKind(t *testing.T) {
	t.Parallel()
	var k apprelease.CHANGE_KIND
	if err := apprelease.NormalizeChangeKind(&k); err != nil || k != apprelease.CHANGE_KIND_CODE {
		t.Fatalf("empty -> code, got %q err=%v", k, err)
	}
	k = "bad"
	if err := apprelease.NormalizeChangeKind(&k); err == nil {
		t.Fatal("expected error")
	}
}
