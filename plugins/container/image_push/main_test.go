package main

import "testing"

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

func TestStripTag(t *testing.T) {
	if got := stripTag("registry.example.com/ns/app:v1"); got != "registry.example.com/ns/app" {
		t.Fatalf("got %q", got)
	}
	if got := stripTag("registry.example.com/ns/app@sha256:abc"); got != "registry.example.com/ns/app" {
		t.Fatalf("got %q", got)
	}
}
