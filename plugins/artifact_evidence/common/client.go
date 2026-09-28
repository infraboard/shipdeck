package common

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	RawRef         string         `json:"raw_ref,omitempty"`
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
		"raw_ref":           p.RawRef,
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

// UploadReportFile 申请预签名并 PUT 本地报告；返回 osf:// raw_ref。
// environment_id 为空或无设施时返回 ("", nil)，调用方可仅报指标。
func UploadReportFile(cfg ReportConfig, kind, localPath, contentType string) (rawRef string, err error) {
	localPath = strings.TrimSpace(localPath)
	if localPath == "" {
		return "", nil
	}
	if cfg.EnvironmentID == "" {
		fmt.Println("[artifact] skip upload: environment_id empty（增量覆盖 HTML 无法入库；请在 Job 注入 environment_id，且环境登记 object_storage）")
		return "", nil
	}
	info, err := os.Stat(localPath)
	if err != nil {
		return "", fmt.Errorf("report file: %w", err)
	}
	filename := filepath.Base(localPath)
	if contentType == "" {
		contentType = guessContentType(filename)
	}
	reqBody := map[string]any{
		"environment_id":   cfg.EnvironmentID,
		"namespace":        cfg.Namespace,
		"kind":             kind,
		"digest":           cfg.Digest,
		"build_id":         cfg.BuildID,
		"pipeline_task_id": cfg.PipelineTaskID,
		"filename":         filename,
		"content_type":     contentType,
		"content_length":   info.Size(),
	}
	body, err := json.MarshalIndent(reqBody, "", "  ")
	if err != nil {
		return "", err
	}
	path := APIPrefix + "/artifact/evidence/upload-url"
	out, err := postJSON(cfg, path, body)
	if err != nil {
		if strings.Contains(err.Error(), "OBJECT_STORAGE_NOT_CONFIGURED") {
			fmt.Printf("[artifact] skip upload: %v\n", err)
			return "", nil
		}
		return "", err
	}
	if cfg.DryRun {
		return "osf://dry-run/facility/bucket/" + filename, nil
	}
	uploadURL, _ := out["upload_url"].(string)
	rawRef, _ = out["raw_ref"].(string)
	if uploadURL == "" || rawRef == "" {
		return "", fmt.Errorf("upload-url response missing upload_url/raw_ref: %v", out)
	}
	headers := map[string]string{}
	if h, ok := out["headers"].(map[string]any); ok {
		for k, v := range h {
			headers[k] = fmt.Sprint(v)
		}
	}
	if err := putFile(uploadURL, localPath, contentType, headers); err != nil {
		return "", err
	}
	return rawRef, nil
}

// PathFromCollectHint 从 collect 返回的 hint 中提取本地报告路径（auto-discovered / ran … then parsed）。
func PathFromCollectHint(hint string) string {
	hint = strings.TrimSpace(hint)
	if strings.HasPrefix(hint, "auto-discovered ") {
		return strings.TrimSpace(strings.TrimPrefix(hint, "auto-discovered "))
	}
	const suffix = " then parsed "
	if i := strings.Index(hint, suffix); i >= 0 {
		return strings.TrimSpace(hint[i+len(suffix):])
	}
	return ""
}

// AttachReport 若本地报告存在则上传并写入 payload.RawRef（失败只打日志，不阻断指标上报）。
func AttachReport(cfg ReportConfig, p *EvidencePayload, localPaths ...string) {
	if p == nil {
		return
	}
	path := firstExistingFile(localPaths...)
	if path == "" {
		return
	}
	if cfg.EnvironmentID == "" {
		fmt.Printf("[artifact] report ready at %s but environment_id empty → has_report 将为 false；请配置 Job environment_id + 环境 object_storage\n", path)
	}
	rawRef, err := UploadReportFile(cfg, p.Kind, path, "")
	if err != nil {
		fmt.Printf("[artifact] upload report warn: %v\n", err)
		return
	}
	if rawRef != "" {
		p.RawRef = rawRef
		fmt.Printf("[artifact] raw_ref=%s\n", rawRef)
	} else if cfg.EnvironmentID != "" {
		fmt.Printf("[artifact] report not uploaded (no object_storage or dry-run skip): %s\n", path)
	}
}

func firstExistingFile(paths ...string) string {
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		st, err := os.Stat(p)
		if err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func guessContentType(filename string) string {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".html"), strings.HasSuffix(lower, ".htm"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(lower, ".md"), strings.HasSuffix(lower, ".markdown"):
		return "text/markdown; charset=utf-8"
	case strings.HasSuffix(lower, ".json"), strings.HasSuffix(lower, ".sarif"):
		return "application/json"
	case strings.HasSuffix(lower, ".xml"):
		return "application/xml"
	case strings.HasSuffix(lower, ".txt"), strings.HasSuffix(lower, ".out"), strings.HasSuffix(lower, ".log"):
		return "text/plain; charset=utf-8"
	case strings.HasSuffix(lower, ".zip"):
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}

func putFile(uploadURL, localPath, contentType string, headers map[string]string) error {
	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPut, uploadURL, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		lk := strings.ToLower(strings.TrimSpace(k))
		// 预签名响应里的 Content-Length/Transfer-Encoding 会导致 MinIO 411。
		if lk == "content-length" || lk == "transfer-encoding" || lk == "content-encoding" {
			continue
		}
		req.Header.Set(k, v)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	// MinIO/S3 预签名 PUT 拒绝 chunked：固定 ContentLength + 可重放 Body。
	req.ContentLength = int64(len(data))
	req.Body = io.NopCloser(bytes.NewReader(data))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	req.TransferEncoding = nil
	req.Header.Del("Transfer-Encoding")
	req.Header.Set("Content-Length", fmt.Sprintf("%d", len(data)))
	client := &http.Client{
		Timeout: 5 * time.Minute,
		Transport: &http.Transport{
			Proxy:                 nil, // 对象存储直连，避免代理改写 PUT
			ForceAttemptHTTP2:     false,
			DisableCompression:    true,
			MaxIdleConns:          4,
			IdleConnTimeout:       30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 0,
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("PUT object => %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}
	fmt.Printf("[artifact] uploaded report status=%s bytes=%d\n", resp.Status, len(data))
	return nil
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
