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

const Scenario = "gray+approval"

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


type payment struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	Lane      string    `json:"lane,omitempty"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	payMu    sync.RWMutex
	paySeq   atomic.Uint64
	payments = map[string]payment{}
)

func main() {
	name := envOr("SERVICE_NAME", "demo-payment")
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/payments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			OrderID string  `json:"order_id"`
			Amount  float64 `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.OrderID == "" || in.Amount <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "需要 order_id 与 amount"})
			return
		}
		lane := r.Header.Get("X-Demo-Lane")
		id := fmt.Sprintf("pay-%d", paySeq.Add(1))
		p := payment{
			ID: id, OrderID: in.OrderID, Amount: in.Amount, Status: "succeeded",
			Lane: lane, Version: envOr("VERSION", Version), CreatedAt: time.Now().UTC(),
		}
		payMu.Lock()
		payments[id] = p
		payMu.Unlock()
		writeJSON(w, http.StatusCreated, p)
	})
	mux.HandleFunc("/payments/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/payments/")
		payMu.RLock()
		p, ok := payments[id]
		payMu.RUnlock()
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, p)
	})
	listenAndServe(name, mux)
}

