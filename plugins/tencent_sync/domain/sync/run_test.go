package sync

import "testing"

func TestResultStatusByNames(t *testing.T) {
	r := &Result{Mode: "by_names", WantApply: true, MissingFilter: []string{"a.com"}, AppliedZones: 0}
	if r.Status() != "failed" {
		t.Fatalf("want failed, got %s", r.Status())
	}
	r.AppliedZones = 1
	r.MissingFilter = nil
	if r.Status() != "ok" {
		t.Fatalf("want ok, got %s", r.Status())
	}
	// 仅 Resource、不同时要求 Apply
	r2 := &Result{Mode: "by_names", WantApply: false, SyncedResource: 1, AppliedZones: 0}
	if r2.Status() != "ok" {
		t.Fatalf("resource-only by_names want ok, got %s", r2.Status())
	}
}

func TestOutputEnvLighthouseKeys(t *testing.T) {
	r := &Result{Mode: "full", FetchedDomains: 2, SyncedResource: 2, AppliedZones: 2}
	out := r.OutputEnv(&Config{Environment: "prod", EnvironmentID: "e1"})
	for _, k := range []string{"status", "sync_mode", "fetched_count", "synced_count", "failed_count", "missing_count"} {
		if _, ok := out[k]; !ok {
			t.Fatalf("missing key %s", k)
		}
	}
	if out["fetched_count"] != "2" || out["sync_mode"] != "full" {
		t.Fatalf("%v", out)
	}
}
