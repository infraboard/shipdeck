package main

import "testing"

func TestSplitImageRef(t *testing.T) {
	repo, tag := splitImageRef("registry.example.com/ns/app:v1.2.3")
	if repo != "registry.example.com/ns/app" || tag != "v1.2.3" {
		t.Fatalf("got %q %q", repo, tag)
	}
	repo, tag = splitImageRef("registry.example.com/ns/app@sha256:abc")
	if repo != "registry.example.com/ns/app" || tag != "" {
		t.Fatalf("digest ref got %q %q", repo, tag)
	}
}

func TestParseLabels(t *testing.T) {
	m := parseLabels("a=1,b=2")
	if m["a"] != "1" || m["b"] != "2" {
		t.Fatalf("%v", m)
	}
}
