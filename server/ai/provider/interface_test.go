package provider

import (
	"context"
	"errors"
	"testing"
)

func TestErrDisabled(t *testing.T) {
	if !errors.Is(ErrDisabled, ErrDisabled) {
		t.Fatal("sentinel")
	}
	_ = context.Background()
}
