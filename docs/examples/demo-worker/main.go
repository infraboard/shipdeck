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

const Scenario = "direct/sequential"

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


type job struct {
	ID        string     `json:"id"`
	Payload   string     `json:"payload"`
	Status    string     `json:"status"`
	Version   string     `json:"version"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
}

var (
	jobMu   sync.Mutex
	jobSeq  atomic.Uint64
	pending = make(chan string, 256)
	jobs    = map[string]*job{}
)

func workerLoop() {
	for id := range pending {
		time.Sleep(800 * time.Millisecond)
		jobMu.Lock()
		if j, ok := jobs[id]; ok {
			now := time.Now().UTC()
			j.Status = "done"
			j.DoneAt = &now
		}
		jobMu.Unlock()
	}
}

func main() {
	name := envOr("SERVICE_NAME", "demo-worker")
	go workerLoop()
	mux := http.NewServeMux()
	mountCommon(mux, name)
	mux.HandleFunc("/jobs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			jobMu.Lock()
			list := make([]*job, 0, len(jobs))
			for _, j := range jobs {
				list = append(list, j)
			}
			jobMu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"items": list, "version": envOr("VERSION", Version)})
		case http.MethodPost:
			var in struct {
				Payload string `json:"payload"`
			}
			_ = json.NewDecoder(r.Body).Decode(&in)
			if strings.TrimSpace(in.Payload) == "" {
				in.Payload = "demo-task"
			}
			id := fmt.Sprintf("job-%d", jobSeq.Add(1))
			j := &job{
				ID: id, Payload: in.Payload, Status: "queued",
				Version: envOr("VERSION", Version), CreatedAt: time.Now().UTC(),
			}
			jobMu.Lock()
			jobs[id] = j
			jobMu.Unlock()
			select {
			case pending <- id:
			default:
				j.Status = "rejected"
			}
			writeJSON(w, http.StatusAccepted, j)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	listenAndServe(name, mux)
}

