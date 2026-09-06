package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Version 可由 -ldflags / 环境变量 VERSION 覆盖。
var Version = "v1.0.0"

const Scenario = "full_link_entry"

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


func parseBackends() map[string]string {
	// BACKENDS=shop-api=http://demo-shop-api:8080,order=http://demo-order:8080
	raw := envOr("BACKENDS", "shop-api=,order=,payment=,inventory=,worker=")
	out := map[string]string{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out
}

func main() {
	name := envOr("SERVICE_NAME", "demo-gateway")
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/routes", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":  name,
			"version":  envOr("VERSION", Version),
			"scenario": Scenario,
			"backends": parseBackends(),
		})
	})
	mux.HandleFunc("/proxy/health", func(w http.ResponseWriter, r *http.Request) {
		client := &http.Client{Timeout: 2 * time.Second}
		results := map[string]any{}
		for k, base := range parseBackends() {
			if base == "" {
				results[k] = map[string]any{"configured": false}
				continue
			}
			url := strings.TrimRight(base, "/") + "/healthz"
			resp, err := client.Get(url)
			if err != nil {
				results[k] = map[string]any{"ok": false, "error": err.Error(), "url": url}
				continue
			}
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			_ = resp.Body.Close()
			results[k] = map[string]any{"ok": resp.StatusCode == 200, "status": resp.StatusCode, "body": string(body)}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"gateway_version": envOr("VERSION", Version),
			"upstream":        results,
		})
	})
	listenAndServe(name, mux)
}

