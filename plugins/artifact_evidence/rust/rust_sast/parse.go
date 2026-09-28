package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type sevMetrics struct {
	Critical, High, Medium, Low, FindingsCount int
	Findings                                   []common.SastFinding
}

func requireCargoProject(workspace string) error {
	for _, name := range []string{"Cargo.toml", "Cargo.toml.orig"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no Cargo.toml under %s", workspace)
}

func runClippySast(workspace string) (string, string, error) {
	out := filepath.Join(os.TempDir(), "clippy_sast.jsonl")
	fmt.Printf("[rust_sast] cargo clippy (security lints)\n")
	cmd := exec.Command("cargo", "clippy", "--message-format=json", "--",
		"-W", "clippy::undocumented_unsafe_blocks",
		"-W", "clippy::mem_forget",
		"-W", "clippy::integer_arithmetic",
	)
	cmd.Dir = workspace
	f, err := os.Create(out)
	if err != nil {
		return "", "", err
	}
	cmd.Stdout = f
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
	f.Close()
	return out, "ran cargo clippy", nil
}

func parseClippySast(r io.Reader) (sevMetrics, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var m sevMetrics
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || !strings.HasPrefix(line, "{") {
			continue
		}
		var msg struct {
			Reason  string `json:"reason"`
			Message struct {
				Code    *struct{ Code string `json:"code"` } `json:"code"`
				Level   string `json:"level"`
				Message string `json:"message"`
				Spans   []struct {
					FileName  string `json:"file_name"`
					LineStart int    `json:"line_start"`
				} `json:"spans"`
			} `json:"message"`
		}
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		if msg.Reason != "compiler-message" {
			continue
		}
		lvl := strings.ToLower(msg.Message.Level)
		if lvl != "warning" && lvl != "error" {
			continue
		}
		sev := "MEDIUM"
		if lvl == "error" {
			sev = "HIGH"
		}
		bumpSev(&m, sev)
		m.FindingsCount++
		rule := "clippy"
		if msg.Message.Code != nil {
			rule = msg.Message.Code.Code
		}
		file, lineNo := "", 0
		if len(msg.Message.Spans) > 0 {
			file = msg.Message.Spans[0].FileName
			lineNo = msg.Message.Spans[0].LineStart
		}
		m.Findings = append(m.Findings, common.SastFinding{
			RuleID: rule, Severity: sev, File: file, Line: lineNo,
			Title: msg.Message.Message, FixHint: "fix clippy " + rule,
		})
	}
	return m, sc.Err()
}

func bumpSev(m *sevMetrics, severity string) {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL", "CRIT":
		m.Critical++
	case "HIGH", "ERROR":
		m.High++
	case "MEDIUM", "MODERATE", "WARNING", "WARN":
		m.Medium++
	default:
		m.Low++
	}
}

func (m sevMetrics) summary() string {
	return fmt.Sprintf("sast findings=%d critical=%d high=%d medium=%d low=%d",
		m.FindingsCount, m.Critical, m.High, m.Medium, m.Low)
}

func (m sevMetrics) extra() map[string]any {
	return map[string]any{
		"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low,
		"findings_count": m.FindingsCount,
	}
}
