package script

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceTarRoundTripHTTP(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "hello.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stored []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			b, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			stored = b
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if len(stored) == 0 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(stored)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	uri := srv.URL + "/ws/run.tar.gz"
	if err := PushWorkspaceTar(src, uri); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := PullWorkspaceTar(uri, dst); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "hello.txt"))
	if err != nil || string(b) != "hi" {
		t.Fatalf("got %q err=%v", b, err)
	}
}
