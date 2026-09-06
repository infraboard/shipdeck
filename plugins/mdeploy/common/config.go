package common

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const APIPrefix = "/api/devops-server/v1"

// Config mdeploy 插件共用环境变量（Job input_params 注入）。
type Config struct {
	ServerURL      string
	APIToken       string
	PipelineTaskID string
	TaskID         string
	Namespace      string
	DryRun         bool
	PollIntervalSec int
	PollTimeoutSec  int
}

func env(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

func envInt(k string, def int) int {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func envBool(k string, def bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(k)))
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// LoadConfigFromEnv 读取共用配置。
func LoadConfigFromEnv() Config {
	return Config{
		ServerURL:       NormalizeServerURL(env("server_url", env("SERVER_URL", ""))),
		APIToken:        env("api_token", env("API_TOKEN", "")),
		PipelineTaskID:  env("pipeline_task_id", ""),
		TaskID:          env("task_id", ""),
		Namespace:       env("namespace", ""),
		DryRun:          envBool("dry_run", false),
		PollIntervalSec: envInt("poll_interval_sec", 10),
		PollTimeoutSec:  envInt("poll_timeout_sec", 0),
	}
}

func (c Config) ValidateBase() error {
	if strings.TrimSpace(c.ServerURL) == "" {
		return fmt.Errorf("server_url is required")
	}
	if strings.TrimSpace(c.APIToken) == "" {
		return fmt.Errorf("api_token is required")
	}
	if c.PollIntervalSec < 1 {
		return fmt.Errorf("poll_interval_sec must be >= 1")
	}
	return nil
}

// PipelineWaitToken 供发布会话 API 挂起 Pipeline（可选；插件轮询模式默认不写）。
func (c Config) PipelineWaitToken(useWait bool) string {
	if !useWait {
		return ""
	}
	pt := strings.TrimSpace(c.PipelineTaskID)
	tid := strings.TrimSpace(c.TaskID)
	if pt == "" || tid == "" {
		return ""
	}
	return pt + "|" + tid
}
