package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

type deployConfig struct {
	common.Config
	DeployUnitID     string
	Strategy         string
	ArtifactID       string
	ArtifactRef      string
	ArtifactTag      string
	ConfigReleaseNo  *uint64
	ConfigRevision   *uint64
	ReleaseSessionID string
	BlueprintRunID   string
	PipelineID       string
	DeploySource     string
	Remark           string
	WaitForComplete  bool
	FailOnNonSuccess bool
}

func loadDeployConfig() deployConfig {
	base := common.LoadConfigFromEnv()
	cfg := deployConfig{
		Config:           base,
		DeployUnitID:     env("deploy_unit_id", ""),
		Strategy:         env("strategy", "rolling"),
		ArtifactID:       env("artifact_id", ""),
		ArtifactRef:      env("artifact_ref", ""),
		ArtifactTag:      env("artifact_tag", ""),
		ReleaseSessionID: env("release_session_id", ""),
		BlueprintRunID:   env("blueprint_run_id", ""),
		PipelineID:       env("pipeline_id", ""),
		DeploySource:     env("deploy_source", "blueprint"),
		Remark:           env("remark", ""),
		WaitForComplete:  envBool("wait_for_complete", true),
		FailOnNonSuccess: envBool("fail_on_non_success", true),
	}
	if v := strings.TrimSpace(os.Getenv("config_release_no")); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err == nil {
			cfg.ConfigReleaseNo = &n
		}
	}
	if v := strings.TrimSpace(os.Getenv("config_revision")); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err == nil {
			cfg.ConfigRevision = &n
		}
	}
	return cfg
}

func (c deployConfig) Validate() error {
	if err := c.Config.ValidateBase(); err != nil {
		return err
	}
	if strings.TrimSpace(c.DeployUnitID) == "" {
		return fmt.Errorf("deploy_unit_id is required")
	}
	if strings.TrimSpace(c.Strategy) == "" {
		return fmt.Errorf("strategy is required")
	}
	switch strings.TrimSpace(c.Strategy) {
	case "rolling", "recreate", "sequential":
	default:
		return fmt.Errorf("strategy must be rolling|recreate|sequential (blue_green/canary use release_session)")
	}
	return nil
}

func env(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

func envBool(k string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
