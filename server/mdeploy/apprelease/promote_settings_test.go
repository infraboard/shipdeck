package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestDefaultPromoteTemplateIDFromExtras(t *testing.T) {
	t.Parallel()
	if got := apprelease.DefaultPromoteTemplateIDFromExtras(nil); got != "" {
		t.Fatalf("nil extras → %q", got)
	}
	if got := apprelease.DefaultPromoteTemplateIDFromExtras(map[string]string{}); got != "" {
		t.Fatalf("empty extras → %q", got)
	}
	got := apprelease.DefaultPromoteTemplateIDFromExtras(map[string]string{
		apprelease.ExtraKeyDefaultPromoteTemplateID: "  tpl-1  ",
		"other": "x",
	})
	if got != "tpl-1" {
		t.Fatalf("got %q want tpl-1", got)
	}
}

func TestRequestPromoteTemplateOptional(t *testing.T) {
	t.Parallel()
	req := &apprelease.RequestPromoteRequest{
		ApplicationReleaseId: "rel-1",
		StageKey:             "stage-1",
		TemplateId:           "",
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("empty template_id should be allowed (fallback later): %v", err)
	}
	req.ApplicationReleaseId = ""
	if err := req.Validate(); err == nil {
		t.Fatal("missing release id should fail")
	}
}
