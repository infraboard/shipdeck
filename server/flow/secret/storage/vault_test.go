package storage

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestVaultKV2PutGetDestroy(t *testing.T) {
	var latest map[string]any
	versions := map[int]string{}
	cur := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := r.Header.Get("X-Vault-Token")
		if tok != "test-token" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
			return
		}
		switch {
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/data/"):
			var body struct {
				Data struct {
					Value string            `json:"value"`
					Meta  map[string]string `json:"meta"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			cur++
			versions[cur] = body.Data.Value
			latest = map[string]any{"value": body.Data.Value, "meta": body.Data.Meta}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"version": cur},
			})
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/data/"):
			ver := cur
			if q := r.URL.Query().Get("version"); q != "" {
				n, _ := strconv.Atoi(q)
				ver = n
			}
			val, ok := versions[ver]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"data":     map[string]any{"value": val, "meta": latest["meta"]},
					"metadata": map[string]any{"version": ver},
				},
			})
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/metadata/"):
			vm := map[string]any{}
			for k := range versions {
				vm[strconv.Itoa(k)] = map[string]any{"destroyed": false}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"versions":        vm,
					"current_version": cur,
				},
			})
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/destroy/"):
			var body struct {
				Versions []int `json:"versions"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			for _, v := range body.Versions {
				delete(versions, v)
			}
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/metadata/"):
			versions = map[int]string{}
			cur = 0
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	be, err := NewVaultKV2Backend(VaultConfig{
		Enabled:    true,
		Address:    srv.URL,
		Token:      "test-token",
		KVMount:    "secret",
		PathPrefix: "github.com/infraboard/shipdeck/mflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ref, err := be.EnsureRef(RefInput{Namespace: "ns1", SecretID: "sid-1"})
	if err != nil {
		t.Fatal(err)
	}
	if ref != "github.com/infraboard/shipdeck/mflow/ns1/sid-1" {
		t.Fatalf("ref=%s", ref)
	}
	put1, err := be.Put(ctx, ref, []byte("plain-a"), PutOptions{Meta: map[string]string{"secret_id": "sid-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if put1.BackendVersion != 1 {
		t.Fatalf("version=%d", put1.BackendVersion)
	}
	got, err := be.Get(ctx, ref, "", GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "plain-a" {
		t.Fatalf("got=%q", got)
	}
	put2, err := be.Put(ctx, ref, []byte("plain-b"), PutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if put2.BackendVersion != 2 {
		t.Fatalf("version=%d", put2.BackendVersion)
	}
	old, err := be.Get(ctx, ref, "", GetOptions{Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != "plain-a" {
		t.Fatalf("old=%q", old)
	}
	if err := be.DestroyVersions(ctx, ref, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := be.Get(ctx, ref, "", GetOptions{Version: 1}); err == nil {
		t.Fatal("expected version 1 destroyed")
	}
	put3, err := be.Put(ctx, ref, []byte("plain-c"), PutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := be.DestroySpecificVersions(ctx, ref, []int{put3.BackendVersion}); err != nil {
		t.Fatal(err)
	}
	if _, err := be.Get(ctx, ref, "", GetOptions{Version: put3.BackendVersion}); err == nil {
		t.Fatal("expected specific version destroyed")
	}
	if err := be.Delete(ctx, ref); err != nil {
		t.Fatal(err)
	}
}

func TestVaultAppRoleLoginAndPut(t *testing.T) {
	loginCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/auth/approle/login") {
			loginCount++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"auth": map[string]any{
					"client_token":   "approle-token",
					"lease_duration": 120,
				},
			})
			return
		}
		if r.Header.Get("X-Vault-Token") != "approle-token" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/data/") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"version": 1},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	be, err := NewVaultKV2Backend(VaultConfig{
		Enabled: true,
		Address: srv.URL,
		RoleID:  "role-x",
		SecretID: "secret-y",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := be.Put(ctx, "github.com/infraboard/shipdeck/mflow/ns/a", []byte("v"), PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := be.Put(ctx, "github.com/infraboard/shipdeck/mflow/ns/a", []byte("v2"), PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if loginCount != 1 {
		t.Fatalf("expected token cache, loginCount=%d", loginCount)
	}
}

func TestVaultReadyAppRole(t *testing.T) {
	cfg := VaultConfig{Enabled: true, Address: "http://x", RoleID: "r", SecretID: "s"}
	if !cfg.Ready() {
		t.Fatal("approle should be ready")
	}
	cfg = VaultConfig{Enabled: true, Address: "http://x"}
	if cfg.Ready() {
		t.Fatal("no creds should not be ready")
	}
}

func TestVaultAppRoleAuthRetry(t *testing.T) {
	loginCount := 0
	putCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/auth/approle/login") {
			loginCount++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"auth": map[string]any{
					"client_token":   "tok-fresh",
					"lease_duration": 3600,
				},
			})
			return
		}
		putCount++
		tok := r.Header.Get("X-Vault-Token")
		if tok == "tok-stale" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
			return
		}
		if tok != "tok-fresh" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"version": 1},
		})
	}))
	defer srv.Close()

	be, err := NewVaultKV2Backend(VaultConfig{
		Enabled:  true,
		Address:  srv.URL,
		RoleID:   "role",
		SecretID: "sid",
	})
	if err != nil {
		t.Fatal(err)
	}
	be.mu.Lock()
	be.cachedToken = "tok-stale"
	be.cachedExpire = time.Now().Add(time.Hour)
	be.mu.Unlock()

	if _, err := be.Put(context.Background(), "p/a", []byte("x"), PutOptions{}); err != nil {
		t.Fatal(err)
	}
	if loginCount != 1 {
		t.Fatalf("expected re-login once, loginCount=%d", loginCount)
	}
	if putCount < 2 {
		t.Fatalf("expected retry put, putCount=%d", putCount)
	}
}

func TestVaultPingAndRetention(t *testing.T) {
	var sawMax int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/sys/health"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"initialized":true,"sealed":false}`))
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/metadata/"):
			var body struct {
				MaxVersions int `json:"max_versions"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			sawMax = body.MaxVersions
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/data/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"version": 3},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	be, err := NewVaultKV2Backend(VaultConfig{
		Enabled: true,
		Address: srv.URL,
		Token:   "t",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := be.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	h := be.Health()
	if !h.OK || h.Address == "" {
		t.Fatalf("health=%+v", h)
	}
	res, err := be.Put(context.Background(), "github.com/infraboard/shipdeck/mflow/ns/s", []byte("v"), PutOptions{MaxVersions: 7})
	if err != nil {
		t.Fatal(err)
	}
	if res.BackendVersion != 3 {
		t.Fatalf("version=%d", res.BackendVersion)
	}
	if sawMax != 7 {
		t.Fatalf("max_versions=%d", sawMax)
	}
}

