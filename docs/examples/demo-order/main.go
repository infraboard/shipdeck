package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Version 可由 -ldflags / 环境变量 VERSION 覆盖。
var Version = "v1.0.0"

const Scenario = "blue_green"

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


type order struct {
	ID        string    `json:"id"`
	SKU       string    `json:"sku"`
	Qty       int       `json:"qty"`
	Status    string    `json:"status"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	orderMu sync.RWMutex
	seq     atomic.Uint64
	orders  = map[string]order{}
)

func main() {
	name := envOr("SERVICE_NAME", "demo-order")
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			orderMu.RLock()
			list := make([]order, 0, len(orders))
			for _, o := range orders {
				list = append(list, o)
			}
			orderMu.RUnlock()
			writeJSON(w, http.StatusOK, map[string]any{"items": list, "version": envOr("VERSION", Version)})
		case http.MethodPost:
			var in struct {
				SKU string `json:"sku"`
				Qty int    `json:"qty"`
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.SKU == "" || in.Qty <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "需要 sku 与 qty"})
				return
			}
			id := fmt.Sprintf("ord-%d", seq.Add(1))
			o := order{
				ID: id, SKU: in.SKU, Qty: in.Qty, Status: "created",
				Version: envOr("VERSION", Version), CreatedAt: time.Now().UTC(),
			}
			orderMu.Lock()
			orders[id] = o
			orderMu.Unlock()
			writeJSON(w, http.StatusCreated, o)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	listenAndServe(name, mux)
}

