package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocateSuiteReportIgnoresProbeFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "shipdeck-verify-cases.tsv"), []byte("a\tb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shipdeck-verify.log"), []byte("curl ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if locateSuiteReport(dir, "") != "" {
		t.Fatal("probe files are not a report")
	}
	body := noteSuiteReport(EvidenceBody{Summary: "e2e ok"}, "")
	if body.Summary != "e2e ok" {
		t.Fatalf("summary = %q", body.Summary)
	}
	if body.Payload["cases"] != nil || body.Payload["report_format"] != nil {
		t.Fatalf("payload = %#v", body.Payload)
	}
}

func TestLocateSuiteReportUsesDeclaredFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "out", "result.md")
	if err := os.WriteFile(path, []byte("# done\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.html"), []byte("<p>other</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := locateSuiteReport(dir, "out/result.md")
	if got != path {
		t.Fatalf("path = %s", got)
	}
	body := noteSuiteReport(EvidenceBody{Summary: "e2e ok", Payload: map[string]any{"target_url": "http://127.0.0.1/"}}, got)
	if body.Summary != "e2e ok" {
		t.Fatalf("summary = %q", body.Summary)
	}
	if body.Payload["report_format"] != "markdown" || body.Payload["report_name"] != "result.md" {
		t.Fatalf("payload = %#v", body.Payload)
	}
	if body.Payload["target_url"] != "http://127.0.0.1/" {
		t.Fatal("payload fields were replaced")
	}
	if locateSuiteReport(dir, "../secret.txt") != "" {
		t.Fatal("escaped path")
	}
}

func TestLocateSuiteReportConventionOrder(t *testing.T) {
	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "report.html")
	if err := os.WriteFile(htmlPath, []byte("<p>ok</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte("# ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if locateSuiteReport(dir, "") != htmlPath {
		t.Fatal("html comes before markdown when the suite did not name a file")
	}
}

func TestWriteSuiteTranscriptStillPrintsProbeLog(t *testing.T) {
	dir := t.TempDir()
	cases := "接口\tGET\thttp://127.0.0.1:9080/orders\t服务有响应\tHTTP 200\t1\t18\t服务按成功响应返回\n"
	if err := os.WriteFile(filepath.Join(dir, "shipdeck-verify-cases.tsv"), []byte(cases), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shipdeck-verify.log"), []byte("$ curl http://127.0.0.1:9080/orders\nhttp 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var transcript bytes.Buffer
	writeSuiteTranscript(&transcript, dir)
	text := transcript.String()
	if !strings.Contains(text, "PASS") || !strings.Contains(text, "curl http://127.0.0.1:9080/orders") {
		t.Fatalf("transcript = %q", text)
	}
}

func TestUploadSuiteReportStoresRawRef(t *testing.T) {
	var putBody []byte
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method %s", r.Method)
		}
		putBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer store.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/devops-server/v1/artifact/evidence/upload-url" {
			t.Fatalf("path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Fatal("missing token")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"upload_url":"` + store.URL + `","raw_ref":"osf://env/fac/bucket/report.html"}`))
	}))
	defer api.Close()
	dir := t.TempDir()
	path := filepath.Join(dir, "report.html")
	if err := os.WriteFile(path, []byte("<p>shop</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	ref, err := uploadSuiteReport(runParams{
		ServerURL:     api.URL,
		APIToken:      "tok",
		EnvironmentID: "env-1",
		Namespace:     "default",
		Digest:        "sha256:abc",
	}, path)
	if err != nil {
		t.Fatal(err)
	}
	if ref != "osf://env/fac/bucket/report.html" {
		t.Fatalf("ref = %s", ref)
	}
	if string(putBody) != "<p>shop</p>" {
		t.Fatalf("body = %q", putBody)
	}
}
