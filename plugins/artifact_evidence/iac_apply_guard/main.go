package main

// iac_apply_guard — apply Job 的前置门禁。它不执行 terraform apply，只调用 ShipDeck
// iac-apply-check；只有 allowed=true 才 exit 0，pipeline 的 apply task 以此为前置任务。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type checkResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if err := run(cfg, os.Getenv); err != nil {
		fmt.Fprintf(os.Stderr, "[error] %v\n", err)
		os.Exit(1)
	}
}

func run(cfg common.ReportConfig, getenv func(string) string) error {
	artifactID := strings.TrimSpace(cfg.ArtifactID)
	planDigest := strings.TrimSpace(getenv("plan_digest"))
	if planDigest == "" {
		planDigest = strings.TrimSpace(getenv("PLAN_DIGEST"))
	}
	if artifactID == "" || strings.TrimSpace(cfg.ServerURL) == "" || strings.TrimSpace(cfg.APIToken) == "" {
		return fmt.Errorf("artifact_id, server_url and api_token are required")
	}
	if planDigest == "" {
		return fmt.Errorf("plan_digest is required")
	}
	url := strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/") + "/api/devops-server/v1/artifact/" + artifactID + "/iac-apply-check"
	body, _ := json.Marshal(map[string]any{"plan_digest": planDigest})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIToken))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("iac apply check http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out checkResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return fmt.Errorf("decode iac apply check: %w", err)
	}
	if !out.Allowed {
		return fmt.Errorf("iac apply denied: %s", out.Reason)
	}
	fmt.Println("iac apply check allowed; plan digest matched")
	return nil
}
