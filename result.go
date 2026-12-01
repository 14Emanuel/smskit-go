package smskit

import (
	"encoding/json"
	"strings"
)

// MessageStatus is the conservative normalized status of a message.
type MessageStatus string

const (
	// StatusUnknown means the provider's status was not recognized.
	StatusUnknown MessageStatus = "unknown"
	// StatusAccepted means the provider accepted the message for processing.
	StatusAccepted MessageStatus = "accepted"
	// StatusQueued means the message is waiting to be sent.
	StatusQueued MessageStatus = "queued"
	// StatusSent means the provider has sent the message onward.
	StatusSent MessageStatus = "sent"
	// StatusDelivered means the provider confirmed delivery to the handset.
	StatusDelivered MessageStatus = "delivered"
	// StatusRead means the recipient has read the message.
	StatusRead MessageStatus = "read"
	// StatusFailed means the message could not be sent or delivered.
	StatusFailed MessageStatus = "failed"
)

// SendResult contains common send information and the provider's exact status.
type SendResult struct {
	MessageID      string
	Status         MessageStatus
	Provider       string
	ProviderStatus string
	Raw            json.RawMessage
}

// NormalizeStatus returns the mapped status for a provider status.
// It normalizes the provider status and mapping keys by trimming surrounding
// whitespace and lowercasing before lookup. If the provider status is not
// recognized or the mapped value is empty, it returns StatusUnknown.
func NormalizeStatus(providerStatus string, mapping map[string]MessageStatus) MessageStatus {
	normalized := strings.ToLower(strings.TrimSpace(providerStatus))
	for key, status := range mapping {
		if strings.ToLower(strings.TrimSpace(key)) == normalized {
			if status == "" {
				return StatusUnknown
			}
			return status
		}
	}
	return StatusUnknown
}
