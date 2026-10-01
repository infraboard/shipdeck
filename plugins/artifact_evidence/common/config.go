package common

import (
	"os"
	"strconv"
	"strings"
)

// ReportConfig 六项证据上报共用环境变量（由 Job input_params 注入）。
type ReportConfig struct {
	ServerURL      string
	APIToken       string
	Digest         string
	ArtifactID     string
	BuildID        string
	PipelineTaskID string
	ServiceID      string
	Namespace      string
	EnvironmentID  string // 制品所属环境（upload-url 选桶；≠ Agent env_name）
	GitSHA         string
	GitRef         string
	RepoURL        string // 可选：应用仓库 clone/web URL，供报告内「打开源码」深链
	RepoSubPath    string // 可选：服务在仓库内路径（monorepo，如 demo-gateway）
	Tool           string
	ToolVersion    string
	ReportPath     string // 工具原始输出，用来算门禁数字（JSON / XML / coverprofile）
	ReportFile     string // 业务方自己的报告。有则原样上传，插件生成的 HTML 不得覆盖
	Workspace      string
	DryRun         bool
	IdempotencyKey string
}

func env(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		v = strings.TrimSpace(os.Getenv(strings.ToUpper(k)))
	}
	if v == "" {
		v = strings.TrimSpace(os.Getenv(strings.ToLower(k)))
	}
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
		RepoURL:        env("repo_url", env("git_url", "")),
		RepoSubPath:    env("repo_subpath", env("service_path", "")),
		Tool:           env("tool", ""),
		ToolVersion:    env("tool_version", ""),
		ReportPath:     env("report_path", ""),
		ReportFile:     env("report_file", ""),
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
