package template

import "testing"

func TestPlatformScopeConfig_DefaultsDisableCrossNS(t *testing.T) {
	cfg := GetPlatformScopeConfig()
	if cfg.CrossNSPlatformSchedule {
		t.Fatal("cross_ns_platform_schedule must default false before P1c")
	}
	if cfg.PlatformRunnerNS != DefaultPlatformRunnerNS {
		t.Fatalf("ns=%q", cfg.PlatformRunnerNS)
	}
	if cfg.PlatformRunnerEnv != DefaultPlatformRunnerEnv {
		t.Fatalf("env=%q", cfg.PlatformRunnerEnv)
	}
	if CrossNSPlatformScheduleEnabled() {
		t.Fatal("enabled helper must be false")
	}
}
