package common

import (
	"os"
	"strconv"
	"strings"
)

// ReportConfig 六项证据上报共用环境变量（由 Job input_params 注入）。
type ReportConfig struct {
	ServerURL       string
	APIToken        string
	Digest          string
	ArtifactID      string
	BuildID         string
	PipelineTaskID  string
	ServiceID       string
	Namespace       string
	EnvironmentID   string // 制品所属环境（upload-url 选桶；≠ Agent env_name）
	GitSHA          string
	GitRef          string
	Tool            string
	ToolVersion     string
	ReportPath      string
	Workspace       string
	DryRun          bool
	IdempotencyKey  string
}

func env(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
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

// LoadReportConfigFromEnv 读取共用上报入参。
func LoadReportConfigFromEnv() ReportConfig {
	return ReportConfig{
		ServerURL:      env("server_url", env("SERVER_URL", "")),
		APIToken:       env("api_token", env("API_TOKEN", "")),
		Digest:         env("digest", ""),
		ArtifactID:     env("artifact_id", ""),
		BuildID:        env("build_id", ""),
		PipelineTaskID: env("pipeline_task_id", ""),
		ServiceID:      env("service_id", ""),
		Namespace:      env("namespace", ""),
		EnvironmentID:  env("environment_id", env("ENVIRONMENT_ID", "")),
		GitSHA:         env("git_sha", ""),
		GitRef:         env("git_ref", ""),
		Tool:           env("tool", ""),
		ToolVersion:    env("tool_version", ""),
		ReportPath:     env("report_path", ""),
		Workspace:      env("workspace", env("WORKSPACE", "/workspace")),
		DryRun:         envBool("dry_run", true), // 默认 dry-run；生产显式 dry_run=false
		IdempotencyKey: env("idempotency_key", ""),
	}
}

func (c ReportConfig) ValidateBase() error {
	if c.ServerURL == "" {
		return errf("server_url is required")
	}
	if c.APIToken == "" {
		return errf("api_token is required")
	}
	if c.Digest == "" && c.ArtifactID == "" && c.BuildID == "" {
		return errf("digest or artifact_id or build_id is required")
	}
	if c.ServiceID == "" && c.Namespace == "" {
		return errf("service_id or namespace is required")
	}
	return nil
}
