package executionapproval

import (
	"testing"
	"time"
)

func TestPublicViewStripsTicketAndBody(t *testing.T) {
	p := NewPendingExecution()
	p.Id = 9
	p.Status = StatusApproved
	p.Ticket = "secret-ticket"
	p.Body = []byte(`{"password":"x"}`)
	view := p.PublicView()
	if view.Ticket != "" {
		t.Fatalf("list view must not leak ticket")
	}
	if view.Body != nil {
		t.Fatalf("body must be nil")
	}
	with := p.PublicViewWithTicket()
	if with.Ticket != "secret-ticket" {
		t.Fatalf("approve view should keep ticket")
	}
}

func TestHashBodyStable(t *testing.T) {
	a := HashBody([]byte(`{"a":1}`))
	b := HashBody([]byte(`{"a":1}`))
	c := HashBody([]byte(`{"a":2}`))
	if a == "" || a != b {
		t.Fatalf("hash unstable: %s %s", a, b)
	}
	if a == c {
		t.Fatal("different body same hash")
	}
}

func TestApprovedTTLConstant(t *testing.T) {
	if DefaultApprovedTTLSec <= 0 || DefaultApprovedTTLSec > DefaultTTLSec {
		t.Fatalf("approved TTL=%d pending TTL=%d", DefaultApprovedTTLSec, DefaultTTLSec)
	}
	_ = time.Second
}
