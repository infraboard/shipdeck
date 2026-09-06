package connect

import (
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func testClient() *Client {
	l := zerolog.Nop()
	return &Client{log: &l, stopChan: make(chan struct{})}
}

func TestApplyDrainOffClearsFlag(t *testing.T) {
	c := testClient()
	c.draining.Store(true)
	c.applyDrain(false)
	if c.draining.Load() {
		t.Fatal("drain off should clear L1 draining")
	}
}

func TestApplyDrainOnDoesNotStopClient(t *testing.T) {
	c := testClient()
	c.DrainTimeoutSec = 1
	c.applyDrain(true)
	time.Sleep(50 * time.Millisecond)
	select {
	case <-c.stopChan:
		t.Fatal("drain must not Close() the agent client")
	default:
	}
	if !c.draining.Load() {
		t.Fatal("drain on should set L1 draining")
	}
}
