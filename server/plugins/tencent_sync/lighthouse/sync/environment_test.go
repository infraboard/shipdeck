package sync

import "testing"

func TestParseEnvironmentID_DirectAndWrapped(t *testing.T) {
	id, err := parseEnvironmentID([]byte(`{"id":"env-1","name":"prod","display_name":"生产环境"}`))
	if err != nil || id != "env-1" {
		t.Fatalf("direct: id=%q err=%v", id, err)
	}
	id, err = parseEnvironmentID([]byte(`{"code":0,"data":{"id":"env-2","name":"prod"}}`))
	if err != nil || id != "env-2" {
		t.Fatalf("wrapped: id=%q err=%v", id, err)
	}
	if _, err := parseEnvironmentID([]byte(`{"name":"prod"}`)); err == nil {
		t.Fatal("expected empty id error")
	}
}

func TestResolveEnvironmentID_AlreadySet(t *testing.T) {
	c := &Config{Environment: "prod", EnvironmentID: "env-uuid"}
	if err := c.ResolveEnvironmentID(); err != nil {
		t.Fatal(err)
	}
	if c.EnvironmentID != "env-uuid" {
		t.Fatalf("id=%s", c.EnvironmentID)
	}
}

func TestResolveEnvironmentID_DryRunPlaceholder(t *testing.T) {
	c := &Config{Environment: "prod", DryRun: true}
	if err := c.ResolveEnvironmentID(); err != nil {
		t.Fatal(err)
	}
	if c.EnvironmentID != "prod" {
		t.Fatalf("dry-run placeholder id=%s", c.EnvironmentID)
	}
}

func TestValidate_RequiresEnvironmentCode(t *testing.T) {
	c := &Config{
		ServerURL: "http://127.0.0.1:8010",
		APIToken:  "t",
		SecretID:  "ak",
		SecretKey: "sk",
		Region:    "ap-shanghai",
	}
	if err := c.Validate(); err == nil {
		t.Fatal("expected missing environment")
	}
	c.Environment = "prod"
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
