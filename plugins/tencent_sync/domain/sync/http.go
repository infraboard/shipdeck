package sync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type PlatformClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
	lg         *Log
}

func NewPlatformClient(baseURL, token string, lg *Log) *PlatformClient {
	return &PlatformClient{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		lg: lg,
	}
}

func (c *PlatformClient) UpsertResource(body *UpsertBody) error {
	return c.putJSON("/resource/upsert", body, body.ExternalID)
}

func (c *PlatformClient) ApplyZone(body *ApplyBody) error {
	return c.postJSON("/domain/zones/apply", body, body.Apex)
}

func (c *PlatformClient) putJSON(path string, body any, key string) error {
	return c.doJSON(http.MethodPut, path, body, key)
}

func (c *PlatformClient) postJSON(path string, body any, key string) error {
	return c.doJSON(http.MethodPost, path, body, key)
}

func (c *PlatformClient) doJSON(method, path string, body any, key string) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	url := c.baseURL + path
	if c.lg != nil {
		c.lg.Debug("%s %s key=%s bytes=%d", method, url, key, len(payload))
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s key=%s: http %d: %s", method, path, key, resp.StatusCode, truncate(string(raw), 512))
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
