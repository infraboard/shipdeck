package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

// covMetrics 与平台 coverage 证据字段对齐。
// go cover 稳定提供语句/行覆盖；branch_rate 仍为 0；diff_rate 在提供 base_ref 时由 cover∩diff 计算。
type covMetrics struct {
	LineRate   float64
	BranchRate float64
	DiffRate   float64
	Hits       common.LineHits // coverprofile 行命中；func 文本无此字段
}

// parseCoverProfile 解析 coverprofile（go test -coverprofile / go tool cover）。
func parseCoverProfile(r io.Reader) (covMetrics, error) {
	var m covMetrics
	m.Hits = make(common.LineHits)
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
		file, startLine, endLine, ok := parseCoverBlockPos(parts[0])
		if !ok {
			continue
		}
		n, err1 := strconv.Atoi(parts[1])
		c, err2 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil || n <= 0 {
			continue
		}
		stmts += n
		hit := c > 0
		if hit {
			covered += n
		}
		for ln := startLine; ln <= endLine; ln++ {
			m.Hits.SetHit(file, ln, hit)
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

// parseCoverBlockPos 解析 "path/file.go:1.2,3.4" → file, startLine, endLine。
func parseCoverBlockPos(pos string) (file string, startLine, endLine int, ok bool) {
	colon := strings.LastIndex(pos, ":")
	if colon <= 0 {
		return "", 0, 0, false
	}
	file = pos[:colon]
	rangePart := pos[colon+1:]
	comma := strings.IndexByte(rangePart, ',')
	if comma < 0 {
		return "", 0, 0, false
	}
	start, end := rangePart[:comma], rangePart[comma+1:]
	startLine, ok1 := coverLineNum(start)
	endLine, ok2 := coverLineNum(end)
	if !ok1 || !ok2 || startLine <= 0 || endLine < startLine {
		return "", 0, 0, false
	}
	return file, startLine, endLine, true
}

func coverLineNum(s string) (int, bool) {
	dot := strings.IndexByte(s, '.')
	if dot > 0 {
		s = s[:dot]
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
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
