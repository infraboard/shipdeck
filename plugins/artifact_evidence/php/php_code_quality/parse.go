package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type cqMetrics struct {
	Score                     float64
	Rating, GateStatus        string
	SmellCountInt             int
	Issues                    []common.CQIssue
}

func runPhpLint(workspace string) (cqMetrics, error) {
	var issues []common.CQIssue
	err := filepath.WalkDir(workspace, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() {
				base := filepath.Base(path)
				if base == "vendor" || base == ".git" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".php") {
			return nil
		}
		out, _ := exec.Command("php", "-l", path).CombinedOutput()
		text := strings.TrimSpace(string(out))
		if strings.Contains(text, "No syntax errors") {
			return nil
		}
		issues = append(issues, common.CQIssue{
			Linter: "php", Rule: "syntax", File: path, Text: text, FixHint: "fix PHP syntax",
		})
		return nil
	})
	m := cqMetrics{SmellCountInt: len(issues), Issues: issues}
	m.Score = math.Max(0, 100-float64(m.SmellCountInt))
	m.Rating = ratingForSmells(m.SmellCountInt)
	if m.SmellCountInt == 0 {
		m.GateStatus = "passed"
	} else {
		m.GateStatus = "failed"
	}
	return m, err
}

func requirePhpTree(workspace string) error {
	found := false
	_ = filepath.WalkDir(workspace, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".php") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	if !found {
		if err := requirePhpProject(workspace); err != nil {
			return err
		}
	}
	return nil
}

func requirePhpProject(workspace string) error {
	for _, name := range []string{"composer.json", "phpunit.xml", "phpunit.xml.dist"} {
		if st, err := os.Stat(filepath.Join(workspace, name)); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("no PHP project markers under %s", workspace)
}

func ratingForSmells(n int) string {
	switch {
	case n == 0:
		return "A"
	case n <= 5:
		return "B"
	default:
		return "C"
	}
}

func (m cqMetrics) summary() string {
	return fmt.Sprintf("php lint smells=%d score=%.1f rating=%s gate=%s", m.SmellCountInt, m.Score, m.Rating, m.GateStatus)
}

func (m cqMetrics) extra() map[string]any {
	return map[string]any{"score": m.Score, "rating": m.Rating, "gate_status": m.GateStatus, "smell_count": m.SmellCountInt}
}
