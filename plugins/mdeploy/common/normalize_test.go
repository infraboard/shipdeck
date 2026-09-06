package common

import "testing"

func TestNormalizeServerURL(t *testing.T) {
	cases := map[string]string{
		"http://127.0.0.1:8010":                      "http://127.0.0.1:8010",
		"http://127.0.0.1:8010/":                     "http://127.0.0.1:8010",
		"http://127.0.0.1:8010/api/devops-server/v1": "http://127.0.0.1:8010",
		"http://127.0.0.1:8010/api/devops-server/v1/": "http://127.0.0.1:8010",
	}
	for in, want := range cases {
		if got := NormalizeServerURL(in); got != want {
			t.Fatalf("NormalizeServerURL(%q)=%q want %q", in, got, want)
		}
	}
}

func TestPipelineWaitToken(t *testing.T) {
	cfg := Config{PipelineTaskID: "pt-1", TaskID: "t-2"}
	if cfg.PipelineWaitToken(false) != "" {
		t.Fatal("expected empty when useWait=false")
	}
	if got := cfg.PipelineWaitToken(true); got != "pt-1|t-2" {
		t.Fatalf("got %q", got)
	}
}
