package main

import (
	"testing"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

func TestDeployConfigValidate(t *testing.T) {
	cfg := deployConfig{
		Config: common.Config{
			ServerURL:       "http://127.0.0.1:8010",
			APIToken:        "tok",
			PollIntervalSec: 1,
		},
		DeployUnitID: "du-1",
		Strategy:     "rolling",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.Strategy = "blue_green"
	if err := cfg.Validate(); err == nil {
		t.Fatal("blue_green should be rejected")
	}
}

func TestTerminalDeployStatus(t *testing.T) {
	if !isTerminalDeployStatus("success") {
		t.Fatal("success is terminal")
	}
	if isTerminalDeployStatus("running") {
		t.Fatal("running is not terminal")
	}
}
