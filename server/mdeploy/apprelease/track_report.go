package apprelease

import "strings"

const trackReportCaseLimit = 40

// ReportReady 这次运行有可以打开的报告文件。用例和摘要不是报告。
func ReportReady(report *TrackReport) bool {
	return report != nil && strings.TrimSpace(report.RawRef) != ""
}

func reportRecorded(report *TrackReport) bool {
	if report == nil {
		return false
	}
	return len(report.Cases) > 0 || strings.TrimSpace(report.RawRef) != "" || strings.TrimSpace(report.Summary) != ""
}

// NormalizeTrackReport 收成阶段上能放下的摘要。相同用例只留一条，明细截断。
func NormalizeTrackReport(report *TrackReport) *TrackReport {
	if report == nil {
		return nil
	}
	report.Summary = shortReportText(report.Summary, 200)
	report.RawRef = strings.TrimSpace(report.RawRef)
	report.TargetURL = strings.TrimSpace(report.TargetURL)
	seen := map[string]struct{}{}
	cases := make([]TrackReportCase, 0, len(report.Cases))
	passed, failed := 0, 0
	for _, item := range report.Cases {
		item.Name = shortReportText(item.Name, 80)
		item.Method = shortReportText(item.Method, 16)
		item.URL = shortReportText(item.URL, 200)
		item.Expect = shortReportText(item.Expect, 120)
		item.Actual = shortReportText(item.Actual, 120)
		item.Detail = shortReportText(item.Detail, 160)
		if item.Name == "" && item.URL == "" && item.Actual == "" {
			continue
		}
		key := item.Name + "\t" + item.Method + "\t" + item.URL + "\t" + item.Actual
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if item.Passed {
			passed++
		} else {
			failed++
		}
		cases = append(cases, item)
		if len(cases) >= trackReportCaseLimit {
			break
		}
	}
	report.Cases = cases
	if len(cases) > 0 {
		report.Passed = passed
		report.Failed = failed
	}
	if !reportRecorded(report) {
		return nil
	}
	return report
}

func shortReportText(text string, n int) string {
	text = strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	runes := []rune(text)
	if len(runes) > n {
		return string(runes[:n])
	}
	return text
}
