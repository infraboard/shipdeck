package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type cqMetrics struct {
	Score                          float64
	Rating, GateStatus             string
	Issues                         []common.CQIssue
	SmellCountInt                  int
}

func requireCargoProject(workspace string) error {
	for _, name := range []string{"Cargo.toml", "Cargo.toml.orig"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no Cargo.toml under %s", workspace)
}

func runClippy(workspace string) (string, string, error) {
	out := filepath.Join(os.TempDir(), "clippy.jsonl")
	fmt.Printf("[rust_code_quality] cargo clippy --message-format=json\n")
	args := []string{"clippy", "--message-format=json", "--", "-W", "clippy::all"}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("clippy_deny_warnings")), "true") {
		args = []string{"clippy", "--message-format=json", "--", "-D", "warnings"}
	}
	cmd := exec.Command("cargo", args...)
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

func parseClippyJSONStream(r io.Reader) (cqMetrics, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var issues []common.CQIssue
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
					FileName string `json:"file_name"`
					LineStart int   `json:"line_start"`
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
		code := "clippy"
		if msg.Message.Code != nil && msg.Message.Code.Code != "" {
			code = msg.Message.Code.Code
		}
		file, lineNo := "", 0
		if len(msg.Message.Spans) > 0 {
			file = msg.Message.Spans[0].FileName
			lineNo = msg.Message.Spans[0].LineStart
		}
		issues = append(issues, common.CQIssue{
			Linter: "clippy", Rule: code, File: file, Line: lineNo,
			Text: msg.Message.Message, FixHint: "address clippy " + code,
		})
	}
	m := cqMetrics{SmellCountInt: len(issues), Issues: issues}
	m.Score = math.Max(0, 100-float64(m.SmellCountInt))
	m.Rating = ratingForSmells(m.SmellCountInt)
	if m.SmellCountInt == 0 {
		m.GateStatus = "passed"
	} else {
		m.GateStatus = "failed"
	}
	return m, sc.Err()
}

func ratingForSmells(n int) string {
	switch {
	case n == 0:
		return "A"
	case n <= 5:
		return "B"
	case n <= 20:
		return "C"
	default:
		return "D"
	}
}

func (m cqMetrics) summary() string {
	return fmt.Sprintf("clippy smells=%d score=%.1f rating=%s gate=%s", m.SmellCountInt, m.Score, m.Rating, m.GateStatus)
}

func (m cqMetrics) extra() map[string]any {
	return map[string]any{"score": m.Score, "rating": m.Rating, "gate_status": m.GateStatus, "smell_count": m.SmellCountInt}
}
