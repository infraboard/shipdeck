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
	if c.DryRun && (c.ServerURL == "" || c.APIToken == "") {
		c.EnvironmentID = code
		return nil
	}
	if c.ServerURL == "" || c.APIToken == "" {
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
	u := base + "/environment/" + url.PathEscape(code)
	if lg != nil {
		lg.Debug("GET %s", u)
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", fmt.Errorf("describe environment %q: %w", code, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("describe environment %q: http %d: %s", code, resp.StatusCode, truncate(string(raw), 512))
	}
	return parseEnvironmentID(raw)
}

func parseEnvironmentID(raw []byte) (string, error) {
	var direct struct {
		Id string `json:"id"`
	}
	if err := json.Unmarshal(raw, &direct); err == nil && strings.TrimSpace(direct.Id) != "" {
		return direct.Id, nil
	}
	var wrap struct {
		Data struct {
			Id string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrap); err == nil && strings.TrimSpace(wrap.Data.Id) != "" {
		return wrap.Data.Id, nil
	}
	return "", fmt.Errorf("cannot parse environment id from response")
}
