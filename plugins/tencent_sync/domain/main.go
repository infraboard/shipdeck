package main

import (
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/plugins/tencent_sync/domain/sync"
)

func main() {
	started := time.Now().UTC()
	cfg, err := sync.LoadConfigFromEnv()
	if err != nil {
		lg := sync.NewLog(envDebug())
		lg.Error("config error: %v", err)
		writeOutput(lg, map[string]string{
			"status":     "failed",
			"error":      err.Error(),
			"started_at": started.Format(time.RFC3339),
			"finished_at": time.Now().UTC().Format(time.RFC3339),
		})
		os.Exit(1)
	}
	lg := cfg.Logger()

	var cli *sync.PlatformClient
	if !cfg.DryRun {
		cli = sync.NewPlatformClient(cfg.ServerURL, cfg.APIToken, lg)
	}

	result, err := sync.Run(cfg, cli)
	if err != nil {
		writeOutput(lg, map[string]string{
			"status":         "failed",
			"error":          err.Error(),
			"environment":    cfg.Environment,
			"environment_id": cfg.EnvironmentID,
			"started_at":     started.Format(time.RFC3339),
			"finished_at":    time.Now().UTC().Format(time.RFC3339),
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
		lg.Error("write output.env failed: %v", err)
		return
	}
	lg.Info("wrote output.env path=%s", path)
}

func envDebug() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DEBUG")))
	if v == "" {
		v = strings.ToLower(strings.TrimSpace(os.Getenv("debug")))
	}
	return v == "1" || v == "true" || v == "yes" || v == "on"
}
