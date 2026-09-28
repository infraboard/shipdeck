package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if cfg.Tool == "" {
		cfg.Tool = "phpunit"
	}
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	m, hint, err := collect(cfg.Workspace, cfg.ReportPath)
	status, summary, extra := "error", "", m.extra()
	if err != nil {
		summary = truncate(err.Error(), 480)
		_ = common.PostEvidence(cfg, cfg.BasePayload("unit_test", status, summary, extra))
		_ = common.WriteOutputEnv(outputKV(cfg, status, summary))
		fatal(err)
	}
	status, summary = m.status(), m.summary()
	if hint != "" {
		fmt.Printf("[php_unit_test] %s\n", hint)
	}
	payload := cfg.BasePayload("unit_test", status, summary, extra)
	productPath := ""
	if p, err := common.WriteUnitProductReport(common.UnitProductReport{
		Tool: cfg.Tool, RepoURL: cfg.RepoURL, GitSHA: cfg.GitSHA, GitRef: cfg.GitRef,
		Total: m.Total, Passed: m.Passed, Failed: m.Failed, Skipped: m.Skipped,
		PassRate: m.PassRate, DurationMs: m.DurationMs,
	}); err == nil {
		productPath = p
	}
	common.AttachReport(cfg, &payload, productPath, cfg.ReportPath, common.PathFromCollectHint(hint))
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	if err := common.WriteOutputEnv(outputKV(cfg, status, summary)); err != nil {
		fatal(err)
	}
	if status == "failed" {
		os.Exit(1)
	}
}

func collect(workspace, reportPath string) (unitMetrics, string, error) {
	if p := strings.TrimSpace(reportPath); p != "" {
		f, err := os.Open(p)
		if err != nil {
			return unitMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseJUnitXML(f)
		return m, "parsed report_path", err
	}
	ws := strings.TrimSpace(workspace)
	if ws == "" {
		ws = "/workspace"
	}
	if err := requirePhpProject(ws); err != nil {
		return unitMetrics{}, "", err
	}
	if err := composerInstallIfNeeded(ws); err != nil {
		return unitMetrics{}, "", err
	}
	if p, err := findJUnit(ws); err == nil {
		f, err := os.Open(p)
		if err != nil {
			return unitMetrics{}, "", err
		}
		defer f.Close()
		m, err := parseJUnitXML(f)
		return m, "auto-discovered "+p, err
	}
	out := filepath.Join(os.TempDir(), "phpunit-junit.xml")
	bin := phpunitBin(ws)
	fmt.Printf("[php_unit_test] %s --log-junit %s\n", bin, out)
	cmd := exec.Command(bin, "--log-junit", out)
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
	f, err := os.Open(out)
	if err != nil {
		return unitMetrics{}, "", fmt.Errorf("after phpunit: %w", err)
	}
	defer f.Close()
	m, err := parseJUnitXML(f)
	return m, "ran phpunit", err
}

func composerInstallIfNeeded(ws string) error {
	if st, err := os.Stat(filepath.Join(ws, "vendor", "autoload.php")); err == nil && !st.IsDir() {
		return nil
	}
	// Prefer image-bundled phpunit to avoid flaky composer extract on shared mounts.
	if os.Getenv("FORCE_COMPOSER_INSTALL") != "1" {
		if _, err := exec.LookPath("phpunit"); err == nil {
			fmt.Printf("[php_unit_test] skip composer install (using image phpunit)\n")
			return nil
		}
	}
	if _, err := os.Stat(filepath.Join(ws, "composer.json")); err != nil {
		return nil
	}
	if _, err := exec.LookPath("composer"); err != nil {
		return nil
	}
	fmt.Printf("[php_unit_test] composer install --no-interaction\n")
	cmd := exec.Command("composer", "install", "--no-interaction", "--prefer-dist")
	cmd.Dir = ws
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func phpunitBin(ws string) string {
	if v := strings.TrimSpace(os.Getenv("phpunit_bin")); v != "" {
		return v
	}
	local := filepath.Join(ws, "vendor", "bin", "phpunit")
	if st, err := os.Stat(local); err == nil && !st.IsDir() {
		return local
	}
	return "phpunit"
}

func outputKV(cfg common.ReportConfig, status, summary string) map[string]string {
	return map[string]string{"status": status, "kind": "unit_test", "tool": cfg.Tool, "digest": cfg.Digest, "dry_run": fmt.Sprintf("%v", cfg.DryRun), "summary": summary}
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
