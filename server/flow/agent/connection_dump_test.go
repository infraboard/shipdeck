package agent

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestSettleDumpOnce(t *testing.T) {
	c := &Connection{}
	if !c.SettleDump() {
		t.Fatal("first settle")
	}
	if c.SettleDump() {
		t.Fatal("second settle must lose")
	}
}

func TestHandleDumpSetsIDsAndOnDumpOnce(t *testing.T) {
	l := zerolog.Nop()
	c := &Connection{Agent: &Agent{Id: "a1"}, log: &l}
	got := make(chan []string, 2)
	c.OnDump = func(ids []string) { got <- ids }

	msg, err := NewDumpMessage(3, []string{"t1", "t2"})
	if err != nil {
		t.Fatal(err)
	}
	c.handleMessage(context.Background(), msg)
	select {
	case ids := <-got:
		if len(ids) != 2 || ids[0] != "t1" || ids[1] != "t2" {
			t.Fatalf("dump=%v", ids)
		}
	case <-time.After(time.Second):
		t.Fatal("OnDump not called")
	}
	if d := c.GetDump(); len(d) != 2 || d[0] != "t1" {
		t.Fatalf("GetDump=%v", d)
	}

	msg2, err := NewDumpMessage(3, []string{"t9"})
	if err != nil {
		t.Fatal(err)
	}
	c.handleMessage(context.Background(), msg2)
	select {
	case <-got:
		t.Fatal("second Dump must not OnDump")
	case <-time.After(80 * time.Millisecond):
	}
}
