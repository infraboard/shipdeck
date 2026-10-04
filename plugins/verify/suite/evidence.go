package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// EvidenceBody 写到 misc 证据上的内容。不含账号明文。
type EvidenceBody struct {
	Digest         string         `json:"digest,omitempty"`
	ArtifactID     string         `json:"artifact_id,omitempty"`
	ServiceID      string         `json:"service_id,omitempty"`
	Namespace      string         `json:"namespace,omitempty"`
	GitSHA         string         `json:"git_sha,omitempty"`
	GitRef         string         `json:"git_ref,omitempty"`
	Tool           string         `json:"tool,omitempty"`
	Status         string         `json:"status"`
	Summary        string         `json:"summary,omitempty"`
	PipelineTaskID string         `json:"pipeline_task_id,omitempty"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
	MiscKind       string         `json:"misc_kind"`
	Title          string         `json:"title,omitempty"`
	Payload        map[string]any `json:"payload,omitempty"`
	RawRef         string         `json:"raw_ref,omitempty"`
}

func miscKind(trackKey string) string {
	switch strings.ToLower(strings.TrimSpace(trackKey)) {
	case "security":
		return "dast"
	default:
		return strings.ToLower(strings.TrimSpace(trackKey))
	}
}

func evidenceStatus(exitCode int) string {
	if exitCode == 0 {
		return "succeeded"
	}
	return "failed"
}

func storedPhase(phase, targetMode string) string {
	phase = strings.ToLower(strings.TrimSpace(phase))
	mode := strings.ToLower(strings.TrimSpace(targetMode))
	if mode == "pre" {
		if phase == "" || phase == "stage" || phase == "formal" {
			return "pre"
		}
		return phase
	}
	if mode == "candidate" {
		if phase == "" || phase == "stage" || phase == "formal" {
			return "gray"
		}
		return phase
	}
	if phase == "" || phase == "stage" {
		return "formal"
	}
	return phase
}

func buildEvidence(p runParams, exitCode int, summary, resolvedSHA string) EvidenceBody {
	phase := storedPhase(p.Phase, p.TargetMode)
	payload := map[string]any{
		"environment_id":   p.EnvironmentID,
		"environment_type": strings.ToLower(strings.TrimSpace(p.EnvironmentType)),
		"phase":            phase,
		"target_url":       p.TargetURL,
		"target_mode":      p.TargetMode,
		"track_key":        p.Kind,
		"git_sha":          resolvedSHA,
	}
	if peers := strings.TrimSpace(p.Peers); peers != "" {
		payload["peers"] = peers
	}
	if text := strings.TrimSpace(summary); text != "" {
		payload["report"] = text
	}
	return EvidenceBody{
		Digest:         p.Digest,
		ArtifactID:     p.ArtifactID,
		ServiceID:      p.ServiceID,
		Namespace:      p.Namespace,
		GitSHA:         resolvedSHA,
		GitRef:         p.GitRef,
		PipelineTaskID: strings.TrimSpace(p.PipelineTaskID),
		Tool:           "suite_verify",
		Status:         evidenceStatus(exitCode),
		Summary:        summary,
		IdempotencyKey: strings.TrimSpace(p.PipelineTaskID) + ":" + p.Kind + ":" + p.ArtifactID,
		MiscKind:       miscKind(p.Kind),
		Title:          p.Kind,
		Payload:        payload,
	}
}

type evidenceSubject struct {
	ArtifactID string `json:"artifact_id"`
	Digest     string `json:"digest"`
	ServiceID  string `json:"service_id"`
}

func parseSubjects(raw string) []evidenceSubject {
	for _, candidate := range []string{raw, strings.ReplaceAll(raw, `\"`, `"`)} {
		var list []evidenceSubject
		if err := json.Unmarshal([]byte(candidate), &list); err == nil && len(list) > 0 {
			return list
		}
	}
	return nil
}

func subjectsOf(p runParams) []evidenceSubject {
	raw := strings.TrimSpace(os.Getenv("subjects"))
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("SUBJECTS"))
	}
	if raw != "" {
		if list := parseSubjects(raw); len(list) > 0 {
			return list
		}
	}
	return []evidenceSubject{{
		ArtifactID: p.ArtifactID,
		Digest:     p.Digest,
		ServiceID:  p.ServiceID,
	}}
}

func postTrackReport(p runParams, exitCode int, summary, rawRef string, cases []suiteCase) error {
	if strings.TrimSpace(p.PipelineTaskID) == "" || strings.TrimSpace(p.ServerURL) == "" {
		return fmt.Errorf("pipeline_task_id and server_url are required")
	}
	body := map[string]any{
		"namespace":        p.Namespace,
		"pipeline_task_id": p.PipelineTaskID,
		"summary":          summary,
		"raw_ref":          rawRef,
		"target_url":       p.TargetURL,
		"cases":            reportCases(cases),
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := strings.TrimRight(p.ServerURL, "/") + "/api/devops-server/v1/application_release/track-runs/report"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.APIToken != "" {
		req.Header.Set("Authorization", "Bearer "+p.APIToken)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("track report %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return nil
}

func reportCases(cases []suiteCase) []map[string]any {
	if len(cases) > 40 {
		cases = cases[:40]
	}
	out := make([]map[string]any, 0, len(cases))
	for _, item := range cases {
		out = append(out, map[string]any{
			"name":   item.Name,
			"method": item.Method,
			"url":    item.URL,
			"expect": item.Expect,
			"actual": item.Actual,
			"passed": item.Passed,
			"detail": oneLine(item.Detail, 160),
		})
	}
	return out
}

func postEvidence(serverURL, token string, body EvidenceBody) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := strings.TrimRight(serverURL, "/") + "/api/devops-server/v1/artifact/evidence/misc"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("evidence %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return nil
}
