package main

// SpotBugs findings + product report wiring helpers live beside parse.

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type sevMetrics struct {
	Critical      int
	High          int
	Medium        int
	Low           int
	FindingsCount int
	Findings      []common.SastFinding
}

type spotBugsBugCollection struct {
	BugInstance []spotBugsBug `xml:"BugInstance"`
}

type spotBugsBug struct {
	Type       string            `xml:"type,attr"`
	Priority   string            `xml:"priority,attr"`
	Rank       string            `xml:"rank,attr"`
	Category   string            `xml:"category,attr"`
	ShortMsg   string            `xml:"ShortMessage"`
	SourceLine []spotBugsSrcLine `xml:"SourceLine"`
}

type spotBugsSrcLine struct {
	SourcePath string `xml:"sourcepath,attr"`
	Start      string `xml:"start,attr"`
	Primary    string `xml:"primary,attr"`
}

func parseSpotBugsXML(r io.Reader) (sevMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sevMetrics{}, err
	}
	var doc spotBugsBugCollection
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return sevMetrics{}, fmt.Errorf("spotbugs xml: %w", err)
	}
	var m sevMetrics
	for _, b := range doc.BugInstance {
		sev := spotBugsSeverity(b)
		bumpSev(&m, sev)
		m.FindingsCount++
		file, line := spotBugsLocation(b)
		rule := strings.TrimSpace(b.Type)
		title := strings.TrimSpace(b.ShortMsg)
		if title == "" {
			title = rule
		}
		hint := "按 SpotBugs 规则 " + rule + " 修复"
		if file != "" {
			hint = fmt.Sprintf("打开 %s", file)
			if line > 0 {
				hint += fmt.Sprintf(":%d", line)
			}
			hint += "，按规则 " + rule + " 消除该问题后重跑 java_sast"
		}
		m.Findings = append(m.Findings, common.SastFinding{
			Severity: sev,
			RuleID:   rule,
			Title:    title,
			File:     file,
			Line:     line,
			FixHint:  hint,
		})
	}
	return m, nil
}

func spotBugsLocation(b spotBugsBug) (string, int) {
	var primary, anyFile string
	var primaryLine, anyLine int
	for _, sl := range b.SourceLine {
		path := strings.TrimSpace(sl.SourcePath)
		ln, _ := strconv.Atoi(strings.TrimSpace(sl.Start))
		if path == "" {
			continue
		}
		if anyFile == "" {
			anyFile, anyLine = path, ln
		}
		if strings.EqualFold(sl.Primary, "true") {
			primary, primaryLine = path, ln
		}
	}
	if primary != "" {
		return primary, primaryLine
	}
	return anyFile, anyLine
}

func spotBugsSeverity(b spotBugsBug) string {
	p := strings.TrimSpace(b.Priority)
	switch p {
	case "1":
		return "CRITICAL"
	case "2":
		return "HIGH"
	case "3":
		return "MEDIUM"
	default:
		if strings.EqualFold(b.Category, "SECURITY") {
			return "HIGH"
		}
		return "LOW"
	}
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

func findSpotBugsXML(workspace string) (string, error) {
	candidates := []string{
		filepath.Join(workspace, "target", "spotbugsXml.xml"),
		filepath.Join(workspace, "build", "reports", "spotbugs", "main.xml"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	var found string
	_ = filepath.Walk(workspace, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || found != "" {
			return nil
		}
		if strings.EqualFold(info.Name(), "spotbugsXml.xml") {
			found = path
		}
		return nil
	})
	if found == "" {
		return "", fmt.Errorf("spotbugsXml.xml not found under %s (set report_path or run SpotBugs in build)", workspace)
	}
	return found, nil
}

func (m sevMetrics) summary() string {
	return fmt.Sprintf("sast findings=%d critical=%d high=%d medium=%d low=%d",
		m.FindingsCount, m.Critical, m.High, m.Medium, m.Low)
}

func (m sevMetrics) extra() map[string]any {
	return map[string]any{
		"critical":       m.Critical,
		"high":           m.High,
		"medium":         m.Medium,
		"low":            m.Low,
		"findings_count": m.FindingsCount,
	}
}
