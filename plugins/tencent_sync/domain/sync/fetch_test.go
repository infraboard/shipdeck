package sync

import (
	"errors"
	"testing"
)

func TestIsDNSPodDomainNotExists(t *testing.T) {
	if !isDNSPodDomainNotExists(errors.New("Code=InvalidParameterValue.DomainNotExists, Message=x")) {
		t.Fatal("expected true")
	}
	if isDNSPodDomainNotExists(errors.New("other")) {
		t.Fatal("expected false")
	}
}
