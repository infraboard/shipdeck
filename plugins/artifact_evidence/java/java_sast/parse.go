package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type sevMetrics struct {
	Critical      int
	High          int
	Medium        int
	Low           int
	FindingsCount int
}

type spotBugsBugCollection struct {
	BugInstance []spotBugsBug `xml:"BugInstance"`
}

type spotBugsBug struct {
	Priority string `xml:"priority,attr"`
	Rank     string `xml:"rank,attr"`
	Category string `xml:"category,attr"`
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
		bumpSev(&m, spotBugsSeverity(b))
		m.FindingsCount++
	}
	return m, nil
}

// SpotBugs priority: 1=scariest … 5=of_concern; also map SECURITY category up.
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
