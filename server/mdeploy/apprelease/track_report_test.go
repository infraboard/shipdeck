package apprelease

import "testing"

func TestNormalizeTrackReportDedupesAndCapsDetail(t *testing.T) {
	long := stringsRepeat("响", 400)
	report := NormalizeTrackReport(&TrackReport{
		Summary: "端到端 1 通过 0 失败",
		Cases: []TrackReportCase{
			{Name: "端到端", Method: "GET", URL: "http://127.0.0.1/", Actual: "HTTP 200", Passed: true, Detail: long},
			{Name: "端到端", Method: "GET", URL: "http://127.0.0.1/", Actual: "HTTP 200", Passed: true, Detail: long},
			{Name: "端到端", Method: "GET", URL: "http://127.0.0.1/missing", Actual: "HTTP 500", Passed: false},
		},
	})
	if report == nil || report.Passed != 1 || report.Failed != 1 || len(report.Cases) != 2 {
		t.Fatalf("report = %#v", report)
	}
	if len([]rune(report.Cases[0].Detail)) != 160 {
		t.Fatalf("detail len = %d", len([]rune(report.Cases[0].Detail)))
	}
}

func TestReportReadyRequiresFile(t *testing.T) {
	if ReportReady(&TrackReport{Summary: "通过 1，失败 0", Cases: []TrackReportCase{{Name: "接口", Passed: true}}}) {
		t.Fatal("summary and cases are not a report file")
	}
	if !ReportReady(&TrackReport{RawRef: "osf://env/fac/bucket/report.html"}) {
		t.Fatal("raw_ref is the report")
	}
}

func TestNormalizeTrackReportEmpty(t *testing.T) {
	if NormalizeTrackReport(&TrackReport{}) != nil {
		t.Fatal("empty report should drop")
	}
}

func stringsRepeat(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}
