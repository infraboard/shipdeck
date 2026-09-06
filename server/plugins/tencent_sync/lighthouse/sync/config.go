package sync

import (
	"fmt"
	"os"
	"strings"
)

// DefaultAPIPrefix 平台 HTTP API 路径前缀（内置，用户只需填主机根地址）。
const DefaultAPIPrefix = "/api/devops-server/v1"

// Config 同步入参。
//
// Docker Job：从环境变量 LoadConfigFromEnv。
// 服务端进程内调用：直接构造 Config，SkipHTTPAuth=true（由 Upserter 写库，无需 api_token）。
type Config struct {
	// ServerURL 平台服务根地址，如 http://127.0.0.1:8010（Validate 会补全 DefaultAPIPrefix）。
	// 若已含 /api/devops-server/v1 则不重复追加。
	ServerURL string
	// APIToken 平台 API Token（Bearer）；与个人中心「API Token」同义。
	APIToken string
	// Environment 环境编码（Environment.Name），如 prod；Docker Job 入参。
	// Run 时解析为 EnvironmentID 再 Upsert。
	Environment string
	// EnvironmentID 环境 UUID。进程内同步直接填；Docker Job 由 Environment 解析得到。
	EnvironmentID string
	Region        string
	SyncBy        string
	SecretID      string // 腾讯云 CAM SecretId / AK
	SecretKey     string // 腾讯云 CAM SecretKey / SK
	// InstanceIDs 非空时精准同步；云侧未返回 → phase=deleted
	InstanceIDs []string
	DryRun      bool
	// Debug 打印更详细的排查日志（请求/响应摘要、映射字段等）
	Debug bool
	// SkipHTTPAuth 进程内 Upserter 时跳过 server_url/api_token 校验
	SkipHTTPAuth bool
	// CredentialID 可选：写入 Resource.credential_id（服务端同步时回填）
	CredentialID string
	// SyncJob / SyncTaskID 本次同步来源（Docker 入参 sync_job / sync_task_id），写入资源 labels
	SyncJob    string
	SyncTaskID string
	// Log 运行时日志器；为空时 Run 内按 Debug 自动创建
	Log *Log
}

// LoadConfigFromEnv 从环境变量加载（Docker Job 入口）。
func LoadConfigFromEnv() (*Config, error) {
	c := &Config{
		ServerURL:   envFirst("server_url", "SERVER_URL"),
		APIToken:    envFirst("api_token", "API_TOKEN"),
		Environment: envFirst("environment", "ENVIRONMENT"),
		Region:      envFirst("region", "REGION"),
		SyncBy:      envFirst("sync_by", "SYNC_BY"),
		InstanceIDs: ParseInstanceIDs(envFirst(
			"instance_ids",
			"INSTANCE_IDS",
			"instance_id",
			"INSTANCE_ID",
		)),
		SecretID: envFirst(
			"secret_id",
			"SECRET_ID",
			"TENCENTCLOUD_SECRET_ID",
			"tencentcloud_secret_id",
		),
		SecretKey: envFirst(
			"secret_key",
			"SECRET_KEY",
			"TENCENTCLOUD_SECRET_KEY",
			"tencentcloud_secret_key",
		),
		DryRun: envBool("dry_run", "DRY_RUN"),
		Debug:  envBool("debug", "DEBUG"),
		SyncJob: envFirst("sync_job", "SYNC_JOB"),
		SyncTaskID: envFirst(
			"sync_task_id",
			"SYNC_TASK_ID",
			"task_id",
			"TASK_ID",
		),
	}
	if c.Region == "" {
		c.Region = "ap-shanghai"
	}
	c.Log = NewLog(c.Debug)
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// Logger 返回日志器（保证非 nil）。
func (c *Config) Logger() *Log {
	if c == nil {
		return NewLog(false)
	}
	if c.Log == nil {
		c.Log = NewLog(c.Debug)
	}
	return c.Log
}

// Validate 校验必填项。
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("config is required")
	}
	var missing []string
	needAPI := !c.DryRun && !c.SkipHTTPAuth
	if needAPI {
		if strings.TrimSpace(c.ServerURL) == "" {
			missing = append(missing, "server_url")
		}
		if strings.TrimSpace(c.APIToken) == "" {
			missing = append(missing, "api_token")
		}
	}
	if c.SkipHTTPAuth {
		if strings.TrimSpace(c.EnvironmentID) == "" {
			missing = append(missing, "environment_id")
		}
	} else if strings.TrimSpace(c.Environment) == "" && strings.TrimSpace(c.EnvironmentID) == "" {
		missing = append(missing, "environment")
	}
	if strings.TrimSpace(c.SecretID) == "" {
		missing = append(missing, "secret_id")
	}
	if strings.TrimSpace(c.SecretKey) == "" {
		missing = append(missing, "secret_key")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required params: %s", strings.Join(missing, ", "))
	}
	c.ServerURL = normalizeServerURL(c.ServerURL)
	if c.Region == "" {
		c.Region = "ap-shanghai"
	}
	return nil
}

// normalizeServerURL 将用户输入的主机根地址补全为完整 API 前缀。
// 例：http://127.0.0.1:8010 → http://127.0.0.1:8010/api/devops-server/v1
func normalizeServerURL(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, DefaultAPIPrefix) {
		return base
	}
	if strings.Contains(base, "/api/devops-server/") {
		return base
	}
	return base + DefaultAPIPrefix
}

func envFirst(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func envBool(keys ...string) bool {
	v := strings.ToLower(envFirst(keys...))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

// ParseInstanceIDs 解析实例 ID 列表：逗号/分号/空白/换行分隔，去重保序。
func ParseInstanceIDs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	replacer := strings.NewReplacer(";", ",", "\n", ",", "\r", ",", "\t", ",", " ", ",")
	parts := strings.Split(replacer.Replace(raw), ",")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		id := strings.TrimSpace(p)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
