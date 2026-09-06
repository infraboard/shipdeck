package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/plugins/mdeploy/common"
)

type releaseProgram struct {
	ID         string `json:"id" description:"资源 Id"`
	Status     string `json:"status" description:"状态"`
	ReleaseTag string `json:"release_tag" description:"发布标签"`
	Name       string `json:"name" description:"名称"`
}

type createProgramBody struct {
	Name              string       `json:"name,omitempty" description:"名称"`
	EnvironmentID     string       `json:"environment_id" description:"环境 Id"`
	SessionType       string       `json:"session_type" description:"会话类型"`
	Members           []memberSpec `json:"members" description:"成员列表"`
	EntryServiceID    string       `json:"entry_service_id,omitempty"`
	EntryLaneID       string       `json:"entry_lane_id,omitempty"`
	BlueprintRunID    string       `json:"blueprint_run_id,omitempty" description:"蓝图运行 Id"`
	PipelineTaskID    string       `json:"pipeline_task_id,omitempty" description:"流水线任务 Id"`
	TaskID            string       `json:"task_id,omitempty" description:"任务 Id"`
	PipelineWaitToken string       `json:"pipeline_wait_token,omitempty" description:"流水线等待令牌"`
	ArtifactID        string       `json:"artifact_id,omitempty" description:"制品 Id"`
	ArtifactRef       string       `json:"artifact_ref,omitempty" description:"制品引用"`
	ArtifactTag       string       `json:"artifact_tag,omitempty" description:"制品标签"`
	Remark            string       `json:"remark,omitempty" description:"备注"`
}

func isTerminalProgramStatus(s string) bool {
	switch strings.TrimSpace(s) {
	case "completed", "cancelled", "failed":
		return true
	default:
		return false
	}
}

func programSucceeded(s string) bool {
	return strings.TrimSpace(s) == "completed"
}

func Run(cfg programConfig) (map[string]string, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	members, err := parseMembersJSON(cfg.MembersJSON)
	if err != nil {
		return nil, err
	}

	body := createProgramBody{
		Name:              strings.TrimSpace(cfg.Name),
		EnvironmentID:     strings.TrimSpace(cfg.EnvironmentID),
		SessionType:       strings.TrimSpace(cfg.SessionType),
		Members:           members,
		EntryServiceID:    strings.TrimSpace(cfg.EntryServiceID),
		EntryLaneID:       strings.TrimSpace(cfg.EntryLaneID),
		BlueprintRunID:    strings.TrimSpace(cfg.BlueprintRunID),
		PipelineTaskID:    strings.TrimSpace(cfg.PipelineTaskID),
		TaskID:            strings.TrimSpace(cfg.TaskID),
		PipelineWaitToken: cfg.Config.PipelineWaitToken(cfg.UsePipelineWait),
		ArtifactID:        strings.TrimSpace(cfg.ArtifactID),
		ArtifactRef:       strings.TrimSpace(cfg.ArtifactRef),
		ArtifactTag:       strings.TrimSpace(cfg.ArtifactTag),
		Remark:            strings.TrimSpace(cfg.Remark),
	}

	fmt.Printf("[release_program_open] session_type=%s env=%s members=%d dry_run=%v use_pipeline_wait=%v\n",
		body.SessionType, body.EnvironmentID, len(body.Members), cfg.DryRun, cfg.UsePipelineWait)

	if cfg.DryRun {
		return map[string]string{
			"status":       "dry_run",
			"session_type": body.SessionType,
			"member_count": fmt.Sprintf("%d", len(body.Members)),
		}, nil
	}

	client := common.NewClient(cfg.Config)
	var created releaseProgram
	if err := client.PostJSON("/release_program", body, &created); err != nil {
		return nil, fmt.Errorf("create release program: %w", err)
	}
	if strings.TrimSpace(created.ID) == "" {
		return nil, fmt.Errorf("create release program: empty id in response")
	}
	fmt.Printf("[release_program_open] created id=%s status=%s tag=%s\n", created.ID, created.Status, created.ReleaseTag)

	var final releaseProgram
	err = common.PollUntil(cfg.PollIntervalSec, cfg.PollTimeoutSec, func() (bool, error) {
		var cur releaseProgram
		if err := client.GetJSON("/release_program/"+created.ID, &cur); err != nil {
			return false, err
		}
		final = cur
		fmt.Printf("[release_program_open] poll id=%s status=%s at=%s\n",
			cur.ID, cur.Status, time.Now().UTC().Format(time.RFC3339))
		return isTerminalProgramStatus(cur.Status), nil
	})
	if err != nil {
		return nil, err
	}

	out := map[string]string{
		"release_program_id": final.ID,
		"status":             final.Status,
		"release_tag":        final.ReleaseTag,
		"session_type":       body.SessionType,
		"environment_id":     body.EnvironmentID,
		"member_count":       fmt.Sprintf("%d", len(body.Members)),
	}
	if body.Name != "" {
		out["name"] = body.Name
	} else if final.Name != "" {
		out["name"] = final.Name
	}
	if !programSucceeded(final.Status) {
		return out, fmt.Errorf("release program ended with status=%s", final.Status)
	}
	return out, nil
}
