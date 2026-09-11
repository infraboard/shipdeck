package main

import (
	"archive/tar"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeDigest(t *testing.T) {
	cases := map[string]string{
		"":                             "",
		"sha256:abc":                   "sha256:abc",
		"SHA256:ABC":                   "sha256:abc",
		"registry/app:tag@sha256:dead": "sha256:dead",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa": "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	for in, want := range cases {
		if got := normalizeDigest(in); got != want {
			t.Fatalf("normalizeDigest(%q)=%q want %q", in, got, want)
		}
	}
}

func TestDigestsEqual(t *testing.T) {
	if !digestsEqual("sha256:abc", "registry/x@sha256:abc") {
		t.Fatal("expected equal")
	}
	if digestsEqual("sha256:abc", "sha256:abd") {
		t.Fatal("expected not equal")
	}
	if digestsEqual("", "sha256:abc") {
		t.Fatal("empty should not equal")
	}
}

func TestPrepareOCIPathDockerTar(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "docker.tar")
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(f)
	_ = tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o644, Size: 2})
	_, _ = tw.Write([]byte("[]"))
	_ = tw.Close()
	_ = f.Close()

	path, cleanup, err := prepareOCIPath(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	if cleanup != nil {
		t.Fatal("docker tar should not extract")
	}
	if path != tarPath {
		t.Fatalf("got %s", path)
	}
}

func TestPrepareOCIPathLayoutTar(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "layout.oci")
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(f)
	_ = tw.WriteHeader(&tar.Header{Name: "oci-layout", Mode: 0o644, Size: 2})
	_, _ = tw.Write([]byte("{}"))
	_ = tw.WriteHeader(&tar.Header{Name: "index.json", Mode: 0o644, Size: 2})
	_, _ = tw.Write([]byte("{}"))
	_ = tw.Close()
	_ = f.Close()

	path, cleanup, err := prepareOCIPath(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	if cleanup == nil {
		t.Fatal("expected cleanup")
	}
	defer cleanup()
	if _, err := os.Stat(filepath.Join(path, "oci-layout")); err != nil {
		t.Fatal(err)
	}
}

func TestNeedsCraneIndex(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "index.json"), []byte(`{"manifests":[{},{}]}`), 0o644)
	if !needsCraneIndex(dir) {
		t.Fatal("want true")
	}
	_ = os.WriteFile(filepath.Join(dir, "index.json"), []byte(`{"manifests":[{}]}`), 0o644)
	if needsCraneIndex(dir) {
		t.Fatal("want false")
	}
}
