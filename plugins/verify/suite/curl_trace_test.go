package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRewriteCurlArgsCapturesDiscardedBody(t *testing.T) {
	call, args, body := rewriteCurlArgs([]string{
		"-sS", "-o", "/dev/null", "-w", "%{http_code}", "--max-time", "20", "http://127.0.0.1:9080/",
	})
	if body != "" {
		defer os.Remove(body)
	}
	if call.method != "GET" || call.url != "http://127.0.0.1:9080/" || call.failHard {
		t.Fatalf("call = %#v", call)
	}
	if body == "" || strings.Contains(strings.Join(args, " "), "/dev/null") {
		t.Fatalf("args = %q body = %q", args, body)
	}
}

func TestRewriteCurlArgsFailCluster(t *testing.T) {
	call, _, _ := rewriteCurlArgs([]string{"-fsS", "--max-time", "20", "http://127.0.0.1:9080/"})
	if !call.failHard || call.method != "GET" || call.url != "http://127.0.0.1:9080/" {
		t.Fatalf("call = %#v", call)
	}
}

func TestRunCurlShimRecordsCase(t *testing.T) {
	if realCurl() == "" {
		t.Skip("curl is not installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>Demo Shop</title>"))
	}))
	defer srv.Close()
	dir := t.TempDir()
	t.Setenv("SUITE_REPORT_DIR", dir)
	t.Setenv("SUITE_TRACK_KIND", "e2e")
	code := runCurlShim([]string{"-sS", "-o", "/dev/null", "-w", "%{http_code}", "--max-time", "20", srv.URL + "/"})
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	cases, err := os.ReadFile(filepath.Join(dir, "shipdeck-curl-cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(cases)
	if !strings.Contains(text, "端到端") || !strings.Contains(text, "HTTP 200") || !strings.Contains(text, "Demo Shop") {
		t.Fatalf("cases = %q", text)
	}
	log, err := os.ReadFile(filepath.Join(dir, "shipdeck-curl.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(log), "curl ") || !strings.Contains(string(log), srv.URL) {
		t.Fatalf("log = %q", log)
	}
	if locateSuiteReport(dir, "") != "" {
		t.Fatal("curl trace is the task log, not the report")
	}
	body := noteSuiteReport(EvidenceBody{Summary: "e2e ok"}, "")
	if body.Summary != "e2e ok" || body.Payload["cases"] != nil {
		t.Fatalf("body = %#v", body)
	}
}
