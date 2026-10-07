package deployunit

import "testing"

func TestResolveProbePathPriority(t *testing.T) {
	got := ResolveProbePath("/ready", "/actuator/health")
	if got.Path != "/ready" || got.Source != ProbeSourceUnit || !got.GatewayCheck {
		t.Fatalf("%+v", got)
	}
	got = ResolveProbePath("", "healthz")
	if got.Path != "/healthz" || got.Source != ProbeSourceService {
		t.Fatalf("%+v", got)
	}
	got = ResolveProbePath("  ", "")
	if got.Path != DefaultProbePath || got.Source != ProbeSourceDefault || got.GatewayCheck {
		t.Fatalf("%+v", got)
	}
	got = ResolveProbePath("", "https://probe.example/live")
	if got.AbsoluteURL != "https://probe.example/live" || got.Path != "/live" || got.Source != ProbeSourceService {
		t.Fatalf("%+v", got)
	}
	got = ResolveProbePath("not a path", "")
	if got.Source != ProbeSourceDefault {
		t.Fatalf("free text should fall through, %+v", got)
	}
}

func TestUnitExplicitProbePathIgnoresDisabled(t *testing.T) {
	unit := &DeployUnit{}
	unit.WorkloadSpec.KindSpec = map[string]any{
		"probes": map[string]any{
			"readiness": map[string]any{"enabled": false, "path": "/health"},
			"liveness":  map[string]any{"enabled": true, "path": "/livez"},
		},
	}
	if got := UnitExplicitProbePath(unit); got != "/livez" {
		t.Fatalf("got %s", got)
	}
	unit.WorkloadSpec.KindSpec = map[string]any{
		"healthcheck": map[string]any{"type": "http", "path": "/readyz"},
	}
	if got := UnitExplicitProbePath(unit); got != "/readyz" {
		t.Fatalf("vm got %s", got)
	}
	unit.WorkloadSpec.KindSpec = map[string]any{
		"healthcheck": map[string]any{"type": "tcp", "path": "/readyz"},
	}
	if got := UnitExplicitProbePath(unit); got != "" {
		t.Fatalf("tcp should not expose http path, got %s", got)
	}
}
