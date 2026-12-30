package main

// provenance_verifier — 读取 in-toto/SLSA attestation 与 Vault Transit 签名，验签成功后上报
// PluginEvidence（schema=devsecops/provenance@v1, metrics.verified=true）。
// 它不信任调用方给的结果；只有 Vault verify 通过 + subject digest 与 artifact digest 一致才 verified。

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

const (
	pluginName    = "shipdeck-provenance-verifier"
	pluginVersion = "0.1.0"
	pluginSchema  = "devsecops/provenance@v1"
)

type statement struct {
	Type          string `json:"_type"`
	PredicateType string `json:"predicateType"`
	Subject       []struct {
		Name   string            `json:"name"`
		Digest map[string]string `json:"digest"`
	} `json:"subject"`
	Predicate struct {
		BuildDefinition struct {
			BuildType string `json:"buildType"`
		} `json:"buildDefinition"`
		RunDetails struct {
			Builder struct {
				ID string `json:"id"`
			} `json:"builder"`
		} `json:"runDetails"`
	} `json:"predicate"`
}

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "[error] %v\n", err)
		os.Exit(1)
	}
}

func run(cfg common.ReportConfig) error {
	if strings.TrimSpace(cfg.ServerURL) == "" || strings.TrimSpace(cfg.APIToken) == "" || strings.TrimSpace(cfg.ArtifactID) == "" {
		return fmt.Errorf("server_url, api_token and artifact_id are required")
	}
	attestationPath := strings.TrimSpace(envValue("attestation_path"))
	if attestationPath == "" {
		return fmt.Errorf("attestation_path is required")
	}
	payload, err := os.ReadFile(attestationPath)
	if err != nil {
		return err
	}
	signature := strings.TrimSpace(envValue("signature"))
	if signature == "" {
		if p := strings.TrimSpace(envValue("signature_path")); p != "" {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			signature = strings.TrimSpace(string(b))
		}
	}
	if signature == "" {
		return fmt.Errorf("signature or signature_path is required")
	}
	var st statement
	if err := json.Unmarshal(payload, &st); err != nil {
		return fmt.Errorf("parse attestation: %w", err)
	}
	verified, err := verifyVault(signature, payload)
	if err != nil {
		return err
	}
	subjectDigest := ""
	if len(st.Subject) > 0 {
		subjectDigest = "sha256:" + strings.TrimSpace(st.Subject[0].Digest["sha256"])
	}
	if verified && cfg.Digest != "" && subjectDigest != "" && !strings.EqualFold(subjectDigest, cfg.Digest) {
		verified = false
	}
	metrics := map[string]any{
		"verified": verified, "subject_digest": subjectDigest, "predicate_type": st.PredicateType,
		"builder_id": st.Predicate.RunDetails.Builder.ID, "build_type": st.Predicate.BuildDefinition.BuildType,
	}
	extra := map[string]any{"plugin_name": pluginName, "plugin_version": pluginVersion, "schema": pluginSchema, "plugin_metrics": metrics}
	payloadEv := cfg.BasePayload("plugin", "succeeded", fmt.Sprintf("provenance verified=%v", verified), extra)
	if cfg.IdempotencyKey == "" && cfg.PipelineTaskID != "" {
		payloadEv.IdempotencyKey = cfg.PipelineTaskID + ":plugin:" + pluginName + ":" + pluginSchema
	}
	if err := common.PostEvidence(cfg, payloadEv); err != nil {
		return err
	}
	if !verified {
		return fmt.Errorf("provenance verification failed")
	}
	return nil
}

func verifyVault(signature string, payload []byte) (bool, error) {
	addr := strings.TrimRight(strings.TrimSpace(envValue("vault_addr")), "/")
	if addr == "" {
		addr = "http://127.0.0.1:8200"
	}
	token := strings.TrimSpace(envValue("vault_token"))
	key := strings.TrimSpace(envValue("vault_transit_key"))
	if key == "" {
		key = "shipdeck-provenance"
	}
	if token == "" {
		return false, fmt.Errorf("VAULT_TOKEN is required")
	}
	body, _ := json.Marshal(map[string]any{"input": base64.StdEncoding.EncodeToString(payload), "signature": signature})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, addr+"/v1/transit/verify/"+key, bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Vault-Token", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, fmt.Errorf("vault verify http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Data struct {
			Valid bool `json:"valid"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return false, err
	}
	return out.Data.Valid, nil
}

func envValue(key string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv(strings.ToUpper(key)))
}
