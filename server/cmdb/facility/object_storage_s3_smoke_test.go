//go:build smoke

package facility

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// TestSmokeMinIOPresign 本地 MinIO 联调：SMOKE_MINIO=1 go test -tags=smoke -run TestSmokeMinIOPresign
func TestSmokeMinIOPresign(t *testing.T) {
	if os.Getenv("SMOKE_MINIO") != "1" {
		t.Skip("set SMOKE_MINIO=1")
	}
	a := &ObjectStorageAccess{
		AgentEndpoint:   "http://127.0.0.1:9000",
		ControlEndpoint: "http://127.0.0.1:9000",
		Region:          "us-east-1",
		ForcePathStyle:  true,
		BucketReports:   "shipdeck-reports",
		PresignGetTTL:   600,
		PresignPutTTL:   900,
		AccessKey:       "minioadmin",
		SecretKey:       "minioadmin",
	}
	ctx := context.Background()
	key := "reports/smoke/hello.html"
	body := []byte("<html>ok</html>")
	url, hdr, err := a.PresignPut(ctx, a.BucketReports, key, "text/html", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k := range hdr {
		req.Header.Set(k, hdr.Get(k))
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "text/html")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.Fatalf("PUT %s", resp.Status)
	}
	getURL, err := a.PresignGet(ctx, a.BucketReports, key, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	gresp, err := http.Get(getURL)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(gresp.Body)
	_ = gresp.Body.Close()
	if gresp.StatusCode >= 300 {
		t.Fatalf("GET %s", gresp.Status)
	}
	t.Logf("ok bytes=%d ref=%s", len(b), FormatOSFRef("e", "f", a.BucketReports, key))
}
