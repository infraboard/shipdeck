package assistant

import "testing"

func TestBuildTicketWritebackFromPack_A5Pass(t *testing.T) {
	pack := &ContextPack{
		Resources: map[string]any{
			"candidates": []any{
				map[string]any{
					"id": "sess-1", "ui_path": "/ops/release-sessions/sess-1",
					"digest": "sha256:abc", "label": "direct / succeeded",
					"git_sha": "deadbeef",
				},
			},
		},
	}
	tw := BuildTicketWritebackFromPack(pack)
	if !tw.A5Pass() {
		t.Fatalf("%+v", tw)
	}
	if tw.SuggestedChangePath == "" || tw.PasteText == "" {
		t.Fatalf("%+v", tw)
	}
	if tw.SessionID != "sess-1" || tw.Digest != "sha256:abc" {
		t.Fatalf("%+v", tw)
	}
}

func TestBuildTicketWritebackFromPack_Empty(t *testing.T) {
	tw := BuildTicketWritebackFromPack(&ContextPack{
		Resources: map[string]any{"candidates": []any{}},
		Notes:     []string{"无会话"},
	})
	if !tw.Empty || tw.A5Pass() {
		t.Fatalf("%+v", tw)
	}
}

func TestBuildTicketWritebackFromLinks(t *testing.T) {
	tw := BuildTicketWritebackFromLinks([]ChatOpsLink{{
		ID: "s1", UIPath: "/ops/release-sessions/s1", Digest: "sha256:x",
	}}, "")
	if !tw.A5Pass() {
		t.Fatal(tw)
	}
}
