package main

import (
	"testing"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

func TestIsTerminalSessionStatus(t *testing.T) {
	if !isTerminalSessionStatus("completed") || !isTerminalSessionStatus("cancelled") {
		t.Fatal("expected terminal")
	}
	if isTerminalSessionStatus("awaiting_user") {
		t.Fatal("expected active")
	}
}

func TestSessionConfigValidate(t *testing.T) {
	cfg := sessionConfig{
		Config: common.Config{
			ServerURL:       "http://127.0.0.1:8010",
			APIToken:        "tok",
			PollIntervalSec: 1,
		},
		ServiceID:     "svc",
		EnvironmentID: "env",
		SessionType:   "blue_green",
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("lane_id required")
	}
	cfg.LaneID = "lane-1"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.SessionType = "direct"
	cfg.LaneID = ""
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}
