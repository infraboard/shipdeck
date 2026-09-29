package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAttachSuiteReport(t *testing.T) {
	dir := t.TempDir()
	cases := "接口\tGET\thttp://127.0.0.1:9080/orders\t服务有响应（2xx、3xx，或 404/405）\tHTTP 200\t1\t18\t服务按成功响应返回\n" +
		"依赖服务\tGET\thttp://127.0.0.1:9080/stock\t服务有响应（2xx、3xx，或 404/405）\tHTTP 500\t0\t40\tHTTP 500，入口没有打到本次发布的服务。\n"
	if err := os.WriteFile(filepath.Join(dir, "shipdeck-verify-cases.tsv"), []byte(cases), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shipdeck-verify.log"), []byte("$ curl http://127.0.0.1:9080/orders\nhttp 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := attachSuiteReport(dir, EvidenceBody{
		Summary: "api ok",
		Payload: map[string]any{"target_url": "http://127.0.0.1:9080/orders"},
	})
	if body.Summary != "通过 1，失败 1" {
		t.Fatalf("summary = %q", body.Summary)
	}
	got, _ := body.Payload["cases"].([]suiteCase)
	if len(got) != 2 || !got[0].Passed || got[1].Passed || got[1].ElapsedMs != 40 {
		t.Fatalf("cases = %#v", got)
	}
	if _, ok := body.Payload["log"]; ok {
		t.Fatal("execution log belongs on the plugin task terminal, not the evidence payload")
	}
	var transcript bytes.Buffer
	writeSuiteTranscript(&transcript, dir)
	text := transcript.String()
	if !strings.Contains(text, "FAIL") || !strings.Contains(text, "curl http://127.0.0.1:9080/orders") {
		t.Fatalf("transcript = %q", text)
	}
	if body.Payload["target_url"] != "http://127.0.0.1:9080/orders" {
		t.Fatal("payload fields were replaced")
	}
}

func TestAttachSuiteReportKeepsSummaryWithoutFiles(t *testing.T) {
	body := attachSuiteReport(t.TempDir(), EvidenceBody{Summary: "api ok"})
	if body.Summary != "api ok" {
		t.Fatalf("summary = %q", body.Summary)
	}
}
