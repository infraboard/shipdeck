package sync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ResourceClient 调用平台 Resource 开发 API（Upsert）。
type ResourceClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewHTTPUpserter 构造通过 PUT /resource/upsert 写入的 Upserter（Docker Job 用）。
func NewHTTPUpserter(baseURL, token string) Upserter {
	return NewHTTPUpserterWithLog(baseURL, token, nil)
}

// NewHTTPUpserterWithLog 带日志的 HTTP Upserter。
func NewHTTPUpserterWithLog(baseURL, token string, lg *Log) Upserter {
	c := &ResourceClient{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	return func(body *UpsertBody) error {
		return c.Upsert(body, lg)
	}
}

// Upsert PUT /resource/upsert
func (c *ResourceClient) Upsert(body *UpsertBody, lg *Log) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal upsert body: %w", err)
	}
	url := c.baseURL + "/resource/upsert"
	if lg != nil {
		lg.Debug("PUT %s payload_bytes=%d", url, len(payload))
		lg.Debug("PUT payload=%s", truncate(string(payload), 800))
	}
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upsert request: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if lg != nil {
		lg.Debug("upsert response status=%d body=%s", resp.StatusCode, truncate(string(raw), 320))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("upsert %s: http %d: %s", body.ExternalID, resp.StatusCode, truncate(string(raw), 512))
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
