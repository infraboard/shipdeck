package plugins

import "testing"

func TestEmbeddedPluginsNonEmpty(t *testing.T) {
	if len(AdmitLua()) < 1000 {
		t.Fatalf("admit lua 内嵌内容异常，len=%d", len(AdmitLua()))
	}
	if len(DyeLua()) < 500 {
		t.Fatalf("dye lua 内嵌内容异常，len=%d", len(DyeLua()))
	}
}
