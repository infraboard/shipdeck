package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

type releaseSession struct {
	ID      string `json:"id" description:"资源 Id"`
	Status  string `json:"status" description:"状态"`
	Message string `json:"message" description:"说明信息"`
}

type createSessionBody struct {
	ServiceID         string  `json:"service_id" description:"服务 Id"`
	EnvironmentID     string  `json:"environment_id" description:"环境 Id"`
	SessionType       string  `json:"session_type" description:"会话类型"`
	LaneID            string  `json:"lane_id,omitempty" description:"泳道 Id"`
	BlueprintRunID    string  `json:"blueprint_run_id,omitempty" description:"蓝图运行 Id"`
	PipelineTaskID    string  `json:"pipeline_task_id,omitempty" description:"流水线任务 Id"`
	TaskID            string  `json:"task_id,omitempty" description:"任务 Id"`
	PipelineWaitToken string  `json:"pipeline_wait_token,omitempty" description:"流水线等待令牌"`
	ArtifactID        string  `json:"artifact_id,omitempty" description:"制品 Id"`
	ArtifactRef       string  `json:"artifact_ref,omitempty" description:"制品引用"`
	ArtifactTag       string  `json:"artifact_tag,omitempty" description:"制品标签"`
	ConfigReleaseNo   *uint64 `json:"config_release_no,omitempty" description:"配置发布号"`
	Remark            string  `json:"remark,omitempty" description:"备注"`
}

func isTerminalSessionStatus(s string) bool {
	switch strings.TrimSpace(s) {
	case "completed", "cancelled", "failed":
		return true
	default:
		return false
	}
}

func sessionSucceeded(s string) bool {
	return strings.TrimSpace(s) == "completed"
}

func Run(cfg sessionConfig) (map[string]string, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	body := createSessionBody{
		ServiceID:         strings.TrimSpace(cfg.ServiceID),
		EnvironmentID:     strings.TrimSpace(cfg.EnvironmentID),
		SessionType:       strings.TrimSpace(cfg.SessionType),
		LaneID:            strings.TrimSpace(cfg.LaneID),
		BlueprintRunID:    strings.TrimSpace(cfg.BlueprintRunID),
		PipelineTaskID:    strings.TrimSpace(cfg.PipelineTaskID),
		TaskID:            strings.TrimSpace(cfg.TaskID),
		PipelineWaitToken: cfg.Config.PipelineWaitToken(cfg.UsePipelineWait),
		ArtifactID:        strings.TrimSpace(cfg.ArtifactID),
		ArtifactRef:       strings.TrimSpace(cfg.ArtifactRef),
		ArtifactTag:       strings.TrimSpace(cfg.ArtifactTag),
		ConfigReleaseNo:     cfg.ConfigReleaseNo,
		Remark:            strings.TrimSpace(cfg.Remark),
	}

	fmt.Printf("[release_session_open] session_type=%s service_id=%s dry_run=%v use_pipeline_wait=%v\n",
		body.SessionType, body.ServiceID, cfg.DryRun, cfg.UsePipelineWait)

	if cfg.DryRun {
		out := map[string]string{
			"status":       "dry_run",
			"session_type": body.SessionType,
			"service_id":   body.ServiceID,
		}
		return out, nil
	}

	client := common.NewClient(cfg.Config)
	var created releaseSession
	if err := client.PostJSON("/release_session", body, &created); err != nil {
		return nil, fmt.Errorf("create release session: %w", err)
	}
	if strings.TrimSpace(created.ID) == "" {
		return nil, fmt.Errorf("create release session: empty id in response")
	}
	fmt.Printf("[release_session_open] created id=%s status=%s\n", created.ID, created.Status)

	var final releaseSession
	err := common.PollUntil(cfg.PollIntervalSec, cfg.PollTimeoutSec, func() (bool, error) {
		var cur releaseSession
		if err := client.GetJSON("/release_session/"+created.ID, &cur); err != nil {
			return false, err
		}
		final = cur
		fmt.Printf("[release_session_open] poll id=%s status=%s at=%s\n",
			cur.ID, cur.Status, time.Now().UTC().Format(time.RFC3339))
		return isTerminalSessionStatus(cur.Status), nil
	})
	if err != nil {
		return nil, err
	}

	out := map[string]string{
		"release_session_id": final.ID,
		"status":             final.Status,
		"message":            final.Message,
		"session_type":       body.SessionType,
		"service_id":         body.ServiceID,
		"environment_id":     body.EnvironmentID,
	}
	if !sessionSucceeded(final.Status) {
		return out, fmt.Errorf("release session ended with status=%s message=%s", final.Status, final.Message)
	}
	return out, nil
}
