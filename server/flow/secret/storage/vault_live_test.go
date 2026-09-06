package storage

import (
	"context"
	"os"
	"strings"
	"testing"
)

// 真实 Vault 联调：先起容器并 export：
//
//	export SECRET_VAULT_LIVE=1
//	export VAULT_ADDR=http://127.0.0.1:8200
//	export VAULT_TOKEN=...   # 或 VAULT_ROLE_ID + VAULT_SECRET_ID
//
// 然后：go test ./server/flow/secret/storage -run Live -count=1 -v
func liveVaultConfig(t *testing.T) VaultConfig {
	t.Helper()
	if os.Getenv("SECRET_VAULT_LIVE") != "1" {
		t.Skip("set SECRET_VAULT_LIVE=1 to run against a real Vault")
	}
	addr := strings.TrimSpace(os.Getenv("VAULT_ADDR"))
	if addr == "" {
		addr = "http://127.0.0.1:8200"
	}
	cfg := VaultConfig{
		Enabled:    true,
		Address:    addr,
		KVMount:    envOr("SECRET_VAULT_KV_MOUNT", "secret"),
		PathPrefix: envOr("SECRET_VAULT_PATH_PREFIX", "github.com/infraboard/shipdeck/mflow"),
		TimeoutSec: 10,
	}
	if tok := strings.TrimSpace(os.Getenv("VAULT_TOKEN")); tok != "" {
		cfg.Token = tok
		return cfg
	}
	cfg.RoleID = strings.TrimSpace(os.Getenv("VAULT_ROLE_ID"))
	cfg.SecretID = strings.TrimSpace(os.Getenv("VAULT_SECRET_ID"))
	if !cfg.hasAppRole() {
		t.Fatal("need VAULT_TOKEN or VAULT_ROLE_ID+VAULT_SECRET_ID")
	}
	return cfg
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func TestLiveVaultTokenPutGetVersionDestroy(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VAULT_TOKEN")) == "" {
		t.Skip("VAULT_TOKEN required for token live test")
	}
	cfg := liveVaultConfig(t)
	be, err := NewVaultKV2Backend(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := be.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	h := be.Health()
	if !h.OK {
		t.Fatalf("health not ok: %+v", h)
	}
	t.Logf("vault healthy address=%s", h.Address)

	ref, err := be.EnsureRef(RefInput{Namespace: "live-ns", SecretID: "live-sid-token"})
	if err != nil {
		t.Fatal(err)
	}
	put1, err := be.Put(ctx, ref, []byte("plain-v1"), PutOptions{
		Meta:        map[string]string{"secret_id": "live-sid-token"},
		MaxVersions: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if put1.BackendVersion < 1 {
		t.Fatalf("backend_version=%d", put1.BackendVersion)
	}
	got, err := be.Get(ctx, ref, "", GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "plain-v1" {
		t.Fatalf("got=%q", got)
	}
	put2, err := be.Put(ctx, ref, []byte("plain-v2"), PutOptions{MaxVersions: 5})
	if err != nil {
		t.Fatal(err)
	}
	old, err := be.Get(ctx, ref, "", GetOptions{Version: put1.BackendVersion})
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != "plain-v1" {
		t.Fatalf("old=%q", old)
	}
	cur, err := be.Get(ctx, ref, "", GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(cur) != "plain-v2" {
		t.Fatalf("cur=%q", cur)
	}
	if err := be.DestroySpecificVersions(ctx, ref, []int{put1.BackendVersion}); err != nil {
		t.Fatal(err)
	}
	if _, err := be.Get(ctx, ref, "", GetOptions{Version: put1.BackendVersion}); err == nil {
		t.Fatal("expected destroyed version missing")
	}
	_ = put2
	if err := be.Delete(ctx, ref); err != nil {
		t.Fatal(err)
	}
	t.Log("token path Put/Get/version/destroy/Delete OK")
}

func TestLiveVaultAppRolePutGet(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VAULT_ROLE_ID")) == "" {
		t.Skip("VAULT_ROLE_ID required for AppRole live test")
	}
	// 强制走 AppRole：清掉 token
	_ = os.Setenv("VAULT_TOKEN", "")
	cfg := liveVaultConfig(t)
	cfg.Token = ""
	cfg.TokenFile = ""
	be, err := NewVaultKV2Backend(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ref, err := be.EnsureRef(RefInput{Namespace: "live-ns", SecretID: "live-sid-approle"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := be.Put(ctx, ref, []byte("via-approle"), PutOptions{}); err != nil {
		t.Fatal(err)
	}
	got, err := be.Get(ctx, ref, "", GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "via-approle" {
		t.Fatalf("got=%q", got)
	}
	// 第二次应命中 token 缓存
	if _, err := be.Put(ctx, ref, []byte("via-approle-2"), PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := be.Delete(ctx, ref); err != nil {
		t.Fatal(err)
	}
	t.Log("AppRole Put/Get/Delete OK")
}
