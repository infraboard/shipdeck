package main

// register_artifact — 调用 POST /artifact/register，把推送后的 digest/URI 登记为平台制品。

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	req, err := loadRegisterRequest(cfg)
	if err != nil {
		fatal(err)
	}
	if err := validateRegister(cfg, req); err != nil {
		fatal(err)
	}

	resp, err := common.PostRegister(cfg, req)
	if err != nil {
		_ = common.WriteOutputEnv(map[string]string{
			"status": "failed",
			"error":  err.Error(),
			"digest": str(req["digest"]),
		})
		fatal(err)
	}

	artifactID := firstString(resp, "id", "artifact_id")
	if artifactID == "" && cfg.DryRun {
		artifactID = "dry-run"
	}
	digest := str(req["digest"])
	out := map[string]string{
		"status":           "succeeded",
		"artifact_id":      artifactID,
		"digest":           digest,
		"uri":              str(req["uri"]),
		"tag":              str(req["tag"]),
		"service_id":       str(req["service_id"]),
		"environment_id":   str(req["environment_id"]),
		"dry_run":          fmt.Sprintf("%v", cfg.DryRun),
		"pipeline_task_id": str(req["pipeline_task_id"]),
	}
	if err := common.WriteOutputEnv(out); err != nil {
		fatal(err)
	}
	fmt.Printf("[register_artifact] ok artifact_id=%s digest=%s dry_run=%v\n", artifactID, digest, cfg.DryRun)
}

func loadRegisterRequest(cfg common.ReportConfig) (map[string]any, error) {
	imageURI := env("image", env("uri", env("target_image", "")))
	tag := env("tag", "")
	repo := env("repository", "")
	digest := cfg.Digest
	if digest == "" {
		digest = env("image_digest", "")
	}
	if imageURI != "" {
		if repo == "" || tag == "" {
			r, t := splitImageRef(imageURI)
			if repo == "" {
				repo = r
			}
			if tag == "" {
				tag = t
			}
		}
	}
	ns := cfg.Namespace
	if ns == "" {
		ns = env("namespace", "")
	}
	serviceID := cfg.ServiceID
	if serviceID == "" {
		serviceID = env("service_id", "")
	}
	envID := env("environment_id", "")
	artType := env("type", "image")
	deployable := envBool("deployable", true)

	body := map[string]any{
		"namespace":            ns,
		"application_id":       env("application_id", ""),
		"service_id":           serviceID,
		"environment_id":       envID,
		"env_name":             env("env_name", ""),
		"type":                 artType,
		"slot":                 env("slot", "main"),
		"variant":              env("variant", "release"),
		"platform":             env("platform", ""),
		"name":                 env("name", ""),
		"repository":           repo,
		"tag":                  tag,
		"digest":               digest,
		"registry_facility_id": env("registry_facility_id", ""),
		"uri":                  imageURI,
		"build_id":             cfg.BuildID,
		"pipeline_task_id":     cfg.PipelineTaskID,
		"git_sha":              cfg.GitSHA,
		"git_ref":              cfg.GitRef,
		"deployable":           deployable,
		"remark":               env("remark", ""),
	}
	if labels := parseLabels(env("labels", "")); len(labels) > 0 {
		body["labels"] = labels
	}
	return body, nil
}

func validateRegister(cfg common.ReportConfig, req map[string]any) error {
	if cfg.ServerURL == "" {
		return fmt.Errorf("server_url is required")
	}
	if cfg.APIToken == "" {
		return fmt.Errorf("api_token is required")
	}
	if str(req["service_id"]) == "" {
		return fmt.Errorf("service_id is required")
	}
	if str(req["environment_id"]) == "" {
		return fmt.Errorf("environment_id is required")
	}
	if str(req["namespace"]) == "" {
		return fmt.Errorf("namespace is required")
	}
	if str(req["type"]) == "" {
		return fmt.Errorf("type is required (image|package|binary|chart|other)")
	}
	if str(req["digest"]) == "" && str(req["uri"]) == "" {
		return fmt.Errorf("digest or uri/image is required")
	}
	return nil
}

func splitImageRef(ref string) (repo, tag string) {
	ref = strings.TrimPrefix(strings.TrimSpace(ref), "docker://")
	if ref == "" {
		return "", ""
	}
	if i := strings.Index(ref, "@"); i >= 0 {
		return ref[:i], ""
	}
	slash := strings.LastIndex(ref, "/")
	colon := strings.LastIndex(ref, ":")
	if colon > slash {
		return ref[:colon], ref[colon+1:]
	}
	return ref, ""
}

func parseLabels(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	out := map[string]string{}
	if strings.HasPrefix(raw, "{") {
		_ = json.Unmarshal([]byte(raw), &out)
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out
}

func env(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

func envBool(k string, def bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(k)))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func str(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := str(m[k]); s != "" {
			return s
		}
	}
	return ""
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
