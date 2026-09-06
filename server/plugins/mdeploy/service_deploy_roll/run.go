package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

type serviceDeploy struct {
	ID     string `json:"id" description:"资源 Id"`
	Status string `json:"status" description:"状态"`
}

type createDeployBody struct {
	DeployUnitID     string  `json:"deploy_unit_id" description:"部署单元 Id"`
	Strategy         string  `json:"strategy" description:"策略"`
	ArtifactID       string  `json:"artifact_id,omitempty" description:"制品 Id"`
	ArtifactRef      string  `json:"artifact_ref,omitempty" description:"制品引用"`
	ArtifactTag      string  `json:"artifact_tag,omitempty" description:"制品标签"`
	ConfigReleaseNo  *uint64 `json:"config_release_no,omitempty" description:"配置发布号"`
	ConfigRevision   *uint64 `json:"config_revision,omitempty"`
	ReleaseSessionID string  `json:"release_session_id,omitempty"`
	BlueprintRunID   string  `json:"blueprint_run_id,omitempty" description:"蓝图运行 Id"`
	PipelineID       string  `json:"pipeline_id,omitempty"`
	DeploySource     string  `json:"deploy_source,omitempty"`
	Remark           string  `json:"remark,omitempty" description:"备注"`
}

func isTerminalDeployStatus(s string) bool {
	switch strings.TrimSpace(s) {
	case "success", "failed", "cancelled", "rolled_back":
		return true
	default:
		return false
	}
}

func deploySucceeded(s string) bool {
	return strings.TrimSpace(s) == "success"
}

func Run(cfg deployConfig) (map[string]string, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	body := createDeployBody{
		DeployUnitID:     strings.TrimSpace(cfg.DeployUnitID),
		Strategy:         strings.TrimSpace(cfg.Strategy),
		ArtifactID:       strings.TrimSpace(cfg.ArtifactID),
		ArtifactRef:      strings.TrimSpace(cfg.ArtifactRef),
		ArtifactTag:      strings.TrimSpace(cfg.ArtifactTag),
		ConfigReleaseNo:  cfg.ConfigReleaseNo,
		ConfigRevision:   cfg.ConfigRevision,
		ReleaseSessionID: strings.TrimSpace(cfg.ReleaseSessionID),
		BlueprintRunID:   strings.TrimSpace(cfg.BlueprintRunID),
		PipelineID:       strings.TrimSpace(cfg.PipelineID),
		DeploySource:     strings.TrimSpace(cfg.DeploySource),
		Remark:           strings.TrimSpace(cfg.Remark),
	}

	fmt.Printf("[service_deploy_roll] deploy_unit_id=%s strategy=%s dry_run=%v wait=%v\n",
		body.DeployUnitID, body.Strategy, cfg.DryRun, cfg.WaitForComplete)

	if cfg.DryRun {
		return map[string]string{
			"status":         "dry_run",
			"deploy_unit_id": body.DeployUnitID,
			"strategy":       body.Strategy,
		}, nil
	}

	client := common.NewClient(cfg.Config)
	var created serviceDeploy
	if err := client.PostJSON("/service_deploy", body, &created); err != nil {
		return nil, fmt.Errorf("create service deploy: %w", err)
	}
	if strings.TrimSpace(created.ID) == "" {
		return nil, fmt.Errorf("create service deploy: empty id in response")
	}
	fmt.Printf("[service_deploy_roll] created id=%s status=%s\n", created.ID, created.Status)

	final := created
	if cfg.WaitForComplete {
		err := common.PollUntil(cfg.PollIntervalSec, cfg.PollTimeoutSec, func() (bool, error) {
			var cur serviceDeploy
			path := "/service_deploy/" + created.ID + "?sync_pipeline=true"
			if err := client.GetJSON(path, &cur); err != nil {
				return false, err
			}
			final = cur
			fmt.Printf("[service_deploy_roll] poll id=%s status=%s at=%s\n",
				cur.ID, cur.Status, time.Now().UTC().Format(time.RFC3339))
			return isTerminalDeployStatus(cur.Status), nil
		})
		if err != nil {
			return nil, err
		}
	}

	out := map[string]string{
		"service_deploy_id": final.ID,
		"status":            final.Status,
		"deploy_unit_id":    body.DeployUnitID,
		"strategy":          body.Strategy,
	}
	if cfg.FailOnNonSuccess && cfg.WaitForComplete && !deploySucceeded(final.Status) {
		return out, fmt.Errorf("service deploy ended with status=%s", final.Status)
	}
	return out, nil
}
