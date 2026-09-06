package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

// Version 可由 -ldflags / 环境变量 VERSION 覆盖。
var Version = "v1.0.0"

const Scenario = "direct/rolling"

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func mountCommon(mux *http.ServeMux, name string) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": name})
	})
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ready": true, "service": name})
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":  envOr("SERVICE_NAME", name),
			"version":  envOr("VERSION", Version),
			"scenario": Scenario,
		})
	})
}

func listenAndServe(name string, mux *http.ServeMux) {
	addr := ":" + envOr("PORT", "8080")
	log.Printf("%s listening on %s version=%s scenario=%s", name, addr, envOr("VERSION", Version), Scenario)
	log.Fatal(http.ListenAndServe(addr, mux))
}


func main() {
	name := envOr("SERVICE_NAME", "demo-shop-web")
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		ver := envOr("VERSION", Version)
		api := envOr("SHOP_API_URL", "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"/><title>%[1]s</title>
<style>
body{font-family:system-ui,sans-serif;max-width:720px;margin:48px auto;padding:0 16px;color:#1d2129}
.badge{display:inline-block;background:#722ED1;color:#fff;padding:4px 10px;font-size:13px}
.card{border:1px solid #e5e6eb;padding:20px;margin-top:16px}
code{background:#f2f3f5;padding:2px 6px}
</style></head><body>
<span class="badge">%[1]s · %[2]s</span>
<h1>Demo Shop</h1>
<p>发布演示店面（无数据库）。切流后刷新本页即可看到版本变化。</p>
<div class="card">
<p><strong>服务</strong> <code>%[1]s</code></p>
<p><strong>版本</strong> <code>%[2]s</code></p>
<p><strong>场景</strong> 直发 / 滚动</p>
<p><strong>API</strong> <code>%[3]s</code></p>
</div>
</body></html>`, name, ver, api)
	})
	listenAndServe(name, mux)
}

