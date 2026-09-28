package dockerrunner

import (
	"context"
	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/tasks"
	"github.com/infraboard/shipdeck/server/flow/task"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

const (
	TASK_NAME = "docker_runner"
)

func init() {
	tasks.RegisterTaskRunner(TASK_NAME, &DockerRunner{})
	log.L().Info().Str("task_name", TASK_NAME).Msg("docker_runner 任务注册成功")
}

// 实现一个 docker_runner 任务
type DockerRunner struct{}

func (t *DockerRunner) Run(ctx context.Context, spec *tasks.RunTaskRequest) (*script.ExecutionResult, error) {
	runnerSpec, err := ParseDockerRunnerSpec(spec.RunnerSpec)
	if err != nil {
		return nil, err
	}

	req := script.NewExecuteScriptRequest("docker_runner.sh", []string{})
	req.SetWorkDir(spec.WorkDir)
	req.SetSharedDir(spec.SharedDir)
	req.SetTimeout(spec.GetTimeout())
	req.SetTerminationGrace(30 * time.Second)
	req.SetDebugScript(true)
	req.SetLogFile("stdout.txt")
	req.SetOutputFile("output.env")
	req.SetLogCallback(spec.TaskLogCallBack)
	req.SetTags(spec.Tags)

	// 添加输入参数
	for k, v := range spec.InputParams {
		req.SetEnv(k, v)
	}
	req.SetEnvFileDenyKeys(spec.EnvFileDenyKeys)
	// Secret 不落 intput.env，但容器仍需 -e 注入；把 deny keys 交给 docker_runner.sh。
	if keys := spec.EnvFileDenyKeys; len(keys) > 0 {
		req.SetEnv("DOCKER_RUNNER_SECRET_ENV_KEYS", strings.Join(keys, ","))
	}

	// 添加 runner 参数
	req.SetEnv("DOCKER_RUNNER_IMAGE", runnerSpec.Image)
	req.SetEnv("DOCKER_RUNNER_CONTAINER_WORKDIR", runnerSpec.ContainerWorkdir)
	req.SetEnv("DOCKER_RUNNER_PLATFORM", runnerSpec.Platform)
	req.SetEnv("DOCKER_RUNNER_NETWORK", runnerSpec.Network)
	req.SetEnv("DOCKER_RUNNER_PRIVILEGED", boolStr(runnerSpec.Privileged))
	req.SetEnv("DOCKER_RUNNER_REMOVE", boolStr(runnerSpec.removeContainer()))
	req.SetEnv("DOCKER_RUNNER_GIT_URL", runnerSpec.GitURL)
	req.SetEnv("DOCKER_RUNNER_GIT_BRANCH", runnerSpec.GitBranch)
	req.SetEnv("DOCKER_RUNNER_GIT_REPO_NAME", runnerSpec.GitRepoName)
	req.SetEnv("DOCKER_RUNNER_SHARED_MOUNT_PATH", runnerSpec.SharedMountPath)
	req.SetEnv("DOCKER_RUNNER_OUTPUT_MOUNT_PATH", runnerSpec.OutputMountPath)
	req.SetEnv("DOCKER_RUNNER_MOUNT_SHARED", boolStr(runnerSpec.mountSharedDefault()))
	req.SetEnv("DOCKER_RUNNER_MOUNT_DOCKER_SOCK", boolStr(runnerSpec.MountDockerSock))
	req.SetEnv("DOCKER_RUNNER_MOUNT_BUILD_CACHE", boolStr(runnerSpec.MountBuildCache))
	req.SetEnv("DOCKER_RUNNER_CACHE_LANGS", strings.TrimSpace(runnerSpec.CacheLangs))
	req.SetEnv("DOCKER_RUNNER_CONTAINER_CMD", strings.TrimSpace(runnerSpec.ContainerCommand))
	req.SetEnv("DOCKER_RUNNER_CONTAINER_NAME", ContainerName(spec.WorkDir))
	req.SetEnv("DEVOPS_TASK_ID", spec.WorkDir)
	req.SetEnv("DEVOPS_AGENT_ID", os.Getenv("AGENT_ID"))
	req.SetEnv("DEVOPS_NAMESPACE", strings.TrimSpace(spec.Namespace))
	req.SetEnv("TERMINATION_GRACE_SEC", "30")

	return script.ExecuteScript(ctx, req)
}

func boolStr(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// MapExecutionResultToTask updates a Task with execution results
func MapExecutionResultToTask(task *task.Task, result *script.ExecutionResult) {
	if task == nil || result == nil {
		return
	}

	// Update TaskStatus fields from ExecutionResult
	task.TaskStatus = *convertExecutionResultToStatus(result)

	// Optionally update some TaskSpec fields if needed
	// For example, if you want to store output params in the task spec extras
	if len(result.OutputParams) > 0 && task.TaskSpec.Extras == nil {
		task.TaskSpec.Extras = make(map[string]string)
	}
	for k, v := range result.OutputParams {
		task.TaskSpec.Extras["output_"+k] = v
	}
}

// convertExecutionResultToStatus converts ExecutionResult to TaskStatus
func convertExecutionResultToStatus(result *script.ExecutionResult) *task.TaskStatus {
	status := &task.TaskStatus{
		Status:       mapSuccessToStatus(result.Success, result.Skipped),
		Message:      getMessage(result),
		Detail:       getDetail(result),
		StartAt:      &result.StartTime,
		EndAt:        getEndTime(result),
		UpdateAt:     getEndTime(result),
		Output:       result.OutputParams,
		ExitCode:     result.ExitCode,
		StatusExtras: make(map[string]string),
	}

	// Add command execution details
	if result.Command != "" {
		status.StatusExtras["executed_command"] = result.Command
	}

	if result.ExitCode != 0 {
		status.StatusExtras["exit_code"] = fmt.Sprintf("%d", result.ExitCode)
	}

	if result.Duration > 0 {
		status.StatusExtras["duration"] = result.Duration.String()
	}

	return status
}

// mapSuccessToStatus maps execution result success/skipped to task status
func mapSuccessToStatus(success bool, skipped bool) task.STATUS {
	if skipped {
		return task.STATUS_SKIP
	}
	if success {
		return task.STATUS_SUCCESS
	}
	return task.STATUS_FAILED
}

// getMessage combines error and message from execution result
func getMessage(result *script.ExecutionResult) string {
	if result.Error != "" {
		return result.Error
	}
	return result.Message
}

// getDetail creates a detailed message from execution result
func getDetail(result *script.ExecutionResult) string {
	var details []string

	if result.Command != "" {
		details = append(details, fmt.Sprintf("Command: %s", result.Command))
	}

	if result.ExitCode != 0 {
		details = append(details, fmt.Sprintf("Exit Code: %d", result.ExitCode))
	}

	if result.Duration > 0 {
		details = append(details, fmt.Sprintf("Duration: %v", result.Duration))
	}

	if result.Error != "" && result.Error != result.Message {
		details = append(details, fmt.Sprintf("Error: %s", result.Error))
	}

	if result.Message != "" && result.Message != result.Error {
		details = append(details, fmt.Sprintf("Message: %s", result.Message))
	}

	return strings.Join(details, "\n")
}

// getEndTime returns the end time or current time if nil
func getEndTime(result *script.ExecutionResult) *time.Time {
	if result.EndTime != nil {
		return result.EndTime
	}
	now := time.Now()
	return &now
}
