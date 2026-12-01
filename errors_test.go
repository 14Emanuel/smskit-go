package smskit

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

func TestProviderErrorAs(t *testing.T) {
	orig := &ProviderError{Provider: "test", Kind: ErrorRateLimited, Raw: json.RawMessage(`{"x":1}`)}
	wrapped := fmt.Errorf("sending: %w", orig)

	var pe *ProviderError
	if !errors.As(wrapped, &pe) {
		t.Fatal("errors.As failed")
	}
	if pe.Kind != ErrorRateLimited || string(pe.Raw) != `{"x":1}` {
		t.Fatalf("lost data: %+v", pe)
	}
}
