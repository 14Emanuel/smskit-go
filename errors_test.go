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

func TestProviderErrorErrorWithoutCode(t *testing.T) {
	err := &ProviderError{Provider: "test", Message: "bad request"}
	if got, want := err.Error(), "test: bad request"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestProviderErrorErrorWithCode(t *testing.T) {
	err := &ProviderError{Provider: "test", Code: "E42", Message: "bad request"}
	if got, want := err.Error(), "test: E42: bad request"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
