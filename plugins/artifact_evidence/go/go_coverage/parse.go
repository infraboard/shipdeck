package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// covMetrics 与平台 coverage 证据字段对齐。
// go cover 只稳定提供语句/行覆盖；branch_rate、diff_rate 无数据时为 0。
type covMetrics struct {
	LineRate   float64
	BranchRate float64
	DiffRate   float64
}

// parseCoverProfile 解析 coverprofile（go test -coverprofile / go tool cover）。
func parseCoverProfile(r io.Reader) (covMetrics, error) {
	var m covMetrics
	sc := bufio.NewScanner(r)
	var stmts, covered int
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		// file.go:start.col,end.col numStmt count
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		n, err1 := strconv.Atoi(parts[1])
		c, err2 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil || n <= 0 {
			continue
		}
		stmts += n
		if c > 0 {
			covered += n
		}
	}
	if err := sc.Err(); err != nil {
		return m, err
	}
	if stmts > 0 {
		m.LineRate = float64(covered) / float64(stmts)
	}
	return m, nil
}

// parseCoverFunc 解析 `go tool cover -func` 文本，取 total 行百分比。
func parseCoverFunc(r io.Reader) (covMetrics, error) {
	var m covMetrics
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		// total:	(statements)	45.2%
		if !strings.HasPrefix(strings.ToLower(line), "total:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		pct := strings.TrimSuffix(fields[len(fields)-1], "%")
		v, err := strconv.ParseFloat(pct, 64)
		if err != nil {
			return m, fmt.Errorf("parse total percent: %w", err)
		}
		m.LineRate = v / 100.0
		return m, nil
	}
	if err := sc.Err(); err != nil {
		return m, err
	}
	return m, fmt.Errorf("no total line in cover -func output")
}

func detectAndParseCoverage(raw []byte) (covMetrics, error) {
	all := string(raw)
	trimmed := strings.TrimSpace(all)
	if strings.HasPrefix(trimmed, "mode:") {
		return parseCoverProfile(strings.NewReader(all))
	}
	if strings.Contains(strings.ToLower(all), "total:") {
		return parseCoverFunc(strings.NewReader(all))
	}
	return parseCoverProfile(strings.NewReader(all))
}

func (m covMetrics) summary() string {
	return fmt.Sprintf("coverage line_rate=%.4f branch_rate=%.4f diff_rate=%.4f",
		m.LineRate, m.BranchRate, m.DiffRate)
}

func (m covMetrics) extra() map[string]any {
	return map[string]any{
		"line_rate":   m.LineRate,
		"branch_rate": m.BranchRate,
		"diff_rate":   m.DiffRate,
	}
}
