package environment_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
)

func TestNormalizeStatus(t *testing.T) {
	cases := map[environment.STATUS]environment.STATUS{
		"deprecating":                 environment.STATUS_SUNSETTING,
		"disabled":                    environment.STATUS_RETIRED,
		environment.STATUS_SETUP:      environment.STATUS_SETUP,
		environment.STATUS_ACTIVE:     environment.STATUS_ACTIVE,
		environment.STATUS_SUNSETTING: environment.STATUS_SUNSETTING,
		environment.STATUS_RETIRED:    environment.STATUS_RETIRED,
		environment.STATUS_ARCHIVED:   environment.STATUS_ARCHIVED,
	}
	for in, want := range cases {
		if got := environment.NormalizeStatus(in); got != want {
			t.Fatalf("NormalizeStatus(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCanTransitionStatus(t *testing.T) {
	ok := [][2]environment.STATUS{
		{environment.STATUS_SETUP, environment.STATUS_SETUP},
		{environment.STATUS_SETUP, environment.STATUS_ACTIVE},
		{environment.STATUS_SETUP, environment.STATUS_RETIRED},
		{environment.STATUS_ACTIVE, environment.STATUS_ACTIVE},
		{environment.STATUS_ACTIVE, environment.STATUS_SUNSETTING},
		{environment.STATUS_ACTIVE, environment.STATUS_SETUP},
		{environment.STATUS_SUNSETTING, environment.STATUS_ACTIVE},
		{environment.STATUS_SUNSETTING, environment.STATUS_RETIRED},
		{environment.STATUS_RETIRED, environment.STATUS_SUNSETTING},
		{environment.STATUS_RETIRED, environment.STATUS_ARCHIVED},
		{"deprecating", environment.STATUS_RETIRED},
		{"disabled", environment.STATUS_ARCHIVED},
	}
	for _, c := range ok {
		if !environment.CanTransitionStatus(c[0], c[1]) {
			t.Fatalf("expected allow %s → %s", c[0], c[1])
		}
	}
	bad := [][2]environment.STATUS{
		{environment.STATUS_SETUP, environment.STATUS_SUNSETTING},
		{environment.STATUS_SETUP, environment.STATUS_ARCHIVED},
		{environment.STATUS_ACTIVE, environment.STATUS_RETIRED},
		{environment.STATUS_ACTIVE, environment.STATUS_ARCHIVED},
		{environment.STATUS_SUNSETTING, environment.STATUS_ARCHIVED},
		{environment.STATUS_SUNSETTING, environment.STATUS_SETUP},
		{environment.STATUS_ARCHIVED, environment.STATUS_ACTIVE},
		{environment.STATUS_ARCHIVED, environment.STATUS_RETIRED},
	}
	for _, c := range bad {
		if environment.CanTransitionStatus(c[0], c[1]) {
			t.Fatalf("expected deny %s → %s", c[0], c[1])
		}
	}
}

func TestValidateStatusTransitionSunsetting(t *testing.T) {
	err := environment.ValidateStatusTransition(
		environment.STATUS_ACTIVE,
		environment.STATUS_SUNSETTING,
		&environment.UpdateEnvironmentSpec{},
	)
	if err == nil {
		t.Fatal("expected error when sunsetting without notice")
	}
	err = environment.ValidateStatusTransition(
		environment.STATUS_ACTIVE,
		environment.STATUS_SUNSETTING,
		&environment.UpdateEnvironmentSpec{
			DeprecationNotice: "迁移中",
			MigrateTo:         "prod-v2",
		},
	)
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestValidateStatusTransitionArchive(t *testing.T) {
	err := environment.ValidateStatusTransition(
		environment.STATUS_RETIRED,
		environment.STATUS_ARCHIVED,
		&environment.UpdateEnvironmentSpec{ResourceReleaseStatus: environment.RELEASE_NONE},
	)
	if err == nil {
		t.Fatal("expected error when archive without release")
	}
	err = environment.ValidateStatusTransition(
		environment.STATUS_RETIRED,
		environment.STATUS_ARCHIVED,
		&environment.UpdateEnvironmentSpec{ResourceReleaseStatus: environment.RELEASE_RELEASED},
	)
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestBlocksDeploySetup(t *testing.T) {
	e := &environment.Environment{Status: environment.STATUS_SETUP}
	if !e.BlocksDeploy() {
		t.Fatal("setup should block deploy")
	}
}
