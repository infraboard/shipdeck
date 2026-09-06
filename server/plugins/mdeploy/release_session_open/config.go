package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

type sessionConfig struct {
	common.Config
	ServiceID        string
	EnvironmentID    string
	SessionType      string
	LaneID           string
	BlueprintRunID   string
	ArtifactID       string
	ArtifactRef      string
	ArtifactTag      string
	ConfigReleaseNo  *uint64
	Remark           string
	UsePipelineWait  bool
}

func loadSessionConfig() sessionConfig {
	base := common.LoadConfigFromEnv()
	cfg := sessionConfig{
		Config:         base,
		ServiceID:        env("service_id", ""),
		EnvironmentID:    env("environment_id", ""),
		SessionType:      env("session_type", "direct"),
		LaneID:           env("lane_id", ""),
		BlueprintRunID:   env("blueprint_run_id", ""),
		ArtifactID:       env("artifact_id", ""),
		ArtifactRef:      env("artifact_ref", ""),
		ArtifactTag:      env("artifact_tag", ""),
		Remark:           env("remark", ""),
		UsePipelineWait:  envBool("use_pipeline_wait", false),
	}
	if v := strings.TrimSpace(os.Getenv("config_release_no")); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err == nil {
			cfg.ConfigReleaseNo = &n
		}
	}
	return cfg
}

func (c sessionConfig) Validate() error {
	if err := c.Config.ValidateBase(); err != nil {
		return err
	}
	if strings.TrimSpace(c.ServiceID) == "" {
		return fmt.Errorf("service_id is required")
	}
	if strings.TrimSpace(c.EnvironmentID) == "" {
		return fmt.Errorf("environment_id is required")
	}
	st := strings.TrimSpace(c.SessionType)
	if st == "" {
		return fmt.Errorf("session_type is required")
	}
	if st != "direct" && strings.TrimSpace(c.LaneID) == "" {
		return fmt.Errorf("lane_id is required for session_type %s", st)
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
