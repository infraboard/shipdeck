package main

import (
	"testing"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

func TestIsTerminalProgramStatus(t *testing.T) {
	if !isTerminalProgramStatus("completed") || !isTerminalProgramStatus("cancelled") {
		t.Fatal("expected terminal")
	}
	if isTerminalProgramStatus("running") {
		t.Fatal("expected active")
	}
}

func TestParseMembersJSON(t *testing.T) {
	members, err := parseMembersJSON(`[{"service_id":"a","lane_id":"l1"},{"service_id":"b","lane_id":"l2"}]`)
	if err != nil || len(members) != 2 {
		t.Fatalf("unexpected: %v %v", members, err)
	}
	if _, err := parseMembersJSON(`[{"service_id":"a","lane_id":"l1"}]`); err != nil {
		t.Fatalf("single member parse should succeed: %v", err)
	}
	if _, err := parseMembersJSON(`[{"service_id":"a","lane_id":"l1"},{"service_id":"a","lane_id":"l1"}]`); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestProgramConfigValidate(t *testing.T) {
	cfg := programConfig{
		Config: common.Config{
			ServerURL:       "http://127.0.0.1:8010",
			APIToken:        "tok",
			PollIntervalSec: 1,
		},
		EnvironmentID: "env",
		SessionType:   "canary",
		MembersJSON:   `[{"service_id":"a","lane_id":"l1"},{"service_id":"b","lane_id":"l2"}]`,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.EntryServiceID = "a"
	if err := cfg.Validate(); err == nil {
		t.Fatal("entry lane required")
	}
}
