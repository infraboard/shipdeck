package script

import "testing"

func TestSanitizeCacheNamespace(t *testing.T) {
	cases := map[string]string{
		"":           "_default",
		"  ":         "_default",
		"demo":       "demo",
		"acme/prod":  "acme_prod",
		"../evil":    "evil",
		"a b":        "a_b",
		"...":        "_default",
	}
	for in, want := range cases {
		if got := SanitizeCacheNamespace(in); got != want {
			t.Fatalf("SanitizeCacheNamespace(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCacheScopeRel(t *testing.T) {
	if got := CacheScopeRel("demo", "buildkit"); got != "ns/demo/buildkit" {
		t.Fatalf("got %q", got)
	}
	if got := CacheScopeRel("", "lang/go"); got != "ns/_default/lang/go" {
		t.Fatalf("got %q", got)
	}
}
