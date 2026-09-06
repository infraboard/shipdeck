package apisix

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type fakeAdmin struct {
	mu         sync.Mutex
	apiKey     string
	upstreams  map[string]json.RawMessage
	routes     map[string]json.RawMessage
	lastMethod string
	lastPath   string
}

func newFakeAdmin(apiKey string) *fakeAdmin {
	return &fakeAdmin{
		apiKey:    apiKey,
		upstreams: map[string]json.RawMessage{},
		routes:    map[string]json.RawMessage{},
	}
}

func (f *fakeAdmin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastMethod = r.Method
	f.lastPath = r.URL.Path
	body, _ := io.ReadAll(r.Body)

	if f.apiKey != "" && r.Header.Get("X-API-KEY") != f.apiKey {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error_msg":"Invalid API key in request"}`))
		return
	}

	kind, id, ok := splitAdminPath(r.URL.Path)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error_msg":"not found"}`))
		return
	}

	store := f.upstreams
	if kind == "routes" {
		store = f.routes
	}

	if id == "" {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		writeList(w, kind, store)
		return
	}

	switch r.Method {
	case http.MethodGet:
		raw, exists := store[id]
		if !exists {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error_msg":"Key not found"}`))
			return
		}
		writeEnvelope(w, http.StatusOK, kind, id, raw)
	case http.MethodPut:
		store[id] = json.RawMessage(body)
		writeEnvelope(w, http.StatusCreated, kind, id, store[id])
	case http.MethodPatch:
		cur, exists := store[id]
		if !exists {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error_msg":"Key not found"}`))
			return
		}
		merged := map[string]any{}
		_ = json.Unmarshal(cur, &merged)
		patch := map[string]any{}
		_ = json.Unmarshal(body, &patch)
		for k, v := range patch {
			merged[k] = v
		}
		next, _ := json.Marshal(merged)
		store[id] = next
		writeEnvelope(w, http.StatusOK, kind, id, next)
	case http.MethodDelete:
		if _, exists := store[id]; !exists {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error_msg":"Key not found"}`))
			return
		}
		delete(store, id)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"deleted":"1"}`))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func splitAdminPath(path string) (kind, id string, ok bool) {
	const prefix = "/apisix/admin/"
	if !strings.HasPrefix(path, prefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", "", false
	}
	if len(parts) == 1 {
		return parts[0], "", true
	}
	if len(parts) == 2 {
		return parts[0], parts[1], true
	}
	return "", "", false
}

func writeList(w http.ResponseWriter, kind string, store map[string]json.RawMessage) {
	type item struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	}
	list := make([]item, 0, len(store))
	for id, raw := range store {
		list = append(list, item{
			Key:   "/apisix/" + kind + "/" + id,
			Value: raw,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(struct {
		List  []item `json:"list"`
		Total int    `json:"total"`
	}{List: list, Total: len(list)})
}

func writeEnvelope(w http.ResponseWriter, status int, kind, id string, value json.RawMessage) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	}{
		Key:   "/apisix/" + kind + "/" + id,
		Value: value,
	})
}

func newTestClient(t *testing.T, fake *fakeAdmin) *Client {
	t.Helper()
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	cli, err := New(Config{BaseURL: srv.URL, APIKey: fake.apiKey})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	return cli
}

func TestNew_RequiresBaseURL(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestPing_Unauthorized(t *testing.T) {
	fake := newFakeAdmin("secret")
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	cli, err := New(Config{BaseURL: srv.URL, APIKey: "wrong"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	err = cli.Ping(t.Context())
	if !IsUnauthorized(err) {
		t.Fatalf("err=%v", err)
	}
}

func TestProbe_VersionFromHeader(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/apisix/admin/routes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-APISIX-Version", "3.9.1")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"list":[],"total":0}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	cli, err := New(Config{BaseURL: srv.URL, APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	out, err := cli.Probe(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if out == nil || out.Version != "3.9.1" {
		t.Fatalf("version=%v", out)
	}
}

func TestUpstream_PutGetPatchDelete(t *testing.T) {
	fake := newFakeAdmin("k")
	cli := newTestClient(t, fake)
	ctx := t.Context()

	got, err := cli.PutUpstream(ctx, "lane-1", &Upstream{
		Name:  "order-api-prod-serving",
		Nodes: Nodes{"web1:80": 100, "web2:80": 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "lane-1" || got.Type != "roundrobin" {
		t.Fatalf("put result: %+v", got)
	}
	if fake.lastMethod != http.MethodPut || !strings.Contains(fake.lastPath, "/upstreams/lane-1") {
		t.Fatalf("method=%s path=%s", fake.lastMethod, fake.lastPath)
	}

	got, err = cli.GetUpstream(ctx, "lane-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Nodes["web1:80"] != 100 || got.Nodes["web2:80"] != 0 {
		t.Fatalf("nodes=%v", got.Nodes)
	}

	got, err = cli.SetUpstreamNodes(ctx, "lane-1", Nodes{"web1:80": 80, "web2:80": 20})
	if err != nil {
		t.Fatal(err)
	}
	if fake.lastMethod != http.MethodPatch {
		t.Fatalf("method=%s", fake.lastMethod)
	}
	if got.Nodes["web2:80"] != 20 || got.Name != "order-api-prod-serving" {
		t.Fatalf("patch result: %+v", got)
	}

	if err := cli.DeleteUpstream(ctx, "lane-1"); err != nil {
		t.Fatal(err)
	}
	_, err = cli.GetUpstream(ctx, "lane-1")
	if !IsNotFound(err) {
		t.Fatalf("after delete: %v", err)
	}
}

func TestRoute_PutPatch(t *testing.T) {
	fake := newFakeAdmin("k")
	cli := newTestClient(t, fake)
	ctx := t.Context()

	got, err := cli.PutRoute(ctx, "lane-1", &Route{
		URI:        "/*",
		UpstreamID: "lane-1",
		Labels:     map[string]string{"managed-by": "mdeploy"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.URI != "/*" || got.UpstreamID != "lane-1" {
		t.Fatalf("put route: %+v", got)
	}

	got, err = cli.PatchRoute(ctx, "lane-1", map[string]any{
		"vars": []any{[]any{"http_x_gray_uid", "==", "u1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.URI != "/*" {
		t.Fatalf("patch dropped uri: %+v", got)
	}
	if len(got.Vars) != 1 {
		t.Fatalf("vars=%v", got.Vars)
	}
}

func TestDecodeList_EmptyObject(t *testing.T) {
	items, total, err := decodeList[Upstream]([]byte(`{"total":0,"list":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("total=%d items=%d", total, len(items))
	}
}

