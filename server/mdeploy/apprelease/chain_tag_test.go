package apprelease

import "testing"

func TestGenerateChainTagPreDeterministic(t *testing.T) {
	a := GenerateChainTagPre("550e8400-e29b-41d4-a716-446655440000", "aabbccdd-1111-2222-3333-444444444444")
	b := GenerateChainTagPre("550e8400-e29b-41d4-a716-446655440000", "aabbccdd-1111-2222-3333-444444444444")
	if a != b {
		t.Fatalf("got %q and %q", a, b)
	}
	if a != "pre-550e8400-aabbccdd" {
		t.Fatalf("got %q", a)
	}
}

func TestGenerateChainTagPreSanitizes(t *testing.T) {
	got := GenerateChainTagPre("!!", "---")
	if got != "pre-ar-env" {
		t.Fatalf("got %q", got)
	}
}

func TestEnsureChainTagPreIdempotent(t *testing.T) {
	st := &ReleaseStage{EnvironmentId: "env-zzzzzzzz-rest"}
	first := st.EnsureChainTagPre("rel-xxxxxxxx-rest")
	st.ChainTagPre = "pre-keep-me"
	second := st.EnsureChainTagPre("rel-xxxxxxxx-rest")
	if first == "" || first == second {
		t.Fatalf("first=%q second=%q", first, second)
	}
	if second != "pre-keep-me" {
		t.Fatalf("must not rewrite existing tag, got %q", second)
	}
}

func TestEnsureChainTagPreNil(t *testing.T) {
	var st *ReleaseStage
	if st.EnsureChainTagPre("x") != "" {
		t.Fatal("nil stage")
	}
}

func TestApplyChainTagPreSkipsNonPre(t *testing.T) {
	st := &ReleaseStage{EnvironmentId: "env-aaaa"}
	tag, wrote, changed := ApplyChainTagPre("rel-bbbbbbbb", st, "gray", "")
	if tag != "" || wrote || changed {
		t.Fatalf("tag=%q wrote=%v changed=%v", tag, wrote, changed)
	}
	if st.ChainTagPre != "" {
		t.Fatalf("must not generate on gray, got %q", st.ChainTagPre)
	}
}

func TestApplyChainTagPreWritesOnce(t *testing.T) {
	st := &ReleaseStage{EnvironmentId: "cccccccc-rest"}
	tag, wrote, changed := ApplyChainTagPre("dddddddd-rel", st, "pre", "")
	if !wrote || !changed || tag != "pre-dddddddd-cccccccc" {
		t.Fatalf("tag=%q wrote=%v changed=%v", tag, wrote, changed)
	}
	tag2, wrote2, changed2 := ApplyChainTagPre("dddddddd-rel", st, "pre", tag)
	if wrote2 || changed2 || tag2 != tag {
		t.Fatalf("second tag=%q wrote=%v changed=%v", tag2, wrote2, changed2)
	}
	_, _, changed3 := ApplyChainTagPre("dddddddd-rel", st, "pre", "rs-old")
	if !changed3 {
		t.Fatal("mismatch session tag must copy")
	}
}
