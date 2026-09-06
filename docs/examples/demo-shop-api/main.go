package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

// Version 可由 -ldflags / 环境变量 VERSION 覆盖。
var Version = "v1.0.0"

const Scenario = "canary"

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


type product struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var catalog = []product{
	{SKU: "sku-tee", Name: "Demo Tee", Price: 99},
	{SKU: "sku-mug", Name: "Demo Mug", Price: 39},
	{SKU: "sku-sticker", Name: "Demo Sticker", Price: 9},
}
var mu sync.RWMutex

func main() {
	name := envOr("SERVICE_NAME", "demo-shop-api")
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"version":  envOr("VERSION", Version),
			"service":  name,
			"products": catalog,
		})
	})
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":  name,
			"version":  envOr("VERSION", Version),
			"scenario": Scenario,
			"hint":     "金丝雀发布时对比此接口的 version 字段",
		})
	})
	listenAndServe(name, mux)
}

