package sync

import (
	"fmt"
	"os"
	"strings"
)

const DefaultAPIPrefix = "/api/devops-server/v1"

type Config struct {
	ServerURL     string
	APIToken      string
	Environment   string
	EnvironmentID string
	Region        string
	SyncBy        string
	SecretID      string
	SecretKey     string
	// DomainNames 非空时只同步这些 apex（对应 Job instance_ids）
	DomainNames []string
	// FacilityRef DNS Facility Id；Apply Zone 时新建需要
	FacilityRef string
	// SyncRecords 是否同步 DNSPod 解析到 /domain/zones/apply（默认 true）
	SyncRecords bool
	DryRun      bool
	Debug       bool
	SkipHTTPAuth bool
	CredentialID string
	SyncJob      string
	SyncTaskID   string
	Log          *Log
}

func LoadConfigFromEnv() (*Config, error) {
	c := &Config{
		ServerURL:   envFirst("server_url", "SERVER_URL"),
		APIToken:    envFirst("api_token", "API_TOKEN"),
		Environment: envFirst("environment", "ENVIRONMENT"),
		Region:      envFirst("region", "REGION"),
		SyncBy:      envFirst("sync_by", "SYNC_BY"),
		DomainNames: ParseDomainNames(envFirst(
			"instance_ids", "INSTANCE_IDS",
			"domain_names", "DOMAIN_NAMES",
			"domain_name", "DOMAIN_NAME",
		)),
		FacilityRef: envFirst("facility_ref", "FACILITY_REF"),
		SecretID: envFirst(
			"secret_id", "SECRET_ID",
			"TENCENTCLOUD_SECRET_ID", "tencentcloud_secret_id",
		),
		SecretKey: envFirst(
			"secret_key", "SECRET_KEY",
			"TENCENTCLOUD_SECRET_KEY", "tencentcloud_secret_key",
		),
		DryRun:     envBool("dry_run", "DRY_RUN"),
		Debug:      envBool("debug", "DEBUG"),
		SyncJob:    envFirst("sync_job", "SYNC_JOB"),
		SyncTaskID: envFirst("sync_task_id", "SYNC_TASK_ID", "task_id", "TASK_ID"),
	}
	// sync_records 默认 true；显式 false 关闭
	c.SyncRecords = !envBoolFalse("sync_records", "SYNC_RECORDS")
	if c.Region == "" {
		c.Region = "ap-guangzhou"
	}
	c.Log = NewLog(c.Debug)
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Config) Logger() *Log {
	if c == nil {
		return NewLog(false)
	}
	if c.Log == nil {
		c.Log = NewLog(c.Debug)
	}
	return c.Log
}

func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("config is required")
	}
	c.ServerURL = strings.TrimSpace(c.ServerURL)
	c.APIToken = strings.TrimSpace(c.APIToken)
	c.Environment = strings.TrimSpace(c.Environment)
	c.EnvironmentID = strings.TrimSpace(c.EnvironmentID)
	c.Region = strings.TrimSpace(c.Region)
	c.SecretID = strings.TrimSpace(c.SecretID)
	c.SecretKey = strings.TrimSpace(c.SecretKey)
	c.FacilityRef = strings.TrimSpace(c.FacilityRef)

	if !c.DryRun && !c.SkipHTTPAuth {
		if c.ServerURL == "" {
			return fmt.Errorf("server_url is required")
		}
		if c.APIToken == "" {
			return fmt.Errorf("api_token is required")
		}
	}
	if c.Environment == "" && c.EnvironmentID == "" && !c.DryRun {
		return fmt.Errorf("environment is required")
	}
	if c.SecretID == "" || c.SecretKey == "" {
		return fmt.Errorf("secret_id and secret_key are required")
	}
	if c.ServerURL != "" {
		c.ServerURL = normalizeAPIBase(c.ServerURL)
	}
	return nil
}

func normalizeAPIBase(u string) string {
	u = strings.TrimRight(strings.TrimSpace(u), "/")
	if strings.HasSuffix(u, DefaultAPIPrefix) {
		return u
	}
	return u + DefaultAPIPrefix
}

func ParseDomainNames(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t'
	})
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(p), "."))
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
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

// envBoolFalse：键存在且为 false 时返回 true（表示关闭）；未设置返回 false（保持默认开）。
func envBoolFalse(keys ...string) bool {
	raw := envFirst(keys...)
	if raw == "" {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(raw))
	return v == "0" || v == "false" || v == "no" || v == "off"
}

func MaskToken(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + "***" + s[len(s)-4:]
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
