package smskit

import "testing"

func TestNormalizeStatus(t *testing.T) {
	mapping := map[string]MessageStatus{
		"accepted": StatusAccepted,
		"queued":   StatusQueued,
		"sent":     StatusSent,
		"pending":  "",
	}

	tests := []struct {
		name           string
		providerStatus string
		mapping        map[string]MessageStatus
		want           MessageStatus
	}{
		{name: "known status", providerStatus: "accepted", mapping: mapping, want: StatusAccepted},
		{name: "known status uppercase", providerStatus: "QUEUED", mapping: mapping, want: StatusQueued},
		{name: "known status mixed case", providerStatus: "Queued", mapping: mapping, want: StatusQueued},
		{name: "known status padded", providerStatus: " queued ", mapping: mapping, want: StatusQueued},
		{name: "unrecognized status", providerStatus: "delivering", mapping: mapping, want: StatusUnknown},
		{name: "empty status", providerStatus: "", mapping: mapping, want: StatusUnknown},
		{name: "empty mapped value", providerStatus: "pending", mapping: mapping, want: StatusUnknown},
		{name: "nil mapping", providerStatus: "sent", mapping: nil, want: StatusUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeStatus(tt.providerStatus, tt.mapping); got != tt.want {
				t.Fatalf("NormalizeStatus(%q) = %q, want %q", tt.providerStatus, got, tt.want)
			}
		})
	}
}
