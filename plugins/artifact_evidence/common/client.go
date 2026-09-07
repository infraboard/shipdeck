package common

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const APIPrefix = "/api/devops-server/v1"

// EvidencePayload 上报信封 + 分型字段（Extra）。
// 后端 P2 落地 POST /artifact/evidence/{kind}；骨架阶段 dry_run 只打印。
type EvidencePayload struct {
	Kind           string         `json:"-"`
	Digest         string         `json:"digest,omitempty"`
	ArtifactID     string         `json:"artifact_id,omitempty" description:"制品 Id"`
	BuildID        string         `json:"build_id,omitempty"`
	PipelineTaskID string         `json:"pipeline_task_id,omitempty" description:"流水线任务 Id"`
	ServiceID      string         `json:"service_id,omitempty"`
	Namespace      string         `json:"namespace,omitempty"`
	GitSHA         string         `json:"git_sha,omitempty"`
	GitRef         string         `json:"git_ref,omitempty"`
	Tool           string         `json:"tool,omitempty"`
	ToolVersion    string         `json:"tool_version,omitempty"`
	Status         string         `json:"status"` // succeeded|failed|error|skipped
	Summary        string         `json:"summary,omitempty"`
	ReportURI      string         `json:"report_uri,omitempty"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
	Extra          map[string]any `json:"-"` // 合并进 body
}

func (c ReportConfig) BasePayload(kind, status, summary string, extra map[string]any) EvidencePayload {
	key := c.IdempotencyKey
	if key == "" && c.PipelineTaskID != "" {
		key = c.PipelineTaskID + ":" + kind + ":" + c.Tool
	}
	return EvidencePayload{
		Kind:           kind,
		Digest:         c.Digest,
		ArtifactID:     c.ArtifactID,
		BuildID:        c.BuildID,
		PipelineTaskID: c.PipelineTaskID,
		ServiceID:      c.ServiceID,
		Namespace:      c.Namespace,
		GitSHA:         c.GitSHA,
		GitRef:         c.GitRef,
		Tool:           c.Tool,
		ToolVersion:    c.ToolVersion,
		Status:         status,
		Summary:        summary,
		IdempotencyKey: key,
		Extra:          extra,
	}
}

func (p EvidencePayload) marshal() ([]byte, error) {
	m := map[string]any{
		"digest":            p.Digest,
		"artifact_id":       p.ArtifactID,
		"build_id":          p.BuildID,
		"pipeline_task_id":  p.PipelineTaskID,
		"service_id":        p.ServiceID,
		"namespace":         p.Namespace,
		"git_sha":           p.GitSHA,
		"git_ref":           p.GitRef,
		"tool":              p.Tool,
		"tool_version":      p.ToolVersion,
		"status":            p.Status,
		"summary":           p.Summary,
		"report_uri":        p.ReportURI,
		"idempotency_key":   p.IdempotencyKey,
	}
	for k, v := range p.Extra {
		m[k] = v
	}
	// 去掉空字符串，保持 body 干净
	for k, v := range m {
		if s, ok := v.(string); ok && s == "" {
			delete(m, k)
		}
	}
	return json.MarshalIndent(m, "", "  ")
}

// PostEvidence 调用平台上报 API；dryRun 时只打印 JSON。
func PostEvidence(cfg ReportConfig, p EvidencePayload) error {
	body, err := p.marshal()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("%s/artifact/evidence/%s", APIPrefix, p.Kind)
	_, err = postJSON(cfg, path, body)
	return err
}

// PostRegister 调用 POST /artifact/register；返回响应 JSON（含 id）。
func PostRegister(cfg ReportConfig, payload map[string]any) (map[string]any, error) {
	for k, v := range payload {
		if s, ok := v.(string); ok && s == "" {
			delete(payload, k)
		}
	}
	body, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}
	path := APIPrefix + "/artifact/register"
	return postJSON(cfg, path, body)
}

func postJSON(cfg ReportConfig, path string, body []byte) (map[string]any, error) {
	url := strings.TrimRight(cfg.ServerURL, "/") + path
	fmt.Printf("[artifact] dry_run=%v url=%s\n", cfg.DryRun, url)
	fmt.Println(string(body))

	if cfg.DryRun {
		fmt.Println("[artifact] dry_run=true, skip HTTP POST")
		return map[string]any{"dry_run": true}, nil
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIToken)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("POST %s => %s: %s", path, resp.Status, strings.TrimSpace(string(respBody)))
	}
	fmt.Printf("[artifact] ok status=%s\n", resp.Status)
	out := map[string]any{}
	if len(respBody) > 0 {
		_ = json.Unmarshal(respBody, &out)
	}
	return out, nil
}
