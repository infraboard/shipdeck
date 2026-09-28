package mcpclient

import "testing"

func TestNormalizeAPIBase(t *testing.T) {
	got, err := normalizeAPIBase("https://devops.example.com")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://devops.example.com/api/devops-server/v1"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got2, err := normalizeAPIBase("https://devops.example.com/api/devops-server/v1/")
	if err != nil {
		t.Fatal(err)
	}
	if got2 != want {
		t.Fatalf("got %q want %q", got2, want)
	}
}

func TestAgentClient(t *testing.T) {
	c := &Client{cfg: Config{Client: " cursor "}}
	if c.AgentClient() != "cursor" {
		t.Fatalf("got %q", c.AgentClient())
	}
}

func TestInjectNamespace(t *testing.T) {
	c := &Client{cfg: Config{Namespace: "mobile_app"}}
	body := map[string]any{"surface": "pipeline_task_failed"}
	if err := c.injectNamespace(body); err != nil {
		t.Fatal(err)
	}
	if body["namespace"] != "mobile_app" {
		t.Fatalf("%v", body)
	}
	body2 := map[string]any{"namespace": "other"}
	if err := c.injectNamespace(body2); err == nil {
		t.Fatal("expected mismatch")
	}
}
