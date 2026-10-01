package channel

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/executionapproval"
)

func NewTestPending(id uint64) *executionapproval.PendingExecution {
	p := executionapproval.NewPendingExecution()
	p.Id = id
	return p
}

func TestWebAdapterDefaultPath(t *testing.T) {
	got := DefaultWebPath(42)
	want := "/ops/execution-approvals?status=pending&focus=42"
	if got != want {
		t.Fatalf("DefaultWebPath=%q want %q", got, want)
	}
	a := &WebAdapter{}
	link, err := a.Notify(t.Context(), &NotifyRequest{Pending: NewTestPending(42)})
	if err != nil {
		t.Fatal(err)
	}
	if link.URL != want {
		t.Fatalf("Notify URL=%q want %q", link.URL, want)
	}
}

func TestWebAdapterPath(t *testing.T) {
	a := &WebAdapter{}
	link, err := a.Notify(t.Context(), &NotifyRequest{
		Pending: NewTestPending(42),
		WebPath: "/ops/execution-approvals?status=pending",
	})
	if err != nil {
		t.Fatal(err)
	}
	if link.Channel != KindWeb || !link.Enabled || link.URL == "" {
		t.Fatalf("unexpected link: %+v", link)
	}
}

func TestFeishuStubWhenUnconfigured(t *testing.T) {
	t.Setenv("FEISHU_APPROVAL_APP_ID", "")
	t.Setenv("FEISHU_APPROVAL_APP_SECRET", "")
	t.Setenv("FEISHU_APPROVAL_CODE", "")
	a := &FeishuAdapter{}
	link, err := a.Notify(t.Context(), &NotifyRequest{Pending: NewTestPending(7)})
	if err != nil {
		t.Fatal(err)
	}
	if link.Enabled {
		t.Fatalf("expected disabled when unconfigured: %+v", link)
	}
}

func TestFeishuStubWhenConfigured(t *testing.T) {
	t.Setenv("FEISHU_APPROVAL_APP_ID", "cli_x")
	t.Setenv("FEISHU_APPROVAL_APP_SECRET", "sec")
	t.Setenv("FEISHU_APPROVAL_CODE", "code1")
	t.Setenv("FEISHU_APPROVAL_LIVE", "")
	a := &FeishuAdapter{}
	link, err := a.Notify(t.Context(), &NotifyRequest{Pending: NewTestPending(9)})
	if err != nil {
		t.Fatal(err)
	}
	if !link.Enabled || link.ExternalID == "" {
		t.Fatalf("expected stub instance: %+v", link)
	}
	if link.ExternalID != "feishu-stub-9" {
		t.Fatalf("external_id=%s", link.ExternalID)
	}
}

func TestNotifyAllIncludesWebAndFeishu(t *testing.T) {
	t.Setenv("FEISHU_APPROVAL_APP_ID", "")
	t.Setenv("FEISHU_APPROVAL_APP_SECRET", "")
	t.Setenv("FEISHU_APPROVAL_CODE", "")
	links := NotifyAll(t.Context(), &NotifyRequest{Pending: NewTestPending(1)})
	kinds := map[string]bool{}
	for _, l := range links {
		kinds[l.Channel] = true
	}
	if !kinds[KindWeb] || !kinds[KindFeishu] {
		t.Fatalf("expected web+feishu links, got %+v", links)
	}
}
