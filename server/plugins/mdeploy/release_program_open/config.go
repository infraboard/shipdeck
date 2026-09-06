package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

type programConfig struct {
	common.Config
	Name             string
	EnvironmentID    string
	SessionType      string
	MembersJSON      string
	EntryServiceID   string
	EntryLaneID      string
	BlueprintRunID   string
	ArtifactID       string
	ArtifactRef      string
	ArtifactTag      string
	Remark           string
	UsePipelineWait  bool
}

func loadProgramConfig() programConfig {
	base := common.LoadConfigFromEnv()
	return programConfig{
		Config:          base,
		Name:            env("name", ""),
		EnvironmentID:   env("environment_id", ""),
		SessionType:     env("session_type", "canary"),
		MembersJSON:     env("members_json", ""),
		EntryServiceID:  env("entry_service_id", ""),
		EntryLaneID:     env("entry_lane_id", ""),
		BlueprintRunID:  env("blueprint_run_id", ""),
		ArtifactID:      env("artifact_id", ""),
		ArtifactRef:     env("artifact_ref", ""),
		ArtifactTag:     env("artifact_tag", ""),
		Remark:          env("remark", ""),
		UsePipelineWait: envBool("use_pipeline_wait", false),
	}
}

func (c programConfig) Validate() error {
	if err := c.Config.ValidateBase(); err != nil {
		return err
	}
	if strings.TrimSpace(c.EnvironmentID) == "" {
		return fmt.Errorf("environment_id is required")
	}
	st := strings.TrimSpace(c.SessionType)
	if st == "" {
		return fmt.Errorf("session_type is required")
	}
	switch st {
	case "canary", "gray", "blue_green":
	default:
		return fmt.Errorf("session_type must be canary, gray, or blue_green")
	}
	members, err := parseMembersJSON(c.MembersJSON)
	if err != nil {
		return err
	}
	if len(members) < 2 {
		return fmt.Errorf("members_json requires at least 2 members")
	}
	if (strings.TrimSpace(c.EntryServiceID) == "") != (strings.TrimSpace(c.EntryLaneID) == "") {
		return fmt.Errorf("entry_service_id and entry_lane_id must be set together")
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
