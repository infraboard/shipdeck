package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func TestRunGuardCallsCheckAndHonorsAllowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/devops-server/v1/artifact/art-1/iac-apply-check" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Fatal("missing bearer auth")
		}
		var body struct{ PlanDigest string `json:"plan_digest"` }
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.PlanDigest != "sha256:abc" {
			t.Fatalf("unexpected plan_digest %q", body.PlanDigest)
		}
		_, _ = w.Write([]byte(`{"allowed":true}`))
	}))
	defer srv.Close()
	cfg := common.ReportConfig{ServerURL: srv.URL, APIToken: "tok", ArtifactID: "art-1"}
	getenv := func(k string) string { if k == "plan_digest" { return "sha256:abc" }; return "" }
	if err := run(cfg, getenv); err != nil {
		t.Fatal(err)
	}
}

func TestRunGuardFailsClosedWhenDenied(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"allowed":false,"reason":"plan_digest mismatch"}`))
	}))
	defer srv.Close()
	cfg := common.ReportConfig{ServerURL: srv.URL, APIToken: "tok", ArtifactID: "art-1"}
	getenv := func(k string) string { if k == "plan_digest" { return "sha256:abc" }; return "" }
	if err := run(cfg, getenv); err == nil {
		t.Fatal("denied check must fail the guard")
	}
}