func TestDecodeList_Array(t *testing.T) {
	raw := []byte(`{"total":1,"list":[{"key":"/apisix/upstreams/u1","value":{"id":"u1","name":"n","nodes":{"a:80":1}}}]}`)
	items, total, err := decodeList[Upstream](raw)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != "u1" {
		t.Fatalf("%+v total=%d", items, total)
	}
}

func TestVersionFromHeaders_Server(t *testing.T) {
	h := http.Header{}
	h.Set("Server", "APISIX/3.18.0")
	h.Set("X-API-VERSION", "v3")
	if got := versionFromHeaders(h); got != "3.18.0" {
		t.Fatalf("got=%q", got)
	}
}

func TestListRoutesAndUpstreams(t *testing.T) {
	fake := newFakeAdmin("k")
	cli := newTestClient(t, fake)
	ctx := t.Context()

	if _, err := cli.PutUpstream(ctx, "up-1", &Upstream{Name: "up", Nodes: Nodes{"web1:80": 100}}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.PutRoute(ctx, "r-1", &Route{URI: "/hello", UpstreamID: "up-1", Labels: map[string]string{"managed-by": "mdeploy"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.PutRoute(ctx, "r-2", &Route{URI: "/other", UpstreamID: "up-1"}); err != nil {
		t.Fatal(err)
	}

	routes, err := cli.ListRoutes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 2 {
		t.Fatalf("routes=%d", len(routes))
	}
	ups, err := cli.ListUpstreams(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ups) != 1 || ups[0].Name != "up" {
		t.Fatalf("upstreams=%+v", ups)
	}
}

func TestGet_NotFound(t *testing.T) {
	cli := newTestClient(t, newFakeAdmin("k"))
	_, err := cli.GetRoute(t.Context(), "missing")
	if !IsNotFound(err) {
		t.Fatalf("err=%v", err)
	}
}

func TestNodes_UnmarshalArray(t *testing.T) {
	raw := []byte(`[{"host":"10.0.0.1","port":8080,"weight":7}]`)
	var nodes Nodes
	if err := json.Unmarshal(raw, &nodes); err != nil {
		t.Fatal(err)
	}
	if nodes["10.0.0.1:8080"] != 7 {
		t.Fatalf("nodes=%v", nodes)
	}
}
