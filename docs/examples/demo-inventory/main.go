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

const Scenario = "gray/header"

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


type stock struct {
	SKU      string `json:"sku"`
	Total    int    `json:"total"`
	Reserved int    `json:"reserved"`
}

var (
	invMu  sync.Mutex
	stocks = map[string]*stock{
		"sku-tee":     {SKU: "sku-tee", Total: 100, Reserved: 0},
		"sku-mug":     {SKU: "sku-mug", Total: 50, Reserved: 0},
		"sku-sticker": {SKU: "sku-sticker", Total: 500, Reserved: 0},
	}
)

func main() {
	name := envOr("SERVICE_NAME", "demo-inventory")
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/stock/", func(w http.ResponseWriter, r *http.Request) {
		sku := strings.TrimPrefix(r.URL.Path, "/stock/")
		invMu.Lock()
		s, ok := stocks[sku]
		invMu.Unlock()
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown sku"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"sku": s.SKU, "available": s.Total - s.Reserved, "total": s.Total,
			"reserved": s.Reserved, "version": envOr("VERSION", Version),
			"lane": r.Header.Get("X-Demo-Lane"),
		})
	})
	mux.HandleFunc("/reserve", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			SKU string `json:"sku"`
			Qty int    `json:"qty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.SKU == "" || in.Qty <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "需要 sku 与 qty"})
			return
		}
		invMu.Lock()
		defer invMu.Unlock()
		s, ok := stocks[in.SKU]
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown sku"})
			return
		}
		if s.Total-s.Reserved < in.Qty {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "insufficient", "available": s.Total - s.Reserved})
			return
		}
		s.Reserved += in.Qty
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "sku": in.SKU, "qty": in.Qty,
			"available": s.Total - s.Reserved, "version": envOr("VERSION", Version),
			"lane": r.Header.Get("X-Demo-Lane"),
		})
	})
	listenAndServe(name, mux)
}

