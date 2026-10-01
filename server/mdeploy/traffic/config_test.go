package traffic

import "testing"

func TestApplyAdmitCallbackEnvReadsDocumentedNames(t *testing.T) {
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_BASE", "http://192.168.65.254:8080/api/devops-server/v1")
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_TOKEN", "pat-from-env")
	cfg := ApisixConfig{}
	applyAdmitCallbackEnv(&cfg)
	if cfg.AdmitCallbackBase != "http://192.168.65.254:8080/api/devops-server/v1" {
		t.Fatalf("base = %q", cfg.AdmitCallbackBase)
	}
	if cfg.AdmitCallbackToken != "pat-from-env" {
		t.Fatalf("token len = %d", len(cfg.AdmitCallbackToken))
	}
}

func TestApplyAdmitCallbackEnvKeepsLoadedValue(t *testing.T) {
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_BASE", "http://from-env")
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_TOKEN", "from-env")
	cfg := ApisixConfig{AdmitCallbackBase: "http://already", AdmitCallbackToken: "already"}
	applyAdmitCallbackEnv(&cfg)
	if cfg.AdmitCallbackBase != "http://already" || cfg.AdmitCallbackToken != "already" {
		t.Fatalf("overwrote loaded config: %#v", cfg)
	}
}
