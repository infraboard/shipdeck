package main

import (
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/plugins/tencent_sync/lighthouse/sync"
)

func main() {
	started := time.Now().UTC()
	cfg, err := sync.LoadConfigFromEnv()
	if err != nil {
		// config 尚未就绪时用临时 logger
		lg := sync.NewLog(syncEnvDebug())
		lg.Error("config error: %v", err)
		writeOutput(lg, map[string]string{
			"status":        "failed",
			"error":         err.Error(),
			"synced_count":  "0",
			"failed_count":  "0",
			"fetched_count": "0",
			"deleted_count": "0",
			"missing_count": "0",
			"started_at":    started.Format(time.RFC3339),
			"finished_at":   time.Now().UTC().Format(time.RFC3339),
		})
		os.Exit(1)
	}
	lg := cfg.Logger()

	var upsert sync.Upserter
	if !cfg.DryRun {
		upsert = sync.NewHTTPUpserterWithLog(cfg.ServerURL, cfg.APIToken, lg)
	}

	result, err := sync.Run(cfg, upsert)
	if err != nil {
		writeOutput(lg, map[string]string{
			"status":        "failed",
			"error":         err.Error(),
			"synced_count":  "0",
			"failed_count":  "0",
			"fetched_count": "0",
			"deleted_count": "0",
			"missing_count": "0",
			"environment":   cfg.Environment,
			"environment_id": cfg.EnvironmentID,
			"region":        cfg.Region,
			"debug":         boolStr(cfg.Debug),
			"started_at":    started.Format(time.RFC3339),
			"finished_at":   time.Now().UTC().Format(time.RFC3339),
		})
		os.Exit(1)
	}

	out := result.OutputEnv(cfg)
	out["started_at"] = started.Format(time.RFC3339)
	out["finished_at"] = time.Now().UTC().Format(time.RFC3339)
	writeOutput(lg, out)
	os.Exit(result.ExitCode())
}

func writeOutput(lg *sync.Log, kv map[string]string) {
	if lg == nil {
		lg = sync.NewLog(false)
	}
	// 优先容器内挂载点，避免误用 env-file 里注入的宿主机 OUTPUT_ENV_FILE
	path := strings.TrimSpace(os.Getenv("DOCKER_RUNNER_OUTPUT_MOUNT_PATH"))
	if path == "" {
		path = strings.TrimSpace(os.Getenv("OUTPUT_ENV_FILE"))
	}
	if path == "" {
		path = "/tmp/output.env"
	}
	var b strings.Builder
	for k, v := range kv {
		v = strings.ReplaceAll(v, "\n", " ")
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		lg.Error("write output.env failed path=%s: %v", path, err)
		return
	}
	lg.Info("wrote output.env path=%s keys=%d", path, len(kv))
	lg.Debug("output.env contents:\n%s", strings.TrimSpace(b.String()))
}

func syncEnvDebug() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DEBUG")))
	if v == "" {
		v = strings.ToLower(strings.TrimSpace(os.Getenv("debug")))
	}
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func boolStr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
