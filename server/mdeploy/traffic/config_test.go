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

// A16 ✓：`hashed:` 落库占位**不能**当数据面回调令牌用（数据面做 Bearer 必然鉴权失败 ✗）。
func TestIsHashedAdmitCallbackToken(t *testing.T) {
	if !IsHashedAdmitCallbackToken("hashed:ee68939c52d8a5c4") {
		t.Fatal("hashed: 占位应判为不可用")
	}
	if IsHashedAdmitCallbackToken("pat-plain-text") {
		t.Fatal("明文 PAT 不该判为占位")
	}
	if IsHashedAdmitCallbackToken("") {
		t.Fatal("空串不是占位（未配置是另一回事）")
	}
}

// A16 fail-fast ✓：占位令牌必须让配置 Init **直接报错**，而不是静默启动再失效 ✗。
func TestConfigInitRejectsHashedAdmitCallbackToken(t *testing.T) {
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_TOKEN", "")
	cfg := &Config{Apisix: ApisixConfig{AdmitCallbackToken: "hashed:ee68939c52d8a5c4"}}
	if err := cfg.Init(); err == nil {
		t.Fatal("hashed: 占位令牌应让 Init 报错（A16）")
	}
}

func TestConfigInitAcceptsPlainAdmitCallbackToken(t *testing.T) {
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_TOKEN", "")
	cfg := &Config{Apisix: ApisixConfig{AdmitCallbackToken: "pat-plain-text"}}
	if err := cfg.Init(); err != nil {
		t.Fatalf("明文 PAT 不该报错：%v", err)
	}
}

func TestConfigInitAllowsEmptyAdmitCallbackToken(t *testing.T) {
	t.Setenv("MDEPLOY_ADMIT_CALLBACK_TOKEN", "")
	cfg := &Config{}
	if err := cfg.Init(); err != nil {
		t.Fatalf("未配置令牌（功能关闭）不该启动报错：%v", err)
	}
}
