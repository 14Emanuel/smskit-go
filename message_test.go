package smskit

import (
	"errors"
	"testing"
)

func TestSMSMessageValidate(t *testing.T) {
	tests := []struct {
		name    string
		msg     SMSMessage
		wantErr bool
	}{
		{"missing recipient", SMSMessage{Body: "hello"}, true},
		{"missing body", SMSMessage{To: "+254700000000"}, true},
		{"valid", SMSMessage{To: "+254700000000", Body: "hello"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Validate()
			if tt.wantErr && !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("want ErrInvalidRequest, got %v", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
