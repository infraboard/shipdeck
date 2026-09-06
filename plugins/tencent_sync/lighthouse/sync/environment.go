package sync

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ResolveEnvironmentID 将环境编码解析为平台 Environment.Id。
// 已有 EnvironmentID 时直接返回；否则 GET /environment/{code}。
func (c *Config) ResolveEnvironmentID() error {
	if c == nil {
		return fmt.Errorf("config is required")
	}
	if id := strings.TrimSpace(c.EnvironmentID); id != "" {
		c.EnvironmentID = id
		return nil
	}
	code := strings.TrimSpace(c.Environment)
	if code == "" {
		return fmt.Errorf("environment is required")
	}
	// dry_run 且无 API 凭证：映射预览用编码占位（不会 Upsert）
	if c.DryRun && (strings.TrimSpace(c.ServerURL) == "" || strings.TrimSpace(c.APIToken) == "") {
		c.EnvironmentID = code
		return nil
	}
	if strings.TrimSpace(c.ServerURL) == "" || strings.TrimSpace(c.APIToken) == "" {
		return fmt.Errorf("resolve environment %q needs server_url and api_token", code)
	}
	id, err := lookupEnvironmentID(c.ServerURL, c.APIToken, code, c.Logger())
	if err != nil {
		return err
	}
	c.EnvironmentID = id
	return nil
}

func lookupEnvironmentID(apiBase, token, code string, lg *Log) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	code = strings.TrimSpace(code)
	if base == "" || code == "" {
		return "", fmt.Errorf("api base and environment code are required")
	}
	u := base + "/environment/" + url.PathEscape(code)
	if lg != nil {
		lg.Debug("GET %s", u)
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("describe environment %q: %w", code, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if lg != nil {
		lg.Debug("environment response status=%d body=%s", resp.StatusCode, truncate(string(raw), 240))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("describe environment %q: http %d: %s", code, resp.StatusCode, truncate(string(raw), 512))
	}
	id, err := parseEnvironmentID(raw)
	if err != nil {
		return "", fmt.Errorf("environment %q: %w", code, err)
	}
	return id, nil
}

// parseEnvironmentID 兼容两种响应：
// 1) 直接对象 {"id":"...","name":"prod",...}
// 2) 包装 {"data":{"id":"...",...}}
func parseEnvironmentID(raw []byte) (string, error) {
	var direct struct {
		ID   string `json:"id" description:"资源 Id"`
		Name string `json:"name" description:"名称"`
	}
	if err := json.Unmarshal(raw, &direct); err == nil {
		if id := strings.TrimSpace(direct.ID); id != "" {
			return id, nil
		}
	}
	var wrap struct {
		Data struct {
			ID   string `json:"id" description:"资源 Id"`
			Name string `json:"name" description:"名称"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return "", fmt.Errorf("parse environment response: %w", err)
	}
	if id := strings.TrimSpace(wrap.Data.ID); id != "" {
		return id, nil
	}
	return "", fmt.Errorf("empty id in response")
}
